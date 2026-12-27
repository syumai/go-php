//go:build !arm64 && !amd64

package p13

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p7"
	"unsafe"
)

func Fn2128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var oS, Fx, bl, bG, Fy, Fz, aV, FA, hB, oT, oU, FB, oV, oW, FC, FD int32
	var oX, oY, f, av, l, aw, e, r, d, s, c, ax, G, p, g, t int32
	var h, u, j, ag, k, ah, n, Q, o, ai, i, ay, F, az, aj, aA int32
	var aJ, aB, P, aC, A, aD, q, aE, ak, aF, aK, aG, ap, aH, aL, aI int32
	var FE, FF, FG, FH, hC, oZ, o0, o1, FI, hD, o2, o3, o4, FJ, hE, hF int32
	var o5, o6, o7, FK, hG, hH, hI, o8, o9, pa, FL, hJ, pb, FM, d2, cm int32
	var cn, bm, pc, FN, fr, pd, FO, FP, pe, pf, pg, FQ, ph, FR, FS, pi int32
	var hK, hL, pj, FT, pk, pl, hM, pm, FU, fs, d3, d4, bn, FV, FW, pn int32
	var FX, po, FY, FZ, F0, pp, bH, bo, cX, hN, pq, pr, ps, F1, hO, pt int32
	var pu, pv, pw, F2, hP, px, py, pz, pA, F3, hQ, pB, pC, F4, d5, d6 int32
	var cY, pD, F5, F6, F7, F8, pE, d7, cZ, ft, hR, pF, pG, pH, F9, hS int32
	var pI, pJ, Ga, fu, fv, d8, hT, Gb, Gc, Gd, Ge, fw, pK, hU, hV, d9 int32
	var c0, hW, fx, pL, pM, pN, Gf, hX, pO, pP, Gg, hY, hZ, h0, ea, pQ int32
	var pR, Gh, Gi, Gj, pS, pT, pU, pV, Gk, h1, pW, pX, pY, pZ, Gl, h2 int32
	var p0, p1, Gm, eb, ec, c1, p2, p3, p4, h3, h4, fy, h5, Gn, Go, p5 int32
	var h6, h7, h8, h9, b2, c2, ed, ee, Gp, p6, Gq, ia, ib, ic, ef, id int32
	var p7, ie, p8, Gr, ig, c3, ih, p9, qa, qb, Gs, ii, ij, qc, qd, qe int32
	var Gt, ik, il, qf, qg, qh, Gu, im, qi, Gv, co, cp, cq, eg, qj, Gw int32
	var fz, qk, ql, qm, qn, fA, eh, c4, fB, in, io, bI, Gx, Gy, qo, qp int32
	var Gz, ip, fC, fD, c5, qq, qr, qs, qt, qu, qv, qw, GA, qx, iq, qy int32
	var qz, qA, ir, qB, qC, is, it, c6, ei, qD, fE, fF, qE, GB, qF, iu int32
	var iv, iw, qG, ix, GC, GD, qH, qI, qJ, GE, qK, qL, iy, iz, qM, qN int32
	var qO, GF, iA, iB, qP, qQ, qR, GG, iC, iD, qS, qT, qU, GH, iE, qV int32
	var GI, ej, c7, b3, c8, aW, GJ, GK, qW, cr, iF, GL, GM, c9, da, GN int32
	var iG, iH, qX, qY, qZ, iI, q0, q1, q2, q3, q4, iJ, aM, GO, q5, GP int32
	var q6, GQ, q7, GR, q8, GS, q9, GT, ra, GU, rb, GV, rc, GW, rd, GX int32
	var re, GY, rf, GZ, rg, G1, rh, G2, ri, G3, rj, G4, iK, rk, rl, rm int32
	var fG, fH, rn, iL, db, ro, rp, rq, rr, aq, rs, rt, ru, G5, rv, G6 int32
	var rw, G7, rx, G8, ry, G9, rz, Ha, rA, Hb, rB, Hc, rC, Hd, rD, He int32
	var rE, Hf, rF, Hg, rG, Hh, rH, Hi, rI, Hj, rJ, rK, Hk, fI, iM, rL int32
	var rM, fJ, iN, ek, iO, iP, rN, rO, rP, iQ, rQ, rR, rS, iR, rT, rU int32
	var Hl, iS, rV, rW, rX, rY, iT, iU, rZ, dc, r0, r1, Hm, r2, Hn, r3 int32
	var Ho, r4, Hp, iV, r5, r6, r7, el, iW, r8, Hq, r9, sa, iX, sb, sc int32
	var sd, iY, se, sf, Hr, iZ, sg, sh, si, sj, i0, i1, sk, dd, sl, sm int32
	var Hs, sn, Ht, so, Hu, sp, Hv, i2, sq, sr, ss, i3, i4, st, Hw, Hx int32
	var su, sv, sw, i5, i6, sx, sy, sz, Hy, sA, Hz, sB, HA, sC, sD, sE int32
	var sF, sG, sH, sI, sJ, i7, i8, cs, i9, ja, sK, sL, jb, sM, HB, sN int32
	var HC, jc, jd, sO, de, HD, fK, fL, HE, sP, HF, HG, sQ, je, df, v int32
	var dg, sR, fM, HH, b4, sS, HI, HJ, HK, sT, HL, HM, sU, HN, sV, HO int32
	var HP, HQ, sW, HR, HS, jf, jg, sX, HT, jh, sY, HU, HV, sZ, s0, s1 int32
	var aX, HW, HX, HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, ji int32
	var jj, s2, s3, s4, jk, ar, aY, jl, jm, jn, Ia, s5, fN, s6, em, s7 int32
	var jo, bJ, s8, aO, fO, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj int32
	var tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz int32
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, Ib, fP int32
	var fQ, tO, jp, tP, tQ, Ic, tR, fR, tS, tT, Id, Ie, fS, tU, jq, tV int32
	var tW, If, bc, dh, fT, fU, fV, fW, tX, tY, Ig, jr, tZ, t0, en, t1 int32
	var t2, js, fX, t3, jt, ct, eo, fY, t4, fZ, t5, Ih, Ii, ju, jv, jw int32
	var jx, jy, t6, ep, t7, t8, di, jz, t9, Ij, ua, cu, f0, ub, Ik, Il int32
	var bK, jA, eq, uc, ud, jB, ue, jC, Im, uf, ug, uh, jD, ui, jE, jF int32
	var uj, jG, jH, uk, In, jI, Io, Ip, Iq, ul, al, Ir, um, jJ, jK, jL int32
	var jM, jN, dj, bL, Is, jO, un, It, uo, jP, er, f1, es, f2, bM, up int32
	var uq, jQ, jR, jS, jT, Iu, ur, us, ut, jU, jV, uu, uv, b5, b6, b7 int32
	var bk, bd, uw, jW, ux, uy, uz, f3, jX, jY, f4, uA, uB, Iv, uC, uD int32
	var jZ, j0, j1, uE, uF, uG, j2, Iw, uH, uI, Ix, uJ, f5, j3, j4, f6 int32
	var uK, uL, Iy, uM, uN, j5, uO, uP, uQ, uR, j6, uS, uT, f7, j7, j8 int32
	var f8, uU, uV, Iz, uW, uX, j9, uY, uZ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, ka, kb, kc, kd, dk, dl, ke, kf, u9, va, vb, f9, dm, vc int32
	var vd, ve, vf, vg, kg, kh, ki, kj, kk, kl, dn, do, dp, dq, IA, IB int32
	var vh, dr, w, vi, ds, vj, ga, IC, b8, vk, ID, IE, IF, vl, IG, IH int32
	var vm, II, vn, IJ, IK, IL, vo, IM, IN, km, vp, kn, vq, IO, ko, vr int32
	var IP, IQ, vs, vt, vu, IR, aZ, a0, IS, IT, IU, IV, IW, IX, IY, IZ int32
	var I0, I1, I2, I3, I4, I5, kp, kq, vv, vw, vx, kr, aP, as, a1, ks int32
	var kt, ku, I6, vy, gb, vz, et, vA, kv, bN, vB, aQ, gc, vC, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU int32
	var vV, vW, vX, vY, vZ, v0, v1, v2, v3, gd, v4, v5, v6, v7, v8, v9 int32
	var wa, wb, wc, wd, we, wf, I7, ge, gf, wg, kw, wh, wi, I8, wj, gg int32
	var wk, wl, I9, Ja, kx, ky, wm, kz, wn, wo, Jb, be, dt, gh, gi, gj int32
	var gk, wp, wq, Jc, kA, wr, ws, eu, wt, wu, kB, gl, wv, kC, cv, ev int32
	var gm, ww, gn, wx, Jd, Je, kD, kE, kF, kG, kH, wy, ew, wz, wA, du int32
	var kI, wB, Jf, wC, cw, gp, wD, Jg, Jh, bO, kJ, ex, wE, wF, kK, wG int32
	var kL, Ji, wH, wI, wJ, kM, wK, kN, kO, wL, kP, kQ, wM, Jj, kR, Jk int32
	var Jl, Jm, wN, am, Jn, Jo, Jp, ey, b9, wO, dv, x, wP, dw, wQ, gq int32
	var Jq, ca, wR, Jr, Js, Jt, wS, Ju, Jv, wT, Jw, wU, Jx, Jy, Jz, wV int32
	var JA, JB, kS, wW, kT, wX, JC, kU, wY, JD, JE, wZ, w0, w1, JF, a2 int32
	var a3, JG, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ, JR, JS, JT, kV int32
	var kW, w2, w3, w4, kX, aR, at, a4, kY, kZ, k0, JU, w5, gr, w6, ez int32
	var w7, k1, bP, w8, aS, gs, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi int32
	var xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy int32
	var xz, xA, gt, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, JV int32
	var gu, gv, xN, k2, xO, xP, JW, xQ, gw, xR, xS, JX, JY, k3, k4, xT int32
	var k5, xU, xV, JZ, bf, dx, gx, gy, gz, gA, xW, xX, J0, k6, xY, xZ int32
	var eA, x0, x1, k7, gB, x2, k8, cx, eB, gC, x3, gD, x4, J1, J2, k9 int32
	var la, lb, lc, ld, x5, eC, x6, x7, dy, le, x8, J3, x9, cy, gE, ya int32
	var J4, J5, bQ, lf, eD, yb, yc, lg, yd, lh, J6, ye, yf, yg, li, yh int32
	var lj, lk, yi, ll, lm, yj, J7, ln, J8, J9, Ka, yk, an, Kb, yl, ym int32
	var yn, yo, yp, R, bR, cz, eE, S, cA, eF, bS, cb, bT, a5, bU, cB int32
	var cC, cD, cE, cF, bV, cG, cH, cI, cJ, a6, bg, yq, gF, lo, gG, yr int32
	var ys, Kc, yt, gH, Kd, Ke, cK, yu, yv, yw, yx, Kf, Kg, Kh, T, eG int32
	var dz, lp, Ki, Kj, cc, lq, yy, yz, yA, eH, bp, bW, dA, Kk, yB, eI int32
	var Kl, yC, lr, yD, yE, eJ, dB, bh, ls, Km, Kn, lt, cL, yF, gI, yG int32
	var yH, yI, lu, lv, yJ, lw, gJ, Ko, yK, yL, gK, yM, yN, yO, lx, Kp int32
	var yP, yQ, yR, yS, yT, yU, dC, ly, eK, eL, Kq, yV, lz, Kr, lA, gL int32
	var bX, yW, eM, cM, cN, eN, yX, aT, Ks, lB, lC, lD, lE, yY, yZ, y0 int32
	var y1, gM, y2, gN, Kt, eO, y3, y4, lF, bq, br, y5, Ku, y6, Kv, y7 int32
	var Kw, y8, Kx, y9, Ky, za, Kz, zb, KA, zc, KB, lG, zd, ze, zf, eP int32
	var zg, zh, gO, KC, eQ, zi, lH, zj, bs, bt, zk, KD, zl, KE, zm, KF int32
	var zn, KG, zo, KH, zp, KI, zq, KJ, zr, KK, lI, zs, zt, gP, lJ, lK int32
	var lL, zu, KL, lM, zv, zw, zx, zy, lN, zz, bu, bv, zA, KM, zB, KN int32
	var zC, KO, zD, KP, zE, KQ, zF, KR, zG, KS, zH, KT, lO, zI, zJ, lP int32
	var gQ, zK, gR, KU, eR, zL, zM, lQ, bw, bx, zN, KV, zO, KW, zP, KX int32
	var zQ, KY, zR, KZ, zS, K0, zT, K1, zU, K2, lR, zV, zW, eS, cd, ce int32
	var by, gS, zX, zY, zZ, z0, eT, eU, z1, K3, lS, K4, z2, K5, z3, z4 int32
	var z5, z6, lT, lU, lV, a7, a8, z7, K6, z8, K7, lW, K8, z9, K9, Aa int32
	var La, Ab, Lb, Ac, Lc, Ad, Ld, Ae, Le, Af, Lf, Ag, Lg, Ah, Lh, lX int32
	var Ai, Aj, lY, gT, cO, gU, Li, Ak, Al, gV, Am, lZ, l2, Lj, An, Lk int32
	var l3, Ll, Ao, eV, Ap, gW, Aq, Lm, Ar, Ln, Lo, bz, bY, bZ, bA, gX int32
	var l4, gY, l5, As, At, Au, Av, Aw, Ax, Ay, Az, AA, Lp, Lq, l6, AB int32
	var Lr, AC, AD, AE, l7, l8, l9, ma, Ls, AF, AG, AH, mb, mc, AI, AJ int32
	var eW, dD, eX, dE, md, bB, AK, me, AL, AM, AN, AO, AP, AQ, mf, mg int32
	var mh, mi, Lt, AR, AS, AT, mj, mk, AU, AV, AW, AX, AY, AZ, A0, ml int32
	var Lu, Lv, A1, eY, eZ, A2, A3, A4, A5, gZ, g0, g1, g2, A6, A7, Lw int32
	var A8, mm, mn, dF, e0, bC, dG, g3, cf, mo, mp, mq, mr, ms, A9, Ba int32
	var Bb, Bc, Bd, mt, Be, Bf, Bg, Bh, Lx, mu, mv, mw, mx, Bi, Bj, Ly int32
	var Bk, Bl, my, Bm, Bn, Bo, mz, Lz, LA, Bp, Bq, Br, Bs, Bt, Bu, Bv int32
	var dH, e1, e2, g4, aU, e3, g5, e4, e5, e6, e7, e8, mA, mB, mC, mD int32
	var mE, e9, mF, mG, mH, mI, mJ, Bw, LB, Bx, By, Bz, mK, mL, mM, mN int32
	var LC, BA, BB, BC, mO, mP, BD, BE, fa, dI, fb, dJ, mQ, bD, BF, mR int32
	var LD, BG, BH, BI, BJ, BK, BL, mS, mT, mU, mV, LE, BM, BN, BO, mW int32
	var mX, BP, BQ, BR, BS, BT, BU, BV, mY, LF, LG, LH, mZ, m0, BW, m1 int32
	var BX, g6, BY, BZ, B0, B1, LI, B2, m2, m3, dK, fc, cg, dL, g7, ch int32
	var m4, m5, m6, m7, m8, B3, B4, B5, B6, B7, m9, B8, B9, Ca, Cb, na int32
	var nb, nc, nd, Cc, Cd, LJ, Ce, Cf, ne, Cg, Ch, Ci, nf, LK, LL, Cj int32
	var Ck, Cl, Cm, Cn, dM, fd, fe, ff, ao, fg, fh, cP, dN, fi, dO, fj int32
	var g8, g9, ha, hb, hc, fk, hd, he, hf, hg, Co, Cp, Cq, Cr, Cs, Ct int32
	var Cu, Cv, Cw, Cx, Cy, Cz, ng, CA, fl, LM, LN, LO, nh, LP, LQ, CB int32
	var LR, ni, CC, nj, CD, CE, nk, CF, nl, cQ, CG, CH, nm, nn, LS, no int32
	var CI, CJ, CK, CL, CM, np, bE, CN, bF, LT, CO, LU, CP, LV, CQ, LW int32
	var CR, LX, CS, LY, CT, LZ, CU, L0, nq, CV, CW, nr, CX, L2, CY, ns int32
	var nt, nu, nv, hh, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, nK, nL, nM, L3, L4, nN, nO, nP, CZ, C0, C1, C2, C3, C4 int32
	var C5, C6, C7, nQ, dP, dQ, nR, hi, hj, ci, hk, C8, nS, L5, hl, nT int32
	var L6, hm, L7, L8, Ma, Mb, C9, nU, Da, nV, Db, Dc, hn, cj, cR, ho int32
	var Mc, nW, nX, nY, Dd, nZ, Md, cS, De, Me, Mf, Mg, Mh, Df, n0, n1 int32
	var hp, ck, cT, hq, Mi, n2, n3, n4, Dg, n5, Mj, cU, Dh, Mk, Ml, Mm int32
	var Mn, Di, n6, n7, b0, cl, dR, fm, Dj, n8, Dk, Dl, Dm, Mo, n9, Dn int32
	var Mp, oa, hr, hs, ht, Mq, Mr, Ms, Do, Dp, Dq, Dr, Ds, ob, Dt, oc int32
	var Du, Dv, a9, bb, od, b1, dS, cV, Mt, oe, Dw, Dx, Dy, Mu, of, og int32
	var Dz, DA, DB, Mv, oh, oi, DC, DD, DE, Mw, oj, DF, Mx, dT, fn, dU int32
	var dV, My, Mz, DG, ok, ol, om, on, DH, DI, DJ, DK, DL, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, y, H, D, L, N, z, E int32
	var O, B, I, C, J, K, MA, DM, MB, MC, MD, ME, fo, dW, MF, ba int32
	var MG, MH, MI, DN, MJ, cW, oo, MK, ML, dX, dY, MM, op, oq, DO, DP int32
	var DQ, or, DR, DS, DT, DU, DV, os, aN, MN, DW, MO, DX, MP, DY, MQ int32
	var DZ, MR, D0, MS, D1, MT, D2, MU, D3, MV, D4, MW, D5, MX, D6, MY int32
	var D7, MZ, D8, M0, D9, M1, Ea, M2, ot, Eb, Ec, Ed, hu, hv, Ee, ou int32
	var dZ, Ef, Eg, Eh, Ei, au, Ej, Ek, El, M3, Em, M4, En, M5, Eo, M6 int32
	var Ep, M7, Eq, M8, Er, M9, Es, Na, Et, Nb, Eu, Nc, Ev, Nd, Ew, Ne int32
	var Ex, Nf, Ey, Ng, Ez, Nh, EA, EB, Ni, hw, ov, EC, ED, hx, ow, fp int32
	var ox, oy, EE, EF, EG, oz, EH, EI, EJ, oA, EK, EL, Nj, oB, EM, EN int32
	var EO, EP, oC, oD, EQ, d0, ER, ES, Nk, ET, Nl, EU, Nm, EV, Nn, oE int32
	var EW, EX, EY, fq, oF, EZ, No, E0, E1, oG, E2, E3, E4, oH, E5, E6 int32
	var Np, oI, E7, E8, E9, Fa, oJ, oK, Fb, d1, Fc, Fd, Nq, Fe, Nr, Ff int32
	var Ns, Fg, Nt, oL, Fh, Fi, Fj, oM, oN, Fk, Nu, Nv, Fl, Fm, Fn, oO int32
	var oP, Nw, Nx, Fo, oQ, Fp, Fq, Fr, Fs, oR, Ft, Fu, Fv, Fw, bi, bj int32
	var hy, hz, hA int64
	oS = 0
	Fx = m.G0
	bl = Fx - 16
	m.G0 = bl
	bG = -2
	if l0 == oS {
		bi = bl
		bj = bG
		goto j
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Fy == 0 {
		bi = bl
		bj = bG
		goto j
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Fz == 0 {
		bi = bl
		bj = bG
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aV == 0 {
		bi = bl
		bj = bG
		goto j
	}
	FA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if FA != l0 {
		bi = bl
		bj = bG
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if 31 < uint32(hB-16180) {
		bi = bl
		bj = bG
		goto j
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if oT == 0 {
		bi = bl
		bj = bG
		goto j
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oU == 0 {
		goto a0
	}
a1:
	if hB == 16191 {
		goto a2
	}
	oW = hB
a3:
	FC = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	FD = *(*int32)(unsafe.Add(a, uint32(aV)+68))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = l0
	aw = l1
	r = FC
	s = oU
	ax = aV
	p = oW
	t = oX
	u = FD
	ag = oY
	ah = oT
	Q = oS
	ai = oY
	ay = bl
	az = aV + 124
	aA = aV + 1340
	aB = bG
	aC = aV + 764
	aD = aV + 120
	aE = oX
	aF = aV + 96
	aG = l1 - 5
	aH = aV + 100
	aI = aV + 122
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch G - 16180 {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		nQ = e
		dP = d
		dQ = g
		nR = h
		goto K
	case 6:
		hn = e
		cj = d
		cR = g
		ho = h
		goto L
	case 7:
		hp = e
		ck = d
		cT = g
		hq = h
		goto M
	case 8:
		b0 = e
		cl = d
		dR = g
		fm = h
		goto N
	case 9:
		goto a9
	case 10:
		h3 = e
		h4 = d
		fy = g
		h5 = h
		goto O
	case 11:
		h6 = e
		h7 = d
		h8 = g
		h9 = h
		goto P
	case 12:
		b2 = e
		c2 = d
		ed = g
		ee = h
		goto Q
	case 13:
		goto ba
	case 14:
		qk = e
		ql = d
		qm = g
		qn = h
		goto R
	case 15:
		fA = e
		eh = d
		c4 = g
		fB = h
		goto S
	case 16:
		goto bb
	case 17:
		goto bc
	case 18:
		goto bd
	case 19:
		yl = e
		ym = d
		yn = g
		yo = h
		yp = n
		goto T
	case 20:
		R = f
		bR = l
		cz = e
		eE = d
		S = c
		cA = g
		eF = h
		bS = j
		cb = k
		bT = n
		a5 = o
		bU = i
		cB = F
		cC = aj
		cD = aJ
		cE = P
		cF = A
		bV = q
		cG = ak
		cH = aK
		cI = ap
		cJ = aL
		goto U
	case 21:
		goto be
	case 22:
		dH = f
		e1 = l
		e2 = e
		g4 = d
		aU = c
		e3 = g
		g5 = h
		e4 = j
		e5 = k
		e6 = n
		e7 = o
		e8 = i
		mA = F
		mB = aj
		mC = aJ
		mD = P
		mE = A
		e9 = q
		mF = ak
		mG = aK
		mH = ap
		mI = aL
		goto V
	case 23:
		goto bf
	case 24:
		dM = f
		fd = l
		fe = e
		ff = d
		ao = c
		fg = g
		fh = h
		cP = j
		dN = k
		fi = n
		dO = o
		fj = i
		g8 = F
		g9 = aj
		ha = aJ
		hb = P
		hc = A
		fk = q
		hd = ak
		he = aK
		hf = ap
		hg = aL
		goto W
	case 25:
		goto bg
	case 26:
		goto bh
	case 27:
		goto bi
	case 28:
		DH = e
		DI = d
		DJ = g
		DK = h
		DL = o
		goto X
	case 29:
		y = f
		H = l
		D = -3
		L = e
		N = d
		z = c
		E = g
		O = h
		B = j
		I = k
		C = o
		J = i
		K = q
		goto b
	case 30:
		Fw = i
		goto Y
	default:
		bi = i
		bj = aJ
	}
j:
	m.G0 = bi + 16
	m.StepsLeft = b
	return bj
a0:
	FB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if FB != 0 {
		bi = bl
		bj = bG
		goto j
	}
	goto a1
a2:
	oV = 16192
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = oV
	oW = oV
	goto a3
Y:
	bi = Fw
	bj = -4
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = O
	MA = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if MA != 0 {
		goto Z
	}
	if B == C {
		fo = E
		dW = B
		goto r
	}
	DM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if 16208 < uint32(DM) {
		fo = E
		dW = B
		goto r
	}
	if H != 4 {
		goto Z
	}
	if 16205 < uint32(DM) {
		fo = E
		dW = B
		goto r
	}
Z:
	m.StepsLeft = b - 1
	MB = Fn2129(m, y, I, C-B)
	a = m.M
	b = m.StepsLeft
	MC = m.ExcPending
	if MC != 0 {
		goto bj
	}
	if MB != 0 {
		goto bk
	}
	MD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ME = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fo = ME
	dW = MD
r:
	MF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = MF + (K - fo)
	ba = C - dW
	MG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ba + MG
	MH = *(*int32)(unsafe.Add(a, uint32(z)+36))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = MH + ba
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	DN = 0
	if base.B2i32(MI&4 == DN)|base.B2i32(dW == C) == DN {
		goto bl
	}
bm:
	Nw = *(*int32)(unsafe.Add(a, uint32(z)+72))
	Nx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if Nx != 0 {
		goto bn
	}
	Fo = 0
bo:
	oQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if oQ == 16191 {
		goto bp
	}
	Fp = 0
bq:
	Fq = 256
	if oQ == 16194 {
		goto br
	}
	Fr = 0
bs:
	if oQ == 16199 {
		goto bt
	}
	Fs = Fr
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = Nw + Fo + Fp + Fs
	if D != 0 {
		goto bv
	}
	oR = -5
bw:
	if dW == C {
		goto bx
	}
	Ft = D
by:
	if fo == K {
		goto bz
	}
	Fu = D
bA:
	if H == 4 {
		goto bB
	}
	Fv = Fu
bC:
	bi = J
	bj = Fv
	goto j
c:
	y = U
	H = V
	D = ac
	L = W
	N = X
	z = Y
	E = 0
	O = Z
	B = aa
	I = ab
	C = ad
	J = ae
	K = af
	goto b
X:
	y = f
	H = l
	D = 1
	L = DH
	N = DI
	z = c
	E = DJ
	O = DK
	B = j
	I = k
	C = DL
	J = i
	K = q
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16208
	DH = ok
	DI = ol
	DJ = om
	DK = on
	DL = cV
	goto X
bD:
	DG = 0
	ok = DG
	ol = dT
	om = dU
	on = DG
	goto s
aa:
	if od == 0 {
		ok = a9
		ol = bb
		om = b1
		on = dS
		goto s
	}
	Mt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Mt == 0 {
		ok = a9
		ol = bb
		om = b1
		on = dS
		goto s
	}
	if 31 < uint32(a9) {
		goto bE
	}
	if b1 == 0 {
		U = f
		V = l
		W = a9
		X = bb
		Y = c
		Z = dS
		aa = j
		ab = k
		ac = n
		ad = cV
		ae = i
		af = q
		goto c
	}
	oe = a9 + 8
	Dw = 1
	Dx = bb + Dw
	Dy = b1 - Dw
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	of = int32(int64(Mu<<(uint(a9)%32)) + int64(dS))
	if 23 < uint32(a9) {
		goto bF
	}
	if Dy == 0 {
		goto bG
	}
	og = a9 + 16
	Dz = 2
	DA = bb + Dz
	DB = b1 - Dz
	Mv = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	oh = int32(int64(Mv<<(uint(oe)%32)) + int64(of))
	if 15 < uint32(a9) {
		goto bH
	}
	if DB == 0 {
		goto bI
	}
	oi = a9 + 24
	DC = 3
	DD = bb + DC
	DE = b1 - DC
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+2)))
	oj = int32(int64(Mw<<(uint(og)%32)) + int64(oh))
	if 7 < uint32(a9) {
		goto bJ
	}
	if DE == 0 {
		goto bK
	}
	DF = 4
	Mx = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+3)))
	dT = bb + DF
	fn = a9 | 32
	dU = b1 - DF
	dV = int32(int64(Mx<<(uint(oi)%32)) + int64(oj))
o:
	if od&4 == 0 {
		goto ab
	}
	My = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dV == My {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8608164
	Mz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fn
	s = dT
	p = Mz
	t = dU
	u = dV
	ai = cV
	e = r
	d = s
	G = p
	g = t
	h = u
	o = ai
	goto a
N:
	Dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Dj&512 != 0 {
		goto bL
	}
	Dp = b0
	Dq = cl
	Dr = dR
	Ds = fm
bM:
	ob = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ob != 0 {
		goto bN
	}
bO:
	oc = 0
	m.StepsLeft = b - 1
	Du = Fn2122(m, oc, oc, oc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = Du
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Du
	Dv = 16191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Dv
	r = Dp
	s = Dq
	p = Dv
	t = Dr
	u = Ds
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
M:
	Mi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Mi&16 != 0 {
		goto bP
	}
	Di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Di == 0 {
		n6 = ck
		n7 = cT
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Di)+36)) = 0
	n6 = ck
	n7 = cT
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16188
	b0 = hp
	cl = n6
	dR = n7
	fm = hq
	goto N
L:
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Mc&8 != 0 {
		goto bQ
	}
	Df = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Df == 0 {
		n0 = cj
		n1 = cR
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Df)+28)) = 0
	n0 = cj
	n1 = cR
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16187
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	hp = hn
	ck = n0
	cT = n1
	hq = ho
	goto M
K:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hi&1024 == 0 {
		Db = dP
		Dc = dQ
		goto ae
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(hj) < uint32(dQ) {
		goto bR
	}
	ci = dQ
bS:
	if ci != 0 {
		goto bT
	}
	nU = dP
	Da = hj
	nV = dQ
bU:
	if Da == 0 {
		Db = nU
		Dc = nV
		goto ae
	}
	y = f
	H = l
	D = n
	L = nQ
	N = nU
	z = c
	E = nV
	O = nR
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16185
	nQ = C4
	dP = C5
	dQ = C6
	nR = C7
	goto K
ag:
	C3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if C3 != 0 {
		goto bV
	}
bW:
	C4 = C0
	C5 = CZ
	C6 = C1
	C7 = C2
	goto af
t:
	y = f
	H = l
	D = dj
	L = nP
	N = nN
	z = c
	E = 0
	O = nO
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8459053
	L4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = kb
	s = ka
	p = L4
	t = kc
	u = kd
	Q = dj
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
bY:
	U = R
	V = bR
	W = cz + cA<<3
	X = eE + cA
	Y = S
	Z = l9
	aa = bS
	ab = cb
	ac = bT
	ad = a5
	ae = bU
	af = bV
	goto c
bZ:
	U = R
	V = bR
	W = dE + dD<<3
	X = eW + dD
	Y = S
	Z = mh
	aa = bS
	ab = cb
	ac = bT
	ad = a5
	ae = bU
	af = bV
	goto c
b0:
	U = mm
	V = mn
	W = dF + dG<<3
	X = dG + e0
	Y = bC
	Z = mx
	aa = mo
	ab = mp
	ac = mq
	ad = mr
	ae = ms
	af = mt
	goto c
b1:
	U = dH
	V = e1
	W = e2 + e3<<3
	X = g4 + e3
	Y = aU
	Z = mM
	aa = e4
	ab = e5
	ac = e6
	ad = e7
	ae = e8
	af = e9
	goto c
b2:
	U = dH
	V = e1
	W = dJ + dI<<3
	X = fa + dI
	Y = aU
	Z = mV
	aa = e4
	ab = e5
	ac = e6
	ad = e7
	ae = e8
	af = e9
	goto c
b3:
	U = m2
	V = m3
	W = dK + dL<<3
	X = dL + fc
	Y = cg
	Z = nd
	aa = m4
	ab = m5
	ac = m6
	ad = m7
	ae = m8
	af = m9
	goto c
b4:
	U = f
	V = l
	W = er + es<<3
	X = f1 + es
	Y = c
	Z = jS
	aa = j
	ab = k
	ac = dj
	ad = o
	ae = i
	af = q
	goto c
u:
	L3 = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	av = ns
	aw = nt
	r = nu
	s = nv
	ax = hh
	p = L3
	t = nw
	u = nx
	ag = ny
	ah = nz
	Q = nA
	ai = nB
	ay = nC
	az = nD
	aA = nE
	aB = nF
	aC = nG
	aD = nH
	aE = nI
	aF = nJ
	aG = nK
	aH = nL
	aI = nM
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
b5:
	ng = *(*int32)(unsafe.Add(a, uint32(ao)+80))
	CA = dO - cP
	if uint32(CA) < uint32(ng) {
		goto b6
	}
	CE = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	nk = dN - ng
	CF = CE
	nl = CE
b7:
	if uint32(nl) < uint32(cP) {
		goto b8
	}
	cQ = cP
b9:
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = CF - cQ
	CG = cQ & 7
	if CG == 0 {
		goto ca
	}
	CH = CG
	nm = nk
	nn = dN
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(LS)
	no = 1
	CI = nn + no
	CJ = nm + no
	CK = CH - no
	if CK != 0 {
		CH = CK
		nm = CJ
		nn = CI
		goto cb
	}
	CL = CJ
	CM = cQ & -8
	np = CI
cc:
	if 7 <= uint32(cQ-1) {
		goto cd
	}
	nr = np
ce:
	CX = cP - cQ
	L2 = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if L2 != 0 {
		ns = dM
		nt = fd
		nu = fe
		nv = ff
		hh = ao
		nw = fg
		nx = fh
		ny = CX
		nz = nr
		nA = fi
		nB = dO
		nC = fj
		nD = g8
		nE = g9
		nF = ha
		nG = hb
		nH = hc
		nI = fk
		nJ = hd
		nK = he
		nL = hf
		nM = hg
		goto u
	}
	CY = 16200
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = CY
	av = dM
	aw = fd
	r = fe
	s = ff
	ax = ao
	p = CY
	t = fg
	u = fh
	ag = CX
	ah = nr
	Q = fi
	ai = dO
	ay = fj
	az = g8
	aA = g9
	aB = ha
	aC = hb
	aD = hc
	aE = fk
	aF = hd
	aG = he
	aH = hf
	aI = hg
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
ah:
	y = Co
	H = Cp
	D = Cw
	L = Cq
	N = Cr
	z = Cs
	E = Ct
	O = Cu
	B = 0
	I = Cv
	C = Cx
	J = Cy
	K = Cz
	goto b
W:
	if cP != 0 {
		goto b5
	}
	Co = dM
	Cp = fd
	Cq = fe
	Cr = ff
	Cs = ao
	Ct = fg
	Cu = fh
	Cv = dN
	Cw = fi
	Cx = dO
	Cy = fj
	Cz = fk
	goto ah
ai:
	if ch != 0 {
		goto cf
	}
	Ck = dK
	Cl = fc
	Cm = dL
	Cn = g7
cg:
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 16204
	dM = m2
	fd = m3
	fe = Ck
	ff = Cl
	ao = cg
	fg = Cm
	fh = Cn
	cP = m4
	dN = m5
	fi = m6
	dO = m7
	fj = m8
	g8 = B3
	g9 = B4
	ha = B5
	hb = B6
	hc = B7
	fk = m9
	hd = B8
	he = B9
	hf = Ca
	hg = Cb
	goto W
V:
	mJ = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	Bw = -1
	LB = *(*int32)(unsafe.Add(a, uint32(aU)+100))
	Bx = int32(int64(Bw<<(uint(LB)%32)) ^ int64(Bw))
	By = mJ + g5&Bx<<2
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(By)+1)))
	if uint32(Bz) <= uint32(e2) {
		goto ch
	}
	mK = g4
	mL = e3
	mM = g5
	mN = e2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mL == 0 {
		goto b1
	}
	LC = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	BA = 1
	BB = mK + BA
	BC = mL - BA
	mO = mN + 8
	mP = int32(int64(mM) + int64(LC<<(uint(mN)%32)))
	BD = mJ + mP&Bx<<2
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(BD)+1)))
	if uint32(mO) < uint32(BE) {
		mK = BB
		mL = BC
		mM = mP
		mN = mO
		goto ci
	}
	fa = BB
	dI = BC
	fb = mP
	dJ = mO
	mQ = BD
	bD = BE
cj:
	BF = int32(*(*uint16)(unsafe.Add(a, uint32(mQ)+2)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(mQ))))
	if 16 <= uint32(mR) {
		goto ck
	}
	BG = 2
	BH = mJ + BF<<(uint(BG)%32)
	BI = -1
	BJ = int32(int64(BI<<(uint(mR+bD)%32)) ^ int64(BI))
	BK = BH + int32(uint32(fb&BJ)>>(uint(bD)%32))<<(uint(BG)%32)
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(BK)+1)))
	if uint32(bD+BL) <= uint32(dJ) {
		goto cl
	}
	mS = dJ
	mT = fa
	mU = dI
	mV = fb
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mU == 0 {
		goto b2
	}
	LE = int32(*(*uint8)(unsafe.Add(a, uint32(mT))))
	BM = 1
	BN = mT + BM
	BO = mU - BM
	mW = mS + 8
	mX = int32(int64(mV) + int64(LE<<(uint(mS)%32)))
	BP = BH + int32(uint32(mX&BJ)>>(uint(bD)%32))<<2
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP)+1)))
	if uint32(mW) < uint32(bD+BQ) {
		mS = mW
		mT = BN
		mU = BO
		mV = mX
		goto cm
	}
	BR = BN
	BS = BO
	BT = mX
	BU = mW
	BV = BQ
	mY = BP
cn:
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(mY))))
	LG = int32(*(*uint16)(unsafe.Add(a, uint32(mY)+2)))
	LH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	mZ = BR
	m0 = BS
	BW = int32(uint32(BT) >> (uint(bD) % 32))
	m1 = LF
	BX = BU - bD
	g6 = BV
	BY = LG
	BZ = LH + bD
co:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0]))) = BZ + g6
	B0 = BX - g6
	B1 = int32(uint32(BW) >> (uint(g6) % 32))
	if m1&64 != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 16203
	B2 = m1 & 15
	*(*int32)(unsafe.Add(a, uint32(aU)+84)) = B2
	*(*int32)(unsafe.Add(a, uint32(aU)+80)) = BY & 65535
	m2 = dH
	m3 = e1
	dK = B0
	fc = mZ
	cg = aU
	dL = m0
	g7 = B1
	ch = B2
	m4 = e4
	m5 = e5
	m6 = e6
	m7 = e7
	m8 = e8
	B3 = mA
	B4 = mB
	B5 = mC
	B6 = mD
	B7 = mE
	m9 = e9
	B8 = mF
	B9 = mG
	Ca = mH
	Cb = mI
	goto ai
aj:
	if cf == 0 {
		goto cq
	}
	if uint32(cf) <= uint32(dF) {
		goto cr
	}
	mu = e0
	mv = dF
	mw = dG
	mx = g3
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mw == 0 {
		goto b0
	}
	Bi = 1
	Bj = mw - Bi
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(mu))))
	Bk = int32(int64(Ly<<(uint(mv)%32)) + int64(mx))
	Bl = mu + Bi
	my = mv + 8
	if uint32(my) < uint32(cf) {
		mu = Bl
		mv = my
		mw = Bj
		mx = Bk
		goto cs
	}
	Bm = Bl
	Bn = my
	Bo = Bj
	mz = Bk
ct:
	Lz = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[0]))) = Lz + cf
	LA = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	Bp = -1
	Bq = LA + mz&int32(int64(Bp<<(uint(cf)%32))^int64(Bp))
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = Bq
	Br = Bq
	Bs = Bn - cf
	Bt = Bm
	Bu = Bo
	Bv = int32(uint32(mz) >> (uint(cf) % 32))
cu:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 16202
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1]))) = Br
	dH = mm
	e1 = mn
	e2 = Bs
	g4 = Bt
	aU = bC
	e3 = Bu
	g5 = Bv
	e4 = mo
	e5 = mp
	e6 = mq
	e7 = mr
	e8 = ms
	mA = A9
	mB = Ba
	mC = Bb
	mD = Bc
	mE = Bd
	e9 = mt
	mF = Be
	mG = Bf
	mH = Bg
	mI = Bh
	goto V
U:
	if base.B2i32(uint32(cA) < 6)|base.B2i32(uint32(bS) < 258)|base.B2i32(7 < uint32(cz)) == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0]))) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(S)+88))
	AB = -1
	Lr = *(*int32)(unsafe.Add(a, uint32(S)+96))
	AC = int32(int64(AB<<(uint(Lr)%32)) ^ int64(AB))
	AD = l6 + eF&AC<<2
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(AD)+1)))
	if uint32(AE) <= uint32(cz) {
		goto cw
	}
	l7 = eE
	l8 = cA
	l9 = eF
	ma = cz
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l8 == 0 {
		goto bY
	}
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	AF = 1
	AG = l7 + AF
	AH = l8 - AF
	mb = ma + 8
	mc = int32(int64(l9) + int64(Ls<<(uint(ma)%32)))
	AI = l6 + mc&AC<<2
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(AI)+1)))
	if uint32(mb) < uint32(AJ) {
		l7 = AG
		l8 = AH
		l9 = mc
		ma = mb
		goto cx
	}
	eW = AG
	dD = AH
	eX = mc
	dE = mb
	md = AI
	bB = AJ
cy:
	AK = int32(*(*uint16)(unsafe.Add(a, uint32(md)+2)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	if 14 < uint32((me-1)&255) {
		goto cz
	}
	AL = 2
	AM = l6 + AK<<(uint(AL)%32)
	AN = -1
	AO = int32(int64(AN<<(uint(bB+me)%32)) ^ int64(AN))
	AP = AM + int32(uint32(eX&AO)>>(uint(bB)%32))<<(uint(AL)%32)
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(AP)+1)))
	if uint32(bB+AQ) <= uint32(dE) {
		goto cA
	}
	mf = eW
	mg = dD
	mh = eX
	mi = dE
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mg == 0 {
		goto bZ
	}
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	AR = 1
	AS = mf + AR
	AT = mg - AR
	mj = mi + 8
	mk = int32(int64(mh) + int64(Lt<<(uint(mi)%32)))
	AU = AM + int32(uint32(mk&AO)>>(uint(bB)%32))<<2
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(AU)+1)))
	if uint32(mj) < uint32(bB+AV) {
		mf = AS
		mg = AT
		mh = mk
		mi = mj
		goto cB
	}
	AW = AS
	AX = AT
	AY = mk
	AZ = mj
	A0 = AV
	ml = AU
cC:
	Lu = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	Lv = int32(*(*uint16)(unsafe.Add(a, uint32(ml)+2)))
	A1 = bB
	eY = AW
	eZ = AX
	A2 = int32(uint32(AY) >> (uint(bB) % 32))
	A3 = Lv
	A4 = AZ - bB
	A5 = Lu
	gZ = A0
cD:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = A3 & 65535
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0]))) = A1 + gZ
	g0 = A4 - gZ
	g1 = int32(uint32(A2) >> (uint(gZ) % 32))
	g2 = A5 & 255
	if g2 == 0 {
		goto cE
	}
	if g2&32 != 0 {
		goto cF
	}
	if g2&64 != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 16201
	A8 = g2 & 15
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = A8
	mm = R
	mn = bR
	dF = g0
	e0 = eY
	bC = S
	dG = eZ
	g3 = g1
	cf = A8
	mo = bS
	mp = cb
	mq = bT
	mr = a5
	ms = bU
	A9 = cB
	Ba = cC
	Bb = cD
	Bc = cE
	Bd = cF
	mt = bV
	Be = cG
	Bf = cH
	Bg = cI
	Bh = cJ
	goto aj
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16200
	R = f
	bR = l
	cz = yl
	eE = ym
	S = c
	cA = yn
	eF = yo
	bS = j
	cb = k
	bT = yp
	a5 = o
	bU = i
	cB = F
	cC = aj
	cD = aJ
	cE = P
	cF = A
	bV = q
	cG = ak
	cH = aK
	cI = ap
	cJ = aL
	goto U
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Is = *(*int32)(unsafe.Add(a, uint32(c)+112))
	jO = bL + Is
	if uint32(jN) < uint32(jO) {
		goto cH
	}
	dn = jJ
	do = jK
	dp = jL
	dq = jM
cI:
	IA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+636)))
	if IA == 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aj
	vh = 0
	dr = m.G0
	w = dr + -64
	hz = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = hz
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = hz
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = hz
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = hz
	if bL != 0 {
		goto cK
	}
	IR = *(*int32)(unsafe.Add(a, uint32(ak)))
	aZ = IR
cL:
	a0 = 0
	IS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	if IS != 0 {
		goto cM
	}
	IT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	if IT != 0 {
		goto cN
	}
	IU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	if IU != 0 {
		goto cO
	}
	IV = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	if IV != 0 {
		goto cP
	}
	IW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	if IW != 0 {
		goto cQ
	}
	IX = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if IX != 0 {
		goto cR
	}
	IY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	if IY != 0 {
		goto cS
	}
	IZ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	if IZ != 0 {
		goto cT
	}
	I0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	if I0 != 0 {
		goto cU
	}
	I1 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	if I1 != 0 {
		goto cV
	}
	I2 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	if I2 != 0 {
		goto cW
	}
	I3 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	if I3 != 0 {
		goto cX
	}
	I4 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	if I4 != 0 {
		goto cY
	}
	I5 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if I5 != 0 {
		goto cZ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(A)))
	vv = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = kq + vv
	vw = 320
	*(*uint16)(unsafe.Add(a, uint32(kq))) = uint16(vw)
	vx = 0
	*(*uint16)(unsafe.Add(a, uint32(kq)+2)) = uint16(vx)
	kr = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = kr + vv
	*(*uint16)(unsafe.Add(a, uint32(kr)+2)) = uint16(vx)
	*(*uint16)(unsafe.Add(a, uint32(kr))) = uint16(vw)
	wN = 1
c0:
	*(*int32)(unsafe.Add(a, uint32(ak))) = wN
	am = 0
e:
	if am != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 6
	Jo = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Jo
	Jp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ey = F + Jp<<1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	wO = 0
	dv = m.G0
	x = dv + -64
	hA = 0
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = hA
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = hA
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = hA
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = hA
	if b9 != 0 {
		goto c2
	}
	JF = *(*int32)(unsafe.Add(a, uint32(ap)))
	a2 = JF
c3:
	a3 = 0
	JG = int32(*(*uint16)(unsafe.Add(a, uint32(x)+60)))
	if JG != 0 {
		goto c4
	}
	JH = int32(*(*uint16)(unsafe.Add(a, uint32(x)+58)))
	if JH != 0 {
		goto c5
	}
	JI = int32(*(*uint16)(unsafe.Add(a, uint32(x)+56)))
	if JI != 0 {
		goto c6
	}
	JJ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+54)))
	if JJ != 0 {
		goto c7
	}
	JK = int32(*(*uint16)(unsafe.Add(a, uint32(x)+52)))
	if JK != 0 {
		goto c8
	}
	JL = int32(*(*uint16)(unsafe.Add(a, uint32(x)+50)))
	if JL != 0 {
		goto c9
	}
	JM = int32(*(*uint16)(unsafe.Add(a, uint32(x)+48)))
	if JM != 0 {
		goto da
	}
	JN = int32(*(*uint16)(unsafe.Add(a, uint32(x)+46)))
	if JN != 0 {
		goto db
	}
	JO = int32(*(*uint16)(unsafe.Add(a, uint32(x)+44)))
	if JO != 0 {
		goto dc
	}
	JP = int32(*(*uint16)(unsafe.Add(a, uint32(x)+42)))
	if JP != 0 {
		goto dd
	}
	JQ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+40)))
	if JQ != 0 {
		goto de
	}
	JR = int32(*(*uint16)(unsafe.Add(a, uint32(x)+38)))
	if JR != 0 {
		goto df
	}
	JS = int32(*(*uint16)(unsafe.Add(a, uint32(x)+36)))
	if JS != 0 {
		goto dg
	}
	JT = int32(*(*uint16)(unsafe.Add(a, uint32(x)+34)))
	if JT != 0 {
		goto dh
	}
	kW = *(*int32)(unsafe.Add(a, uint32(A)))
	w2 = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = kW + w2
	w3 = 320
	*(*uint16)(unsafe.Add(a, uint32(kW))) = uint16(w3)
	w4 = 0
	*(*uint16)(unsafe.Add(a, uint32(kW)+2)) = uint16(w4)
	kX = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = kX + w2
	*(*uint16)(unsafe.Add(a, uint32(kX)+2)) = uint16(w4)
	*(*uint16)(unsafe.Add(a, uint32(kX))) = uint16(w3)
	yk = 1
di:
	*(*int32)(unsafe.Add(a, uint32(ap))) = yk
	an = 0
f:
	if an != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16199
	if l != 6 {
		yl = dn
		ym = do
		yn = dp
		yo = dq
		yp = 0
		goto T
	}
	y = f
	H = l
	D = 0
	L = dn
	N = do
	z = c
	E = dp
	O = dq
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
al:
	if uint32(cs) <= 18 {
		goto dk
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aj
	je = 0
	df = m.G0
	v = df + -64
	hy = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = hy
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = hy
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = hy
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = hy
	dg = F
	sR = je
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = df + -32
	HH = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	b4 = 1
	sS = fM + HH<<(uint(b4)%32)
	HI = int32(*(*uint16)(unsafe.Add(a, uint32(sS))))
	HJ = HI + b4
	*(*uint16)(unsafe.Add(a, uint32(sS))) = uint16(HJ)
	HK = int32(*(*uint16)(unsafe.Add(a, uint32(dg+2))))
	sT = HK<<(uint(b4)%32) + fM
	HL = int32(*(*uint16)(unsafe.Add(a, uint32(sT))))
	HM = HL + b4
	*(*uint16)(unsafe.Add(a, uint32(sT))) = uint16(HM)
	sU = 4
	HN = int32(*(*uint16)(unsafe.Add(a, uint32(dg+sU))))
	sV = HN<<(uint(b4)%32) + fM
	HO = int32(*(*uint16)(unsafe.Add(a, uint32(sV))))
	HP = HO + b4
	*(*uint16)(unsafe.Add(a, uint32(sV))) = uint16(HP)
	HQ = int32(*(*uint16)(unsafe.Add(a, uint32(dg+6))))
	sW = HQ<<(uint(b4)%32) + fM
	HR = int32(*(*uint16)(unsafe.Add(a, uint32(sW))))
	HS = HR + b4
	*(*uint16)(unsafe.Add(a, uint32(sW))) = uint16(HS)
	jf = sR + sU
	if 16 != jf {
		dg = dg + 8
		sR = jf
		goto dm
	}
	jg = F + jf<<1
	sX = 3
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HT = int32(*(*uint16)(unsafe.Add(a, uint32(jg))))
	jh = 1
	sY = df + -32 + HT<<(uint(jh)%32)
	HU = int32(*(*uint16)(unsafe.Add(a, uint32(sY))))
	HV = HU + jh
	*(*uint16)(unsafe.Add(a, uint32(sY))) = uint16(HV)
	sZ = sX - jh
	if sZ != 0 {
		jg = jg + 2
		sX = sZ
		goto dn
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+62)))
	if s1 == 0 {
		goto do
	}
	ar = 15
	aY = s1
i:
	if uint32(s0) < uint32(ar) {
		goto dp
	}
	jl = ar
dq:
	jm = df + -32 | 2
	jn = 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ia = int32(*(*uint16)(unsafe.Add(a, uint32(jm))))
	if Ia != 0 {
		fN = jn
		goto ds
	}
	s5 = jn + 1
	if ar != s5 {
		jm = jm + 2
		jn = s5
		goto dr
	}
	fN = ar
ds:
	if uint32(fN) < uint32(jl) {
		goto dt
	}
	s6 = fN
du:
	em = ar
	s7 = fN
	jo = aY
	bJ = s6
	s8 = 1
dv:
	aO = -1
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if 2 < uint32(fO) {
		al = aO
		goto d
	}
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	ta = (4-fO<<1)&65534 - s9
	if ta < 0 {
		al = aO
		goto d
	}
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	tc = ta<<1 - tb
	if tc < 0 {
		al = aO
		goto d
	}
	td = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	te = tc<<1 - td
	if te < 0 {
		al = aO
		goto d
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	tg = te<<1 - tf
	if tg < 0 {
		al = aO
		goto d
	}
	th = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	ti = tg<<1 - th
	if ti < 0 {
		al = aO
		goto d
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	tk = ti<<1 - tj
	if tk < 0 {
		al = aO
		goto d
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	tm = tk<<1 - tl
	if tm < 0 {
		al = aO
		goto d
	}
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	to = tm<<1 - tn
	if to < 0 {
		al = aO
		goto d
	}
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	tq = to<<1 - tp
	if tq < 0 {
		al = aO
		goto d
	}
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	ts = tq<<1 - tr
	if ts < 0 {
		al = aO
		goto d
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	tu = ts<<1 - tt
	if tu < 0 {
		al = aO
		goto d
	}
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	tw = tu<<1 - tv
	if tw < 0 {
		al = aO
		goto d
	}
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	ty = tw<<1 - tx
	if ty < 0 {
		al = aO
		goto d
	}
	tz = ty << 1
	if 1|s8 != 0 {
		goto dw
	}
	tA = 0
dx:
	if base.B2i32(uint32(tz) < uint32(jo))|tA != 0 {
		al = aO
		goto d
	}
	tB = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(tB)
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(fO)
	tC = fO + s9
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(tC)
	tD = tC + tb
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(tD)
	tE = tD + td
	*(*uint16)(unsafe.Add(a, uint32(v)+10)) = uint16(tE)
	tF = tE + tf
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(tF)
	tG = tF + th
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(tG)
	tH = tG + tj
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(tH)
	tI = tH + tl
	*(*uint16)(unsafe.Add(a, uint32(v)+18)) = uint16(tI)
	tJ = tI + tn
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(tJ)
	tK = tJ + tp
	*(*uint16)(unsafe.Add(a, uint32(v)+22)) = uint16(tK)
	tL = tK + tr
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(tL)
	tM = tL + tt
	*(*uint16)(unsafe.Add(a, uint32(v)+26)) = uint16(tM)
	tN = tM + tv
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(tN)
	Ib = tN + tx
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(Ib)
	fP = F
	fQ = tB
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	if tO != 0 {
		goto dz
	}
dA:
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(fP+2))))
	if tR != 0 {
		goto dB
	}
dC:
	fS = fQ + 2
	if 18 != fS {
		fP = fP + 4
		fQ = fS
		goto dy
	}
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(F+fS<<1))))
	if tU == 0 {
		goto dD
	}
	jq = 1
	tV = v + tU<<(uint(jq)%32)
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(tV))))
	If = tW + jq
	*(*uint16)(unsafe.Add(a, uint32(tV))) = uint16(If)
	*(*uint16)(unsafe.Add(a, uint32(P+tW<<(uint(jq)%32)))) = uint16(fS)
dD:
	bc = 0
	switch je {
	case 0:
		goto dE
	case 1:
		goto dF
	case 2:
		goto dG
	default:
		dh = bc
		fT = bc
		fU = bc
		fV = bc
		fW = bc
	}
v:
	tX = 1
	tY = tX << (uint(bJ) % 32)
	Ig = *(*int32)(unsafe.Add(a, uint32(A)))
	jr = 0
	tZ = s7
	t0 = jr
	en = jr
	t1 = bJ
	t2 = -1
	js = tY
	fX = Ig
	t3 = jr
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = int32(1) << (uint(t1) % 32)
	ct = tZ
	eo = t0
	fY = t3
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t4 = 1
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(P+fY<<(uint(t4)%32)))))
	if uint32(fZ+t4) < uint32(dh) {
		ju = fZ
		jv = 0
		goto an
	}
	if uint32(fZ) < uint32(dh) {
		goto dI
	}
	t5 = (fZ - dh) << 1
	Ih = int32(*(*uint16)(unsafe.Add(a, uint32(fT+t5))))
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(t5+fU))))
	ju = Ih
	jv = Ii
an:
	jw = 2
	jx = ct - en
	jy = int32(-1) << (uint(jx) % 32)
	t6 = jt
	ep = fX + (int32(uint32(eo)>>(uint(en)%32))<<(uint(jw)%32) + int32(int64(jt)+int64(jy))<<(uint(jw)%32))
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(jv)
	*(*uint16)(unsafe.Add(a, uint32(ep+2))) = uint16(ju)
	*(*uint8)(unsafe.Add(a, uint32(ep+1))) = uint8(jx)
	t7 = int32(int64(t6) + int64(jy))
	if t7 != 0 {
		t6 = t7
		ep = ep + jy<<(uint(jw)%32)
		goto dJ
	}
	t8 = 1
	di = t8 << (uint(ct-t8) % 32)
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di&eo != 0 {
		di = int32(uint32(di) >> 1)
		goto dK
	}
	jz = 1
	t9 = df + -32 + ct<<(uint(jz)%32)
	Ij = int32(*(*uint16)(unsafe.Add(a, uint32(t9))))
	ua = Ij - jz
	*(*uint16)(unsafe.Add(a, uint32(t9))) = uint16(ua)
	if di != 0 {
		goto dL
	}
	cu = 0
dM:
	f0 = fY + 1
	if ua&65535 == 0 {
		goto dN
	}
	bK = ct
dO:
	if uint32(bK) <= uint32(bJ) {
		ct = bK
		eo = cu
		fY = f0
		goto am
	}
	jA = cu & (tY - tX)
	if jA == t2 {
		ct = bK
		eo = cu
		fY = f0
		goto am
	}
	if en != 0 {
		goto dP
	}
	eq = bJ
dQ:
	uc = bK - eq
	ud = int32(1) << (uint(uc) % 32)
	if uint32(bK) < uint32(em) {
		goto dR
	}
	ui = ud
	jE = uc
dS:
	jF = ui + js
	if fW&base.B2i32(852 < uint32(jF))|fV&base.B2i32(592 < uint32(jF)) != 0 {
		al = 1
		goto d
	}
	uj = *(*int32)(unsafe.Add(a, uint32(A)))
	jG = 2
	jH = uj + jA<<(uint(jG)%32)
	*(*uint8)(unsafe.Add(a, uint32(jH)+1)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(jH))) = uint8(jE)
	uk = fX + jt<<(uint(jG)%32)
	In = int32(uint32(uk-uj) >> (uint(jG) % 32))
	*(*uint16)(unsafe.Add(a, uint32(jH)+2)) = uint16(In)
	tZ = bK
	t0 = cu
	en = eq
	t1 = jE
	t2 = jA
	js = jF
	fX = uk
	t3 = f0
	goto dH
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16207
	a9 = sE
	bb = sF
	od = sG
	b1 = sH
	dS = sI
	cV = sJ
	goto aa
ap:
	sD = 0
	sE = sD
	sF = c8
	sG = sy
	sH = c7
	sI = sD
	sJ = j
	goto ao
dT:
	sC = 16206
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sC
	r = b2 & -8
	s = c2
	p = sC
	t = ed
	u = int32(uint32(ee) >> (uint(b2&7) % 32))
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16192
	ns = f
	nt = l
	nu = e
	nv = d
	hh = c
	nw = g
	nx = h
	ny = j
	nz = k
	nA = n
	nB = o
	nC = i
	nD = F
	nE = aj
	nF = aJ
	nG = P
	nH = A
	nI = q
	nJ = ak
	nK = aK
	nL = ap
	nM = aL
	goto u
bh:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iy == 0 {
		goto dV
	}
	if 31 < uint32(e) {
		goto dW
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	iz = e + 8
	qM = 1
	qN = d + qM
	qO = g - qM
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	iA = int32(int64(GF<<(uint(e)%32)) + int64(h))
	if 23 < uint32(e) {
		goto dX
	}
	if qO == 0 {
		goto dY
	}
	iB = e + 16
	qP = 2
	qQ = d + qP
	qR = g - qP
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	iC = int32(int64(GG<<(uint(iz)%32)) + int64(iA))
	if 15 < uint32(e) {
		goto dZ
	}
	if qR == 0 {
		goto d0
	}
	iD = e + 24
	qS = 3
	qT = d + qS
	qU = g - qS
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	iE = int32(int64(GH<<(uint(iB)%32)) + int64(iC))
	if 7 < uint32(e) {
		goto d1
	}
	if qU == 0 {
		goto d2
	}
	qV = 4
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ej = e | 32
	c7 = g - qV
	b3 = int32(int64(GI<<(uint(iD)%32)) + int64(iE))
	c8 = d + qV
p:
	aW = o - j
	GJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aW + GJ
	GK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = GK + aW
	qW = iy & 4
	if base.B2i32(qW == 0)|base.B2i32(j == o) != 0 {
		goto d3
	}
	cr = k - aW
	iF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	GL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if GL != 0 {
		goto d4
	}
	c9 = iF & 65535
	da = int32(uint32(iF) >> 16)
	if aW == 1 {
		goto d5
	}
	if cr != 0 {
		goto d6
	}
	sw = 1
d7:
	i5 = sw
aq:
	i6 = i5
d8:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = i6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i6
	sx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sy = sx
	sz = sx & 4
d9:
	if sz == 0 {
		goto ap
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sA = 16711935
	Hz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Hz != 0 {
		goto ea
	}
	sB = base.I32_rotr(b3, int32(24))&sA | base.I32_rotr(b3&sA, int32(8))
eb:
	if Hy == sB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8608187
	HA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = ej
	s = c8
	p = HA
	t = c7
	u = b3
	ai = j
	e = r
	d = s
	G = p
	g = t
	h = u
	o = ai
	goto a
bg:
	if j == 0 {
		Co = f
		Cp = l
		Cq = e
		Cr = d
		Cs = c
		Ct = g
		Cu = h
		Cv = k
		Cw = n
		Cx = o
		Cy = i
		Cz = q
		goto ah
	}
	GE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(GE)
	qK = 16200
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qK
	qL = 1
	p = qK
	ag = j - qL
	ah = k + qL
	G = p
	j = ag
	k = ah
	goto a
ar:
	it = ir<<1 + 9637488
	c6 = qz
	ei = qA
	qD = ir
	fE = qB
	fF = qC
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c6) <= 2 {
		goto ed
	}
	qF = c6
	iu = ei
	iv = fE
	iw = fF
ee:
	qG = 1
	ix = qD + qG
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ix
	GC = int32(*(*uint16)(unsafe.Add(a, uint32(it))))
	GD = iw & 7
	*(*uint16)(unsafe.Add(a, uint32(F+GC<<(uint(qG)%32)))) = uint16(GD)
	qH = 3
	qI = qF - qH
	qJ = int32(uint32(iw) >> (uint(qH) % 32))
	if ix != is {
		it = it + 2
		c6 = qI
		ei = iu
		qD = ix
		fE = iv
		fF = qJ
		goto ec
	}
	i7 = qI
	i8 = iu
	cs = is
	i9 = iv
	ja = qJ
	goto al
bc:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	qy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uint32(qy) <= uint32(iq) {
		i7 = e
		i8 = d
		cs = iq
		i9 = g
		ja = h
		goto al
	}
	qz = e
	qA = d
	ir = iq
	qB = g
	qC = h
	is = qy
	goto ar
w:
	qq = 31
	qr = c5 & qq
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = qr + 257
	qs = int32(uint32(c5)>>5) & qq
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = qs + 1
	qt = int32(uint32(c5)>>10)&15 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = qt
	qu = 14
	qv = ip - qu
	qw = int32(uint32(c5) >> (uint(qu) % 32))
	if base.B2i32(uint32(qs) < 30)&base.B2i32(uint32(qr) <= 29) == 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16197
	qx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = qx
	qz = qv
	qA = fC
	ir = qx
	qB = fD
	qC = qw
	is = qt
	goto ar
eg:
	if o1 == 0 {
		goto eh
	}
	qp = 2
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ip = e | 16
	fC = d + qp
	fD = g - qp
	c5 = int32(int64(Gz<<(uint(hC)%32)) + int64(hD))
	goto w
S:
	in = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if in != 0 {
		goto ei
	}
	qo = 16191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qo
	r = fA
	s = eh
	p = qo
	t = c4
	u = fB
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16195
	fA = qk
	eh = ql
	c4 = qm
	fB = qn
	goto S
ba:
	ig = int32(uint32(h) >> (uint(e&7) % 32))
	c3 = e & -8
	if 31 < uint32(e) {
		co = d
		cp = g
		cq = ig
		eg = c3
		goto q
	}
	if g == 0 {
		goto ej
	}
	ih = c3 + 8
	p9 = 1
	qa = d + p9
	qb = g - p9
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ii = int32(int64(Gs<<(uint(c3)%32)) + int64(ig))
	if 23 < uint32(e) {
		goto ek
	}
	if qb == 0 {
		goto el
	}
	ij = c3 + 16
	qc = 2
	qd = d + qc
	qe = g - qc
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ik = int32(int64(Gt<<(uint(ih)%32)) + int64(ii))
	if 15 < uint32(e) {
		goto em
	}
	if qe == 0 {
		goto en
	}
	il = c3 + 24
	qf = 3
	qg = d + qf
	qh = g - qf
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	im = int32(int64(Gu<<(uint(ij)%32)) + int64(ik))
	if 7 < uint32(e) {
		goto eo
	}
	if qh == 0 {
		goto ep
	}
	qi = 4
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	co = d + qi
	cp = g - qi
	cq = int32(int64(Gv<<(uint(il)%32)) + int64(im))
	eg = 32
q:
	qj = cq & 65535
	if qj != int32(uint32(cq^-1)>>16) {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16194
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = qj
	fz = 0
	if l != 6 {
		qk = fz
		ql = co
		qm = cp
		qn = fz
		goto R
	}
	y = f
	H = l
	D = n
	L = fz
	N = co
	z = c
	E = cp
	O = fz
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
Q:
	Gp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Gp != 0 {
		goto dT
	}
	if uint32(b2) <= 2 {
		goto er
	}
	ia = b2
	ib = c2
	ic = ed
	ef = ee
es:
	id = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ef & id
	switch int32(uint32(ef)>>(uint(id)%32))&3 - id {
	case 0:
		goto et
	case 1:
		goto eu
	case 2:
		goto ev
	default:
		ie = 16193
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ie
ew:
	p8 = 3
	Gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = ia - p8
	s = ib
	p = Gr
	t = ic
	u = int32(uint32(ef) >> (uint(p8) % 32))
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
P:
	if 2 <= uint32(aK) {
		b2 = h6
		c2 = h7
		ed = h8
		ee = h9
		goto Q
	}
	y = f
	H = l
	D = n
	L = h6
	N = h7
	z = c
	E = h8
	O = h9
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
O:
	Gn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Gn == 0 {
		goto ex
	}
	p5 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = p5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16191
	h6 = h3
	h7 = h4
	h8 = fy
	h9 = h5
	goto P
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16190
	p2 = 16711935
	p3 = base.I32_rotr(c1, int32(24))&p2 | base.I32_rotr(c1&p2, int32(8))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = p3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p3
	p4 = 0
	h3 = p4
	h4 = eb
	fy = ec
	h5 = p4
	goto O
ey:
	pS = e + 8
	if o4 == 0 {
		goto ez
	}
	pT = 2
	pU = d + pT
	pV = g - pT
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h1 = int32(int64(Gk<<(uint(pS)%32)) + int64(hE))
	if 15 < uint32(e) {
		goto eA
	}
	pW = e + 16
	if pV == 0 {
		goto eB
	}
	pX = 3
	pY = d + pX
	pZ = g - pX
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h2 = int32(int64(Gl<<(uint(pW)%32)) + int64(h1))
	if 7 < uint32(e) {
		goto eC
	}
	p0 = e + 24
	if pZ == 0 {
		goto eD
	}
	p1 = 4
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eb = d + p1
	ec = g - p1
	c1 = int32(int64(Gm<<(uint(p0)%32)) + int64(h2))
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ea
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pQ != 0 {
		goto eE
	}
eF:
	pR = 0
	if hY&512 == pR {
		goto at
	}
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Gh&4 == 0 {
		goto at
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(ea)
	Gi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Gj = Fn2122(m, Gi, i+12, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Gj
at:
	C4 = pR
	C5 = hZ
	C6 = h0
	C7 = 0
	goto af
au:
	if fx == 0 {
		goto eG
	}
	pL = 1
	pM = c0 + pL
	pN = fx - pL
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	hX = int32(int64(Gf<<(uint(d9)%32)) + int64(hW))
	if 7 < uint32(d9) {
		goto eH
	}
	pO = d9 + 8
	if pN == 0 {
		goto eI
	}
	pP = 2
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+1)))
	hY = hV
	hZ = c0 + pP
	h0 = fx - pP
	ea = int32(int64(Gg<<(uint(pO)%32)) + int64(hX))
	goto x
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hU&1024 == 0 {
		goto eJ
	}
	if 15 < uint32(e) {
		hY = hU
		hZ = d
		h0 = g
		ea = h
		goto x
	}
	hV = hU
	d9 = e
	c0 = d
	hW = h
	fx = g
	goto au
y:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hT != 0 {
		goto eK
	}
eL:
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Gb&2 == 0 {
		goto av
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Gc&4 == 0 {
		goto av
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(d8)
	Gd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Ge = Fn2122(m, Gd, i+12, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Ge
av:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16184
	fw = 0
	pK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if pK&1024 != 0 {
		hV = pK
		d9 = fw
		c0 = fu
		hW = fw
		fx = fv
		goto au
	}
	CZ = fu
	C0 = fw
	C1 = fv
	C2 = fw
	goto ag
aw:
	if ft == 0 {
		U = f
		V = l
		W = d7
		X = cZ
		Y = c
		Z = hR
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	pF = 1
	pG = cZ + pF
	pH = ft - pF
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	hS = int32(int64(F9<<(uint(d7)%32)) + int64(hR))
	if 7 < uint32(d7) {
		goto eM
	}
	pI = d7 + 8
	if pH == 0 {
		goto eN
	}
	pJ = 2
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+1)))
	fu = cZ + pJ
	fv = ft - pJ
	d8 = int32(int64(Ga<<(uint(pI)%32)) + int64(hS))
	goto y
a7:
	if 15 < uint32(e) {
		fu = d
		fv = g
		d8 = h
		goto y
	}
	d7 = e
	cZ = d
	ft = g
	hR = h
	goto aw
m:
	pD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pD != 0 {
		goto eO
	}
eP:
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if F5&2 == 0 {
		goto ax
	}
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if F6&4 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cY
	F7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	F8 = Fn2122(m, F7, i+12, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F8
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16183
	pE = 0
	d7 = pE
	cZ = d5
	ft = d6
	hR = pE
	goto aw
ay:
	if cX == 0 {
		U = f
		V = l
		W = bH
		X = bo
		Y = c
		Z = hN
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	pq = 1
	pr = bo + pq
	ps = cX - pq
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	hO = int32(int64(F1<<(uint(bH)%32)) + int64(hN))
	if 23 < uint32(bH) {
		goto eQ
	}
	pt = bH + 8
	if ps == 0 {
		goto eR
	}
	pu = 2
	pv = bo + pu
	pw = cX - pu
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	hP = int32(int64(F2<<(uint(pt)%32)) + int64(hO))
	if 15 < uint32(bH) {
		goto eS
	}
	px = bH + 16
	if pw == 0 {
		goto eT
	}
	py = 3
	pz = bo + py
	pA = cX - py
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	hQ = int32(int64(F3<<(uint(px)%32)) + int64(hP))
	if 7 < uint32(bH) {
		goto eU
	}
	pB = bH + 24
	if pA == 0 {
		goto eV
	}
	pC = 4
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+3)))
	d5 = bo + pC
	d6 = cX - pC
	cY = int32(int64(F4<<(uint(pB)%32)) + int64(hQ))
	goto m
a6:
	if 31 < uint32(e) {
		d5 = d
		d6 = g
		cY = h
		goto m
	}
	bH = e
	bo = d
	cX = g
	hN = h
	goto ay
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	if bn&255 != 8 {
		goto eW
	}
	if bn&57344 != 0 {
		goto eX
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pn != 0 {
		goto eY
	}
eZ:
	if bn&512 == 0 {
		goto az
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if FX&4 == 0 {
		goto az
	}
	po = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(po)
	FY = int32(uint32(bn) >> (uint(po) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(FY)
	FZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	F0 = Fn2122(m, FZ, i+12, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F0
az:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16182
	pp = 0
	bH = pp
	bo = d3
	cX = d4
	hN = pp
	goto ay
e0:
	if o7 == 0 {
		goto e1
	}
	pm = 2
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	fs = e | 16
	d3 = d + pm
	d4 = g - pm
	bn = int32(int64(FU<<(uint(hF)%32)) + int64(hG))
	goto z
a4:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hH == 0 {
		goto dU
	}
	if 16 <= uint32(e) {
		d2 = e
		cm = d
		cn = g
		bm = h
		goto aA
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	hI = e + 8
	o8 = 1
	o9 = d + o8
	pa = g - o8
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hJ = int32(int64(FL<<(uint(e)%32)) + int64(h))
	if 7 < uint32(e) {
		goto e2
	}
	if pa == 0 {
		goto e3
	}
	pb = 2
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	d2 = e | 16
	cm = d + pb
	cn = g - pb
	bm = int32(int64(FM<<(uint(hI)%32)) + int64(hJ))
aA:
	pc = 0
	if base.B2i32(hH&2 == pc)|base.B2i32(bm != 35615) == pc {
		goto e4
	}
	pf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pf != 0 {
		goto e5
	}
e6:
	pg = 8
	FQ = base.I32_rem_u_s(bm<<(uint(pg)%32)&65280+int32(uint32(bm)>>(uint(pg)%32)), int32(31))
	ph = 0
	if base.B2i32(FQ == ph)&(hH&1) == ph {
		goto e7
	}
	if bm&15 != 8 {
		goto e8
	}
	pi = int32(uint32(bm) >> 4)
	hK = pi & 15
	if uint32(hK) <= 7 {
		goto e9
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8636765
	FT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = d2 - 4
	s = cm
	p = FT
	t = cn
	u = pi
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
a5:
	if 16 <= uint32(e) {
		fs = e
		d3 = d
		d4 = g
		bn = h
		goto z
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	hF = e + 8
	o5 = 1
	o6 = d + o5
	o7 = g - o5
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hG = int32(int64(FK<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 7 {
		goto e0
	}
	fs = hF
	d3 = o6
	d4 = o7
	bn = hG
	goto z
a9:
	if 32 <= uint32(e) {
		eb = d
		ec = g
		c1 = h
		goto l
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	o2 = 1
	o3 = d + o2
	o4 = g - o2
	FJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hE = int32(int64(FJ<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 23 {
		goto ey
	}
	eb = o3
	ec = o4
	c1 = hE
	goto l
bb:
	if 14 <= uint32(e) {
		ip = e
		fC = d
		fD = g
		c5 = h
		goto w
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	hC = e + 8
	oZ = 1
	o0 = d + oZ
	o1 = g - oZ
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hD = int32(int64(FI<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 5 {
		goto eg
	}
	ip = hC
	fC = o0
	fD = o1
	c5 = hD
	goto w
bi:
	FH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = e
	bb = d
	od = FH
	b1 = g
	dS = h
	cV = o
	goto aa
bd:
	FG = *(*int32)(unsafe.Add(a, uint32(c)+116))
	jJ = e
	jK = d
	jL = g
	jM = h
	jN = FG
	dj = n
	goto ak
be:
	FF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	mm = f
	mn = l
	dF = e
	e0 = d
	bC = c
	dG = g
	g3 = h
	cf = FF
	mo = j
	mp = k
	mq = n
	mr = o
	ms = i
	A9 = F
	Ba = aj
	Bb = aJ
	Bc = P
	Bd = A
	mt = q
	Be = ak
	Bf = aK
	Bg = ap
	Bh = aL
	goto aj
bf:
	FE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m2 = f
	m3 = l
	dK = e
	fc = d
	cg = c
	dL = g
	g7 = h
	ch = FE
	m4 = j
	m5 = k
	m6 = n
	m7 = o
	m8 = i
	B3 = F
	B4 = aj
	B5 = aJ
	B6 = P
	B7 = A
	m9 = q
	B8 = ak
	B9 = aK
	Ca = ap
	Cb = aL
	goto ai
e2:
	d2 = hI
	cm = o9
	cn = pa
	bm = hJ
	goto aA
e3:
	y = f
	H = l
	D = n
	L = hI
	N = o9
	z = c
	E = 0
	O = hJ
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
e4:
	FN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if FN == 0 {
		goto fb
	}
fc:
	fr = 0
	m.StepsLeft = b - 1
	pd = Fn2122(m, fr, fr, fr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pd
	FO = 35615
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(FO)
	m.StepsLeft = b - 1
	FP = Fn2122(m, pd, i+12, 2)
	a = m.M
	b = m.StepsLeft
	pe = 16181
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pe
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = FP
	r = 0
	s = cm
	p = pe
	t = cn
	u = fr
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
fb:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 15
	goto fc
e5:
	*(*int32)(unsafe.Add(a, uint32(pf)+48)) = -1
	goto e6
e7:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8608141
	FR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = d2
	s = cm
	p = FR
	t = cn
	u = bm
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8709752
	FS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = d2
	s = cm
	p = FS
	t = cn
	u = bm
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
fd:
	if hL == 0 {
		goto fe
	}
ff:
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = pk
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = int32(256) << (uint(hK) % 32)
	pl = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = pl
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pl
	if bm&8192 != 0 {
		goto fg
	}
	hM = 16191
fh:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hM
	r = pk
	s = cm
	p = hM
	t = cn
	u = 0
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
e9:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pj = hK + 8
	if base.B2i32(hL == 0)|base.B2i32(uint32(pj) <= uint32(hL)) != 0 {
		goto fd
	}
	goto fa
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pj
	goto ff
fg:
	hM = 16189
	goto fh
e1:
	y = f
	H = l
	D = n
	L = hF
	N = o6
	z = c
	E = 0
	O = hG
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eW:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8709752
	FV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fs
	s = d3
	p = FV
	t = d4
	u = bn
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
eX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8450765
	FW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fs
	s = d3
	p = FW
	t = d4
	u = bn
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
eY:
	*(*int32)(unsafe.Add(a, uint32(pn))) = int32(uint32(bn)>>8) & 1
	goto eZ
eQ:
	d5 = pr
	d6 = ps
	cY = hO
	goto m
eR:
	y = f
	H = l
	D = n
	L = pt
	N = pr
	z = c
	E = 0
	O = hO
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eS:
	d5 = pv
	d6 = pw
	cY = hP
	goto m
eT:
	y = f
	H = l
	D = n
	L = px
	N = pv
	z = c
	E = 0
	O = hP
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eU:
	d5 = pz
	d6 = pA
	cY = hQ
	goto m
eV:
	U = f
	V = l
	W = pB
	X = pz
	Y = c
	Z = hQ
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
eO:
	*(*int32)(unsafe.Add(a, uint32(pD)+4)) = cY
	goto eP
eM:
	fu = pG
	fv = pH
	d8 = hS
	goto y
eN:
	U = f
	V = l
	W = pI
	X = pG
	Y = c
	Z = hS
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
eK:
	*(*int32)(unsafe.Add(a, uint32(hT)+12)) = int32(uint32(d8) >> 8)
	*(*int32)(unsafe.Add(a, uint32(hT)+8)) = d8 & 255
	goto eL
eJ:
	CZ = d
	C0 = e
	C1 = g
	C2 = h
	goto ag
eG:
	y = f
	H = l
	D = n
	L = d9
	N = c0
	z = c
	E = 0
	O = hW
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eH:
	hY = hV
	hZ = pM
	h0 = pN
	ea = hX
	goto x
eI:
	U = f
	V = l
	W = pO
	X = pM
	Y = c
	Z = hX
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
eE:
	*(*int32)(unsafe.Add(a, uint32(pQ)+20)) = ea
	goto eF
ez:
	y = f
	H = l
	D = n
	L = pS
	N = o3
	z = c
	E = 0
	O = hE
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eA:
	eb = pU
	ec = pV
	c1 = h1
	goto l
eB:
	y = f
	H = l
	D = n
	L = pW
	N = pU
	z = c
	E = 0
	O = h1
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eC:
	eb = pY
	ec = pZ
	c1 = h2
	goto l
eD:
	U = f
	V = l
	W = p0
	X = pY
	Y = c
	Z = h2
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
ex:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(f))) = h4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h5
	Go = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Go + (q - fy)
	bi = i
	bj = 2
	goto j
er:
	if ed == 0 {
		U = f
		V = l
		W = b2
		X = c2
		Y = c
		Z = ee
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	p6 = 1
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	ia = b2 | 8
	ib = c2 + p6
	ic = ed - p6
	ef = int32(int64(Gq<<(uint(b2)%32)) + int64(ee))
	goto es
ev:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8663447
	ie = 16209
	goto as
eu:
	ie = 16196
	goto as
et:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 21474836489
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 9635312
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9637360
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16199
	if l != 6 {
		goto ew
	}
	p7 = 3
	y = f
	H = l
	D = n
	L = ia - p7
	N = ib
	z = c
	E = ic
	O = int32(uint32(ef) >> (uint(p7) % 32))
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
ej:
	y = f
	H = l
	D = n
	L = c3
	N = d
	z = c
	E = 0
	O = ig
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
ek:
	co = qa
	cp = qb
	cq = ii
	eg = ih
	goto q
el:
	y = f
	H = l
	D = n
	L = ih
	N = qa
	z = c
	E = 0
	O = ii
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
em:
	co = qd
	cp = qe
	cq = ik
	eg = ij
	goto q
en:
	y = f
	H = l
	D = n
	L = ij
	N = qd
	z = c
	E = 0
	O = ik
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eo:
	co = qg
	cp = qh
	cq = im
	eg = il
	goto q
ep:
	y = f
	H = l
	D = n
	L = il
	N = qg
	z = c
	E = 0
	O = im
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8488065
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = eg
	s = co
	p = Gw
	t = cp
	u = cq
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
ei:
	if uint32(in) < uint32(c4) {
		goto fi
	}
	io = c4
fj:
	if uint32(io) < uint32(j) {
		goto fk
	}
	bI = j
fl:
	if bI == 0 {
		goto fm
	}
	if bI != 0 {
		goto fn
	}
fo:
	Gx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Gx - bI
	Gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fA
	s = bI + eh
	p = Gy
	t = c4 - bI
	u = fB
	ag = j - bI
	ah = bI + k
	e = r
	d = s
	G = p
	g = t
	h = u
	j = ag
	k = ah
	goto a
fi:
	io = in
	goto fj
fk:
	bI = io
	goto fl
fm:
	y = f
	H = l
	D = n
	L = fA
	N = eh
	z = c
	E = c4
	O = fB
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
fn:
	base.MemoryCopy(m, k, eh, bI)
	goto fo
eh:
	y = f
	H = l
	D = n
	L = hC
	N = o0
	z = c
	E = 0
	O = hD
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
ef:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8486010
	GA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = qv
	s = fC
	p = GA
	t = fD
	u = qw
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
ed:
	if fE == 0 {
		U = f
		V = l
		W = c6
		X = ei
		Y = c
		Z = fF
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	qE = 1
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	qF = c6 | 8
	iu = ei + qE
	iv = fE - qE
	iw = int32(int64(GB<<(uint(c6)%32)) + int64(fF))
	goto ee
dV:
	sE = e
	sF = d
	sG = 0
	sH = g
	sI = h
	sJ = o
	goto ao
dW:
	ej = e
	c7 = g
	b3 = h
	c8 = d
	goto p
dX:
	ej = iz
	c7 = qO
	b3 = iA
	c8 = qN
	goto p
dY:
	y = f
	H = l
	D = n
	L = iz
	N = qN
	z = c
	E = 0
	O = iA
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
dZ:
	ej = iB
	c7 = qR
	b3 = iC
	c8 = qQ
	goto p
d0:
	y = f
	H = l
	D = n
	L = iB
	N = qQ
	z = c
	E = 0
	O = iC
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
d1:
	ej = iD
	c7 = qU
	b3 = iE
	c8 = qT
	goto p
d2:
	y = f
	H = l
	D = n
	L = iD
	N = qT
	z = c
	E = 0
	O = iE
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
d3:
	sy = iy
	sz = qW
	goto d9
d4:
	m.StepsLeft = b - 1
	GM = Fn2122(m, iF, cr, aW)
	a = m.M
	b = m.StepsLeft
	i6 = GM
	goto d8
d5:
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	iG = c9 + GN
	if 65520 < uint32(iG) {
		goto fp
	}
	iH = iG
fq:
	qX = iH + da
	qY = qX << 16
	if 65520 < uint32(qX) {
		goto fr
	}
	qZ = qY
fs:
	i5 = qZ | iH
	goto aq
fp:
	iH = iG - 65521
	goto fq
fr:
	qZ = qY + 983040
	goto fs
d6:
	if 16 <= uint32(aW) {
		goto ft
	}
	if aW == 0 {
		el = c9
		iW = da
		goto aB
	}
	rO = aW & 3
	if rO == 0 {
		goto fu
	}
	rP = aW
	iQ = cr
	rQ = c9
	rR = da
	rS = rO
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = 1
	rT = iQ + iR
	rU = rP - iR
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iS = rQ + Hl
	rV = iS + rR
	rW = rS - iR
	if rW != 0 {
		rP = rU
		iQ = rT
		rQ = iS
		rR = rV
		rS = rW
		goto fv
	}
	rX = rU
	rY = rT
	iT = iS
	iU = rV
fw:
	if uint32(aW) < 4 {
		el = iT
		iW = iU
		goto aB
	}
	rZ = rX
	dc = rY
	r0 = iT
	r1 = iU
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	r2 = r0 + Hm
	Hn = int32(*(*uint8)(unsafe.Add(a, uint32(dc+1))))
	r3 = r2 + Hn
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(dc+2))))
	r4 = r3 + Ho
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(dc+3))))
	iV = r4 + Hp
	r5 = iV + (r4 + (r3 + (r2 + r1)))
	r6 = 4
	r7 = rZ - r6
	if r7 != 0 {
		rZ = r7
		dc = dc + r6
		r0 = iV
		r1 = r5
		goto fx
	}
	el = iV
	iW = r5
aB:
	r8 = 65521
	Hq = base.I32_rem_u_s(iW, r8)
	if 65520 < uint32(el) {
		goto fy
	}
	r9 = el
fz:
	i5 = Hq<<16 | r9
	goto aq
aC:
	sw = sv<<16 | su
	goto d7
A:
	st = 65521
	Hw = base.I32_rem_u_s(i4, st)
	Hx = base.I32_rem_u_s(i3, st)
	su = Hx
	sv = Hw
	goto aC
aD:
	if uint32(ek) < 4 {
		i3 = i0
		i4 = i1
		goto A
	}
	sk = si
	dd = sj
	sl = i0
	sm = i1
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	sn = sl + Hs
	Ht = int32(*(*uint8)(unsafe.Add(a, uint32(dd+1))))
	so = sn + Ht
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(dd+2))))
	sp = so + Hu
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(dd+3))))
	i2 = sp + Hv
	sq = i2 + (sp + (so + (sn + sm)))
	sr = 4
	ss = sk - sr
	if ss != 0 {
		sk = ss
		dd = dd + sr
		sl = i2
		sm = sq
		goto fA
	}
	i3 = i2
	i4 = sq
	goto A
fB:
	sa = ek
	iX = iN
	sb = iO
	sc = iP
	sd = rN
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = 1
	se = iX + iY
	sf = sa - iY
	Hr = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	iZ = sb + Hr
	sg = iZ + sc
	sh = sd - iY
	if sh != 0 {
		sa = sf
		iX = se
		sb = iZ
		sc = sg
		sd = sh
		goto fC
	}
	si = sf
	sj = se
	i0 = iZ
	i1 = sg
	goto aD
ft:
	if 5552 <= uint32(aW) {
		goto fD
	}
	ro = cr
	rp = aW
	rq = c9
	rr = da
fE:
	aq = ro
	rs = rp
	rt = rq
	ru = rr
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	rv = rt + G5
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	rw = rv + G6
	G7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+2))))
	rx = rw + G7
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	ry = rx + G8
	G9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	rz = ry + G9
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	rA = rz + Ha
	Hb = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	rB = rA + Hb
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(aq+7))))
	rC = rB + Hc
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	rD = rC + Hd
	He = int32(*(*uint8)(unsafe.Add(a, uint32(aq+9))))
	rE = rD + He
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(aq+10))))
	rF = rE + Hf
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+11))))
	rG = rF + Hg
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(aq+12))))
	rH = rG + Hh
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(aq+13))))
	rI = rH + Hi
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(aq+14))))
	rJ = rI + Hj
	rK = 15
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+rK))))
	fI = rJ + Hk
	iM = rv + ru + rw + rx + ry + rz + rA + rB + rC + rD + rE + rF + rG + rH + rI + rJ + fI
	rL = 16
	rM = aq + rL
	fJ = rs - rL
	if uint32(rK) < uint32(fJ) {
		aq = rM
		rs = fJ
		rt = fI
		ru = iM
		goto fF
	}
	if fJ == 0 {
		i3 = fI
		i4 = iM
		goto A
	}
	iN = rM
	ek = fJ
	iO = fI
	iP = iM
fG:
	rN = ek & 3
	if rN != 0 {
		goto fB
	}
	si = ek
	sj = iN
	i0 = iO
	i1 = iP
	goto aD
fD:
	iI = cr
	q0 = aW
	q1 = c9
	q2 = da
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = q1
	q4 = q2
	iJ = 0
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = iI + iJ
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	q5 = q3 + GO
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	q6 = q5 + GP
	GQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2))))
	q7 = q6 + GQ
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(aM+3))))
	q8 = q7 + GR
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(aM+4))))
	q9 = q8 + GS
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(aM+5))))
	ra = q9 + GT
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(aM+6))))
	rb = ra + GU
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(aM+7))))
	rc = rb + GV
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(aM+8))))
	rd = rc + GW
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(aM+9))))
	re = rd + GX
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(aM+10))))
	rf = re + GY
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM+11))))
	rg = rf + GZ
	G1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+12))))
	rh = rg + G1
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+13))))
	ri = rh + G2
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+14))))
	rj = ri + G3
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+15))))
	iK = rj + G4
	rk = q5 + q4 + q6 + q7 + q8 + q9 + ra + rb + rc + rd + re + rf + rg + rh + ri + rj + iK
	rl = iJ + 16
	if rl != 5552 {
		q3 = iK
		q4 = rk
		iJ = rl
		goto fI
	}
	rm = 65521
	fG = base.I32_rem_u_s(rk, rm)
	fH = base.I32_rem_u_s(iK, rm)
	rn = 5552
	iL = iI + rn
	db = q0 - rn
	if 5551 < uint32(db) {
		iI = iL
		q0 = db
		q1 = fH
		q2 = fG
		goto fH
	}
	if db == 0 {
		su = fH
		sv = fG
		goto aC
	}
	if uint32(db) < 16 {
		iN = iL
		ek = db
		iO = fH
		iP = fG
		goto fG
	}
	ro = iL
	rp = db
	rq = fH
	rr = fG
	goto fE
fu:
	rX = aW
	rY = cr
	iT = c9
	iU = da
	goto fw
fy:
	r9 = el - r8
	goto fz
ea:
	sB = b3
	goto eb
dk:
	sK = 3
	sL = cs & sK
	if sL != sK {
		goto fJ
	}
	jd = cs
fK:
	if uint32(cs) <= 15 {
		goto fL
	}
fM:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 19
	goto dl
fJ:
	jb = cs<<1 + 9637488
	sM = 0
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HB = int32(*(*uint16)(unsafe.Add(a, uint32(jb))))
	sN = 1
	HC = 0
	*(*uint16)(unsafe.Add(a, uint32(F+HB<<(uint(sN)%32)))) = uint16(HC)
	jc = sM + sN
	if sL^jc != 3 {
		jb = jb + 2
		sM = jc
		goto fN
	}
	jd = cs + jc
	goto fK
fL:
	sO = jd - 19
	de = jd<<1 + 9637488
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HD = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	fK = 1
	fL = 0
	*(*uint16)(unsafe.Add(a, uint32(F+HD<<(uint(fK)%32)))) = uint16(fL)
	HE = int32(*(*uint16)(unsafe.Add(a, uint32(de+2))))
	*(*uint16)(unsafe.Add(a, uint32(F+HE<<(uint(fK)%32)))) = uint16(fL)
	sP = 4
	HF = int32(*(*uint16)(unsafe.Add(a, uint32(de+sP))))
	*(*uint16)(unsafe.Add(a, uint32(F+HF<<(uint(fK)%32)))) = uint16(fL)
	HG = int32(*(*uint16)(unsafe.Add(a, uint32(de+6))))
	*(*uint16)(unsafe.Add(a, uint32(F+HG<<(uint(fK)%32)))) = uint16(fL)
	sQ = sO + sP
	if sQ != 0 {
		sO = sQ
		de = de + 8
		goto fO
	}
	goto fM
fP:
	if al != 0 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16198
	um = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = um
	jJ = i7
	jK = i8
	jL = i9
	jM = ja
	jN = je
	dj = um
	goto ak
d:
	goto fP
aE:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ul
	al = 0
	goto d
do:
	aX = 0
	HW = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	if HW != 0 {
		goto fR
	}
	HX = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	if HX != 0 {
		goto fS
	}
	HY = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	if HY != 0 {
		goto fT
	}
	HZ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	if HZ != 0 {
		goto fU
	}
	H0 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	if H0 != 0 {
		goto fV
	}
	H1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	if H1 != 0 {
		goto fW
	}
	H2 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	if H2 != 0 {
		goto fX
	}
	H3 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	if H3 != 0 {
		goto fY
	}
	H4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	if H4 != 0 {
		goto fZ
	}
	H5 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	if H5 != 0 {
		goto f0
	}
	H6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	if H6 != 0 {
		goto f1
	}
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	if H7 != 0 {
		goto f2
	}
	H8 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	if H8 != 0 {
		goto f3
	}
	H9 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if H9 != 0 {
		goto f4
	}
	jj = *(*int32)(unsafe.Add(a, uint32(A)))
	s2 = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = jj + s2
	s3 = 320
	*(*uint16)(unsafe.Add(a, uint32(jj))) = uint16(s3)
	s4 = 0
	*(*uint16)(unsafe.Add(a, uint32(jj)+2)) = uint16(s4)
	jk = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = jk + s2
	*(*uint16)(unsafe.Add(a, uint32(jk)+2)) = uint16(s4)
	*(*uint16)(unsafe.Add(a, uint32(jk))) = uint16(s3)
	ul = 1
	goto aE
fR:
	ar = 14
	aY = aX
	goto i
fS:
	ar = 13
	aY = aX
	goto i
fT:
	ar = 12
	aY = aX
	goto i
fU:
	ar = 11
	aY = aX
	goto i
fV:
	ar = 10
	aY = aX
	goto i
fW:
	ar = 9
	aY = aX
	goto i
fX:
	ar = 8
	aY = aX
	goto i
fY:
	ar = 7
	aY = aX
	goto i
fZ:
	ar = 6
	aY = aX
	goto i
f0:
	ar = 5
	aY = aX
	goto i
f1:
	ar = 4
	aY = aX
	goto i
f2:
	ar = 3
	aY = aX
	goto i
f3:
	ar = 2
	aY = aX
	goto i
f4:
	ji = 1
	em = ji
	s7 = ji
	jo = aX
	bJ = ji
	s8 = 0
	goto dv
dp:
	jl = s0
	goto dq
dt:
	s6 = jl
	goto du
dw:
	tA = base.B2i32(tz != jo)
	goto dx
dz:
	jp = 1
	tP = v + tO<<(uint(jp)%32)
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(tP))))
	Ic = tQ + jp
	*(*uint16)(unsafe.Add(a, uint32(tP))) = uint16(Ic)
	*(*uint16)(unsafe.Add(a, uint32(P+tQ<<(uint(jp)%32)))) = uint16(fQ)
	goto dA
dB:
	fR = 1
	tS = v + tR<<(uint(fR)%32)
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(tS))))
	Id = tT + fR
	*(*uint16)(unsafe.Add(a, uint32(tS))) = uint16(Id)
	Ie = fQ + fR
	*(*uint16)(unsafe.Add(a, uint32(P+tT<<(uint(fR)%32)))) = uint16(Ie)
	goto dC
dG:
	if 9 < uint32(bJ) {
		al = 1
		goto d
	}
	dh = bc
	fT = 9635184
	fU = 9635248
	fV = 1
	fW = bc
	goto v
dF:
	if 9 < uint32(bJ) {
		al = 1
		goto d
	}
	dh = 257
	fT = 9635056
	fU = 9635120
	fV = bc
	fW = 1
	goto v
dE:
	dh = 20
	fT = bc
	fU = bc
	fV = bc
	fW = bc
	goto v
f5:
	if cu != 0 {
		goto f6
	}
f7:
	Iq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Iq + js<<2
	ul = bJ
	goto aE
dI:
	ju = 0
	jv = 96
	goto an
dL:
	cu = (di-jz)&eo + di
	goto dM
dN:
	if em == ct {
		goto f5
	}
	ub = 1
	Ik = int32(*(*uint16)(unsafe.Add(a, uint32(P+f0<<(uint(ub)%32)))))
	Il = int32(*(*uint16)(unsafe.Add(a, uint32(F+Ik<<(uint(ub)%32)))))
	bK = Il
	goto dO
dP:
	eq = en
	goto dQ
dR:
	jB = bK
	ue = ud
	jC = df + -32 + bK<<1
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Im = int32(*(*uint16)(unsafe.Add(a, uint32(jC))))
	uf = ue - Im
	if 0 < uf {
		goto f9
	}
	jD = jB - eq
ga:
	ui = int32(1) << (uint(jD) % 32)
	jE = jD
	goto dS
f9:
	ug = 1
	uh = jB + ug
	if uint32(uh) < uint32(em) {
		jB = uh
		ue = uf << (uint(ug) % 32)
		jC = jC + 2
		goto f8
	}
	jD = em - eq
	goto ga
f6:
	jI = fX + cu<<2
	Io = 0
	*(*uint16)(unsafe.Add(a, uint32(jI)+2)) = uint16(Io)
	*(*uint8)(unsafe.Add(a, uint32(jI)+1)) = uint8(jx)
	Ip = 64
	*(*uint8)(unsafe.Add(a, uint32(jI))) = uint8(Ip)
	goto f7
fQ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8450740
	Ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = i7
	s = i8
	p = Ir
	t = i9
	u = ja
	Q = al
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
cH:
	un = -1
	It = *(*int32)(unsafe.Add(a, uint32(c)+96))
	uo = int32(int64(un<<(uint(It)%32)) ^ int64(un))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	er = jJ
	f1 = jK
	es = jL
	f2 = jM
	bM = jN
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	up = f2 & uo
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(jP+up<<2)+1)))
	if uint32(uq) <= uint32(er) {
		goto gc
	}
	jQ = f1
	jR = es
	jS = f2
	jT = er
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jR == 0 {
		goto b4
	}
	Iu = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	ur = 1
	us = jQ + ur
	ut = jR - ur
	jU = jT + 8
	jV = int32(int64(jS) + int64(Iu<<(uint(jT)%32)))
	uu = jV & uo
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(jP+uu<<2)+1)))
	if uint32(jU) < uint32(uv) {
		jQ = us
		jR = ut
		jS = jV
		jT = jU
		goto gd
	}
	b5 = us
	b6 = ut
	b7 = jV
	bk = jU
	bd = uv
	uw = uu
ge:
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(jP+uw<<2)+2)))
	if uint32(jW) <= 15 {
		goto gf
	}
	switch jW - 16 {
	case 0:
		goto gg
	case 1:
		goto gh
	default:
	}
	uT = bd + 7
	if uint32(bk) < uint32(uT) {
		goto gi
	}
	uY = b5
	uZ = b6
	u0 = b7
	u1 = bk
gj:
	u2 = 7
	u3 = int32(uint32(u0) >> (uint(bd) % 32))
	u4 = uY
	u5 = u1 - bd - u2
	u6 = uZ
	u7 = int32(uint32(u3) >> (uint(u2) % 32))
	u8 = u3&127 + 11
gk:
	ka = u4
	kb = u5
	kc = u6
	kd = u7
	dk = u8
	dl = 0
gl:
	if uint32(jO) < uint32(bM+dk) {
		goto bX
	}
	ke = dk & 3
	if ke == 0 {
		goto gm
	}
	kf = F + bM<<1
	u9 = ke
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(kf))) = uint16(dl)
	va = u9 - 1
	if va != 0 {
		kf = kf + 2
		u9 = va
		goto gn
	}
	vb = dk & 252
	f9 = ke + bM
gp:
	if 4 <= uint32(dk) {
		goto gq
	}
	kg = f9
gr:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = kg
	kh = ka
	ki = kb
	kj = kc
	kk = kd
	kl = kg
gs:
	if uint32(kl) < uint32(jO) {
		er = ki
		f1 = kh
		es = kj
		f2 = kk
		bM = kl
		goto gb
	}
	dn = ki
	do = kh
	dp = kj
	dq = kk
	goto cI
gc:
	b5 = f1
	b6 = es
	b7 = f2
	bk = er
	bd = uq
	uw = up
	goto ge
gf:
	ux = 1
	uy = bM + ux
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = uy
	*(*uint16)(unsafe.Add(a, uint32(F+bM<<(uint(ux)%32)))) = uint16(jW)
	kh = b5
	ki = bk - bd
	kj = b6
	kk = int32(uint32(b7) >> (uint(bd) % 32))
	kl = uy
	goto gs
gh:
	uJ = bd + 3
	if uint32(bk) < uint32(uJ) {
		goto gt
	}
	uO = b5
	uP = b6
	uQ = b7
	uR = bk
gu:
	j6 = 3
	uS = int32(uint32(uQ) >> (uint(bd) % 32))
	u4 = uO
	u5 = uR - bd - j6
	u6 = uP
	u7 = int32(uint32(uS) >> (uint(j6) % 32))
	u8 = uS&7 + j6
	goto gk
gg:
	uz = bd + 2
	if uint32(bk) < uint32(uz) {
		goto gv
	}
	j0 = b5
	j1 = b6
	uE = b7
	uF = bk
gw:
	uG = uF - bd
	j2 = int32(uint32(uE) >> (uint(bd) % 32))
	if bM == 0 {
		goto gx
	}
	uH = 2
	uI = 3
	Ix = int32(*(*uint16)(unsafe.Add(a, uint32(aL+bM<<1))))
	ka = j0
	kb = uG - uH
	kc = j1
	kd = int32(uint32(j2) >> (uint(uH) % 32))
	dk = j2&uI + uI
	dl = Ix
	goto gl
gv:
	f3 = b5
	jX = b6
	jY = b7
	f4 = bk
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jX == 0 {
		nN = f3
		nO = jY
		nP = f4
		goto t
	}
	uA = 1
	uB = jX - uA
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	uC = int32(int64(Iv<<(uint(f4)%32)) + int64(jY))
	uD = f3 + uA
	jZ = f4 + 8
	if uint32(jZ) < uint32(uz) {
		f3 = uD
		jX = uB
		jY = uC
		f4 = jZ
		goto gy
	}
	j0 = uD
	j1 = uB
	uE = uC
	uF = jZ
	goto gw
gx:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8459053
	Iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = uG
	s = j0
	p = Iw
	t = j1
	u = j2
	Q = dj
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
gt:
	f5 = b5
	j3 = b6
	j4 = b7
	f6 = bk
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j3 == 0 {
		nN = f5
		nO = j4
		nP = f6
		goto t
	}
	uK = 1
	uL = j3 - uK
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	uM = int32(int64(Iy<<(uint(f6)%32)) + int64(j4))
	uN = f5 + uK
	j5 = f6 + 8
	if uint32(j5) < uint32(uJ) {
		f5 = uN
		j3 = uL
		j4 = uM
		f6 = j5
		goto gz
	}
	uO = uN
	uP = uL
	uQ = uM
	uR = j5
	goto gu
gi:
	f7 = b5
	j7 = b6
	j8 = b7
	f8 = bk
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j7 == 0 {
		nN = f7
		nO = j8
		nP = f8
		goto t
	}
	uU = 1
	uV = j7 - uU
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	uW = int32(int64(Iz<<(uint(f8)%32)) + int64(j8))
	uX = f7 + uU
	j9 = f8 + 8
	if uint32(j9) < uint32(uT) {
		f7 = uX
		j7 = uV
		j8 = uW
		f8 = j9
		goto gA
	}
	uY = uX
	uZ = uV
	u0 = uW
	u1 = j9
	goto gj
gm:
	vb = dk
	f9 = bM
	goto gp
gq:
	dm = c + f9<<1
	vc = vb
	vd = f9
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(dm+130))) = uint16(dl)
	*(*uint16)(unsafe.Add(a, uint32(dm+128))) = uint16(dl)
	*(*uint16)(unsafe.Add(a, uint32(dm+126))) = uint16(dl)
	*(*uint16)(unsafe.Add(a, uint32(dm+124))) = uint16(dl)
	ve = 4
	vf = vd + ve
	vg = vc - ve
	if vg != 0 {
		dm = dm + 8
		vc = vg
		vd = vf
		goto gB
	}
	kg = vf
	goto gr
cJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8607261
	IB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = dn
	s = do
	p = IB
	t = dp
	u = dq
	Q = dj
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
aF:
	aQ = -1
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if 2 < uint32(gc) {
		am = aQ
		goto e
	}
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	vD = (4-gc<<1)&65534 - vC
	if vD < 0 {
		am = aQ
		goto e
	}
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	vF = vD<<1 - vE
	if vF < 0 {
		am = aQ
		goto e
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	vH = vF<<1 - vG
	if vH < 0 {
		am = aQ
		goto e
	}
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	vJ = vH<<1 - vI
	if vJ < 0 {
		am = aQ
		goto e
	}
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	vL = vJ<<1 - vK
	if vL < 0 {
		am = aQ
		goto e
	}
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	vN = vL<<1 - vM
	if vN < 0 {
		am = aQ
		goto e
	}
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	vP = vN<<1 - vO
	if vP < 0 {
		am = aQ
		goto e
	}
	vQ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	vR = vP<<1 - vQ
	if vR < 0 {
		am = aQ
		goto e
	}
	vS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	vT = vR<<1 - vS
	if vT < 0 {
		am = aQ
		goto e
	}
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	vV = vT<<1 - vU
	if vV < 0 {
		am = aQ
		goto e
	}
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	vX = vV<<1 - vW
	if vX < 0 {
		am = aQ
		goto e
	}
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	vZ = vX<<1 - vY
	if vZ < 0 {
		am = aQ
		goto e
	}
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	v1 = vZ<<1 - v0
	if v1 < 0 {
		am = aQ
		goto e
	}
	v2 = v1 << 1
	if 0|vB != 0 {
		goto gC
	}
	v3 = 0
gD:
	if base.B2i32(uint32(v2) < uint32(kv))|v3 != 0 {
		am = aQ
		goto e
	}
	gd = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(gd)
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(gc)
	v4 = gc + vC
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(v4)
	v5 = v4 + vE
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(v5)
	v6 = v5 + vG
	*(*uint16)(unsafe.Add(a, uint32(w)+10)) = uint16(v6)
	v7 = v6 + vI
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(v7)
	v8 = v7 + vK
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(v8)
	v9 = v8 + vM
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(v9)
	wa = v9 + vO
	*(*uint16)(unsafe.Add(a, uint32(w)+18)) = uint16(wa)
	wb = wa + vQ
	*(*uint16)(unsafe.Add(a, uint32(w)+20)) = uint16(wb)
	wc = wb + vS
	*(*uint16)(unsafe.Add(a, uint32(w)+22)) = uint16(wc)
	wd = wc + vU
	*(*uint16)(unsafe.Add(a, uint32(w)+24)) = uint16(wd)
	we = wd + vW
	*(*uint16)(unsafe.Add(a, uint32(w)+26)) = uint16(we)
	wf = we + vY
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(wf)
	I7 = wf + v0
	*(*uint16)(unsafe.Add(a, uint32(w)+30)) = uint16(I7)
	if bL == gd {
		goto B
	}
	if bL != 1 {
		goto gE
	}
	ky = gd
gF:
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(F+ky<<1))))
	if wm == 0 {
		goto B
	}
	kz = 1
	wn = w + wm<<(uint(kz)%32)
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(wn))))
	Jb = wo + kz
	*(*uint16)(unsafe.Add(a, uint32(wn))) = uint16(Jb)
	*(*uint16)(unsafe.Add(a, uint32(P+wo<<(uint(kz)%32)))) = uint16(ky)
B:
	be = 0
	switch int32(1) {
	case 0:
		goto gG
	case 1:
		goto gH
	case 2:
		goto gI
	default:
		dt = be
		gh = be
		gi = be
		gj = be
		gk = be
	}
C:
	wp = 1
	wq = wp << (uint(bN) % 32)
	Jc = *(*int32)(unsafe.Add(a, uint32(A)))
	kA = 0
	wr = vA
	ws = kA
	eu = kA
	wt = bN
	wu = -1
	kB = wq
	gl = Jc
	wv = kA
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(1) << (uint(wt) % 32)
	cv = wr
	ev = ws
	gm = wv
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ww = 1
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(P+gm<<(uint(ww)%32)))))
	if uint32(gn+ww) < uint32(dt) {
		kD = gn
		kE = 0
		goto aH
	}
	if uint32(gn) < uint32(dt) {
		goto gK
	}
	wx = (gn - dt) << 1
	Jd = int32(*(*uint16)(unsafe.Add(a, uint32(gh+wx))))
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(wx+gi))))
	kD = Jd
	kE = Je
aH:
	kF = 2
	kG = cv - eu
	kH = int32(-1) << (uint(kG) % 32)
	wy = kC
	ew = gl + (int32(uint32(ev)>>(uint(eu)%32))<<(uint(kF)%32) + int32(int64(kC)+int64(kH))<<(uint(kF)%32))
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(kE)
	*(*uint16)(unsafe.Add(a, uint32(ew+2))) = uint16(kD)
	*(*uint8)(unsafe.Add(a, uint32(ew+1))) = uint8(kG)
	wz = int32(int64(wy) + int64(kH))
	if wz != 0 {
		wy = wz
		ew = ew + kH<<(uint(kF)%32)
		goto gL
	}
	wA = 1
	du = wA << (uint(cv-wA) % 32)
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du&ev != 0 {
		du = int32(uint32(du) >> 1)
		goto gM
	}
	kI = 1
	wB = dr + -32 + cv<<(uint(kI)%32)
	Jf = int32(*(*uint16)(unsafe.Add(a, uint32(wB))))
	wC = Jf - kI
	*(*uint16)(unsafe.Add(a, uint32(wB))) = uint16(wC)
	if du != 0 {
		goto gN
	}
	cw = 0
gO:
	gp = gm + 1
	if wC&65535 == 0 {
		goto gP
	}
	bO = cv
gQ:
	if uint32(bO) <= uint32(bN) {
		cv = bO
		ev = cw
		gm = gp
		goto aG
	}
	kJ = cw & (wq - wp)
	if kJ == wu {
		cv = bO
		ev = cw
		gm = gp
		goto aG
	}
	if eu != 0 {
		goto gR
	}
	ex = bN
gS:
	wE = bO - ex
	wF = int32(1) << (uint(wE) % 32)
	if uint32(bO) < uint32(et) {
		goto gT
	}
	wK = wF
	kN = wE
gU:
	kO = wK + kB
	if gk&base.B2i32(852 < uint32(kO))|gj&base.B2i32(592 < uint32(kO)) != 0 {
		am = 1
		goto e
	}
	wL = *(*int32)(unsafe.Add(a, uint32(A)))
	kP = 2
	kQ = wL + kJ<<(uint(kP)%32)
	*(*uint8)(unsafe.Add(a, uint32(kQ)+1)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(kQ))) = uint8(kN)
	wM = gl + kC<<(uint(kP)%32)
	Jj = int32(uint32(wM-wL) >> (uint(kP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(kQ)+2)) = uint16(Jj)
	wr = bO
	ws = cw
	eu = ex
	wt = kN
	wu = kJ
	kB = kO
	gl = wM
	wv = gp
	goto gJ
g:
	if uint32(aP) < uint32(as) {
		goto gV
	}
	ks = as
gW:
	kt = dr + -32 | 2
	ku = 1
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I6 = int32(*(*uint16)(unsafe.Add(a, uint32(kt))))
	if I6 != 0 {
		gb = ku
		goto gY
	}
	vy = ku + 1
	if as != vy {
		kt = kt + 2
		ku = vy
		goto gX
	}
	gb = as
gY:
	if uint32(gb) < uint32(ks) {
		goto gZ
	}
	vz = gb
g0:
	et = as
	vA = gb
	kv = a1
	bN = vz
	vB = 1
	goto aF
cK:
	vi = bL & 3
	if 4 <= uint32(bL) {
		goto g1
	}
	vp = vh
g2:
	kn = F + vp<<1
	vq = vi
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IO = int32(*(*uint16)(unsafe.Add(a, uint32(kn))))
	ko = 1
	vr = dr + -32 + IO<<(uint(ko)%32)
	IP = int32(*(*uint16)(unsafe.Add(a, uint32(vr))))
	IQ = IP + ko
	*(*uint16)(unsafe.Add(a, uint32(vr))) = uint16(IQ)
	vs = vq - ko
	if vs != 0 {
		kn = kn + 2
		vq = vs
		goto g3
	}
g4:
	vt = *(*int32)(unsafe.Add(a, uint32(ak)))
	vu = int32(*(*uint16)(unsafe.Add(a, uint32(w)+62)))
	if vu == 0 {
		aZ = vt
		goto cL
	}
	aP = vt
	as = 15
	a1 = vu
	goto g
g1:
	ds = F
	vj = vh
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = dr + -32
	IC = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	b8 = 1
	vk = ga + IC<<(uint(b8)%32)
	ID = int32(*(*uint16)(unsafe.Add(a, uint32(vk))))
	IE = ID + b8
	*(*uint16)(unsafe.Add(a, uint32(vk))) = uint16(IE)
	IF = int32(*(*uint16)(unsafe.Add(a, uint32(ds+2))))
	vl = IF<<(uint(b8)%32) + ga
	IG = int32(*(*uint16)(unsafe.Add(a, uint32(vl))))
	IH = IG + b8
	*(*uint16)(unsafe.Add(a, uint32(vl))) = uint16(IH)
	vm = 4
	II = int32(*(*uint16)(unsafe.Add(a, uint32(ds+vm))))
	vn = II<<(uint(b8)%32) + ga
	IJ = int32(*(*uint16)(unsafe.Add(a, uint32(vn))))
	IK = IJ + b8
	*(*uint16)(unsafe.Add(a, uint32(vn))) = uint16(IK)
	IL = int32(*(*uint16)(unsafe.Add(a, uint32(ds+6))))
	vo = IL<<(uint(b8)%32) + ga
	IM = int32(*(*uint16)(unsafe.Add(a, uint32(vo))))
	IN = IM + b8
	*(*uint16)(unsafe.Add(a, uint32(vo))) = uint16(IN)
	km = vj + vm
	if bL&-4 != km {
		ds = ds + 8
		vj = km
		goto g5
	}
	if vi == 0 {
		goto g4
	}
	vp = km
	goto g2
cM:
	aP = aZ
	as = 14
	a1 = a0
	goto g
cN:
	aP = aZ
	as = 13
	a1 = a0
	goto g
cO:
	aP = aZ
	as = 12
	a1 = a0
	goto g
cP:
	aP = aZ
	as = 11
	a1 = a0
	goto g
cQ:
	aP = aZ
	as = 10
	a1 = a0
	goto g
cR:
	aP = aZ
	as = 9
	a1 = a0
	goto g
cS:
	aP = aZ
	as = 8
	a1 = a0
	goto g
cT:
	aP = aZ
	as = 7
	a1 = a0
	goto g
cU:
	aP = aZ
	as = 6
	a1 = a0
	goto g
cV:
	aP = aZ
	as = 5
	a1 = a0
	goto g
cW:
	aP = aZ
	as = 4
	a1 = a0
	goto g
cX:
	aP = aZ
	as = 3
	a1 = a0
	goto g
cY:
	aP = aZ
	as = 2
	a1 = a0
	goto g
cZ:
	kp = 1
	et = kp
	vA = kp
	kv = a0
	bN = kp
	vB = 0
	goto aF
gV:
	ks = aP
	goto gW
gZ:
	vz = ks
	goto g0
gC:
	v3 = base.B2i32(v2 != kv)
	goto gD
gE:
	ge = F
	gf = gd
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
	if wg != 0 {
		goto g7
	}
g8:
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(ge+2))))
	if wj != 0 {
		goto g9
	}
ha:
	kx = gf + 2
	if bL&-2 != kx {
		ge = ge + 4
		gf = kx
		goto g6
	}
	if bL&1 == 0 {
		goto B
	}
	ky = kx
	goto gF
g7:
	kw = 1
	wh = w + wg<<(uint(kw)%32)
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(wh))))
	I8 = wi + kw
	*(*uint16)(unsafe.Add(a, uint32(wh))) = uint16(I8)
	*(*uint16)(unsafe.Add(a, uint32(P+wi<<(uint(kw)%32)))) = uint16(gf)
	goto g8
g9:
	gg = 1
	wk = w + wj<<(uint(gg)%32)
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(wk))))
	I9 = wl + gg
	*(*uint16)(unsafe.Add(a, uint32(wk))) = uint16(I9)
	Ja = gf + gg
	*(*uint16)(unsafe.Add(a, uint32(P+wl<<(uint(gg)%32)))) = uint16(Ja)
	goto ha
gI:
	if 9 < uint32(bN) {
		am = 1
		goto e
	}
	dt = be
	gh = 9635184
	gi = 9635248
	gj = 1
	gk = be
	goto C
gH:
	if 9 < uint32(bN) {
		am = 1
		goto e
	}
	dt = 257
	gh = 9635056
	gi = 9635120
	gj = be
	gk = 1
	goto C
gG:
	dt = 20
	gh = be
	gi = be
	gj = be
	gk = be
	goto C
hb:
	if cw != 0 {
		goto hc
	}
hd:
	Jm = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Jm + kB<<2
	wN = bN
	goto c0
gK:
	kD = 0
	kE = 96
	goto aH
gN:
	cw = (du-kI)&ev + du
	goto gO
gP:
	if et == cv {
		goto hb
	}
	wD = 1
	Jg = int32(*(*uint16)(unsafe.Add(a, uint32(P+gp<<(uint(wD)%32)))))
	Jh = int32(*(*uint16)(unsafe.Add(a, uint32(F+Jg<<(uint(wD)%32)))))
	bO = Jh
	goto gQ
gR:
	ex = eu
	goto gS
gT:
	kK = bO
	wG = wF
	kL = dr + -32 + bO<<1
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ji = int32(*(*uint16)(unsafe.Add(a, uint32(kL))))
	wH = wG - Ji
	if 0 < wH {
		goto hf
	}
	kM = kK - ex
hg:
	wK = int32(1) << (uint(kM) % 32)
	kN = kM
	goto gU
hf:
	wI = 1
	wJ = kK + wI
	if uint32(wJ) < uint32(et) {
		kK = wJ
		wG = wH << (uint(wI) % 32)
		kL = kL + 2
		goto he
	}
	kM = et - ex
	goto hg
hc:
	kR = gl + cw<<2
	Jk = 0
	*(*uint16)(unsafe.Add(a, uint32(kR)+2)) = uint16(Jk)
	*(*uint8)(unsafe.Add(a, uint32(kR)+1)) = uint8(kG)
	Jl = 64
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(Jl)
	goto hd
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8450712
	Jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = dn
	s = do
	p = Jn
	t = dp
	u = dq
	Q = am
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
aI:
	aS = -1
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(x)+34)))
	if 2 < uint32(gs) {
		an = aS
		goto f
	}
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+36)))
	xa = (4-gs<<1)&65534 - w9
	if xa < 0 {
		an = aS
		goto f
	}
	xb = int32(*(*uint16)(unsafe.Add(a, uint32(x)+38)))
	xc = xa<<1 - xb
	if xc < 0 {
		an = aS
		goto f
	}
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(x)+40)))
	xe = xc<<1 - xd
	if xe < 0 {
		an = aS
		goto f
	}
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(x)+42)))
	xg = xe<<1 - xf
	if xg < 0 {
		an = aS
		goto f
	}
	xh = int32(*(*uint16)(unsafe.Add(a, uint32(x)+44)))
	xi = xg<<1 - xh
	if xi < 0 {
		an = aS
		goto f
	}
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(x)+46)))
	xk = xi<<1 - xj
	if xk < 0 {
		an = aS
		goto f
	}
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(x)+48)))
	xm = xk<<1 - xl
	if xm < 0 {
		an = aS
		goto f
	}
	xn = int32(*(*uint16)(unsafe.Add(a, uint32(x)+50)))
	xo = xm<<1 - xn
	if xo < 0 {
		an = aS
		goto f
	}
	xp = int32(*(*uint16)(unsafe.Add(a, uint32(x)+52)))
	xq = xo<<1 - xp
	if xq < 0 {
		an = aS
		goto f
	}
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(x)+54)))
	xs = xq<<1 - xr
	if xs < 0 {
		an = aS
		goto f
	}
	xt = int32(*(*uint16)(unsafe.Add(a, uint32(x)+56)))
	xu = xs<<1 - xt
	if xu < 0 {
		an = aS
		goto f
	}
	xv = int32(*(*uint16)(unsafe.Add(a, uint32(x)+58)))
	xw = xu<<1 - xv
	if xw < 0 {
		an = aS
		goto f
	}
	xx = int32(*(*uint16)(unsafe.Add(a, uint32(x)+60)))
	xy = xw<<1 - xx
	if xy < 0 {
		an = aS
		goto f
	}
	xz = xy << 1
	if 0|w8 != 0 {
		goto hh
	}
	xA = 0
hi:
	if base.B2i32(uint32(xz) < uint32(k1))|xA != 0 {
		an = aS
		goto f
	}
	gt = 0
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(gt)
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(gs)
	xB = gs + w9
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(xB)
	xC = xB + xb
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(xC)
	xD = xC + xd
	*(*uint16)(unsafe.Add(a, uint32(x)+10)) = uint16(xD)
	xE = xD + xf
	*(*uint16)(unsafe.Add(a, uint32(x)+12)) = uint16(xE)
	xF = xE + xh
	*(*uint16)(unsafe.Add(a, uint32(x)+14)) = uint16(xF)
	xG = xF + xj
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(xG)
	xH = xG + xl
	*(*uint16)(unsafe.Add(a, uint32(x)+18)) = uint16(xH)
	xI = xH + xn
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(xI)
	xJ = xI + xp
	*(*uint16)(unsafe.Add(a, uint32(x)+22)) = uint16(xJ)
	xK = xJ + xr
	*(*uint16)(unsafe.Add(a, uint32(x)+24)) = uint16(xK)
	xL = xK + xt
	*(*uint16)(unsafe.Add(a, uint32(x)+26)) = uint16(xL)
	xM = xL + xv
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(xM)
	JV = xM + xx
	*(*uint16)(unsafe.Add(a, uint32(x)+30)) = uint16(JV)
	if b9 == gt {
		goto D
	}
	if b9 != 1 {
		goto hj
	}
	k4 = gt
hk:
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(ey+k4<<1))))
	if xT == 0 {
		goto D
	}
	k5 = 1
	xU = x + xT<<(uint(k5)%32)
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(xU))))
	JZ = xV + k5
	*(*uint16)(unsafe.Add(a, uint32(xU))) = uint16(JZ)
	*(*uint16)(unsafe.Add(a, uint32(P+xV<<(uint(k5)%32)))) = uint16(k4)
D:
	bf = 0
	switch int32(2) {
	case 0:
		goto hl
	case 1:
		goto hm
	case 2:
		goto hn
	default:
		dx = bf
		gx = bf
		gy = bf
		gz = bf
		gA = bf
	}
E:
	xW = 1
	xX = xW << (uint(bP) % 32)
	J0 = *(*int32)(unsafe.Add(a, uint32(A)))
	k6 = 0
	xY = w7
	xZ = k6
	eA = k6
	x0 = bP
	x1 = -1
	k7 = xX
	gB = J0
	x2 = k6
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int32(1) << (uint(x0) % 32)
	cx = xY
	eB = xZ
	gC = x2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x3 = 1
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(P+gC<<(uint(x3)%32)))))
	if uint32(gD+x3) < uint32(dx) {
		k9 = gD
		la = 0
		goto aK
	}
	if uint32(gD) < uint32(dx) {
		goto hp
	}
	x4 = (gD - dx) << 1
	J1 = int32(*(*uint16)(unsafe.Add(a, uint32(gx+x4))))
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(x4+gy))))
	k9 = J1
	la = J2
aK:
	lb = 2
	lc = cx - eA
	ld = int32(-1) << (uint(lc) % 32)
	x5 = k8
	eC = gB + (int32(uint32(eB)>>(uint(eA)%32))<<(uint(lb)%32) + int32(int64(k8)+int64(ld))<<(uint(lb)%32))
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(la)
	*(*uint16)(unsafe.Add(a, uint32(eC+2))) = uint16(k9)
	*(*uint8)(unsafe.Add(a, uint32(eC+1))) = uint8(lc)
	x6 = int32(int64(x5) + int64(ld))
	if x6 != 0 {
		x5 = x6
		eC = eC + ld<<(uint(lb)%32)
		goto hq
	}
	x7 = 1
	dy = x7 << (uint(cx-x7) % 32)
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy&eB != 0 {
		dy = int32(uint32(dy) >> 1)
		goto hr
	}
	le = 1
	x8 = dv + -32 + cx<<(uint(le)%32)
	J3 = int32(*(*uint16)(unsafe.Add(a, uint32(x8))))
	x9 = J3 - le
	*(*uint16)(unsafe.Add(a, uint32(x8))) = uint16(x9)
	if dy != 0 {
		goto hs
	}
	cy = 0
ht:
	gE = gC + 1
	if x9&65535 == 0 {
		goto hu
	}
	bQ = cx
hv:
	if uint32(bQ) <= uint32(bP) {
		cx = bQ
		eB = cy
		gC = gE
		goto aJ
	}
	lf = cy & (xX - xW)
	if lf == x1 {
		cx = bQ
		eB = cy
		gC = gE
		goto aJ
	}
	if eA != 0 {
		goto hw
	}
	eD = bP
hx:
	yb = bQ - eD
	yc = int32(1) << (uint(yb) % 32)
	if uint32(bQ) < uint32(ez) {
		goto hy
	}
	yh = yc
	lj = yb
hz:
	lk = yh + k7
	if gA&base.B2i32(852 < uint32(lk))|gz&base.B2i32(592 < uint32(lk)) != 0 {
		an = 1
		goto f
	}
	yi = *(*int32)(unsafe.Add(a, uint32(A)))
	ll = 2
	lm = yi + lf<<(uint(ll)%32)
	*(*uint8)(unsafe.Add(a, uint32(lm)+1)) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(lm))) = uint8(lj)
	yj = gB + k8<<(uint(ll)%32)
	J7 = int32(uint32(yj-yi) >> (uint(ll) % 32))
	*(*uint16)(unsafe.Add(a, uint32(lm)+2)) = uint16(J7)
	xY = bQ
	xZ = cy
	eA = eD
	x0 = lj
	x1 = lf
	k7 = lk
	gB = yj
	x2 = gE
	goto ho
h:
	if uint32(aR) < uint32(at) {
		goto hA
	}
	kY = at
hB:
	kZ = dv + -32 | 2
	k0 = 1
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JU = int32(*(*uint16)(unsafe.Add(a, uint32(kZ))))
	if JU != 0 {
		gr = k0
		goto hD
	}
	w5 = k0 + 1
	if at != w5 {
		kZ = kZ + 2
		k0 = w5
		goto hC
	}
	gr = at
hD:
	if uint32(gr) < uint32(kY) {
		goto hE
	}
	w6 = gr
hF:
	ez = at
	w7 = gr
	k1 = a4
	bP = w6
	w8 = 1
	goto aI
c2:
	wP = b9 & 3
	if 4 <= uint32(b9) {
		goto hG
	}
	wW = wO
hH:
	kT = ey + wW<<1
	wX = wP
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JC = int32(*(*uint16)(unsafe.Add(a, uint32(kT))))
	kU = 1
	wY = dv + -32 + JC<<(uint(kU)%32)
	JD = int32(*(*uint16)(unsafe.Add(a, uint32(wY))))
	JE = JD + kU
	*(*uint16)(unsafe.Add(a, uint32(wY))) = uint16(JE)
	wZ = wX - kU
	if wZ != 0 {
		kT = kT + 2
		wX = wZ
		goto hI
	}
hJ:
	w0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	w1 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+62)))
	if w1 == 0 {
		a2 = w0
		goto c3
	}
	aR = w0
	at = 15
	a4 = w1
	goto h
hG:
	dw = ey
	wQ = wO
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = dv + -32
	Jq = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	ca = 1
	wR = gq + Jq<<(uint(ca)%32)
	Jr = int32(*(*uint16)(unsafe.Add(a, uint32(wR))))
	Js = Jr + ca
	*(*uint16)(unsafe.Add(a, uint32(wR))) = uint16(Js)
	Jt = int32(*(*uint16)(unsafe.Add(a, uint32(dw+2))))
	wS = Jt<<(uint(ca)%32) + gq
	Ju = int32(*(*uint16)(unsafe.Add(a, uint32(wS))))
	Jv = Ju + ca
	*(*uint16)(unsafe.Add(a, uint32(wS))) = uint16(Jv)
	wT = 4
	Jw = int32(*(*uint16)(unsafe.Add(a, uint32(dw+wT))))
	wU = Jw<<(uint(ca)%32) + gq
	Jx = int32(*(*uint16)(unsafe.Add(a, uint32(wU))))
	Jy = Jx + ca
	*(*uint16)(unsafe.Add(a, uint32(wU))) = uint16(Jy)
	Jz = int32(*(*uint16)(unsafe.Add(a, uint32(dw+6))))
	wV = Jz<<(uint(ca)%32) + gq
	JA = int32(*(*uint16)(unsafe.Add(a, uint32(wV))))
	JB = JA + ca
	*(*uint16)(unsafe.Add(a, uint32(wV))) = uint16(JB)
	kS = wQ + wT
	if b9&-4 != kS {
		dw = dw + 8
		wQ = kS
		goto hK
	}
	if wP == 0 {
		goto hJ
	}
	wW = kS
	goto hH
c4:
	aR = a2
	at = 14
	a4 = a3
	goto h
c5:
	aR = a2
	at = 13
	a4 = a3
	goto h
c6:
	aR = a2
	at = 12
	a4 = a3
	goto h
c7:
	aR = a2
	at = 11
	a4 = a3
	goto h
c8:
	aR = a2
	at = 10
	a4 = a3
	goto h
c9:
	aR = a2
	at = 9
	a4 = a3
	goto h
da:
	aR = a2
	at = 8
	a4 = a3
	goto h
db:
	aR = a2
	at = 7
	a4 = a3
	goto h
dc:
	aR = a2
	at = 6
	a4 = a3
	goto h
dd:
	aR = a2
	at = 5
	a4 = a3
	goto h
de:
	aR = a2
	at = 4
	a4 = a3
	goto h
df:
	aR = a2
	at = 3
	a4 = a3
	goto h
dg:
	aR = a2
	at = 2
	a4 = a3
	goto h
dh:
	kV = 1
	ez = kV
	w7 = kV
	k1 = a3
	bP = kV
	w8 = 0
	goto aI
hA:
	kY = aR
	goto hB
hE:
	w6 = kY
	goto hF
hh:
	xA = base.B2i32(xz != k1)
	goto hi
hj:
	gu = ey
	gv = gt
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(gu))))
	if xN != 0 {
		goto hM
	}
hN:
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(gu+2))))
	if xQ != 0 {
		goto hO
	}
hP:
	k3 = gv + 2
	if b9&-2 != k3 {
		gu = gu + 4
		gv = k3
		goto hL
	}
	if b9&1 == 0 {
		goto D
	}
	k4 = k3
	goto hk
hM:
	k2 = 1
	xO = x + xN<<(uint(k2)%32)
	xP = int32(*(*uint16)(unsafe.Add(a, uint32(xO))))
	JW = xP + k2
	*(*uint16)(unsafe.Add(a, uint32(xO))) = uint16(JW)
	*(*uint16)(unsafe.Add(a, uint32(P+xP<<(uint(k2)%32)))) = uint16(gv)
	goto hN
hO:
	gw = 1
	xR = x + xQ<<(uint(gw)%32)
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(xR))))
	JX = xS + gw
	*(*uint16)(unsafe.Add(a, uint32(xR))) = uint16(JX)
	JY = gv + gw
	*(*uint16)(unsafe.Add(a, uint32(P+xS<<(uint(gw)%32)))) = uint16(JY)
	goto hP
hn:
	if 9 < uint32(bP) {
		an = 1
		goto f
	}
	dx = bf
	gx = 9635184
	gy = 9635248
	gz = 1
	gA = bf
	goto E
hm:
	if 9 < uint32(bP) {
		an = 1
		goto f
	}
	dx = 257
	gx = 9635056
	gy = 9635120
	gz = bf
	gA = 1
	goto E
hl:
	dx = 20
	gx = bf
	gy = bf
	gz = bf
	gA = bf
	goto E
hQ:
	if cy != 0 {
		goto hR
	}
hS:
	Ka = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Ka + k7<<2
	yk = bP
	goto di
hp:
	k9 = 0
	la = 96
	goto aK
hs:
	cy = (dy-le)&eB + dy
	goto ht
hu:
	if ez == cx {
		goto hQ
	}
	ya = 1
	J4 = int32(*(*uint16)(unsafe.Add(a, uint32(P+gE<<(uint(ya)%32)))))
	J5 = int32(*(*uint16)(unsafe.Add(a, uint32(ey+J4<<(uint(ya)%32)))))
	bQ = J5
	goto hv
hw:
	eD = eA
	goto hx
hy:
	lg = bQ
	yd = yc
	lh = dv + -32 + bQ<<1
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J6 = int32(*(*uint16)(unsafe.Add(a, uint32(lh))))
	ye = yd - J6
	if 0 < ye {
		goto hU
	}
	li = lg - eD
hV:
	yh = int32(1) << (uint(li) % 32)
	lj = li
	goto hz
hU:
	yf = 1
	yg = lg + yf
	if uint32(yg) < uint32(ez) {
		lg = yg
		yd = ye << (uint(yf) % 32)
		lh = lh + 2
		goto hT
	}
	li = ez - eD
	goto hV
hR:
	ln = gB + cy<<2
	J8 = 0
	*(*uint16)(unsafe.Add(a, uint32(ln)+2)) = uint16(J8)
	*(*uint8)(unsafe.Add(a, uint32(ln)+1)) = uint8(lc)
	J9 = 64
	*(*uint8)(unsafe.Add(a, uint32(ln))) = uint8(J9)
	goto hS
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8450790
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = dn
	s = do
	p = Kb
	t = dp
	u = dq
	Q = an
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
cv:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(R))) = eE
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = eF
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	yq = bg & 7
	gF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gG = gF + lo
	yr = gG - 257
	ys = *(*int32)(unsafe.Add(a, uint32(R)))
	Kc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	yt = ys + Kc - 5
	gH = -1
	Kd = *(*int32)(unsafe.Add(a, uint32(a6)+100))
	Ke = *(*int32)(unsafe.Add(a, uint32(a6)+96))
	cK = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	yu = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	yv = bg + yu
	yw = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	yx = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	Kf = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	Kg = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	Kh = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	T = gF
	eG = ys
	dz = Kf
	lp = Kg
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dz) <= 14 {
		goto hX
	}
	cc = eG
	lq = lp
	yy = dz
hY:
	yz = yx + lq&int32(int64(gH<<(uint(Ke)%32))^int64(gH))<<2
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(yz)+1)))
	eH = yz
	bp = yy - yA
	bW = int32(uint32(lq) >> (uint(yA) % 32))
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if dA == 0 {
		goto h0
	}
	if dA&16 != 0 {
		goto h1
	}
	if dA&64 == 0 {
		goto h2
	}
	if dA&32 != 0 {
		yY = cc
		yZ = bp
		y0 = bW
		y1 = 16191
		goto h3
	}
	lB = cc
	lC = bp
	lD = bW
	lE = 8700322
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = lE
	yY = lB
	yZ = lC
	y0 = lD
	y1 = 16209
h3:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = y1
	gX = T
	l4 = yY
	gY = yZ
	l5 = y0
aM:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gX
	As = gY & 7
	*(*int32)(unsafe.Add(a, uint32(a6)+72)) = As
	At = l4 - int32(uint32(gY)>>3)
	*(*int32)(unsafe.Add(a, uint32(R))) = At
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = yr - gX + 257
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = yt - At + 5
	Au = -1
	*(*int32)(unsafe.Add(a, uint32(a6)+68)) = l5 & int32(int64(Au<<(uint(As)%32))^int64(Au))
	Av = *(*int32)(unsafe.Add(a, uint32(S)+72))
	Aw = *(*int32)(unsafe.Add(a, uint32(S)+68))
	Ax = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Ay = *(*int32)(unsafe.Add(a, uint32(R)))
	Az = *(*int32)(unsafe.Add(a, uint32(R)+16))
	AA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Lp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if Lp != 16191 {
		ns = R
		nt = bR
		nu = Av
		nv = Ay
		hh = S
		nw = Ax
		nx = Aw
		ny = Az
		nz = AA
		nA = bT
		nB = a5
		nC = bU
		nD = cB
		nE = cC
		nF = cD
		nG = cE
		nH = cF
		nI = bV
		nJ = cG
		nK = cH
		nL = cI
		nM = cJ
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0]))) = -1
	Lq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = R
	aw = bR
	r = Av
	s = Ay
	ax = S
	p = Lq
	t = Ax
	u = Aw
	ag = Az
	ah = AA
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
hX:
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	cc = eG + 2
	lq = int32(int64(int32(int64(Ki<<(uint(dz)%32))+int64(lp))) + int64(Kj<<(uint(dz+8)%32)))
	yy = dz | 16
	goto hY
k:
	if uint32(yt) <= uint32(bz) {
		gX = bA
		l4 = bz
		gY = bY
		l5 = bZ
		goto aM
	}
	if uint32(bA) < uint32(yr) {
		T = bA
		eG = bz
		dz = bY
		lp = bZ
		goto hW
	}
	gX = bA
	l4 = bz
	gY = bY
	l5 = bZ
	goto aM
h4:
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cO)+1)) = uint8(Lo)
	bz = bX
	bY = cM
	bZ = cN
	bA = cO + 2
	goto k
h5:
	Ak = T - eN
	Al = 0
	gV = Al
	Am = Al
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = gV + T
	l2 = Ak + gV
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(Lj)
	An = 1
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(l2+An))))
	*(*uint8)(unsafe.Add(a, uint32(lZ+An))) = uint8(Lk)
	l3 = 2
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l3))))
	*(*uint8)(unsafe.Add(a, uint32(lZ+l3))) = uint8(Ll)
	Ao = 3
	eV = gV + Ao
	Ap = Am - Ao
	if uint32(l3) < uint32(bh+Ap) {
		gV = eV
		Am = Ap
		goto h6
	}
	gW = eV + T
	if eV == bh {
		bz = bX
		bY = cM
		bZ = cN
		bA = gW
		goto k
	}
	Aq = Ak + eV
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(Aq))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(Lm)
	Ar = gW + 1
	if eV != bh-2 {
		bz = bX
		bY = cM
		bZ = cN
		bA = Ar
		goto k
	}
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(Aq+1))))
	*(*uint8)(unsafe.Add(a, uint32(Ar))) = uint8(Ln)
	bz = bX
	bY = cM
	bZ = cN
	bA = gW + 2
	goto k
aN:
	if bg == 0 {
		goto h7
	}
	if uint32(bg) < uint32(aT) {
		goto h8
	}
	gQ = cK + (bg - aT)
	if uint32(bh) <= uint32(aT) {
		goto h9
	}
	zK = aT & 7
	if zK == 0 {
		goto ia
	}
	gR = 0
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+gR))))
	*(*uint8)(unsafe.Add(a, uint32(gR+T))) = uint8(KU)
	eR = gR + 1
	if zK != eR {
		gR = eR
		goto ib
	}
	zL = gQ + eR
	zM = aT - eR
	lQ = eR + T
ic:
	if 4294967288 < uint32(a5-(eM+gG+eK)+T) {
		eS = lQ
		goto F
	}
	bw = zL
	bx = lQ
	zN = zM
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(KV)
	zO = 1
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zO))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zO))) = uint8(KW)
	zP = 2
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zP))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zP))) = uint8(KX)
	zQ = 3
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zQ))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zQ))) = uint8(KY)
	zR = 4
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zR))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zR))) = uint8(KZ)
	zS = 5
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zS))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zS))) = uint8(K0)
	zT = 6
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zT))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zT))) = uint8(K1)
	zU = 7
	K2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zU))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zU))) = uint8(K2)
	lR = 8
	zV = bx + lR
	zW = zN - lR
	if zW != 0 {
		bw = bw + lR
		bx = zV
		zN = zW
		goto id
	}
	eS = zV
F:
	cd = eS - eN
	ce = eS
	by = bh - aT
n:
	if uint32(by) < 3 {
		gT = cd
		cO = ce
		gU = by
		goto aO
	}
	gS = 3
	zX = by - gS
	zY = base.I32_div_u_s(zX, gS)
	if zY&gS != gS {
		goto ie
	}
	lT = cd
	lU = ce
	lV = by
ig:
	if uint32(zX) < 9 {
		gT = lT
		cO = lU
		gU = lV
		goto aO
	}
	a7 = lT
	a8 = lU
	z7 = lV
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(K6)
	z8 = 1
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+z8))))
	*(*uint8)(unsafe.Add(a, uint32(a8+z8))) = uint8(K7)
	lW = 2
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+lW))))
	*(*uint8)(unsafe.Add(a, uint32(a8+lW))) = uint8(K8)
	z9 = 3
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+z9))))
	*(*uint8)(unsafe.Add(a, uint32(a8+z9))) = uint8(K9)
	Aa = 4
	La = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Aa))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Aa))) = uint8(La)
	Ab = 5
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ab))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ab))) = uint8(Lb)
	Ac = 6
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ac))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ac))) = uint8(Lc)
	Ad = 7
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ad))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ad))) = uint8(Ld)
	Ae = 8
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ae))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ae))) = uint8(Le)
	Af = 9
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Af))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Af))) = uint8(Lf)
	Ag = 10
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ag))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ag))) = uint8(Lg)
	Ah = 11
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ah))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ah))) = uint8(Lh)
	lX = 12
	Ai = a8 + lX
	Aj = a7 + lX
	lY = z7 - lX
	if uint32(lW) < uint32(lY) {
		a7 = Aj
		a8 = Ai
		z7 = lY
		goto ih
	}
	gT = Aj
	cO = Ai
	gU = lY
aO:
	if gU == 0 {
		bz = bX
		bY = cM
		bZ = cN
		bA = cO
		goto k
	}
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(Li)
	if gU == 2 {
		goto h4
	}
	bz = bX
	bY = cM
	bZ = cN
	bA = cO + 1
	goto k
aP:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(yU)+2)))
	eL = yT & 15
	if uint32(eL) <= uint32(dC) {
		goto ii
	}
	Kq = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	yV = int32(int64(Kq<<(uint(dC)%32)) + int64(ly))
	lz = dC + 8
	if uint32(eL) <= uint32(lz) {
		lA = lz
		gL = yV
		bX = cL + 1
		goto aQ
	}
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+1)))
	lA = dC + 16
	gL = int32(int64(Kr<<(uint(lz)%32)) + int64(yV))
	bX = cL + 2
aQ:
	yW = -1
	eM = gL & int32(int64(yW<<(uint(eL)%32))^int64(yW))
	cM = lA - eL
	cN = int32(uint32(gL) >> (uint(eL) % 32))
	eN = eK + eM
	yX = T - (gF + (lo - a5))
	if uint32(eN) <= uint32(yX) {
		goto h5
	}
	aT = eN - yX
	if uint32(aT) <= uint32(Kh) {
		goto aN
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2])))
	if Ks == 0 {
		goto aN
	}
	lB = bX
	lC = cM
	lD = cN
	lE = 8608837
	goto aL
h0:
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+2)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(Kk)
	bz = cc
	bY = bp
	bZ = bW
	bA = T + 1
	goto k
h1:
	yB = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+2)))
	eI = dA & 15
	if eI == 0 {
		goto ij
	}
	if uint32(eI) <= uint32(bp) {
		goto ik
	}
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	yC = bp + 8
	lr = int32(int64(Kl<<(uint(bp)%32)) + int64(bW))
	yD = cc + 1
il:
	yE = -1
	eJ = yD
	dB = yC - eI
	bh = lr&int32(int64(yE<<(uint(eI)%32))^int64(yE)) + yB
	ls = int32(uint32(lr) >> (uint(eI) % 32))
im:
	if uint32(dB) <= 14 {
		goto in
	}
	lt = ls
	cL = eJ
	yF = dB
io:
	gI = yw + lt&int32(int64(gH<<(uint(Kd)%32))^int64(gH))<<2
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+1)))
	yH = yF - yG
	yI = int32(uint32(lt) >> (uint(yG) % 32))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if lu&16 != 0 {
		yT = lu
		yU = gI
		dC = yH
		ly = yI
		goto aP
	}
	lv = lu
	yJ = gI
	lw = yH
	gJ = yI
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lv&64 == 0 {
		goto iq
	}
	lB = cL
	lC = lw
	lD = gJ
	lE = 8700350
	goto aL
ij:
	eJ = cc
	dB = bp
	bh = yB
	ls = bW
	goto im
ik:
	yC = bp
	lr = bW
	yD = cc
	goto il
in:
	Km = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	Kn = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+1)))
	lt = int32(int64(int32(int64(Km<<(uint(dB)%32))+int64(ls))) + int64(Kn<<(uint(dB+8)%32)))
	cL = eJ + 2
	yF = dB | 16
	goto io
iq:
	Ko = int32(*(*uint16)(unsafe.Add(a, uint32(yJ)+2)))
	yK = 2
	yL = -1
	gK = yw + Ko<<(uint(yK)%32) + gJ&int32(int64(yL<<(uint(lv)%32))^int64(yL))<<(uint(yK)%32)
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+1)))
	yN = lw - yM
	yO = int32(uint32(gJ) >> (uint(yM) % 32))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if lx&16 == 0 {
		lv = lx
		yJ = gK
		lw = yN
		gJ = yO
		goto ip
	}
	yT = lx
	yU = gK
	dC = yN
	ly = yO
	goto aP
h2:
	Kp = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+2)))
	yP = 2
	yQ = -1
	yR = yx + Kp<<(uint(yP)%32) + bW&int32(int64(yQ<<(uint(dA)%32))^int64(yQ))<<(uint(yP)%32)
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(yR)+1)))
	eH = yR
	bp = bp - yS
	bW = int32(uint32(bW) >> (uint(yS) % 32))
	goto hZ
ii:
	lA = dC
	gL = ly
	bX = cL
	goto aQ
h7:
	gM = cK + (yu - aT)
	if uint32(bh) <= uint32(aT) {
		goto ir
	}
	y2 = aT & 7
	if y2 == 0 {
		goto is
	}
	gN = 0
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(gM+gN))))
	*(*uint8)(unsafe.Add(a, uint32(gN+T))) = uint8(Kt)
	eO = gN + 1
	if y2 != eO {
		gN = eO
		goto it
	}
	y3 = gM + eO
	y4 = aT - eO
	lF = eO + T
iu:
	if 4294967288 < uint32(a5-(eM+gG+eK)+T) {
		eS = lF
		goto F
	}
	bq = y3
	br = lF
	y5 = y4
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(Ku)
	y6 = 1
	Kv = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y6))))
	*(*uint8)(unsafe.Add(a, uint32(br+y6))) = uint8(Kv)
	y7 = 2
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y7))))
	*(*uint8)(unsafe.Add(a, uint32(br+y7))) = uint8(Kw)
	y8 = 3
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y8))))
	*(*uint8)(unsafe.Add(a, uint32(br+y8))) = uint8(Kx)
	y9 = 4
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y9))))
	*(*uint8)(unsafe.Add(a, uint32(br+y9))) = uint8(Ky)
	za = 5
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(bq+za))))
	*(*uint8)(unsafe.Add(a, uint32(br+za))) = uint8(Kz)
	zb = 6
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(bq+zb))))
	*(*uint8)(unsafe.Add(a, uint32(br+zb))) = uint8(KA)
	zc = 7
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(bq+zc))))
	*(*uint8)(unsafe.Add(a, uint32(br+zc))) = uint8(KB)
	lG = 8
	zd = br + lG
	ze = y5 - lG
	if ze != 0 {
		bq = bq + lG
		br = zd
		y5 = ze
		goto iv
	}
	eS = zd
	goto F
ir:
	cd = gM
	ce = T
	by = bh
	goto n
is:
	y3 = gM
	y4 = aT
	lF = T
	goto iu
h8:
	zf = cK + (yv - aT)
	eP = aT - bg
	if uint32(bh) <= uint32(eP) {
		goto iw
	}
	zg = eP & 7
	if zg != 0 {
		goto ix
	}
	zi = zf
	lH = T
	zj = eP
iy:
	if uint32(bg+a5-(eM+gG+eK)+T) <= 4294967288 {
		goto iz
	}
	gP = lH
iA:
	lJ = bh - eP
	if uint32(lJ) <= uint32(bg) {
		goto iB
	}
	if yq == 0 {
		goto iC
	}
	lK = cK
	lL = gP
	zu = yq
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	*(*uint8)(unsafe.Add(a, uint32(lL))) = uint8(KL)
	lM = 1
	zv = lL + lM
	zw = lK + lM
	zx = zu - lM
	if zx != 0 {
		lK = zw
		lL = zv
		zu = zx
		goto iD
	}
	zy = zw
	lN = zv
	zz = bg & -8
iE:
	if 8 <= uint32(bg) {
		goto iF
	}
	lP = lN
iG:
	cd = lP - eN
	ce = lP
	by = lJ - bg
	goto n
iw:
	cd = zf
	ce = T
	by = bh
	goto n
ix:
	zh = cK + (yv + a5 - lo - gF) + (T - eM - eK)
	gO = 0
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KC = int32(*(*uint8)(unsafe.Add(a, uint32(gO+zh))))
	*(*uint8)(unsafe.Add(a, uint32(gO+T))) = uint8(KC)
	eQ = gO + 1
	if zg != eQ {
		gO = eQ
		goto iH
	}
	zi = eQ + zh
	lH = eQ + T
	zj = eP - eQ
	goto iy
iz:
	bs = zi
	bt = lH
	zk = zj
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(KD)
	zl = 1
	KE = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zl))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zl))) = uint8(KE)
	zm = 2
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zm))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zm))) = uint8(KF)
	zn = 3
	KG = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zn))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zn))) = uint8(KG)
	zo = 4
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zo))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zo))) = uint8(KH)
	zp = 5
	KI = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zp))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zp))) = uint8(KI)
	zq = 6
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zq))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zq))) = uint8(KJ)
	zr = 7
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zr))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zr))) = uint8(KK)
	lI = 8
	zs = bt + lI
	zt = zk - lI
	if zt != 0 {
		bs = bs + lI
		bt = zs
		zk = zt
		goto iI
	}
	gP = zs
	goto iA
iB:
	cd = cK
	ce = gP
	by = lJ
	goto n
iC:
	zy = cK
	lN = gP
	zz = bg
	goto iE
iF:
	bu = zy
	bv = lN
	zA = zz
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(KM)
	zB = 1
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zB))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zB))) = uint8(KN)
	zC = 2
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zC))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zC))) = uint8(KO)
	zD = 3
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zD))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zD))) = uint8(KP)
	zE = 4
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zE))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zE))) = uint8(KQ)
	zF = 5
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zF))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zF))) = uint8(KR)
	zG = 6
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zG))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zG))) = uint8(KS)
	zH = 7
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zH))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zH))) = uint8(KT)
	lO = 8
	zI = bv + lO
	zJ = zA - lO
	if zJ != 0 {
		bu = bu + lO
		bv = zI
		zA = zJ
		goto iJ
	}
	lP = zI
	goto iG
h9:
	cd = gQ
	ce = T
	by = bh
	goto n
ia:
	zL = gQ
	zM = aT
	lQ = T
	goto ic
ie:
	zZ = 3
	z0 = (zY + 1) & zZ
	eT = cd
	eU = ce
	z1 = z0
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(K3)
	lS = 1
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(eT+lS))))
	*(*uint8)(unsafe.Add(a, uint32(eU+lS))) = uint8(K4)
	z2 = 2
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(eT+z2))))
	*(*uint8)(unsafe.Add(a, uint32(eU+z2))) = uint8(K5)
	z3 = 3
	z4 = eU + z3
	z5 = eT + z3
	z6 = z1 - lS
	if z6 != 0 {
		eT = z5
		eU = z4
		z1 = z6
		goto iK
	}
	lT = z5
	lU = z4
	lV = by - z0*zZ
	goto ig
cw:
	eW = eE
	dD = cA
	eX = eF
	dE = cz
	md = AD
	bB = AE
	goto cy
cz:
	A1 = 0
	eY = eW
	eZ = dD
	A2 = eX
	A3 = AK
	A4 = dE
	A5 = me
	gZ = bB
	goto cD
cA:
	AW = eW
	AX = dD
	AY = eX
	AZ = dE
	A0 = AQ
	ml = AP
	goto cC
cE:
	A6 = 16205
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = A6
	av = R
	aw = bR
	r = g0
	s = eY
	ax = S
	p = A6
	t = eZ
	u = g1
	ag = bS
	ah = cb
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cF:
	A7 = 16191
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = A7
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0]))) = -1
	av = R
	aw = bR
	r = g0
	s = eY
	ax = S
	p = A7
	t = eZ
	u = g1
	ag = bS
	ah = cb
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cG:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 8700322
	Lw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = R
	aw = bR
	r = g0
	s = eY
	ax = S
	p = Lw
	t = eZ
	u = g1
	ag = bS
	ah = cb
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cq:
	Lx = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	Br = Lx
	Bs = dF
	Bt = e0
	Bu = dG
	Bv = g3
	goto cu
cr:
	Bm = e0
	Bn = dF
	Bo = dG
	mz = g3
	goto ct
ch:
	fa = g4
	dI = e3
	fb = g5
	dJ = e2
	mQ = By
	bD = Bz
	goto cj
ck:
	LD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	mZ = fa
	m0 = dI
	BW = fb
	m1 = mR
	BX = dJ
	g6 = bD
	BY = BF
	BZ = LD
	goto co
cl:
	BR = fa
	BS = dI
	BT = fb
	BU = dJ
	BV = BL
	mY = BK
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(dH)+24)) = 8700350
	LI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	av = dH
	aw = e1
	r = B0
	s = mZ
	ax = aU
	p = LI
	t = m0
	u = B1
	ag = e4
	ah = e5
	Q = e6
	ai = e7
	ay = e8
	az = mA
	aA = mB
	aB = mC
	aC = mD
	aD = mE
	aE = e9
	aF = mF
	aG = mG
	aH = mH
	aI = mI
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cf:
	if uint32(ch) <= uint32(dK) {
		goto iL
	}
	na = fc
	nb = dK
	nc = dL
	nd = g7
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nc == 0 {
		goto b3
	}
	Cc = 1
	Cd = nc - Cc
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	Ce = int32(int64(LJ<<(uint(nb)%32)) + int64(nd))
	Cf = na + Cc
	ne = nb + 8
	if uint32(ne) < uint32(ch) {
		na = Cf
		nb = ne
		nc = Cd
		nd = Ce
		goto iM
	}
	Cg = Cf
	Ch = ne
	Ci = Cd
	nf = Ce
iN:
	LK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[0]))) = LK + ch
	LL = *(*int32)(unsafe.Add(a, uint32(cg)+80))
	Cj = -1
	*(*int32)(unsafe.Add(a, uint32(cg)+80)) = LL + nf&int32(int64(Cj<<(uint(ch)%32))^int64(Cj))
	Ck = Ch - ch
	Cl = Cg
	Cm = Ci
	Cn = int32(uint32(nf) >> (uint(ch) % 32))
	goto cg
iL:
	Cg = fc
	Ch = dK
	Ci = dL
	nf = g7
	goto iN
b6:
	fl = ng - CA
	LM = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if uint32(fl) <= uint32(LM) {
		goto iO
	}
	LN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	if LN != 0 {
		*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(dM)+24)) = 8608837
		LO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
		av = dM
		aw = fd
		r = fe
		s = ff
		ax = ao
		p = LO
		t = fg
		u = fh
		ag = cP
		ah = dN
		Q = fi
		ai = dO
		ay = fj
		az = g8
		aA = g9
		aB = ha
		aC = hb
		aD = hc
		aE = fk
		aF = hd
		aG = he
		aH = hf
		aI = hg
		f = av
		l = aw
		e = r
		d = s
		c = ax
		G = p
		g = t
		h = u
		j = ag
		k = ah
		n = Q
		o = ai
		i = ay
		F = az
		aj = aA
		aJ = aB
		P = aC
		A = aD
		q = aE
		ak = aF
		aK = aG
		ap = aH
		aL = aI
		goto a
	}
iO:
	nh = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if uint32(nh) < uint32(fl) {
		goto iP
	}
	LR = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	ni = fl
	CC = LR + (nh - fl)
iQ:
	nj = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if uint32(ni) < uint32(nj) {
		goto iR
	}
	CD = nj
iS:
	nk = CC
	CF = nj
	nl = CD
	goto b7
iP:
	LP = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	LQ = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	CB = fl - nh
	ni = CB
	CC = LP + (LQ - CB)
	goto iQ
iR:
	CD = ni
	goto iS
b8:
	cQ = nl
	goto b9
ca:
	CL = nk
	CM = cQ
	np = dN
	goto cc
cd:
	bE = CL
	CN = CM
	bF = np
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LT = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(LT)
	CO = 1
	LU = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CO))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CO))) = uint8(LU)
	CP = 2
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CP))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CP))) = uint8(LV)
	CQ = 3
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CQ))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CQ))) = uint8(LW)
	CR = 4
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CR))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CR))) = uint8(LX)
	CS = 5
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CS))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CS))) = uint8(LY)
	CT = 6
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CT))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CT))) = uint8(LZ)
	CU = 7
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CU))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CU))) = uint8(L0)
	nq = 8
	CV = bF + nq
	CW = CN - nq
	if CW != 0 {
		bE = bE + nq
		CN = CW
		bF = CV
		goto iT
	}
	nr = CV
	goto ce
bV:
	*(*int32)(unsafe.Add(a, uint32(C3)+16)) = 0
	goto bW
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16186
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	hn = nQ
	cj = Db
	cR = Dc
	ho = nR
	goto L
bR:
	ci = hj
	goto bS
bT:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hk == 0 {
		hm = hi
		goto G
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(hk)+16))
	if C8 == 0 {
		hm = hi
		goto G
	}
	nS = *(*int32)(unsafe.Add(a, uint32(hk)+24))
	L5 = *(*int32)(unsafe.Add(a, uint32(hk)+20))
	hl = L5 - hj
	if uint32(nS) <= uint32(hl) {
		hm = hi
		goto G
	}
	if uint32(nS) < uint32(ci+hl) {
		goto iU
	}
	nT = ci
iV:
	if nT != 0 {
		goto iW
	}
iX:
	L6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hm = L6
G:
	if hm&512 == 0 {
		goto aR
	}
	L7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if L7&4 == 0 {
		goto aR
	}
	L8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Ma = Fn2122(m, L8, dP, ci)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Ma
aR:
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	C9 = Mb - ci
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C9
	nU = ci + dP
	Da = C9
	nV = dQ - ci
	goto bU
iU:
	nT = nS - hl
	goto iV
iW:
	base.MemoryCopy(m, hl+C8, dP, nT)
	goto iX
bQ:
	if cR == 0 {
		U = f
		V = l
		W = hn
		X = cj
		Y = c
		Z = ho
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	nW = 0
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(cj+nW))))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if nY == 0 {
		goto H
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(nY)+28))
	if Dd == 0 {
		goto H
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Md = *(*int32)(unsafe.Add(a, uint32(nY)+32))
	if uint32(Md) <= uint32(nZ) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nZ + 1
	*(*uint8)(unsafe.Add(a, uint32(nZ+Dd))) = uint8(nX)
H:
	cS = nW + 1
	if uint32(cS) < uint32(cR) {
		goto iZ
	}
	De = 0
i0:
	if De != 0 {
		nW = cS
		goto iY
	}
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Me&2 == 0 {
		goto aS
	}
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Mf&4 == 0 {
		goto aS
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Mh = Fn2122(m, Mg, cj, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Mh
aS:
	if nX == 0 {
		goto i1
	}
	y = f
	H = l
	D = n
	L = hn
	N = cj + cS
	z = c
	E = cR - cS
	O = ho
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
iZ:
	De = nX
	goto i0
i1:
	n0 = cj + cS
	n1 = cR - cS
	goto ad
bP:
	if cT == 0 {
		U = f
		V = l
		W = hp
		X = ck
		Y = c
		Z = hq
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	n2 = 0
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(ck+n2))))
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n4 == 0 {
		goto I
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(n4)+36))
	if Dg == 0 {
		goto I
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Mj = *(*int32)(unsafe.Add(a, uint32(n4)+40))
	if uint32(Mj) <= uint32(n5) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n5 + 1
	*(*uint8)(unsafe.Add(a, uint32(n5+Dg))) = uint8(n3)
I:
	cU = n2 + 1
	if uint32(cU) < uint32(cT) {
		goto i3
	}
	Dh = 0
i4:
	if Dh != 0 {
		n2 = cU
		goto i2
	}
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Mk&2 == 0 {
		goto aT
	}
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Ml&4 == 0 {
		goto aT
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Mn = Fn2122(m, Mm, ck, cU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Mn
aT:
	if n3 == 0 {
		goto i5
	}
	y = f
	H = l
	D = n
	L = hp
	N = ck + cU
	z = c
	E = cT - cU
	O = hq
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
i3:
	Dh = n3
	goto i4
i5:
	n6 = ck + cU
	n7 = cT - cU
	goto ac
bL:
	if 15 < uint32(b0) {
		goto i6
	}
	if dR == 0 {
		U = f
		V = l
		W = b0
		X = cl
		Y = c
		Z = fm
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	n8 = b0 + 8
	Dk = 1
	Dl = cl + Dk
	Dm = dR - Dk
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	n9 = int32(int64(Mo<<(uint(b0)%32)) + int64(fm))
	if 7 < uint32(b0) {
		goto i7
	}
	if Dm == 0 {
		goto i8
	}
	Dn = 2
	Mp = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	oa = b0 | 16
	hr = cl + Dn
	hs = dR - Dn
	ht = int32(int64(Mp<<(uint(n8)%32)) + int64(n9))
aU:
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Mq&4 == 0 {
		goto aV
	}
	Mr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	if ht == Mr {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8618199
	Ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = oa
	s = hr
	p = Ms
	t = hs
	u = ht
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
i6:
	oa = b0
	hr = cl
	hs = dR
	ht = fm
	goto aU
i7:
	oa = n8
	hr = Dl
	hs = Dm
	ht = n9
	goto aU
i8:
	y = f
	H = l
	D = n
	L = n8
	N = Dl
	z = c
	E = 0
	O = n9
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
aV:
	Do = 0
	Dp = Do
	Dq = hr
	Dr = hs
	Ds = Do
	goto bM
bN:
	Dt = 1
	*(*int32)(unsafe.Add(a, uint32(ob)+48)) = Dt
	*(*int32)(unsafe.Add(a, uint32(ob)+44)) = int32(uint32(Dj)>>9) & Dt
	goto bO
bE:
	dT = bb
	fn = a9
	dU = b1
	dV = dS
	goto o
bF:
	dT = Dx
	fn = oe
	dU = Dy
	dV = of
	goto o
bG:
	y = f
	H = l
	D = n
	L = oe
	N = Dx
	z = c
	E = 0
	O = of
	B = j
	I = k
	C = cV
	J = i
	K = q
	goto b
bH:
	dT = DA
	fn = og
	dU = DB
	dV = oh
	goto o
bI:
	y = f
	H = l
	D = n
	L = og
	N = DA
	z = c
	E = 0
	O = oh
	B = j
	I = k
	C = cV
	J = i
	K = q
	goto b
bJ:
	dT = DD
	fn = oi
	dU = DE
	dV = oj
	goto o
bK:
	y = f
	H = l
	D = n
	L = oi
	N = DD
	z = c
	E = 0
	O = oj
	B = j
	I = k
	C = cV
	J = i
	K = q
	goto b
ab:
	goto bD
bk:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16210
	Fw = J
	goto Y
bj:
	m.StepsLeft = b
	return 0
bl:
	MJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cW = MJ - ba
	oo = *(*int32)(unsafe.Add(a, uint32(z)+32))
	MK = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if MK != 0 {
		goto i9
	}
	dX = oo & 65535
	dY = int32(uint32(oo) >> 16)
	if ba == 1 {
		goto ja
	}
	if cW != 0 {
		goto jb
	}
	Fn = 1
jc:
	oO = Fn
aW:
	oP = oO
jd:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = oP
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = oP
	goto bm
i9:
	m.StepsLeft = b - 1
	ML = Fn2122(m, oo, cW, ba)
	a = m.M
	b = m.StepsLeft
	oP = ML
	goto jd
ja:
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	op = dX + MM
	if 65520 < uint32(op) {
		goto je
	}
	oq = op
jf:
	DO = oq + dY
	DP = DO << 16
	if 65520 < uint32(DO) {
		goto jg
	}
	DQ = DP
jh:
	oO = DQ | oq
	goto aW
je:
	oq = op - 65521
	goto jf
jg:
	DQ = DP + 983040
	goto jh
jb:
	if 16 <= uint32(ba) {
		goto ji
	}
	if ba == 0 {
		fq = dX
		oF = dY
		goto aX
	}
	EF = ba & 3
	if EF == 0 {
		goto jj
	}
	EG = ba
	oz = cW
	EH = dX
	EI = dY
	EJ = EF
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = 1
	EK = oz + oA
	EL = EG - oA
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(oz))))
	oB = EH + Nj
	EM = oB + EI
	EN = EJ - oA
	if EN != 0 {
		EG = EL
		oz = EK
		EH = oB
		EI = EM
		EJ = EN
		goto jk
	}
	EO = EL
	EP = EK
	oC = oB
	oD = EM
jl:
	if uint32(ba) < 4 {
		fq = oC
		oF = oD
		goto aX
	}
	EQ = EO
	d0 = EP
	ER = oC
	ES = oD
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	ET = ER + Nk
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(d0+1))))
	EU = ET + Nl
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(d0+2))))
	EV = EU + Nm
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(d0+3))))
	oE = EV + Nn
	EW = oE + (EV + (EU + (ET + ES)))
	EX = 4
	EY = EQ - EX
	if EY != 0 {
		EQ = EY
		d0 = d0 + EX
		ER = oE
		ES = EW
		goto jm
	}
	fq = oE
	oF = EW
aX:
	EZ = 65521
	No = base.I32_rem_u_s(oF, EZ)
	if 65520 < uint32(fq) {
		goto jn
	}
	E0 = fq
jo:
	oO = No<<16 | E0
	goto aW
aY:
	Fn = Fm<<16 | Fl
	goto jc
J:
	Fk = 65521
	Nu = base.I32_rem_u_s(oN, Fk)
	Nv = base.I32_rem_u_s(oM, Fk)
	Fl = Nv
	Fm = Nu
	goto aY
aZ:
	if uint32(fp) < 4 {
		oM = oJ
		oN = oK
		goto J
	}
	Fb = E9
	d1 = Fa
	Fc = oJ
	Fd = oK
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	Fe = Fc + Nq
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(d1+1))))
	Ff = Fe + Nr
	Ns = int32(*(*uint8)(unsafe.Add(a, uint32(d1+2))))
	Fg = Ff + Ns
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(d1+3))))
	oL = Fg + Nt
	Fh = oL + (Fg + (Ff + (Fe + Fd)))
	Fi = 4
	Fj = Fb - Fi
	if Fj != 0 {
		Fb = Fj
		d1 = d1 + Fi
		Fc = oL
		Fd = Fh
		goto jp
	}
	oM = oL
	oN = Fh
	goto J
jq:
	E1 = fp
	oG = ow
	E2 = ox
	E3 = oy
	E4 = EE
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = 1
	E5 = oG + oH
	E6 = E1 - oH
	Np = int32(*(*uint8)(unsafe.Add(a, uint32(oG))))
	oI = E2 + Np
	E7 = oI + E3
	E8 = E4 - oH
	if E8 != 0 {
		E1 = E6
		oG = E5
		E2 = oI
		E3 = E7
		E4 = E8
		goto jr
	}
	E9 = E6
	Fa = E5
	oJ = oI
	oK = E7
	goto aZ
ji:
	if 5552 <= uint32(ba) {
		goto js
	}
	Ef = cW
	Eg = ba
	Eh = dX
	Ei = dY
jt:
	au = Ef
	Ej = Eg
	Ek = Eh
	El = Ei
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	Em = Ek + M3
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	En = Em + M4
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	Eo = En + M5
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(au+3))))
	Ep = Eo + M6
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(au+4))))
	Eq = Ep + M7
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(au+5))))
	Er = Eq + M8
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(au+6))))
	Es = Er + M9
	Na = int32(*(*uint8)(unsafe.Add(a, uint32(au+7))))
	Et = Es + Na
	Nb = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	Eu = Et + Nb
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(au+9))))
	Ev = Eu + Nc
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(au+10))))
	Ew = Ev + Nd
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(au+11))))
	Ex = Ew + Ne
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(au+12))))
	Ey = Ex + Nf
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(au+13))))
	Ez = Ey + Ng
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(au+14))))
	EA = Ez + Nh
	EB = 15
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(au+EB))))
	hw = EA + Ni
	ov = Em + El + En + Eo + Ep + Eq + Er + Es + Et + Eu + Ev + Ew + Ex + Ey + Ez + EA + hw
	EC = 16
	ED = au + EC
	hx = Ej - EC
	if uint32(EB) < uint32(hx) {
		au = ED
		Ej = hx
		Ek = hw
		El = ov
		goto ju
	}
	if hx == 0 {
		oM = hw
		oN = ov
		goto J
	}
	ow = ED
	fp = hx
	ox = hw
	oy = ov
jv:
	EE = fp & 3
	if EE != 0 {
		goto jq
	}
	E9 = fp
	Fa = ow
	oJ = ox
	oK = oy
	goto aZ
js:
	or = cW
	DR = ba
	DS = dX
	DT = dY
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DU = DS
	DV = DT
	os = 0
jx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = or + os
	MN = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	DW = DU + MN
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+1))))
	DX = DW + MO
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(aN+2))))
	DY = DX + MP
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN+3))))
	DZ = DY + MQ
	MR = int32(*(*uint8)(unsafe.Add(a, uint32(aN+4))))
	D0 = DZ + MR
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(aN+5))))
	D1 = D0 + MS
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(aN+6))))
	D2 = D1 + MT
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(aN+7))))
	D3 = D2 + MU
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	D4 = D3 + MV
	MW = int32(*(*uint8)(unsafe.Add(a, uint32(aN+9))))
	D5 = D4 + MW
	MX = int32(*(*uint8)(unsafe.Add(a, uint32(aN+10))))
	D6 = D5 + MX
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(aN+11))))
	D7 = D6 + MY
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN+12))))
	D8 = D7 + MZ
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+13))))
	D9 = D8 + M0
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+14))))
	Ea = D9 + M1
	M2 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+15))))
	ot = Ea + M2
	Eb = DW + DV + DX + DY + DZ + D0 + D1 + D2 + D3 + D4 + D5 + D6 + D7 + D8 + D9 + Ea + ot
	Ec = os + 16
	if Ec != 5552 {
		DU = ot
		DV = Eb
		os = Ec
		goto jx
	}
	Ed = 65521
	hu = base.I32_rem_u_s(Eb, Ed)
	hv = base.I32_rem_u_s(ot, Ed)
	Ee = 5552
	ou = or + Ee
	dZ = DR - Ee
	if 5551 < uint32(dZ) {
		or = ou
		DR = dZ
		DS = hv
		DT = hu
		goto jw
	}
	if dZ == 0 {
		Fl = hv
		Fm = hu
		goto aY
	}
	if uint32(dZ) < 16 {
		ow = ou
		fp = dZ
		ox = hv
		oy = hu
		goto jv
	}
	Ef = ou
	Eg = dZ
	Eh = hv
	Ei = hu
	goto jt
jj:
	EO = ba
	EP = cW
	oC = dX
	oD = dY
	goto jl
jn:
	E0 = fq - EZ
	goto jo
bn:
	Fo = 64
	goto bo
bp:
	Fp = 128
	goto bq
br:
	Fr = Fq
	goto bs
bt:
	Fs = Fq
	goto bu
bv:
	oR = D
	goto bw
bx:
	Ft = oR
	goto by
bz:
	Fu = Ft
	goto bA
bB:
	Fv = oR
	goto bC
}
func Fn4839(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, kM, c, kN, kO, F, kP, p, bq, br, kQ, kR, kS, at, kT, kU int32
	var kV, kW, kX, au, kY, bs, kZ, k0, bt, k1, bu, eG, k2, eH, k3, W int32
	var eI, eJ, k4, k5, k6, k7, eK, eL, k8, k9, la, bv, lb, lc, ld, le int32
	var lf, lg, lh, li, f, lj, bw, bx, lk, eM, by, bz, bA, eN, eO, eP int32
	var bB, eQ, bC, eR, eS, bD, ll, eT, lm, ln, bE, eU, lo, lp, bF, bG int32
	var lq, eV, bH, eW, av, aw, lr, eX, ls, lt, eY, bI, eZ, bJ, e0, lu int32
	var ax, lv, ay, lw, e1, lx, ly, lz, lA, lB, lC, e2, lD, lE, lF, bK int32
	var lG, lH, lI, lJ, e3, e4, lK, e5, bL, lL, lM, lN, lO, e6, lP, e7 int32
	var lQ, e8, lR, j, lS, lT, lU, lV, e9, fa, lW, lX, lY, lZ, fb, l1 int32
	var l2, l3, az, l4, bM, l5, l6, bN, l7, bO, fc, l8, fd, l9, X, fe int32
	var ff, ma, mb, fg, mc, md, fh, me, mf, mg, fi, mh, mi, mj, fj, mk int32
	var ml, mm, bP, mn, mo, mp, mq, fk, Y, k, fl, mr, ms, fm, mt, fn int32
	var mu, mv, mw, mx, my, fo, mz, fp, mA, fq, mB, mC, fr, mD, fs, ft int32
	var bQ, bR, bS, bT, mE, mF, fu, fv, bU, mG, mH, mI, mJ, mK, fw, mL int32
	var mM, fx, mN, mO, bV, mP, aA, aB, fy, fz, fA, mQ, mR, fB, mS, mT int32
	var aC, mU, fC, mV, mW, mX, bW, mY, fD, mZ, fE, m0, bX, bY, m1, m2 int32
	var fF, m3, m4, aD, fG, m5, m6, bZ, fH, fI, b0, fJ, m7, fK, b1, fL int32
	var m8, m9, fM, na, nb, aE, nc, nd, fN, l, ne, nf, ng, fO, fP, nh int32
	var b2, b3, ni, fQ, nj, fR, nk, fS, nl, nm, nn, no, b4, np, fT, nq int32
	var fU, nr, ns, nt, nu, nv, fV, fW, nw, nx, ny, nz, nA, fX, fY, fZ int32
	var nB, nC, nD, b5, nE, nF, nG, f0, nH, nI, nJ, nK, nL, nM, nN, aF int32
	var nO, nP, nQ, nR, b6, nS, nT, nU, nV, f1, nW, f2, nX, f3, f4, f5 int32
	var nY, nZ, n0, n1, n2, n3, b7, n4, n5, n6, n7, n8, b8, n9, oa, ob int32
	var oc, od, oe, f6, of, og, oh, oi, oj, ok, b9, ol, om, on, oo, op int32
	var oq, G, or, os, ot, ou, ov, ca, ow, ox, oy, oz, oA, oB, oC, oD int32
	var f7, oE, f8, oF, f9, oG, oH, oI, oJ, oK, oL, oM, oN, cb, oO, oP int32
	var oQ, cc, aG, oR, aH, H, ga, Z, aI, aJ, gb, oS, oT, gc, oU, cd int32
	var ce, gd, ge, oV, oW, gf, oX, n, gg, gh, cf, aK, cg, oY, aL, gi int32
	var oZ, o0, gj, gk, gl, I, gm, o1, o2, o3, o4, gn, o5, o6, o7, o8 int32
	var gp, gq, gr, o9, pa, aM, gs, J, pb, aN, pc, ch, pd, pe, ci, pf int32
	var cj, gt, pg, gu, ph, aa, gv, pi, pj, pk, gw, pl, pm, pn, gx, gy int32
	var aO, gz, gA, po, pp, gB, pq, gC, pr, gD, ps, pt, pu, pv, gE, pw int32
	var px, py, pz, pA, pB, pC, pD, gF, pE, gG, pF, gH, pG, pH, pI, pJ int32
	var pK, ck, pL, pM, pN, gI, pO, pP, gJ, pQ, pR, aP, ab, aQ, cl, cm int32
	var gK, cn, pS, pT, gL, pU, pV, pW, pX, pY, pZ, p0, p1, gM, p2, gN int32
	var p3, gO, p4, p5, co, gP, cp, p6, gQ, p7, gR, p8, gS, p9, qa, qb int32
	var K, gT, qc, qd, qe, gU, gV, qf, cq, ac, cr, cs, gW, gX, qg, gY int32
	var qh, aR, ct, qi, aS, gZ, cu, cv, qj, qk, ad, ql, qm, cw, aT, qn int32
	var aU, qo, g0, cx, qp, qq, g1, qr, qs, g2, cy, qt, cz, qu, qv, qw int32
	var g3, qx, g4, qy, qz, cA, qA, qB, o, t, qC, cB, qD, g5, aV, cC int32
	var aW, qE, aX, g6, qF, qG, qH, g7, qI, qJ, qK, g8, qL, qM, qN, qO int32
	var qP, g9, aY, qQ, ha, qR, qS, qT, hb, qU, qV, qW, qX, hc, qY, hd int32
	var qZ, q0, q1, cD, he, hf, hg, q2, aZ, cE, q3, hh, q4, a0, q5, hi int32
	var q6, hj, q7, hk, q8, q9, ra, hl, rb, rc, rd, re, rf, rg, rh, hm int32
	var ri, hn, rj, ho, rk, hp, rl, rm, rn, hq, ro, hr, rp, hs, rq, ht int32
	var rr, rs, rt, hu, ru, rv, rw, cF, rx, hv, hw, ry, rz, rA, hx, rB int32
	var hy, rC, rD, rE, cG, rF, hz, hA, rG, hB, rH, hC, rI, hD, rJ, rK int32
	var rL, rM, rN, rO, hE, rP, rQ, hF, rR, hG, rS, rT, rU, rV, rW, rX int32
	var rY, rZ, hH, r0, h, r1, hI, hJ, r2, r3, cH, cI, r4, hK, cJ, hL int32
	var a1, a2, r5, hM, r6, r7, hN, cK, hO, cL, hP, r8, hQ, r9, sa, sb int32
	var sc, hR, sd, se, ae, hS, sf, A, hT, sg, sh, si, sj, hU, hV, sk int32
	var hW, cM, cN, cO, sl, cP, sm, sn, hX, so, v, sp, hY, hZ, cQ, cR int32
	var cS, cT, sq, sr, h0, h1, cU, ss, st, cV, su, sv, sw, sx, sy, sz int32
	var sA, sB, cW, cX, cY, cZ, h2, a3, sC, sD, q, h3, sE, h4, r, L int32
	var af, sF, sG, sH, sI, sJ, sK, sL, sM, ag, sN, sO, sP, sQ, sR, s int32
	var c0, sS, sT, sU, B, sV, c1, h5, sW, sX, c2, c3, sY, h6, c4, h7 int32
	var a4, a5, sZ, h8, s0, s1, h9, c5, ia, c6, c7, c8, c9, s2, ib, da int32
	var db, dc, ic, id, ie, dd, ig, de, s3, s4, s5, ih, s6, s7, ii, ij int32
	var df, s8, s9, ta, tb, tc, td, te, ik, tf, tg, th, ti, tj, il, tk int32
	var im, dg, dh, tl, tm, di, dj, N, tn, in, to, tp, tq, io, tr, ts int32
	var ip, iq, tt, ir, tu, is, tv, it, tw, dk, i, tx, dl, ty, tz, tA int32
	var tB, dm, dn, tC, iu, tD, tE, tF, tG, tH, iv, tI, tJ, tK, tL, tM int32
	var tN, tO, tP, iw, a6, tQ, a7, O, ix, tR, iy, tS, a8, tT, tU, iz int32
	var a9, iA, do, tV, tW, tX, tY, dp, ba, tZ, t0, ah, t1, t2, dq, iB int32
	var iC, t3, iD, dr, ds, iE, iF, t4, iG, iH, iI, t5, iJ, t6, t7, t8 int32
	var t9, ua, iK, w, iL, iM, ub, iN, iO, dt, du, dv, iP, uc, bb, ud int32
	var iQ, ai, ue, uf, dw, ug, iR, iS, iT, uh, iU, ui, uj, uk, P, ul int32
	var iV, iW, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, dx, iX, iY, uD, iZ, bc, uE, uF, uG, uH, dy, uI, uJ int32
	var g, i0, Q, i1, i2, dz, i3, uK, i4, i5, dA, aj, dB, bd, i6, ak int32
	var uL, e, uM, uN, uO, uP, uQ, uR, uS, uT, i7, uU, i8, R, al, uV int32
	var uW, dC, i9, uX, uY, dD, dE, uZ, ja, dF, jb, be, bf, u0, jc, u1 int32
	var u2, jd, dG, je, dH, jf, jg, u3, jh, u4, u5, u6, u7, ji, u8, u9 int32
	var dI, jj, jk, va, jl, dJ, vb, vc, vd, ve, jm, bg, vf, vg, vh, jn int32
	var dK, am, vi, vj, jo, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu int32
	var vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, u, vI, vJ int32
	var C, vK, S, vL, vM, jp, vN, vO, dL, vP, vQ, jq, jr, bh, dM, vR int32
	var js, vS, vT, vU, vV, jt, vW, vX, vY, vZ, ju, v0, v1, dN, jv, jw int32
	var jx, jy, v2, v3, jz, v4, jA, an, v5, v6, dO, x, v7, v8, v9, wa int32
	var jB, jC, jD, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn int32
	var jE, jF, jG, dP, dQ, wo, dR, wp, y, wq, wr, jH, jI, jJ, jK, dS int32
	var dT, dU, dV, ws, wt, jL, jM, dW, wu, wv, ww, wx, wy, jN, wz, jO int32
	var wA, jP, wB, wC, wD, dX, jQ, jR, dY, dZ, d0, d1, wE, wF, jS, jT int32
	var d2, wG, jU, jV, jW, d3, d4, d5, d6, wH, wI, jX, jY, d7, wJ, jZ int32
	var wK, d8, d9, ea, eb, wL, bi, wM, j0, wN, j1, ec, ed, ee, wO, ef int32
	var wP, wQ, wR, j2, j3, wS, wT, wU, wV, wW, wX, ao, wY, D, wZ, bj int32
	var w0, j4, w1, w2, eg, j5, w3, eh, j6, j7, w4, j8, w5, w6, w7, w8 int32
	var w9, xa, xb, ap, E, j9, xc, xd, ka, xe, ei, ej, kb, xf, ek, el int32
	var xg, xh, xi, xj, xk, xl, xm, T, em, en, eo, kc, xn, kd, xo, ke int32
	var xp, kf, xq, xr, bk, xs, bl, kg, kh, xt, xu, xv, U, ep, xw, eq int32
	var xx, xy, aq, er, bm, ki, bn, es, et, kj, xz, kk, xA, kl, xB, km int32
	var xC, xD, bo, xE, xF, xG, xH, kn, ko, eu, kp, ev, kq, xI, z, xJ int32
	var xK, xL, xM, xN, xO, kr, ks, xP, ew, ex, xQ, ey, ez, eA, kt, ku int32
	var kv, eB, kw, eC, xR, xS, xT, xU, kx, xV, xW, xX, ky, xY, xZ, x0 int32
	var x1, x2, x3, kz, x4, x5, x6, kA, x7, x8, x9, ya, yb, yc, yd, bp int32
	var ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, kB, yp, yq, yr, kC int32
	var ys, yt, eD, yu, yv, yw, kD, yx, kE, yy, kF, yz, yA, yB, yC, yD int32
	var kG, V, kH, kI, yE, yF, kJ, yG, yH, yI, yJ, yK, yL int32
	var yM, kK, ar, eE, yN, yO, as, eF, yP, yQ, kL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lo, mc, mu, mM, mQ, mS, nZ, n2, og, oj, oJ, oM, o1, pB, pD, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pO, qo, rd, rg, rv, r2, r9, sW, td, uP, uX, wm, xh, x7, yb, yl
	_, _ = yp, yA
	d = 0
	kM = m.G0
	c = kM - 592
	m.G0 = c
	if l0 == d {
		goto f
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = kN
	kO = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if kO&1 == 0 {
		goto C
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(F == 70)|base.B2i32(F == 132)|(base.B2i32(F == 138)|base.B2i32(F == 279))|(base.B2i32(F == 539)|base.B2i32(F == 776)) != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4849(m, 0)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
C:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch p - 262 {
	case 0:
		goto aJ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 18:
		goto h
	case 14:
		goto aK
	case 15:
		goto aL
	case 16:
		goto aM
	case 17:
		goto aN
	case 19:
		goto aO
	case 20:
		goto aP
	case 21:
		goto aQ
	case 22:
		goto aR
	case 23, 24:
		goto aS
	default:
	}
	switch p - 532 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	case 3, 5, 8, 9, 11, 12:
		goto h
	case 4:
		goto aW
	case 6:
		goto aX
	case 7:
		goto aY
	case 10:
		goto aZ
	case 13:
		goto a0
	default:
	}
	switch p - 68 {
	case 0, 2:
		goto a1
	case 1:
		goto h
	case 3:
		goto a2
	default:
	}
	switch p - 772 {
	case 0:
		goto a3
	case 1, 3:
		goto h
	case 2:
		goto a4
	case 4:
		goto a5
	default:
	}
	switch p - 1024 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	switch p - 132 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	switch p - 139 {
	case 0:
		goto bb
	case 1, 2, 3:
		goto h
	case 4:
		goto bc
	default:
	}
	switch p - 518 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
h:
	hE = c + 568
	m.StepsLeft = b - 1
	Fn4850(m, hE, l0)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4879(m, hE)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
b:
	yD = *(*int32)(unsafe.Add(a, _consts[5]))
	kG = yD
bf:
	if kG == 0 {
		goto f
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(V == 70)|base.B2i32(V == 132)|(base.B2i32(V == 138)|base.B2i32(V == 279))|(base.B2i32(V == 539)|base.B2i32(V == 776)) != 0 {
		goto f
	}
	kH = *(*int32)(unsafe.Add(a, _consts[6]))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+64))
	if kI != 0 {
		goto bg
	}
D:
	m.StepsLeft = b - 1
	kJ = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	yH = 105
	*(*uint8)(unsafe.Add(a, uint32(kJ)+24)) = uint8(yH)
	yI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(kJ)+16)) = yI
f:
	m.G0 = c + 592
	m.StepsLeft = b
	return
E:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8487766, 0)
	a = m.M
	b = m.StepsLeft
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8441268, 0)
	a = m.M
	b = m.StepsLeft
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8399490, 0)
	a = m.M
	b = m.StepsLeft
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
a3:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	bj = Fn5017(m, 4, wZ, 0)
	a = m.M
	b = m.StepsLeft
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[7]))
	w1 = *(*int32)(unsafe.Add(a, _consts[8]))
	w2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if w2|ao == 0 {
		goto bh
	}
	eg = *(*int32)(unsafe.Add(a, _consts[9]))
	if eg == 0 {
		goto s
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(eg)+20))
	w3 = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	eh = w3 + j5*24 - 16
	j6 = j5 + 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = j6 - 1
	if j7 == 0 {
		goto s
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	j8 = eh - 24
	if w4 == 0 {
		eh = j8
		j6 = j7
		goto bi
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(j8+16)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+4))
	w7 = *(*int32)(unsafe.Add(a, _consts[6]))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+64))
	if w6 != w8 {
		goto s
	}
	m.StepsLeft = b - 1
	w9 = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	xb = 0
	*(*uint8)(unsafe.Add(a, uint32(w9)+24)) = uint8(xb)
s:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	j9 = E + 1
	*(*int32)(unsafe.Add(a, uint32(ap)+92)) = j9
	xc = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	xd = *(*int32)(unsafe.Add(a, uint32(ap)+100))
	m.StepsLeft = b - 1
	ka = Fn5019(m, xd, 16, j9, 0)
	a = m.M
	b = m.StepsLeft
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+100)) = ka
	ei = ka + E<<4
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ei))) = xc
	if ao != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[7])) = E
	m.StepsLeft = b - 1
	Fn4839(m, wY)
	a = m.M
	b = m.StepsLeft
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	xk = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if xk != 0 {
		goto bl
	}
bm:
	T = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(em) <= uint32(T) {
		goto bn
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D+12+T<<2)))
	xs = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	kg = 0
	kh = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if kh != 0 {
		goto bo
	}
	U = kg
	ep = em
bp:
	xw = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	m.StepsLeft = b - 1
	eq = Fn5017(m, 4, xw-1, 0)
	a = m.M
	b = m.StepsLeft
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	xy = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = xy
	aq = T + 1
	er = 0
	bm = kg
	ki = -1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(bn) <= uint32(er) {
		goto br
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bm+(bl+12))))
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if xE != 64 {
		goto F
	}
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2)))
	if xF == 0 {
		goto bs
	}
	xG = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	xH = Fn4804(m, xG)
	a = m.M
	b = m.StepsLeft
	kn = xH
bt:
	if kn != 0 {
		goto F
	}
	ko = *(*int32)(unsafe.Add(a, _consts[6]))
	eu = *(*int32)(unsafe.Add(a, uint32(ko)+64))
	kp = 1
	ev = er + kp
	kq = ev - kp
	if kq|T == 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	z = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	xK = 363
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(xK)
	m.StepsLeft = b - 1
	xL = Fn4830(m, bo)
	a = m.M
	b = m.StepsLeft
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xN = Fn4898(m, xL)
	a = m.M
	b = m.StepsLeft
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = xN
	kr = *(*int32)(unsafe.Add(a, _consts[6]))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+56))
	*(*int32)(unsafe.Add(a, uint32(kr)+56)) = ks + 4
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ks
	if U != 0 {
		goto bw
	}
	xU = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+27)) = uint8(xU)
	kx = -1
bx:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = kx
	if base.B2i32(aq != ep)|base.B2i32(bn != ev) == 0 {
		goto by
	}
bz:
	if bn != ev {
		goto bA
	}
bB:
	er = kq + 1
	bm = bm + 4
	ki = eu
	goto bq
aX:
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jF = *(*int32)(unsafe.Add(a, _consts[5]))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dP = jE + 12
	dQ = d
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wo = *(*int32)(unsafe.Add(a, uint32(jE)+8))
	if uint32(dQ) < uint32(wo) {
		goto bD
	}
	if jG == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4839(m, jG)
	a = m.M
	b = m.StepsLeft
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = jF
	kG = jF
	goto bf
a1:
	m.StepsLeft = b - 1
	wm = Fn4836(m, 0, l0, 1)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	goto b
a8:
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
	if vI&16 != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8482808, 0)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if i0&268435456 == 0 {
		goto bF
	}
	vo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = vo
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8497725, c+336)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ub = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	iO = 36
	dt = iK + 12
	du = ub
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(dt)))
	iP = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	uc = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	m.StepsLeft = b - 1
	bb = Fn4787(m, uc+8)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	iQ = 0
	if iP == iQ {
		dw = iQ
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(iP)+8))
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if ue&64 != 0 {
		dw = ai
		goto H
	}
	uf = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = uf + 1
	dw = ai
H:
	kK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = kK
	if iL != 0 {
		goto bH
	}
	iS = 0
	eE = kK
bI:
	if base.B2i32(iN&iO != iO) == 0 {
		goto bJ
	}
	iT = c + 568
	m.StepsLeft = b - 1
	Fn4820(m, iT, dv+12, 0)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	iU = 0
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if base.B2i32(iS&33554431 == iU)|base.B2i32(ui == 11) == iU {
		goto bK
	}
bL:
	yO = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = yO
	m.StepsLeft = b - 1
	P = Fn787(m, w, bb, c+568, iN, dw, c+360)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	if iM == 0 {
		goto I
	}
	iV = P + 20
	iW = 0
	m.StepsLeft = b - 1
	Fn4844(m, iV, iM, iW, 16, iW)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	un = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	uo = Fn245(m, un, 8733425, 10, 0)
	a = m.M
	b = m.StepsLeft
	if uo != 0 {
		goto bM
	}
bN:
	ur = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.StepsLeft = b - 1
	us = Fn245(m, ur, 8701460, 8, 0)
	a = m.M
	b = m.StepsLeft
	if us == 0 {
		goto I
	}
	ut = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ut | 268435456
	uu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = uu&-16781313 | 16777216
I:
	dt = dt + 4
	du = du - 1
	goto bG
aY:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	tx = *(*int32)(unsafe.Add(a, uint32(i)+292))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(i)+276))
	m.StepsLeft = b - 1
	tA = Fn5015(m, tx, (ty+tz)<<3)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+292)) = tA
	dm = dl + 12
	dn = d
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if uint32(dn) < uint32(tC) {
		goto bP
	}
	if dk == 0 {
		goto b
	}
	a6 = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if uint32(tQ) <= uint32(a6) {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(dk+12+a6<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if tR == 540 {
		goto bR
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+2)))
	if dp&16 != 0 {
		goto bS
	}
	if dp&64 != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	ba = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4893(m, ix, ba)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dp
	if O == 0 {
		goto bU
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O)+8))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if t1&64 != 0 {
		dq = ah
		goto J
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = t2 + 1
	dq = ah
J:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = dq
	iB = ba
	iC = 296
bV:
	t3 = *(*int32)(unsafe.Add(a, _consts[10]))
	iD = iC + t3
	dr = *(*int32)(unsafe.Add(a, uint32(iD)))
	if dr == 0 {
		goto bW
	}
	ds = dr
	iE = -1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = iE + 1
	t4 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if t4 != 0 {
		ds = ds + 4
		iE = iF
		goto bX
	}
	iG = iF
bY:
	iH = iG << 2
	m.StepsLeft = b - 1
	iI = Fn5015(m, dr, iH+8)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	iJ = iI + iH
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iB
	*(*int32)(unsafe.Add(a, uint32(iJ+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(iD))) = iI
	a6 = a6 + 1
	goto bQ
a2:
	it = 0
	m.StepsLeft = b - 1
	Fn4838(m, it, l0, it)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto b
a0:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	im = *(*int32)(unsafe.Add(a, uint32(tk)+8))
	dg = il + 12
	dh = d
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = *(*int32)(unsafe.Add(a, uint32(il)+8))
	if uint32(tl) <= uint32(dh) {
		goto b
	}
	tm = *(*int32)(unsafe.Add(a, uint32(im)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dg)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+8))
	N = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	in = Fn4892(m, im+16, tm, N+16, tn)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if tp&64 != 0 {
		goto K
	}
	tq = *(*int32)(unsafe.Add(a, uint32(N)))
	io = tq - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = io
	if io != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4966(m, N)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = in
	ts = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if ts&64 != 0 {
		goto b0
	}
	ip = 262
b1:
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = ip
	m.StepsLeft = b - 1
	iq = Fn592(m, 143, di)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if ir != 0 {
		goto b2
	}
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(di)+2)))
	is = tu
b3:
	*(*uint16)(unsafe.Add(a, uint32(iq)+2)) = uint16(is)
	m.StepsLeft = b - 1
	Fn4891(m, iq)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	dg = dg + 4
	dh = dh + 1
	goto bZ
bc:
	m.StepsLeft = b - 1
	Fn4891(m, l0)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	goto b
bb:
	cW = d
	cX = d
	cY = d
	cZ = l0 + 12
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(cW) < uint32(h2) {
		goto b5
	}
	if cY == 0 {
		goto b
	}
	if 3 <= uint32(h2) {
		goto b6
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = df
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4844(m, c+544, s8, df, 64, df)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	ta = 210
	*(*uint8)(unsafe.Add(a, uint32(cX)+24)) = uint8(ta)
	tb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(tb)
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 13
	tc = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = tc
	m.StepsLeft = b - 1
	td = Fn4890(m, c+568)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, _consts[6]))
	tf = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = tf | 268435456
	goto b
aZ:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	sf = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if sf == 0 {
		goto b7
	}
	if ae == 0 {
		goto b8
	}
	sh = *(*int32)(unsafe.Add(a, _consts[12]))
	if sh == 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8723450, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	rW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+8))
	rY = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if rY == 1 {
		goto cb
	}
cc:
	hH = *(*int32)(unsafe.Add(a, _consts[13]))
	r0 = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	m.StepsLeft = b - 1
	h = Fn4802(m, 10631232, 24, hH+16, r0, 0)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, _consts[14]))
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hJ == 0 {
		goto cd
	}
	cH = hJ
ce:
	cI = *(*int32)(unsafe.Add(a, uint32(hI)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(cI+(r4|cH)<<2)))
	if hK == -1 {
		goto L
	}
	cJ = hK + cI
	hL = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if hL == h {
		cL = cJ
		goto M
	}
	a1 = cJ
	a2 = hL
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if base.B2i32(a2 == 0)|base.B2i32(r5 != cH) != 0 {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hM != r6 {
		goto N
	}
	m.StepsLeft = b - 1
	r7 = Fn18572(m, a2+16, h+16, hM)
	a = m.M
	b = m.StepsLeft
	if r7 == 0 {
		cL = a1
		goto M
	}
N:
	hN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if hN == -1 {
		goto L
	}
	cK = hN + cI
	hO = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if hO != h {
		a1 = cK
		a2 = hO
		goto cf
	}
	cL = cK
M:
	hP = cL
cg:
	if hP == 0 {
		goto ch
	}
ci:
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if sb&64 != 0 {
		goto b
	}
	sc = *(*int32)(unsafe.Add(a, uint32(h)))
	hR = sc - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = hR
	if hR != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	goto b
aQ:
	m.StepsLeft = b - 1
	Fn4850(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	goto b
aJ:
	m.StepsLeft = b - 1
	Fn4888(m, l0)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	goto b
bd:
	hG = c + 568
	m.StepsLeft = b - 1
	Fn4887(m, hG, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4879(m, hG)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto f
be:
	hF = 0
	m.StepsLeft = b - 1
	Fn4886(m, hF, l0, hF)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto f
cj:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8681678, 0)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8681761, 0)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8799250, c)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8622695, 0)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8487747, 0)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	if p == 285 {
		goto co
	}
	hD = 8641590
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = hD
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8725563, c+112)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if p == 285 {
		goto cq
	}
	hC = 8641590
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hC
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8477435, c+96)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	if p == 285 {
		goto ct
	}
	hB = 8641590
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hB
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8419459, c+16)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	if l == 1 {
		goto cw
	}
	hz = 8515951
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hz
	if fO == 285 {
		goto cy
	}
	hA = 8641590
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hA
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8504371, c+80)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8487766, 0)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gT = c + 568
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4850(m, gT, qc)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4875(m, 70, gT, 1)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, _consts[6]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+44))
	*(*int32)(unsafe.Add(a, uint32(gU)+44)) = gV + 1
	qf = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(qf)
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = gV
	cq = K + 12
	ac = 0
	cr = d
	cs = cq
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cr) < uint32(gW) {
		goto cC
	}
	cw = -1
	aT = ac & 255
	if aT == 0 {
		o = d
		t = cw
		goto e
	}
	qn = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if qn&1 != 0 {
		o = d
		t = cw
		goto e
	}
	aU = 4
	qo = base.B2i32(aT == aU)
	if aT == aU {
		goto cD
	}
	g0 = 1
cE:
	if uint32(gW) <= uint32(g0) {
		o = d
		t = cw
		goto e
	}
	m.StepsLeft = b - 1
	cx = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g1 = 0
	m.StepsLeft = b - 1
	Fn4539(m, cx, qq, g1, g1)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = cx
	qs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(qs)
	if aT == aU {
		goto cF
	}
	g2 = 188
cG:
	m.StepsLeft = b - 1
	cy = Fn4812(m, 0, g2, c+568, c+512)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+25)))
	if qu != 1 {
		cA = cz
		goto Q
	}
	qv = *(*int32)(unsafe.Add(a, uint32(cz)+124))
	qw = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	g3 = qv + qw<<4
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+9)))
	if qx == 0 {
		cA = cz
		goto Q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	qy = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = qy + 1
	qz = *(*int32)(unsafe.Add(a, _consts[6]))
	cA = qz
Q:
	qA = *(*int32)(unsafe.Add(a, uint32(cA)+68))
	qB = base.I32_div_s(cy-qA, int32(28))
	o = cx
	t = qB
e:
	qC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	cB = Fn5017(m, 4, qC, 0)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	g5 = 0
	aV = g5
	cC = g5
	aW = d
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cC) < uint32(qE) {
		goto cI
	}
	hf = 0
	m.StepsLeft = b - 1
	hg = Fn4874(m, hf)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	aZ = hf
	cE = 0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cE) < uint32(q3) {
		goto cK
	}
	if aW&1 != 0 {
		goto R
	}
	hq = *(*int32)(unsafe.Add(a, _consts[6]))
	ro = *(*int32)(unsafe.Add(a, uint32(hq)+68))
	hr = ro + hg*28
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+24)))
	if rp == 42 {
		goto cL
	}
	hs = 8
cM:
	rq = *(*int32)(unsafe.Add(a, uint32(hq)+64))
	*(*int32)(unsafe.Add(a, uint32(hr+hs))) = rq
	if o == 0 {
		goto R
	}
	ht = *(*int32)(unsafe.Add(a, _consts[6]))
	rr = *(*int32)(unsafe.Add(a, uint32(ht)+68))
	rs = *(*int32)(unsafe.Add(a, uint32(ht)+64))
	*(*int32)(unsafe.Add(a, uint32(rr+t*28)+16)) = rs
R:
	rt = *(*int32)(unsafe.Add(a, _consts[6]))
	hu = *(*int32)(unsafe.Add(a, uint32(rt)+64))
	ru = *(*int32)(unsafe.Add(a, _consts[16]))
	rv = 13688968
	rw = *(*int32)(unsafe.Add(a, _consts[17]))
	cF = ru + rw*20
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = hu
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = hu
	rx = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, _consts[17])) = rx
	m.StepsLeft = b - 1
	Fn418(m, 13688840)
	a = m.M
	b = m.StepsLeft
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if hv&6 != 0 {
		goto cN
	}
	if hv != 1 {
		goto l
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+585)))
	if rA == 0 {
		goto l
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+576))
	rB = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = rB - 1
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	if hy != 0 {
		goto l
	}
	rC = *(*int32)(unsafe.Add(a, uint32(c)+576))
	m.StepsLeft = b - 1
	Fn4681(m, rC)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn4966(m, cB)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	goto b
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(gJ) {
		goto cO
	}
	aP = d
cP:
	ab = d
	aQ = d
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) < uint32(cl) {
		goto cR
	}
	if uint32(cl) < 2 {
		goto b
	}
	co = 0
	gP = cl
	cp = aP
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(co) < uint32(gP-1) {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn4966(m, aP)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	goto b
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if base.B2i32(uint32(ga-512) < 4)|base.B2i32(ga == 256) != 0 {
		goto cU
	}
cV:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	gd = base.B2i32(uint32(ce-768) < 3) | base.B2i32(ce == 516) | base.B2i32(ce == 550)
cW:
	if aH == 0 {
		goto S
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if ge != 129 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8441894, 0)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	op = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = c + 568
	or = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4878(m, G, or)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4879(m, G)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ou = Fn4874(m, 0)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ca = 0
	m.StepsLeft = b - 1
	Fn4875(m, ca, ca, ca)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ox = *(*int32)(unsafe.Add(a, _consts[6]))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+64))
	m.StepsLeft = b - 1
	Fn4839(m, oq)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, _consts[6]))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+64))
	m.StepsLeft = b - 1
	Fn4878(m, G, op)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4879(m, G)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[6]))
	oE = *(*int32)(unsafe.Add(a, uint32(f7)+68))
	f8 = oE + ou*28
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+24)))
	if oF == 42 {
		goto cY
	}
	f9 = 8
cZ:
	oG = *(*int32)(unsafe.Add(a, uint32(f7)+64))
	*(*int32)(unsafe.Add(a, uint32(f8+f9))) = oG
	m.StepsLeft = b - 1
	Fn4878(m, G, oo)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4849(m, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oJ = Fn4876(m, 44, G, oy)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	oL = *(*int32)(unsafe.Add(a, _consts[16]))
	oM = 13688968
	oN = *(*int32)(unsafe.Add(a, _consts[17]))
	cb = oL + oN*20
	oO = *(*int32)(unsafe.Add(a, _consts[6]))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+64))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = oP
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = oB
	oQ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	*(*int32)(unsafe.Add(a, _consts[17])) = oQ
	m.StepsLeft = b - 1
	Fn418(m, 13688840)
	a = m.M
	b = m.StepsLeft
	goto b
aV:
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b8 = 0
	m.StepsLeft = b - 1
	Fn4875(m, b8, b8, b8)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	oa = *(*int32)(unsafe.Add(a, _consts[6]))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+64))
	m.StepsLeft = b - 1
	Fn4839(m, n8)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, _consts[6]))
	oe = *(*int32)(unsafe.Add(a, uint32(od)+64))
	f6 = c + 568
	m.StepsLeft = b - 1
	Fn4850(m, f6, n7)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	og = Fn4876(m, 44, f6, ob)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, _consts[16]))
	oj = 13688968
	ok = *(*int32)(unsafe.Add(a, _consts[17]))
	b9 = oi + ok*20
	ol = *(*int32)(unsafe.Add(a, _consts[6]))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+64))
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = om
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = oe
	on = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	*(*int32)(unsafe.Add(a, _consts[17])) = on
	m.StepsLeft = b - 1
	Fn418(m, 13688840)
	a = m.M
	b = m.StepsLeft
	goto b
aU:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	nQ = Fn4874(m, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	b6 = 0
	m.StepsLeft = b - 1
	Fn4875(m, b6, b6, b6)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, _consts[6]))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+64))
	m.StepsLeft = b - 1
	Fn4839(m, nP)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[6]))
	nW = *(*int32)(unsafe.Add(a, uint32(f1)+68))
	f2 = nW + nQ*28
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+24)))
	if nX == 42 {
		goto c0
	}
	f3 = 8
c1:
	f4 = *(*int32)(unsafe.Add(a, uint32(f1)+64))
	*(*int32)(unsafe.Add(a, uint32(f2+f3))) = f4
	f5 = c + 568
	m.StepsLeft = b - 1
	Fn4850(m, f5, nO)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nZ = Fn4876(m, 44, f5, nU)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, _consts[16]))
	n2 = 13688968
	n3 = *(*int32)(unsafe.Add(a, _consts[17]))
	b7 = n1 + n3*20
	n4 = *(*int32)(unsafe.Add(a, _consts[6]))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+64))
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = n5
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = f4
	n6 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, _consts[17])) = n6
	m.StepsLeft = b - 1
	Fn418(m, 13688840)
	a = m.M
	b = m.StepsLeft
	goto b
aN:
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(nA)+8))
	fY = *(*int32)(unsafe.Add(a, _consts[9]))
	if fY == 0 {
		goto c2
	}
	b5 = fY
c3:
	nE = *(*int32)(unsafe.Add(a, _consts[17]))
	nF = *(*int32)(unsafe.Add(a, _consts[6]))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 0
	m.StepsLeft = b - 1
	f0 = Fn4571(m, b5, fX, c+568)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if f0 != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fX
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8738643, c+128)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	fU = c + 568
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4850(m, fU, nr)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, _consts[6]))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+64))
	m.StepsLeft = b - 1
	Fn4868(m, 0)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	fV = 0
	m.StepsLeft = b - 1
	fW = Fn4812(m, fV, 253, fV, fU)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, _consts[6]))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+64))
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = ny + (nu ^ -1)
	nz = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(fW)+16)) = nz
	goto b
aS:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aE == 0 {
		goto c5
	}
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if nc != 64 {
		goto cn
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if nd != 4 {
		goto P
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if fN <= 0 {
		goto P
	}
	l = fN
c6:
	ne = *(*int32)(unsafe.Add(a, _consts[17]))
	if ne == -1 {
		goto cs
	}
	m.StepsLeft = b - 1
	nf = Fn4872(m, l, 0)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if nf == 0 {
		goto cv
	}
	if fO != 286 {
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, _consts[16]))
	nh = *(*int32)(unsafe.Add(a, _consts[17]))
	b2 = l
	b3 = nh
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= b2 {
		goto c8
	}
	fQ = fP + b3*20
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	if nj != 1 {
		goto i
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	if l == 1 {
		goto c9
	}
	if fR == -1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l + 1
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8835880, c - -64)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
i:
	no = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	b4 = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if no == 285 {
		goto db
	}
	fT = -1
dc:
	*(*uint8)(unsafe.Add(a, uint32(b4)+24)) = uint8(fT)
	nq = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = nq
	goto b
aP:
	fL = c + 568
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4850(m, fL, m8)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	fM = 0
	m.StepsLeft = b - 1
	na = Fn4812(m, fM, 136, fL, fM)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(na)+16)) = 0
	goto b
aM:
	mq = *(*int32)(unsafe.Add(a, _consts[6]))
	fk = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	Y = fk & 16781312
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto dd
	}
	if Y != 4096 {
		goto T
	}
	m.StepsLeft = b - 1
	mr = Fn4870(m, k)
	a = m.M
	b = m.StepsLeft
	if mr != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	ms = Fn4869(m, k)
	a = m.M
	b = m.StepsLeft
	fm = ms
df:
	if fm == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4864(m, k)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	fn = 1
	m.StepsLeft = b - 1
	mu = Fn4865(m, c+568, k, fn, fn)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
dg:
	mx = *(*int32)(unsafe.Add(a, _consts[10]))
	if mx == 0 {
		goto j
	}
	my = *(*int32)(unsafe.Add(a, _consts[6]))
	fo = *(*int32)(unsafe.Add(a, uint32(my)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if mz == 11 {
		goto dh
	}
	fq = 1
di:
	if fq == 0 {
		goto dj
	}
	mC = *(*int32)(unsafe.Add(a, _consts[6]))
	fr = *(*int32)(unsafe.Add(a, uint32(mC)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	if mD != 10 {
		goto j
	}
	fs = fr + 16
	ft = 8453658
	if fs == ft {
		goto dk
	}
	bQ = fs
	bR = ft
	bS = 10
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 0 {
		goto dm
	}
	bT = 1
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[18]))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(mE)+uint32(_consts[18]))))
	if fu == fv {
		bQ = bQ + bT
		bR = bR + bT
		bS = bS - bT
		goto dl
	}
	bU = fu - fv
U:
	if bU != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8730858, 0)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
j:
	mH = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if mH == 1 {
		goto dn
	}
do:
	mJ = *(*int32)(unsafe.Add(a, _consts[6]))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+5)))
	if mK&128 == 0 {
		goto d
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if base.B2i32(fw != 8)&base.B2i32(base.B2i32(Y == 4096)&base.B2i32(fw == 4) == 0) != 0 {
		goto d
	}
	mL = *(*int32)(unsafe.Add(a, _consts[20]))
	mM = 13688840
	fx = *(*int32)(unsafe.Add(a, _consts[20]))
	if fx <= 0 {
		goto dp
	}
	mN = *(*int32)(unsafe.Add(a, _consts[21]))
	mO = *(*int32)(unsafe.Add(a, _consts[22]))
	bV = mN + mO*(fx-1)
dq:
	if bV == 0 {
		goto d
	}
	mP = *(*int32)(unsafe.Add(a, _consts[21]))
	aA = bV
	aB = mL + 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aA) < uint32(mP) {
		goto d
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	switch fy - 159 {
	case 0:
		fz = aB
		goto ds
	case 1, 2:
		goto dt
	case 3:
		goto du
	default:
	}
	if fy == 62 {
		goto d
	}
dt:
	if aB < 2 {
		goto d
	}
	fz = aB - 1
ds:
	aA = aA - 12
	aB = fz
	goto dr
aL:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4857(m, j)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if lT == 512 {
		goto dv
	}
	e9 = 0
dw:
	if e9 != 0 {
		goto dx
	}
	l3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch l3 - 512 {
	case 0:
		goto dy
	case 1, 2:
		goto dz
	case 3:
		goto dA
	default:
	}
	az = 0
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if l4 != 256 {
		X = az
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if l5 != 64 {
		X = az
		goto m
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	if l6 != 6 {
		X = az
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	l7 = *(*int32)(unsafe.Add(a, _consts[23]))
	bO = *(*int32)(unsafe.Add(a, uint32(l7)+88))
	if bN == bO {
		goto dB
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if fc != l8 {
		X = az
		goto m
	}
	fd = 16
	m.StepsLeft = b - 1
	l9 = Fn18572(m, bN+fd, bO+fd, fc)
	a = m.M
	b = m.StepsLeft
	X = base.B2i32(l9 == 0)
m:
	fe = X
dC:
	if fe != 0 {
		goto cm
	}
	ff = c + 568
	m.StepsLeft = b - 1
	ma = Fn4852(m, ff, j, 5)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ma == 0 {
		goto dD
	}
	fh = 0
	m.StepsLeft = b - 1
	me = Fn4859(m, fh, j, 5, fh)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = 74
	*(*uint8)(unsafe.Add(a, uint32(me)+24)) = uint8(mg)
	goto b
aT:
	li = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(li)+8))
	lj = *(*int32)(unsafe.Add(a, _consts[23]))
	bw = *(*int32)(unsafe.Add(a, uint32(lj)+88))
	if f == bw {
		goto O
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if bx == lk {
		goto dE
	}
dF:
	eR = *(*int32)(unsafe.Add(a, _consts[6]))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+76))
	if eS == 0 {
		goto dG
	}
	bE = eS
dH:
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eU == 0 {
		goto dI
	}
	bF = eU
dJ:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	lq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(bG+(lq|bF)<<2)))
	if eV == -1 {
		goto V
	}
	bH = eV + bG
	eW = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if eW == f {
		bJ = bH
		goto W
	}
	av = bH
	aw = eW
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if base.B2i32(aw == 0)|base.B2i32(lr != bF) != 0 {
		goto X
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eX != ls {
		goto X
	}
	m.StepsLeft = b - 1
	lt = Fn18572(m, aw+16, f+16, eX)
	a = m.M
	b = m.StepsLeft
	if lt == 0 {
		bJ = av
		goto W
	}
X:
	eY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if eY == -1 {
		goto V
	}
	bI = eY + bG
	eZ = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if eZ != f {
		av = bI
		aw = eZ
		goto dK
	}
	bJ = bI
W:
	e0 = bJ
dL:
	if e0 != 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn4821(m, l0+12)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax != 0 {
		goto dM
	}
	ay = 13689280
dN:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	if lw != 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	Fn4854(m, f, ay, 1)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto b
aK:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	Fn4850(m, c+568, kT)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if kV != 1 {
		goto Y
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if kW == 6 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+576)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
Y:
	au = 0
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if kY != 256 {
		W = au
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if kZ != 64 {
		W = au
		goto n
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if k0 != 6 {
		W = au
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	k1 = *(*int32)(unsafe.Add(a, _consts[23]))
	bu = *(*int32)(unsafe.Add(a, uint32(k1)+88))
	if bt == bu {
		goto dQ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if eG != k2 {
		W = au
		goto n
	}
	eH = 16
	m.StepsLeft = b - 1
	k3 = Fn18572(m, bt+eH, bu+eH, eG)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(k3 == 0)
n:
	eI = W
dR:
	if eI != 0 {
		goto cj
	}
	eJ = c + 544
	m.StepsLeft = b - 1
	k4 = Fn4852(m, eJ, at, 0)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if k4 == 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	k8 = Fn4812(m, c+544, 83, c+568, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k8)+16)) = 8
	la = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if la != 1 {
		goto Z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+576))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if lb&64 != 0 {
		goto Z
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = lc + 1
Z:
	m.StepsLeft = b - 1
	ld = Fn576(m, c+568)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lf = Fn583(m, 256, ld)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4853(m, lf, c+544)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto b
a9:
	bq = d
	br = l0 + 12
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kQ) <= uint32(bq) {
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(br)))
	m.StepsLeft = b - 1
	Fn4839(m, kR)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	bq = bq + 1
	br = br + 4
	goto dT
dQ:
	eI = 1
	goto dR
dS:
	m.StepsLeft = b - 1
	k6 = Fn4812(m, 0, 168, eJ, c+568)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, _consts[6]))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	*(*int32)(unsafe.Add(a, uint32(eK)+56)) = eL + 4
	*(*int32)(unsafe.Add(a, uint32(k6)+16)) = eL
	goto b
dE:
	eM = 16
	by = 0
	if bx == by {
		bC = by
		goto aa
	}
	bz = f + eM
	bA = bw + eM
	eN = bx
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if eO == eP {
		goto dV
	}
	bC = eO - eP
aa:
	if bC == 0 {
		goto O
	}
	goto dF
dV:
	bB = 1
	eQ = eN - bB
	if eQ != 0 {
		bz = bz + bB
		bA = bA + bB
		eN = eQ
		goto dU
	}
	bC = by
	goto aa
dG:
	bD = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if bD != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	eT = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ln)+76)) = eT
	bE = eT
	goto dH
dW:
	ll = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = ll | 16384
	goto dX
dI:
	m.StepsLeft = b - 1
	lo = Fn4520(m, f)
	a = m.M
	b = m.StepsLeft
	lp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = lp
	goto dJ
V:
	e0 = 0
	goto dL
dY:
	lz = *(*int32)(unsafe.Add(a, _consts[6]))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+76))
	m.StepsLeft = b - 1
	lB = Fn4572(m, lA, f, 13689280)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[6]))
	lD = *(*int32)(unsafe.Add(a, uint32(e2)+64))
	lE = *(*int32)(unsafe.Add(a, uint32(e2)+76))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+16))
	m.StepsLeft = b - 1
	bK = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = 2251
	*(*uint16)(unsafe.Add(a, uint32(bK)+24)) = uint16(lH)
	m.StepsLeft = b - 1
	lI = Fn4855(m, f)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	e3 = lB - lF
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = e3
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = lI
	e4 = c + 568
	m.StepsLeft = b - 1
	Fn4850(m, e4, ax)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	e5 = 0
	m.StepsLeft = b - 1
	bL = Fn4812(m, e5, 183, e5, e4)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = 8
	*(*uint8)(unsafe.Add(a, uint32(bL)+25)) = uint8(lM)
	m.StepsLeft = b - 1
	lN = Fn4855(m, f)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = e3 | 1
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = lN
	e6 = *(*int32)(unsafe.Add(a, _consts[6]))
	lP = *(*int32)(unsafe.Add(a, uint32(e6)+68))
	e7 = lP + lD*28
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+24)))
	if lQ == 42 {
		goto dZ
	}
	e8 = 8
d0:
	lR = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	*(*int32)(unsafe.Add(a, uint32(e7+e8))) = lR
	goto b
dM:
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if lv != 64 {
		goto dY
	}
	ay = ax + 8
	goto dN
dO:
	e1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	lx = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = lx + 1
	goto dP
dZ:
	e8 = 4
	goto d0
dv:
	lU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	lV = Fn4924(m, lU)
	a = m.M
	b = m.StepsLeft
	e9 = lV
	goto dw
dx:
	fa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fa == 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn4850(m, c+568, fa)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if lX != 1 {
		goto ab
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if lY == 6 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+576)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
ab:
	fb = 0
	m.StepsLeft = b - 1
	l1 = Fn4812(m, fb, 74, c+568, fb)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto b
dA:
	bP = 0
	m.StepsLeft = b - 1
	mn = Fn4862(m, bP, j, 5, bP, bP)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	mp = 179
	*(*uint8)(unsafe.Add(a, uint32(mn)+24)) = uint8(mp)
	goto b
dz:
	fj = 0
	m.StepsLeft = b - 1
	mk = Fn4861(m, fj, j, 5, fj)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = 76
	*(*uint8)(unsafe.Add(a, uint32(mk)+24)) = uint8(mm)
	goto b
dy:
	fi = 0
	m.StepsLeft = b - 1
	mh = Fn4860(m, fi, j, 5, fi)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	mj = 75
	*(*uint8)(unsafe.Add(a, uint32(mh)+24)) = uint8(mj)
	goto b
dB:
	fe = 1
	goto dC
dD:
	fg = 0
	m.StepsLeft = b - 1
	mc = Fn4812(m, fg, 153, ff, fg)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto b
dd:
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = fl
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(fl)
	goto j
T:
	m.StepsLeft = b - 1
	Fn4850(m, c+568, k)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto dg
de:
	fm = 1
	goto df
dh:
	fp = 11
	m.StepsLeft = b - 1
	mA = Fn4731(m, fo+16, fp, 8453646, fp)
	a = m.M
	b = m.StepsLeft
	fq = mA
	goto di
dj:
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8730807, 0)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto j
dk:
	bU = 0
	goto U
dm:
	bU = 0
	goto U
dn:
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8731270, 0)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto do
d:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	if fk&16777216 != 0 {
		bW = aC
		goto ac
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	if mU&32 == 0 {
		bW = aC
		goto ac
	}
	if k != 0 {
		goto d1
	}
	fC = 0
d2:
	mV = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	m.StepsLeft = b - 1
	Fn4811(m, fC, mV-20, 0)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, _consts[6]))
	bW = mX
ac:
	mY = *(*int32)(unsafe.Add(a, uint32(bW)+64))
	fD = c + 568
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if mZ&6 != 0 {
		goto d3
	}
	fE = 0
d4:
	m.StepsLeft = b - 1
	Fn4868(m, fE)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if Y != 4096 {
		aD = 62
		goto t
	}
	bX = 111
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	m1 = *(*int32)(unsafe.Add(a, uint32(bY)+64))
	if mY == m1 {
		aD = bX
		goto t
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+5)))
	if m2&32 == 0 {
		aD = bX
		goto t
	}
	if k != 0 {
		goto d5
	}
	fF = 0
d6:
	m3 = *(*int32)(unsafe.Add(a, uint32(bY)+28))
	m.StepsLeft = b - 1
	Fn4811(m, fF, m3-20, 0)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	aD = bX
t:
	fG = 0
	m.StepsLeft = b - 1
	m5 = Fn4812(m, fG, aD, c+568, fG)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if base.B2i32(k == 0)|base.B2i32(Y != 4096) != 0 {
		goto b
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if base.B2i32(uint32(bZ-768) < 3)|base.B2i32(bZ == 516)|base.B2i32(bZ == 550) != 0 {
		b1 = 1
		goto ad
	}
	fH = 2
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if base.B2i32(uint32(fI-512) < 4)|base.B2i32(fI == 256) == 0 {
		b1 = fH
		goto ad
	}
	b0 = k
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	switch fJ - 512 {
	case 0, 1, 3:
		goto ae
	case 2:
		goto af
	default:
	}
	switch fJ - 768 {
	case 0, 2:
		goto ae
	case 1:
		goto af
	default:
	}
	fK = 0
d8:
	if fK == 0 {
		goto b
	}
	b1 = fH
ad:
	*(*int32)(unsafe.Add(a, uint32(m5)+16)) = b1
	goto b
dp:
	bV = 0
	goto dq
du:
	if Y == 4096 {
		goto d9
	}
	fB = c + 568
	m.StepsLeft = b - 1
	mS = Fn4867(m, fB, 31, fB, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto d
d9:
	fA = c + 568
	m.StepsLeft = b - 1
	mQ = Fn4812(m, fA, 140, fA, 0)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto d
d1:
	fC = c + 568
	goto d2
d3:
	fE = fD
	goto d4
d5:
	fF = fD
	goto d6
ea:
	fK = 1
	goto d8
af:
	goto ea
ae:
	m7 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b0 = m7
	goto d7
c5:
	l = 1
	goto c6
c8:
	ni = *(*int32)(unsafe.Add(a, uint32(fP+b3*20)+12))
	b2 = b2 - 1
	b3 = ni
	goto c7
c9:
	if fR == -1 {
		goto eb
	}
	fS = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fS
	m.StepsLeft = b - 1
	Fn4499(m, fS, 8835791, c+32)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto i
eb:
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8939700, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto i
da:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8939970, c+48)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto i
db:
	fT = -2
	goto dc
c2:
	m.StepsLeft = b - 1
	fZ = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = fZ
	m.StepsLeft = b - 1
	Fn4539(m, fZ, 8, 2817, 0)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, _consts[9]))
	b5 = nD
	goto c3
ag:
	*(*int32)(unsafe.Add(a, uint32(f0))) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = nG
	*(*int32)(unsafe.Add(a, uint32(aF))) = nE
	goto b
ec:
	m.StepsLeft = b - 1
	nM = Fn4987(m)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	aF = nM
	goto ag
c4:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+4)))
	if nI&128 == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	nJ = Fn4964(m, 8)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	aF = nJ
	goto ag
c0:
	f3 = 4
	goto c1
cY:
	f9 = 4
	goto cZ
cU:
	Z = H
	aI = 0
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if 2 <= uint32(aJ-512) {
		goto ee
	}
	oU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	Z = oU
	aI = aI | base.B2i32(aJ == 513)
	goto ed
u:
	if cd != 0 {
		gd = 1
		goto cW
	}
	goto cV
ef:
	cd = gc
	goto u
ee:
	if aJ != 257 {
		goto eg
	}
	gb = 1
	if aI&gb != 0 {
		gc = gb
		goto eh
	}
ei:
	m.StepsLeft = b - 1
	oS = Fn4863(m, Z)
	a = m.M
	b = m.StepsLeft
	if oS == 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	oT = Fn4871(m, Z)
	a = m.M
	b = m.StepsLeft
	gc = oT ^ 1
eh:
	goto ef
eg:
	if base.B2i32(aJ == 517)&aI == 0 {
		goto ei
	}
	cd = 1
	goto u
ej:
	cd = 0
	goto u
S:
	if aG != 280 {
		goto ek
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	n = gf
	gg = oX
el:
	if gg&65535 != 129 {
		goto em
	}
	gh = 0
	cf = n + 12
	aK = gh
	cg = gh
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(cg) < uint32(oY) {
		goto eo
	}
	I = aK | base.B2i32(aG == 280)
ep:
	if gd&I == 1 {
		goto eq
	}
	m.StepsLeft = b - 1
	Fn4850(m, c+568, H)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
er:
	if I != 0 {
		goto es
	}
	gn = 77
et:
	o5 = *(*int32)(unsafe.Add(a, _consts[6]))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+64))
	m.StepsLeft = b - 1
	o7 = Fn4812(m, c+544, gn, c+568, 0)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	if I == 0 {
		goto eu
	}
	gq = 126
ev:
	gr = c + 544
	m.StepsLeft = b - 1
	Fn4875(m, 127, gr, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = *(*int32)(unsafe.Add(a, uint32(pa)+64))
	gs = 0
	m.StepsLeft = b - 1
	J = Fn4812(m, gs, gq, gr, gs)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	aN = 0
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pc != 256 {
		aa = aN
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if pd != 64 {
		aa = aN
		goto o
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	if pe != 6 {
		aa = aN
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	pf = *(*int32)(unsafe.Add(a, _consts[23]))
	cj = *(*int32)(unsafe.Add(a, uint32(pf)+88))
	if ci == cj {
		goto ew
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	pg = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if gt != pg {
		aa = aN
		goto o
	}
	gu = 16
	m.StepsLeft = b - 1
	ph = Fn18572(m, ci+gu, cj+gu, gt)
	a = m.M
	b = m.StepsLeft
	aa = base.B2i32(ph == 0)
o:
	gv = aa
ex:
	if gv != 0 {
		goto cA
	}
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pi != 256 {
		goto ah
	}
	m.StepsLeft = b - 1
	pj = Fn4852(m, c+512, n, 0)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if pj != 0 {
		goto ah
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(gw)
	if gw == 1 {
		goto ey
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+520))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = pn
p:
	if aH != 0 {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	Fn4839(m, oR)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = pA
	m.StepsLeft = b - 1
	pB = Fn4874(m, aM)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	pD = 13688868
	gF = *(*int32)(unsafe.Add(a, _consts[6]))
	pE = *(*int32)(unsafe.Add(a, uint32(gF)+68))
	gG = 28
	pF = *(*int32)(unsafe.Add(a, uint32(gF)+64))
	*(*int32)(unsafe.Add(a, uint32(pE+o6*gG)+8)) = pF
	gH = *(*int32)(unsafe.Add(a, _consts[6]))
	pG = *(*int32)(unsafe.Add(a, uint32(gH)+68))
	pH = *(*int32)(unsafe.Add(a, uint32(gH)+64))
	*(*int32)(unsafe.Add(a, uint32(pG+aM*gG)+16)) = pH
	pI = *(*int32)(unsafe.Add(a, _consts[16]))
	pJ = 13688968
	pK = *(*int32)(unsafe.Add(a, _consts[17]))
	ck = pI + pK*20
	pL = *(*int32)(unsafe.Add(a, _consts[6]))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+64))
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = pM
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = aM
	pN = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, _consts[17])) = pN
	m.StepsLeft = b - 1
	Fn418(m, 13688840)
	a = m.M
	b = m.StepsLeft
	gI = 0
	m.StepsLeft = b - 1
	pO = Fn4812(m, gI, 127, c+544, gI)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	goto b
cX:
	if ge != 280 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8704026, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	n = cc
	gg = aG
	goto el
em:
	I = base.B2i32(aG == 280)
	goto ep
eo:
	aL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if aL != 0 {
		goto eB
	}
	gl = aK
eC:
	cf = cf + 4
	aK = gl
	cg = cg + 1
	goto en
eB:
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(gi))))
	if oZ != 129 {
		goto eD
	}
	m.StepsLeft = b - 1
	gj = Fn4881(m, gi)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(gj)
	gk = gj
eE:
	gl = base.B2i32((gk|aK)&65535 != 0)
	goto eC
eD:
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+2)))
	gk = o0
	goto eE
eq:
	gm = 1
	m.StepsLeft = b - 1
	o1 = Fn4865(m, c+568, H, gm, gm)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto er
es:
	m.StepsLeft = b - 1
	Fn4882(m, c+568, H, 1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	gn = 125
	goto et
eu:
	gp = 2
	*(*uint8)(unsafe.Add(a, uint32(o7)+27)) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(gp)
	gq = 78
	goto ev
ew:
	gv = 1
	goto ex
ah:
	if I != 0 {
		goto eF
	}
	gx = 2
eG:
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(gx)
	gy = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = *(*int32)(unsafe.Add(a, uint32(gy)+44))
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(gy)+44)) = aO + gz
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aO
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+26)))
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(gA)
	if gA == gz {
		goto eH
	}
	gC = aO
eI:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = gC
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pr == 129 {
		goto eJ
	}
	if I != 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	Fn4884(m, n, c+512)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	goto p
ey:
	m.StepsLeft = b - 1
	pl = Fn4814(m, c+520)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = pl
	goto p
eF:
	gx = 4
	goto eG
eH:
	po = *(*int32)(unsafe.Add(a, _consts[6]))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+124))
	gB = pp + aO<<4
	pq = *(*int32)(unsafe.Add(a, uint32(gB)))
	yM = *(*int64)(unsafe.Add(a, uint32(gB)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+524)) = yM
	gC = pq
	goto eI
eJ:
	gD = 0
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	m.StepsLeft = b - 1
	Fn4883(m, gD, n, c+512, ps, gD)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	goto p
eK:
	m.StepsLeft = b - 1
	Fn4853(m, n, c+512)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto p
ez:
	gE = c + 488
	pw = *(*int32)(unsafe.Add(a, _consts[6]))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+68))
	m.StepsLeft = b - 1
	Fn18812(m, gE, px+aM*28, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4884(m, aH, gE)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto eA
cO:
	m.StepsLeft = b - 1
	pQ = Fn5017(m, 4, gJ-1, 0)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	aP = pQ
	goto cP
cR:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+12+aQ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if cn != 0 {
		goto eL
	}
	m.StepsLeft = b - 1
	Fn4839(m, gK)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
eM:
	ab = ab + 1
	aQ = aQ + 4
	goto cQ
eL:
	if ab != 0 {
		goto eN
	}
eO:
	gL = c + 568
	m.StepsLeft = b - 1
	Fn4850(m, gL, cn)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pV = Fn4876(m, 43, gL, 0)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4839(m, gK)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if pY-1 != ab {
		goto eP
	}
eQ:
	gM = *(*int32)(unsafe.Add(a, _consts[6]))
	p2 = *(*int32)(unsafe.Add(a, uint32(gM)+68))
	gN = p2 + pV*28
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+24)))
	if p3 == 42 {
		goto eR
	}
	gO = 8
eS:
	p4 = *(*int32)(unsafe.Add(a, uint32(gM)+64))
	*(*int32)(unsafe.Add(a, uint32(gN+gO))) = p4
	goto eM
eN:
	pS = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = pS
	m.StepsLeft = b - 1
	Fn4849(m, 0)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	goto eO
eP:
	pZ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = pZ
	m.StepsLeft = b - 1
	p0 = Fn4874(m, 0)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP+aQ))) = p0
	goto eQ
eR:
	gO = 4
	goto eS
cT:
	p6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	gQ = *(*int32)(unsafe.Add(a, _consts[6]))
	p7 = *(*int32)(unsafe.Add(a, uint32(gQ)+68))
	gR = p7 + p6*28
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+24)))
	if p8 == 42 {
		goto eT
	}
	gS = 8
eU:
	p9 = *(*int32)(unsafe.Add(a, uint32(gQ)+64))
	*(*int32)(unsafe.Add(a, uint32(gR+gS))) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	co = co + 1
	gP = qa
	cp = cp + 4
	goto cS
eT:
	gS = 4
	goto eU
v:
	ac = cG
	cr = cr + 1
	cs = cs + 4
	goto cB
ai:
	cG = cu
	goto v
cC:
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	qg = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if qg == 0 {
		cG = ac
		goto v
	}
	gY = gX + 8
	m.StepsLeft = b - 1
	Fn4821(m, gY)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	aR = -1
	ct = *(*int32)(unsafe.Add(a, uint32(gY)))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if qi != 64 {
		o = d
		t = aR
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+16)))
	switch aS - 4 {
	case 0, 2:
	default:
		o = d
		t = aR
		goto e
	}
	gZ = ac & 255
	if gZ != 0 {
		goto eV
	}
	cu = aS
eW:
	if aS != 6 {
		goto ai
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	qj = int32(*(*int8)(unsafe.Add(a, uint32(cv)+16)))
	if 57 < qj {
		goto ai
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	ad = 0
	m.StepsLeft = b - 1
	ql = Fn4688(m, cv+16, qk, ad, ad, ad, ad, ad)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql != 0 {
		o = d
		t = aR
		goto e
	}
	cG = cu
	goto v
eV:
	if aS != gZ {
		o = d
		t = aR
		goto e
	}
	cu = ac
	goto eW
cD:
	g0 = aU
	goto cE
cF:
	g2 = 187
	goto cG
cI:
	aX = *(*int32)(unsafe.Add(a, uint32(aV+cq)))
	g6 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+2)))
	if qF == 2 {
		goto eX
	}
eY:
	if g6 == 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	Fn4850(m, c+512, g6)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if g8 != 1 {
		goto e0
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	switch qL - 2 {
	case 0:
		goto e1
	case 1:
		goto e2
	default:
	}
e0:
	if g8&6 != 0 {
		goto e3
	}
	g9 = 18
e4:
	m.StepsLeft = b - 1
	aY = Fn4812(m, 0, g9, c+568, c+512)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+27)) = uint8(ha)
	if ha == 1 {
		goto e5
	}
	qT = *(*int32)(unsafe.Add(a, uint32(c)+552))
	hb = qT
e6:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = hb
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+25)))
	if qU != 1 {
		goto aj
	}
	qV = *(*int32)(unsafe.Add(a, _consts[6]))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+124))
	qX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hc = qW + qX<<4
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+9)))
	if qY == 0 {
		goto aj
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	qZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = qZ + 1
aj:
	m.StepsLeft = b - 1
	q0 = Fn4876(m, 44, c+544, 0)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	cD = q0
ak:
	*(*int32)(unsafe.Add(a, uint32(aV+cB))) = cD
	he = aW
e7:
	aV = aV + 4
	cC = cC + 1
	aW = he
	goto cH
eX:
	qG = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = qG
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8753431, 0)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	goto eY
eZ:
	g7 = 1
	if aW&g7 == 0 {
		he = g7
		goto e7
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = qI
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8652216, 0)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	m.StepsLeft = b - 1
	qO = Fn4876(m, 44, c+512, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	cD = qO
	goto ak
e1:
	m.StepsLeft = b - 1
	qM = Fn4876(m, 43, c+512, 0)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	cD = qM
	goto ak
e3:
	g9 = 48
	goto e4
e5:
	m.StepsLeft = b - 1
	qR = Fn4814(m, c+552)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	hb = qR
	goto e6
cK:
	hh = *(*int32)(unsafe.Add(a, uint32(aZ+cq)))
	q4 = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	if a0 != 0 {
		goto e8
	}
	hm = *(*int32)(unsafe.Add(a, _consts[6]))
	ri = *(*int32)(unsafe.Add(a, uint32(hm)+68))
	hn = ri + hg*28
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+24)))
	if rj == 42 {
		goto e9
	}
	ho = 8
fa:
	rk = *(*int32)(unsafe.Add(a, uint32(hm)+64))
	*(*int32)(unsafe.Add(a, uint32(hn+ho))) = rk
	if o == 0 {
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, _consts[6]))
	rl = *(*int32)(unsafe.Add(a, uint32(hp)+68))
	rm = *(*int32)(unsafe.Add(a, uint32(hp)+64))
	*(*int32)(unsafe.Add(a, uint32(rl+t*28)+16)) = rm
q:
	m.StepsLeft = b - 1
	Fn4839(m, q4)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	aZ = aZ + 4
	cE = cE + 1
	goto cJ
e8:
	q5 = *(*int32)(unsafe.Add(a, uint32(aZ+cB)))
	hi = *(*int32)(unsafe.Add(a, _consts[6]))
	q6 = *(*int32)(unsafe.Add(a, uint32(hi)+68))
	hj = q6 + q5*28
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+24)))
	if q7 == 42 {
		goto fb
	}
	hk = 8
fc:
	q8 = *(*int32)(unsafe.Add(a, uint32(hi)+64))
	*(*int32)(unsafe.Add(a, uint32(hj+hk))) = q8
	if o == 0 {
		goto q
	}
	q9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ra
	hl = 4
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = hl
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if rb == hl {
		goto fd
	}
	rf = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	rg = Fn4571(m, o, rf, c+512)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	goto q
fb:
	hk = 4
	goto fc
fd:
	rc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	rd = Fn4583(m, o, rc, c+512)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	goto q
e9:
	ho = 4
	goto fa
cL:
	hs = 4
	goto cM
cN:
	hw = 0
	m.StepsLeft = b - 1
	ry = Fn4812(m, hw, 70, c+568, hw)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ry)+16)) = 2
	goto l
cw:
	hz = 8993003
	goto cx
cy:
	hA = 8609092
	goto cz
ct:
	hB = 8609092
	goto cu
cq:
	hC = 8609092
	goto cr
co:
	hD = 8609092
	goto cp
fe:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8666959, 0)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	rZ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if rZ&1 != 0 {
		goto fe
	}
	goto cc
cd:
	m.StepsLeft = b - 1
	r2 = Fn4520(m, h)
	a = m.M
	b = m.StepsLeft
	r3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = r3
	goto ce
L:
	hP = 0
	goto cg
ch:
	r8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hQ = 0
	m.StepsLeft = b - 1
	r9 = Fn401(m, h+16, r8, rX, hQ, hQ)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto ci
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = v
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8673968, c+480)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8431849, 0)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8481367, 0)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if hS == 0 {
		cV = d
		goto al
	}
	v = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if sp == 9 {
		goto fh
	}
fi:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ss&64 != 0 {
		cV = v
		goto al
	}
	st = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = st + 1
	cV = v
al:
	*(*int32)(unsafe.Add(a, _consts[12])) = cV
	m.StepsLeft = b - 1
	Fn4782(m)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = 1
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(sv)
	if ae == 0 {
		goto b
	}
	sw = 1
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(sw)
	m.StepsLeft = b - 1
	Fn4837(m, ae)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4781(m)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto b
fj:
	if A != 0 {
		goto fk
	}
	hU = 1
fl:
	if hU != 0 {
		goto fm
	}
fn:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if sm&64 != 0 {
		goto k
	}
	sn = *(*int32)(unsafe.Add(a, uint32(A)))
	hX = sn - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = hX
	if hX != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4966(m, A)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto k
b7:
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	hT = 0
	if base.B2i32(A == hT)|base.B2i32(ae == hT) != 0 {
		goto fj
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8481367, 0)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	si = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if si&1 == 0 {
		goto k
	}
	goto ca
fk:
	hU = ae
	goto fl
fm:
	hV = *(*int32)(unsafe.Add(a, _consts[25]))
	sk = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	hW = -1
	cM = sk
	cN = hV + 12
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM == 0 {
		cP = hW
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if l0 == cO {
		goto fp
	}
	if cO == 0 {
		goto fq
	}
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	if sl != 538 {
		cP = hW
		goto w
	}
fq:
	cM = cM - 1
	cN = cN + 4
	goto fo
fr:
	if cP == -1 {
		goto fg
	}
	if A == 0 {
		goto k
	}
	goto fn
w:
	goto fr
fp:
	cP = 0
	goto w
fh:
	hY = v + 16
	hZ = 8706238
	if hY == hZ {
		goto fs
	}
	cQ = hY
	cR = hZ
	cS = 9
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cS == 0 {
		goto fu
	}
	cT = 1
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(sr)+uint32(_consts[18]))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(sq)+uint32(_consts[18]))))
	if h0 == h1 {
		cQ = cQ + cT
		cR = cR + cT
		cS = cS - cT
		goto ft
	}
	cU = h0 - h1
am:
	if cU == 0 {
		goto ff
	}
	goto fi
fs:
	cU = 0
	goto am
fu:
	cU = 0
	goto am
b6:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8702407, 0)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = B
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8652786, c+448)
	a = m.M
	b = m.StepsLeft
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = q
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8930631, c+464)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if sC == 146 {
		goto fw
	}
	sD = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	q = *(*int32)(unsafe.Add(a, uint32(sD)+8))
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(h3)
	m.StepsLeft = b - 1
	Fn4820(m, c+552, a3+12, h3)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h4&-2 == 4 {
		goto fx
	}
fy:
	m.StepsLeft = b - 1
	sS = Fn4841(m, q)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	B = m.T0[sU].(func(*base.Module, int32) int32)(m, sS)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[27]))
	if c1 == 0 {
		goto x
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if h5 == 0 {
		goto fz
	}
	c2 = h5
fA:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(c3+(sY|c2)<<2)))
	if h6 == -1 {
		goto ao
	}
	c4 = h6 + c3
	h7 = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if h7 == q {
		c6 = c4
		goto ap
	}
	a4 = c4
	a5 = h7
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if base.B2i32(a5 == 0)|base.B2i32(sZ != c2) != 0 {
		goto aq
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	s0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h8 != s0 {
		goto aq
	}
	m.StepsLeft = b - 1
	s1 = Fn18572(m, a5+16, q+16, h8)
	a = m.M
	b = m.StepsLeft
	if s1 == 0 {
		c6 = a4
		goto ap
	}
aq:
	h9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if h9 == -1 {
		goto ao
	}
	c5 = h9 + c3
	ia = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if ia != q {
		a4 = c5
		a5 = ia
		goto fB
	}
	c6 = c5
ap:
	c7 = c6
fC:
	if c7 == 0 {
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 == B {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if c9 != s2 {
		goto an
	}
	ib = 16
	da = 0
	if c9 == da {
		de = da
		goto ar
	}
	db = c8 + ib
	dc = B + ib
	ic = c9
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if id == ie {
		goto fE
	}
	de = id - ie
ar:
	if de != 0 {
		goto an
	}
x:
	m.StepsLeft = b - 1
	Fn4842(m, B, 4)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = B
	s4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if s5&64 != 0 {
		goto fF
	}
	ih = 262
fG:
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = ih
	m.StepsLeft = b - 1
	s6 = Fn4812(m, 0, 143, c+568, c+544)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	ii = s6
	ij = cY
fH:
	cW = cW + 1
	cX = ii
	cY = ij
	cZ = cZ + 4
	goto b4
fw:
	ii = cX
	ij = a3
	goto fH
fx:
	r = q + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if h4 == 4 {
		goto fI
	}
	ag = 0
	if L|32 != 102 {
		s = ag
		goto c
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sN|32 != 97 {
		s = ag
		goto c
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sO|32 != 108 {
		s = ag
		goto c
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sP|32 != 115 {
		s = ag
		goto c
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if sQ|32 != 101 {
		s = ag
		goto c
	}
	sR = *(*int32)(unsafe.Add(a, _consts[28]))
	s = sR
c:
	c0 = s
as:
	if c0 != 0 {
		goto fv
	}
	goto fy
fI:
	af = 0
	if L != 78 {
		goto fJ
	}
fK:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sF|32 != 117 {
		goto y
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sG|32 != 108 {
		goto y
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sH|32 != 108 {
		goto y
	}
	sI = *(*int32)(unsafe.Add(a, _consts[29]))
	c0 = sI
	goto as
at:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sJ|32 != 114 {
		s = af
		goto c
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sK|32 != 117 {
		s = af
		goto c
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sL|32 != 101 {
		s = af
		goto c
	}
	sM = *(*int32)(unsafe.Add(a, _consts[30]))
	c0 = sM
	goto as
fJ:
	if base.B2i32(L == 84)|base.B2i32(L == 116) != 0 {
		goto at
	}
	if L != 110 {
		s = af
		goto c
	}
	goto fK
y:
	if L != 84 {
		s = af
		goto c
	}
	goto at
fz:
	m.StepsLeft = b - 1
	sW = Fn4520(m, q)
	a = m.M
	b = m.StepsLeft
	sX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c2 = sX
	goto fA
ao:
	c7 = 0
	goto fC
fE:
	dd = 1
	ig = ic - dd
	if ig != 0 {
		db = db + dd
		dc = dc + dd
		ic = ig
		goto fD
	}
	de = da
	goto ar
fF:
	ih = 6
	goto fG
b0:
	ip = 6
	goto b1
b2:
	is = ir
	goto b3
bT:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8502149, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8502205, 0)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	t6 = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	t7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = t7
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = t6
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8792666, c+432)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	iu = *(*int32)(unsafe.Add(a, uint32(dm)))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if tD&1 != 0 {
		goto fL
	}
	m.StepsLeft = b - 1
	tE = Fn4843(m, iu, 8673031)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	tG = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tH = *(*int32)(unsafe.Add(a, uint32(i)+276))
	iv = 3
	*(*int32)(unsafe.Add(a, uint32(tG+tH<<(uint(iv)%32)))) = tE
	tI = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tJ = *(*int32)(unsafe.Add(a, uint32(i)+276))
	tK = *(*int32)(unsafe.Add(a, uint32(tI+tJ<<(uint(iv)%32))))
	m.StepsLeft = b - 1
	tL = Fn4765(m, tK, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	tN = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tO = *(*int32)(unsafe.Add(a, uint32(i)+276))
	*(*int32)(unsafe.Add(a, uint32(tN+tO<<3)+4)) = tL
	tP = *(*int32)(unsafe.Add(a, uint32(i)+276))
	iw = 1
	*(*int32)(unsafe.Add(a, uint32(i)+276)) = tP + iw
	dm = dm + 4
	dn = dn + iw
	goto bO
bR:
	iy = 12
	tS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	a8 = Fn5014(m, tS<<2+iy)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4893(m, ix, a8)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = iz
	a9 = iy
	iA = iz
	do = 0
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(iA) <= uint32(do) {
		iB = a8
		iC = 300
		goto bV
	}
	tV = *(*int32)(unsafe.Add(a, uint32(a9+O)))
	m.StepsLeft = b - 1
	tW = Fn4843(m, tV, 8673031)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8+a9))) = tW
	tY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a9 = a9 + 4
	iA = tY
	do = do + 1
	goto fM
bU:
	dq = 0
	goto J
bW:
	iG = 0
	goto bY
fN:
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = eE
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = eE
	m.StepsLeft = b - 1
	uB = Fn4797(m, c+384, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	dx = c + 568
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+8)))
	if iX == 10 {
		goto fO
	}
	iZ = dx
	bc = iX
fP:
	if bc == 0 {
		goto fQ
	}
	if bc == 8 {
		goto fR
	}
	m.StepsLeft = b - 1
	uH = Fn668(m, bc)
	a = m.M
	b = m.StepsLeft
	dy = uH
au:
	uI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = uB
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = uI
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = dy
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8793962, c+368)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	uz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = uz
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8493730, c+352)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = ar
	m.StepsLeft = b - 1
	uv = Fn4797(m, c+424, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = uv
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ux
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8794271, c+400)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	goto fS
bH:
	m.StepsLeft = b - 1
	Fn4845(m, c+568, iL)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = ar
	iR = base.I32_wrap_i64(int64(uint64(ar) >> 32))
	if iR&151552 != 0 {
		goto fT
	}
	iS = iR
	eE = ar
	goto bI
bK:
	yN = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = yN
	m.StepsLeft = b - 1
	uj = Fn4894(m, c+392, iT)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	if uj == 0 {
		goto fN
	}
	goto bL
bM:
	up = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = up | 2048
	uq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = uq&-16781313 | 16777216
	goto bN
fO:
	iY = *(*int32)(unsafe.Add(a, uint32(dx)))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+16)))
	iZ = iY + 8
	bc = uD
	goto fP
fQ:
	dy = 8599186
	goto au
fR:
	uE = *(*int32)(unsafe.Add(a, uint32(iZ)))
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+16))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+4))
	dy = uG + 16
	goto au
fU:
	vG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = vG
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8398589, c+224)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	vE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = vE
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8663635, c+208)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = R | 2
	kL = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = kL
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = kL
	m.StepsLeft = b - 1
	vB = Fn4797(m, c+248, 0)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ji
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = vB
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8641982, c+240)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	vz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = vz
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8790469, c+288)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = as
	m.StepsLeft = b - 1
	vv = Fn4797(m, c+328, 0)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	vx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = vv
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = vx
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8794316, c+304)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8497865, 0)
	a = m.M
	b = m.StepsLeft
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8457091, 0)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8647410, 0)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8604242, 0)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8647708, 0)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	i1 = 36
	if Q&i1 == i1 {
		goto f3
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uK = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if i0&1 != 0 {
		goto f4
	}
	i4 = Q
f5:
	i5 = g + 88
	dA = i3 + 12
	aj = i4
	dB = uK
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dA)))
	i6 = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	uL = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	m.StepsLeft = b - 1
	e = Fn4787(m, uL+8)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = 0
	m.StepsLeft = b - 1
	uN = Fn4895(m, g, e, ak)
	a = m.M
	b = m.StepsLeft
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	uP = 13688984
	uQ = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = e
	if ak == 0 {
		goto f7
	}
	if aj&64 == 0 {
		goto av
	}
	uT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = uT | 16
av:
	i7 = 0
	if dz == i7 {
		goto f8
	}
	m.StepsLeft = b - 1
	Fn4845(m, c+568, dz)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = as
	i8 = base.I32_wrap_i64(int64(uint64(as) >> 32))
	if i8&151552 != 0 {
		goto fY
	}
	R = i8
	eF = as
f9:
	if i6 == 0 {
		dC = i7
		goto aw
	}
	al = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if uV&64 != 0 {
		dC = al
		goto aw
	}
	uW = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = uW + 1
	dC = al
aw:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i9 == 0 {
		goto ga
	}
	dD = i9
gb:
	dE = *(*int32)(unsafe.Add(a, uint32(i5)+16))
	uZ = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(dE+(uZ|dD)<<2)))
	if ja == -1 {
		goto ax
	}
	dF = ja + dE
	jb = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if jb == e {
		dH = dF
		goto ay
	}
	be = dF
	bf = jb
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 0)|base.B2i32(u0 != dD) != 0 {
		goto az
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	u1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jc != u1 {
		goto az
	}
	m.StepsLeft = b - 1
	u2 = Fn18572(m, bf+16, e+16, jc)
	a = m.M
	b = m.StepsLeft
	if u2 == 0 {
		dH = be
		goto ay
	}
az:
	jd = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if jd == -1 {
		goto ax
	}
	dG = jd + dE
	je = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	if je != e {
		be = dG
		bf = je
		goto gc
	}
	dH = dG
ay:
	jf = dH
gd:
	if jf != 0 {
		goto fX
	}
	jg = bd + 12
	u3 = *(*int32)(unsafe.Add(a, uint32(jg)))
	if u3 != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = base.B2i32(ak|R&33554431 == 0)
z:
	vh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uN != 0 {
		goto gf
	}
	jn = 0
gg:
	dK = int32(uint32(vh)>>9)&128 | jn | aj
	if dK&128 != 0 {
		goto gh
	}
gi:
	yQ = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = yQ
	m.StepsLeft = b - 1
	am = Fn774(m, g, e, c+568, dK, dC, c+200)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	if ak != 0 {
		goto gj
	}
gk:
	if i2 == 0 {
		goto aA
	}
	jo = 0
	m.StepsLeft = b - 1
	Fn4844(m, am+16, i2, jo, 8, jo)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(am)+16))
	m.StepsLeft = b - 1
	vm = Fn245(m, vl, 8701460, 8, 0)
	a = m.M
	b = m.StepsLeft
	if vm == 0 {
		goto aA
	}
	vn = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = vn | 268435456
aA:
	*(*int32)(unsafe.Add(a, _consts[31])) = uQ
	dA = dA + 4
	aj = dK
	dB = dB - 1
	goto f6
f4:
	if Q&32 != 0 {
		goto f2
	}
	if Q&6 != 0 {
		goto f1
	}
	if Q&64 != 0 {
		goto f0
	}
	i4 = Q | 64
	goto f5
f7:
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if uR&1 != 0 {
		goto fZ
	}
	if aj&64 == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8457394, 0)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	R = 0
	eF = 0
	goto f9
ga:
	m.StepsLeft = b - 1
	uX = Fn4520(m, e)
	a = m.M
	b = m.StepsLeft
	uY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dD = uY
	goto gb
ax:
	jf = 0
	goto gd
ge:
	jh = c + 568
	m.StepsLeft = b - 1
	Fn4820(m, jh, jg, 0)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	if R&33554431 == 0 {
		goto z
	}
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if u5 == 11 {
		goto z
	}
	yP = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = yP
	m.StepsLeft = b - 1
	u6 = Fn4894(m, c+280, jh)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	if u6 != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = eF
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = eF
	m.StepsLeft = b - 1
	ji = Fn4797(m, c+272, 0)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	if R&524288 == 0 {
		goto gl
	}
gm:
	dI = c + 568
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+8)))
	if jj == 10 {
		goto gn
	}
	jl = dI
	dJ = jj
gp:
	switch dJ {
	case 0:
		jm = 8599186
		goto aB
	default:
	case 2:
		goto gq
	case 3:
		goto gr
	case 8:
		goto gs
	}
	m.StepsLeft = b - 1
	ve = Fn668(m, dJ)
	a = m.M
	b = m.StepsLeft
	bg = ve
A:
	vf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ji
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = vf
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bg
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8794143, c+256)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if u9 == 1 {
		goto fW
	}
	goto gm
gn:
	jk = *(*int32)(unsafe.Add(a, uint32(dI)))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+16)))
	jl = jk + 8
	dJ = va
	goto gp
aB:
	bg = jm
	goto A
gr:
	jm = 8641412
	goto aB
gq:
	bg = 8654103
	goto A
gs:
	vb = *(*int32)(unsafe.Add(a, uint32(jl)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+16))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+4))
	bg = vd + 16
	goto A
gf:
	jn = 512
	goto gg
gh:
	if R&33554431 == 0 {
		goto fV
	}
	if aj&16 != 0 {
		goto fU
	}
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn4896(m, am, e, dz, ak)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto gk
gt:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = C
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8644352, c+192)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = C
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8644306, c+176)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	C = Fn4787(m, vJ+8)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = S
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if vL&64 != 0 {
		goto gv
	}
	vM = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = vM + 1
	jp = 262
gw:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = jp
	m.StepsLeft = b - 1
	vN = Fn579(m, c+568)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	dL = 1
	vP = *(*int32)(unsafe.Add(a, uint32(u)+148))
	vQ = *(*int32)(unsafe.Add(a, uint32(u)+140))
	jq = vQ<<(uint(dL)%32)&8 ^ 24
	jr = *(*int32)(unsafe.Add(a, uint32(u)+152))
	bh = vP + jq*(jr-dL)
	dM = jr
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM == 0 {
		jt = dL
		goto aC
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(bh+8))))
	if vR != 0 {
		goto gy
	}
gz:
	bh = bh + (0 - jq)
	dM = dM - 1
	goto gx
gv:
	jp = 6
	goto gw
gA:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = jt
	m.StepsLeft = b - 1
	vW = Fn579(m, c+544)
	a = m.M
	b = m.StepsLeft
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = C
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if vY&64 != 0 {
		goto gB
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = vZ + 1
	ju = 262
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = ju
	m.StepsLeft = b - 1
	v0 = Fn579(m, c+512)
	a = m.M
	b = m.StepsLeft
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(u)+308))
	if dN != 0 {
		goto gD
	}
	jx = jw
gE:
	if jx != 0 {
		goto gu
	}
	if dN != 0 {
		goto gF
	}
	jy = 1
gG:
	if jy == 0 {
		goto gt
	}
	m.StepsLeft = b - 1
	v2 = Fn588(m, 1028, vN, vW, v0, dN)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = v2
	jz = 0
	m.StepsLeft = b - 1
	Fn4820(m, c+488, c+540, jz)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if jA == 0 {
		dO = jz
		goto aD
	}
	an = *(*int32)(unsafe.Add(a, uint32(jA)+8))
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if v5&64 != 0 {
		dO = an
		goto aD
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v6 + 1
	dO = an
aD:
	m.StepsLeft = b - 1
	x = Fn788(m, u, C, c+488, 1, dO)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v8 | 64
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	m.StepsLeft = b - 1
	Fn603(m, v9)
	a = m.M
	b = m.StepsLeft
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jB == 0 {
		goto b
	}
	jC = x + 20
	jD = 0
	m.StepsLeft = b - 1
	Fn4844(m, jC, jB, jD, 16, jD)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	wc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = b - 1
	wd = Fn245(m, wc, 8733425, 10, 0)
	a = m.M
	b = m.StepsLeft
	if wd != 0 {
		goto gH
	}
gI:
	wf = *(*int32)(unsafe.Add(a, uint32(jC)))
	m.StepsLeft = b - 1
	wg = Fn245(m, wf, 8701460, 8, 0)
	a = m.M
	b = m.StepsLeft
	if wg == 0 {
		goto b
	}
	wh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = wh | 268435456
	wi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = wi&-16781313 | 16777216
	goto b
aC:
	goto gA
gJ:
	vT = *(*int32)(unsafe.Add(a, uint32(js)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+20))
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+8))
	jt = vV + 1
	goto aC
gy:
	js = *(*int32)(unsafe.Add(a, uint32(bh)))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(js)+12)))
	if vS&64 != 0 {
		goto gJ
	}
	goto gz
gB:
	ju = 6
	goto gC
gD:
	jx = jv
	goto gE
gF:
	jy = jw
	goto gG
gH:
	we = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = we | 2048
	goto gI
aE:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8642390, 0)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8688712, 0)
	a = m.M
	b = m.StepsLeft
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8431702, 0)
	a = m.M
	b = m.StepsLeft
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = y
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8603204, c+160)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	dR = *(*int32)(unsafe.Add(a, uint32(dP)))
	wp = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	y = *(*int32)(unsafe.Add(a, uint32(wp)+8))
	wq = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	wr = int32(*(*uint16)(unsafe.Add(a, uint32(wq))))
	if wr != 64 {
		goto gM
	}
	jH = dR + 12
	jI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if jI == 5 {
		goto gN
	}
	dX = jI
gO:
	if dX == 8 {
		goto gP
	}
	jU = dX
gQ:
	if jU == 12 {
		goto gR
	}
gS:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = y
	m.StepsLeft = b - 1
	Fn4499(m, 128, 8930741, c+144)
	a = m.M
	b = m.StepsLeft
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
g:
	dP = dP + 4
	dQ = dQ + 1
	goto bC
gN:
	jJ = y + 16
	jK = 8487051
	if jJ == jK {
		goto gT
	}
	dS = jJ
	dT = jK
	dU = 5
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dU == 0 {
		goto gV
	}
	dV = 1
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(wt)+uint32(_consts[18]))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ws)+uint32(_consts[18]))))
	if jL == jM {
		dS = dS + dV
		dT = dT + dV
		dU = dU - dV
		goto gU
	}
	dW = jL - jM
aF:
	if dW == 0 {
		goto gW
	}
	wD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dX = wD
	goto gO
gT:
	dW = 0
	goto aF
gV:
	dW = 0
	goto aF
gW:
	m.StepsLeft = b - 1
	Fn4820(m, c+568, jH, 0)
	a = m.M
	b = m.StepsLeft
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if wv == 4 {
		goto gX
	}
	m.StepsLeft = b - 1
	wx = Fn4695(m, c+568, 0)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	jN = wx
gY:
	*(*int32)(unsafe.Add(a, _consts[5])) = jN
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	if wz == 0 {
		goto g
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+568))
	wA = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = wA - 1
	*(*int32)(unsafe.Add(a, uint32(jO))) = jP
	if jP != 0 {
		goto g
	}
	wB = *(*int32)(unsafe.Add(a, uint32(c)+568))
	m.StepsLeft = b - 1
	Fn4681(m, wB)
	a = m.M
	b = m.StepsLeft
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	goto g
gX:
	ww = *(*int32)(unsafe.Add(a, uint32(c)+568))
	jN = ww
	goto gY
gZ:
	j0 = *(*int32)(unsafe.Add(a, _consts[25]))
	wN = *(*int32)(unsafe.Add(a, uint32(j0)+8))
	j1 = -1
	ec = wN
	ed = j0 + 12
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec == 0 {
		ef = j1
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	if l0 == ee {
		goto g1
	}
	if ee == 0 {
		goto g2
	}
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	if wO != 538 {
		ef = j1
		goto B
	}
g2:
	ec = ec - 1
	ed = ed + 4
	goto g0
g3:
	jZ = *(*int32)(unsafe.Add(a, _consts[25]))
	wK = *(*int32)(unsafe.Add(a, uint32(jZ)+8))
	d8 = -1
	d9 = wK
	ea = jZ + 12
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d9 == 0 {
		bi = d8
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if l0 == eb {
		goto g5
	}
	if eb == 0 {
		goto g6
	}
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	if wL != 538 {
		bi = d8
		goto r
	}
	d9 = d9 - 1
	ea = ea + 4
	goto g4
gP:
	jQ = y + 16
	jR = 8630737
	if jQ == jR {
		goto g7
	}
	dY = jQ
	dZ = jR
	d0 = 8
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d0 == 0 {
		goto g9
	}
	d1 = 1
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(wF)+uint32(_consts[18]))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(wE)+uint32(_consts[18]))))
	if jS == jT {
		dY = dY + d1
		dZ = dZ + d1
		d0 = d0 - d1
		goto g8
	}
	d2 = jS - jT
aG:
	if d2 == 0 {
		goto g3
	}
	wG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jU = wG
	goto gQ
g7:
	d2 = 0
	goto aG
g9:
	d2 = 0
	goto aG
gR:
	jV = y + 16
	jW = 8494354
	if jV == jW {
		goto ha
	}
	d3 = jV
	d4 = jW
	d5 = 12
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 == 0 {
		goto hc
	}
	d6 = 1
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(wI)+uint32(_consts[18]))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(wH)+uint32(_consts[18]))))
	if jX == jY {
		d3 = d3 + d6
		d4 = d4 + d6
		d5 = d5 - d6
		goto hb
	}
	d7 = jX - jY
aH:
	if d7 == 0 {
		goto gZ
	}
	goto gS
ha:
	d7 = 0
	goto aH
hc:
	d7 = 0
	goto aH
hd:
	if bi != -1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8431774, 0)
	a = m.M
	b = m.StepsLeft
	wM = m.ExcPending
	if wM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
he:
	goto hd
r:
	goto he
g5:
	bi = 0
	goto r
g6:
	bi = d8
	goto r
hf:
	if ef == -1 {
		goto gL
	}
	wP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if wP != 0 {
		goto gK
	}
	m.StepsLeft = b - 1
	Fn4820(m, c+568, jH, 0)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if wR != 4 {
		goto aE
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+568))
	if 2 <= uint32(j2) {
		goto aE
	}
	if j2 != 1 {
		goto g
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[6]))
	wS = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	*(*int32)(unsafe.Add(a, uint32(j3)+4)) = wS | -2147483648
	goto g
B:
	goto hf
g1:
	ef = 0
	goto B
bj:
	ej = *(*int32)(unsafe.Add(a, _consts[6]))
	kb = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if kb&32768 == 0 {
		goto hg
	}
	ek = ej
hh:
	el = *(*int32)(unsafe.Add(a, uint32(ek)+44))
	*(*int32)(unsafe.Add(a, uint32(ek)+44)) = el + 1
	*(*int32)(unsafe.Add(a, _consts[8])) = el
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = E
	xg = 674
	*(*uint16)(unsafe.Add(a, uint32(c)+568)) = uint16(xg)
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = el
	m.StepsLeft = b - 1
	xh = Fn416(m, 13688840, c+568)
	a = m.M
	b = m.StepsLeft
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	goto bk
hg:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = kb | 32768
	xf = *(*int32)(unsafe.Add(a, _consts[6]))
	ek = xf
	goto hh
bl:
	m.StepsLeft = b - 1
	xl = Fn4874(m, 0)
	a = m.M
	b = m.StepsLeft
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = xl
	goto bm
hi:
	if ao != 0 {
		goto hj
	}
hk:
	*(*int32)(unsafe.Add(a, _consts[7])) = j4
	m.StepsLeft = b - 1
	Fn4966(m, bj)
	a = m.M
	b = m.StepsLeft
	yC = m.ExcPending
	if yC != 0 {
		goto a
	}
	goto b
bn:
	en = 0
	eo = bj
	kc = em
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kc) <= uint32(en) {
		goto hi
	}
	xn = *(*int32)(unsafe.Add(a, uint32(eo)))
	kd = *(*int32)(unsafe.Add(a, _consts[6]))
	xo = *(*int32)(unsafe.Add(a, uint32(kd)+68))
	ke = xo + xn*28
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+24)))
	if xp == 42 {
		goto hm
	}
	kf = 8
hn:
	xq = *(*int32)(unsafe.Add(a, uint32(kd)+64))
	*(*int32)(unsafe.Add(a, uint32(ke+kf))) = xq
	xr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	en = en + 1
	eo = eo + 4
	kc = xr
	goto hl
hm:
	kf = 4
	goto hn
bo:
	m.StepsLeft = b - 1
	xt = Fn4787(m, kh+8)
	a = m.M
	b = m.StepsLeft
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	xv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	U = xt
	ep = xv
	goto bp
ho:
	m.StepsLeft = b - 1
	Fn4966(m, eq)
	a = m.M
	b = m.StepsLeft
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4839(m, xs)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	if aq == ep {
		T = aq
		goto G
	}
	m.StepsLeft = b - 1
	x2 = Fn4874(m, 0)
	a = m.M
	b = m.StepsLeft
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj+aq<<2))) = x2
	kz = *(*int32)(unsafe.Add(a, _consts[6]))
	x4 = *(*int32)(unsafe.Add(a, uint32(kz)+68))
	x5 = *(*int32)(unsafe.Add(a, uint32(kz)+64))
	*(*int32)(unsafe.Add(a, uint32(x4+ki*28)+8)) = x5
	T = aq
	goto G
br:
	es = 0
	et = eq
	kj = bn
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kj-1) <= uint32(es) {
		goto ho
	}
	xz = *(*int32)(unsafe.Add(a, uint32(et)))
	kk = *(*int32)(unsafe.Add(a, _consts[6]))
	xA = *(*int32)(unsafe.Add(a, uint32(kk)+68))
	kl = xA + xz*28
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+24)))
	if xB == 42 {
		goto hq
	}
	km = 8
hr:
	xC = *(*int32)(unsafe.Add(a, uint32(kk)+64))
	*(*int32)(unsafe.Add(a, uint32(kl+km))) = xC
	xD = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	es = es + 1
	et = et + 4
	kj = xD
	goto hp
hq:
	km = 4
	goto hr
bs:
	kn = 0
	goto bt
bu:
	xI = *(*int32)(unsafe.Add(a, uint32(ko)+100))
	*(*int32)(unsafe.Add(a, uint32(xI+E<<4)+4)) = eu
	goto bv
bw:
	xP = *(*int32)(unsafe.Add(a, _consts[23]))
	ew = *(*int32)(unsafe.Add(a, uint32(xP)+88))
	if U == ew {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)+12))
	xQ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	if ex == xQ {
		goto hs
	}
ht:
	xR = 8
	*(*uint8)(unsafe.Add(a, uint32(z)+27)) = uint8(xR)
	m.StepsLeft = b - 1
	xS = Fn4855(m, U)
	a = m.M
	b = m.StepsLeft
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	kx = xS
	goto bx
hs:
	ey = 0
	if ex == ey {
		eC = ey
		goto aI
	}
	ez = U + 16
	eA = ew + 16
	kt = ex
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if ku == kv {
		goto hv
	}
	eC = ku - kv
aI:
	if eC == 0 {
		goto E
	}
	goto ht
hv:
	eB = 1
	kw = kt - eB
	if kw != 0 {
		ez = ez + eB
		eA = eA + eB
		kt = kw
		goto hu
	}
	eC = ey
	goto aI
by:
	xV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = xV | 1
	goto bz
bA:
	m.StepsLeft = b - 1
	xW = Fn4874(m, 0)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm+eq))) = xW
	ky = *(*int32)(unsafe.Add(a, _consts[6]))
	xY = *(*int32)(unsafe.Add(a, uint32(ky)+68))
	xZ = *(*int32)(unsafe.Add(a, uint32(ky)+64))
	*(*int32)(unsafe.Add(a, uint32(xY+eu*28)+8)) = xZ
	goto bB
hj:
	x6 = *(*int32)(unsafe.Add(a, _consts[6]))
	kA = *(*int32)(unsafe.Add(a, uint32(x6)+64))
	x7 = 13688840
	x8 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = x8 - 1
	x9 = 671
	*(*uint16)(unsafe.Add(a, uint32(c)+568)) = uint16(x9)
	ya = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ya
	m.StepsLeft = b - 1
	yb = Fn416(m, 13688840, c+568)
	a = m.M
	b = m.StepsLeft
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	yd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = yd
	m.StepsLeft = b - 1
	bp = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	yf = 2
	*(*uint8)(unsafe.Add(a, uint32(bp)+27)) = uint8(yf)
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = E
	yg = 162
	*(*uint8)(unsafe.Add(a, uint32(bp)+24)) = uint8(yg)
	yh = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = yh
	m.StepsLeft = b - 1
	yi = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	yk = 42
	*(*uint8)(unsafe.Add(a, uint32(yi)+24)) = uint8(yk)
	yl = 13688993
	ym = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	yn = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(yn)
	m.StepsLeft = b - 1
	Fn4839(m, ao)
	a = m.M
	b = m.StepsLeft
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ym)
	kB = E << 4
	yp = 13688868
	yq = *(*int32)(unsafe.Add(a, _consts[6]))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+100))
	*(*int32)(unsafe.Add(a, uint32(kB+yr)+8)) = kA + 2
	kC = *(*int32)(unsafe.Add(a, _consts[6]))
	ys = *(*int32)(unsafe.Add(a, uint32(kC)+100))
	yt = *(*int32)(unsafe.Add(a, uint32(kC)+64))
	*(*int32)(unsafe.Add(a, uint32(kB+ys)+12)) = yt
	m.StepsLeft = b - 1
	eD = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	yv = 675
	*(*uint16)(unsafe.Add(a, uint32(eD)+24)) = uint16(yv)
	yw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = j4
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = yw
	kD = *(*int32)(unsafe.Add(a, _consts[6]))
	yx = *(*int32)(unsafe.Add(a, uint32(kD)+68))
	kE = yx + (kA+1)*28
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+24)))
	if yy == 42 {
		goto hw
	}
	kF = 8
hx:
	yz = *(*int32)(unsafe.Add(a, uint32(kD)+64))
	*(*int32)(unsafe.Add(a, uint32(kE+kF))) = yz
	*(*int32)(unsafe.Add(a, _consts[8])) = w1
	yA = 13688840
	yB = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = yB - 1
	goto hk
hw:
	kF = 4
	goto hx
bg:
	yE = *(*int32)(unsafe.Add(a, uint32(kH)+68))
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(yE+kI*28-4))))
	if yF == 105 {
		goto f
	}
	goto D
	goto D
}
func Fn9529(m *base.Module, l0 int32, l1 int32, l2 int32) {
	U := m.StepsLeft
	c := m.M
	var ff, fg, fh, fi, fj, d, e4, O, P, T, Q, V, x, y, z, A int32
	var B, C, D, E, F, G, g, a8, a, R, h, a9, ba, H, S, e int32
	var I, i, bb, f, J, bc, bd, j, be, bf, bg, bh, k, bi, bj, bk int32
	var l, bl, bm, bn, n, bo, bp, bq, br, bs, bt, bu, K, L, bv, o int32
	var bw, bx, by, N, bz, bA, W, p, bB, X, Y, Z, bC, bD, bE, aa int32
	var bF, ab, bG, ac, ad, ae, bH, bI, bJ, af, bK, ag, bL, ah, ai, aj int32
	var bM, bN, bO, ak, bP, al, bQ, bR, bS, bT, b, q, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, am, ck, cl, cm, an, r, ao, ap, cn, aq int32
	var co, ar, cp, cq, cr, as, at, au, cs, av, ct, aw, cu, cv, cw, ax int32
	var ay, az, cx, aA, cy, aB, cz, cA, cB, cC, cD, s, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, e5, t, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, aC, dt, aD, du, dv, dw, u, aE, aF, aG, dx, aH, dy, aI, dz int32
	var dA, dB, aJ, aK, aL, dC, aM, dD, aN, dE, dF, dG, aO, aP, aQ, dH int32
	var aR, dI, dJ, dK, dL, dM, dN, v, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, aS, ee, ef, eg, eh, w, ei, aT, ej, aU, ek, aV, aW, aX int32
	var el, em, en, aY, eo, aZ, ep, a0, a1, a2, eq, er, es, a3, et, a4 int32
	var eu, a5, a6, ev, a7, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var e6, eX, eY, e7, eZ, e0, e8, e1, e9, e2, e3, fa, fb, fc, fd, fe int32
	if l2 != 0 {
		ff = *(*int32)(unsafe.Add(c, uint32(l0)+16))
		fg = *(*int32)(unsafe.Add(c, uint32(l0)+12))
		fh = *(*int32)(unsafe.Add(c, uint32(l0)+8))
		fi = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		fj = *(*int32)(unsafe.Add(c, uint32(l0)))
		d = l1
		e4 = l2
		O = fg
		P = fi
		T = fh
		Q = ff
		V = fj
		for {
			U--
			if U < 0 {
				U = base.StepsOut(m, U)
			}
			x = *(*int32)(unsafe.Add(c, uint32(d+44)))
			y = *(*int32)(unsafe.Add(c, uint32(d+40)))
			z = *(*int32)(unsafe.Add(c, uint32(d+20)))
			A = *(*int32)(unsafe.Add(c, uint32(d+52)))
			B = *(*int32)(unsafe.Add(c, uint32(d+28)))
			C = *(*int32)(unsafe.Add(c, uint32(d+36)))
			D = *(*int32)(unsafe.Add(c, uint32(d+32)))
			E = *(*int32)(unsafe.Add(c, uint32(d+24)))
			F = *(*int32)(unsafe.Add(c, uint32(d+4)))
			G = *(*int32)(unsafe.Add(c, uint32(d)))
			g = 11
			a8 = base.I32_rotl(G+(P^T^O+V), g) + Q
			a = 10
			R = base.I32_rotl(T, a)
			h = 14
			a9 = base.I32_rotl(F+Q+(a8^(R^P)), h) + O
			ba = base.I32_rotl(a9, a)
			H = *(*int32)(unsafe.Add(c, uint32(d+16)))
			S = base.I32_rotl(P, a)
			e = 8
			I = *(*int32)(unsafe.Add(c, uint32(d+e)))
			i = 15
			bb = base.I32_rotl(I+O+(S^a8^a9), i) + R
			f = 12
			J = *(*int32)(unsafe.Add(c, uint32(d+f)))
			bc = base.I32_rotl(a8, a)
			bd = base.I32_rotl(J+R+(a9^bc^bb), f) + S
			j = 5
			be = base.I32_rotl(H+S+(bb^ba^bd), j) + bc
			bf = base.I32_rotl(bd, a)
			bg = base.I32_rotl(bb, a)
			bh = base.I32_rotl(bc+z+(bd^bg^be), e) + ba
			k = 7
			bi = base.I32_rotl(E+ba+(be^bf^bh), k) + bg
			bj = base.I32_rotl(bi, a)
			bk = base.I32_rotl(be, a)
			l = 9
			bl = base.I32_rotl(bg+B+(bk^bh^bi), l) + bf
			bm = base.I32_rotl(bh, a)
			bn = base.I32_rotl(bf+D+(bi^bm^bl), g) + bk
			n = 13
			bo = base.I32_rotl(C+bk+(bl^bj^bn), n) + bm
			bp = base.I32_rotl(bn, a)
			bq = base.I32_rotl(bl, a)
			br = bj + base.I32_rotl(bm+y+(bn^bq^bo), h)
			bs = base.I32_rotl(x+bj+(bo^bp^br), i) + bq
			bt = base.I32_rotl(bs, a)
			bu = base.I32_rotl(br, a)
			K = *(*int32)(unsafe.Add(c, uint32(d+60)))
			L = *(*int32)(unsafe.Add(c, uint32(d+48)))
			bv = base.I32_rotl(bo, a)
			o = 6
			bw = base.I32_rotl(bq+L+(br^bv^bs), o) + bp
			bx = base.I32_rotl(bp+A+(bw^(bs^bu)), k) + bv
			by = base.I32_rotl(bw, a)
			N = *(*int32)(unsafe.Add(c, uint32(d+56)))
			bz = base.I32_rotl(bv+N+(bw^bt^bx), l) + bu
			bA = bt + base.I32_rotl(bu+K+(bx^by^bz), e)
			W = base.I32_rotl(bx, a)
			p = 1518500249
			bB = base.I32_rotl(B+bt+(bA&(bz^W)^W)+p, k) + by
			X = base.I32_rotl(bB, a)
			Y = base.I32_rotl(bA, a)
			Z = base.I32_rotl(bz, a)
			bC = base.I32_rotl(by+H+(bB&(Z^bA)^Z)+p, o) + W
			bD = base.I32_rotl(W+A+(bC&(Y^bB)^Y)+p, e) + Z
			bE = Y + base.I32_rotl(F+Z+(bD&(bC^X)^X)+p, n)
			aa = base.I32_rotl(bC, a)
			bF = base.I32_rotl(y+Y+(bE&(bD^aa)^aa)+p, g) + X
			ab = base.I32_rotl(bD, a)
			bG = base.I32_rotl(E+X+(bF&(bE^ab)^ab)+p, l) + aa
			ac = base.I32_rotl(bG, a)
			ad = base.I32_rotl(bF, a)
			ae = base.I32_rotl(bE, a)
			bH = base.I32_rotl(aa+K+(bG&(ae^bF)^ae)+p, k) + ab
			bI = base.I32_rotl(ab+J+(bH&(ad^bG)^ad)+p, i) + ae
			bJ = base.I32_rotl(L+ae+(bI&(bH^ac)^ac)+p, k) + ad
			af = base.I32_rotl(bH, a)
			bK = base.I32_rotl(G+ad+(bJ&(bI^af)^af)+p, f) + ac
			ag = base.I32_rotl(bI, a)
			bL = base.I32_rotl(C+ac+(bK&(bJ^ag)^ag)+p, i) + af
			ah = base.I32_rotl(bL, a)
			ai = base.I32_rotl(bK, a)
			aj = base.I32_rotl(bJ, a)
			bM = base.I32_rotl(af+z+(bL&(aj^bK)^aj)+p, l) + ag
			bN = base.I32_rotl(ag+I+(bM&(ai^bL)^ai)+p, g) + aj
			bO = base.I32_rotl(N+aj+(bN&(bM^ah)^ah)+p, k) + ai
			ak = base.I32_rotl(bM, a)
			bP = ah + base.I32_rotl(x+ai+(bO&(bN^ak)^ak)+p, n)
			al = base.I32_rotl(bN, a)
			bQ = base.I32_rotl(D+ah+(bP&(bO^al)^al)+p, f) + ak
			bR = base.I32_rotl(bQ, a)
			bS = base.I32_rotl(bP, a)
			bT = base.I32_rotl(bO, a)
			b = -1
			q = 1859775393
			bU = base.I32_rotl(ak+J+(bQ|(bP^b)^bT)+q, g) + al
			bV = base.I32_rotl(al+y+(bU|(bQ^b)^bS)+q, n) + bT
			bW = base.I32_rotl(N+bT+(bV|(bU^b)^bR)+q, o) + bS
			bX = base.I32_rotl(bU, a)
			bY = base.I32_rotl(H+bS+(bW|(bV^b)^bX)+q, k) + bR
			bZ = base.I32_rotl(bV, a)
			b0 = base.I32_rotl(C+bR+(bY|(bW^b)^bZ)+q, h) + bX
			b1 = base.I32_rotl(b0, a)
			b2 = base.I32_rotl(bY, a)
			b3 = base.I32_rotl(bW, a)
			b4 = base.I32_rotl(bX+K+(b0|(bY^b)^b3)+q, l) + bZ
			b5 = base.I32_rotl(bZ+D+(b4|(b0^b)^b2)+q, n) + b3
			b6 = base.I32_rotl(F+b3+(b5|(b4^b)^b1)+q, i) + b2
			b7 = base.I32_rotl(b4, a)
			b8 = base.I32_rotl(I+b2+(b6|(b5^b)^b7)+q, h) + b1
			b9 = base.I32_rotl(b5, a)
			ca = base.I32_rotl(B+b1+(b8|(b6^b)^b9)+q, e) + b7
			cb = base.I32_rotl(ca, a)
			cc = base.I32_rotl(b8, a)
			cd = base.I32_rotl(b6, a)
			ce = base.I32_rotl(b7+G+(ca|(b8^b)^cd)+q, n) + b9
			cf = base.I32_rotl(b9+E+(ce|(ca^b)^cc)+q, o) + cd
			cg = base.I32_rotl(A+cd+(cf|(ce^b)^cb)+q, j) + cc
			ch = base.I32_rotl(ce, a)
			ci = base.I32_rotl(x+cc+(cg|(cf^b)^ch)+q, f) + cb
			cj = base.I32_rotl(cf, a)
			am = base.I32_rotl(z+cb+(ci|(cg^b)^cj)+q, k) + ch
			ck = base.I32_rotl(am, a)
			cl = base.I32_rotl(ci, a)
			cm = base.I32_rotl(cg, a)
			an = base.I32_rotl(ch+L+(am|(ci^b)^cm)+q, j) + cj
			r = 1894007588
			ao = base.I32_rotl(cj+F+(am^(am^an)&cl)-r, g) + cm
			ap = base.I32_rotl(C+cm+((ao^an)&ck^an)-r, f) + cl
			cn = base.I32_rotl(an, a)
			aq = base.I32_rotl(x+cl+((ap^ao)&cn^ao)-r, h) + ck
			co = base.I32_rotl(ao, a)
			ar = base.I32_rotl(y+ck+((aq^ap)&co^ap)-r, i) + cn
			cp = base.I32_rotl(ar, a)
			cq = base.I32_rotl(aq, a)
			cr = base.I32_rotl(ap, a)
			as = base.I32_rotl(cn+G+((ar^aq)&cr^aq)-r, h) + co
			at = base.I32_rotl(co+D+(ar^(ar^as)&cq)-r, i) + cr
			au = base.I32_rotl(L+cr+((at^as)&cp^as)-r, l) + cq
			cs = base.I32_rotl(as, a)
			av = base.I32_rotl(H+cq+((au^at)&cs^at)-r, e) + cp
			ct = base.I32_rotl(at, a)
			aw = base.I32_rotl(A+cp+((av^au)&ct^au)-r, l) + cs
			cu = base.I32_rotl(aw, a)
			cv = base.I32_rotl(av, a)
			cw = base.I32_rotl(au, a)
			ax = base.I32_rotl(cs+J+((aw^av)&cw^av)-r, h) + ct
			ay = base.I32_rotl(ct+B+(aw^(aw^ax)&cv)-r, j) + cw
			az = base.I32_rotl(K+cw+((ay^ax)&cu^ax)-r, o) + cv
			cx = base.I32_rotl(ax, a)
			aA = base.I32_rotl(N+cv+((az^ay)&cx^ay)-r, e) + cu
			cy = base.I32_rotl(ay, a)
			aB = base.I32_rotl(z+cu+((aA^az)&cy^az)-r, o) + cx
			cz = base.I32_rotl(aB, a)
			cA = base.I32_rotl(aA, a)
			cB = base.I32_rotl(az, a)
			cC = base.I32_rotl(cx+E+((aB^aA)&cB^aA)-r, j) + cy
			cD = base.I32_rotl(cy+I+(aB^(aB^cC)&cA)-r, f) + cB
			s = 1454113458
			cE = base.I32_rotl(H+cB+(cD^(cC|(cz^b)))-s, l) + cA
			cF = base.I32_rotl(cC, a)
			cG = base.I32_rotl(G+cA+(cE^(cD|(cF^b)))-s, i) + cz
			cH = base.I32_rotl(cD, a)
			cI = base.I32_rotl(z+cz+(cG^(cE|(cH^b)))-s, j) + cF
			cJ = base.I32_rotl(cI, a)
			cK = base.I32_rotl(cG, a)
			cL = base.I32_rotl(cE, a)
			cM = base.I32_rotl(cF+C+(cI^(cG|(cL^b)))-s, g) + cH
			cN = base.I32_rotl(cH+B+(cM^(cI|(cK^b)))-s, o) + cL
			cO = base.I32_rotl(L+cL+(cN^(cM|(cJ^b)))-s, e) + cK
			cP = base.I32_rotl(cM, a)
			cQ = base.I32_rotl(I+cK+(cO^(cN|(cP^b)))-s, n) + cJ
			cR = base.I32_rotl(cN, a)
			cS = base.I32_rotl(y+cJ+(cQ^(cO|(cR^b)))-s, f) + cP
			cT = base.I32_rotl(cS, a)
			cU = base.I32_rotl(cQ, a)
			cV = base.I32_rotl(cO, a)
			cW = base.I32_rotl(cP+N+(cS^(cQ|(cV^b)))-s, j) + cR
			cX = base.I32_rotl(cR+F+(cW^(cS|(cU^b)))-s, f) + cV
			cY = base.I32_rotl(J+cV+(cX^(cW|(cT^b)))-s, n) + cU
			cZ = base.I32_rotl(cW, a)
			c0 = base.I32_rotl(D+cU+(cY^(cX|(cZ^b)))-s, h) + cT
			c1 = base.I32_rotl(cX, a)
			c2 = base.I32_rotl(x+cT+(c0^(cY|(c1^b)))-s, g) + cZ
			e5 = base.I32_rotl(c2, a)
			t = 1352829926
			c3 = base.I32_rotl(V+(T|(O^b)^P)+z+t, e) + Q
			c4 = base.I32_rotl(c3, a)
			c5 = base.I32_rotl(Q+(c3^(P|(R^b)))+N+t, l) + O
			c6 = base.I32_rotl(O+B+(c5^(c3|(S^b)))+t, l) + R
			c7 = base.I32_rotl(R+G+(c6^(c5|(c4^b)))+t, g) + S
			c8 = base.I32_rotl(c5, a)
			c9 = base.I32_rotl(S+C+(c7^(c6|(c8^b)))+t, n) + c4
			da = base.I32_rotl(c6, a)
			db = base.I32_rotl(I+c4+(c9^(c7|(da^b)))+t, i) + c8
			dc = base.I32_rotl(db, a)
			dd = base.I32_rotl(c9, a)
			de = base.I32_rotl(c7, a)
			df = base.I32_rotl(c8+x+(db^(c9|(de^b)))+t, i) + da
			dg = base.I32_rotl(da+H+(df^(db|(dd^b)))+t, j) + de
			dh = base.I32_rotl(A+de+(dg^(df|(dc^b)))+t, k) + dd
			di = base.I32_rotl(df, a)
			dj = base.I32_rotl(E+dd+(dh^(dg|(di^b)))+t, k) + dc
			dk = base.I32_rotl(dg, a)
			dl = base.I32_rotl(K+dc+(dj^(dh|(dk^b)))+t, e) + di
			dm = base.I32_rotl(dl, a)
			dn = base.I32_rotl(dj, a)
			do = base.I32_rotl(dh, a)
			dp = base.I32_rotl(di+D+(dl^(dj|(do^b)))+t, g) + dk
			dq = base.I32_rotl(dk+F+(dp^(dl|(dn^b)))+t, h) + do
			dr = base.I32_rotl(y+do+(dq^(dp|(dm^b)))+t, h) + dn
			ds = base.I32_rotl(dp, a)
			aC = base.I32_rotl(J+dn+(dr^(dq|(ds^b)))+t, f) + dm
			dt = base.I32_rotl(dq, a)
			aD = base.I32_rotl(L+dm+(aC^(dr|(dt^b)))+t, o) + ds
			du = base.I32_rotl(aD, a)
			dv = base.I32_rotl(aC, a)
			dw = base.I32_rotl(dr, a)
			u = 1548603684
			aE = base.I32_rotl(ds+E+((aC^aD)&dw^aC)+u, l) + dt
			aF = base.I32_rotl(dt+x+((aE^aD)&dv^aD)+u, n) + dw
			aG = base.I32_rotl(J+dw+((aF^aE)&du^aE)+u, i) + dv
			dx = base.I32_rotl(aE, a)
			aH = base.I32_rotl(B+dv+((aG^aF)&dx^aF)+u, k) + du
			dy = base.I32_rotl(aF, a)
			aI = base.I32_rotl(G+du+((aH^aG)&dy^aG)+u, f) + dx
			dz = base.I32_rotl(aI, a)
			dA = base.I32_rotl(aH, a)
			dB = base.I32_rotl(aG, a)
			aJ = base.I32_rotl(dx+A+((aH^aI)&dB^aH)+u, e) + dy
			aK = base.I32_rotl(dy+z+((aJ^aI)&dA^aI)+u, l) + dB
			aL = base.I32_rotl(y+dB+((aK^aJ)&dz^aJ)+u, g) + dA
			dC = base.I32_rotl(aJ, a)
			aM = base.I32_rotl(N+dA+((aL^aK)&dC^aK)+u, k) + dz
			dD = base.I32_rotl(aK, a)
			aN = base.I32_rotl(K+dz+((aM^aL)&dD^aL)+u, k) + dC
			dE = base.I32_rotl(aN, a)
			dF = base.I32_rotl(aM, a)
			dG = base.I32_rotl(aL, a)
			aO = base.I32_rotl(dC+D+((aM^aN)&dG^aM)+u, f) + dD
			aP = base.I32_rotl(dD+L+((aO^aN)&dF^aN)+u, k) + dG
			aQ = base.I32_rotl(H+dG+((aP^aO)&dE^aO)+u, o) + dF
			dH = base.I32_rotl(aO, a)
			aR = base.I32_rotl(C+dF+((aQ^aP)&dH^aP)+u, i) + dE
			dI = base.I32_rotl(aP, a)
			dJ = base.I32_rotl(F+dE+((aR^aQ)&dI^aQ)+u, n) + dH
			dK = base.I32_rotl(dJ, a)
			dL = base.I32_rotl(aR, a)
			dM = base.I32_rotl(aQ, a)
			dN = base.I32_rotl(dH+I+((dJ^aR)&dM^aR)+u, g) + dI
			v = 1836072691
			dO = base.I32_rotl(dI+K+(dN|(dJ^b)^dL)+v, l) + dM
			dP = base.I32_rotl(z+dM+(dO|(dN^b)^dK)+v, k) + dL
			dQ = base.I32_rotl(dN, a)
			dR = base.I32_rotl(F+dL+(dP|(dO^b)^dQ)+v, i) + dK
			dS = base.I32_rotl(dO, a)
			dT = base.I32_rotl(J+dK+(dR|(dP^b)^dS)+v, g) + dQ
			dU = base.I32_rotl(dT, a)
			dV = base.I32_rotl(dR, a)
			dW = base.I32_rotl(dP, a)
			dX = base.I32_rotl(dQ+B+(dT|(dR^b)^dW)+v, e) + dS
			dY = base.I32_rotl(dS+N+(dX|(dT^b)^dV)+v, o) + dW
			dZ = base.I32_rotl(E+dW+(dY|(dX^b)^dU)+v, o) + dV
			d0 = base.I32_rotl(dX, a)
			d1 = base.I32_rotl(C+dV+(dZ|(dY^b)^d0)+v, h) + dU
			d2 = base.I32_rotl(dY, a)
			d3 = base.I32_rotl(x+dU+(d1|(dZ^b)^d2)+v, f) + d0
			d4 = base.I32_rotl(d3, a)
			d5 = base.I32_rotl(d1, a)
			d6 = base.I32_rotl(dZ, a)
			d7 = base.I32_rotl(d0+D+(d3|(d1^b)^d6)+v, n) + d2
			d8 = base.I32_rotl(d2+L+(d7|(d3^b)^d5)+v, j) + d6
			d9 = base.I32_rotl(I+d6+(d8|(d7^b)^d4)+v, h) + d5
			ea = base.I32_rotl(d7, a)
			eb = base.I32_rotl(y+d5+(d9|(d8^b)^ea)+v, n) + d4
			ec = base.I32_rotl(d8, a)
			ed = base.I32_rotl(G+d4+(eb|(d9^b)^ec)+v, n) + ea
			aS = base.I32_rotl(ed, a)
			ee = base.I32_rotl(eb, a)
			ef = base.I32_rotl(d9, a)
			eg = base.I32_rotl(ea+H+(ed|(eb^b)^ef)+v, k) + ec
			eh = base.I32_rotl(ec+A+(eg|(ed^b)^ee)+v, j) + ef
			w = 2053994217
			ei = base.I32_rotl(D+ef+(eh&(aS^eg)^aS)+w, i) + ee
			aT = base.I32_rotl(eg, a)
			ej = aS + base.I32_rotl(E+ee+(ei&(eh^aT)^aT)+w, j)
			aU = base.I32_rotl(eh, a)
			ek = base.I32_rotl(H+aS+(ej&(ei^aU)^aU)+w, e) + aT
			aV = base.I32_rotl(ek, a)
			aW = base.I32_rotl(ej, a)
			aX = base.I32_rotl(ei, a)
			el = base.I32_rotl(aT+F+(ek&(aX^ej)^aX)+w, g) + aU
			em = base.I32_rotl(aU+J+(el&(aW^ek)^aW)+w, h) + aX
			en = base.I32_rotl(x+aX+(em&(el^aV)^aV)+w, h) + aW
			aY = base.I32_rotl(el, a)
			eo = base.I32_rotl(K+aW+(en&(em^aY)^aY)+w, o) + aV
			aZ = base.I32_rotl(em, a)
			ep = base.I32_rotl(G+aV+(eo&(en^aZ)^aZ)+w, h) + aY
			a0 = base.I32_rotl(ep, a)
			a1 = base.I32_rotl(eo, a)
			a2 = base.I32_rotl(en, a)
			eq = base.I32_rotl(aY+z+(ep&(a2^eo)^a2)+w, o) + aZ
			er = base.I32_rotl(aZ+L+(eq&(a1^ep)^a1)+w, l) + a2
			es = base.I32_rotl(I+a2+(er&(eq^a0)^a0)+w, f) + a1
			a3 = base.I32_rotl(eq, a)
			et = base.I32_rotl(A+a1+(es&(er^a3)^a3)+w, l) + a0
			a4 = base.I32_rotl(er, a)
			eu = base.I32_rotl(C+a0+(et&(es^a4)^a4)+w, f) + a3
			a5 = base.I32_rotl(eu, a)
			a6 = base.I32_rotl(es, a)
			ev = base.I32_rotl(a3+B+(eu&(a6^et)^a6)+w, j) + a4
			a7 = base.I32_rotl(et, a)
			ew = base.I32_rotl(a4+y+(ev&(eu^a7)^a7)+w, i) + a6
			ex = base.I32_rotl(N+a6+(ew&(ev^a5)^a5)+w, e) + a7
			ey = base.I32_rotl(ew, a)
			ez = base.I32_rotl(ev, a)
			eA = base.I32_rotl(a7+L+(ew^ez^ex), e) + a5
			eB = base.I32_rotl(a5+K+(ex^ey^eA), j) + ez
			eC = base.I32_rotl(eB, a)
			eD = base.I32_rotl(ex, a)
			eE = base.I32_rotl(ez+y+(eA^eD^eB), f) + ey
			eF = base.I32_rotl(eA, a)
			eG = eD + base.I32_rotl(ey+H+(eB^eF^eE), l)
			eH = base.I32_rotl(F+eD+(eE^eC^eG), f) + eF
			eI = base.I32_rotl(eG, a)
			eJ = base.I32_rotl(eE, a)
			eK = base.I32_rotl(eF+z+(eG^eJ^eH), j) + eC
			eL = base.I32_rotl(D+eC+(eH^eI^eK), h) + eJ
			eM = base.I32_rotl(eL, a)
			eN = base.I32_rotl(eH, a)
			eO = base.I32_rotl(eJ+B+(eN^eK^eL), o) + eI
			eP = base.I32_rotl(eK, a)
			eQ = base.I32_rotl(eI+E+(eL^eP^eO), e) + eN
			eR = base.I32_rotl(eN+I+(eO^eM^eQ), n) + eP
			eS = base.I32_rotl(eQ, a)
			eT = base.I32_rotl(eO, a)
			eU = base.I32_rotl(eP+A+(eQ^eT^eR), o) + eM
			eV = base.I32_rotl(N+eM+(eR^eS^eU), j) + eT
			eW = base.I32_rotl(eV, a)
			e6 = e5 + O + eW
			*(*int32)(unsafe.Add(c, uint32(l0)+8)) = e6
			eX = base.I32_rotl(eR, a)
			eY = base.I32_rotl(eT+G+(eU^eX^eV), i) + eS
			e7 = base.I32_rotl(eY, a)
			eZ = base.I32_rotl(cY, a)
			e0 = base.I32_rotl(cZ+E+(c2^(c0|(eZ^b)))-s, e) + c1
			e8 = e7 + (T + base.I32_rotl(e0, a))
			*(*int32)(unsafe.Add(c, uint32(l0)+4)) = e8
			e1 = base.I32_rotl(c0, a)
			e9 = base.I32_rotl(c1+K+(e0^(c2|(e1^b)))-s, j) + eZ
			e2 = base.I32_rotl(eU, a)
			e3 = base.I32_rotl(eS+J+(eV^e2^eY), n) + eX
			fa = P + e9 + base.I32_rotl(e3, a)
			*(*int32)(unsafe.Add(c, uint32(l0))) = fa
			fb = base.I32_rotl(eX+C+(eY^eW^e3), g) + e2
			fc = fb + (e1 + V + base.I32_rotl(eZ+A+(e9^(e0|(e5^b)))-s, o))
			*(*int32)(unsafe.Add(c, uint32(l0)+16)) = fc
			fd = e1 + Q + eW + base.I32_rotl(e2+x+(e7^e3^fb), g)
			*(*int32)(unsafe.Add(c, uint32(l0)+12)) = fd
			fe = e4 - 1
			if fe != 0 {
				d = d - -64
				e4 = fe
				O = fd
				P = e8
				T = e6
				Q = fc
				V = fa
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = U
	return
}
func Fn12123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, oz, bR, cj, cU, hJ, hK, oA, oB, oC, oD, oE, hL, oF, oG, hM int32
	var oH, hN, oI, fh, fi, fj, cV, fk, hO, hP, hQ, ck, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, fl, h0, fm, h1, cu, fn, dE, bS, h2, h3, h4 int32
	var h5, dF, h6, h7, h8, h9, fo, fp, ia, ib, fq, ic, oJ, oK, oL, oM int32
	var id, fr, ie, dG, bC, ig, ih, fs, cW, ac, n, B, G, i, H, I int32
	var J, K, L, cX, C, e, k, cv, j, c, ft, h, ii, bh, o, l int32
	var ah, r, be, s, ai, D, dH, bf, w, q, N, O, x, u, dI, y int32
	var aj, p, U, z, V, E, v, F, ad, ae, P, Q, af, W, X, R int32
	var S, Y, bB, bv, oN, oO, ij, ik, dJ, il, im, g, d, Z, bi, in int32
	var io, ip, T, f, iq, ir, bj, oP, is, it, iu, oQ, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, bl, dK, iF, fu, iG, iH, oR, oS, fv, oT int32
	var oU, iI, iJ, dL, iK, fw, iL, fx, dM, fy, oV, dN, dO, dP, oW, oX int32
	var oY, iM, oZ, o0, o1, iN, o2, iO, o3, dQ, b8, cw, iP, o4, o5, o6 int32
	var o7, iQ, iR, o8, iS, iT, iU, iV, o9, pa, pb, pc, pd, iW, fz, iX int32
	var iY, dR, cx, fA, dS, pe, iZ, i0, fB, i1, fC, i2, fD, dT, fE, pf int32
	var dU, dV, dW, pg, ph, pi, cy, i3, i4, i5, dX, i6, i7, i8, pj, i9 int32
	var cl, dY, b9, pk, dZ, cz, pl, pm, pn, fF, fG, fH, ja, jb, jc, fI int32
	var jd, po, je, fJ, pp, pq, pr, jf, jg, ps, pt, fK, jh, d0, fL, cY int32
	var pu, ji, jj, pv, pw, fM, px, jk, fN, py, cZ, cA, pz, pA, pB, pC int32
	var pD, pE, d1, d2, pF, jl, pG, pH, d3, jm, pI, pJ, pK, jn, jo, pL int32
	var pM, jp, pN, pO, jq, d4, pP, jr, pQ, pR, pS, js, c0, pT, pU, pV int32
	var pW, fO, pX, pY, jt, pZ, ju, jv, p0, p1, jw, p2, p3, p4, p5, p6 int32
	var p7, jx, p8, p9, jy, qa, qb, jz, qc, qd, jA, qe, qf, fP, c1, qg int32
	var d5, cB, qh, fQ, fR, cC, d6, c2, qi, qj, qk, fS, fT, fU, jB, jC int32
	var jD, fV, jE, cm, jF, ql, jG, jH, qm, d7, d8, d9, qn, c3, cD, qo int32
	var qp, qq, qr, qs, qt, ea, eb, qu, jI, qv, qw, ec, jJ, qx, qy, qz int32
	var jK, jL, qA, qB, jM, jN, qC, jO, qD, qE, qF, qG, qH, jP, jQ, qI int32
	var qJ, qK, jR, qL, qM, qN, qO, qP, qQ, fW, qR, qS, qT, jS, qU, qV int32
	var qW, fX, qX, qY, qZ, q0, q1, q2, fY, q3, fZ, q4, jT, f0, jU, q5 int32
	var ed, ee, c4, f1, ef, jV, jW, q6, jX, jY, jZ, j0, j1, j2, q7, q8 int32
	var q9, t, A, f2, f3, aa, ag, j3, j4, cE, bD, f4, ra, bH, f5, j5 int32
	var f6, j6, j7, rb, j8, j9, rc, rd, re, rf, f7, rg, f8, ka, kb, cF int32
	var f9, ga, gb, eg, gc, rh, ri, kc, kd, gd, ge, gf, ke, kf, gg, gh int32
	var bI, gi, gj, rj, rk, gk, kg, rl, bT, b0, gl, bd, ca, c5, bU, gm int32
	var rm, rn, ro, rp, bV, kh, cb, gn, ki, rq, rr, kj, kk, rs, rt, gp int32
	var gq, gr, kl, eh, gs, ru, km, kn, ko, kp, kq, ei, ej, ek, el, c6 int32
	var em, gt, en, kr, gu, gv, c7, ks, rv, b1, c8, eo, rw, kt, gw, rx int32
	var ku, gx, kv, kw, kx, ry, cn, ky, kz, rz, kA, rA, kB, kC, kD, kE int32
	var kF, rB, kG, rC, gy, kH, rD, rE, kI, kJ, kK, kL, rF, kM, kN, gz int32
	var ep, kO, kP, kQ, rG, kR, kS, rH, kT, kU, rI, kV, kW, eq, rJ, c9 int32
	var rK, co, er, kX, kY, kZ, rL, rM, gA, rN, rO, k0, k1, k2, gB, gC int32
	var rP, k3, k4, k5, gD, es, et, k6, k7, k8, gE, k9, la, eu, ev, ew int32
	var ex, rQ, gF, da, rR, rS, gG, rT, gH, lb, lc, ld, le, lf, rU, lg int32
	var rV, lh, li, rW, rX, lj, rY, rZ, lk, ll, lm, ln, lo, lp, lq, lr int32
	var r0, ls, lt, lu, ey, lv, cp, db, gI, gJ, ez, r1, r2, gK, lw, lx int32
	var r3, ly, lz, gL, lA, lB, lC, lD, lE, lF, dc, bJ, dd, gM, de, df int32
	var lG, eA, r4, r5, lH, bE, gN, lI, r6, dg, r7, r8, r9, gO, cG, lJ int32
	var lK, lL, lM, lN, gP, lO, sa, sb, sc, gQ, sd, se, lP, gR, gS, lQ int32
	var lR, gT, lS, dh, sf, gU, lT, lU, sg, lV, lW, lX, lY, sh, si, bF int32
	var cH, cI, cc, b2, b3, cd, lZ, ma, sj, sk, sl, sm, sn, mb, so, sp int32
	var sq, sr, gV, bW, ss, gW, st, su, sv, bt, bK, bL, bM, bN, bO, bP int32
	var eB, ce, eC, eD, eE, eF, b4, cJ, mc, md, sw, me, sx, mf, sy, di int32
	var mg, sz, sA, sB, dj, b5, eG, mh, mi, sC, sD, eH, gX, sE, sF, sG int32
	var mj, mk, bm, bn, bo, bp, bq, br, gY, sH, ml, eI, eJ, mm, mn, mo int32
	var mp, eK, sI, mq, cK, cL, gZ, g0, g1, g2, g3, mr, ms, mt, mu, mv int32
	var mw, mx, g4, g5, g6, g7, g8, cf, g9, ha, sJ, sK, sL, sM, cq, sN int32
	var sO, sP, dk, sQ, sR, my, eL, eM, sS, sT, mz, sU, sV, mA, cM, sW int32
	var sX, mB, cN, mC, sY, sZ, mD, s0, mE, mF, s1, mG, mH, dl, mI, mJ int32
	var mK, mL, s2, mM, s3, mN, mO, mP, s4, mQ, mR, s5, mS, mT, s6, mU int32
	var s7, hb, s8, s9, hc, mV, mW, cO, dm, cP, cg, mX, hd, mY, he, eN int32
	var hf, ta, eO, eP, eQ, tb, tc, td, bG, eR, ch, mZ, eS, m0, m1, m2 int32
	var m3, m4, m5, cr, b6, bX, hg, bu, bs, bk, bQ, bY, hh, m6, hi, m7 int32
	var dn, m8, m9, na, nb, nc, nd, te, ne, nf, hj, tf, eT, hk, ng, nh int32
	var do, ni, tg, th, ti, dp, nj, tj, tk, tl, nk, tm, tn, to, tp, dq int32
	var nl, tq, tr, ts, dr, nm, tt, tu, tv, b7, nn, ds, no, tw, tx, ty int32
	var dt, np, tz, tA, tB, du, nq, tC, tD, tE, dv, nr, tF, tG, tH, dw int32
	var ns, tI, tJ, tK, dx, nt, tL, tM, tN, eU, hl, nu, nv, nw, eV, tO int32
	var nx, tP, tQ, ny, nz, tR, nA, tS, nB, hm, nC, nD, nE, nF, hn, eW int32
	var nG, tT, eX, ho, nH, nI, nJ, eY, tU, nK, tV, tW, nL, nM, tX, nN int32
	var tY, nO, hp, nP, nQ, nR, nS, hq, eZ, nT, tZ, nU, nV, nW, hr, t0 int32
	var nX, t1, ci, cs, t2, t3, nY, t4, e0, nZ, t5, t6, t7, n0, hs, n1 int32
	var n2, n3, t8, t9, ua, n4, e1, e2, n5, ub, uc, n6, n7, ht, n8, hu int32
	var e3, hv, ud, e4, e5, e6, ue, uf, ug, uh, hw, n9, hx, oa, hy, e7 int32
	var hz, ui, e8, e9, fa, uj, uk, ul, um, fb, un, ob, hA, uo, up, oc int32
	var od, fc, oe, uq, ur, us, hB, of, og, ut, oh, oi, oj, bw, bx, by int32
	var bz, bA, fd, uu, ok, cQ, ol, om, hC, uv, hD, on, hE, oo, uw, ux int32
	var uy, uz, dy, dz, dA, dB, dC, dD, op, oq, hF, hG, hH, cR, cS, cT int32
	var ct, or, os, hI, ot, ou, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, ab, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, uA, ov int32
	var bg, fe, ff int32
	var ow, ox, oy, fg, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM int64
	_, _, _, _, _, _, _ = s2, tQ, tS, tT, tW, tY, tZ
	bZ = 0
	oz = m.G0
	bR = oz - 144
	m.G0 = bR
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	cU = *(*int32)(unsafe.Add(a, uint32(l3)))
	hJ = *(*int32)(unsafe.Add(a, uint32(l12)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	if hK == bZ {
		goto K
	}
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+92)))
	oB = *(*int32)(unsafe.Add(a, uint32(hJ)+16))
	m.StepsLeft = b - 1
	oC = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, oA, oB)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto L
	}
	if oC == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 133
	bg = bR
b:
	fe = 0
	ff = bg
r:
	m.G0 = ff + 144
	m.StepsLeft = b
	return fe
K:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = l10
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = cj
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	switch oE - 129 {
	case 0, 1, 3:
		goto aL
	default:
		fh = l11
		fi = bZ
		fj = cU
		cV = bZ
		fk = bZ
	case 8:
		goto aM
	}
M:
	hO = 0
	*(*uint16)(unsafe.Add(a, uint32(cj)+1)) = uint16(hO)
	if l13 != 0 {
		goto aN
	}
	hP = hO
aO:
	hQ = -1
	ck = l0
	hR = l1
	hS = l2
	hT = l3
	hU = l4
	hV = l5
	hW = l6
	hX = l7
	hY = l8
	hZ = l9
	fl = l5 + 6
	h0 = fh
	fm = l12
	h1 = l13
	cu = fi
	fn = fj
	dE = bR
	bS = l5 + cj + 3
	h2 = cj
	h3 = cj
	h4 = hQ
	h5 = hQ
	dF = cV
	h6 = bZ
	h7 = 1
	h8 = bZ
	h9 = base.B2i32(l13 == 0)
	fo = fk
	fp = int32(uint32(cV) >> 8)
	ia = hP
	ib = l12 + 44
	fq = base.B2i32(cV == 65535)
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(cu != 0)&fo != 0 {
		goto aQ
	}
	ie = fl
	dG = bS
aR:
	*(*int32)(unsafe.Add(a, uint32(dE)+140)) = fn
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(dE)+136)) = bC
	ig = 1
	ih = int32(uint32(ck)>>18) & ig
	fs = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cW = -1
	ac = ck
	n = hR
	B = hS
	G = hT
	i = hU
	H = hV
	I = hW
	J = hX
	K = hY
	L = hZ
	cX = ie
	C = h0
	e = fm
	k = h1
	cv = dG
	j = fn
	c = dE
	ft = bC
	h = cW
	ii = bC
	bh = cW
	o = bC
	l = ck
	ah = bC
	r = cW
	be = cW
	s = bC
	ai = bC
	D = dG
	dH = cW
	bf = bC
	w = h2
	q = ck & 524288
	N = int32(uint32(ck)>>3) & ig
	O = h3
	x = h4
	u = h5
	dI = dG
	y = fs
	aj = bC
	p = bC
	U = dF
	z = h6
	V = h7
	E = ck & 655360
	v = h8
	F = h9
	ad = ih
	ae = base.B2i32(ih == bC)
	P = fs - -64
	Q = fs + 160
	af = bC
	W = fo
	X = fp
	R = ia
	S = ib
	Y = fq
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = bB & -65536
	if k == 0 {
		g = cX
		d = cv
		Z = dI
		goto s
	}
	oN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ij = oN + oO
	if uint32(ij-100) < uint32(cv) {
		goto aT
	}
	if uint32(cv) < uint32(dI) {
		goto aU
	}
	dJ = cv
aV:
	if base.B2i32(uint32(bB) < 2150891520)|base.B2i32(2151612417 <= uint32(bv)) == 0 {
		goto aW
	}
	il = dJ - D
	if uint32(2147483627-cX) < uint32(il) {
		goto aX
	}
	im = cX + il
	if uint32(im) < 65537 {
		g = im
		d = D
		Z = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
L:
	m.StepsLeft = b
	return 0
aM:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+3)))
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+94)))
	*(*uint16)(unsafe.Add(a, uint32(bR)+26)) = uint16(oH)
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = l11
	hN = 8
	oI = hM<<(uint(hN)%32) | int32(uint32(hM)>>(uint(hN)%32))
	*(*uint16)(unsafe.Add(a, uint32(bR)+24)) = uint16(oI)
	fh = bR + 20
	fi = bZ
	fj = cU
	cV = bZ
	fk = bZ
	goto M
aL:
	hL = 4
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(cU-hL))))
	oG = *(*int32)(unsafe.Add(a, uint32(cU)))
	fh = l11
	fi = oF
	fj = cU + hL
	cV = oG
	fk = 1
	goto M
aN:
	hP = bR + 136
	goto aO
aQ:
	ic = 0
	if base.B2i32(fq == ic)&base.B2i32(cu != dF) == ic {
		goto aY
	}
	*(*uint8)(unsafe.Add(a, uint32(bS)+2)) = uint8(dF)
	*(*uint8)(unsafe.Add(a, uint32(bS)+1)) = uint8(fp)
	oL = 126
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(oL)
	oM = int32(uint32(cu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bS)+3)) = uint8(oM)
	id = 4
	fr = 5
aZ:
	*(*uint8)(unsafe.Add(a, uint32(id+bS))) = uint8(cu)
	ie = fl + fr
	dG = fr + bS
	goto aR
aY:
	oJ = 125
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(oJ)
	oK = int32(uint32(cu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bS)+1)) = uint8(oK)
	id = 2
	fr = 3
	goto aZ
s:
	bi = bB & 65535
	if af != 0 {
		goto a0
	}
	in = 1
a1:
	if ft != 0 {
		goto a2
	}
	io = dH
a3:
	ip = base.B2i32(uint32(bB) < 2150891520) | base.B2i32(2151612416 < uint32(bv))
	if ip != 0 {
		goto a4
	}
	T = dH
a5:
	if ip != 0 {
		goto a6
	}
	f = ii
a7:
	iq = 65536
	ir = 139
	bj = 0
	switch int32(uint32(bB)>>16) - 32768 {
	case 0, 1, 25:
		goto a8
	case 2:
		goto a9
	case 3:
		goto ba
	case 4, 33:
		goto bb
	case 5:
		goto bc
	case 6:
		goto bd
	case 7:
		goto be
	case 8:
		goto bf
	case 9:
		goto bg
	case 10, 14:
		goto bh
	case 11, 12:
		goto bi
	default:
	case 15:
		g4 = F
		g5 = bj
		g6 = ir
		g7 = bj
		g8 = bj
		cf = ai
		g9 = bj
		ha = 1
		goto t
	case 16:
		goto bj
	case 17, 19, 20:
		goto bk
	case 18:
		goto bl
	case 21:
		goto bm
	case 22:
		goto bn
	case 23:
		goto bo
	case 24:
		goto bp
	case 26:
		goto bq
	case 27:
		goto br
	case 32:
		goto bs
	case 34:
		goto bt
	case 35:
		goto bu
	case 36:
		goto bv
	case 37:
		goto bw
	case 38:
		goto bx
	case 39:
		goto by
	case 40:
		goto bz
	case 41, 45:
		goto u
	case 42:
		goto bA
	case 43, 44:
		goto N
	case 46, 48:
		goto bB
	case 47, 49:
		goto bC
	case 50:
		goto bD
	case 51:
		goto bE
	case 52, 53, 54:
		t = iq
		A = bj
		goto j
	case 55, 56, 57:
		goto bF
	case 58, 59, 60:
		goto bG
	case 61, 62, 63:
		goto bH
	}
	if 0 <= bB {
		co = bB
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 189
	bg = c
	goto b
aT:
	if uint32(cv) < uint32(ij) {
		goto bI
	}
	ik = 152
bJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = ik
	bg = c
	goto b
bI:
	ik = 186
	goto bJ
aU:
	dJ = dI
	goto aV
aW:
	g = cX
	d = dJ
	Z = dJ
	goto s
aX:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
a0:
	in = dH
	goto a1
a2:
	io = in
	goto a3
a4:
	T = io
	goto a5
a6:
	f = d
	goto a7
a:
	uA = *(*int32)(unsafe.Add(a, uint32(ab)+140))
	ov = uA + 4
	*(*int32)(unsafe.Add(a, uint32(ab)+140)) = ov
	ac = ak
	n = al
	B = am
	G = an
	i = ao
	H = ap
	I = aq
	J = ar
	K = as
	L = at
	cX = au
	C = av
	e = aw
	k = ax
	cv = ay
	j = ov
	c = ab
	ft = az
	h = aA
	ii = aB
	bh = aC
	o = aD
	l = aE
	ah = aF
	r = aG
	be = aH
	s = aI
	ai = aJ
	D = aK
	dH = aL
	bf = aM
	w = aN
	q = aO
	N = aP
	O = aQ
	x = aR
	u = aS
	dI = aT
	y = aU
	aj = aV
	p = aW
	U = aX
	z = aY
	V = aZ
	E = a0
	v = a1
	F = a2
	ad = a3
	ae = a4
	P = a5
	Q = a6
	af = a7
	W = a8
	X = a9
	R = ba
	S = bb
	Y = bc
	goto aS
O:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = or
	ab = c
	az = os
	aA = hI
	aB = f
	aC = hI
	aD = o
	aE = l
	aF = o
	aG = r
	aH = be
	aI = s
	aJ = ot
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = ou
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
g:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = cR
	av = C
	aw = e
	ax = k
	ay = cS
	ab = c
	az = cT
	aA = ct
	aB = f
	aC = ct
	aD = o
	aE = l
	aF = o
	aG = r
	aH = r
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
w:
	cR = hF
	cS = hG
	cT = 1
	ct = hH
	goto g
P:
	if cP&8 != 0 {
		goto bK
	}
	ol = 29
bL:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ol)
	om = d + 1
	if cQ != 0 {
		goto bM
	}
bN:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	switch hC - 10 {
	case 0, 3:
		goto bO
	default:
	}
bP:
	hD = cQ + om
	on = base.B2i32(cg == 0) | base.B2i32(cQ == 1)
	if h == -1 {
		goto bQ
	}
	if on == 0 {
		goto bR
	}
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(hD-1))))
	uz = *(*int32)(unsafe.Add(a, uint32(e)+160))
	dy = uy
	dz = h
	dA = h
	dB = o
	dC = o
	dD = uz | cg
k:
	if dm != 0 {
		goto bS
	}
	op = 0
bT:
	if dm != 0 {
		goto bU
	}
	oq = cP & -9
bV:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = hD
	ab = c
	az = 1
	aA = dz
	aB = f
	aC = dA
	aD = dB
	aE = oq
	aF = dC
	aG = dD
	aH = r
	aI = dy
	aJ = ai
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = op
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bW:
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(cO)
	cQ = 1
	goto P
i:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fg
	bG = d + 4
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bG
	eR = 0
	ch = l & -9
	mZ = l & 131072
	eS = g
	m0 = eR
	m1 = j
	m2 = eR
	m3 = iE
	m4 = eR
	m5 = bj
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = m0
	b6 = m1
	bX = bG
	hg = m2
	bu = m3
	bs = m4
	bk = m5
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = b6 + 4
	bY = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if bY != -2146631680 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bQ
	n0 = -2
	if uint32(n0) <= uint32(h) {
		goto b0
	}
	hs = h
b1:
	if bu != 0 {
		goto b2
	}
	n1 = 1
b3:
	n2 = 0
	if base.B2i32(hg == 0)|base.B2i32(n1 == n2) == n2 {
		goto b4
	}
	if bu == base.B2i32(bv == -2146566144) {
		goto b5
	}
	n4 = 111
b6:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n4)
	if k == 0 {
		goto b7
	}
b8:
	cR = eS
	cS = d + 33
	cT = 1
	ct = hs
	goto g
l:
	if q == 0 {
		goto bW
	}
	mX = c + 68
	hd = 0
	mY = *(*int32)(unsafe.Add(a, _consts[32]))
	if hd < mY {
		goto b9
	}
	he = hd
ca:
	eN = hd
	hf = 10893744
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN != he {
		goto cc
	}
	eO = he
cd:
	eP = cO
	eQ = eO
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < eQ {
		goto cf
	}
	tc = *(*int32)(unsafe.Add(a, uint32(eO<<2)+uint32(_consts[33])))
	td = tc | eP
	*(*uint8)(unsafe.Add(a, uint32(mX))) = uint8(td)
	cQ = eO + 1
	goto P
Q:
	if base.B2i32(bl == hc)|base.B2i32(dK != hc) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 12
	mV = l & 8
	if mV != 0 {
		goto cg
	}
	mW = 1
ch:
	cO = bl
	dm = int32(uint32(mV) >> 3)
	cP = l | 8
	cg = mW
	goto l
R:
	s8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s8+bl))))
	hc = s9
	goto Q
x:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = hb
	bg = c
	goto b
t:
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sK = sJ + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sK)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	sL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sL + 4
	sM = *(*int32)(unsafe.Add(a, uint32(e)+160))
	m.StepsLeft = b - 1
	cq = Fn12123(m, l, n, c+132, c+140, i, g5, c+84, c+76, c+88, c+80, c+12, C, e, R)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto L
	}
	if cq == 0 {
		bg = c
		goto b
	}
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sP = sO - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sP)
	dk = g8 & base.B2i32(0 < cq)
	if g7 != 0 {
		goto ci
	}
	if g4 == 0 {
		cM = dk
		goto y
	}
	my = 1
	eL = d
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = my - 1
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+2)))
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+1)))
	mz = sS + (eL + sT<<8)
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	if sU != 121 {
		my = eM
		eL = mz
		goto cj
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if sV == 168 {
		goto ck
	}
	if 2 <= uint32(0-eM) {
		goto cl
	}
	if eM == 0 {
		goto cm
	}
	cM = base.B2i32(0 < cq)
y:
	if k == 0 {
		goto cn
	}
	mT = cM
co:
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	mU = s6 - 6
	if uint32(2147483627-g) < uint32(mU) {
		goto cp
	}
	s7 = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(s7)
	*(*int32)(unsafe.Add(a, uint32(d)+1)) = 7930624
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g + mU
	av = C
	aw = e
	ax = k
	ay = d + 6
	ab = c
	az = mT
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = cf
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
S:
	g4 = mr
	g5 = ms
	g6 = mt
	g7 = mu
	g8 = mv
	cf = mw
	g9 = bj
	ha = mx
	goto t
z:
	mr = g3
	ms = gZ
	mt = g0
	mu = bj
	mv = g1
	mw = g2
	mx = 1
	goto S
h:
	gZ = cK
	g0 = ir
	g1 = bj
	g2 = cL
	g3 = F
	goto z
T:
	cK = 1
	cL = mq
	goto h
m:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(eK)
	sI = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sI + 12
	mq = ai
	goto T
U:
	eK = 149
	goto m
V:
	mp = 0
	g4 = mp
	g5 = bj
	g6 = mn
	g7 = mo
	g8 = bj
	cf = ai
	g9 = 1
	ha = mp
	goto t
n:
	mm = 0
	mr = mm
	ms = bj
	mt = eI
	mu = eJ
	mv = bj
	mw = ai
	mx = mm
	goto S
c:
	gY = 0
	sH = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if t == A {
		goto cq
	}
	ml = 2
cr:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = sH | ml
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = bm
	av = C
	aw = e
	ax = k
	ay = bn
	ab = c
	az = base.B2i32(ft != gY) & base.B2i32(A != gY)
	aA = f2
	aB = bo
	aC = bh
	aD = f3
	aE = l
	aF = ah
	aG = bp
	aH = be
	aI = bq
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = br
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
W:
	bm = g
	bn = f
	bo = f
	bp = mj
	bq = mk
	br = p
	goto c
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	mc = cJ - 29
	if int32(1)<<(uint(mc)%32)&33558543 != 0 {
		goto cs
	}
	md = 0
ct:
	if md != 0 {
		goto Y
	}
	switch cJ - 110 {
	case 0, 1:
		goto cu
	case 2:
		goto cv
	default:
	}
	if base.B2i32(cJ == 67)|base.B2i32(cJ == 80) != 0 {
		goto Y
	}
	if cJ != 93 {
		b5 = b4
		goto A
	}
	sw = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	me = 2
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+3)))
	if uint32((sx-15)&255) < uint32(me) {
		goto cw
	}
	mf = 0
cx:
	dj = sw + (b4 + mf)
B:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dj
	b5 = dj
A:
	eG = ce - b5
	if eG <= 0 {
		bm = eB
		bn = ce
		bo = eC
		bp = eD
		bq = eE
		br = eF
		goto c
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if 117 < uint32(mh) {
		goto Z
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[35]))))
	if mi == 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(mi)
	bm = eB
	bn = ce
	bo = eC
	bp = eD
	bq = eE
	br = eF
	goto c
e:
	if f4 != 0 {
		bm = bK
		bn = bL
		bo = bM
		bp = bN
		bq = bO
		br = bP
		goto c
	}
	eB = bK
	ce = bL
	eC = bM
	eD = bN
	eE = bO
	eF = bP
	goto X
aa:
	if 4 <= uint32(bH-29) {
		goto cy
	}
	lP = 1
	if base.B2i32(t == lP)&base.B2i32(A == lP) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	gR = -1
	gS = *(*int32)(unsafe.Add(a, uint32(bH<<2)+uint32(_consts[36])))
	lQ = 0
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	gT = base.I32_extend8_s(lR)
	if base.B2i32(q == lQ)|base.B2i32(-65 < gT) == lQ {
		goto cz
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(gT)
	lT = 255
	lU = 1
	if base.B2i32(uint32(A) < 2)|base.B2i32(30 < uint32(bH)) != 0 {
		bF = lU
		cH = lT
		cI = gS
		cc = gR
		b2 = aa
		b3 = ag
		goto o
	}
	sg = *(*int32)(unsafe.Add(a, uint32(e)+160))
	bF = lU
	cH = lT
	cI = gS
	cc = gR
	b2 = sg | base.B2i32(bH == 30)
	b3 = lR
o:
	if t == 0 {
		mj = b2
		mk = b3
		goto W
	}
	cd = cI + bD
	if A == 0 {
		goto cA
	}
	if A == 1 {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(A)
	sq = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sq)
	sr = cI + 41
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sr)
	gV = f + 3
	if t == A {
		bt = gV
		goto f
	}
	if bF != 0 {
		goto cC
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bH)
	if cc < 0 {
		bW = f + 4
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cc)
	bW = f + 6
ab:
	if t == 65536 {
		goto cD
	}
	gW = t - A
	if gW == 1 {
		goto cE
	}
	*(*uint8)(unsafe.Add(a, uint32(bW)+2)) = uint8(gW)
	su = int32(uint32(gW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bW)+1)) = uint8(su)
	sv = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(sv)
	bt = bW + 3
f:
	if bF != 0 {
		goto cF
	}
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bH)
	if cc < 0 {
		goto cG
	}
	*(*uint8)(unsafe.Add(a, uint32(bt)+2)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(bt)+1)) = uint8(cc)
	bK = g
	bL = bt + 3
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
ac:
	lG = 1
	eA = bJ - 3
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-lG))))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-2))))
	lH = r4 | r5<<8
	bE = eA - lH
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if cE^lG|base.B2i32(gN != 133) == 0 {
		goto cH
	}
	if 1 < uint32((gN+123)&255) {
		dg = gN
		goto ad
	}
	r6 = bD + 122
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(r6)
	bK = dc
	bL = bJ
	bM = dd
	bN = de
	bO = df
	bP = bU
	goto e
ae:
	dc = lA
	bJ = lB
	dd = lC
	gM = lD
	de = lE
	df = lF
	goto ac
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
ag:
	cp = ey
	db = lv
	gI = ey + 1
	gJ = ey ^ -1
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db != 0 {
		goto cJ
	}
	bK = lu
	bL = cp
	bM = en
	bN = gu
	bO = gv
	bP = bU
	goto e
cK:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	oy = base.I64_extend_i32_s(r0+7) * base.I64_extend_i32_s(c7)
	if oy <= 4294967295 {
		goto cL
	}
	ls = 1
cM:
	if ls != 0 {
		goto af
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483633-c6) < uint32(lt) {
		goto af
	}
	lu = c6 + lt - 6
	ey = em
	lv = gt
	goto ag
ah:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 3
	ab = c
	az = 0
	aA = kE
	aB = f
	aC = kF
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ky
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
a8:
	gB = 0
	if T == gB {
		fe = gB
		ff = c
		goto r
	}
	if T < 0 {
		goto cN
	}
	gC = V
cO:
	if k == 0 {
		goto cP
	}
	lb = *(*int32)(unsafe.Add(a, uint32(j)))
	if lb&-65536 == -2147418112 {
		goto cQ
	}
	lc = u
	ld = x
	le = z
	lf = v
cR:
	rU = 121
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rU)
	lg = d - O
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(lg)
	rV = int32(uint32(lg) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rV)
	*(*int32)(unsafe.Add(a, uint32(B))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(I))) = lf
	*(*int32)(unsafe.Add(a, uint32(J))) = lc
	*(*int32)(unsafe.Add(a, uint32(K))) = le
	*(*int32)(unsafe.Add(a, uint32(L))) = ld
	if k == 0 {
		goto cS
	}
	lh = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(2147483627-lh) < uint32(g) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = lh + g
cS:
	fe = gC
	ff = c
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
v:
	er = 1
	kX = 0
	if base.B2i32(E == kX)|base.B2i32(l&8 == kX) != 0 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	kY = base.I32_div_s(co, int32(128))
	kZ = 1
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<(uint(kZ)%32))+uint32(_consts[37]))))
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(rL<<8+10938032+(co-kY<<7)<<(uint(kZ)%32)))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(rM*12)+uint32(_consts[38]))))
	if gA == 0 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	if n&128 != 0 {
		goto cU
	}
cV:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gA)
	rO = 2576
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(rO)
	if h == -1 {
		goto cW
	}
	k0 = bh
cX:
	k1 = -2
	if uint32(k1) <= uint32(h) {
		goto cY
	}
	k2 = h
cZ:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 3
	ab = c
	az = er
	aA = k2
	aB = f
	aC = k0
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	rK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = rK
	goto v
bp:
	kM = -2
	if uint32(kM) <= uint32(h) {
		goto c0
	}
	kN = h
c1:
	gz = base.B2i32(uint32(bi-6) < 17)
	if uint32(bi-6) < 17 {
		goto c2
	}
	ep = h
c3:
	if uint32(bi-15) <= 1 {
		goto c4
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	kT = 0
	if n&64|(base.B2i32(rH == kT)|base.B2i32(bi != 3)) == kT {
		goto c5
	}
	kU = bB & 65535
	switch kU - 1 {
	case 0:
		eq = bi
		goto C
	case 1, 2:
		c9 = bi
		goto p
	case 3, 4:
		goto c6
	default:
	}
	if kU != 14 {
		c9 = bi
		goto p
	}
	rI = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = rI | 4194304
	if q != 0 {
		goto c7
	}
	kV = 13
c8:
	c9 = kV
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c9)
	cR = g
	cS = d + 1
	cT = gz
	ct = ep
	goto g
bf:
	kL = 8
	rF = bB<<(uint(kL)%32) | int32(uint32(bB&65280)>>(uint(kL)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(rF)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = bi
	gZ = 2
	g0 = 137
	g1 = 1
	g2 = ai
	g3 = 0
	goto z
aj:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gy)
	rD = 117
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rD)
	rE = int32(uint32(gy) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rE)
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = 1
	kI = -2
	if uint32(kI) <= uint32(h) {
		goto c9
	}
	kJ = h
da:
	kK = 0
	or = d + 3
	os = kK
	hI = kJ
	ot = kH
	ou = kK
	goto O
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(rC) {
		gy = bi
		kH = kG
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kG
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
ak:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cn)
	kz = 8
	rz = int32(uint32(cn) >> (uint(kz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rz)
	if l&kz != 0 {
		goto db
	}
	kA = 113
dc:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kA)
	rA = *(*int32)(unsafe.Add(a, uint32(e)+136))
	kB = 1
	if 32 <= uint32(cn) {
		goto dd
	}
	kC = kB << (uint(cn) % 32)
de:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = rA | kC
	kD = -2
	if uint32(kD) <= uint32(h) {
		goto df
	}
	kE = h
dg:
	if h == -1 {
		goto dh
	}
	kF = bh
di:
	rB = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cn) <= uint32(rB) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cn
	goto ah
ba:
	if uint32(bi) <= 9 {
		goto dj
	}
	kv = j + 4
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = kv
	kw = kv
dk:
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ry = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(ry) {
		cn = bi
		ky = kx
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kx
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
j:
	if A == 0 {
		goto dl
	}
	f2 = h
	f3 = o
	aa = r
	ag = s
dm:
	j3 = int32(uint32(bB+2144010240) >> 16)
	if 10 < uint32(j3) {
		goto al
	}
	j4 = int32(1) << (uint(j3) % 32)
	if j4&585 != 0 {
		goto dn
	}
	if j4&1170 == 0 {
		goto al
	}
	cE = 0
	bD = ae
	f4 = 1
am:
	ra = base.B2i32(t == A)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	f5 = bH - 110
	if 29 < uint32(f5) {
		goto aa
	}
	j5 = int32(1) << (uint(f5) % 32)
	if j5&738066432 != 0 {
		goto do
	}
	if j5&127 == 0 {
		goto dp
	}
	if t == 0 {
		mj = aa
		mk = ag
		goto W
	}
	j7 = 1
	if base.B2i32(t == j7)&base.B2i32(A == j7) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if A|base.B2i32(t != 65536) == 0 {
		goto dq
	}
	j8 = 1
	j9 = d + j8
	if base.B2i32(A != j8)|base.B2i32(t != 65536) == 0 {
		goto dr
	}
	if base.B2i32(t != 1)|A == 0 {
		goto ds
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(A)
	re = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(re)
	rf = bD + 104
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rf)
	if t != 65536 {
		goto dt
	}
	f7 = 0
du:
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(f7)
	rg = int32(uint32(f7) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(rg)
	bK = g
	bL = d + 5
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
bG:
	t = 1
	A = bj
	goto j
bF:
	t = iq
	A = 1
	goto j
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	q8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = q8
	A = q9
	goto j
be:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto dv
	}
	qU = 119
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qU)
	qV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+4))
	fX = 8
	qX = int32(uint32(qW) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qX)
	qY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+8))
	q2 = int32(uint32(q1) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(q2)
	fY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q3 = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(q3)
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	q4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jT = fZ + q4
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	jU = fZ + 1
	q5 = int32(uint32(jU) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(q5)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(jU)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(f0)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fY + 16
	if f0 == 123 {
		goto dw
	}
	ed = f0
dx:
	ee = 0
	c4 = jT + 1
	f1 = jS
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = ee + d
	jV = f1 - 1
	if 2 <= uint32(jV) {
		goto dz
	}
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(j0)
	j1 = 11
	j2 = ee + j1
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(j2)
	q7 = int32(uint32(j2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(q7)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = ef + j1
	ab = c
	az = j0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = fZ
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bd:
	qI = 118
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qI)
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+4))
	jR = 8
	qL = int32(uint32(qK) >> (uint(jR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qL)
	qM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qN)
	qO = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+8))
	qQ = int32(uint32(qP) >> (uint(jR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qQ)
	fW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qR = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qR)
	qS = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(qS)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fW + 12
	qT = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + qT
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d5 = c1 + qg
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(e)+96))
	fQ = 0
	fR = fQ
	cC = qh
	d6 = fQ
	c2 = fQ
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(fR) < uint32(qi) {
		goto dB
	}
	if c2 == 0 {
		goto dC
	}
	if d6 == 0 {
		cn = c2
		ky = c1
		goto ak
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d9
	if k == d9 {
		goto dD
	}
dE:
	if l&8 != 0 {
		goto dF
	}
	jN = 115
dG:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jN)
	qC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jO = 8
	qD = int32(uint32(qC) >> (uint(jO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qD)
	qE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qE)
	qF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qG = int32(uint32(qF) >> (uint(jO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qG)
	qH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qH)
	jP = -2
	if uint32(jP) <= uint32(h) {
		goto dH
	}
	jQ = h
dI:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 5
	ab = c
	az = d9
	aA = jQ
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = c1
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
D:
	gZ = bj
	g0 = fP
	g1 = 1
	g2 = ai
	g3 = 0
	goto z
bq:
	fP = 135
	goto D
bt:
	fP = 134
	goto D
a9:
	fP = 133
	goto D
bz:
	jA = 1
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qf = qe + jA
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qf)
	eI = 132
	eJ = jA
	goto n
bx:
	jz = 1
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qd = qc + jz
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qd)
	eI = 130
	eJ = jz
	goto n
bw:
	jy = 1
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qb = qa + jy
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qb)
	eI = 129
	eJ = jy
	goto n
bv:
	p4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if p4 != -2145845248 {
		goto an
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 4294246398 < uint32(p5+2143354879) {
		goto an
	}
	p6 = 163
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p6)
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p7 + 4
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
by:
	jw = 1
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p3 = p2 + jw
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p3)
	mn = 131
	mo = jw
	goto V
bu:
	jv = 1
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p1 = p0 + jv
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p1)
	mn = 127
	mo = jv
	goto V
bm:
	fO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if pX != 0 {
		goto dJ
	}
	if fO != 10 {
		goto U
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if pZ == 44 {
		goto dK
	}
	ju = -107
dL:
	eK = ju
	goto m
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	js = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(pT) < uint32(c0) {
		goto dM
	}
	pU = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(pU) < uint32(c0) {
		goto dN
	}
dO:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(c0)
	pV = 145
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pV)
	pW = int32(uint32(c0) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pW)
	cK = 3
	cL = js - 2
	goto h
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	pR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pS = 168
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pS)
	mq = pR
	goto T
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dY = i9 + cl
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(e)+96))
	dZ = 0
	cz = pk
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pl) <= uint32(dZ) {
		goto ao
	}
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(cz+8))))
	if b9 != pm {
		goto ap
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cz)))
	fF = dY
	fG = pn
	fH = b9
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fH == 0 {
		goto dR
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if ja != jb {
		goto dS
	}
	fI = 1
	fF = fF + fI
	fG = fG + fI
	fH = fH - fI
	goto dQ
br:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i6 = 1
	i7 = int32(uint32(dX)>>18) & i6
	i8 = 0
	pj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = dX
	al = pj
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d
	ab = c
	az = i8
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = dX
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = int32(uint32(dX)>>3) & i6
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = i7
	a4 = base.B2i32(i7 == i8)
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
u:
	pd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(pd)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d + 1
	iW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = iW + 4
	fz = 0
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	if fz < iX {
		goto dT
	}
	iY = fz
dU:
	dR = g
	cx = d + 2
	fA = iY
	dS = fz
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fA == 0 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i0 + 4
	fB = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	if q != 0 {
		goto dX
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(fB)
	cy = 1
dY:
	if k != 0 {
		goto dZ
	}
	if cy != 0 {
		goto d0
	}
d1:
	i3 = dR
	i4 = cx + cy
	i5 = cy + dS
d2:
	dR = i3
	cx = i4
	fA = fA - 1
	dS = i5
	goto dV
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto u
bE:
	pc = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = pc | 4096
	goto u
bD:
	pa = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = pa | 4096
	pb = 159
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(pb)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
N:
	o9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o9)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto N
bA:
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = 1
	dQ = g
	b8 = d
	cw = C
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	if cw == 0 {
		goto aq
	}
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+6)))
	if uint32(o4) < uint32(iP) {
		goto aq
	}
	if k != 0 {
		goto d4
	}
	o5 = 166
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(o5)
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+1)) = uint8(o6)
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+2)) = uint8(o7)
	iQ = dQ
	iR = b8 + 3
d5:
	o8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	dQ = iQ
	b8 = iR
	cw = o8
	goto d3
bh:
	iE = 0
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bl < iE {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dK == -2146631680 {
		goto d6
	}
	if base.B2i32(bv != -2146828288)|base.B2i32(dK < 0) != 0 {
		goto i
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if oZ != -2146631680 {
		goto i
	}
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[37]))))
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(o0<<8+10938032+bl&127<<1))))
	iN = o1 * 12
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[38]))))
	if o2 != 0 {
		goto d7
	}
	if base.B2i32(E == 0)|base.B2i32(uint32(bl) < 128) != 0 {
		goto R
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[41])))
	hc = o3 + bl
	goto Q
bi:
	if bv == -2146697216 {
		goto d8
	}
	iA = -93
d9:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iA)
	iB = -2
	if uint32(iB) <= uint32(h) {
		goto ea
	}
	iC = h
eb:
	iD = 1
	or = d + iD
	os = iD
	hI = iC
	ot = ai
	ou = aj
	goto O
bo:
	if l&32 != 0 {
		goto ec
	}
	iw = 12
ed:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iw)
	ix = -2
	if uint32(ix) <= uint32(h) {
		goto ee
	}
	iy = h
ef:
	iz = 1
	cR = g
	cS = d + iz
	cT = iz
	ct = iy
	goto g
bn:
	if l&1024 != 0 {
		goto eg
	}
	iv = 25
eh:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iv)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bg:
	if l&1024 == 0 {
		oQ = 27
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oQ)
		ak = ac
		al = n
		am = B
		an = G
		ao = i
		ap = H
		aq = I
		ar = J
		as = K
		at = L
		au = g
		av = C
		aw = e
		ax = k
		ay = d + 1
		ab = c
		az = 0
		aA = h
		aB = f
		aC = bh
		aD = o
		aE = l
		aF = ah
		aG = r
		aH = be
		aI = s
		aJ = ai
		aK = D
		aL = T
		aM = bf
		aN = w
		aO = q
		aP = N
		aQ = O
		aR = x
		aS = u
		aT = Z
		aU = y
		aV = aj
		aW = p
		aX = U
		aY = z
		aZ = V
		a0 = E
		a1 = v
		a2 = F
		a3 = ad
		a4 = ae
		a5 = P
		a6 = Q
		a7 = af
		a8 = W
		a9 = X
		ba = R
		bb = S
		bc = Y
		goto a
	}
	oP = 28
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oP)
	if h == -1 {
		goto ei
	}
	is = bh
ej:
	it = -2
	if uint32(it) <= uint32(h) {
		goto ek
	}
	iu = h
el:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = iu
	aB = f
	aC = is
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
ei:
	is = -2
	goto ej
ek:
	iu = it
	goto el
eg:
	iv = 26
	goto eh
ec:
	iw = 13
	goto ed
ee:
	iy = ix
	goto ef
d8:
	iA = 13
	goto d9
ea:
	iC = iB
	goto eb
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	if bv == -2146828288 {
		co = bl
		goto v
	}
	iF = -2
	if uint32(iF) <= uint32(h) {
		goto em
	}
	fu = h
en:
	iG = 0
	iH = l & 8
	if base.B2i32(E == iG)|base.B2i32(iH == iG) != 0 {
		goto E
	}
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[37]))))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(oR<<8+10938032+bl&127<<1))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(oS*12)+uint32(_consts[38]))))
	if fv == 0 {
		goto E
	}
	if n&128 != 0 {
		goto eo
	}
ep:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(fv)
	oU = 2575
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(oU)
	hF = g
	hG = d + 3
	hH = fu
	goto w
em:
	fu = iF
	goto en
E:
	if iH != 0 {
		goto eq
	}
	iI = 31
er:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iI)
	iJ = 1
	dL = d + iJ
	iK = 0
	if base.B2i32(q == iK)|base.B2i32(uint32(bl) < 128) == iK {
		goto es
	}
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(bl)
	iM = iJ
et:
	hF = g
	hG = iM + dL
	hH = fu
	goto w
eo:
	oT = *(*int32)(unsafe.Add(a, uint32(fv<<2)+uint32(_consts[42])))
	if uint32(oT) < 128 {
		goto E
	}
	goto ep
eq:
	iI = 32
	goto er
es:
	fw = 0
	iL = *(*int32)(unsafe.Add(a, _consts[32]))
	if fw < iL {
		goto eu
	}
	fx = fw
ev:
	dM = fw
	fy = 10893744
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM != fx {
		goto ex
	}
	dN = fx
ey:
	dO = bl
	dP = dN
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dP {
		goto eA
	}
	oX = *(*int32)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[33])))
	oY = oX | dO
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(oY)
	iM = dN + 1
	goto et
eu:
	fx = iL
	goto ev
eB:
	dM = dM + 1
	fy = fy + 4
	goto ew
ex:
	oV = *(*int32)(unsafe.Add(a, uint32(fy)))
	if oV < bl {
		goto eB
	}
	dN = dM
	goto ey
eA:
	oW = dO&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(dL+dP))) = uint8(oW)
	dO = int32(uint32(dO) >> 6)
	dP = dP - 1
	goto ez
d7:
	iO = 128
	if base.B2i32(n&iO == 0)|base.B2i32(uint32(iO) <= uint32(bl|dK)) != 0 {
		goto i
	}
	goto R
eC:
	if iP != 0 {
		goto eD
	}
	iS = -92
eE:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(iS)
	iT = -2
	if uint32(iT) <= uint32(h) {
		goto eF
	}
	iU = h
eG:
	iV = 1
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = dQ
	av = C
	aw = e
	ax = k
	ay = b8 + iV
	ab = c
	az = 0
	aA = iU
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = iV
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
aq:
	goto eC
d4:
	iQ = dQ + 3
	iR = b8
	goto d5
eD:
	iS = -91
	goto eE
eF:
	iU = iT
	goto eG
dT:
	iY = iX
	goto dU
dW:
	pe = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*uint8)(unsafe.Add(a, uint32(pe))) = uint8(dS)
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(iZ)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = dR
	av = C
	aw = e
	ax = k
	ay = cx + 1
	ab = c
	az = iZ
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
dX:
	i1 = c + 68
	fC = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if fC < i2 {
		goto eH
	}
	fD = fC
eI:
	dT = fC
	fE = 10893744
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dT != fD {
		goto eK
	}
	dU = fD
eL:
	dV = fB
	dW = dU
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dW {
		goto eN
	}
	ph = *(*int32)(unsafe.Add(a, uint32(dU<<2)+uint32(_consts[33])))
	pi = ph | dV
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(pi)
	cy = dU + 1
	goto dY
eH:
	fD = i2
	goto eI
eO:
	dT = dT + 1
	fE = fE + 4
	goto eJ
eK:
	pf = *(*int32)(unsafe.Add(a, uint32(fE)))
	if pf < fB {
		goto eO
	}
	dU = dT
	goto eL
eN:
	pg = dV&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i1+dW))) = uint8(pg)
	dV = int32(uint32(dV) >> 6)
	dW = dW - 1
	goto eM
dZ:
	i3 = dR + cy
	i4 = cx
	i5 = dS
	goto d2
d0:
	base.MemoryCopy(m, cx, c+68, cy)
	goto d1
eP:
	if bv == -2146238464 {
		goto eQ
	}
	jk = -111
eR:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(jk)
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fN
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fN
	if k == fN {
		goto eS
	}
eT:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	pO = pN + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pO)
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	d4 = 8
	pP = jq<<(uint(d4)%32) | int32(uint32(jq)>>(uint(d4)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(pP)
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	pQ = jr<<(uint(d4)%32) | int32(uint32(jr)>>(uint(d4)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(pQ)
	cK = 5
	cL = cl
	goto h
ao:
	if bv == -2146172928 {
		goto eU
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hb = cl
	goto x
eW:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(dZ) < uint32(pt) {
		goto eP
	}
	goto ao
ap:
	dZ = dZ + 1
	cz = cz + 12
	goto dP
ar:
	if jd != 0 {
		goto ap
	}
	po = int32(*(*uint16)(unsafe.Add(a, uint32(cz+10))))
	if po != 0 {
		goto eW
	}
	if bv == -2146238464 {
		goto eX
	}
	je = -111
eY:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(je)
	fJ = cz + 4
	pp = *(*int32)(unsafe.Add(a, uint32(fJ)))
	pq = int32(uint32(pp) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pq)
	pr = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(pr)
	jf = 3
	jg = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ps = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(jg) <= uint32(ps) {
		cK = jf
		cL = cl
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = jg
	cK = jf
	cL = cl
	goto h
eZ:
	jd = jc
	goto ar
dR:
	jd = 0
	goto ar
dS:
	if uint32(jb) < uint32(ja) {
		goto e0
	}
	jc = -1
e1:
	goto eZ
e0:
	jc = 1
	goto e1
eX:
	je = -109
	goto eY
e2:
	pw = 147
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pw)
	if cY != 0 {
		goto e3
	}
	fM = 65535
e4:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(fM)
	px = int32(uint32(fM) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(px)
	cK = 3
	cL = cl
	goto h
eU:
	fK = 1
	if uint32(b9) <= uint32(fK) {
		goto e5
	}
	jh = b9
e6:
	d0 = cl + fK
	fL = jh - 1
	cY = 0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fL != 0 {
		goto e8
	}
	pv = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(cY) <= uint32(pv) {
		goto e2
	}
	goto eV
e5:
	jh = fK
	goto e6
e8:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d0+i9))))
	ji = pu + cY*10 - 48
	if !(65536 <= uint32(ji)) {
		jj = 1
		d0 = d0 + jj
		fL = fL - jj
		cY = ji
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 161
	hb = d0
	goto x
e3:
	fM = cY
	goto e4
eQ:
	jk = -109
	goto eR
eS:
	py = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cZ = py
	cA = 0
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pz) <= uint32(cA) {
		goto as
	}
	m.StepsLeft = b - 1
	pA = Fn12094(m, dY, cZ+2, b9)
	a = m.M
	b = m.StepsLeft
	if pA == 0 {
		goto fa
	}
fb:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	cZ = cZ + pC
	cA = cA + 1
	goto e9
at:
	if jp == 0 {
		bg = c
		goto b
	}
	goto eT
fc:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cA
	d1 = 1
	d2 = cZ
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jl = 1
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+1)))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	d3 = pG | pH<<8
	if 32 <= uint32(d3) {
		goto fe
	}
	jm = jl << (uint(d3) % 32)
ff:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = pF | jm
	pI = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(pI) < uint32(d3) {
		goto fg
	}
fh:
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pJ) <= uint32(d1+cA) {
		goto au
	}
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jn = d2 + pK
	jo = jn + 2
	m.StepsLeft = b - 1
	pL = Fn12094(m, dY, jo, b9)
	a = m.M
	b = m.StepsLeft
	if pL != 0 {
		goto au
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b9+jo))))
	if pM == 0 {
		d1 = d1 + 1
		d2 = jn
		goto fd
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = d1
	jp = 1
	goto at
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	pE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = dY - pE
	jp = 0
	goto at
fi:
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cA) < uint32(pD) {
		goto fc
	}
	goto as
fa:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(b9+cZ+2))))
	if pB == 0 {
		goto fi
	}
	goto fb
fe:
	jm = jl
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = d3
	goto fh
dM:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = js
	bg = c
	goto b
dN:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = c0
	goto dO
dJ:
	if uint32(fO) < 10 {
		eK = 150
		goto m
	}
	if fO != 10 {
		goto U
	}
	pY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(pY) < 45 {
		goto fj
	}
	jt = -107
fk:
	eK = jt
	goto m
fj:
	jt = -106
	goto fk
dK:
	ju = -106
	goto dL
an:
	jx = 1
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p9 = p8 + jx
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p9)
	eI = 128
	eJ = jx
	goto n
dB:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(cC+8))))
	if cB != qj {
		d7 = d6
		d8 = c2
		goto q
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cC)))
	fS = d5
	fT = qk
	fU = cB
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fU == 0 {
		goto fm
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if jB != jC {
		goto fn
	}
	fV = 1
	fS = fS + fV
	fT = fT + fV
	fU = fU - fV
	goto fl
q:
	fR = fR + 1
	cC = cC + 12
	d6 = d7
	c2 = d8
	goto dA
av:
	if jE != 0 {
		d7 = d6
		d8 = c2
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	if bv == -2145320960 {
		gy = cm
		kH = c1
		goto aj
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(cC+10))))
	ql = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jG = 1
	if 32 <= uint32(cm) {
		goto fo
	}
	jH = jG << (uint(cm) % 32)
fp:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ql | jH
	qm = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cm) <= uint32(qm) {
		d7 = jF
		d8 = cm
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cm
	d7 = jF
	d8 = cm
	goto q
fq:
	jE = jD
	goto av
fm:
	jE = 0
	goto av
fn:
	if uint32(jC) < uint32(jB) {
		goto fr
	}
	jD = -1
fs:
	goto fq
fr:
	jD = 1
	goto fs
fo:
	jH = jG
	goto fp
dC:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hb = c1
	goto x
dD:
	qn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c3 = qn
	cD = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(qo) <= uint32(cD) {
		goto aw
	}
	m.StepsLeft = b - 1
	qp = Fn12094(m, d5, c3+2, cB)
	a = m.M
	b = m.StepsLeft
	if qp == 0 {
		goto fu
	}
fv:
	qr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	c3 = c3 + qr
	cD = cD + 1
	goto ft
ax:
	if jM == 0 {
		bg = c
		goto b
	}
	goto dE
fw:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cD
	ea = 1
	eb = c3
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jI = 1
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+1)))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = qv | qw<<8
	if 32 <= uint32(ec) {
		goto fy
	}
	jJ = jI << (uint(ec) % 32)
fz:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = qu | jJ
	qx = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(qx) < uint32(ec) {
		goto fA
	}
fB:
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(qy) <= uint32(ea+cD) {
		goto ay
	}
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jK = eb + qz
	jL = jK + 2
	m.StepsLeft = b - 1
	qA = Fn12094(m, d5, jL, cB)
	a = m.M
	b = m.StepsLeft
	if qA != 0 {
		goto ay
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(cB+jL))))
	if qB == 0 {
		ea = ea + 1
		eb = jK
		goto fx
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ea
	jM = 1
	goto ax
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	qt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = d5 - qt
	jM = 0
	goto ax
fC:
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cD) < uint32(qs) {
		goto fw
	}
	goto aw
fu:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(cB+c3+2))))
	if qq == 0 {
		goto fC
	}
	goto fv
fy:
	jJ = jI
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = ec
	goto fB
dF:
	jN = 116
	goto dG
dH:
	jQ = jP
	goto dI
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 16
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g + jS + 9
	av = C
	aw = e
	ax = k
	ay = d
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
dw:
	ed = 125
	goto dx
dz:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if jW != ed {
		goto az
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+1)))
	if q6 != ed {
		goto az
	}
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(ed)
	jX = 2
	jY = f1 - jX
	jZ = c4 + jX
fD:
	ee = ee + 1
	c4 = jZ
	f1 = jY
	goto dy
az:
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(jW)
	jY = jV
	jZ = c4 + 1
	goto fD
dl:
	f2 = bh
	f3 = ah
	aa = be
	ag = bf
	goto dm
al:
	cE = 0
	bD = ad
	f4 = 1
	goto am
dn:
	cE = 1
	bD = bj
	f4 = 0
	goto am
aA:
	gm = 1
	if cE|(base.B2i32(c5 != gm)|base.B2i32(ca != gm)) != gm {
		bm = bT
		bn = b0
		bo = bd
		bp = aa
		bq = ag
		br = bU
		goto c
	}
	if gl != 139 {
		goto aB
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+3)))
	if rm != 149 {
		goto aB
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(rn+(bd+ro<<8)))))
	if rp != 120 {
		bm = bT
		bn = b0
		bo = bd
		bp = aa
		bq = ag
		br = bU
		goto c
	}
aB:
	bV = b0 - bd
	if c5 == 65536 {
		goto fE
	}
	kh = c5
fF:
	if uint32(gl) < 133 {
		goto fG
	}
	cb = c5
fH:
	switch ca {
	case 0:
		goto fI
	case 1:
		ei = bT
		ej = b0
		ek = aa
		el = ag
		goto aC
	default:
	}
	if k == 0 {
		goto fJ
	}
	ru = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ox = base.I64_extend_i32_s(ru) * base.I64_extend_i32_s(ca-1)
	if ox <= 4294967295 {
		goto fK
	}
	km = 1
fL:
	if km != 0 {
		goto aD
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483627-bT) < uint32(kn) {
		goto aD
	}
	ei = bT + kn
	ej = b0
	ek = aa
	el = ag
aC:
	if cb == 65536 {
		goto fM
	}
	c6 = ei
	em = ej
	gt = 0
	en = bd
	kr = 0
	gu = ek
	gv = el
	c7 = cb - ca
fN:
	if c7 == 65536 {
		lA = c6
		lB = em
		lC = en
		lD = kr
		lE = gu
		lF = gv
		goto ae
	}
	if c7 != 0 {
		goto fO
	}
	ks = 0
fP:
	if ks != 0 {
		goto cK
	}
	rv = bD - 105
	b1 = em
	c8 = gt
	eo = c7
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo == 0 {
		lu = c6
		ey = b1
		lv = c8
		goto ag
	}
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(rv)
	if eo == 1 {
		goto fR
	}
	rw = 135
	*(*uint8)(unsafe.Add(a, uint32(b1)+1)) = uint8(rw)
	kt = b1 + 2
	if c8 != 0 {
		goto fS
	}
	gw = 0
fT:
	*(*uint8)(unsafe.Add(a, uint32(b1)+3)) = uint8(gw)
	rx = int32(uint32(gw) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b1)+2)) = uint8(rx)
	ku = kt
	gx = b1 + 4
fU:
	if bV != 0 {
		goto fV
	}
fW:
	b1 = gx + bV
	c8 = ku
	eo = eo - 1
	goto fQ
do:
	bT = g
	b0 = d
	gl = bH
	bd = f
	ca = A
	c5 = t
	bU = p
	goto aA
F:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bI)+5)) = uint8(rj)
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	*(*uint16)(unsafe.Add(a, uint32(bI)+3)) = uint16(rk)
	gk = 6
	*(*uint8)(unsafe.Add(a, uint32(bI)+2)) = uint8(gk)
	kg = 135
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(kg)
	*(*uint8)(unsafe.Add(a, uint32(bI)+8)) = uint8(gk)
	rl = 121
	*(*uint16)(unsafe.Add(a, uint32(bI)+6)) = uint16(rl)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 9
	bT = gg
	b0 = gh + gk
	gl = kg
	bd = bI
	ca = gi
	c5 = gj
	bU = -1
	goto aA
fX:
	f8 = A - ra
	if k == 0 {
		goto fY
	}
	ow = base.I64_extend_i32_s(int32(3)) * base.I64_extend_i32_s(f8)
	if ow <= 4294967295 {
		goto fZ
	}
	kc = 1
f0:
	if kc != 0 {
		goto ai
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483627-g) < uint32(kd) {
		goto ai
	}
	gd = g + kd
	ge = d
	gf = f
f1:
	if t == A {
		bK = gd
		bL = ge
		bM = gf
		bN = aa
		bO = ag
		bP = p
		goto e
	}
	ke = 65536
	if t == ke {
		goto f2
	}
	kf = t - A
f3:
	gg = gd
	gh = ge
	bI = gf
	gi = bj
	gj = kf
	goto F
dp:
	if f5 != 7 {
		goto aa
	}
	f6 = 1
	j6 = base.B2i32(A != f6)
	if j6|base.B2i32(t != f6)|cE != f6 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if A == 0 {
		gg = g
		gh = d
		bI = f
		gi = bj
		gj = t
		goto F
	}
	if base.B2i32(t != 65536)|j6 != 0 {
		goto fX
	}
	gg = g
	gh = d
	bI = f
	gi = 1
	gj = 65536
	goto F
dq:
	rb = bD + 98
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rb)
	bK = g
	bL = d + 1
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
dr:
	rc = bD + 100
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rc)
	bK = g
	bL = j9
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
ds:
	rd = bD + 102
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rd)
	bK = g
	bL = j9
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
dt:
	f7 = t
	goto du
fY:
	ka = 0
	if ka < f8 {
		goto f4
	}
	kb = ka
f5:
	f9 = d
	gb = kb
	gc = f
	cF = f9
	ga = gb
	eg = gc
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ga == 0 {
		gd = g
		ge = cF
		gf = eg
		goto f1
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cF)+2)) = uint8(rh)
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(ri)
	f9 = cF + 3
	gb = ga - 1
	gc = cF
	cF = f9
	ga = gb
	eg = gc
	goto f6
f4:
	kb = f8
	goto f5
fZ:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(ow)
	kc = 0
	goto f0
f2:
	kf = ke
	goto f3
fE:
	kh = ca + 1
	goto fF
fG:
	cb = kh
	goto fH
fI:
	if base.B2i32(cb != 65536)&base.B2i32(2 <= uint32(cb)) == 0 {
		goto f7
	}
	kj = bd + 4
	if bV != 0 {
		goto f8
	}
f9:
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(bd)+3)) = uint8(kk)
	rs = 135
	*(*uint16)(unsafe.Add(a, uint32(bd)+1)) = uint16(rs)
	rt = bD - 105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rt)
	gp = b0 + 4
	gq = kj
	gr = kk
	kl = bd + 2
ga:
	if cb == 65536 {
		lA = bT
		lB = gp
		lC = gq
		lD = gr
		lE = aa
		lF = ag
		goto ae
	}
	c6 = bT
	em = gp
	gt = kl
	en = gq
	kr = gr
	gu = aa
	gv = ag
	c7 = cb - 1
	goto fN
f7:
	gn = bd + 1
	if bV != 0 {
		goto gb
	}
gc:
	ki = b0 + 1
	if cb == 0 {
		goto gd
	}
	rr = bD - 105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rr)
	gp = ki
	gq = gn
	gr = bd
	kl = 0
	goto ga
gb:
	base.MemoryCopy(m, gn, bd, bV)
	goto gc
gd:
	rq = 167
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rq)
	bm = bT
	bn = ki
	bo = gn
	bp = aa
	bq = ag
	br = bU
	goto c
f8:
	base.MemoryCopy(m, kj, bd, bV)
	goto f9
ge:
	ko = aj & base.B2i32(4294967293 < uint32(aa))
	if ko != 0 {
		goto gf
	}
	kp = ag
gg:
	if ko != 0 {
		goto gh
	}
	kq = aa
gi:
	ei = bT
	ej = eh
	ek = kq
	el = kp
	goto aC
fJ:
	eh = b0
	gs = ca - 1
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gs == 0 {
		goto ge
	}
	if bV != 0 {
		goto gk
	}
gl:
	eh = eh + bV
	gs = gs - 1
	goto gj
gk:
	base.MemoryCopy(m, eh, bd, bV)
	goto gl
aD:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
fK:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(ox)
	km = 0
	goto fL
gf:
	kp = f3
	goto gg
gh:
	kq = f2
	goto gi
fM:
	dc = ei
	bJ = ej
	dd = bd
	gM = 0
	de = ek
	df = el
	goto ac
fO:
	ks = k
	goto fP
fR:
	ku = c8
	gx = b1 + 1
	goto fU
fS:
	gw = kt - c8
	goto fT
fV:
	base.MemoryCopy(m, gx, en, bV)
	goto fW
dj:
	kw = S + bi<<2
	goto dk
db:
	kA = 114
	goto dc
dd:
	kC = kB
	goto de
df:
	kE = kD
	goto dg
dh:
	kF = -2
	goto di
c9:
	kJ = kI
	goto da
c0:
	kN = kM
	goto c1
c2:
	ep = kN
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kP = 16
	kQ = int32(uint32(kO) >> (uint(kP) % 32))
	if kQ|base.B2i32(bi != kP) == 0 {
		goto gm
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(kO)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(kQ)
	kR = 16
	if bi == kR {
		goto gn
	}
	kS = 15
gp:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kS)
	cR = g
	cS = d + 3
	cT = gz
	ct = ep
	goto g
gm:
	rG = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rG)
	cR = g
	cS = d + 1
	cT = gz
	ct = ep
	goto g
gn:
	kS = kR
	goto gp
c5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 199
	bg = c
	goto b
C:
	rJ = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if rJ != 0 {
		c9 = eq
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 1
	c9 = eq
	goto p
c6:
	if base.B2i32(l&131072 == 0)|n&1024 != 0 {
		eq = bi
		goto C
	}
	if bi == 4 {
		goto gq
	}
	kW = 170
gr:
	eq = kW
	goto C
c7:
	kV = bi
	goto c8
gq:
	kW = 169
	goto gr
cU:
	rN = *(*int32)(unsafe.Add(a, uint32(gA<<2)+uint32(_consts[42])))
	if uint32(rN) < 128 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	goto cV
cW:
	k0 = -2
	goto cX
cY:
	k2 = k1
	goto cZ
cN:
	gC = -1
	goto cO
aE:
	ck = ac
	hR = n
	hS = B
	hT = G
	hU = i
	hV = H
	hW = I
	hX = J
	hY = K
	hZ = L
	fl = lk
	h0 = C
	fm = e
	h1 = k
	cu = ll & 65535
	fn = j + 4
	dE = c
	bS = lr
	h2 = lm
	h3 = O
	h4 = ln
	h5 = lo
	dF = U
	h6 = lp
	h7 = gC
	h8 = lq
	h9 = F
	fo = W
	fp = X
	ia = R
	ib = S
	fq = Y
	goto aP
gs:
	rX = 120
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rX)
	lj = d - w
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(lj)
	rY = int32(uint32(lj) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rY)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	lk = g
	ll = rZ
	lm = d
	ln = ex
	lo = eu
	lp = ev
	lq = ew
	lr = d + 3
	goto aE
cQ:
	li = 3
	rW = *(*int32)(unsafe.Add(a, uint32(B)))
	lk = g + li
	ll = lb
	lm = w
	ln = x
	lo = u
	lp = z
	lq = v
	lr = rW + H + li
	goto aE
cP:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if rP != 120 {
		goto gt
	}
	if base.B2i32(h != u)|base.B2i32(o != v) != 0 {
		goto gu
	}
	gD = x
	es = z
	et = u
gv:
	k6 = -2
	k7 = -3
	k8 = base.B2i32(uint32(k7) < uint32(et)) & base.B2i32(uint32(k7) < uint32(r)) & base.B2i32(uint32(h) < uint32(k6))
	if k8 != 0 {
		goto gw
	}
	gE = r
gx:
	if (gE^gD)&-3 != 0 {
		eu = et
		ev = es
		ew = v
		ex = k6
		goto aF
	}
	if k8 != 0 {
		goto gy
	}
	k9 = s
gz:
	if es != k9 {
		goto gA
	}
	la = gE | gD
gB:
	eu = et
	ev = es
	ew = v
	ex = la
aF:
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if rQ<<16 == -2147418112 {
		goto gs
	}
	gF = d - w
	da = w
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(da)+2)))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(da)+1)))
	gG = 8
	rT = gF<<(uint(gG)%32) | int32(uint32(gF&65280)>>(uint(gG)%32))
	*(*uint16)(unsafe.Add(a, uint32(da)+1)) = uint16(rT)
	gH = rR | rS<<(uint(gG)%32)
	if gH != 0 {
		gF = gH
		da = da - gH
		goto gC
	}
	lc = eu
	ld = ex
	le = ev
	lf = ew
	goto cR
gt:
	eu = h
	ev = s
	ew = o
	ex = r
	goto aF
gu:
	k3 = base.B2i32(uint32(u) < 4294967294) & base.B2i32(4294967293 < uint32(x))
	if k3 != 0 {
		goto gD
	}
	k4 = x
gE:
	if k3 != 0 {
		goto gF
	}
	k5 = z
gG:
	gD = k4
	es = k5
	et = -2
	goto gv
gD:
	k4 = u
	goto gE
gF:
	k5 = v
	goto gG
gw:
	gE = h
	goto gx
gy:
	k9 = o
	goto gz
gA:
	la = -2
	goto gB
cT:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	fe = gB
	ff = c
	goto r
cL:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(oy)
	ls = 0
	goto cM
cJ:
	ez = cp + (db + gJ)
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+2)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+1)))
	gK = gI - db
	*(*uint8)(unsafe.Add(a, uint32(cp+2))) = uint8(gK)
	lw = 8
	lx = int32(uint32(gK) >> (uint(lw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cp+1))) = uint8(lx)
	r3 = 121
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(ez)+2)) = uint8(gK)
	*(*uint8)(unsafe.Add(a, uint32(ez)+1)) = uint8(lx)
	ly = r1 | r2<<(uint(lw)%32)
	if ly != 0 {
		goto gH
	}
	lz = 0
gI:
	gL = 3
	cp = cp + gL
	db = lz
	gI = gI + gL
	gJ = gJ - gL
	goto cI
gH:
	lz = db - ly
	goto gI
ad:
	if k != 0 {
		cG = dg
		goto G
	}
	if bU < 0 {
		goto gJ
	}
	if dg != 139 {
		cG = dg
		goto G
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r7+(bE+r8<<8)))))
	if r9 == 120 {
		cG = 139
		goto G
	}
	gO = 144
gK:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(gO)
	cG = gO
G:
	if cE != 0 {
		goto gL
	}
	se = bD + 122
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(se)
	bm = dc
	bn = bJ
	bo = dd
	bp = de
	bq = df
	br = bU
	goto c
cH:
	lI = 135
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(lI)
	dg = lI
	goto ad
gJ:
	gO = dg + 5
	goto gK
gL:
	lJ = cG & 255
	if base.B2i32(lJ != 144)&base.B2i32(lJ != 139) == 0 {
		goto gM
	}
	sb = cG + 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(sb)
	sc = 124
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(sc)
	gQ = bJ
gN:
	if gM != 0 {
		goto gO
	}
gP:
	if 2 <= uint32(ca) {
		eB = dc
		ce = gQ
		eC = dd
		eD = de
		eE = df
		eF = bU
		goto X
	}
	bm = dc
	bn = gQ
	bo = dd
	bp = de
	bq = df
	br = bU
	goto c
gM:
	lK = 0 - lH
	lL = 3 - lK
	if lL != 0 {
		goto gQ
	}
gR:
	if cG&255 == 139 {
		goto gS
	}
	lM = -115
gT:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(lM)
	lN = 6
	gP = lN - lK
	*(*uint8)(unsafe.Add(a, uint32(bJ)+5)) = uint8(gP)
	lO = int32(uint32(gP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+4)) = uint8(lO)
	sa = 124
	*(*uint8)(unsafe.Add(a, uint32(bJ)+3)) = uint8(sa)
	*(*uint8)(unsafe.Add(a, uint32(bE)+2)) = uint8(gP)
	*(*uint8)(unsafe.Add(a, uint32(bE)+1)) = uint8(lO)
	gQ = bJ + lN
	goto gN
gQ:
	base.MemoryCopy(m, bE+3, bE, lL)
	goto gR
gS:
	lM = -120
	goto gT
gO:
	sd = 153
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(sd)
	goto gP
gU:
	lV = 1
	if base.B2i32(t == lV)&base.B2i32(A == lV) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	lW = 255
	lX = 52
	lY = 0
	if 1 < uint32((bH-15)&lW) {
		bF = lY
		cH = lW
		cI = lX
		cc = -1
		b2 = aa
		b3 = ag
		goto o
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	si = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bF = lY
	cH = sh
	cI = lX
	cc = si
	b2 = aa
	b3 = ag
	goto o
cy:
	if bH == 163 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if uint32(bH) < 23 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 110
	bg = c
	goto b
cz:
	lS = gT
	dh = 0
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(lS) <= -65 {
		goto gW
	}
	gU = 1 - dh
	if gU != 0 {
		goto gX
	}
gY:
	bF = gU
	cH = 255
	cI = gS
	cc = gR
	b2 = aa
	b3 = ag
	goto o
gW:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(d+dh-2))))
	lS = sf
	dh = dh - 1
	goto gV
gX:
	base.MemoryCopy(m, c+68, d+dh-1, gU)
	goto gY
cA:
	lZ = 1
	ma = f + lZ
	if t != lZ {
		goto gZ
	}
	sk = cd + 37
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sk)
	bt = ma
	goto f
g0:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(t)
	sl = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sl)
	sm = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sm)
	bt = f + 3
	goto f
gZ:
	if t != 65536 {
		goto g0
	}
	sj = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sj)
	bt = ma
	goto f
cB:
	if t == 1 {
		bm = g
		bn = d
		bo = f
		bp = b2
		bq = b3
		br = p
		goto c
	}
	if t != 65536 {
		mb = t - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(mb)
		so = cd + 39
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(so)
		sp = int32(uint32(mb) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(sp)
		bt = d + 3
		goto f
	}
	sn = cd + 35
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sn)
	bt = f + 1
	goto f
cC:
	if bF != 0 {
		goto g1
	}
g2:
	bW = bF + gV
	goto ab
g1:
	base.MemoryCopy(m, gV, c+68, bF)
	goto g2
cD:
	ss = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(ss)
	bt = bW + 1
	goto f
cE:
	st = cd + 37
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(st)
	bt = bW + 1
	goto f
cF:
	if bF != 0 {
		goto g3
	}
g4:
	bK = g
	bL = bF + bt
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
g3:
	base.MemoryCopy(m, bt, c+68, bF)
	goto g4
cG:
	bK = g
	bL = bt + 1
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
cv:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+2)))
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+1)))
	dj = sA + (b4 + sB<<8)
	goto B
cu:
	dj = b4 + 33
	goto B
Y:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[43]))))
	di = b4 + sy
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = di
	if q == 0 {
		b5 = di
		goto A
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(di-1))))
	if uint32(mg) < 192 {
		b5 = di
		goto A
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(mg&63)+uint32(_consts[44]))))
	dj = di + sz
	goto B
cs:
	md = base.B2i32(uint32(mc) <= 25)
	goto ct
cw:
	mf = me
	goto cx
Z:
	if eG != 0 {
		goto g5
	}
g6:
	sC = 133
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(sC)
	sD = 121
	*(*uint8)(unsafe.Add(a, uint32(ce)+3)) = uint8(sD)
	eH = eG + 3
	*(*uint8)(unsafe.Add(a, uint32(ce)+5)) = uint8(eH)
	gX = 8
	sE = int32(uint32(eH) >> (uint(gX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ce)+4)) = uint8(sE)
	sF = *(*int32)(unsafe.Add(a, uint32(c)+132))
	sG = eH<<(uint(gX)%32) | int32(uint32(eH&65280)>>(uint(gX)%32))
	*(*uint16)(unsafe.Add(a, uint32(sF)+1)) = uint16(sG)
	bm = eB
	bn = ce + 6
	bo = eC
	bp = eD
	bq = eE
	br = eF
	goto c
g5:
	base.MemoryCopy(m, b5+3, b5, eG)
	goto g6
cq:
	ml = gY
	goto cr
cn:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if ha != 0 {
		goto g7
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mP = -2
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mQ = g9 & base.B2i32(uint32(mO) < uint32(mP)) & base.B2i32(uint32(s4) < uint32(mP))
	if mQ != 0 {
		goto g8
	}
	mR = r
g9:
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if mQ != 0 {
		goto ha
	}
	mS = s
hb:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = mB
	ab = c
	az = cM
	aA = h
	aB = f
	aC = h
	aD = o
	aE = l
	aF = o
	aG = mR
	aH = r
	aI = mS
	aJ = cf
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = 0
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
hc:
	sW = 149
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(sW)
	if k != 0 {
		mT = dk
		goto co
	}
	sX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = sX
	ab = c
	az = dk
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = cf
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
ci:
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	sR = sQ - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(sR)
	cM = dk
	goto y
ck:
	if eM == 0 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(i))) = 154
	bg = c
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(i))) = 127
	bg = c
	goto b
cm:
	mA = -2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = mA
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mA
	cM = dk
	goto y
g7:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mC = -1
	if base.B2i32(cN == mC)|base.B2i32(h != mC) == 0 {
		goto hd
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if base.B2i32(uint32(mF) < 4294967294)|base.B2i32(4294967293 < uint32(cN)) == mE {
		goto he
	}
	mH = mF
hf:
	dl = mH
	mI = o
	mJ = h
	mK = mE
	mL = h
hg:
	s2 = base.B2i32(uint32(dl) < 4294967294)
	if uint32(dl) < 4294967294 {
		goto hh
	}
	mM = r
hi:
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(dl) < 4294967294 {
		goto hj
	}
	mN = s
hk:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = mB
	ab = c
	az = cM
	aA = mJ
	aB = f
	aC = mL
	aD = mI
	aE = l
	aF = o
	aG = mM
	aH = r
	aI = mN
	aJ = cf
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = mK
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
hd:
	sY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	sZ = base.B2i32(uint32(cN) < 4294967294)
	if uint32(cN) < 4294967294 {
		goto hl
	}
	mD = o
hm:
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dl = s0
	mI = mD
	mJ = cN
	mK = sZ
	mL = -2
	goto hg
hl:
	mD = sY
	goto hm
he:
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s1
	mG = cN | sM
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mG
	mH = mG
	goto hf
hh:
	mM = dl
	goto hi
hj:
	mN = s3
	goto hk
g8:
	mR = mO
	goto g9
ha:
	mS = s5
	goto hb
cp:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
cg:
	mW = N
	goto ch
b9:
	he = mY
	goto ca
hn:
	eN = eN + 1
	hf = hf + 4
	goto cb
cc:
	ta = *(*int32)(unsafe.Add(a, uint32(hf)))
	if ta < cO {
		goto hn
	}
	eO = eN
	goto cd
cf:
	tb = eP&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(mX+eQ))) = uint8(tb)
	eP = int32(uint32(eP) >> 6)
	eQ = eQ - 1
	goto ce
ho:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bG
	eS = fd - bG + eS
	m0 = bw
	m1 = bx
	m2 = 1
	m3 = by
	m4 = bz
	m5 = bA
	goto bX
d:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	uu = base.B2i32(uint32(fd) <= uint32(bG))
	if uint32(fd) <= uint32(bG) {
		goto hp
	}
	ok = 1
hq:
	if base.B2i32(k == 0)|uu != 0 {
		cr = bw
		b6 = bx
		bX = fd
		hg = ok
		bu = by
		bs = bz
		bk = bA
		goto bY
	}
	goto ho
aG:
	bw = oj
	bx = b6 + 8
	by = hh
	bz = oh
	bA = oi
	goto d
aH:
	oh = bs
	oi = nf
	oj = 1
	goto aG
H:
	bw = b7
	bx = bQ
	by = 1
	bz = bs
	bA = bk
	goto d
bZ:
	if bY != -2147155968 {
		goto hr
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ci = t1
	cs = b6 + 8
hs:
	switch ci - 10 {
	case 0, 3:
		goto ht
	default:
	}
hu:
	t3 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if t3|65536 == -2145452032 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	t7 = Fn12136(m, c+96, c+92, l, n, e, ci, ci)
	a = m.M
	b = m.StepsLeft
	bw = t7 + cr
	bx = cs
	by = bu
	bz = bs
	bA = bk
	goto d
hr:
	hh = base.B2i32(bY == -2145583104)
	m6 = 0
	if base.B2i32(hh == m6)&base.B2i32(bY != -2145648640) == m6 {
		goto hw
	}
	if 0 <= bY {
		ci = bY
		cs = bQ
		goto hs
	}
	if bY&-65536 != -2145910784 {
		goto hx
	}
	b7 = cr + 1
	nn = bY & 65535
	switch nn - 6 {
	case 0:
		goto hy
	case 1:
		goto hz
	case 2:
		goto hA
	case 3:
		goto hB
	case 4:
		goto hC
	case 5:
		goto hD
	default:
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	case 9, 10:
		goto hE
	case 12:
		goto hF
	case 13:
		goto hG
	case 14:
		goto hH
	case 15:
		goto hI
	}
hw:
	hi = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if 3 <= hi {
		goto hJ
	}
	m7 = 0
hK:
	if l&8 != 0 {
		goto hL
	}
	dn = hi
hM:
	if base.B2i32(n&2048 == eR)&int32(uint32(l)>>17) != 0 {
		goto hN
	}
	nf = bk
hO:
	hj = dn * 12
	tf = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[45])))
	eT = y + tf
	uB = *(*int64)(unsafe.Add(a, uint32(eT)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(eT)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = uE
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[46])))
	ng = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[47])))
	if ng < 0 {
		goto I
	}
	nh = ng + y
	if hk < 0 {
		goto hP
	}
	dp = 0
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dp == 32 {
		goto I
	}
	nj = c + 32 + dp
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(dp+nh))))
	tl = tj | tk
	*(*uint8)(unsafe.Add(a, uint32(nj))) = uint8(tl)
	dp = dp + 1
	goto hQ
hJ:
	m7 = hi
	goto hK
hL:
	dn = m7
	goto hM
hN:
	if uint32(dn-8) <= 2 {
		goto hR
	}
	if q != 0 {
		goto hS
	}
	ne = 0
hT:
	nf = ne | bk
	goto hO
hR:
	m8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + m8
	if bY == -2145583104 {
		goto hU
	}
	m9 = 3
hV:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(m9)
	na = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = na + 1
	if dn == 9 {
		goto hW
	}
	nb = 16
hX:
	if dn == 8 {
		goto hY
	}
	nc = nb
hZ:
	*(*uint8)(unsafe.Add(a, uint32(na))) = uint8(nc)
	nd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nd + 1
	te = 0
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(te)
	oh = m8
	oi = bk
	oj = cr
	goto aG
hU:
	m9 = 4
	goto hV
hW:
	nb = 15
	goto hX
hY:
	nc = 14
	goto hZ
hS:
	ne = hh
	goto hT
I:
	nk = hk >> 31
	switch nk ^ -1 + (hk ^ nk) {
	case 0:
		goto h0
	case 1:
		goto h1
	default:
	}
aI:
	if bY != -2145583104 {
		goto h2
	}
	dr = 0
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr == 32 {
		goto aH
	}
	nm = c + 96 + dr
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+dr))))
	tv = tt | (tu ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(tv)
	dr = dr + 1
	goto h3
hP:
	do = 0
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if do == 32 {
		goto I
	}
	ni = c + 32 + do
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	th = int32(*(*uint8)(unsafe.Add(a, uint32(do+nh))))
	ti = tg & (th ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(ti)
	do = do + 1
	goto h4
h1:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	tp = to & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(tp)
	goto aI
h0:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	tn = tm & 195
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(tn)
	goto aI
h2:
	dq = 0
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 32 {
		goto aH
	}
	nl = c + 96 + dq
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+dq))))
	ts = tq | tr
	*(*uint8)(unsafe.Add(a, uint32(nl))) = uint8(ts)
	dq = dq + 1
	goto h5
hx:
	*(*int32)(unsafe.Add(a, uint32(i))) = 189
	bg = c
	goto b
hE:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	nU = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if nn == 16 {
		goto h6
	}
	nV = 4
h7:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(nV)
	nW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hr = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nW + hr
	t0 = int32(uint32(nU) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(nW))) = uint8(t0)
	nX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nX + hr
	*(*uint8)(unsafe.Add(a, uint32(nX))) = uint8(nU)
	bw = cr
	bx = b6 + 8
	by = bu
	bz = hr
	bA = bk
	goto d
hH:
	nL = c + 96
	nM = c + 92
	tX = 10893616
	nN = *(*int32)(unsafe.Add(a, _consts[48]))
	if nN != 0 {
		goto h8
	}
h9:
	if ch&524288 != 0 {
		goto ia
	}
	nO = -1
ib:
	hp = tX
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = *(*int32)(unsafe.Add(a, uint32(hp)))
	if nP != -1 {
		goto id
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hI:
	eX = 10893616
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(eX)))
	if ho != -1 {
		goto ig
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hF:
	ny = c + 96
	nz = c + 92
	tR = 10893536
	nA = *(*int32)(unsafe.Add(a, _consts[49]))
	if nA != 0 {
		goto ih
	}
ii:
	if ch&524288 != 0 {
		goto ij
	}
	nB = -1
ik:
	hm = tR
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int32)(unsafe.Add(a, uint32(hm)))
	if nC != -1 {
		goto im
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hG:
	eU = 10893536
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(eU)))
	if hl != -1 {
		goto io
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hA:
	dx = 0
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dx == 32 {
		goto H
	}
	nt = c + 96 + dx
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(nt))))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(dx+y))))
	tN = tL | (tM ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nt))) = uint8(tN)
	dx = dx + 1
	goto ip
hB:
	dw = 0
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	ns = c + 96 + dw
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(dw+y))))
	tK = tI | tJ
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(tK)
	dw = dw + 1
	goto iq
hC:
	dv = 0
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dv == 32 {
		goto H
	}
	nr = c + 96 + dv
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(dv+Q))))
	tH = tF | (tG ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(tH)
	dv = dv + 1
	goto ir
hD:
	du = 0
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	nq = c + 96 + du
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(nq))))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(du+Q))))
	tE = tC | tD
	*(*uint8)(unsafe.Add(a, uint32(nq))) = uint8(tE)
	du = du + 1
	goto is
hy:
	dt = 0
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == 32 {
		goto H
	}
	np = c + 96 + dt
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(dt+P))))
	tB = tz | (tA ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(tB)
	dt = dt + 1
	goto it
hz:
	ds = 0
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	no = c + 96 + ds
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(ds+P))))
	ty = tw | tx
	*(*uint8)(unsafe.Add(a, uint32(no))) = uint8(ty)
	ds = ds + 1
	goto iu
io:
	nu = hl
	nv = eU
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = nu + 1
	eV = nv + 4
	tO = *(*int32)(unsafe.Add(a, uint32(eV)))
	if nw == tO {
		nu = nw
		nv = eV
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = hl
	nx = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nx
	tP = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.StepsLeft = b - 1
	tQ = Fn12136(m, c+96, c+92, ch, n, e, tP, nx)
	a = m.M
	b = m.StepsLeft
	eU = eV
	goto in
ih:
	m.StepsLeft = b - 1
	tS = Fn12131(m, ny, nz, ch, n, e, 0, nA-1)
	a = m.M
	b = m.StepsLeft
	goto ii
ij:
	nB = 1114111
	goto ik
im:
	nD = hm
	nE = nC
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = nE + 1
	hn = nD + 4
	eW = *(*int32)(unsafe.Add(a, uint32(hn)))
	if nF == eW {
		nD = hn
		nE = eW
		goto iw
	}
	if eW == -1 {
		goto ix
	}
	nG = eW - 1
iy:
	m.StepsLeft = b - 1
	tT = Fn12131(m, ny, nz, ch, n, e, nF, nG)
	a = m.M
	b = m.StepsLeft
	hm = hn
	goto il
ix:
	nG = nB
	goto iy
ig:
	nH = ho
	nI = eX
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nJ = nH + 1
	eY = nI + 4
	tU = *(*int32)(unsafe.Add(a, uint32(eY)))
	if nJ == tU {
		nH = nJ
		nI = eY
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ho
	nK = *(*int32)(unsafe.Add(a, uint32(eY-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nK
	tV = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.StepsLeft = b - 1
	tW = Fn12136(m, c+96, c+92, ch, n, e, tV, nK)
	a = m.M
	b = m.StepsLeft
	eX = eY
	goto ie
h8:
	m.StepsLeft = b - 1
	tY = Fn12131(m, nL, nM, ch, n, e, 0, nN-1)
	a = m.M
	b = m.StepsLeft
	goto h9
ia:
	nO = 1114111
	goto ib
id:
	nQ = hp
	nR = nP
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = nR + 1
	hq = nQ + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(hq)))
	if nS == eZ {
		nQ = hq
		nR = eZ
		goto iA
	}
	if eZ == -1 {
		goto iB
	}
	nT = eZ - 1
iC:
	m.StepsLeft = b - 1
	tZ = Fn12131(m, nL, nM, ch, n, e, nS, nT)
	a = m.M
	b = m.StepsLeft
	hp = hq
	goto ic
iB:
	nT = nO
	goto iC
h6:
	nV = 3
	goto h7
ht:
	t2 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = t2 | 2048
	goto hu
hv:
	nY = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if nY != -2147155968 {
		goto iD
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	e0 = t4
	nZ = cs + 12
iE:
	switch e0 - 10 {
	case 0, 3:
		goto iF
	default:
	}
iG:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = e0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	t6 = Fn12136(m, c+96, c+92, l, n, e, ci, e0)
	a = m.M
	b = m.StepsLeft
	bw = t6 + cr
	bx = nZ
	by = bu
	bz = bs
	bA = bk
	goto d
iD:
	e0 = nY
	nZ = cs + 8
	goto iE
iF:
	t5 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = t5 | 2048
	goto iG
b0:
	hs = n0
	goto b1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fb + 1
	un = 0
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(un)
	ob = base.B2i32(bv == -2146566144)
	if bs != 0 {
		goto iH
	}
	hA = ob
iI:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(hA)
	uo = 112
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(uo)
	if 0 < cr {
		goto iJ
	}
	us = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hB = us
iK:
	of = hB - f
	og = 8
	ut = of<<(uint(og)%32) | int32(uint32(of&65280)>>(uint(og)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(ut)
	hF = eS
	hG = hB
	hH = hs
	goto w
aJ:
	n6 = 256
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ht = 0
	n8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if ht < n8 {
		goto iL
	}
	hu = ht
iM:
	e3 = ht
	hv = 10893744
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e3 != hu {
		goto iO
	}
	e4 = hu
iP:
	e5 = n6
	e6 = e4
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < e6 {
		goto iR
	}
	uf = *(*int32)(unsafe.Add(a, uint32(e4<<2)+uint32(_consts[33])))
	ug = uf | e5
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(ug)
	uh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hw = e4 + 1 + uh
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hw
	n9 = 1114111
	hx = 0
	oa = *(*int32)(unsafe.Add(a, _consts[32]))
	if hx < oa {
		goto iS
	}
	hy = hx
iT:
	e7 = hx
	hz = 10893744
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e7 != hy {
		goto iV
	}
	e8 = hy
iW:
	e9 = n9
	fa = e8
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < fa {
		goto iY
	}
	uk = *(*int32)(unsafe.Add(a, uint32(e8<<2)+uint32(_consts[33])))
	ul = uk | e9
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(ul)
	um = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fb = e8 + 1 + um
	goto J
b2:
	n1 = mZ | bs
	goto b3
b4:
	if bk == 0 {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	t9 = 2
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(t9)
	if q != 0 {
		goto aJ
	}
	ua = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fb = ua
	goto J
iZ:
	n3 = 0
	if mZ|base.B2i32(q == n3)|(base.B2i32(bu == n3)|base.B2i32(bv == -2146566144)) != 0 {
		fb = bX
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	t8 = 2
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(t8)
	goto aJ
b5:
	n4 = 110
	goto b6
b7:
	e1 = d + 1
	if bv != -2146566144 {
		goto i0
	}
	e2 = 0
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e2 != 32 {
		n5 = c + 96 + e2
		ub = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
		uc = ub ^ -1
		*(*uint8)(unsafe.Add(a, uint32(n5))) = uint8(uc)
		e2 = e2 + 1
		goto i1
	}
i0:
	uF = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(e1)+24)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(e1)+16)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e1))) = uI
	goto b8
iL:
	hu = n8
	goto iM
i2:
	e3 = e3 + 1
	hv = hv + 4
	goto iN
iO:
	ud = *(*int32)(unsafe.Add(a, uint32(hv)))
	if ud < n6 {
		goto i2
	}
	e4 = e3
	goto iP
iR:
	ue = e5&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(n7+e6))) = uint8(ue)
	e5 = int32(uint32(e5) >> 6)
	e6 = e6 - 1
	goto iQ
iS:
	hy = oa
	goto iT
i3:
	e7 = e7 + 1
	hz = hz + 4
	goto iU
iV:
	ui = *(*int32)(unsafe.Add(a, uint32(hz)))
	if ui < n9 {
		goto i3
	}
	e8 = e7
	goto iW
iY:
	uj = e9&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(hw+fa))) = uint8(uj)
	e9 = int32(uint32(e9) >> 6)
	fa = fa - 1
	goto iX
iH:
	hA = ob | 4
	goto iI
iJ:
	up = hA | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(up)
	oc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	od = oc - bG
	if od != 0 {
		goto i4
	}
i5:
	if base.B2i32(bv != -2146566144)|bs != 0 {
		goto aK
	}
	fc = 0
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fc == 32 {
		goto aK
	}
	oe = c + 96 + fc
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	ur = uq ^ -1
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(ur)
	fc = fc + 1
	goto i6
i4:
	base.MemoryCopy(m, d+36, bG, od)
	goto i5
aK:
	uJ = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(bG))) = uM
	hB = oc + 32
	goto iK
hp:
	ok = hg
	goto hq
bK:
	ol = 30
	goto bL
bM:
	base.MemoryCopy(m, om, c+68, cQ)
	goto bN
bO:
	uv = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = uv | 2048
	goto bP
bQ:
	hE = -2
	if on == 0 {
		goto i7
	}
	if cQ == 1 {
		goto i8
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(hD-1))))
	ux = *(*int32)(unsafe.Add(a, uint32(e)+160))
	dy = uw
	dz = cg
	dA = hE
	dB = hC
	dC = ah
	dD = ux
	goto k
i7:
	oo = -2
	dy = s
	dz = oo
	dA = hE
	dB = o
	dC = ah
	dD = oo
	goto k
i8:
	dy = s
	dz = cg
	dA = hE
	dB = hC
	dC = ah
	dD = r
	goto k
bR:
	dy = s
	dz = h
	dA = h
	dB = o
	dC = o
	dD = r
	goto k
bS:
	op = cg
	goto bT
bU:
	oq = cP
	goto bV
}
func Fn14692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, hu, c, c8, c9, ab, ac, ad, da, db, dc, dd, de, df, dg, dh int32
	var ae, Q, R, hv, bj, bk, t, hw, hx, bl, hy, hz, di, hA, hB, hC int32
	var dj, dk, dl, dm, f, g, j, h, i, k, hD, hE, hF, hG, bm, dn int32
	var hH, do, dp, ao, p, dq, hI, S, hJ, hK, bn, hL, ap, hM, hN, F int32
	var dr, hO, hP, bo, ds, dt, hQ, hR, hS, aJ, hT, hU, hV, aK, du, dv int32
	var aL, hW, hX, af, hY, hZ, h0, bp, h1, h2, aM, h3, h4, h5, h6, aN int32
	var bq, dw, br, C, bs, bt, h7, dx, dy, h8, h9, ia, dz, bu, ib, bv int32
	var ic, id, dA, dB, dC, ie, dD, ig, dE, ih, ag, ii, ij, ik, bw, dF int32
	var il, im, in, io, ip, dG, iq, ir, bx, dH, by, bz, bA, bB, aq, is int32
	var it, dI, dJ, iu, bC, bD, bE, ah, ar, bF, iv, bG, dK, iw, dL, dM int32
	var dN, dO, dP, bH, ix, iy, iz, iA, iB, dQ, dR, dS, as, bI, bJ, dT int32
	var bK, iC, iD, iE, dU, dV, dW, at, au, bL, iF, iG, dX, iH, iI, iJ int32
	var iK, d, bM, e, dY, iL, iM, aO, dZ, d0, iN, iO, iP, d1, iQ, iR int32
	var iS, H, av, w, T, iT, aw, d2, iU, r, d3, d4, iV, iW, d5, d6 int32
	var iX, iY, iZ, i0, ax, i1, i2, i3, i4, aP, i5, bN, i6, d7, d8, bO int32
	var d9, i7, ea, i8, eb, i9, ec, ja, jb, jc, jd, je, jf, jg, ed, jh int32
	var ee, ef, eg, ji, eh, ay, jj, I, jk, aQ, bP, bQ, bR, jl, bS, jm int32
	var jn, aR, bT, jo, jp, ei, jq, jr, bU, aS, aT, js, bV, x, aU, jt int32
	var ju, ej, jv, jw, jx, jy, jz, jA, bW, ek, el, em, en, eo, ep, eq int32
	var er, aV, aW, jB, l, D, jC, es, jD, bX, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, bY, jS, jT, jU, jV, jW, y, et int32
	var eu, jX, bZ, jY, ev, ew, jZ, ex, j0, j1, ey, ez, j2, eA, eB, j3 int32
	var eC, j4, j5, eD, eE, j6, j7, b0, j8, aX, aY, j9, o, eF, eG, ka int32
	var b1, b2, kb, eH, ai, kc, kd, ke, aZ, eI, kf, kg, kh, ki, b3, kj int32
	var eJ, eK, kk, eL, kl, km, kn, eM, eN, ko, eO, kp, kq, kr, a0, b4 int32
	var b5, eP, b6, aj, eQ, ks, eR, eS, kt, eT, ku, kv, b7, b8, kw, eU int32
	var eV, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, b9, eW, kH, a1, kI int32
	var kJ, kK, ca, eX, kL, a2, eY, kM, kN, eZ, kO, z, J, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, e0, kZ, K, k0, s, e1, k1, k2, k3 int32
	var k4, k5, k6, a3, e2, k7, k8, k9, la, cb, lb, e3, e4, lc, e5, ld int32
	var le, e6, a4, lf, e7, lg, e8, lh, e9, fa, li, fb, lj, lk, fc, fd int32
	var fe, ll, lm, ln, lo, cc, lp, lq, a5, ff, cd, fg, fh, ak, lr, fi int32
	var ls, a6, lt, lu, fj, lv, lw, lx, fk, ly, lz, lA, fl, lB, lC, ce int32
	var fm, cf, fn, lD, fo, lE, lF, fp, fq, lG, a7, cg, lH, lI, L, lJ int32
	var lK, lL, ch, lM, lN, fr, lO, lP, fs, U, ft, lQ, fu, fv, lR, fw int32
	var fx, lS, fy, lT, lU, lV, lW, lX, ci, al, fz, lY, E, fA, lZ, l3 int32
	var fB, l4, fC, V, fD, l5, fE, fF, l6, fG, fH, l7, fI, l8, l9, ma int32
	var cj, mb, mc, fJ, md, me, fK, mf, mg, ck, mh, mi, mj, mk, ml, cl int32
	var mm, W, mn, u, mo, mp, mq, mr, ms, mt, mu, cm, mv, fL, fM, mw int32
	var fN, mx, my, fO, cn, fP, fQ, mz, fR, mA, fS, fT, mB, fU, mC, mD int32
	var fV, fW, fX, mE, mF, co, mG, mH, fY, mI, az, mJ, fZ, mK, mL, cp int32
	var mM, mN, mO, f0, X, cq, f1, mP, q, cr, mQ, mR, aA, f2, cs, mS int32
	var ct, cu, cv, f3, mT, mU, f4, f5, f6, f7, f8, aB, f9, mV, mW, mX int32
	var mY, cw, mZ, ga, gb, m0, gc, m1, m2, a8, m3, gd, ge, m4, gf, m5 int32
	var m6, cx, m7, gg, gh, m8, gi, m9, na, nb, gj, gk, nc, gl, nd, ne int32
	var cy, gm, cz, cA, a9, nf, gn, gp, ng, gq, nh, ni, gr, gs, nj, gt int32
	var gu, nk, nl, nm, nn, cB, no, gv, gw, np, am, cC, cD, gx, nq, gy int32
	var nr, ns, cE, ba, bb, gz, nt, v, nu, gA, nv, gB, nw, gC, nx, ny int32
	var nz, nA, nB, nC, cF, nD, nE, nF, gD, nG, gE, cG, gF, nH, N, nI int32
	var n, nJ, nK, nL, cH, cI, nM, aC, cJ, bc, gG, nN, nO, nP, nQ, cK int32
	var nR, gH, gI, nS, gJ, nT, nU, bd, nV, gK, gL, nW, gM, nX, nY, nZ int32
	var gN, gO, n0, gP, n1, n2, gQ, gR, A, gS, gT, cL, n3, n4, n5, n6 int32
	var cM, gU, n7, B, n8, gV, n9, gW, oa, gX, ob, gY, oc, gZ, od, g0 int32
	var g1, oe, g2, of, og, oh, oi, cN, cO, g3, g4, g5, g6, oj, ok, g7 int32
	var ol, om, on, g8, cP, an, g9, G, cQ, oo, op, oq, or, os, cR, cS int32
	var ot, ou, ov, ow, ha, ox, oy, oz, hb, aD, hc, oA, oB, oC, aE, oD int32
	var oE, oF, oG, hd, oH, oI, oJ, cT, Y, oK, cU, cV, he, hf, cW, cX int32
	var be, cY, oL, oM, cZ, oN, oO, bf, oP, oQ, oR, oS, Z, c0, c1, aF int32
	var oT, oU, oV, hg, hh, oW, oX, oY, oZ, o0, bg, o1, o2, o3, o4, o5 int32
	var o6, c2, aa, o7, c3, c4, hi, hj, aG, hk, o8, hl, hm, aH, o9, pa int32
	var pb, pc, pd, pe, bh, pf, pg, ph, pi, pj, bi, pk, pl, pm, pn, po int32
	var pp, pq, pr, ps, pt, pu, pv, pw, px, O, py, aI, pz, hn, ho, c5 int32
	var hp, c6, hq, pA, c7, pB, pC, pD, pE, pF, pG, pH int32
	var hr, pI int64
	var hs, ht float64
	P = 0
	hu = m.G0
	c = hu - 2288
	m.G0 = c
	c8 = l0 + 2064
	c9 = l0 + 6200
	ab = l0 + 4112
	ac = l0 + 3088
	ad = l0 + 12
	da = -1
	db = P
	dc = P
	dd = P
	de = P
	df = P
	dg = P
	dh = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if da != 1 {
		goto O
	}
	dm = db
	f = dc
	g = dd
	j = de
	h = df
	i = dg
	k = dh
P:
	if dm != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hF = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn14567(m, hF, l1, 9488, 9489)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bm != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	do = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if do != 0 {
		goto T
	}
U:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dp != 0 {
		goto V
	}
W:
	du = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch du {
	case 0:
		goto t
	case 1, 2, 3, 4:
		goto X
	default:
		dv = 0
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aL != 0 {
		goto Z
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hX = *(*int32)(unsafe.Add(a, uint32(c)+188))
	af = *(*int32)(unsafe.Add(a, uint32(c)+184))
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
	hs = float64(0.0254)
	ht = float64(0.5)
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	h0 = 1
	bp = 0
	if base.B2i32(hX == bp)|base.B2i32(af == bp) == bp {
		goto aa
	}
ab:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if h2 == 0 {
		goto ac
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	dA = base.B2i32(id != 0)
	dB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if ie != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	dE = 0
	m.StepsLeft = b - 1
	Fn14568(m, dC, dB, g, f, 8, 2, dA, dE, dE)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ag = j
u:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if ii != 0 {
		goto ae
	}
af:
	bx = 0
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if bx < dH {
		goto ag
	}
	by = bx
ah:
	bz = by
	bA = h
	bB = c9
	aq = bx
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz != 0 {
		goto aj
	}
	if aq != 0 {
		goto ak
	}
al:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if iB != 0 {
		goto am
	}
	dV = 0
	if dV < ag {
		goto an
	}
	dW = dV
ao:
	at = c + 192
	au = c8
	bL = dW
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL == 0 {
		goto v
	}
	iF = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*uint8)(unsafe.Add(a, uint32(at+2))) = uint8(iF)
	iG = *(*int32)(unsafe.Add(a, uint32(au-2048)))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(iG)
	dX = 1
	iH = *(*int32)(unsafe.Add(a, uint32(au-1024)))
	*(*uint8)(unsafe.Add(a, uint32(at+dX))) = uint8(iH)
	at = at + 3
	au = au + 4
	bL = bL - dX
	goto ap
aq:
	m.G0 = c + 2288
	m.StepsLeft = b
	return aI
a:
	pz = int32(m.ExcTag)
	pI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if pz == 0 {
		goto ar
	}
	m.ExcPending = 1
as:
	m.StepsLeft = b
	return 0
e:
	goto aq
O:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = hv
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bj
	bk = 1
	if base.B2i32(R == bj)|base.B2i32(Q == bj) != 0 {
		aI = bk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	t = Fn14654(m, c+12)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if t != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = t
	if t == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	di = Fn14655(m, t)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = di
	if di == 0 {
		goto aw
	}
	dj = c + 12
	dk = c + 8
	dl = 0
	if 0|base.B2i32(dk == dl) == dl {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int64)(unsafe.Add(a, uint32(t)+292)) = -4294959104
	*(*int64)(unsafe.Add(a, uint32(t)+308)) = 4294967304
	hr = 64424509448
	*(*int64)(unsafe.Add(a, uint32(t)+300)) = hr
	*(*int64)(unsafe.Add(a, uint32(t)+328)) = 8
	*(*int32)(unsafe.Add(a, uint32(t)+316)) = -1
	*(*int64)(unsafe.Add(a, uint32(t)+320)) = hr
	hx = *(*int32)(unsafe.Add(a, uint32(t)+220))
	*(*int32)(unsafe.Add(a, uint32(t)+220)) = hx | 2097152
	bl = 0
	m.StepsLeft = b - 1
	Fn14567(m, t, bl, bl, bl)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn14452(m, 8958641, 0)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	aI = bk
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn14452(m, 8958591, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = R
	m.StepsLeft = b - 1
	Fn14588(m, c+188, 0)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	aI = bk
	goto e
ay:
	dm = 0
	f = Q
	g = R
	j = ae
	h = ac
	i = ad
	k = ab
	goto P
ax:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	goto ay
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn14452(m, 8966534, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn14588(m, c+188, c+184)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aI = 1
	goto e
R:
	dn = 2147483647
	*(*int32)(unsafe.Add(a, uint32(bm)+784)) = dn
	*(*int32)(unsafe.Add(a, uint32(bm)+780)) = dn
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(do)+296)) = hH
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	ao = dp << 3 & 248
	p = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if p != 0 {
		goto az
	}
aA:
	goto W
az:
	dq = 8
	switch ao & 255 {
	case 0:
		S = dq
		goto c
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5, 6, 7:
		goto aF
	default:
	}
	S = ao
c:
	*(*uint8)(unsafe.Add(a, uint32(p)+438)) = uint8(S)
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+396))
	if hJ == 0 {
		aK = ao
		goto o
	}
	hK = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if hK == 1 {
		goto aG
	}
	bn = ao
aH:
	hL = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if hL == 1 {
		goto aI
	}
	ap = bn
aJ:
	if ap&224 == 0 {
		F = ap
		goto w
	}
	hM = *(*int32)(unsafe.Add(a, uint32(p)+392))
	if hM != 0 {
		F = ap
		goto w
	}
	m.StepsLeft = b - 1
	Fn14560(m, p, 8430195)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	F = ap & -225
w:
	dr = *(*int32)(unsafe.Add(a, uint32(p)+360))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+441)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+444)))
	bo = hO * hP
	if 8 <= uint32(bo) {
		goto aK
	}
	ds = int32(uint32(bo*dr+7) >> 3)
aL:
	dt = ds + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+400))
	if hQ == 0 {
		goto aM
	}
aN:
	aJ = 1
	if uint32(int32(uint32(F)>>4)&aJ+int32(uint32(F)>>5)&aJ+int32(uint32(F)>>6)&aJ+int32(uint32(F)>>7)&aJ) < 2 {
		aK = F
		goto o
	}
	hT = *(*int32)(unsafe.Add(a, uint32(p)+404))
	if hT != 0 {
		aK = F
		goto o
	}
	m.StepsLeft = b - 1
	hU = Fn14548(m, p, dt)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+404)) = hU
	aK = F
o:
	*(*uint8)(unsafe.Add(a, uint32(p)+438)) = uint8(aK)
	goto aA
aE:
	S = 128
	goto c
aD:
	S = 64
	goto c
aC:
	S = 32
	goto c
aB:
	S = 16
	goto c
aF:
	m.StepsLeft = b - 1
	Fn14561(m, p, 8896904)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	S = dq
	goto c
aG:
	bn = ao & -225
	goto aH
aI:
	ap = bn & -209
	goto aJ
aK:
	ds = dr * int32(uint32(bo)>>3)
	goto aL
aM:
	m.StepsLeft = b - 1
	hR = Fn14548(m, p, dt)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+400)) = hR
	goto aN
X:
	dv = du
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(aL)+312)) = dv
	hW = *(*int32)(unsafe.Add(a, uint32(aL)+220))
	*(*int32)(unsafe.Add(a, uint32(aL)+220)) = hW | 1
	goto t
aa:
	*(*uint8)(unsafe.Add(a, uint32(af)+160)) = uint8(h0)
	*(*int32)(unsafe.Add(a, uint32(af)+156)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(hZ), hs), ht))
	*(*int32)(unsafe.Add(a, uint32(af)+152)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(hY), hs), ht))
	h1 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = h1 | 128
	goto ab
b:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn14588(m, c+188, c+184)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	aI = O
	goto e
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if h3 < aM {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = -1
x:
	aN = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 1024 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c+1232+aN))) = -1
	aN = aN + 4
	goto aQ
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if h4 < 0 {
		goto x
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	h6 = *(*int32)(unsafe.Add(a, uint32(h+h5<<2)))
	if h6 == 0 {
		goto x
	}
	goto aP
aR:
	bq = 0
	if bq < aM {
		goto aS
	}
	dw = bq
aT:
	br = dw
	C = bq
	bs = h
	bt = c + 1232
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br != 0 {
		goto aV
	}
	if C == 0 {
		goto aW
	}
	if C < aM {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if C < 3 {
		bu = 1
		goto y
	}
	if uint32(C) < 5 {
		bu = 2
		goto y
	}
	if uint32(C) < 17 {
		goto aZ
	}
	dz = 8
a0:
	bu = dz
y:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	bv = 0
	m.StepsLeft = b - 1
	Fn14568(m, h9, ia, g, f, bu, 3, base.B2i32(ib != bv), bv, bv)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ag = C
	goto u
aS:
	dw = aM
	goto aT
aV:
	h7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if h7 == 0 {
		goto a1
	}
	dx = C
a2:
	dy = 4
	br = br - 1
	C = dx
	bs = bs + dy
	bt = bt + dy
	goto aU
a1:
	*(*int32)(unsafe.Add(a, uint32(bt))) = C
	dx = C + 1
	goto a2
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn14452(m, 8970059, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	O = 1
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 1
	goto aY
aZ:
	dz = 4
	goto a0
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	dD = 0
	m.StepsLeft = b - 1
	Fn14568(m, dC, dB, g, f, 8, 6, dA, dD, dD)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ag = j
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	d = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bM = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if base.B2i32(d == bM)|base.B2i32(e == bM) == bM {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	aE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aE == 0 {
		goto z
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+440)))
	if 7 < uint32(oD) {
		goto z
	}
	oE = 8
	*(*uint8)(unsafe.Add(a, uint32(aE)+441)) = uint8(oE)
	oF = *(*int32)(unsafe.Add(a, uint32(aE)+224))
	*(*int32)(unsafe.Add(a, uint32(aE)+224)) = oF | 4
z:
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if oG != 0 {
		goto a5
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if o4 != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pq = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pr = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn14587(m, pq, pr)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pt = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn14586(m, pt, pu)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
A:
	O = 0
	goto b
ae:
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if ij != 0 {
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if ik < 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	dF = 255
	il = bw & dF
	*(*uint16)(unsafe.Add(a, uint32(c)+972)) = uint16(il)
	im = int32(uint32(bw&65280) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(c)+970)) = uint16(im)
	in = int32(uint32(bw)>>16) & dF
	*(*uint16)(unsafe.Add(a, uint32(c)+968)) = uint16(in)
	io = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+184))
	dG = 0
	m.StepsLeft = b - 1
	Fn14572(m, io, ip, dG, dG, c+966)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if ir != 0 {
		goto f
	}
	goto af
ag:
	by = dH
	goto ah
aj:
	is = *(*int32)(unsafe.Add(a, uint32(bA)))
	if is == 0 {
		goto a7
	}
	dI = aq
a8:
	dJ = 4
	bz = bz - 1
	bA = bA + dJ
	bB = bB + dJ
	aq = dI
	goto ai
a7:
	it = *(*int32)(unsafe.Add(a, uint32(bB)))
	dI = aq + base.B2i32(it != 0)
	goto a8
ak:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if iu == 0 {
		goto a9
	}
ba:
	bC = h
	bD = c + 1232
	bE = c9
	ah = 0
	ar = ag - 1
	bF = by
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	ix = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn14572(m, ix, iy, c+976, aq, 0)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if iA != 0 {
		goto f
	}
	goto al
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 1
	goto ba
bc:
	iv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if iv == 0 {
		goto bd
	}
	dO = ah
	dP = ar
be:
	bH = 4
	bC = bC + bH
	bD = bD + bH
	bE = bE + bH
	ah = dO
	ar = dP
	bF = bF - 1
	goto bb
bd:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bG != 0 {
		goto bf
	}
	dL = ar
	dM = ah
	dN = ar - 1
bg:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dL
	dO = dM
	dP = dN
	goto be
bf:
	dK = 1
	iw = bG<<(uint(dK)%32) + int32(uint32(bG)>>6) ^ -1
	*(*uint8)(unsafe.Add(a, uint32(c+976+ah))) = uint8(iw)
	dL = ah
	dM = ah + dK
	dN = ar
	goto bg
v:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	iI = *(*int32)(unsafe.Add(a, uint32(c)+188))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn14570(m, iI, iJ, c+192, ag)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto f
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	dR = 0
	if dR < dQ {
		goto bh
	}
	dS = dR
bi:
	as = c8
	bI = dS
	bJ = c + 1232
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI == 0 {
		goto v
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 0 <= dT {
		goto bk
	}
bl:
	dU = 4
	as = as + dU
	bI = bI - 1
	bJ = bJ + dU
	goto bj
bh:
	dS = dQ
	goto bi
bk:
	bK = c + 192 + dT*3
	iC = *(*int32)(unsafe.Add(a, uint32(as-2048)))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(iC)
	iD = *(*int32)(unsafe.Add(a, uint32(as-1024)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+1)) = uint8(iD)
	iE = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*uint8)(unsafe.Add(a, uint32(bK)+2)) = uint8(iE)
	goto bl
an:
	dW = ag
	goto ao
bm:
	m.StepsLeft = b - 1
	Fn14552(m, d, 8499451)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	dY = 0
	if base.B2i32(d == dY)|base.B2i32(e == dY) != 0 {
		goto p
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if iL&4 != 0 {
		goto p
	}
	iM = m.G0
	aO = iM - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 18
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 727905341920923785
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+445)))
	d0 = 8
	m.StepsLeft = b - 1
	Fn14564(m, d, dZ+(aO+d0), d0-dZ)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+445)))
	if uint32(iO) <= 2 {
		goto bn
	}
bo:
	d1 = 16
	m.G0 = aO + d1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if iQ&d1 == 0 {
		goto B
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if iR == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn14554(m, d, 8595021)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 0
B:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	iU = m.G0
	r = iU - 16
	m.G0 = r
	switch T {
	case 0:
		goto bp
	default:
	case 2:
		goto bq
	case 3:
		goto br
	case 4:
		goto bs
	case 6:
		goto bt
	}
	m.StepsLeft = b - 1
	Fn14552(m, d, 8745861)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e0&8 != 0 {
		goto bu
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if lo == 3 {
		goto bm
	}
	cc = e0
bv:
	if cc&16 != 0 {
		goto bw
	}
	ci = cc
bx:
	if ci&32 != 0 {
		goto by
	}
	ck = ci
bz:
	if ck&65536 != 0 {
		goto bA
	}
	cl = ck
bB:
	if cl&64 != 0 {
		goto bC
	}
	co = cl
bD:
	if co&256 != 0 {
		goto bE
	}
	cp = co
bF:
	if cp&1024 != 0 {
		goto bG
	}
	cB = cp
bH:
	if cB&16384 != 0 {
		goto bI
	}
	cE = cB
bJ:
	if cE&128 != 0 {
		goto bK
	}
	cF = cE
bL:
	if cF&512 != 0 {
		goto bM
	}
	gD = cF
bN:
	if gD&8192 == 0 {
		goto q
	}
	nG = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if nG <= 0 {
		goto q
	}
	gE = 0
	cG = gE
	gF = gE
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nH = *(*int32)(unsafe.Add(a, uint32(e)+212))
	N = nH + cG
	nI = m.G0
	n = nI - 112
	m.G0 = n
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	nK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	nL = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = n + 16
	m.StepsLeft = b - 1
	cI = Fn14574(m, d, nL, cH)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if cI != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn14552(m, d, 8708328)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = iP | 4096
	goto bo
g:
	*(*uint8)(unsafe.Add(a, uint32(d)+443)) = uint8(ax)
	if iT != 0 {
		goto bQ
	}
bR:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if i2&4 == 0 {
		goto C
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if i3&16 != 0 {
		goto C
	}
	if aw == 0 {
		aP = aw
		goto D
	}
	if base.B2i32(T&-5 != 2)|base.B2i32(aw != 64) != 0 {
		goto E
	}
	aP = aw
D:
	if 2 <= uint32(d2) {
		goto bS
	}
	bN = d2
bT:
	*(*uint8)(unsafe.Add(a, uint32(d)+439)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+440)) = uint8(w)
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+776)) = uint8(i6)
	*(*uint8)(unsafe.Add(a, uint32(d)+748)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(d)+436)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = H
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+443)))
	d8 = d7 * w
	*(*uint8)(unsafe.Add(a, uint32(d)+442)) = uint8(d8)
	*(*uint8)(unsafe.Add(a, uint32(d)+444)) = uint8(d7)
	*(*uint8)(unsafe.Add(a, uint32(d)+441)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = H
	bO = d8 & 255
	if 8 <= uint32(bO) {
		goto bU
	}
	d9 = int32(uint32(H*bO+7) >> 3)
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = d9
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(r)+14)) = uint8(aP)
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(i7)
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(r)+6)) = uint8(H)
	ea = 8
	i8 = int32(uint32(H) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(i8)
	eb = 16
	i9 = int32(uint32(H) >> (uint(eb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(i9)
	ec = 24
	ja = int32(uint32(H) >> (uint(ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(ja)
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(av)
	jb = int32(uint32(av) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+9)) = uint8(jb)
	jc = int32(uint32(av) >> (uint(eb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(jc)
	jd = int32(uint32(av) >> (uint(ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(jd)
	m.StepsLeft = b - 1
	Fn14589(m, d, 1229472850, r+3, 13)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+438)))
	if jf == 0 {
		goto bW
	}
bX:
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = eg
	m.G0 = r + 16
	m.StepsLeft = b - 1
	Fn14585(m, d, e, eg)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eh&2 != 0 {
		goto bY
	}
	bU = eh
bZ:
	if bU&262144 != 0 {
		goto b0
	}
	bW = bU
b1:
	if bW&524288 != 0 {
		goto b2
	}
	bY = bW
b3:
	if bY&131072 != 0 {
		goto b4
	}
	b0 = bY
b5:
	if b0&4096 != 0 {
		goto b6
	}
	b9 = b0
b7:
	if b9&2048 != 0 {
		goto b8
	}
	ca = b9
b9:
	if ca&1 != 0 {
		goto ca
	}
	eZ = ca
cb:
	if eZ&4 != 0 {
		goto cc
	}
cd:
	kY = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = kY | 1024
	goto p
bt:
	switch w - 8 {
	case 0, 8:
		ax = 4
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn14552(m, d, 8686512)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	switch w - 8 {
	case 0, 8:
		ax = 2
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn14552(m, d, 8686436)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	d5 = 1
	if w&15 != 0 {
		goto ce
	}
	d6 = 0
cf:
	if d6 != 0 {
		ax = d5
		goto g
	}
	m.StepsLeft = b - 1
	Fn14552(m, d, 8686399)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	switch w - 8 {
	case 0, 8:
		ax = 3
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn14552(m, d, 8686480)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	d3 = 1
	if w&31 != 0 {
		goto cg
	}
	d4 = 0
ch:
	if d4 != 0 {
		ax = d3
		goto g
	}
	m.StepsLeft = b - 1
	Fn14552(m, d, 8686328)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	d4 = base.B2i32(base.I32_popcnt(w) == d3)
	goto ch
ce:
	d6 = base.B2i32(base.I32_popcnt(w) == d5)
	goto cf
bQ:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8745961)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto bR
F:
	aP = 0
	goto D
E:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8745896)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto F
C:
	if aw == 0 {
		goto F
	}
	goto E
bS:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8745996)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bN = 1
	goto bT
bU:
	d9 = int32(uint32(bO)>>3) * H
	goto bV
bW:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if jg != 3 {
		goto ci
	}
	ef = 8
cj:
	*(*uint8)(unsafe.Add(a, uint32(d)+438)) = uint8(ef)
	goto bX
ci:
	ed = 8
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if uint32(jh) < uint32(ed) {
		goto ck
	}
	ee = -8
cl:
	ef = ee
	goto cj
ck:
	ee = ed
	goto cl
bY:
	ay = e + 108
	jj = m.G0
	I = jj - 16
	m.G0 = I
	if T&2 != 0 {
		goto cm
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	if bS != 0 {
		goto cn
	}
co:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8745764)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
r:
	m.G0 = I + 16
	jr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = jr
	goto bZ
G:
	if T&4 != 0 {
		goto cp
	}
	ei = aR
cq:
	m.StepsLeft = b - 1
	Fn14589(m, d, 1933723988, I+12, ei)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto r
cm:
	if T != 3 {
		goto cr
	}
	aQ = 8
cs:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(bP == 0)|base.B2i32(uint32(aQ) < uint32(bP)) != 0 {
		goto s
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if base.B2i32(bQ == 0)|base.B2i32(uint32(aQ) < uint32(bQ)) != 0 {
		goto s
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if bR == 0 {
		goto s
	}
	if uint32(bR) <= uint32(aQ) {
		goto ct
	}
s:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8745764)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto r
cr:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	aQ = jk
	goto cs
ct:
	*(*uint8)(unsafe.Add(a, uint32(I)+14)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(I)+13)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(bP)
	aR = 3
	goto G
cu:
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(bS)
	aR = 1
	goto G
cn:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	if uint32(bS) <= uint32(jm) {
		goto cu
	}
	goto co
cp:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if bT != 0 {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8745764)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto r
cx:
	*(*uint8)(unsafe.Add(a, uint32(I+12+aR))) = uint8(bT)
	ei = aR + 1
	goto cq
cv:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+441)))
	if uint32(bT) <= uint32(jo) {
		goto cx
	}
	goto cw
b0:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	js = m.G0
	bV = 16
	x = js - bV
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(aT)
	aU = 8
	jt = int32(uint32(aT) >> (uint(aU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+14)) = uint8(jt)
	ju = int32(uint32(aT) >> (uint(bV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+13)) = uint8(ju)
	ej = 24
	jv = int32(uint32(aT) >> (uint(ej) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(jv)
	*(*uint8)(unsafe.Add(a, uint32(x)+11)) = uint8(aS)
	jw = int32(uint32(aS) >> (uint(aU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(jw)
	jx = int32(uint32(aS) >> (uint(bV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+9)) = uint8(jx)
	jy = int32(uint32(aS) >> (uint(ej) % 32))
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(jy)
	m.StepsLeft = b - 1
	Fn14589(m, d, 1665944649, x+aU, aU)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.G0 = x + 16
	jA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bW = jA
	goto b1
b2:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(e)+66)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(e)+70)))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+72)))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(e)+74)))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+76)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(e)+78)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+84))
	jB = m.G0
	l = jB - 32
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+23)) = uint8(aW)
	D = 8
	jC = int32(uint32(aW) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+22)) = uint8(jC)
	es = 16
	jD = int32(uint32(aW) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+21)) = uint8(jD)
	bX = 24
	jE = int32(uint32(aW) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(jE)
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(aV)
	jF = int32(uint32(aV) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(jF)
	jG = int32(uint32(aV) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(jG)
	jH = int32(uint32(aV) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(jH)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(er)
	jI = int32(uint32(er) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+14)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(l)+13)) = uint8(eq)
	jJ = int32(uint32(eq) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(jJ)
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(ep)
	jK = int32(uint32(ep) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(jK)
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(eo)
	jL = int32(uint32(eo) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(jL)
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(en)
	jM = int32(uint32(en) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(jM)
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(em)
	jN = int32(uint32(em) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(jN)
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(el)
	jO = int32(uint32(el) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(jO)
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ek)
	jP = int32(uint32(ek) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(jP)
	m.StepsLeft = b - 1
	Fn14589(m, d, 1833190230, l, bX)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.G0 = l + 32
	jR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bY = jR
	goto b3
b4:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	jW = m.G0
	y = jW - 16
	m.G0 = y
	if d != 0 {
		goto cy
	}
cz:
	m.G0 = y + 16
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b0 = j7
	goto b5
cy:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 5783547036091547648
	et = 8
	eu = y + et
	m.StepsLeft = b - 1
	Fn14564(m, d, eu, et)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1665745744
	bZ = 0
	m.StepsLeft = b - 1
	jY = Fn2123(m, bZ, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = jY
	ev = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ew = 768
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if jZ&32 != 0 {
		goto cA
	}
	ex = base.B2i32(ev&2048 == 0)
cB:
	if ex == 0 {
		goto cC
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	j1 = Fn2123(m, j0, y+12, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = j1
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	*(*uint8)(unsafe.Add(a, uint32(y)+7)) = uint8(jV)
	*(*uint8)(unsafe.Add(a, uint32(y)+6)) = uint8(jU)
	*(*uint8)(unsafe.Add(a, uint32(y)+5)) = uint8(jT)
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(jS)
	ey = 4
	ez = y + ey
	m.StepsLeft = b - 1
	Fn14564(m, d, ez, ey)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eB = 768
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if j3&32 != 0 {
		goto cD
	}
	eC = base.B2i32(eA&2048 == 0)
cE:
	if eC == 0 {
		goto cF
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	j5 = Fn2123(m, j4, ez, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = j5
cF:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	eD = *(*int32)(unsafe.Add(a, uint32(d)+416))
	eE = 16711935
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = base.I32_rotr(eD&eE, int32(8)) | base.I32_rotr(eD, int32(24))&eE
	m.StepsLeft = b - 1
	Fn14564(m, d, eu, 4)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto cz
cA:
	ex = base.B2i32(ev&ew != ew)
	goto cB
cD:
	eC = base.B2i32(eA&eB != eB)
	goto cE
b6:
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	j9 = m.G0
	o = j9 - 1136
	m.G0 = o
	if aX != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn14552(m, d, 8606284)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = kG
	goto b7
cI:
	m.StepsLeft = b - 1
	Fn14552(m, d, 8771786)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	kD = *(*int32)(unsafe.Add(a, uint32(d)+256))
	m.StepsLeft = b - 1
	Fn14552(m, d, kD)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	m.StepsLeft = b - 1
	Fn14552(m, d, 8708350)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	m.StepsLeft = b - 1
	Fn14552(m, d, 8915832)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	m.StepsLeft = b - 1
	Fn14552(m, d, 8805634)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	Fn14552(m, d, 8429048)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	if uint32(aY) <= 131 {
		goto cN
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aX)))
	eG = 16711935
	if base.I32_rotr(eF&eG, int32(8))|base.I32_rotr(eF, int32(24))&eG != aY {
		goto cM
	}
	if aY&3 != 0 {
		goto cO
	}
cP:
	b1 = o + 1040
	m.StepsLeft = b - 1
	b2 = Fn14574(m, d, j8, b1)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if b2 == 0 {
		goto cK
	}
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b2+1041))) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aX
	ai = b2 + 2
	m.StepsLeft = b - 1
	kc = Fn14593(m, d, 1766015824, o+4, ai)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 0 {
		goto cJ
	}
	if d == 0 {
		goto j
	}
	ke = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(o)+1132)) = 1346585449
	aZ = ai + ke
	*(*uint8)(unsafe.Add(a, uint32(o)+1131)) = uint8(aZ)
	eI = 8
	kf = int32(uint32(aZ) >> (uint(eI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o)+1130)) = uint8(kf)
	kg = int32(uint32(aZ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(o)+1129)) = uint8(kg)
	kh = int32(uint32(aZ) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o)+1128)) = uint8(kh)
	m.StepsLeft = b - 1
	Fn14564(m, d, o+1128, eI)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1766015824
	b3 = 0
	m.StepsLeft = b - 1
	kj = Fn2123(m, b3, b3, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kj
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eK = 768
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kk&32 != 0 {
		goto cQ
	}
	eL = base.B2i32(eJ&2048 == 0)
cR:
	if eL == 0 {
		goto cS
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	km = Fn2123(m, kl, o+1132, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = km
cS:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if ai == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn14564(m, d, b1, ai)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if ai == 0 {
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eN = 768
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if ko&32 != 0 {
		goto cT
	}
	eO = base.B2i32(eM&2048 == 0)
cU:
	if eO == 0 {
		goto j
	}
	kp = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kq = Fn2123(m, kp, b1, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kq
j:
	kr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a0 = kr
	b4 = 1024
	b5 = o + 16
	eP = d + 288
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if uint32(b4) < uint32(a0) {
		goto cW
	}
	aj = a0
cX:
	eQ = 0
	if base.B2i32(d == 0)|base.B2i32(aj == eQ) == eQ {
		goto cY
	}
cZ:
	b7 = a0 - aj
	b8 = 0
	if base.B2i32(b7 == b8)|base.B2i32(b6 == b8) == b8 {
		goto c0
	}
	if b7 != 0 {
		goto cI
	}
	if d != 0 {
		goto c1
	}
c2:
	m.G0 = o + 1136
	goto cH
cO:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if 4 <= uint32(ka) {
		goto cL
	}
	goto cP
cQ:
	eL = base.B2i32(eJ&eK != eK)
	goto cR
cT:
	eO = base.B2i32(eM&eN != eN)
	goto cU
cW:
	aj = b4
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn14564(m, d, b5, aj)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if aj == 0 {
		goto H
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+220))
	eS = 768
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if kt&32 != 0 {
		goto c3
	}
	eT = base.B2i32(eR&2048 == 0)
c4:
	if eT == 0 {
		goto H
	}
	ku = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	kv = Fn2123(m, ku, b5, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = kv
H:
	goto cZ
c3:
	eT = base.B2i32(eR&eS != eS)
	goto c4
c0:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+292))
	a0 = b7
	b4 = kw
	b5 = b6 + 4
	eP = b6
	goto cV
c1:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	eU = *(*int32)(unsafe.Add(a, uint32(d)+416))
	eV = 16711935
	*(*int32)(unsafe.Add(a, uint32(o)+1128)) = base.I32_rotr(eU&eV, int32(8)) | base.I32_rotr(eU, int32(24))&eV
	m.StepsLeft = b - 1
	Fn14564(m, d, o+1128, 4)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	goto c2
b8:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+272))
	kH = m.G0
	a1 = kH - 16
	m.G0 = a1
	if 4 <= eW {
		goto c5
	}
c6:
	*(*uint8)(unsafe.Add(a, uint32(a1)+15)) = uint8(eW)
	m.StepsLeft = b - 1
	Fn14589(m, d, 1934772034, a1+15, 1)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	m.G0 = a1 + 16
	kK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ca = kK
	goto b9
c5:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8745241)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	goto c6
ca:
	eX = *(*int32)(unsafe.Add(a, uint32(e)+268))
	kL = m.G0
	a2 = kL - 16
	m.G0 = a2
	eY = 16711935
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = base.I32_rotr(eX, int32(24))&eY | base.I32_rotr(eX&eY, int32(8))
	m.StepsLeft = b - 1
	Fn14589(m, d, 1732332865, a2+12, 4)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	m.G0 = a2 + 16
	kN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eZ = kN
	goto cb
cc:
	kO = m.G0
	z = kO - 32
	m.G0 = z
	J = e + 236
	kP = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	Fn10174(m, z, kP)
	a = m.M
	b = m.StepsLeft
	kQ = *(*int32)(unsafe.Add(a, uint32(J)+28))
	m.StepsLeft = b - 1
	Fn10174(m, z|4, kQ)
	a = m.M
	b = m.StepsLeft
	kR = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn10174(m, z|8, kR)
	a = m.M
	b = m.StepsLeft
	kS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn10174(m, z|12, kS)
	a = m.M
	b = m.StepsLeft
	kT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	Fn10174(m, z+16, kT)
	a = m.M
	b = m.StepsLeft
	kU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = b - 1
	Fn10174(m, z+20, kU)
	a = m.M
	b = m.StepsLeft
	kV = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	Fn10174(m, z+24, kV)
	a = m.M
	b = m.StepsLeft
	kW = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	Fn10174(m, z+28, kW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn14589(m, d, 1665684045, z, 32)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	m.G0 = z + 32
	goto cd
bu:
	kZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	k0 = m.G0
	s = k0 - 16
	m.G0 = s
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if e1 == 3 {
		goto c7
	}
	if uint32(K) <= 256 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8646418)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
I:
	m.G0 = s + 16
	ln = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = ln
	goto bv
J:
	*(*uint16)(unsafe.Add(a, uint32(d)+424)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1163152464
	a3 = K * 3
	*(*uint8)(unsafe.Add(a, uint32(s)+7)) = uint8(a3)
	e2 = 8
	k7 = int32(uint32(a3) >> (uint(e2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(k7)
	k8 = int32(uint32(a3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(k8)
	k9 = int32(uint32(a3) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(k9)
	m.StepsLeft = b - 1
	Fn14564(m, d, s+4, e2)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1347179589
	cb = 0
	m.StepsLeft = b - 1
	lb = Fn2123(m, cb, cb, cb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = lb
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	e4 = 768
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if lc&32 != 0 {
		goto da
	}
	e5 = base.B2i32(e3&2048 == 0)
db:
	if e5 == 0 {
		goto dc
	}
	ld = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	le = Fn2123(m, ld, s+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = le
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if K != 0 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	fd = *(*int32)(unsafe.Add(a, uint32(d)+416))
	fe = 16711935
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = base.I32_rotr(fd&fe, int32(8)) | base.I32_rotr(fd, int32(24))&fe
	m.StepsLeft = b - 1
	Fn14564(m, d, s+12, 4)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = lm | 2
	goto I
c7:
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if k1&1|K != 0 {
		goto df
	}
dg:
	m.StepsLeft = b - 1
	Fn14552(m, d, 8646418)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if uint32(K) <= uint32(int32(1)<<(uint(k2)%32)) {
		goto J
	}
	goto dg
dh:
	if e1&2 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn14554(m, d, 8816769)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto I
c8:
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if k4&1|K != 0 {
		goto dh
	}
	goto c9
da:
	e5 = base.B2i32(e3&e4 != e4)
	goto db
dd:
	e6 = K
	a4 = kZ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(lf)
	e7 = 1
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(a4+e7))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(lg)
	e8 = s + e7
	m.StepsLeft = b - 1
	Fn14564(m, d, e8, 3)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fa = 768
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if li&32 != 0 {
		goto dj
	}
	fb = base.B2i32(e9&2048 == 0)
dk:
	if fb == 0 {
		goto dl
	}
	lj = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	lk = Fn2123(m, lj, e8, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = lk
dl:
	fc = e6 - 1
	if fc != 0 {
		e6 = fc
		a4 = a4 + 3
		goto di
	}
	goto de
dj:
	fb = base.B2i32(e9&fa != fa)
	goto dk
bw:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+226)))
	if lp&8 == 0 {
		goto k
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if lq != 3 {
		goto k
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if a5 == 0 {
		goto k
	}
	ff = 256
	if uint32(ff) <= uint32(a5) {
		goto dm
	}
	cd = a5
dn:
	fg = cd & 3
	fh = 0
	if 4 <= uint32(a5) {
		goto do
	}
	fm = fh
dp:
	cf = fm
	fn = fg
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fo = lD + cf
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	lF = lE ^ -1
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(lF)
	fp = 1
	fq = fn - fp
	if fq != 0 {
		cf = cf + fp
		fn = fq
		goto dq
	}
k:
	lG = *(*int32)(unsafe.Add(a, uint32(e)+116))
	a7 = e + 120
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lI = m.G0
	L = lI - 16
	m.G0 = L
	switch lH {
	case 0:
		goto dr
	default:
	case 2:
		goto ds
	case 3:
		goto dt
	}
	m.StepsLeft = b - 1
	Fn14560(m, d, 8601581)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
d:
	m.G0 = L + 16
	lX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ci = lX
	goto bx
dm:
	cd = ff
	goto dn
do:
	ak = fh
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fi = lr + ak
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	a6 = -1
	lt = ls ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(lt)
	lu = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fj = lu + ak + 1
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	lw = lv ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(lw)
	lx = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fk = lx + ak + 2
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	lz = ly ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(lz)
	lA = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fl = lA + ak + 3
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	lC = lB ^ a6
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(lC)
	ce = ak + 4
	if cd&508 != ce {
		ak = ce
		goto du
	}
	if fg == 0 {
		goto k
	}
	fm = ce
	goto dp
ds:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+2)))
	U = 8
	ft = int32(uint32(fs) >> (uint(U) % 32))
	lQ = fs<<(uint(U)%32) | ft
	*(*uint16)(unsafe.Add(a, uint32(L)+10)) = uint16(lQ)
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+4)))
	fv = int32(uint32(fu) >> (uint(U) % 32))
	lR = fu<<(uint(U)%32) | fv
	*(*uint16)(unsafe.Add(a, uint32(L)+12)) = uint16(lR)
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+6)))
	fx = int32(uint32(fw) >> (uint(U) % 32))
	lS = fw<<(uint(U)%32) | fx
	*(*uint16)(unsafe.Add(a, uint32(L)+14)) = uint16(lS)
	fy = 0
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if base.B2i32(ft|fv|fx == fy)|base.B2i32(lT != U) == fy {
		goto dv
	}
	m.StepsLeft = b - 1
	Fn14589(m, d, 1951551059, L+10, 6)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto d
dr:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+8)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if int32(1)<<(uint(lM)%32) <= ch {
		goto dw
	}
	fr = 8
	lO = ch<<(uint(fr)%32) | int32(uint32(ch)>>(uint(fr)%32))
	*(*uint16)(unsafe.Add(a, uint32(L)+10)) = uint16(lO)
	m.StepsLeft = b - 1
	Fn14589(m, d, 1951551059, L+10, 2)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto d
dt:
	if cg != 0 {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	Fn14560(m, d, 8745336)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto d
dz:
	m.StepsLeft = b - 1
	Fn14589(m, d, 1951551059, lG, cg)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	goto d
dx:
	lJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if uint32(cg) <= uint32(lJ) {
		goto dz
	}
	goto dy
dw:
	m.StepsLeft = b - 1
	Fn14560(m, d, 8612109)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto d
dv:
	m.StepsLeft = b - 1
	Fn14560(m, d, 8858455)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	goto d
by:
	al = e + 130
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lY = m.G0
	E = lY - 16
	m.G0 = E
	if fz == 3 {
		goto dA
	}
	if fz&2 != 0 {
		goto dB
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(al)+8)))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if int32(1)<<(uint(mb)%32) <= cj {
		goto dC
	}
	fJ = 8
	md = cj<<(uint(fJ)%32) | int32(uint32(cj)>>(uint(fJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(E)+10)) = uint16(md)
	m.StepsLeft = b - 1
	Fn14589(m, d, 1649100612, E+10, 2)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
h:
	m.G0 = E + 16
	mg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ck = mg
	goto bz
K:
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(fK)
	m.StepsLeft = b - 1
	Fn14589(m, d, 1649100612, E+10, 1)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto h
dA:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if fA != 0 {
		goto dD
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if lZ&1 != 0 {
		l3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
		fK = l3
		goto K
	}
dD:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32(fB) < uint32(fA) {
		fK = fB
		goto K
	}
	m.StepsLeft = b - 1
	Fn14554(m, d, 8410427)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	goto h
dB:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	V = 8
	fD = int32(uint32(fC) >> (uint(V) % 32))
	l5 = fC<<(uint(V)%32) | fD
	*(*uint16)(unsafe.Add(a, uint32(E)+10)) = uint16(l5)
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	fF = int32(uint32(fE) >> (uint(V) % 32))
	l6 = fE<<(uint(V)%32) | fF
	*(*uint16)(unsafe.Add(a, uint32(E)+12)) = uint16(l6)
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(al)+6)))
	fH = int32(uint32(fG) >> (uint(V) % 32))
	l7 = fG<<(uint(V)%32) | fH
	*(*uint16)(unsafe.Add(a, uint32(E)+14)) = uint16(l7)
	fI = 0
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+440)))
	if base.B2i32(fD|fF|fH == fI)|base.B2i32(l8 != V) == fI {
		goto dE
	}
	m.StepsLeft = b - 1
	Fn14589(m, d, 1649100612, E+10, 6)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto h
dE:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8858519)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto h
dC:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8612173)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto h
bA:
	mh = *(*int32)(unsafe.Add(a, uint32(e)+168))
	mi = *(*int32)(unsafe.Add(a, uint32(e)+164))
	m.StepsLeft = b - 1
	Fn14594(m, d, mh, mi)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = mk | 16384
	ml = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cl = ml
	goto bB
bC:
	mm = *(*int32)(unsafe.Add(a, uint32(e)+172))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	mn = m.G0
	u = mn - 16
	m.G0 = u
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if mo < W {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1414744424
	mq = W << 1
	*(*uint8)(unsafe.Add(a, uint32(u)+7)) = uint8(mq)
	mr = int32(uint32(W) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(u)+6)) = uint8(mr)
	ms = int32(uint32(W) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(u)+5)) = uint8(ms)
	mt = int32(uint32(W) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(mt)
	m.StepsLeft = b - 1
	Fn14564(m, d, u+4, 8)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1749635924
	cm = 0
	m.StepsLeft = b - 1
	mv = Fn2123(m, cm, cm, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mv
	fL = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fM = 768
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if mw&32 != 0 {
		goto dG
	}
	fN = base.B2i32(fL&2048 == 0)
dH:
	if fN == 0 {
		goto dI
	}
	mx = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	my = Fn2123(m, mx, u+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = my
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	if 0 < W {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	fW = *(*int32)(unsafe.Add(a, uint32(d)+416))
	fX = 16711935
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = base.I32_rotr(fW&fX, int32(8)) | base.I32_rotr(fW, int32(24))&fX
	m.StepsLeft = b - 1
	Fn14564(m, d, u+12, 4)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
dL:
	m.G0 = u + 16
	mF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	co = mF
	goto bD
dF:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8745500)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto dL
dG:
	fN = base.B2i32(fL&fM != fM)
	goto dH
dJ:
	fO = W
	cn = mm
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	fQ = 8
	mz = fP<<(uint(fQ)%32) | int32(uint32(fP)>>(uint(fQ)%32))
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(mz)
	fR = u + 1
	m.StepsLeft = b - 1
	Fn14564(m, d, fR, 2)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)+220))
	fT = 768
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if mB&32 != 0 {
		goto dN
	}
	fU = base.B2i32(fS&2048 == 0)
dO:
	if fU == 0 {
		goto dP
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	mD = Fn2123(m, mC, fR, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mD
dP:
	fV = fO - 1
	if fV != 0 {
		fO = fV
		cn = cn + 2
		goto dM
	}
	goto dK
dN:
	fU = base.B2i32(fS&fT != fT)
	goto dO
bE:
	mG = *(*int32)(unsafe.Add(a, uint32(e)+140))
	mH = *(*int32)(unsafe.Add(a, uint32(e)+144))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	mI = m.G0
	az = mI - 16
	m.G0 = az
	if 2 <= uint32(fY) {
		goto dQ
	}
dR:
	fZ = az + 7
	m.StepsLeft = b - 1
	Fn10174(m, fZ, mG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10174(m, az+11, mH)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(az)+15)) = uint8(fY)
	m.StepsLeft = b - 1
	Fn14589(m, d, 1866876531, fZ, 9)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	m.G0 = az + 16
	mL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = mL
	goto bF
dQ:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8606066)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto dR
bG:
	mM = *(*int32)(unsafe.Add(a, uint32(e)+176))
	mN = *(*int32)(unsafe.Add(a, uint32(e)+180))
	mO = *(*int32)(unsafe.Add(a, uint32(e)+184))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+196)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+197)))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+188))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	mP = m.G0
	q = mP - 96
	m.G0 = q
	if uint32(f0) < 4 {
		goto dS
	}
	m.StepsLeft = b - 1
	Fn14552(m, d, 8606310)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	nn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cB = nn
	goto bH
dU:
	m.StepsLeft = b - 1
	Fn14552(m, d, 8708372)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	m.StepsLeft = b - 1
	cr = Fn14574(m, d, mM, q)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if cr == 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	mR = Fn18585(m, cq)
	a = m.M
	b = m.StepsLeft
	aA = mR + base.B2i32(X != 0)
	f2 = cr + aA + 11
	m.StepsLeft = b - 1
	cs = Fn14548(m, d, X<<2)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if 0 < X {
		goto dV
	}
	aB = f2
dW:
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(q)+86)) = 1279345520
	*(*uint8)(unsafe.Add(a, uint32(q)+85)) = uint8(aB)
	f9 = 8
	mV = int32(uint32(aB) >> (uint(f9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(q)+84)) = uint8(mV)
	mW = int32(uint32(aB) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(mW)
	mX = int32(uint32(aB) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(q)+82)) = uint8(mX)
	m.StepsLeft = b - 1
	Fn14564(m, d, q+82, f9)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1883455820
	cw = 0
	m.StepsLeft = b - 1
	mZ = Fn2123(m, cw, cw, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = mZ
	ga = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gb = 768
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if m0&32 != 0 {
		goto dX
	}
	gc = base.B2i32(ga&2048 == 0)
dY:
	if gc == 0 {
		goto dZ
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	m2 = Fn2123(m, m1, q+86, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = m2
dZ:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	a8 = cr + 1
	if a8 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn14564(m, d, q, a8)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if a8 == 0 {
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ge = 768
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if m4&32 != 0 {
		goto d0
	}
	gf = base.B2i32(gd&2048 == 0)
d1:
	if gf == 0 {
		goto l
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	m6 = Fn2123(m, m5, q, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = m6
l:
	cx = q + 82
	m.StepsLeft = b - 1
	Fn10174(m, cx, mN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10174(m, q+86, mO)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(q)+91)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(q)+90)) = uint8(f0)
	if d == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn14564(m, d, cx, 10)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gh = 768
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if m8&32 != 0 {
		goto d2
	}
	gi = base.B2i32(gg&2048 == 0)
d3:
	if gi == 0 {
		goto d4
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	na = Fn2123(m, m9, cx, 10)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = na
d4:
	if aA == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn14564(m, d, cq, aA)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if aA == 0 {
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gk = 768
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nc&32 != 0 {
		goto d5
	}
	gl = base.B2i32(gj&2048 == 0)
d6:
	if gl == 0 {
		goto m
	}
	nd = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	ne = Fn2123(m, nd, cq, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ne
m:
	if 0 < X {
		goto d7
	}
d8:
	m.StepsLeft = b - 1
	Fn14546(m, d, cs)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if d != 0 {
		goto d9
	}
ea:
	m.G0 = q + 96
	goto dT
dV:
	ct = f1
	cu = cs
	cv = X
	f3 = f2
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.StepsLeft = b - 1
	mU = Fn18585(m, mT)
	a = m.M
	b = m.StepsLeft
	f4 = 1
	f5 = mU + base.B2i32(cv != f4)
	*(*int32)(unsafe.Add(a, uint32(cu))) = f5
	f6 = 4
	f7 = f3 + f5
	f8 = cv - f4
	if f8 != 0 {
		ct = ct + f6
		cu = cu + f6
		cv = f8
		f3 = f7
		goto eb
	}
	aB = f7
	goto dW
dX:
	gc = base.B2i32(ga&gb != gb)
	goto dY
d0:
	gf = base.B2i32(gd&ge != ge)
	goto d1
d2:
	gi = base.B2i32(gg&gh != gh)
	goto d3
d5:
	gl = base.B2i32(gj&gk != gk)
	goto d6
d7:
	cy = cs
	gm = X
	cz = f1
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if a9 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn14564(m, d, cA, a9)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if a9 == 0 {
		goto i
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gp = 768
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if ng&32 != 0 {
		goto ed
	}
	gq = base.B2i32(gn&2048 == 0)
ee:
	if gq == 0 {
		goto i
	}
	nh = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	ni = Fn2123(m, nh, cA, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = ni
i:
	gr = 4
	gs = gm - 1
	if gs != 0 {
		cy = cy + gr
		gm = gs
		cz = cz + gr
		goto ec
	}
	goto d8
ed:
	gq = base.B2i32(gn&gp != gp)
	goto ee
d9:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	gt = *(*int32)(unsafe.Add(a, uint32(d)+416))
	gu = 16711935
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = base.I32_rotr(gt&gu, int32(8)) | base.I32_rotr(gt, int32(24))&gu
	m.StepsLeft = b - 1
	Fn14564(m, d, q+92, 4)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto ea
bI:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(e)+220)))
	gv = *(*int32)(unsafe.Add(a, uint32(e)+224))
	gw = *(*int32)(unsafe.Add(a, uint32(e)+228))
	np = m.G0
	am = np + -64
	m.G0 = am
	m.StepsLeft = b - 1
	cC = Fn18585(m, gv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cD = Fn18585(m, gw)
	a = m.M
	b = m.StepsLeft
	gx = cC + cD + 2
	if 65 <= uint32(gx) {
		goto ef
	}
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(no)
	gy = cC + 1
	if gy != 0 {
		goto eg
	}
eh:
	if cD != 0 {
		goto ei
	}
ej:
	m.StepsLeft = b - 1
	Fn14589(m, d, 1933787468, am, gx)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
ek:
	m.G0 = am - -64
	ns = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cE = ns
	goto bJ
ef:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8909230)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto ek
eg:
	base.MemoryCopy(m, am|1, gv, gy)
	goto eh
ei:
	base.MemoryCopy(m, am+cC+2, gw, cD)
	goto ej
bK:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+152))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+156))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	nt = m.G0
	v = nt - 16
	m.G0 = v
	if 2 <= uint32(gz) {
		goto el
	}
em:
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(gz)
	*(*uint8)(unsafe.Add(a, uint32(v)+14)) = uint8(bb)
	gA = 8
	nv = int32(uint32(bb) >> (uint(gA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+13)) = uint8(nv)
	gB = 16
	nw = int32(uint32(bb) >> (uint(gB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(nw)
	gC = 24
	nx = int32(uint32(bb) >> (uint(gC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(nx)
	*(*uint8)(unsafe.Add(a, uint32(v)+10)) = uint8(ba)
	ny = int32(uint32(ba) >> (uint(gA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+9)) = uint8(ny)
	nz = int32(uint32(ba) >> (uint(gB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(nz)
	nA = int32(uint32(ba) >> (uint(gC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(nA)
	m.StepsLeft = b - 1
	Fn14589(m, d, 1883789683, v+7, 9)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	m.G0 = v + 16
	nC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cF = nC
	goto bL
el:
	m.StepsLeft = b - 1
	Fn14554(m, d, 8606028)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	goto em
q:
	om = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if 0 < om {
		goto en
	}
eo:
	m.StepsLeft = b - 1
	Fn14585(m, d, e, 2)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto a4
bM:
	m.StepsLeft = b - 1
	Fn14598(m, d, e+100)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = nE | 512
	nF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gD = nF
	goto bN
ep:
	g7 = gF + 1
	ol = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if g7 < ol {
		cG = cG + 16
		gF = g7
		goto bO
	}
	goto q
bP:
	if nJ == 8 {
		goto eq
	}
	aC = 10
er:
	cJ = N + 4
	if d != 0 {
		goto es
	}
et:
	gQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if 0 < gQ {
		goto eu
	}
ev:
	if d != 0 {
		goto ew
	}
ex:
	m.G0 = n + 112
	goto ep
eq:
	aC = 6
	goto er
es:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(n)+10)) = 1414287475
	bc = cI + aC*nK + 2
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(bc)
	gG = 8
	nN = int32(uint32(bc) >> (uint(gG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(nN)
	nO = int32(uint32(bc) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(nO)
	nP = int32(uint32(bc) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(nP)
	m.StepsLeft = b - 1
	Fn14564(m, d, n+6, gG)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 1934642260
	cK = 0
	m.StepsLeft = b - 1
	nR = Fn2123(m, cK, cK, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nR
	gH = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gI = 768
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nS&32 != 0 {
		goto ey
	}
	gJ = base.B2i32(gH&2048 == 0)
ez:
	if gJ == 0 {
		goto eA
	}
	nT = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	nU = Fn2123(m, nT, n+10, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nU
eA:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 66
	bd = cI + 1
	if bd != 0 {
		goto eB
	}
eC:
	m.StepsLeft = b - 1
	Fn14564(m, d, cJ, 1)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gO = 768
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if n0&32 != 0 {
		goto eD
	}
	gP = base.B2i32(gN&2048 == 0)
eE:
	if gP == 0 {
		goto eF
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	n2 = Fn2123(m, n1, cJ, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = n2
eF:
	goto et
ey:
	gJ = base.B2i32(gH&gI != gI)
	goto ez
eB:
	m.StepsLeft = b - 1
	Fn14564(m, d, cH, bd)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if bd == 0 {
		goto L
	}
	gK = *(*int32)(unsafe.Add(a, uint32(d)+220))
	gL = 768
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if nW&32 != 0 {
		goto eG
	}
	gM = base.B2i32(gK&2048 == 0)
eH:
	if gM == 0 {
		goto L
	}
	nX = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	nY = Fn2123(m, nX, cH, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = nY
L:
	goto eC
eG:
	gM = base.B2i32(gK&gL != gL)
	goto eH
eD:
	gP = base.B2i32(gN&gO != gO)
	goto eE
eu:
	gR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	A = gR
	gS = gQ
	gT = gR
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if n3 == 8 {
		goto eJ
	}
	B = 8
	n8 = cL<<(uint(B)%32) | int32(uint32(cL&65280)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(n8)
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	n9 = gV<<(uint(B)%32) | int32(uint32(gV)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(n9)
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(A+4))))
	oa = gW<<(uint(B)%32) | int32(uint32(gW)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(oa)
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(A+6))))
	ob = gX<<(uint(B)%32) | int32(uint32(gX)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(ob)
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(A+B))))
	oc = gY<<(uint(B)%32) | int32(uint32(gY)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(oc)
eK:
	if d != 0 {
		goto eL
	}
	cN = gS
	cO = gT
eM:
	g3 = 10
	g4 = A + g3
	if uint32(g4) < uint32(cO+cN*g3) {
		A = g4
		gS = cN
		gT = cO
		goto eI
	}
	goto ev
eJ:
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(cL)
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(n4)
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(n5)
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(n6)
	cM = 8
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(A+cM))))
	n7 = gU<<(uint(cM)%32) | int32(uint32(gU)>>(uint(cM)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(n7)
	goto eK
eL:
	gZ = n + 6
	m.StepsLeft = b - 1
	Fn14564(m, d, gZ, aC)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if aC == 0 {
		goto M
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	g1 = 768
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+391)))
	if oe&32 != 0 {
		goto eN
	}
	g2 = base.B2i32(g0&2048 == 0)
eO:
	if g2 == 0 {
		goto M
	}
	of = *(*int32)(unsafe.Add(a, uint32(d)+416))
	m.StepsLeft = b - 1
	og = Fn2123(m, of, gZ, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = og
M:
	oh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cN = oi
	cO = oh
	goto eM
eN:
	g2 = base.B2i32(g0&g1 != g1)
	goto eO
ew:
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 130
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+416))
	g6 = 16711935
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = base.I32_rotr(g5&g6, int32(8)) | base.I32_rotr(g5, int32(24))&g6
	m.StepsLeft = b - 1
	Fn14564(m, d, n+108, 4)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	goto ex
en:
	on = *(*int32)(unsafe.Add(a, uint32(e)+96))
	g8 = 0
	cP = on
	an = g8
	g9 = g8
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = cP + an
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 < cQ {
		goto eQ
	}
	switch cQ + 1 {
	case 0:
		goto eR
	case 1:
		goto eS
	default:
		aD = cP
	}
n:
	hc = g9 + 1
	oA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if hc < oA {
		cP = aD
		an = an + 28
		g9 = hc
		goto eP
	}
	goto eo
eQ:
	oo = *(*int32)(unsafe.Add(a, uint32(G+4)))
	op = *(*int32)(unsafe.Add(a, uint32(G+20)))
	oq = *(*int32)(unsafe.Add(a, uint32(G+24)))
	or = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn14597(m, d, cQ, oo, op, oq, or)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	cS = cR + an
	ot = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ot != -1 {
		*(*int32)(unsafe.Add(a, uint32(cS))) = -2
		aD = cR
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = -3
	aD = cR
	goto n
eR:
	ox = *(*int32)(unsafe.Add(a, uint32(G+4)))
	oy = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn14595(m, d, ox, oy)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(hb+an))) = -3
	aD = hb
	goto n
eS:
	ou = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ov = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	Fn14596(m, d, ou, ov)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(ha+an))) = -2
	aD = ha
	goto n
eT:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn14452(m, 8959194, 0)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	O = c2
	goto b
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn14452(m, 8959194, 0)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	O = cT
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	m.StepsLeft = b - 1
	oI = Fn14447(m, 4, f)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	cT = 1
	if oI != 0 {
		O = cT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Y = Fn5027(m, f, 4)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if Y == 0 {
		goto eU
	}
	cU = 0
	if cU < f {
		goto eV
	}
	cV = cU
eW:
	he = 0
	if he < g {
		goto eX
	}
	hf = he
eY:
	if hd != 0 {
		goto eZ
	}
	cW = 3
e0:
	cX = Y
	be = cU
	cY = oH
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be != cV {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	oW = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn14587(m, oW, Y)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	oY = *(*int32)(unsafe.Add(a, uint32(c)+188))
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn14586(m, oY, oZ)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	bg = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg != cV {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn4966(m, Y)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	goto A
eV:
	cV = f
	goto eW
eX:
	hf = g
	goto eY
eZ:
	cW = 4
	goto e0
e2:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	oL = Fn14447(m, g, cW)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	if oL == 0 {
		goto e5
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn14452(m, 8958792, 0)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	bf = 0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf != be {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn4966(m, Y)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	O = cT
	goto b
e9:
	oS = *(*int32)(unsafe.Add(a, uint32(cY)))
	Z = cZ
	c0 = hf
	c1 = oS
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0 != 0 {
		goto fb
	}
	hh = 4
	cX = cX + hh
	be = be + 1
	cY = cY + hh
	goto e1
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	cZ = Fn5026(m, cW*g)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ
	if cZ != 0 {
		goto e9
	}
	goto e6
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	oP = *(*int32)(unsafe.Add(a, uint32(Y+bf<<2)))
	m.StepsLeft = b - 1
	Fn4966(m, oP)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	bf = bf + 1
	goto e7
fb:
	aF = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(aF)
	oT = int32(uint32(aF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(oT)
	oU = int32(uint32(aF) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(oU)
	if hd != 0 {
		goto fc
	}
	hg = Z + 3
fd:
	Z = hg
	c0 = c0 - 1
	c1 = c1 + 4
	goto fa
fc:
	oV = int32(uint32(aF)>>23)&254 | int32(uint32(aF)>>30)&1 ^ -1
	*(*uint8)(unsafe.Add(a, uint32(Z)+3)) = uint8(oV)
	hg = Z + 4
	goto fd
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	o1 = *(*int32)(unsafe.Add(a, uint32(Y+bg<<2)))
	m.StepsLeft = b - 1
	Fn4966(m, o1)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	bg = bg + 1
	goto e3
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	o5 = Fn14447(m, 4, f)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	c2 = 1
	if o5 != 0 {
		O = c2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	m.StepsLeft = b - 1
	aa = Fn5026(m, f<<2)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if aa == 0 {
		goto eT
	}
	c3 = 0
	if c3 < f {
		goto fe
	}
	c4 = c3
ff:
	hi = 0
	if hi < g {
		goto fg
	}
	hj = hi
fh:
	aG = c3
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != c4 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pi = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn14587(m, pi, aa)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	bi = 0
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != c4 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn4966(m, aa)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pn = *(*int32)(unsafe.Add(a, uint32(c)+188))
	po = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn14586(m, pn, po)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto A
fe:
	c4 = f
	goto ff
fg:
	hj = g
	goto fh
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	hk = Fn5026(m, g)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	hl = aG << 2
	hm = aa + hl
	*(*int32)(unsafe.Add(a, uint32(hm))) = hk
	if hk != 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn14452(m, 8958792, 0)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	bh = 0
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh != aG {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	m.StepsLeft = b - 1
	Fn4966(m, aa)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	O = c2
	goto b
fp:
	aG = aG + 1
	goto fi
fm:
	aH = 0
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == hj {
		goto fp
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(hm)))
	pa = *(*int32)(unsafe.Add(a, uint32(l0)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa+hl)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(pb+aH))))
	pd = *(*int32)(unsafe.Add(a, uint32(c+1232+pc<<2)))
	*(*uint8)(unsafe.Add(a, uint32(o9+aH))) = uint8(pd)
	aH = aH + 1
	goto fq
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pf = *(*int32)(unsafe.Add(a, uint32(aa+bh<<2)))
	m.StepsLeft = b - 1
	Fn4966(m, pf)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	bh = bh + 1
	goto fn
fl:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+2272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+2276)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = g
	pk = *(*int32)(unsafe.Add(a, uint32(aa+bi<<2)))
	m.StepsLeft = b - 1
	Fn4966(m, pk)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	bi = bi + 1
	goto fk
ar:
	hn = int32(pI)
	m.G0 = c
	ho = *(*int32)(unsafe.Add(a, uint32(hn+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = c + 8
	c6 = 0
	hq = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if base.B2i32(hq == c6)|base.B2i32(hp == c6) == c6 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	if c7 != 0 {
		goto ft
	}
	m.StepsLeft = b - 1
	Fn18384(m, c5, ho)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	pA = *(*int32)(unsafe.Add(a, uint32(c5)))
	if pA == hp {
		goto fu
	}
	c7 = 0
fv:
	goto fs
fu:
	c7 = hq
	goto fv
ft:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+2284))
	pC = *(*int32)(unsafe.Add(a, uint32(c)+2280))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+2276))
	pE = *(*int32)(unsafe.Add(a, uint32(c)+2272))
	pF = *(*int32)(unsafe.Add(a, uint32(c)+2268))
	pG = *(*int32)(unsafe.Add(a, uint32(c)+2264))
	da = c7
	db = ho
	dc = pC
	dd = pB
	de = pE
	df = pF
	dg = pD
	dh = pG
	goto N
}
func Fn16943(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, nJ, d, g, c, h5, h6, nK, nL, nM, nN, nO, fc, bs, fd, bF int32
	var fe, cl, ff, c1, fg, fh, fi, h7, h8, nP, a9, ba, bb, bc, bd, be int32
	var bf, nQ, h9, nR, nS, aW, nT, fj, bt, fk, nU, ia, ib, nV, fl, fm int32
	var ic, nW, nX, fn, nY, id, nZ, n0, n1, fo, fp, fq, fr, fs, ft, ie int32
	var n2, n3, n4, ig, bg, ih, n5, ii, ij, ik, n6, il, im, n7, n8, n9 int32
	var oa, ob, oc, od, c2, in, oe, io, ip, of, iq, og, oh, fu, oi, ir int32
	var c3, is, oj, it, iu, ok, iv, ol, om, fv, c4, iw, on, ix, iy, c5 int32
	var iz, oo, iA, iB, iC, op, fw, oq, or, c6, os, ot, c7, fx, iD, iE int32
	var c8, iF, fy, ou, ov, ow, c9, fz, iG, iH, ox, oy, oz, oA, da, iI int32
	var fA, oB, oC, oD, db, fB, iJ, iK, oE, oF, oG, oH, oI, iL, oJ, oK int32
	var iM, iN, oL, iO, E, W, iP, z, oM, fC, iQ, iR, at, oN, oO, fD int32
	var oP, iS, iT, oQ, oR, iU, oS, cm, iV, oT, oU, oV, dc, oW, oX, oY int32
	var oZ, iW, iX, o0, o1, iY, o2, o3, o4, o5, o6, o7, iZ, o8, i0, i1 int32
	var fE, i2, o9, bu, pa, cn, pb, i3, pc, pd, i4, pe, co, pf, i5, pg int32
	var cp, fF, i6, fG, ph, pi, dd, fH, i7, i8, pj, pk, de, pl, pm, pn int32
	var i9, fI, po, pp, fJ, fK, cq, df, Q, bh, pq, ja, pr, jb, jc, ps int32
	var dg, jd, dh, fL, pt, pu, je, jf, jg, pv, jh, ji, jj, jk, jl, pw int32
	var px, jm, jn, fM, di, dj, dk, fN, py, jo, jp, dl, fO, dm, dn, do int32
	var pz, pA, pB, fP, pC, pD, pE, jq, jr, js, dp, fQ, dq, fR, pF, pG int32
	var jt, ju, fS, jv, jw, jx, jy, dr, jz, jA, pH, H, u, h, o, X int32
	var aX, l, F, L, aY, aZ, jB, ds, fT, jC, pI, pJ, jD, jE, pK, pL int32
	var pM, pN, fU, pO, pP, dt, pQ, du, fV, pR, au, pS, fW, fX, fY, jF int32
	var pT, pU, pV, pW, pX, pY, pZ, p0, jG, p1, jH, p2, p3, jI, jJ, p4 int32
	var jK, p5, p6, jL, p7, jM, p8, p9, qa, jN, jO, qb, qc, qd, jP, qe int32
	var qf, jQ, qg, qh, qi, qj, fZ, bi, qk, av, jR, ql, jS, qm, qn, qo int32
	var jT, qp, I, qq, qr, qs, jU, qt, qu, qv, qw, qx, qy, qz, qA, jV int32
	var qB, qC, qD, qE, jW, qF, qG, qH, jX, qI, qJ, jY, bv, qK, qL, f0 int32
	var jZ, f1, dv, j0, qM, qN, j1, f2, j2, f3, dw, j3, qO, qP, qQ, qR int32
	var j4, qS, qT, Y, a0, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra, j5, j6, rb, rc, rd, j7, re, rf, rg, rh int32
	var ri, rj, A, B, rk, j8, j9, dx, ka, f4, rl, rm, dy, f5, kb, kc int32
	var dz, rn, ro, rp, rq, bG, bj, f6, cr, rr, f7, dA, rs, kd, dB, rt int32
	var ke, cs, ct, bk, ru, f8, rv, dC, kf, rw, f9, ga, gb, kg, rx, ry int32
	var rz, kh, ki, kj, gc, kk, dD, gd, kl, km, rA, rB, rC, rD, rE, rF int32
	var bH, bw, bI, bJ, bK, bL, bM, ge, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, cu, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, rG, kn, bx, cv int32
	var bl, J, Z, bm, cw, aw, cx, bn, cy, cz, by, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, gf, rH, rI, rJ, gg, ko, kp, C, dX, cK, bz int32
	var R, dY, cL, gh, dZ, rK, kq, d0, kr, ks, bN, d1, kt, ku, gi, kv int32
	var d2, kw, kx, rL, ky, d3, kz, rM, rN, kA, kB, rO, bO, kC, kD, kE int32
	var gj, kF, d4, kG, kH, rP, kI, d5, kJ, rQ, rR, kK, kL, rS, gk, gl int32
	var gm, kM, rT, rU, kN, d6, gn, kO, rV, rW, d7, gp, kP, rX, rY, d8 int32
	var gq, kQ, rZ, r0, kR, d9, gr, r1, r2, kS, kT, gs, r3, gt, gu, gv int32
	var kU, kV, cM, r4, r5, r6, kW, kX, gw, r7, r8, r9, v, sa, kY, sb int32
	var sc, sd, se, sf, sg, sh, gx, si, sj, sk, sl, gy, bA, bB, kZ, gz int32
	var gA, gB, k0, sm, k1, sn, cN, cO, cP, cQ, cR, cS, k2, ea, gC, eb int32
	var ec, ed, aa, ab, N, S, ac, ad, ae, K, af, G, ag, ah, ai, aj int32
	var O, ak, al, a1, am, T, an, ao, ap, aq, so, sp, sq, gD, gE, gF int32
	var gG, k3, sr, ss, k4, st, ee, gH, k5, su, sv, sw, sx, sy, k6, ef int32
	var sz, k7, bo, x, ax, P, U, bP, bQ, bR, bp, bS, V, bT, bq, bU int32
	var bV, bW, bX, a2, bC, bY, bZ, b0, b1, b2, eg, k8, gI, k9, la, sA int32
	var lb, lc, eh, sB, ld, le, lf, lg, sC, sD, gJ, gK, gL, lh, sE, sF int32
	var li, lj, lk, ll, ei, lm, sG, sH, gM, gN, gO, ln, sI, sJ, lo, lp int32
	var b3, sK, lq, lr, gP, sL, gQ, gR, gS, ls, lt, cT, sM, sN, sO, lu int32
	var lv, gT, sP, sQ, sR, w, sS, lw, sT, sU, sV, sW, sX, sY, sZ, gU int32
	var s0, s1, s2, s3, gV, bD, bE, s4, s5, lx, s6, s7, s8, s9, ly, ta int32
	var tb, lz, gW, gX, tc, lA, lB, lC, lD, lE, lF, ay, az, aA, a3, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var a4, aS, lG, td, cU, gY, gZ, g0, g1, g2, g3, b4, g4, g5, g6, g7 int32
	var g8, lH, ej, g9, ha, ek, hb, hc, te, lI, tf, tg, th, f, p, i int32
	var q, j, ar, D, aT, b5, el, r, as, em, en, br, b6, cV, b7, eo int32
	var ep, cW, eq, hd, ti, tj, tk, er, he, lJ, tl, tm, hf, tn, es, hg int32
	var lK, to, tp, et, hh, lL, tq, tr, hi, a5, ts, lM, eu, hj, lN, lO int32
	var tt, ev, tu, lP, ew, tv, lQ, tw, tx, n, hk, cX, ex, lR, hl, lS int32
	var lT, ty, lU, lV, ey, tz, lW, lX, lY, lZ, tA, tB, hm, hn, ho, l2 int32
	var tC, tD, l3, l4, l5, l6, ez, l7, tE, tF, hp, hq, hr, l8, tG, tH int32
	var l9, ma, b8, eA, hs, mb, tI, tJ, eB, ht, mc, tK, tL, eC, hu, md int32
	var tM, tN, tO, tP, tQ, tR, me, k, tS, eD, aU, cY, mf, eE, eF, hv int32
	var mg, tT, tU, eG, hw, mh, tV, tW, eH, hx, mi, tX, tY, tZ, t0, t1 int32
	var mj, mk, t2, t3, eI, ml, t4, b9, hy, mm, eJ, hz, t5, eK, hA, hB int32
	var hC, mn, t6, t7, mo, cZ, mp, mq, t8, mr, ms, t9, mt, ua, mu, mv int32
	var ub, mw, uc, ud, ue, uf, ug, mx, eL, uh, my, mz, mA, mB, mC, hD int32
	var ui, uj, mD, uk, ul, mE, eM, hE, mF, um, un, eN, hF, mG, uo, up int32
	var mH, uq, mI, hG, eO, hH, eP, ur, mJ, mK, us, mL, ut, uu, uv, y int32
	var uw, ux, uy, uz, uA, hI, uB, uC, uD, uE, uF, eQ, uG, uH, uI, uJ int32
	var uK, uL, eR, hJ, mM, mN, uM, uN, uO, mO, hK, eS, uP, hL, hM, uQ int32
	var mP, uR, uS, uT, hN, mQ, eT, mR, ca, mS, uU, eU, eV, eW, uV, uW int32
	var uX, hO, hP, mT, mU, mV, hQ, mW, uY, mX, mY, mZ, eX, uZ, u0, eY int32
	var u1, u2, u3, m0, u4, m1, u5, u6, hR, m2, eZ, m3, cb, m4, u7, e0 int32
	var e1, e2, u8, u9, va, hS, hT, m5, m6, m7, hU, m8, vb, m9, na, nb int32
	var e3, vc, vd, e4, ve, hV, hW, vf, vg, hX, cc, cd, aV, ce, cf, cg int32
	var vh, nc, vi, nd, vj, vk, e5, hY, vl, vm, vn, ne, nf, vo, vp, a6 int32
	var a7, a8, vq, vr, hZ, e6, ng, vs, vt, nh, h0, ni, vu, vv, nj, vw int32
	var e7, nk, vx, nl, nm, e8, vy, nn, no, np, vz, vA, nq, vB, vC, vD int32
	var nr, vE, h1, ns, vF, vG, nt, h2, nu, vH, nv, vI, nw, e9, vJ, nx int32
	var ny, fa, vK, nz, nA, nB, vL, vM, nC, vN, vO, vP, h3, vQ, nD, fb int32
	var vR, s, t int32
	var nE float64
	var ch, c0, ci, cj, nF, ck, h4, nG, nH, nI, vS int64
	_, _, _, _, _, _, _, _, _, _, _ = nR, oF, oV, pL, qw, qz, qB, qI, qS, q5, q7
	e = 0
	nJ = m.G0
	d = nJ - 304
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h5 - 20 {
	case 0, 30, 119:
		goto bu
	default:
		A = c
		B = d
	case 25, 26:
		goto bv
	case 29, 33, 34, 35, 36, 37, 38:
		goto r
	case 31, 32:
		goto bw
	case 40:
		goto bx
	case 56:
		goto by
	case 122:
		goto bz
	case 137:
		goto bA
	case 152:
		goto bB
	}
c:
	rk = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if rk != 0 {
		goto bC
	}
	j8 = 0
bD:
	s = j8
	t = B
b:
	m.G0 = t + 304
	m.StepsLeft = b
	return s
m:
	ge = 0
	dE = l1
	dF = ge
	dG = c
	dH = bH
	dI = d
	dJ = g
	dK = bw
	dL = ge
	dM = bI
	cu = g
	dN = bJ
	dO = bK
	dP = bL
	dQ = bM
	dR = c + 116
	dS = e
	dT = l1 + 44
	dU = base.B2i32(bw == ge)
	dV = e
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if dW == 0 {
		goto bF
	}
	rG = *(*int32)(unsafe.Add(a, uint32(dW)))
	if rG <= 0 {
		goto bG
	}
	kn = 0
	bx = dE
	cv = dF
	bl = dG
	J = dW + 8
	Z = dH
	bm = dI
	cw = dJ
	aw = dK
	cx = dL
	bn = dM
	cy = kn
	cz = cu
	by = dN
	cA = dO
	cB = dP
	cC = dQ
	cD = dR
	cE = dS
	cF = dT
	cG = dU
	cH = dW
	cI = kn
	cJ = dV
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(J)+8))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+14)))
	if rH&64 != 0 {
		goto bI
	}
	if aw == 0 {
		bo = bx
		x = cv
		ax = bl
		P = J
		U = Z
		bP = bm
		bQ = cw
		bR = aw
		bp = cx
		bS = bn
		V = cy
		bT = cz
		bq = by
		bU = cA
		bV = cB
		bW = cC
		bX = cD
		a2 = gf
		bC = cE
		bY = cF
		bZ = cG
		b0 = cH
		b1 = cI
		b2 = cJ
		goto s
	}
	aa = bx
	ab = cv
	N = bl
	S = J
	ac = Z
	ad = bm
	ae = cw
	K = aw
	af = cx
	G = bn
	ag = cy
	ah = cz
	ai = by
	aj = cA
	O = cB
	ak = cC
	al = cD
	a1 = gf
	am = cE
	T = cF
	an = cG
	ao = cH
	ap = cI
	aq = cJ
bJ:
	if G == 0 {
		goto ar
	}
	so = *(*int32)(unsafe.Add(a, uint32(a1)+60))
	if so != O {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	if O != 0 {
		goto ar
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if sp != 42 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if sq != 0 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
ar:
	gD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if gD != 0 {
		goto bK
	}
	st = *(*int32)(unsafe.Add(a, uint32(a1)))
	ee = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ee+K))))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(ee+st))))
	if gH == k5 {
		goto bM
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[57]))))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(k5)+uint32(_consts[57]))))
	if su != sv {
		goto bN
	}
bO:
	ee = ee + 1
	goto bL
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = -1
	rE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	rF = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = rE
	bw = e
	bI = e
	bJ = rF
	bK = l1
	bL = e
	bM = l1 + 28
	goto m
bz:
	j9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if dx&40 == 0 {
		goto z
	}
	if dx&32 != 0 {
		f4 = 8481548
		goto as
	}
	if dx&4 != 0 {
		f4 = 8463902
		goto as
	}
	if dx&8 != 0 {
		goto bP
	}
	ka = 8493421
bQ:
	f4 = ka
as:
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = f4
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 8520817
	m.StepsLeft = b - 1
	Fn16295(m, c, 8509231, d+240)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = l1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if f5&81920 != 0 {
		goto z
	}
	if f5&3 == 0 {
		goto bS
	}
bT:
	kc = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	if kc != 0 {
		dy = kc
		goto bR
	}
z:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if rn == 60 {
		goto bU
	}
	ro = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	rp = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bG = rp
	bj = ro
	f6 = rq
bV:
	cr = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(rr) < 2 {
		goto L
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if f7 == 0 {
		goto L
	}
	dA = f7
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rs = *(*int32)(unsafe.Add(a, uint32(dA)))
	if bj == rs {
		goto bX
	}
	kd = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if kd != 0 {
		dA = kd
		goto bW
	}
bY:
	dB = f7
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = *(*int32)(unsafe.Add(a, uint32(dB)))
	if f6 == rt {
		goto b0
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if ke != 0 {
		dB = ke
		goto bZ
	}
L:
	cs = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = -1
	ct = l1 + 28
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG == 0 {
		goto b1
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if ru&6 != 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if f8 <= 0 {
		goto b3
	}
	rv = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	dC = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = rv + dC<<4
	rw = *(*int32)(unsafe.Add(a, uint32(kf)))
	f9 = bG
	ga = rw
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if gb == kg {
		goto b6
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[57]))))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+uint32(_consts[57]))))
	if ry != rz {
		goto b7
	}
b8:
	kh = 1
	f9 = f9 + kh
	ga = ga + kh
	goto b5
bB:
	iM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if iM&16777216 != 0 {
		goto b9
	}
	E = e
ca:
	W = *(*int32)(unsafe.Add(a, uint32(g)+24))
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z != 0 {
		goto cb
	}
	fC = e
cc:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+80)))
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W&262144 != 0 {
		goto cd
	}
ce:
	m.StepsLeft = b - 1
	at = Fn16441(m, iP, iR, fC, iQ, 0)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if at == 0 {
		goto cf
	}
	iT = *(*int32)(unsafe.Add(a, uint32(at)+20))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	if oQ&4 == 0 {
		goto M
	}
	oR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oR | 524288
	if fC == 2 {
		goto cg
	}
	oY = *(*int32)(unsafe.Add(a, uint32(at)+32))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(oY))))
	if oZ == 117 {
		goto ch
	}
	iW = 125829120
ci:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = iW
M:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	o0 = *(*int32)(unsafe.Add(a, uint32(iX)+372))
	if o0 == 0 {
		goto N
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+201)))
	if o1 != 0 {
		goto N
	}
	iY = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(at)+32))
	m.StepsLeft = b - 1
	o3 = Fn16809(m, c, 31, iY, o2, iY)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	switch o3 {
	case 0:
		goto N
	case 1:
		goto cj
	default:
	}
ck:
	o7 = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o7)
	s = 1
	t = d
	goto b
bu:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ox&16 == 0 {
		A = c
		B = d
		goto c
	}
	oy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h5 == 20 {
		goto cl
	}
cm:
	da = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if da&46 != 0 {
		goto cn
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	oF = Fn16679(m, l0, oE)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
A:
	oH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if oH != oy {
		goto co
	}
cp:
	oK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = oK | 64
	A = c
	B = d
	goto c
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if c8&46 == 0 {
		A = c
		B = d
		goto c
	}
	if c8&32 != 0 {
		fy = 8481548
		goto at
	}
	if c8&4 != 0 {
		fy = 8463902
		goto at
	}
	if c8&8 != 0 {
		goto cq
	}
	iF = 8493421
cr:
	fy = iF
at:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = fy
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8475286
	m.StepsLeft = b - 1
	Fn16295(m, c, 8509231, d+112)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	ov = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ov)
	ow = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = l1
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if fz&81920 != 0 {
		A = c
		B = d
		goto c
	}
	if fz&3 == 0 {
		goto ct
	}
cu:
	iH = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	if iH != 0 {
		c9 = iH
		goto cs
	}
	A = c
	B = d
	goto c
r:
	oc = *(*int32)(unsafe.Add(a, uint32(c)))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc)+83)))
	if od != 0 {
		A = c
		B = d
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if in == 176 {
		goto cv
	}
	io = in
cw:
	ip = io & 255
	if ip != 177 {
		goto cx
	}
	iq = c2
cy:
	og = *(*int32)(unsafe.Add(a, uint32(iq)+20))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	fu = oh
cz:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if oi == 49 {
		goto cA
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if iz == 176 {
		goto cB
	}
	iA = iz
cC:
	iB = iA & 255
	if iB == 177 {
		fw = c5
		goto O
	}
	if iB == 139 {
		iC = c5
		goto au
	}
	c6 = 1
P:
	if c6 == fu {
		A = c
		B = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn16295(m, c, 8733457, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = l1
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if fx&81920 != 0 {
		A = c
		B = d
		goto c
	}
	if fx&3 == 0 {
		goto cE
	}
cF:
	iE = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if iE != 0 {
		c7 = iE
		goto cD
	}
	A = c
	B = d
	goto c
bv:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ig == 0 {
		goto r
	}
	bg = ig
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if ih&532480 != 0 {
		goto cH
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	il = n6
cI:
	im = il & 255
	if base.B2i32(im != 171)&base.B2i32(im != 60) != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	n7 = Fn16943(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	if n7 == 2 {
		s = 2
		t = d
		goto b
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if n9 != 171 {
		goto r
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(oa)
	ob = 175
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ob)
	s = 0
	t = d
	goto b
bw:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fc == 0 {
		a9 = e
		ba = e
		bb = e
		bc = e
		bd = e
		be = e
		bf = e
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	if fd == 0 {
		a9 = bs
		ba = e
		bb = e
		bc = e
		bd = e
		be = e
		bf = e
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(fd)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if fe == 0 {
		a9 = bs
		ba = e
		bb = e
		bc = bF
		bd = e
		be = e
		bf = e
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if ff == 0 {
		a9 = bs
		ba = e
		bb = e
		bc = bF
		bd = cl
		be = e
		bf = e
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	if fg == 0 {
		a9 = bs
		ba = c1
		bb = e
		bc = bF
		bd = cl
		be = e
		bf = e
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	if fi == 0 {
		a9 = bs
		ba = c1
		bb = e
		bc = bF
		bd = cl
		be = e
		bf = fh
		goto i
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	if h8 == 0 {
		a9 = bs
		ba = c1
		bb = h7
		bc = bF
		bd = cl
		be = e
		bf = fh
		goto i
	}
	nP = *(*int32)(unsafe.Add(a, uint32(h8)+16))
	a9 = bs
	ba = c1
	bb = h7
	bc = bF
	bd = cl
	be = nP
	bf = fh
i:
	nQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h9 != 0 {
		goto cJ
	}
cK:
	aW = 1
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(aW) < uint32(nT) {
		s = aW
		t = d
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = fj
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if 2 <= uint32(fk-173) {
		goto cM
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bt = n4
	goto cL
by:
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(h6)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = nK
	nL = 17576
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(nL)
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	nN = nM - 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(nN)
	nO = *(*int32)(unsafe.Add(a, uint32(h6)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = nO
	A = c
	B = d
	goto c
cJ:
	m.StepsLeft = b - 1
	nR = Fn16396(m, l0, h9)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS == 0 {
		goto cK
	}
a:
	m.StepsLeft = b
	return 0
cM:
	if fk == 176 {
		goto cN
	}
	ia = fk
cO:
	ib = ia & 255
	switch ib - 154 {
	case 0, 1, 2:
		goto t
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		s = aW
		t = d
		goto b
	case 14:
		goto cP
	default:
	}
	if ib != 118 {
		s = aW
		t = d
		goto b
	}
t:
	fn = g
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+26)))
	if nY&16 == 0 {
		s = aW
		t = d
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if id != 0 {
		fn = id
		goto cQ
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(nZ == 52)
	n0 = 156
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n0)
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n1 | 2048
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = nQ
	fo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fo == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fo)+16)) = a9
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if fp == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+16)) = bc
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	if fq == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fq)+16)) = bd
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	if fr == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fr)+16)) = ba
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	if fs == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fs)+16)) = bf
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	if ft == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ft)+16)) = bb
	ie = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	if ie == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ie)+16)) = be
j:
	if fj != 0 {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	s = aW
	t = d
	goto b
cP:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+6)))
	if nV&32 != 0 {
		s = aW
		t = d
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	if fl == 0 {
		s = aW
		t = d
		goto b
	}
	fm = int32(*(*int16)(unsafe.Add(a, uint32(bt)+32)))
	if fm < 0 {
		goto t
	}
	ic = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	if ic == 0 {
		goto t
	}
	nW = int32(*(*int16)(unsafe.Add(a, uint32(fl)+34)))
	if nW <= fm {
		goto t
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(ic+fm*12)+4)))
	if nX&15 == 0 {
		s = aW
		t = d
		goto b
	}
	goto t
cN:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2)))
	ia = nU
	goto cO
cR:
	n2 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn16239(m, n2, fj)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	goto cS
cH:
	if ih&524288 != 0 {
		goto cT
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ii != 114 {
		il = ii
		goto cI
	}
	ij = bg + 12
cU:
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik != 0 {
		bg = ik
		goto cG
	}
	goto r
cT:
	n5 = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	ij = n5 + 8
	goto cU
cv:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+2)))
	io = oe
	goto cw
cx:
	if ip != 139 {
		fu = 1
		goto cz
	}
	of = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	iq = of
	goto cy
O:
	oq = *(*int32)(unsafe.Add(a, uint32(fw)+20))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	c6 = or
	goto P
au:
	op = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	fw = op
	goto O
cA:
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if is == 176 {
		goto cV
	}
	it = is
cW:
	iu = it & 255
	if iu != 177 {
		goto cX
	}
	iv = c3
cY:
	ol = *(*int32)(unsafe.Add(a, uint32(iv)+20))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	fv = om
cZ:
	if fv != fu {
		c6 = fv
		goto P
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ir)+24))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if iw == 176 {
		goto c0
	}
	ix = iw
c1:
	iy = ix & 255
	if iy == 139 {
		iC = c4
		goto au
	}
	if iy == 177 {
		fw = c4
		goto O
	}
	c6 = 1
	goto P
cV:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
	it = oj
	goto cW
cX:
	if iu != 139 {
		fv = 1
		goto cZ
	}
	ok = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	iv = ok
	goto cY
c0:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+2)))
	ix = on
	goto c1
cB:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+2)))
	iA = oo
	goto cC
c2:
	if fx&1073741824 != 0 {
		A = c
		B = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ot)+68)) = iD
	A = c
	B = d
	goto c
cE:
	iD = *(*int32)(unsafe.Add(a, uint32(c7)+36))
	if 0 < iD {
		goto c2
	}
	goto cF
cq:
	iF = 8482327
	goto cr
c3:
	if fz&1073741824 != 0 {
		A = c
		B = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ow)+68)) = iG
	A = c
	B = d
	goto c
ct:
	iG = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	if 0 < iG {
		goto c3
	}
	goto cu
cl:
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	oA = oz | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(oA)
	goto cm
cn:
	if da&32 != 0 {
		fA = 8481548
		goto av
	}
	if da&4 != 0 {
		fA = 8463902
		goto av
	}
	if da&8 != 0 {
		goto c4
	}
	iI = 8493421
c5:
	fA = iI
av:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = fA
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 8498691
	m.StepsLeft = b - 1
	Fn16295(m, c, 8509231, d+96)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	oC = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(c)))
	db = l1
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if fB&81920 != 0 {
		goto A
	}
	if fB&3 == 0 {
		goto c7
	}
c8:
	iK = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if iK != 0 {
		db = iK
		goto c6
	}
	goto A
c4:
	iI = 8482327
	goto c5
c9:
	if fB&1073741824 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(oD)+68)) = iJ
	goto A
c7:
	iJ = *(*int32)(unsafe.Add(a, uint32(db)+36))
	if 0 < iJ {
		goto c9
	}
	goto c8
co:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oI | 64
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	oJ = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	*(*int32)(unsafe.Add(a, uint32(iL)+4)) = oJ | 536870912
	goto cp
b9:
	iN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+16)))
	if oL != 167 {
		goto da
	}
	iO = 0
db:
	E = iO
	goto ca
da:
	iO = iN
	goto db
cb:
	oM = *(*int32)(unsafe.Add(a, uint32(z)))
	fC = oM
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iM | 1073741824
	goto ce
e:
	if X == 0 {
		goto u
	}
	jB = *(*int32)(unsafe.Add(a, uint32(X)))
	if jB <= 0 {
		goto u
	}
	ds = jB
	fT = X + 8
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = *(*int32)(unsafe.Add(a, uint32(fT)))
	if jC != 0 {
		goto dd
	}
	if ds < 2 {
		goto u
	}
de:
	ds = ds - 1
	fT = fT + 16
	goto dc
aw:
	pH = *(*int32)(unsafe.Add(a, uint32(dr)+24))
	*(*int32)(unsafe.Add(a, uint32(dr)+24)) = pH & (base.B2i32(fS == 0) ^ -16385)
	H = jt
	u = ju
	h = fS
	o = jv
	X = jw
	aX = jx
	l = jy
	F = dr
	L = jz
	aY = jA
	aZ = 1
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l1
	m.StepsLeft = b - 1
	Fn16295(m, c, fR, d+48)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	pG = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pG + 1
	if fQ != 0 {
		jt = l0
		ju = l1
		fS = E
		jv = c
		jw = z
		jx = dp
		jy = d
		dr = g
		jz = dq
		jA = W
		goto aw
	}
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dp
	l = d
	F = g
	L = dq
	aY = W
	aZ = 0
	goto e
ax:
	dp = jq
	fQ = jr
	dq = js
	fR = 8922578
	goto Q
ay:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if pz&1 != 0 {
		goto df
	}
	fP = 0
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pC == fP {
		H = l0
		u = l1
		h = E
		o = c
		X = z
		aX = dn
		l = d
		F = g
		L = do
		aY = W
		aZ = fP
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	m.StepsLeft = b - 1
	Fn16295(m, c, 8922642, d+16)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pE + 1
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dn
	l = d
	F = g
	L = do
	aY = W
	aZ = fP
	goto e
dg:
	if fO != 0 {
		jt = l0
		ju = l1
		fS = E
		jv = c
		jw = z
		jx = dl
		jy = d
		dr = g
		jz = dm
		jA = W
		goto aw
	}
	dn = dl
	do = dm
	goto ay
dh:
	if cq != 0 {
		dn = bh
		do = Q
		goto ay
	}
	jq = bh
	jr = jm
	js = Q
	goto ax
az:
	if jp != 0 {
		goto dg
	}
	jq = dl
	jr = fO
	js = dm
	goto ax
R:
	py = *(*int32)(unsafe.Add(a, uint32(c)))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(py)+201)))
	if base.B2i32(jo == 0)|fN&base.B2i32(jo == 2) != 0 {
		dp = di
		fQ = dj
		dq = dk
		fR = 8788284
		goto Q
	}
	jp = fM
	dl = di
	fO = dj
	dm = dk
	goto az
aA:
	if df != 0 {
		goto di
	}
	jm = 0
	if fK != 0 {
		goto dh
	}
	fM = cq
	di = bh
	dj = jm
	dk = Q
	fN = e
	goto R
dj:
	je = 1
	fM = je
	di = jb
	dj = e
	dk = jc
	fN = je
	goto R
aB:
	fL = 1
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if pt&fL != 0 {
		H = l0
		u = l1
		h = E
		o = c
		X = z
		aX = dg
		l = d
		F = g
		L = dh
		aY = W
		aZ = fL
		goto e
	}
	pu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pu != 0 {
		H = l0
		u = l1
		h = E
		o = c
		X = z
		aX = dg
		l = d
		F = g
		L = dh
		aY = W
		aZ = fL
		goto e
	}
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dg
	l = d
	F = g
	L = dh
	aY = W
	aZ = jd
	goto e
dk:
	jb = c + 242
	jc = 0
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(ps) < 2 {
		goto dj
	}
	dg = jb
	jd = base.B2i32(iT != 0)
	dh = jc
	goto aB
aC:
	bh = c + 242
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if 2 <= uint32(pq) {
		dg = bh
		jd = df
		dh = Q
		goto aB
	}
	ja = 0
	if base.B2i32(Q == ja)|base.B2i32(E == ja) != 0 {
		goto aA
	}
	pr = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if pr != 0 {
		goto aA
	}
	dp = bh
	fQ = df
	dq = Q
	fR = 8562398
	goto Q
cf:
	oO = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	fD = Fn16441(m, oO, iR, -2, iQ, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	iS = 0
	fK = base.B2i32(fD != iS)
	cq = base.B2i32(fD == iS)
	df = e
	Q = fD
	goto aC
cg:
	iU = *(*int32)(unsafe.Add(a, uint32(z)+24))
	oS = m.G0
	cm = oS - 16
	m.G0 = cm
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = -4616189618054758400
	iV = -1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	if oT != 154 {
		dc = iV
		goto aD
	}
	oU = *(*int32)(unsafe.Add(a, uint32(iU)+8))
	m.StepsLeft = b - 1
	oV = Fn16461(m, oU, cm+8)
	a = m.M
	b = m.StepsLeft
	nE = *(*float64)(unsafe.Add(a, uint32(cm)+8))
	if base.F64_gt(nE, float64(1)) != 0 {
		dc = iV
		goto aD
	}
	dc = base.I32_trunc_sat_f64_s(base.F64_mul(nE, float64(1.34217728e+08)))
aD:
	m.G0 = cm + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = dc
	if 0 <= dc {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l1
	m.StepsLeft = b - 1
	Fn16295(m, c, 8895618, d+80)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = oX + 1
	goto M
ch:
	iW = 8388608
	goto ci
N:
	iZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if iZ&1048576 == 0 {
		goto dl
	}
dm:
	i0 = 0
	if z == i0 {
		goto aE
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if i1 <= 0 {
		goto aE
	}
	fE = z + 8
	i2 = i1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(fE)))
	bu = o9
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = pa | -2147483648
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32(cn) <= 138 {
		goto dp
	}
	switch cn - 158 {
	case 0:
		i3 = bu
		goto dq
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto S
	case 15:
		goto T
	default:
	}
	if cn != 139 {
		goto S
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	i3 = pb
dq:
	pc = *(*int32)(unsafe.Add(a, uint32(i3)+20))
	m.StepsLeft = b - 1
	Fn17014(m, pc, i0)
	a = m.M
	b = m.StepsLeft
dr:
	i4 = i2 - 1
	if i4 != 0 {
		fE = fE + 16
		i2 = i4
		goto dn
	}
aE:
	pe = *(*int32)(unsafe.Add(a, uint32(at)+4))
	co = pe
ds:
	if co&10240 != 0 {
		goto dt
	}
du:
	i5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if co&2048 == 0 {
		goto dv
	}
	pk = i5 & 46
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(pk)
	de = co
aF:
	if de&262144 == 0 {
		goto aG
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if pl != 0 {
		goto aG
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(pm)+24)))
	if pn&32 == 0 {
		goto dk
	}
aG:
	i9 = 0
	if de&2621440 == i9 {
		goto dw
	}
	fI = 1
	po = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if uint32(fI) < uint32(po) {
		fJ = fI
		goto aH
	}
	m.StepsLeft = b - 1
	Fn16985(m, c, l1, at)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	fJ = fI
aH:
	fK = 1
	cq = fJ
	df = base.B2i32(iT != i9)
	Q = at
	goto aC
cj:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l1
	m.StepsLeft = b - 1
	Fn16295(m, c, 8788306, d - -64)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o6 + 1
	goto ck
dl:
	o8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 <= o8 {
		co = iZ
		goto ds
	}
	goto dm
T:
	pd = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bu = pd
	goto do
S:
	goto dr
dp:
	if cn == 36 {
		goto T
	}
	if cn != 114 {
		goto S
	}
	goto T
dt:
	pf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pf | 1048576
	goto du
dv:
	if i5&42 == 0 {
		de = co
		goto aF
	}
	pg = m.G0
	cp = pg - 16
	m.G0 = cp
	fF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if fF&32 != 0 {
		fG = 8481548
		goto aI
	}
	if fF&4 != 0 {
		fG = 8463902
		goto aI
	}
	if fF&8 != 0 {
		goto dx
	}
	i6 = 8493421
dy:
	fG = i6
aI:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(cp))) = 8480531
	m.StepsLeft = b - 1
	Fn16295(m, c, 8509231, cp)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	if l1 == 0 {
		goto B
	}
	pi = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = l1
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if fH&81920 != 0 {
		goto B
	}
	if fH&3 == 0 {
		goto dA
	}
dB:
	i8 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if i8 != 0 {
		dd = i8
		goto dz
	}
B:
	m.G0 = cp + 16
	pj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	de = pj
	goto aF
dx:
	i6 = 8482327
	goto dy
dC:
	if fH&1073741824 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(pi)+68)) = i7
	goto B
dA:
	i7 = *(*int32)(unsafe.Add(a, uint32(dd)+36))
	if 0 < i7 {
		goto dC
	}
	goto dB
dw:
	fJ = 1
	goto aH
dD:
	jn = 1
	if fK != 0 {
		jp = cq
		dl = bh
		fO = jn
		dm = Q
		goto az
	}
	fM = cq
	di = bh
	dj = jn
	dk = Q
	fN = e
	goto R
di:
	jf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	jg = 1
	pv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jh = pv & 65536
	if jh != 0 {
		goto dE
	}
	ji = jg
dF:
	jj = 0
	if base.B2i32(E == jj)|jf&16384 != 0 {
		goto dG
	}
	jk = 1
dH:
	if jk == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	if E|jh != 0 {
		goto dI
	}
	jl = 8648975
dJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = jl
	m.StepsLeft = b - 1
	Fn16295(m, c, 8922550, d)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = px + 1
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = bh
	l = d
	F = g
	L = Q
	aY = W
	aZ = e
	goto e
dE:
	ji = E
	goto dF
dG:
	jk = base.B2i32(jf&jg == 0) | base.B2i32(ji == jj)
	goto dH
dI:
	jl = 8414202
	goto dJ
df:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	m.StepsLeft = b - 1
	Fn16295(m, c, 8922692, d+32)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	pB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pB + 1
	H = l0
	u = l1
	h = E
	o = c
	X = z
	aX = dn
	l = d
	F = g
	L = do
	aY = W
	aZ = 0
	goto e
u:
	jD = 1
	if aZ == 0 {
		s = jD
		t = l
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if jE != 0 {
		goto dK
	}
dL:
	if h == 0 {
		goto aJ
	}
	pN = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if pN != 0 {
		goto aJ
	}
	fU = *(*int32)(unsafe.Add(a, uint32(F)+32))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if uint32(pO) <= 1 {
		goto dM
	}
dN:
	qv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	qw = Fn16680(m, H, qv)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	qz = Fn16680(m, H, qy)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if jV != 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	Fn17008(m, fU, h)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = qE | 32768
C:
	rj = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = rj | aY&16385
	s = jD
	t = l
	goto b
dd:
	m.StepsLeft = b - 1
	pI = Fn16396(m, H, jC)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if pI != 0 {
		goto u
	}
	if 1 < ds {
		goto de
	}
	goto u
dK:
	pK = *(*int32)(unsafe.Add(a, uint32(jE)+20))
	m.StepsLeft = b - 1
	pL = Fn16680(m, H, pK)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto dL
aJ:
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(jW)
	qF = 169
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(qF)
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if qG&1 == jW {
		goto aK
	}
	qH = *(*int32)(unsafe.Add(a, uint32(u)+44))
	jX = *(*int32)(unsafe.Add(a, uint32(qH)+40))
	if jX == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	qI = Fn16396(m, H, jX)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
aK:
	if F == 0 {
		goto C
	}
	jY = l + 256
	bv = F
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(jY))) = c0
	*(*int64)(unsafe.Add(a, uint32(jY)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l)+272)) = c0
	*(*int64)(unsafe.Add(a, uint32(l)+280)) = c0
	*(*int64)(unsafe.Add(a, uint32(l)+288)) = c0
	*(*int32)(unsafe.Add(a, uint32(l)+276)) = 10802
	*(*int32)(unsafe.Add(a, uint32(l)+280)) = 10803
	*(*int32)(unsafe.Add(a, uint32(l)+284)) = 10804
	*(*int32)(unsafe.Add(a, uint32(l)+252)) = qK
	*(*int32)(unsafe.Add(a, uint32(l)+296)) = l + 248
	qL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l)+248)) = qL
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if f0 == 0 {
		goto v
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(f0)))
	if jZ <= 0 {
		goto v
	}
	f1 = f0 + 8
	dv = jZ
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if j0 != 0 {
		goto dS
	}
	if dv < 2 {
		goto v
	}
dT:
	f1 = f1 + 16
	dv = dv - 1
	goto dR
dM:
	if fU != 0 {
		goto dU
	}
	dt = 0
dV:
	pQ = m.G0
	du = pQ - 16
	m.G0 = du
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if fV == 0 {
		goto aL
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if pR != 0 {
		goto aL
	}
	if dt != 0 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(du))) = fV
	m.StepsLeft = b - 1
	Fn16295(m, o, 8511096, du)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
dY:
	m.G0 = du + 16
	qt = *(*int32)(unsafe.Add(a, uint32(o)))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(qt)+83)))
	if qu != 0 {
		A = o
		B = l
		goto c
	}
	goto dN
dU:
	pP = *(*int32)(unsafe.Add(a, uint32(fU)+64))
	dt = pP
	goto dV
aM:
	if jP&255 != 90 {
		goto U
	}
	qe = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if qe == 0 {
		goto dZ
	}
d0:
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jQ != 0 {
		goto d1
	}
d2:
	m.StepsLeft = b - 1
	Fn16295(m, o, 8573237, 0)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = L
	goto dY
aL:
	m.StepsLeft = b - 1
	Fn16802(m, o, h, dt)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	jP = qd
	goto aM
dW:
	au = dt
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = *(*int32)(unsafe.Add(a, uint32(au)))
	fW = fV
	fX = pS
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if fY == jF {
		goto d5
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[57]))))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[57]))))
	if p9 != qa {
		goto d6
	}
d7:
	jN = 1
	fW = fW + jN
	fX = fX + jN
	goto d4
d6:
	jO = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if jO != 0 {
		au = jO
		goto d3
	}
	goto dX
d5:
	if fY != 0 {
		goto d7
	}
	pT = *(*int32)(unsafe.Add(a, uint32(o)))
	pU = *(*int32)(unsafe.Add(a, uint32(au)+8))
	m.StepsLeft = b - 1
	pV = Fn16847(m, pT, pU, 0)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = pV
	pX = *(*int32)(unsafe.Add(a, uint32(o)))
	pY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.StepsLeft = b - 1
	pZ = Fn16847(m, pX, pY, 0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = pZ
	jG = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if jG != 0 {
		goto d8
	}
	jI = 0
d9:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if jJ != 0 {
		goto ea
	}
	jL = 0
eb:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = jL
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(au)+17)))
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(p7)
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(jM)
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+20)))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(p8)
	jP = jM
	goto aM
d8:
	p1 = *(*int32)(unsafe.Add(a, uint32(o)))
	jH = 0
	m.StepsLeft = b - 1
	p2 = Fn16828(m, p1, jG, jH, jH)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	jI = p2
	goto d9
ea:
	p4 = *(*int32)(unsafe.Add(a, uint32(o)))
	jK = 0
	m.StepsLeft = b - 1
	p5 = Fn16828(m, p4, jJ, jK, jK)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	jL = p5
	goto eb
U:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(L)+6)))
	if qi&1 == 0 {
		goto w
	}
	qj = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if qj == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	Fn16295(m, o, 8480183, 0)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	goto w
dZ:
	qf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if qf == 0 {
		goto U
	}
	goto d0
d1:
	qg = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if qg == 1 {
		goto U
	}
	goto d2
f:
	jR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if jR != 0 {
		goto ed
	}
ee:
	jS = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if jS != 0 {
		goto ef
	}
eg:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	qn = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(qn)
	qo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(qo)
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(jT)
	qp = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(qp)
	if jT != 87 {
		goto w
	}
	m.StepsLeft = b - 1
	I = Fn16258(m, fZ, 52)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if I != 0 {
		goto eh
	}
ei:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = I
	goto w
ej:
	if bi == 12251113 {
		av = 12251184
		goto f
	}
	if bi == 12251124 {
		av = 12251200
		goto f
	}
	if bi == 12251129 {
		av = 12251216
		goto f
	}
	if bi == 12251142 {
		av = 12251232
		goto f
	}
	if bi == 12251152 {
		av = 12251248
		goto f
	}
	if bi == 12251158 {
		av = 12251264
		goto f
	}
	if bi != 12251163 {
		goto w
	}
	av = 12251280
	goto f
ec:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if bi != 12251102 {
		goto ej
	}
	av = 12251168
	goto f
ed:
	m.StepsLeft = b - 1
	Fn16239(m, fZ, jR)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn16239(m, fZ, jS)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	goto eg
eh:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = ch
	*(*int64)(unsafe.Add(a, uint32(I))) = ch
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = ch
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = ch
	qr = 65535
	*(*uint16)(unsafe.Add(a, uint32(I)+34)) = uint16(qr)
	qs = 156
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(qs)
	jU = 1
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = jU
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = jU
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 276826112
	goto ei
dO:
	m.StepsLeft = b - 1
	qB = Fn16396(m, H, jV)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	goto dP
ek:
	if L == 0 {
		goto C
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+28)))
	rg = re + rf
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(rg)
	rh = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	ri = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = rh | (ri&134221824 ^ 134217744)
	goto C
v:
	j1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if j1 == 0 {
		goto n
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(j1)+20))
	if f2 == 0 {
		goto n
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if j2 <= 0 {
		goto n
	}
	f3 = f2 + 8
	dw = j2
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if j3 != 0 {
		goto em
	}
	if dw < 2 {
		goto n
	}
en:
	f3 = f3 + 16
	dw = dw - 1
	goto el
dS:
	m.StepsLeft = b - 1
	qM = Fn16396(m, l+272, j0)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	if qM != 0 {
		goto v
	}
	if 1 < dv {
		goto dT
	}
	goto v
n:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if qQ&1 == 0 {
		goto aN
	}
	qR = *(*int32)(unsafe.Add(a, uint32(u)+44))
	j4 = *(*int32)(unsafe.Add(a, uint32(qR)+40))
	if j4 == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	qS = Fn16396(m, l+272, j4)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
aN:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+264))
	if Y == 0 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	qU = *(*int32)(unsafe.Add(a, uint32(a0)+364))
	if uint32(qU) <= uint32(Y) {
		goto aO
	}
	qV = *(*int32)(unsafe.Add(a, uint32(a0)+356))
	if uint32(qV) <= uint32(Y) {
		goto eo
	}
	qX = *(*int32)(unsafe.Add(a, uint32(a0)+360))
	if uint32(Y) < uint32(qX) {
		goto aO
	}
	qY = *(*int32)(unsafe.Add(a, uint32(a0)+344))
	*(*int32)(unsafe.Add(a, uint32(Y))) = qY
	*(*int32)(unsafe.Add(a, uint32(a0)+344)) = Y
D:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+292)))
	j6 = 0
	if base.B2i32(j5 == j6)|j5&1 == j6 {
		goto ep
	}
	goto ek
em:
	m.StepsLeft = b - 1
	qO = Fn16396(m, l+272, j3)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	if qO != 0 {
		goto n
	}
	if 1 < dw {
		goto en
	}
	goto n
aO:
	qZ = *(*int32)(unsafe.Add(a, uint32(a0)+536))
	if qZ != 0 {
		goto eq
	}
	q1 = *(*int32)(unsafe.Add(a, _consts[58]))
	if q1 != 0 {
		goto er
	}
es:
	q9 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[q9].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	goto D
eo:
	qW = *(*int32)(unsafe.Add(a, uint32(a0)+352))
	*(*int32)(unsafe.Add(a, uint32(Y))) = qW
	*(*int32)(unsafe.Add(a, uint32(a0)+352)) = Y
	goto D
eq:
	m.StepsLeft = b - 1
	Fn16238(m, a0, Y)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	goto D
er:
	q2 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	q3 = m.T0[q2].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	q5 = 13710252
	q6 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = q6 - q3
	q7 = 13710288
	q8 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = q8 - 1
	goto es
ep:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+28)))
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	rd = rb + rc + 1
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(rd)
	j7 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if j7 != 0 {
		bv = j7
		goto dQ
	}
	goto C
bC:
	j8 = 2
	goto bD
bP:
	ka = 8482327
	goto bQ
et:
	if f5&1073741824 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(rm)+68)) = kb
	goto z
bS:
	kb = *(*int32)(unsafe.Add(a, uint32(dy)+36))
	if 0 < kb {
		goto et
	}
	goto bT
bU:
	bG = e
	bj = dz
	f6 = j9
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(dA))) = l1
	goto bY
b0:
	*(*int32)(unsafe.Add(a, uint32(dB))) = l1 + 44
	goto L
b1:
	bH = cs
	bw = cr
	bI = 0
	bJ = bk
	bK = bj
	bL = e
	bM = ct
	goto m
b2:
	bH = cs
	bw = cr
	bI = 0
	bJ = bk
	bK = bj
	bL = e
	bM = ct
	goto m
aP:
	dD = 0
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[63]))))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(dD+bG))))
	if gd == kl {
		goto ev
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[57]))))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+uint32(_consts[57]))))
	if rC != rD {
		bH = cs
		bw = cr
		bI = bG
		bJ = bk
		bK = bj
		bL = kk
		bM = ct
		goto m
	}
ew:
	dD = dD + 1
	goto eu
aQ:
	if f8 != kj {
		bH = cs
		bw = cr
		bI = bG
		bJ = bk
		bK = bj
		bL = gc
		bM = ct
		goto m
	}
	kk = gc
	goto aP
b3:
	kj = 0
	gc = e
	goto aQ
ex:
	kk = e
	goto aP
b7:
	ki = dC + 1
	if ki != f8 {
		dC = ki
		goto b4
	}
	goto ex
b6:
	if gb != 0 {
		goto b8
	}
	rx = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	kj = dC
	gc = rx
	goto aQ
ev:
	if gd != 0 {
		goto ew
	}
	km = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	rA = *(*int32)(unsafe.Add(a, uint32(km)))
	rB = *(*int32)(unsafe.Add(a, uint32(km)+12))
	bH = cs
	bw = cr
	bI = rA
	bJ = bk
	bK = bj
	bL = rB
	bM = ct
	goto m
o:
	vq = *(*int32)(unsafe.Add(a, uint32(as)+372))
	if vq == 0 {
		goto g
	}
	if a6 != 0 {
		goto ey
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(a8 == 0)|base.B2i32(h1 != 168)&base.B2i32(h1 != 78) != 0 {
		goto g
	}
	ns = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(i)))
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+16))
	nt = -1
	h2 = vG + 12
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = nt + 1
	vH = *(*int32)(unsafe.Add(a, uint32(h2)))
	if vH != a8 {
		nt = nu
		h2 = h2 + 16
		goto ez
	}
	if h1 == 78 {
		ny = b6
		goto aR
	}
	nv = *(*int32)(unsafe.Add(a, uint32(ns)))
	if nv <= 0 {
		goto g
	}
	vI = *(*int32)(unsafe.Add(a, uint32(br)))
	nw = nv
	e9 = ns + 16
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(e9+8)))
	if vI == vJ {
		ny = e9
		goto aR
	}
	nx = nw - 1
	if nx != 0 {
		nw = nx
		e9 = e9 + 48
		goto eA
	}
g:
	h3 = 1
	vQ = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = vQ + h3
	if ar == a7 {
		s = h3
		t = j
		goto b
	}
	nD = ar
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int32)(unsafe.Add(a, uint32(nD)+12))
	vR = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	*(*int32)(unsafe.Add(a, uint32(fb)+16)) = vR + 1
	if fb != a7 {
		nD = fb
		goto eB
	}
	s = h3
	t = j
	goto b
p:
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if vh&129 == 0 {
		goto eC
	}
eD:
	if aV == 0 {
		goto aS
	}
	e5 = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if 0 <= e5 {
		goto eE
	}
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+13)))
	vp = vo | 32768
	*(*uint16)(unsafe.Add(a, uint32(aV)+13)) = uint16(vp)
aS:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cg)
	if cc == 0 {
		s = 2
		t = j
		goto b
	}
	a6 = cd
	a7 = ce
	a8 = cf
	goto o
eF:
	hL = *(*int32)(unsafe.Add(a, uint32(br)))
	if hL == 2 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	if u2&8 != 0 {
		goto eH
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k)
	if k < 0 {
		goto eI
	}
	hV = 1
	if 31 < uint32(k) {
		goto eJ
	}
	hW = hV << (uint(k) % 32)
eK:
	if hL == 0 {
		goto eL
	}
	vg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	*(*int32)(unsafe.Add(a, uint32(i)+172)) = vg | hW
	hX = hV
aT:
	cc = hX
	cd = p
	aV = 0
	ce = r
	cf = cX
	cg = 78
	goto p
V:
	if p != 0 {
		goto eM
	}
eN:
	if eP != 0 {
		goto eO
	}
	eQ = 8673592
eP:
	if b5 != 0 {
		goto eQ
	}
	if hH == 0 {
		goto eR
	}
	if eP == 0 {
		goto aU
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(em)+4)))
	if uI&128 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = 8577203
	m.StepsLeft = b - 1
	Fn16295(m, i, 8835219, j+176)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
W:
	if f == 0 {
		goto E
	}
	uL = *(*int32)(unsafe.Add(a, uint32(i)))
	eR = f
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if hJ&81920 != 0 {
		goto E
	}
	if hJ&3 == 0 {
		goto eT
	}
eU:
	mN = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if mN != 0 {
		eR = mN
		goto eS
	}
E:
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+27)))
	uN = uM | 256
	*(*uint16)(unsafe.Add(a, uint32(i)+27)) = uint16(uN)
	uO = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = uO + 1
	mO = 0
	cc = mO
	cd = mO
	aV = aT
	ce = eO
	cf = aU
	cg = 122
	goto p
aV:
	mI = 1
	hG = mB
	eO = 0
	hH = mI
	eP = mI
	goto V
aW:
	uq = 171
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(uq)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hD | mH
	s = 1
	t = j
	goto b
eV:
	cc = ml
	cd = p
	aV = aT
	ce = r
	cf = aU
	cg = 168
	goto p
eW:
	mB = -1
	if D != 0 {
		goto eX
	}
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hD&128 == 0 {
		goto aX
	}
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(as)+201)))
	if ui != 0 {
		goto aY
	}
	nF = *(*int64)(unsafe.Add(a, uint32(as)+32))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+26)))
	if uj&1 != 0 {
		goto eY
	}
	mD = 30
eZ:
	if int32(uint32(base.I32_wrap_i64(nF))>>(uint(mD)%32))&1 == 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(j)+224)) = q
	m.StepsLeft = b - 1
	Fn16233(m, 28, 8932367, j+224)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = 0
	ul = 118
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ul)
	s = 1
	t = j
	goto b
X:
	if b5|el != 0 {
		eD = el
		aU = en
		cY = cV
		goto Y
	}
	cW = 0
	eq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if eq == cW {
		a5 = cW
		goto q
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	if ti&8 != 0 {
		goto e0
	}
	if base.B2i32(D == 0)|base.B2i32(hd == 129) != 0 {
		goto aZ
	}
	es = 0
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[64]))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(es+D))))
	if hg == lK {
		goto e2
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[57]))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(lK)+uint32(_consts[57]))))
	if to != tp {
		goto aZ
	}
e3:
	es = es + 1
	goto e1
bF:
	f = dE
	p = dF
	i = dG
	q = dH
	j = dI
	ar = dJ
	D = dK
	aT = dL
	b5 = dM
	el = 0
	r = cu
	as = dN
	em = dO
	en = dP
	br = dQ
	b6 = dR
	cV = dS
	b7 = dT
	eo = dU
	ep = dV
	goto X
a0:
	if b4 == 0 {
		goto e4
	}
	te = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(ek))) = lI
	*(*int32)(unsafe.Add(a, uint32(ej))) = te
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+12)))
	if tf&72 != 0 {
		goto e5
	}
e6:
	th = *(*int32)(unsafe.Add(a, uint32(lI)+60))
	f = cU
	p = gY
	i = gZ
	q = g0
	j = g1
	ar = g2
	D = g3
	aT = b4
	b5 = g4
	el = g5
	r = g6
	as = g7
	em = g8
	en = th
	br = ej
	b6 = g9
	cV = ha
	b7 = ek
	eo = hb
	ep = hc
	goto X
bG:
	cU = dE
	gY = dF
	gZ = dG
	g0 = dH
	g1 = dI
	g2 = dJ
	g3 = dK
	b4 = dL
	g4 = dM
	g5 = 0
	g6 = cu
	g7 = dN
	g8 = dO
	lH = dP
	ej = dQ
	g9 = dR
	ha = dS
	ek = dT
	hb = dU
	hc = dV
	goto a0
e7:
	cU = ay
	gY = az
	gZ = aA
	g0 = aB
	g1 = aC
	g2 = aD
	g3 = aE
	b4 = aF
	g4 = aG
	g5 = aH
	g6 = aI
	g7 = aJ
	g8 = aK
	lH = aL
	ej = aM
	g9 = aN
	ha = aO
	ek = aP
	hb = aQ
	hc = aS
	goto a0
d:
	lG = a4 + 1
	td = *(*int32)(unsafe.Add(a, uint32(aR)))
	if lG < td {
		bx = ay
		cv = az
		bl = aA
		J = a3 + 48
		Z = aB
		bm = aC
		cw = aD
		aw = aE
		cx = aF
		bn = aG
		cy = aH
		cz = aI
		by = aJ
		cA = aK
		cB = aL
		cC = aM
		cD = aN
		cE = aO
		cF = aP
		cG = aQ
		cH = aR
		cI = lG
		cJ = aS
		goto bH
	}
	goto e7
s:
	eg = 0
	if U == eg {
		eh = eg
		goto a1
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if k8 == 0 {
		eh = eg
		goto a1
	}
	gI = U + 1
	k9 = k8
	la = eg
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(k9&255)+uint32(_consts[57]))))
	lb = sA + la
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if lc != 0 {
		gI = gI + 1
		k9 = lc
		la = lb
		goto e8
	}
	eh = lb
a1:
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+34)))
	ld = eh & 255
	le = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(a2+eh&15)+64)))
	lg = le + lf*12
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(lg)+7)))
	if ld != sC {
		goto a2
	}
	sD = *(*int32)(unsafe.Add(a, uint32(lg)))
	gJ = U
	gK = sD
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if gL == lh {
		goto fa
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[57]))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(lh)+uint32(_consts[57]))))
	if sE != sF {
		goto a2
	}
fb:
	li = 1
	gJ = gJ + li
	gK = gK + li
	goto e9
Z:
	if base.B2i32(aw == 0)|gC != 0 {
		ay = bx
		az = ea
		aA = bl
		a3 = J
		aB = Z
		aC = bm
		aD = cw
		aE = aw
		aF = eb
		aG = bn
		aH = ec
		aI = cz
		aJ = by
		aK = cA
		aL = cB
		aM = cC
		aN = cD
		aO = ed
		aP = cF
		aQ = cG
		aR = cH
		a4 = cI
		aS = cJ
		goto d
	}
	aa = bx
	ab = ea
	N = bl
	S = J
	ac = Z
	ad = bm
	ae = cw
	K = aw
	af = eb
	G = bn
	ag = ec
	ah = cz
	ai = by
	aj = cA
	O = cB
	ak = cC
	al = cD
	a1 = gf
	am = ed
	T = cF
	an = cG
	ao = cH
	ap = cI
	aq = cJ
	goto bJ
fc:
	ea = gz
	gC = gA
	eb = J
	ec = gB
	ed = k1
	goto Z
bI:
	rI = *(*int32)(unsafe.Add(a, uint32(J)+44))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	gg = *(*int32)(unsafe.Add(a, uint32(rJ)+20))
	ko = *(*int32)(unsafe.Add(a, uint32(gg)))
	if ko <= 0 {
		goto fd
	}
	kp = 0
	C = cv
	dX = kp
	cK = kp
	bz = cx
	R = cy
	dY = ko
	cL = cE
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+272)) = gh
	dZ = gg + 8 + dX<<4
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+9)))
	kq = 3
	d0 = rK & kq
	kr = bm + 272
	if base.B2i32(d0 != 2)&(base.B2i32(kr == gh)|base.B2i32(d0 != kq)) != 0 {
		d9 = gh
		goto F
	}
	ks = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	bN = 1
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = ks + bN
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d1-1))))
	ku = 0
	if base.B2i32(kt == ku)|base.B2i32(kt == 46) == ku {
		goto fg
	}
	if bn == 0 {
		goto a3
	}
	if bN == 1 {
		goto aa
	}
	gi = ks
	kv = bN
	d2 = bn
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if kw != 0 {
		goto fi
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(rM)+uint32(_consts[57]))))
	kA = 0
	kB = rN
fj:
	if kA == kB {
		goto aa
	}
x:
	gr = 0
a4:
	if gr == 0 {
		cN = C
		cO = cK
		cP = bz
		cQ = R
		cR = dY
		cS = cL
		goto ab
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bm)+272))
	if r1 == 0 {
		goto fk
	}
	if 0 < R {
		cN = C
		cO = cK
		cP = bz
		cQ = R
		cR = dY
		cS = cL
		goto ab
	}
	gz = C
	gA = cK
	gB = R
fl:
	*(*uint16)(unsafe.Add(a, uint32(bx)+32)) = uint16(dX)
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+9)))
	sm = k0 | 64
	*(*uint16)(unsafe.Add(a, uint32(dZ)+9)) = uint16(sm)
	k1 = cL + 1
	if k0&128 != 0 {
		goto fc
	}
	sn = *(*int32)(unsafe.Add(a, uint32(gg)))
	cN = gz
	cO = gA
	cP = J
	cQ = gB
	cR = sn
	cS = k1
ab:
	k2 = dX + 1
	if k2 < cR {
		C = cN
		dX = k2
		cK = cO
		bz = cP
		R = cQ
		dY = cR
		cL = cS
		goto fe
	}
	ea = cN
	gC = cO
	eb = cP
	ec = cQ
	ed = cS
	goto Z
fd:
	ea = cv
	gC = 0
	eb = cx
	ec = cy
	ed = cE
	goto Z
F:
	gr = d9
	goto a4
fg:
	bN = bN + 1
	goto ff
a3:
	bO = 0
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(bO+d1))))
	kD = 0
	if base.B2i32(kC == kD)|base.B2i32(kC == 46) == kD {
		goto fn
	}
	kE = bO + 1
	if aw == 0 {
		goto a5
	}
	if bO == 0 {
		goto ac
	}
	gj = d1
	kF = kE
	d4 = aw
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if kG != 0 {
		goto fp
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(rQ)+uint32(_consts[57]))))
	kK = 0
	kL = rR
fq:
	if kK == kL {
		goto ac
	}
	goto x
aa:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+bn-1))))
	if rO == 0 {
		goto a3
	}
	goto x
fi:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+uint32(_consts[57]))))
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(rL)+uint32(_consts[57]))))
	if kx != ky {
		kA = kx
		kB = ky
		goto fj
	}
	d3 = 1
	kz = kv - d3
	if uint32(d3) < uint32(kz) {
		gi = gi + d3
		kv = kz
		d2 = d2 + d3
		goto fh
	}
	goto aa
fn:
	bO = bO + 1
	goto fm
a5:
	if Z == 0 {
		goto G
	}
	switch d0 - 2 {
	case 0:
		goto fr
	case 1:
		goto fs
	default:
		d9 = 1
		goto F
	}
ac:
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(bO+aw))))
	if rS == 0 {
		goto a5
	}
	goto x
fp:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+uint32(_consts[57]))))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(rP)+uint32(_consts[57]))))
	if kH != kI {
		kK = kH
		kL = kI
		goto fq
	}
	d5 = 1
	kJ = kF - d5
	if uint32(d5) < uint32(kJ) {
		gj = gj + d5
		kF = kJ
		d4 = d4 + d5
		goto fo
	}
	goto ac
G:
	kR = 1
	if d0 != 3 {
		d9 = kR
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = 1
	d9 = kR
	goto F
fs:
	d6 = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d6+Z))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[65]))))
	if gn == kO {
		goto fu
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[57]))))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[57]))))
	if rV == rW {
		goto a6
	}
	d7 = 0
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d7+Z))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[66]))))
	if gp == kP {
		goto fw
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[57]))))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[57]))))
	if rX == rY {
		goto a7
	}
	d8 = 0
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(d8+Z))))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[67]))))
	if gq == kQ {
		goto fy
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[57]))))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+uint32(_consts[57]))))
	if rZ == r0 {
		goto a8
	}
	goto x
fr:
	gk = kE + d1
	gl = Z
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if gm == kM {
		goto fA
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+uint32(_consts[57]))))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+uint32(_consts[57]))))
	if rT != rU {
		goto x
	}
fB:
	kN = 1
	gk = gk + kN
	gl = gl + kN
	goto fz
fA:
	if gm != 0 {
		goto fB
	}
	gr = 1
	goto a4
a6:
	d6 = d6 + 1
	goto ft
fu:
	if gn == 0 {
		goto G
	}
	goto a6
a7:
	d7 = d7 + 1
	goto fv
fw:
	if gp == 0 {
		goto G
	}
	goto a7
a8:
	d8 = d8 + 1
	goto fx
fy:
	if gq == 0 {
		goto G
	}
	goto a8
fk:
	if R <= 0 {
		goto ad
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+14)))
	if r2&8 == 0 {
		goto H
	}
	kS = *(*int32)(unsafe.Add(a, uint32(J)+40))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	if kT <= 0 {
		goto H
	}
	gs = 0
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(kS+4+gs<<2)))
	gt = Z
	gu = r3
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if gv == kU {
		goto fE
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[57]))))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+uint32(_consts[57]))))
	if r5 != r6 {
		goto fF
	}
fG:
	kW = 1
	gt = gt + kW
	gu = gu + kW
	goto fD
k:
	kZ = 1
	gz = bA
	gA = kZ
	gB = bB + kZ
	goto fl
ad:
	bA = C
	bB = R
	goto k
fH:
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+32)))
	r9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	v = Fn16258(m, r9, 52)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	if v == 0 {
		goto ad
	}
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(v))) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ci
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = kY
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ci
	sb = 65535
	*(*uint16)(unsafe.Add(a, uint32(v)+34)) = uint16(sb)
	sc = 168
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(sc)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+32)) = uint16(r8)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2097152
	sd = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	se = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = se
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = sd
	if C == kY {
		goto fI
	}
	gx = *(*int32)(unsafe.Add(a, uint32(C)))
	si = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if si <= gx {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gx + 1
	gy = C + gx<<4
	*(*int32)(unsafe.Add(a, uint32(gy+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(gy+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(gy+8))) = v
	goto ad
H:
	gw = 0
	if C == gw {
		bA = gw
		bB = R
		goto k
	}
	m.StepsLeft = b - 1
	Fn16416(m, by, C)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	bA = gw
	bB = R
	goto k
fF:
	kX = gs + 1
	if kX != kT {
		gs = kX
		goto fC
	}
	goto H
fE:
	if gv != 0 {
		goto fG
	}
	if J == bz {
		goto H
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if kV&16 == 0 {
		cN = C
		cO = cK
		cP = bz
		cQ = R
		cR = dY
		cS = cL
		goto ab
	}
	if kV&8 != 0 {
		goto fH
	}
	cM = 0
	if C == cM {
		bA = cM
		bB = cM
		goto k
	}
	m.StepsLeft = b - 1
	Fn16416(m, by, C)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	bA = cM
	bB = cM
	goto k
fI:
	sf = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	sg = Fn16770(m, sf, v)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	bA = sg
	bB = R
	goto k
fJ:
	sj = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	sk = Fn16839(m, sj, C, v)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	bA = sk
	bB = R
	goto k
ae:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(N)+242)))
	if base.B2i32(gD == 0)|base.B2i32(uint32(sy) < 2) != 0 {
		bo = aa
		x = ab
		ax = N
		P = S
		U = ac
		bP = ad
		bQ = ae
		bR = K
		bp = af
		bS = G
		V = ag
		bT = ah
		bq = ai
		bU = aj
		bV = O
		bW = ak
		bX = al
		a2 = a1
		bC = am
		bY = T
		bZ = an
		b0 = ao
		b1 = ap
		b2 = aq
		goto s
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+300))
	if k6 == 0 {
		bo = aa
		x = ab
		ax = N
		P = S
		U = ac
		bP = ad
		bQ = ae
		bR = K
		bp = af
		bS = G
		V = ag
		bT = ah
		bq = ai
		bU = aj
		bV = O
		bW = ak
		bX = al
		a2 = a1
		bC = am
		bY = T
		bZ = an
		b0 = ao
		b1 = ap
		b2 = aq
		goto s
	}
	ef = k6
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ef)))
	if T == sz {
		goto fL
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	if k7 != 0 {
		ef = k7
		goto fK
	}
	bo = aa
	x = ab
	ax = N
	P = S
	U = ac
	bP = ad
	bQ = ae
	bR = K
	bp = af
	bS = G
	V = ag
	bT = ah
	bq = ai
	bU = aj
	bV = O
	bW = ak
	bX = al
	a2 = a1
	bC = am
	bY = T
	bZ = an
	b0 = ao
	b1 = ap
	b2 = aq
	goto s
bK:
	gE = K
	gF = gD
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if gG == k3 {
		goto fN
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+uint32(_consts[57]))))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+uint32(_consts[57]))))
	if sr != ss {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
fO:
	k4 = 1
	gE = gE + k4
	gF = gF + k4
	goto fM
fN:
	if gG != 0 {
		goto fO
	}
	goto ae
bN:
	sw = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if sw != 1 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	m.StepsLeft = b - 1
	sx = Fn17018(m, K, a1, G)
	a = m.M
	b = m.StepsLeft
	if sx == 0 {
		ay = aa
		az = ab
		aA = N
		a3 = S
		aB = ac
		aC = ad
		aD = ae
		aE = K
		aF = af
		aG = G
		aH = ag
		aI = ah
		aJ = ai
		aK = aj
		aL = O
		aM = ak
		aN = al
		aO = am
		aP = T
		aQ = an
		aR = ao
		a4 = ap
		aS = aq
		goto d
	}
	goto ae
bM:
	if gH != 0 {
		goto bO
	}
	goto ae
fL:
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	bo = aa
	x = ab
	ax = N
	P = S
	U = ac
	bP = ad
	bQ = ae
	bR = K
	bp = af
	bS = G
	V = ag
	bT = ah
	bq = ai
	bU = aj
	bV = O
	bW = ak
	bX = al
	a2 = a1
	bC = am
	bY = T
	bZ = an
	b0 = ao
	b1 = ap
	b2 = aq
	goto s
a9:
	if gX == 0 {
		goto fP
	}
	lD = gW
	lE = gX
	lF = bC
fQ:
	ay = bo
	az = lz
	aA = ax
	a3 = P
	aB = U
	aC = bP
	aD = bQ
	aE = bR
	aF = lD
	aG = bS
	aH = lE
	aI = bT
	aJ = bq
	aK = bU
	aL = bV
	aM = bW
	aN = bX
	aO = lF
	aP = bY
	aQ = bZ
	aR = b0
	a4 = b1
	aS = b2
	goto d
fR:
	if b3 < 0 {
		goto fS
	}
	if V <= 0 {
		goto af
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+14)))
	if sK&8 == 0 {
		goto ag
	}
	lq = *(*int32)(unsafe.Add(a, uint32(P)+40))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	if lr <= 0 {
		goto ag
	}
	gP = 0
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sL = *(*int32)(unsafe.Add(a, uint32(lq+4+gP<<2)))
	gQ = U
	gR = sL
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	if gS == ls {
		goto fV
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+uint32(_consts[57]))))
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(ls)+uint32(_consts[57]))))
	if sN != sO {
		goto fW
	}
fX:
	lu = 1
	gQ = gQ + lu
	gR = gR + lu
	goto fU
ah:
	goto fR
a2:
	lj = 1
	lk = base.I32_extend16_s(sB)
	if lk <= lj {
		goto fY
	}
	ll = lk
fZ:
	ei = 0
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = le + ei*12
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+7)))
	if sG != ld {
		goto ba
	}
	sH = *(*int32)(unsafe.Add(a, uint32(lm)))
	gM = U
	gN = sH
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if gO == ln {
		goto f2
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+uint32(_consts[57]))))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(ln)+uint32(_consts[57]))))
	if sI != sJ {
		goto ba
	}
f3:
	lo = 1
	gM = gM + lo
	gN = gN + lo
	goto f1
fa:
	if gL != 0 {
		goto fb
	}
	b3 = lf
	goto ah
fY:
	ll = lj
	goto fZ
f4:
	b3 = -1
	goto ah
ba:
	lp = ei + 1
	if lp != ll {
		ei = lp
		goto f0
	}
	goto f4
f2:
	if gO != 0 {
		goto f3
	}
	b3 = ei
	goto ah
fS:
	lz = x
	gW = bp
	gX = V
	goto a9
l:
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(a2)+32)))
	if s4 == b3 {
		goto f5
	}
f6:
	lx = b3
f7:
	*(*uint16)(unsafe.Add(a, uint32(bo)+32)) = uint16(lx)
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+14)))
	if s6&64 != 0 {
		goto f8
	}
f9:
	lz = bD
	gW = P
	gX = bE + 1
	goto a9
af:
	bD = x
	bE = V
	goto l
ga:
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+32)))
	sR = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	w = Fn16258(m, sR, 52)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if w == 0 {
		goto af
	}
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = cj
	*(*int64)(unsafe.Add(a, uint32(w))) = cj
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cj
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = lw
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = cj
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cj
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cj
	sT = 65535
	*(*uint16)(unsafe.Add(a, uint32(w)+34)) = uint16(sT)
	sU = 168
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(sU)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+32)) = uint16(sQ)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 2097152
	sV = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	sW = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = sW
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = sV
	if x == lw {
		goto gb
	}
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	s0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if s0 <= gU {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gU + 1
	gV = x + gU<<4
	*(*int32)(unsafe.Add(a, uint32(gV+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(gV+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(gV+8))) = w
	goto af
ag:
	gT = 0
	if x == gT {
		bD = gT
		bE = V
		goto l
	}
	m.StepsLeft = b - 1
	Fn16416(m, bq, x)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	bD = gT
	bE = V
	goto l
fW:
	lv = gP + 1
	if lv != lr {
		gP = lv
		goto fT
	}
	goto ag
fV:
	if gS != 0 {
		goto fX
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if lt&16 == 0 {
		ay = bo
		az = x
		aA = ax
		a3 = P
		aB = U
		aC = bP
		aD = bQ
		aE = bR
		aF = bp
		aG = bS
		aH = V
		aI = bT
		aJ = bq
		aK = bU
		aL = bV
		aM = bW
		aN = bX
		aO = bC
		aP = bY
		aQ = bZ
		aR = b0
		a4 = b1
		aS = b2
		goto d
	}
	if lt&8 != 0 {
		goto ga
	}
	cT = 0
	if x == cT {
		bD = cT
		bE = cT
		goto l
	}
	m.StepsLeft = b - 1
	Fn16416(m, bq, x)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	bD = cT
	bE = cT
	goto l
gb:
	sX = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	sY = Fn16770(m, sX, w)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	bD = sY
	bE = V
	goto l
gc:
	s1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	s2 = Fn16839(m, s1, x, w)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	bD = s2
	bE = V
	goto l
f5:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+242)))
	if uint32(s5) < 2 {
		lx = 65535
		goto f7
	}
	goto f6
f8:
	s7 = *(*int32)(unsafe.Add(a, uint32(P)+44))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+20))
	ly = s9 + b3<<4 + 17
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(ly))))
	tb = ta | 64
	*(*uint16)(unsafe.Add(a, uint32(ly))) = uint16(tb)
	goto f9
fP:
	tc = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	lA = tc & 512
	if lA != 0 {
		goto gd
	}
	lB = P
ge:
	lC = 0
	lD = lB
	lE = lC
	lF = base.B2i32(int32(uint32(lA)>>9) == lC) + bC
	goto fQ
gd:
	lB = gW
	goto ge
e4:
	f = cU
	p = gY
	i = gZ
	q = g0
	j = g1
	ar = g2
	D = g3
	aT = 0
	b5 = g4
	el = g5
	r = g6
	as = g7
	em = g8
	en = lH
	br = ej
	b6 = g9
	cV = ha
	b7 = ek
	eo = hb
	ep = hc
	goto X
e5:
	tg = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = tg | 2097152
	goto e6
Y:
	mf = 0
	if base.B2i32(aT == mf)|(eD|base.B2i32(cY <= mf)) != 0 {
		eI = eD
		goto bb
	}
	eE = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if eE&40 != 0 {
		b9 = eE
		goto I
	}
	eF = 0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(eF+q))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[65]))))
	if hv == mg {
		goto gg
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[57]))))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(mg)+uint32(_consts[57]))))
	if tT == tU {
		goto bc
	}
	eG = 0
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(eG+q))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[66]))))
	if hw == mh {
		goto gi
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[57]))))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[57]))))
	if tV == tW {
		goto bd
	}
	eH = 0
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(eH+q))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[67]))))
	if hx == mi {
		goto gk
	}
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+uint32(_consts[57]))))
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+uint32(_consts[57]))))
	if tX != tY {
		b9 = eE
		goto I
	}
gl:
	eH = eH + 1
	goto gj
q:
	if D == 0 {
		n = a5
		goto h
	}
	ts = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ts&512 == 0 {
		n = a5
		goto h
	}
	lM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if lM == 0 {
		n = a5
		goto h
	}
	eu = 0
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[68]))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(eu+D))))
	if hj == lN {
		goto gn
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[57]))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+uint32(_consts[57]))))
	if tw != tx {
		n = a5
		goto h
	}
gp:
	eu = eu + 1
	goto gm
ai:
	*(*int32)(unsafe.Add(a, uint32(br))) = hi
	a5 = eq
	goto q
e0:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+25)))
	if tj&4 == 0 {
		a5 = cW
		goto q
	}
	if D == 0 {
		goto aj
	}
	tk = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(er+D))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(er+tk))))
	if he == lJ {
		goto gr
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[57]))))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+uint32(_consts[57]))))
	if tl != tm {
		goto gs
	}
gt:
	er = er + 1
	goto gq
aj:
	hi = base.B2i32(hd != 129)
	goto ai
gs:
	hf = 0
	m.StepsLeft = b - 1
	tn = Fn17018(m, D, eq, hf)
	a = m.M
	b = m.StepsLeft
	if tn == hf {
		a5 = hf
		goto q
	}
	goto aj
gr:
	if he != 0 {
		goto gt
	}
	goto aj
aZ:
	if base.B2i32(D == 0)|base.B2i32(hd == 128) != 0 {
		a5 = cW
		goto q
	}
	et = 0
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[69]))))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(et+D))))
	if hh == lL {
		goto gv
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[57]))))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+uint32(_consts[57]))))
	if tq == tr {
		goto be
	}
	a5 = cW
	goto q
e2:
	if hg != 0 {
		goto e3
	}
	hi = 1
	goto ai
be:
	et = et + 1
	goto gu
gv:
	if hh != 0 {
		goto be
	}
	hi = 0
	goto ai
h:
	hk = 0
	if n == hk {
		eD = hk
		aU = en
		cY = cV
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n)+60))
	ex = 0
	if q == ex {
		ey = ex
		goto bf
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if lR == 0 {
		ey = ex
		goto bf
	}
	hl = q + 1
	lS = lR
	lT = ex
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(lS&255)+uint32(_consts[57]))))
	lU = ty + lT
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	if lV != 0 {
		hl = hl + 1
		lS = lV
		lT = lU
		goto gw
	}
	ey = lU
bf:
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	lW = ey & 255
	lX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(n+ey&15)+64)))
	lZ = lX + lY*12
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(lZ)+7)))
	if lW != tA {
		goto bg
	}
	tB = *(*int32)(unsafe.Add(a, uint32(lZ)))
	hm = q
	hn = tB
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if ho == l2 {
		goto gy
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[57]))))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[57]))))
	if tC != tD {
		goto bg
	}
gz:
	l3 = 1
	hm = hm + l3
	hn = hn + l3
	goto gx
gn:
	if hj != 0 {
		goto gp
	}
	lO = 2
	*(*int32)(unsafe.Add(a, uint32(br))) = lO
	tt = *(*int32)(unsafe.Add(a, uint32(lM)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(tt)+16))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(tu) < uint32(lO) {
		n = ev
		goto h
	}
	lP = *(*int32)(unsafe.Add(a, uint32(i)+300))
	if lP == 0 {
		n = ev
		goto h
	}
	ew = lP
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tv = *(*int32)(unsafe.Add(a, uint32(ew)))
	if b7 == tv {
		goto gB
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	if lQ != 0 {
		ew = lQ
		goto gA
	}
	n = ev
	goto h
gB:
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	n = ev
	goto h
J:
	tS = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	if k < tS {
		goto eF
	}
	eD = hk
	aU = cX
	cY = cV + 1
	goto Y
gC:
	if b8 < 0 {
		goto gD
	}
	tQ = int32(*(*int16)(unsafe.Add(a, uint32(n)+32)))
	if b8 != tQ {
		k = b8
		goto J
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(tR) <= 1 {
		goto gE
	}
	me = b8
gF:
	k = me
	goto J
ak:
	goto gC
bg:
	l4 = 1
	l5 = base.I32_extend16_s(tz)
	if l5 <= l4 {
		goto gG
	}
	l6 = l5
gH:
	ez = 0
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l7 = lX + ez*12
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+7)))
	if tE != lW {
		goto bh
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l7)))
	hp = q
	hq = tF
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if hr == l8 {
		goto gK
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[57]))))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+uint32(_consts[57]))))
	if tG != tH {
		goto bh
	}
gL:
	l9 = 1
	hp = hp + l9
	hq = hq + l9
	goto gJ
gy:
	if ho != 0 {
		goto gz
	}
	b8 = lY
	goto ak
gG:
	l6 = l4
	goto gH
gM:
	b8 = -1
	goto ak
bh:
	ma = ez + 1
	if ma != l6 {
		ez = ma
		goto gI
	}
	goto gM
gK:
	if hr != 0 {
		goto gL
	}
	b8 = ez
	goto ak
gD:
	eA = 0
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(eA+q))))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[65]))))
	if hs == mb {
		goto gO
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[57]))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+uint32(_consts[57]))))
	if tI == tJ {
		goto bi
	}
	eB = 0
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(eB+q))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[66]))))
	if ht == mc {
		goto gQ
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[57]))))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(mc)+uint32(_consts[57]))))
	if tK == tL {
		goto bj
	}
	eC = 0
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(eC+q))))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[67]))))
	if hu == md {
		goto gS
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[57]))))
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(md)+uint32(_consts[57]))))
	if tM != tN {
		goto bk
	}
gT:
	eC = eC + 1
	goto gR
bi:
	eA = eA + 1
	goto gN
bk:
	tP = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	k = tP
	goto J
al:
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+29)))
	if tO&2 == 0 {
		k = -1
		goto J
	}
	goto bk
gO:
	if hs == 0 {
		goto al
	}
	goto bi
bj:
	eB = eB + 1
	goto gP
gQ:
	if ht == 0 {
		goto al
	}
	goto bj
gS:
	if hu != 0 {
		goto gT
	}
	goto al
gE:
	me = -1
	goto gF
I:
	if D|base.B2i32(b9&128 == 0) != 0 {
		goto am
	}
	hy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(hy)))
	if mm <= 0 {
		goto am
	}
	eJ = 0
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = hy + 8 + eJ<<4
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+9)))
	if t5&3 != 0 {
		goto K
	}
	eK = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	if eK == 0 {
		goto gV
	}
	if q == 0 {
		goto K
	}
	hA = eK
	hB = q
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if hC == mn {
		goto gX
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[57]))))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+uint32(_consts[57]))))
	if t6 != t7 {
		goto K
	}
gY:
	mo = 1
	hA = hA + mo
	hB = hB + mo
	goto gW
bb:
	if eI != 0 {
		goto gZ
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b9 = t4
	goto I
bc:
	eF = eF + 1
	goto gf
an:
	tZ = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(tZ)+29)))
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+13)))
	mj = t1 & 16384
	if mj != 0 {
		goto g0
	}
	mk = t0 & 2
g1:
	if mk != 0 {
		b9 = eE
		goto I
	}
	if mj == 0 {
		goto g2
	}
g3:
	t3 = 68
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(t3)
	eI = cY
	goto bb
gg:
	if hv == 0 {
		goto an
	}
	goto bc
bd:
	eG = eG + 1
	goto gh
gi:
	if hw == 0 {
		goto an
	}
	goto bd
gk:
	if hx != 0 {
		goto gl
	}
	goto an
g0:
	mk = 0
	goto g1
g2:
	t2 = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(t2)
	goto g3
gZ:
	ml = 1
	if eI == ml {
		goto eV
	}
	hG = eI - 1
	eO = r
	hH = eo
	eP = 0
	goto V
am:
	mA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if mA != 0 {
		dE = f
		dF = p
		dG = i
		dH = q
		dI = j
		dJ = ar
		dK = D
		dL = aT
		dM = b5
		cu = mA
		dN = as
		dO = em
		dP = aU
		dQ = br
		dR = b6
		dS = cY
		dT = b7
		dU = eo
		dV = ep + 1
		goto bE
	}
	goto eW
K:
	mz = eJ + 1
	if mz != mm {
		eJ = mz
		goto gU
	}
	goto am
bl:
	cZ = *(*int32)(unsafe.Add(a, uint32(hz)))
	mp = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	mq = 0
	if base.B2i32(mp&16 == mq)|b9&1 == mq {
		goto g4
	}
	mr = 0
	if b9&16384 != 0 {
		goto g5
	}
	ms = mr
g6:
	if base.B2i32(mp&32768 == mr)|ms == 0 {
		goto g7
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if mt == 176 {
		goto g8
	}
	mu = mt
g9:
	mv = mu & 255
	if mv != 177 {
		goto ha
	}
	mw = cZ
hb:
	uc = *(*int32)(unsafe.Add(a, uint32(mw)+20))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	if ud == 1 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn16295(m, i, 8733457, 0)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	s = 2
	t = j
	goto b
gV:
	if q == 0 {
		goto bl
	}
	goto K
gX:
	if hC != 0 {
		goto gY
	}
	goto bl
g4:
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = eK
	m.StepsLeft = b - 1
	Fn16295(m, i, 8509631, j+144)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	s = 2
	t = j
	goto b
g5:
	ms = base.B2i32(ar == r)
	goto g6
g7:
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = eK
	m.StepsLeft = b - 1
	Fn16295(m, i, 8508590, j+128)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	s = 2
	t = j
	goto b
bm:
	m.StepsLeft = b - 1
	Fn17019(m, i, hy, eJ, f, ep)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(ug) < 2 {
		a6 = p
		a7 = r
		a8 = aU
		goto o
	}
	mx = *(*int32)(unsafe.Add(a, uint32(i)+300))
	if mx == 0 {
		a6 = p
		a7 = r
		a8 = aU
		goto o
	}
	eL = mx
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uh = *(*int32)(unsafe.Add(a, uint32(eL)))
	if f == uh {
		goto hd
	}
	my = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	if my != 0 {
		eL = my
		goto hc
	}
	a6 = p
	a7 = r
	a8 = aU
	goto o
g8:
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+2)))
	mu = ua
	goto g9
ha:
	if mv != 139 {
		goto bm
	}
	ub = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	mw = ub
	goto hb
hd:
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	a6 = p
	a7 = r
	a8 = aU
	goto o
eX:
	mC = 0
	hG = mB
	eO = mC
	hH = mC
	eP = 1
	goto V
aX:
	if hD&67110912 != 0 {
		goto aV
	}
	mE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eM = 0
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(eM+mE))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[70]))))
	if hE == mF {
		goto hf
	}
	um = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[57]))))
	un = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[57]))))
	if um == un {
		goto bn
	}
	eN = 0
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(eN+mE))))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[71]))))
	if hF == mG {
		goto hh
	}
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+uint32(_consts[57]))))
	up = int32(*(*uint8)(unsafe.Add(a, uint32(mG)+uint32(_consts[57]))))
	if uo != up {
		goto aV
	}
hi:
	eN = eN + 1
	goto hg
eY:
	if nF&1342177281 == 1073741825 {
		goto aY
	}
	mD = 29
	goto eZ
bn:
	eM = eM + 1
	goto he
hf:
	if hE != 0 {
		goto bn
	}
	mH = 268435456
	goto aW
hh:
	if hF != 0 {
		goto hi
	}
	mH = 536870912
	goto aW
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eS
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8701633
	uP = 22700
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(uP)
	a6 = eS
	a7 = eO
	a8 = aU
	goto o
hj:
	*(*int32)(unsafe.Add(a, uint32(p))) = hI + 1
	hK = p + hI<<4
	*(*int32)(unsafe.Add(a, uint32(hK+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(hK+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(hK+8))) = y
	eS = p
	goto ao
eM:
	ur = *(*int32)(unsafe.Add(a, uint32(p)))
	if hG == ur {
		goto hk
	}
	m.StepsLeft = b - 1
	Fn16416(m, as, p)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	goto eN
hk:
	mJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mJ&8388608 != 0 {
		goto hl
	}
	mK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if mK != 0 {
		goto hm
	}
hn:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if mL != 0 {
		goto ho
	}
hp:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
hq:
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+32)))
	uv = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	y = Fn16258(m, uv, 52)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	if y == 0 {
		eS = p
		goto ao
	}
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(y))) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2097152
	ux = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = ux
	uy = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = uy
	uz = 65535
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(uz)
	uA = 168
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(uA)
	*(*uint16)(unsafe.Add(a, uint32(y)+32)) = uint16(uu)
	hI = *(*int32)(unsafe.Add(a, uint32(p)))
	uB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hI < uB {
		goto hj
	}
	uC = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	uD = Fn16839(m, uC, p, y)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	eS = uD
	goto ao
hl:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mJ & -8388609
	goto hq
hm:
	m.StepsLeft = b - 1
	Fn16239(m, as, mK)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn16239(m, as, mL)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	goto hp
eO:
	eQ = 8577203
	goto eP
eQ:
	*(*int32)(unsafe.Add(a, uint32(j)+220)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+216)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = b5
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = eQ
	m.StepsLeft = b - 1
	Fn16295(m, i, 8506200, j+208)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto W
eR:
	*(*int32)(unsafe.Add(a, uint32(j)+200)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = eQ
	m.StepsLeft = b - 1
	Fn16295(m, i, 8506366, j+192)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	goto W
aU:
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = eQ
	m.StepsLeft = b - 1
	Fn16295(m, i, 8511554, j+160)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	goto W
hr:
	if hJ&1073741824 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(uL)+68)) = mM
	goto E
eT:
	mM = *(*int32)(unsafe.Add(a, uint32(eR)+36))
	if 0 < mM {
		goto hr
	}
	goto eU
eG:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = n
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k)
	hM = 1
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	if uint32(hM) < uint32(uQ) {
		goto hs
	}
	mP = 0
	uR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+36))
	if k < mP {
		eY = k
		goto ap
	}
	uT = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uT&32 == 0 {
		eY = k
		goto ap
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k == 0 {
		goto ht
	}
	mQ = k & 3
	eT = 0
	if 4 <= uint32(k) {
		goto hu
	}
	mT = eT
	mU = eT
hv:
	mV = mT
	hQ = mU*12 + hN + 10
	mW = mQ
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uY = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	mX = 1
	mY = int32(uint32(uY^-1)>>5)&mX + mV
	mZ = mW - mX
	if mZ != 0 {
		mV = mY
		hQ = hQ + 12
		mW = mZ
		goto hw
	}
	eX = mY
bo:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(hN+k*12)+10)))
	if uZ&32 == 0 {
		goto hx
	}
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+36)))
	eY = u0 + (k - eX)
ap:
	u1 = 168
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(u1)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = uS + base.I32_extend16_s(eY)
	cc = hM
	cd = p
	aV = mP
	ce = r
	cf = cX
	cg = 176
	goto p
hs:
	cc = hM
	cd = p
	aV = 0
	ce = r
	cf = cX
	cg = 168
	goto p
ht:
	eX = 0
	goto bo
hu:
	mR = eT
	ca = hN + 46
	mS = eT
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(ca-36))))
	eU = -1
	eV = 5
	eW = 1
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(ca-24))))
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(ca-12))))
	uX = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	hO = int32(uint32(uU^eU)>>(uint(eV)%32))&eW + mR + int32(uint32(uV^eU)>>(uint(eV)%32))&eW + int32(uint32(uW^eU)>>(uint(eV)%32))&eW + int32(uint32(uX^eU)>>(uint(eV)%32))&eW
	hP = mS + 4
	if k&2147483644 != hP {
		mR = hO
		ca = ca + 48
		mS = hP
		goto hy
	}
	if mQ == 0 {
		eX = hO
		goto bo
	}
	mT = hO
	mU = hP
	goto hv
hx:
	eY = eX
	goto ap
eH:
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k)
	u3 = 168
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(u3)
	m0 = 1
	u4 = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	m1 = 0
	u5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if k < m1 {
		e4 = k
		goto aq
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if u6&32 == 0 {
		e4 = k
		goto aq
	}
	hR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k == 0 {
		goto hz
	}
	m2 = k & 3
	eZ = 0
	if 4 <= uint32(k) {
		goto hA
	}
	m5 = eZ
	m6 = eZ
hB:
	m7 = m5
	hU = m6*12 + hR + 10
	m8 = m2
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(hU))))
	m9 = 1
	na = int32(uint32(vb^-1)>>5)&m9 + m7
	nb = m8 - m9
	if nb != 0 {
		m7 = na
		hU = hU + 12
		m8 = nb
		goto hC
	}
	e3 = na
bp:
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(hR+k*12)+10)))
	if vc&32 == 0 {
		goto hD
	}
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(n)+36)))
	e4 = vd + (k - e3)
aq:
	*(*int32)(unsafe.Add(a, uint32(br))) = base.I32_extend16_s(e4) + ((u4+m0)*hL + u5) + 1
	cc = m0
	cd = p
	aV = m1
	ce = r
	cf = cX
	cg = 176
	goto p
hz:
	e3 = 0
	goto bp
hA:
	m3 = eZ
	cb = hR + 46
	m4 = eZ
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(cb-36))))
	e0 = -1
	e1 = 5
	e2 = 1
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(cb-24))))
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(cb-12))))
	va = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	hS = int32(uint32(u7^e0)>>(uint(e1)%32))&e2 + m3 + int32(uint32(u8^e0)>>(uint(e1)%32))&e2 + int32(uint32(u9^e0)>>(uint(e1)%32))&e2 + int32(uint32(va^e0)>>(uint(e1)%32))&e2
	hT = m4 + 4
	if k&2147483644 != hT {
		m3 = hS
		cb = cb + 48
		m4 = hT
		goto hE
	}
	if m2 == 0 {
		e3 = hS
		goto bp
	}
	m5 = hS
	m6 = hT
	goto hB
hD:
	e4 = e3
	goto aq
eI:
	ve = 68
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ve)
	hX = 1
	goto aT
eJ:
	hW = -1
	goto eK
eL:
	vf = *(*int32)(unsafe.Add(a, uint32(i)+168))
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = vf | hW
	hX = hV
	goto aT
eC:
	nc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if nc != 0 {
		goto hF
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if nd != 0 {
		goto hH
	}
hI:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	vk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = vk | 8388608
	goto eD
hF:
	m.StepsLeft = b - 1
	Fn16239(m, as, nc)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	goto hG
hH:
	m.StepsLeft = b - 1
	Fn16239(m, as, nd)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto hI
eE:
	hY = *(*int32)(unsafe.Add(a, uint32(b7)))
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+28)))
	if vl&96 == 0 {
		goto bq
	}
	vm = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(vm+e5*12)+10)))
	if vn&96 == 0 {
		goto bq
	}
	h4 = -1
	nG = int64(*(*int16)(unsafe.Add(a, uint32(hY)+34)))
	if 63 < nG {
		goto hJ
	}
	nH = h4<<(uint(nG)%64) ^ h4
hK:
	nI = nH
hL:
	vS = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = nI | vS
	goto aS
bq:
	ne = 63
	if uint32(ne) <= uint32(e5) {
		goto hM
	}
	nf = e5
hN:
	nI = int64(1) << (uint(base.I64_extend_i32_u(nf)) % 64)
	goto hL
hJ:
	nH = h4
	goto hK
hM:
	nf = ne
	goto hN
ey:
	vr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if vr <= 0 {
		goto g
	}
	hZ = 0
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 0 {
		goto y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a6+8+hZ<<4)))
	ng = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(i)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+16))
	nh = -1
	h0 = vt + 12
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = nh + 1
	vu = *(*int32)(unsafe.Add(a, uint32(h0)))
	if vu != a8 {
		nh = ni
		h0 = h0 + 16
		goto hP
	}
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if vv == 78 {
		nm = b6
		goto br
	}
	nj = *(*int32)(unsafe.Add(a, uint32(ng)))
	if nj <= 0 {
		goto y
	}
	vw = *(*int32)(unsafe.Add(a, uint32(e6)+28))
	e7 = ng + 16
	nk = nj
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vx = *(*int32)(unsafe.Add(a, uint32(e7+8)))
	if vw == vx {
		nm = e7
		goto br
	}
	nl = nk - 1
	if nl != 0 {
		e7 = e7 + 48
		nk = nl
		goto hQ
	}
y:
	nr = hZ + 1
	vE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if nr < vE {
		hZ = nr
		goto hO
	}
	goto g
br:
	e8 = *(*int32)(unsafe.Add(a, uint32(nm)))
	if e8 == 0 {
		goto y
	}
	vy = *(*int32)(unsafe.Add(a, uint32(e8)))
	nn = int32(*(*int16)(unsafe.Add(a, uint32(e6)+32)))
	if 0 <= nn {
		np = nn
		goto bs
	}
	no = int32(*(*int16)(unsafe.Add(a, uint32(e8)+32)))
	if 0 <= no {
		np = no
		goto bs
	}
	nq = 8826444
hR:
	m.StepsLeft = b - 1
	vB = Fn17020(m, i, vy, nq, ni)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	if vB != 2 {
		goto y
	}
	vD = 122
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(vD)
	goto y
bs:
	vz = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	vA = *(*int32)(unsafe.Add(a, uint32(vz+np*12)))
	nq = vA
	goto hR
aR:
	fa = *(*int32)(unsafe.Add(a, uint32(ny)))
	if fa == 0 {
		goto g
	}
	vK = *(*int32)(unsafe.Add(a, uint32(fa)))
	nz = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if 0 <= nz {
		nB = nz
		goto bt
	}
	nA = int32(*(*int16)(unsafe.Add(a, uint32(fa)+32)))
	if 0 <= nA {
		nB = nA
		goto bt
	}
	nC = 8826444
hS:
	m.StepsLeft = b - 1
	vN = Fn17020(m, i, vK, nC, nu)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	if vN != 2 {
		goto g
	}
	vP = 122
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(vP)
	goto g
bt:
	vL = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(vL+nB*12)))
	nC = vM
	goto hS
}
