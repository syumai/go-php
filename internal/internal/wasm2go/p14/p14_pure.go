//go:build !arm64 && !amd64

package p14

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p8"
	"unsafe"
)

func Fn2065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, L6, v, du, L8, L9, Ma, c, j, Mb, Mc, Md, t6, kE, u, n int32
	var t7, t8, w, kF, t9, Me, kG, ua, ub, dv, Mf, kH, dw, Mg, uc, kI int32
	var eS, dx, kJ, ud, Mh, kK, ue, uf, dy, Mi, kL, dz, Mj, ug, kM, kN int32
	var uh, Mk, kO, ui, uj, dA, Ml, kP, dB, Mm, uk, kQ, kR, ul, Mn, kS int32
	var um, un, dC, Mo, kT, dD, Mp, uo, kU, kV, up, Mq, kW, uq, ur, dE int32
	var Mr, kX, dF, Ms, us, kY, kZ, ut, Mt, k0, uu, uv, dG, Mu, k1, dH int32
	var Mv, uw, k2, C, dI, ux, uy, k3, Mw, uz, eT, uA, Mx, My, uB, uC int32
	var uD, uE, uF, Mz, MA, MB, MC, eU, MD, ME, MF, MG, MH, MI, MJ, MK int32
	var ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU, dJ, cb, eV, uG, ay, k4 int32
	var uH, MV, k5, uI, uJ, dK, MW, k6, dL, MX, uK, k7, eW, cc, dM, dN int32
	var k8, uL, MY, k9, uM, uN, dO, MZ, la, dP, M0, uO, lb, M1, M2, eX int32
	var cd, dQ, eY, uP, eZ, lc, uQ, e0, uR, uS, e1, ld, uT, e2, uU, e3 int32
	var le, uV, uW, e4, uX, uY, az, bz, dR, bA, M3, e5, e6, lf, lg, uZ int32
	var lh, u0, u1, li, e7, e8, e9, ce, cf, cg, fa, fb, u2, u3, lj, u4 int32
	var u5, u6, fc, fd, M4, u7, M5, M6, M7, D, t, dS, u8, u9, lk, M8 int32
	var va, fe, vb, M9, Na, vc, vd, ve, vf, vg, Nb, Nc, Nd, Ne, ff, Nf int32
	var Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu, Nv int32
	var Nw, dT, vh, ll, vi, Nx, lm, vj, vk, dU, Ny, ln, dV, Nz, vl, lo int32
	var fg, dW, lp, vm, NA, lq, vn, vo, dX, NB, lr, dY, NC, vp, ls, vq int32
	var ND, lt, vr, NE, lu, vs, vt, dZ, NF, lv, d0, NG, vu, lw, NH, lx int32
	var vv, NI, ly, vw, vx, d1, NJ, lz, d2, NK, vy, lA, fh, d3, lB, vz int32
	var NL, lC, vA, vB, d4, NM, lD, d5, NN, vC, lE, lF, vD, NO, lG, vE int32
	var vF, d6, NP, lH, d7, NQ, vG, lI, vH, E, d8, vI, vJ, lJ, NR, vK int32
	var fi, vL, NS, NT, vM, vN, vO, vP, vQ, NU, NV, NW, NX, fj, NY, NZ int32
	var N0, N1, N2, N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of int32
	var Og, Oh, Oi, lK, lL, lM, Oj, vR, Ok, Ol, Om, lN, lO, lP, On, vS int32
	var Oo, Op, Oq, lQ, lR, lS, Or, vT, Os, Ot, Ou, lT, lU, lV, Ov, vU int32
	var Ow, Ox, Oy, lW, lX, lY, Oz, vV, OA, lZ, l2, l3, OB, vW, OC, d9 int32
	var ea, OD, vX, OE, OF, aA, OG, OH, d, vY, vZ, v0, OI, l4, v1, eb int32
	var v2, v3, l5, fk, l6, l7, v4, v5, l8, v6, v7, v8, v9, wa, wb, OJ int32
	var wc, OK, wd, we, wf, wg, l9, at, wh, OL, OM, aB, ma, ON, OO, mb int32
	var mc, wi, OP, wj, wk, wl, md, me, OQ, mf, wm, fl, wn, h, wo, wp int32
	var OR, OS, mg, wq, mh, mi, F, mj, mk, ml, wr, q, ws, fm, fn, OT int32
	var K, mm, mn, mo, x, fo, mp, wt, bB, wu, ch, aC, wv, fp, mq, fq int32
	var ww, wx, mr, wy, fr, ms, wz, mt, wA, fs, mu, ft, mv, wB, bC, wC int32
	var ci, aD, wD, fu, mw, fv, wE, wF, mx, wG, fw, my, wH, mz, wI, fx int32
	var mA, k, fy, mB, wJ, bD, wK, cj, aE, wL, fz, mC, fA, wM, wN, mD int32
	var wO, fB, mE, wP, mF, wQ, fC, mG, fD, mH, wR, bE, wS, ck, aF, wT int32
	var fE, mI, fF, wU, wV, mJ, wW, fG, mK, wX, mL, wY, fH, mM, fI, mN int32
	var wZ, bF, w0, cl, aG, w1, fJ, mO, fK, w2, w3, mP, w4, fL, mQ, w5 int32
	var mR, w6, fM, mS, cm, cn, f, mT, fN, w7, w8, w9, ec, bG, fO, V int32
	var fP, mU, xa, bH, xb, co, aH, xc, fQ, mV, fR, xd, xe, mW, xf, fS int32
	var mX, xg, mY, xh, fT, mZ, W, fU, m0, xi, bI, xj, cp, aI, xk, fV int32
	var m1, fW, xl, xm, m2, xn, fX, m3, xo, m4, xp, fY, m5, fZ, f0, X int32
	var f1, m6, xq, bJ, xr, cq, aJ, xs, f2, m7, f3, xt, xu, m8, xv, f4 int32
	var m9, xw, na, xx, f5, nb, Y, f6, nc, xy, bK, xz, cr, aK, xA, f7 int32
	var nd, f8, xB, xC, ne, xD, f9, nf, xE, ng, xF, ga, nh, bL, ni, gb int32
	var xG, xH, xI, ed, nj, Z, gc, nk, xJ, bM, xK, cs, aL, xL, gd, nl int32
	var ge, xM, xN, nm, xO, gf, nn, xP, no, xQ, gg, np, bN, ct, nq, gh int32
	var xR, xS, xT, ee, OU, OV, nr, xU, H, ef, gi, xV, ns, OW, aa, gj int32
	var nt, xW, bO, xX, cu, aM, xY, gk, nu, gl, xZ, x0, nv, x1, gm, nw int32
	var x2, nx, x3, gn, ny, bP, nz, gp, x4, x5, x6, eg, cv, aN, OX, x7 int32
	var OY, x8, ab, gq, nA, x9, bQ, ya, cw, aO, yb, gr, nB, gs, yc, yd int32
	var nC, ye, gt, nD, yf, nE, yg, gu, nF, gv, ac, gw, nG, yh, bR, yi int32
	var cx, aP, yj, gx, nH, gy, yk, yl, nI, ym, gz, nJ, yn, nK, yo, gA int32
	var nL, ad, gB, nM, yp, bS, yq, cy, aQ, yr, gC, nN, gD, ys, yt, nO int32
	var yu, gE, nP, yv, nQ, yw, gF, nR, ae, gG, nS, yx, bT, yy, cz, aR int32
	var yz, gH, nT, gI, yA, yB, nU, yC, gJ, nV, yD, nW, yE, gK, nX, gL int32
	var af, gM, nY, yF, bU, yG, cA, aS, yH, gN, nZ, gO, yI, yJ, n0, yK int32
	var gP, n1, yL, n2, yM, gQ, n3, ag, gR, n4, yN, bV, yO, cB, aT, yP int32
	var gS, n5, gT, yQ, yR, n6, yS, gU, n7, yT, n8, yU, gV, n9, bW, oa int32
	var gW, yV, yW, yX, eh, yY, ob, yZ, OZ, y0, oc, y1, y2, O0, gX, y3 int32
	var y4, od, ei, y5, O1, y6, oe, of, O2, y7, y8, y9, O3, O4, O5, gY int32
	var og, gZ, oh, oi, oj, O6, O7, O8, O9, g0, g1, ok, za, zb, Pa, zc int32
	var Pb, Pc, Pd, g2, g3, ol, zd, ze, Pe, zf, Pf, Pg, Ph, g4, om, g5 int32
	var on, oo, op, Pi, Pj, Pk, Pl, g6, g7, oq, zg, zh, Pm, zi, Pn, Po int32
	var Pp, g8, g9, or, zj, zk, Pq, zl, Pr, Ps, Pt, ha, os, hb, ot, ou int32
	var ov, Pu, Pv, Pw, Px, hc, hd, ow, zm, zn, Py, zo, Pz, PA, PB, he int32
	var hf, ox, zp, zq, PC, zr, PD, PE, PF, hg, oy, hh, oz, oA, oB, PG int32
	var PH, PI, PJ, hi, hj, oC, zs, zt, PK, zu, PL, PM, PN, hk, hl, oD int32
	var zv, zw, PO, zx, PP, PQ, PR, hm, oE, hn, oF, oG, oH, PS, PT, PU int32
	var PV, ho, hp, oI, zy, zz, PW, zA, PX, PY, PZ, hq, hr, oJ, zB, zC int32
	var P0, zD, P1, P2, P3, hs, oK, ht, oL, oM, oN, P4, P5, P6, P7, hu int32
	var hv, oO, zE, zF, P8, zG, P9, Qa, Qb, hw, hx, oP, zH, zI, Qc, zJ int32
	var Qd, Qe, Qf, hy, oQ, hz, oR, oS, oT, Qg, Qh, Qi, Qj, hA, hB, oU int32
	var zK, zL, Qk, zM, Ql, Qm, Qn, hC, hD, oV, zN, zO, Qo, zP, Qp, hE int32
	var hF, oW, zQ, zR, Qq, zS, zT, Qr, oX, aU, oY, hG, zU, zV, zW, ej int32
	var zX, Qs, zY, Qt, Qu, oZ, Qv, ek, el, Qw, zZ, Qx, Qy, Qz, aV, QA int32
	var QB, e, z0, z1, z2, QC, o0, z3, em, z4, z5, o1, hH, o2, o3, z6 int32
	var z7, o4, z8, z9, Aa, Ab, Ac, Ad, QD, Ae, QE, Af, Ag, Ah, Ai, au int32
	var o5, Aj, QF, QG, aW, o6, QH, QI, o7, o8, Ak, QJ, Al, Am, An, o9 int32
	var pa, QK, pb, Ao, hI, Ap, i, Aq, Ar, QL, QM, pc, As, pd, pe, G int32
	var pf, pg, ph, At, r, Au, hJ, hK, QN, L, pi, pj, pk, y, hL, hM int32
	var Av, cC, pl, Aw, QO, pm, cD, aX, Ax, hN, pn, Ay, Az, AA, AB, po int32
	var AC, hO, pp, AD, pq, hP, pr, hQ, hR, AE, cE, ps, AF, QP, pt, cF int32
	var aY, AG, hS, pu, AH, AI, AJ, AK, pv, AL, hT, pw, AM, px, hU, py int32
	var l, hV, hW, AN, cG, pz, AO, QQ, pA, cH, aZ, AP, hX, pB, AQ, AR int32
	var AS, AT, pC, AU, hY, pD, AV, pE, hZ, pF, h0, h1, AW, cI, pG, AX int32
	var QR, pH, cJ, a0, AY, h2, pI, AZ, A0, A1, A2, pJ, A3, h3, pK, A4 int32
	var pL, h4, pM, h5, h6, A5, cK, pN, A6, QS, pO, cL, a1, A7, h7, pP int32
	var A8, A9, Ba, Bb, pQ, Bc, h8, pR, Bd, pS, h9, pT, g, Be, ia, bX int32
	var Bf, Bg, ib, pU, Bh, ic, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, en, Bq int32
	var Br, bY, id, ah, ie, ig, Bs, cM, pV, Bt, QT, pW, cN, a2, Bu, ih int32
	var pX, Bv, Bw, Bx, By, pY, Bz, ii, pZ, BA, p0, ij, p1, ai, ik, il int32
	var BB, cO, p2, BC, QU, p3, cP, a3, BD, im, p4, BE, BF, BG, BH, p5 int32
	var BI, in, p6, BJ, p7, io, p8, ip, iq, aj, ir, is, BK, cQ, p9, BL int32
	var QV, qa, cR, a4, BM, it, qb, BN, BO, BP, BQ, qc, BR, iu, qd, BS int32
	var qe, iv, qf, ak, iw, ix, BT, cS, qg, BU, QW, qh, cT, a5, BV, iy int32
	var qi, BW, BX, BY, BZ, qj, B0, iz, qk, B1, ql, iA, qm, bZ, B2, iB int32
	var b0, B3, B4, iC, qn, B5, iD, B6, B7, B8, B9, Ca, Cb, Cc, Cd, eo int32
	var Ce, Cf, qo, al, iE, iF, Cg, cU, qp, Ch, QX, qq, cV, a6, Ci, iG int32
	var qr, Cj, Ck, Cl, Cm, qs, Cn, iH, qt, Co, qu, iI, qv, b1, av, Cp int32
	var iJ, b2, Cq, Cr, iK, qw, Cs, iL, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA int32
	var ep, CB, CC, QY, QZ, qx, CD, I, b3, eq, CE, CF, qy, Q0, am, iM int32
	var iN, CG, cW, qz, CH, Q1, qA, cX, a7, CI, iO, qB, CJ, CK, CL, CM int32
	var qC, CN, iP, qD, CO, qE, iQ, qF, b4, CP, iR, b5, CQ, CR, iS, qG int32
	var CS, iT, CT, CU, CV, CW, CX, CY, CZ, C0, er, C1, C2, cY, a8, Q2 int32
	var C3, Q3, C4, an, iU, iV, C5, cZ, qH, C6, Q4, qI, c0, a9, C7, iW int32
	var qJ, C8, C9, Da, Db, qK, Dc, iX, qL, Dd, qM, iY, qN, iZ, ao, i0 int32
	var i1, De, c1, qO, Df, Q5, qP, c2, ba, Dg, i2, qQ, Dh, Di, Dj, Dk int32
	var qR, Dl, i3, qS, Dm, qT, i4, qU, ap, i5, i6, Dn, c3, qV, Do, Q6 int32
	var qW, c4, bb, Dp, i7, qX, Dq, Dr, Ds, Dt, qY, Du, i8, qZ, Dv, q0 int32
	var i9, q1, aq, ja, jb, Dw, c5, q2, Dx, Q7, q3, c6, bc, Dy, jc, q4 int32
	var Dz, DA, DB, DC, q5, DD, jd, q6, DE, q7, je, q8, jf, ar, jg, jh int32
	var DF, c7, q9, DG, Q8, ra, c8, bd, DH, ji, rb, DI, DJ, DK, DL, rc int32
	var DM, jj, rd, DN, re, jk, rf, as, jl, jm, DO, c9, rg, DP, Q9, rh int32
	var da, be, DQ, jn, ri, DR, DS, DT, DU, rj, DV, jo, rk, DW, rl, jp int32
	var rm, b6, DX, jq, b7, DY, DZ, jr, rn, D0, js, D1, D2, D3, D4, D5 int32
	var D6, D7, D8, es, D9, Ea, Eb, ro, Ec, Ra, Ed, rp, Ee, Ef, Rb, jt int32
	var Eg, Eh, rq, et, Ei, Rc, Ej, rr, rs, Rd, Ek, El, Em, Re, Rf, Rg int32
	var ju, rt, jv, En, Eo, Rh, Ep, Ri, Rj, Rk, jw, jx, ru, Eq, Er, Rl int32
	var Es, Rm, Rn, Ro, jy, rv, jz, rw, rx, ry, Rp, Rq, Rr, Rs, jA, jB int32
	var rz, Et, Eu, Rt, Ev, Ru, Rv, Rw, jC, jD, rA, Ew, Ex, Rx, Ey, Ry int32
	var Rz, RA, jE, rB, jF, rC, rD, rE, RB, RC, RD, RE, jG, jH, rF, Ez int32
	var EA, RF, EB, RG, RH, RI, jI, jJ, rG, EC, ED, RJ, EE, RK, RL, RM int32
	var jK, rH, jL, rI, rJ, rK, RN, RO, RP, RQ, jM, jN, rL, EF, EG, RR int32
	var EH, RS, jO, rM, jP, EI, EJ, RT, EK, EL, RU, rN, bf, EM, jQ, b8 int32
	var EN, EO, jR, rO, EP, jS, EQ, ER, ES, ET, EU, EV, EW, EX, eu, EY int32
	var EZ, E0, RV, E1, RW, RX, rP, RY, ev, ew, RZ, E2, R0, R1, R2, R3 int32
	var E3, R4, z, R5, R6, R7, R8, E4, E5, R9, Sa, E6, E7, rQ, Sb, E8 int32
	var rR, rS, rT, E9, Fa, Fb, rU, Fc, Fd, rV, rW, Fe, Ff, Fg, rX, Fh int32
	var Fi, rY, Fj, Fk, jT, rZ, Sc, db, Fl, jU, jV, r0, r1, jW, dc, r2 int32
	var r3, r4, Fm, Fn, Sd, Fo, Fp, Fq, Fr, Se, Fs, Ft, r5, Fu, Sf, Sg int32
	var r6, Fv, Fw, r7, Sh, dd, Fx, jX, jY, r8, r9, jZ, de, sa, sb, sc int32
	var Fy, Fz, Si, FA, FB, FC, FD, Sj, FE, FF, sd, FG, Sk, Sl, FH, FI int32
	var Sm, se, sf, FJ, FK, FL, sg, FM, FN, sh, si, FO, FP, FQ, sj, FR int32
	var FS, Sn, So, Sp, Sq, Sr, FT, ex, ey, Ss, FU, St, FV, FW, FX, s int32
	var FY, Su, Sv, Sw, B, sk, j0, FZ, sl, df, F0, F1, Sx, sm, sn, j1 int32
	var so, j2, Sy, ez, Sz, SA, b9, F2, SB, F3, F4, dg, eA, eB, sp, sq int32
	var sr, ss, j3, eC, j4, aw, j5, F5, F6, F7, F8, j6, j7, dh, j8, j9 int32
	var SC, F9, Ga, SD, Gb, SE, Gc, st, su, Gd, Ge, SF, Gf, SG, Gg, sv int32
	var sw, sx, sy, di, eD, ka, Gh, Gi, sz, sA, eE, eF, SH, sB, Gj, SI int32
	var Gk, SJ, Gl, Gm, Gn, eG, Go, Gp, sC, eH, sD, eI, SK, sE, Gq, SL int32
	var Gr, SM, Gs, Gt, Gu, sF, SN, SO, SP, eJ, SQ, Gv, sG, kb, eK, sH int32
	var Gw, sI, eL, SR, SS, ST, Gx, Gy, SU, o, SV, kc, kd, Gz, GA, SW int32
	var GB, GC, GD, GE, GF, GG, GH, sJ, GI, GJ, GK, GL, sK, SX, SY, bg int32
	var bh, GM, SZ, GN, S0, GO, S1, GP, S2, GQ, S3, GR, S4, GS, S5, GT int32
	var S6, GU, S7, S8, S9, Ta, Tb, Tc, Td, Te, GV, ke, kf, kg, GW, GX int32
	var Tf, kh, GY, ki, GZ, dj, G1, Tg, G2, G3, Th, G4, G5, Ti, G6, G7 int32
	var G8, Tj, kj, G9, Tk, Ha, Tl, Hb, Tm, Hc, Tn, Hd, To, Tp, Tq, Tr int32
	var Ts, Tt, Tu, Tv, He, Hf, sL, bi, sM, sN, kk, sO, kl, sP, sQ, Hg int32
	var Hh, Hi, Hj, Tw, Hk, sR, sS, km, sT, sU, sV, sW, Hl, Hm, Hn, Ho int32
	var Tx, sX, Ty, ca, Tz, sY, sZ, s0, s1, Hp, Hq, Hr, kn, s2, Hs, ko int32
	var Ht, kp, Hu, Hv, Hw, TA, Hx, dk, Hy, TB, Hz, HA, TC, HB, HC, TD int32
	var HD, TE, HE, TF, HF, TG, HG, TH, TI, TJ, TK, TL, TM, TN, TO, TP int32
	var TQ, dl, HH, dm, s3, s4, s5, eM, s6, s7, s8, N, s9, HI, HJ, HK int32
	var HL, TR, HM, HN, HO, HP, TS, kq, TT, HQ, TU, TV, TW, HR, TX, TY int32
	var TZ, T0, HS, HT, bj, HU, T1, HV, HW, T2, HX, HY, T3, HZ, H0, T4 int32
	var H1, T5, H2, T6, H3, T7, H4, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug int32
	var H5, kr, H6, H7, H8, eN, H9, Ia, Ib, Uh, Ic, Ui, Uj, Uk, Id, Ie int32
	var If, Ig, Ih, Ii, Ij, ta, Ik, Il, Im, In, tb, Ul, Um, bk, bl, Io int32
	var Un, Ip, Uo, Iq, Up, Ir, Uq, Is, Ur, It, Us, Iu, Ut, Iv, Uu, Iw int32
	var Uv, Uw, Ux, Uy, Uz, UA, UB, UC, Ix, ks, kt, ku, Iy, Iz, UD, kv int32
	var IA, kw, IB, dn, IC, UE, ID, IE, UF, IF, IG, UG, IH, II, IJ, UH int32
	var kx, IK, UI, IL, UJ, IM, UK, IN, UL, IO, UM, UN, UO, UP, UQ, UR int32
	var US, UT, IP, IQ, do, UU, IR, IS, IT, IU, ky, dp, J, UV, tc, td int32
	var te, tf, IV, IW, tg, IX, UW, UX, UY, UZ, U0, U1, U2, U3, U4, U5 int32
	var U6, U7, U8, U9, Va, Vb, Vc, IY, IZ, Vd, dq, I0, dr, th, ti, tj int32
	var eO, tk, tl, tm, O, tn, I1, I2, I3, I4, Ve, I5, I6, I7, I8, Vf int32
	var kz, Vg, I9, Vh, Vi, Vj, Ja, Vk, Vl, Vm, Vn, Jb, Jc, bm, Jd, Vo int32
	var Je, Jf, Vp, Jg, Jh, Vq, Ji, Jj, Vr, Jk, Vs, Jl, Vt, Jm, Vu, Jn int32
	var Vv, Vw, Vx, Vy, Vz, VA, VB, VC, VD, VE, ds, VF, ax, VG, VH, VI int32
	var eP, Jo, VJ, VK, VL, Jp, Jq, VM, VN, VO, VP, dt, VQ, VR, eQ, eR int32
	var VS, Jr, VT, A int32
	var kA, kB, to, tp, VU, Js, tq, tr, VV, Jt, kC, ts, tt, VW, Ju, tu int64
	var tv, VX, Jv, tw, tx, VY, Jw, Jx, ty, P, Jy, Jz, bn, JA, JB, JC int64
	var JD, JE, JF, JG, JH, JI, JJ, JK, JL, JM, JN, bo, JO, JP, JQ, JR int64
	var JS, JT, JU, tz, tA, VZ, JV, tB, tC, V0, JW, tD, tE, V1, JX, tF int64
	var tG, V2, JY, JZ, tH, Q, J0, J1, bp, J2, J3, J4, J5, J6, J7, J8 int64
	var J9, Ka, Kb, Kc, Kd, Ke, Kf, bq, Kg, Kh, Ki, Kj, Kk, Kl, Km, tI int64
	var tJ, tK, V3, Kn, Ko, tL, R, Kp, Kq, br, Kr, Ks, Kt, Ku, Kv, Kw int64
	var Kx, Ky, Kz, KA, KB, KC, KD, KE, bs, KF, KG, KH, KI, KJ, KK, KL int64
	var tM, tN, tO, V4, KM, KN, tP, S, KO, KP, bt, KQ, KR, KS, KT, KU int64
	var KV, KW, KX, KY, KZ, K0, K1, K2, K3, bu, K4, K5, K6, K7, K8, K9 int64
	var La, tQ, tR, tS, V5, Lb, tT, tU, V6, Lc, tV, tW, V7, Ld, tX, tY int64
	var V8, Le, tZ, t0, V9, Lf, t1, t2, Wa, Lg, Lh, t3, T, Li, Lj, bv int64
	var Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, bw, Ly int64
	var Lz, LA, LB, LC, LD, LE, t4, LF, t5, U, LG, LH, bx, LI, LJ, LK int64
	var LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, by, LW, LX, LY, LZ int64
	var L0, L3, L4, kD, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Mf, Mi, Ml, Mo, Mr, Mu, Mx, MA, MW, MZ, M5, M9, Nc, Ny, NB, NF
	_, _, _, _, _, _, _, _ = NJ, NM, NP, NS, NV, OL, QF, Vc
	p = 0
	L6 = m.G0
	v = L6 - 432
	m.G0 = v
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if du == 42 {
		goto bL
	}
	if du == 95 {
		goto x
	}
	if du == 36 {
		goto bM
	}
	FW = 255
	if base.B2i32(25 < uint32((du&223-65)&FW))&base.B2i32(12 <= uint32((du-46)&FW)) != 0 {
		A = p
		goto b
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((FX-46)&255) < 12 {
		goto x
	}
	if 25 < uint32((FX&-33-65)&255) {
		A = p
		goto b
	}
x:
	s = v + 132
	FY = 0
	base.MemoryFill(m, s, FY, int32(300))
	Su = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if Su == FY {
		goto bN
	}
bO:
	SU = m.G0
	o = SU - 16
	m.G0 = o
	SV = *(*int32)(unsafe.Add(a, uint32(s)))
	if SV == 0 {
		goto bP
	}
bQ:
	kc = l0
	kd = p
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kd) <= 7 {
		goto bS
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	GD = 8
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	GF = 16
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	GH = 24
	sJ = GB | (GC<<(uint(GD)%32) | GE<<(uint(GF)%32) | GG<<(uint(GH)%32))
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	sK = GI | (GJ<<(uint(GD)%32) | GK<<(uint(GF)%32) | GL<<(uint(GH)%32))
	if sJ|sK == 0 {
		goto y
	}
	SX = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if sK != SX {
		goto y
	}
	SY = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if sJ == SY {
		goto z
	}
y:
	*(*int32)(unsafe.Add(a, uint32(s)+272)) = sJ
	*(*int32)(unsafe.Add(a, uint32(s)+268)) = sK
	bg = 1
	bh = 508
	GM = GB << (uint(bg) % 32) & bh
	SZ = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[1])))
	GN = GC << (uint(bg) % 32) & bh
	S0 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[2])))
	GO = GE << (uint(bg) % 32) & bh
	S1 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[3])))
	GP = GG << (uint(bg) % 32) & bh
	S2 = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[4])))
	GQ = GI << (uint(bg) % 32) & bh
	S3 = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[5])))
	GR = GJ << (uint(bg) % 32) & bh
	S4 = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[6])))
	GS = GK << (uint(bg) % 32) & bh
	S5 = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[7])))
	GT = GL << (uint(bg) % 32) & bh
	S6 = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[8])))
	GU = SZ | (S0 | (S1 | (S2 | (S3 | (S4 | (S5 | S6))))))
	S7 = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[9])))
	S8 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[10])))
	S9 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[11])))
	Ta = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[12])))
	Tb = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[13])))
	Tc = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[14])))
	Td = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[15])))
	Te = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[16])))
	GV = S7 | (S8 | (S9 | (Ta | (Tb | (Tc | (Td | Te))))))
	ke = -16
	kf = v + 208
	kg = v + 396
	GW = 0
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ke == 0 {
		goto z
	}
	GX = -64
	Tf = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+uint32(_consts[17]))))
	kh = GW + Tf
	GY = 28 - kh
	ki = int32(int64(int32(uint32(GV)>>(uint(GY)%32))) | int64(GV<<(uint(kh)%32)))
	GZ = 12
	dj = 508
	G1 = int32(uint32(ki)>>(uint(GZ)%32)) & dj
	Tg = *(*int32)(unsafe.Add(a, uint32(G1)+uint32(_consts[18])))
	G2 = 19
	G3 = int32(uint32(ki)>>(uint(G2)%32)) & dj
	Th = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[19])))
	G4 = 5
	G5 = int32(uint32(ki)>>(uint(G4)%32)) & dj
	Ti = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[20])))
	G6 = 127
	G7 = 2
	G8 = ki & G6 << (uint(G7) % 32)
	Tj = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[21])))
	kj = int32(int64(GU<<(uint(kh)%32)) | int64(int32(uint32(GU)>>(uint(GY)%32))))
	G9 = int32(uint32(kj)>>(uint(G2)%32)) & dj
	Tk = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[22])))
	Ha = int32(uint32(kj)>>(uint(GZ)%32)) & dj
	Tl = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[23])))
	Hb = int32(uint32(kj)>>(uint(G4)%32)) & dj
	Tm = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[24])))
	Hc = kj & G6 << (uint(G7) % 32)
	Tn = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[25])))
	Hd = Tg | Th | Ti | Tj | Tk | Tl | Tm | Tn
	*(*int32)(unsafe.Add(a, uint32(kf+GX))) = Hd
	*(*int32)(unsafe.Add(a, uint32(kg+GX))) = Hd
	To = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[26])))
	Tp = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[27])))
	Tq = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[28])))
	Tr = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[29])))
	Ts = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[30])))
	Tt = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[31])))
	Tu = *(*int32)(unsafe.Add(a, uint32(G1)+uint32(_consts[32])))
	Tv = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[33])))
	He = To | (Tp | (Tq | (Tr | (Ts | (Tt | (Tu | Tv))))))
	*(*int32)(unsafe.Add(a, uint32(kf))) = He
	*(*int32)(unsafe.Add(a, uint32(kg))) = He
	Hf = 4
	ke = ke + 1
	kf = kf + Hf
	kg = kg - Hf
	GW = kh
	goto bT
b:
	m.G0 = v + 432
	m.StepsLeft = b
	return A
bL:
	A = p
	goto b
bM:
	L8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch L8 - 49 {
	case 0:
		goto bU
	case 1:
	default:
		A = p
		goto b
	case 4:
		goto bV
	case 5:
		goto bW
	}
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if R2 == 0 {
		A = p
		goto b
	}
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if R3 != 36 {
		A = p
		goto b
	}
	E3 = 0
	base.MemoryFill(m, v, E3, int32(124))
	R4 = m.G0
	z = R4 - 416
	m.G0 = z
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(E3)
	R5 = 12330
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(R5)
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R6 != 42 {
		goto A
	}
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if R7 != 48 {
		goto A
	}
	R8 = 49
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(R8)
A:
	m.StepsLeft = b - 1
	E4 = Fn2062(m, l0, l1, v, 124, 16)
	a = m.M
	b = m.StepsLeft
	Wf = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(z)+320)) = Wf
	Wg = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(z)+328)) = Wg
	Wh = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(z)+336)) = Wh
	Wi = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(z)+342)) = Wi
	if E4 != 0 {
		goto bX
	}
	E6 = 9624424
bY:
	E7 = *(*int32)(unsafe.Add(a, _consts[38]))
	rQ = z + 350
	base.MemoryFill(m, rQ, int32(85), int32(62))
	Sb = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+412)) = uint8(Sb)
	E8 = z + 320
	m.StepsLeft = b - 1
	rR = Fn2062(m, 8388608, E8, rQ, 61, 1)
	a = m.M
	b = m.StepsLeft
	if rQ != rR {
		rY = p
		goto B
	}
	rS = rR
	rT = E8
	E9 = 29
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(rS))))
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(rT))))
	if Fa == Fb {
		goto b0
	}
	Fd = Fa - Fb
b1:
	if Fd != 0 {
		rY = p
		goto B
	}
	rV = rR + 29
	rW = E6
	Fe = 34
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(rV))))
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(rW))))
	if Ff == Fg {
		goto b3
	}
	Fi = Ff - Fg
b4:
	rY = base.B2i32(Fi == 0)
B:
	Fj = 8867512
	Fk = z + 240
	jT = z + 160
	rZ = 0
	Sc = m.G0
	db = Sc - 16
	Fl = Fj
	jU = rZ
	jV = rZ
	r0 = rZ
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jU != 18 {
		goto b6
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(jT)))
	r6 = 65536
	*(*int32)(unsafe.Add(a, uint32(jT))) = Sg ^ (r6-(jV&65535|int32(uint32(jV)>>16)))&(r6&(r0<<9))&r6
	Fv = 8867512
	Fw = z + 80
	r7 = 0
	Sh = m.G0
	dd = Sh - 16
	Fx = Fv
	jX = r7
	jY = r7
	r8 = r7
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jX != 18 {
		goto b8
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(z)))
	FH = 65536
	*(*int32)(unsafe.Add(a, uint32(z))) = Sl ^ (FH-(jY&65535|int32(uint32(jY)>>16)))&(131072&(r8<<9))&FH
	FI = *(*int32)(unsafe.Add(a, uint32(z)+160))
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = FI ^ 65536
	if base.B2i32(rY == 0)|base.B2i32(FI != -610444868) != 0 {
		goto f
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(z)+148))
	if Sm != 859059456 {
		goto f
	}
	se = Fk
	sf = Fw
	FJ = 72
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(se))))
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(sf))))
	if FK == FL {
		goto ca
	}
	FN = FK - FL
cb:
	if FN != 0 {
		goto f
	}
	sh = jT
	si = z
	FO = 72
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(sh))))
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(si))))
	if FP == FQ {
		goto cd
	}
	FS = FP - FQ
ce:
	*(*int32)(unsafe.Add(a, _consts[38])) = E7
	if FS != 0 {
		goto C
	}
	FT = E4
cf:
	m.G0 = z + 416
	if FT != 0 {
		goto cg
	}
	FV = p
ch:
	base.MemoryFill(m, v, int32(0), int32(124))
	A = FV
	goto b
bV:
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Qz != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	aV = Fn4998(m)
	a = m.M
	b = m.StepsLeft
	QA = m.ExcPending
	if QA != 0 {
		goto a
	}
	QB = m.G0
	e = QB - 416
	m.G0 = e
	z0 = 5000
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z1 != 36 {
		goto ci
	}
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z2 != 53 {
		goto cj
	}
	QC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	o0 = 36 - QC
D:
	if o0 != 0 {
		goto ck
	}
	z3 = 3
cl:
	em = l1 + z3
	z4 = 9623173
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if z5 == 0 {
		goto cm
	}
	o1 = em + 1
	hH = z4
	o2 = 6
	o3 = z5
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z6 = 0
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	if base.B2i32(o2 == z6)|(base.B2i32(o3 != z7)|base.B2i32(z7 == z6)) != 0 {
		Aa = hH
		Ab = o3
		goto co
	}
	o4 = 1
	z8 = hH + o4
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(o1))))
	if z9 != 0 {
		o1 = o1 + o4
		hH = z8
		o2 = o2 - o4
		o3 = z9
		goto cn
	}
	Aa = z8
	Ab = 0
co:
	Ac = Aa
	Ad = Ab
cp:
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(Ac))))
	if Ad-QD != 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	Ae = Fn18568(m, em+7, e+180, 10)
	a = m.M
	b = m.StepsLeft
	QE = m.ExcPending
	if QE != 0 {
		goto a
	}
	Af = *(*int32)(unsafe.Add(a, uint32(e)+180))
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(Af))))
	if Ag == 36 {
		goto cr
	}
	Ah = em
	Ai = z0
cs:
	au = Ah
	o5 = Ai
	Aj = base.B2i32(Ag == 36)
ct:
	QF = 8932188
	QG = m.G0
	aW = QG - 32
	m.G0 = aW
	o6 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if o6 != 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	QI = Fn18577(m, au, base.I32_extend8_s(o6))
	a = m.M
	b = m.StepsLeft
	hI = QI
g:
	m.G0 = aW + 32
	Ap = hI - au
	m.StepsLeft = b - 1
	i = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	if l0&3 != 0 {
		goto cw
	}
	G = l0
	pf = e
	pg = p
	ph = p
	At = p
cx:
	if uint32(Ap) < 16 {
		goto cy
	}
	r = 16
cz:
	Au = au & 3
	if Au != 0 {
		goto cA
	}
	L = au
	pi = pf
	pj = p
	pk = p
cB:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	y = e + 180
	hL = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hL != 0 {
		goto cC
	}
	cD = G
	aX = i
cD:
	if 64 <= uint32(aX) {
		goto cE
	}
	AB = cD
	po = aX
cF:
	if po != 0 {
		AC = AB
		hO = po
		goto E
	}
cG:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hQ != 0 {
		goto cH
	}
	cF = L
	aY = r
cI:
	if 64 <= uint32(aY) {
		goto cJ
	}
	AK = cF
	pv = aY
cK:
	if pv != 0 {
		AL = AK
		hT = pv
		goto F
	}
cL:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	l = e + 8
	hV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if hV != 0 {
		goto cM
	}
	cH = G
	aZ = i
cN:
	if 64 <= uint32(aZ) {
		goto cO
	}
	AT = cH
	pC = aZ
cP:
	if pC != 0 {
		AU = AT
		hY = pC
		goto G
	}
cQ:
	h0 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h0 != 0 {
		goto cR
	}
	cJ = L
	a0 = r
cS:
	if 64 <= uint32(a0) {
		goto cT
	}
	A2 = cJ
	pJ = a0
cU:
	if pJ != 0 {
		A3 = A2
		h3 = pJ
		goto H
	}
cV:
	h5 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h5 != 0 {
		goto cW
	}
	cL = G
	a1 = i
cX:
	if 64 <= uint32(a1) {
		goto cY
	}
	Bb = cL
	pQ = a1
cZ:
	if pQ != 0 {
		Bc = Bb
		h8 = pQ
		goto I
	}
c0:
	g = e + 384
	Be = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(l)+40))
	bX = Be + ia
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bX
	Bf = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if uint32(bX) < uint32(Be) {
		goto c1
	}
	ib = Bf
c2:
	pU = e + 52
	Bh = 56
	if uint32(ia) < uint32(Bh) {
		goto c3
	}
	ic = 120
c4:
	Bi = ic - ia
	if Bi != 0 {
		goto c5
	}
c6:
	Bj = pU + ic
	Bk = 5
	Bl = 65280
	Bm = 11
	Bn = 16711680
	*(*int32)(unsafe.Add(a, uint32(Bj)+4)) = int32(uint32(bX)>>21)&255 | (int32(uint32(bX)>>(uint(Bk)%32))&Bl | (bX<<(uint(Bm)%32)&Bn | bX<<27))
	Bo = ib << 3
	Bp = 24
	*(*int32)(unsafe.Add(a, uint32(Bj))) = int32(uint32(ib)>>(uint(Bk)%32))&Bl | (ib<<(uint(Bm)%32)&Bn | (Bo|int32(uint32(bX)>>29))<<(uint(Bp)%32)) | int32(uint32(Bo)>>(uint(Bp)%32))
	m.StepsLeft = b - 1
	Fn2057(m, pU, ic+8, l)
	a = m.M
	b = m.StepsLeft
	en = 0
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if en != 32 {
		goto c8
	}
	bY = i
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 33 <= uint32(bY) {
		goto da
	}
	ai = e + 180
	ik = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if ik != 0 {
		goto db
	}
	cP = g
	a3 = bY
dc:
	if 64 <= uint32(a3) {
		goto dd
	}
	BH = cP
	p5 = a3
de:
	if p5 != 0 {
		BI = BH
		in = p5
		goto J
	}
df:
	ip = i
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ip != 0 {
		goto dh
	}
	bZ = e + 180
	B2 = *(*int32)(unsafe.Add(a, uint32(bZ)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(bZ)+40))
	b0 = B2 + iB
	*(*int32)(unsafe.Add(a, uint32(bZ)+32)) = b0
	B3 = *(*int32)(unsafe.Add(a, uint32(bZ)+36))
	if uint32(b0) < uint32(B2) {
		goto di
	}
	iC = B3
dj:
	qn = e + 224
	B5 = 56
	if uint32(iB) < uint32(B5) {
		goto dk
	}
	iD = 120
dl:
	B6 = iD - iB
	if B6 != 0 {
		goto dm
	}
dn:
	B7 = qn + iD
	B8 = 5
	B9 = 65280
	Ca = 11
	Cb = 16711680
	*(*int32)(unsafe.Add(a, uint32(B7)+4)) = int32(uint32(b0)>>21)&255 | (int32(uint32(b0)>>(uint(B8)%32))&B9 | (b0<<(uint(Ca)%32)&Cb | b0<<27))
	Cc = iC << 3
	Cd = 24
	*(*int32)(unsafe.Add(a, uint32(B7))) = int32(uint32(iC)>>(uint(B8)%32))&B9 | (iC<<(uint(Ca)%32)&Cb | (Cc|int32(uint32(b0)>>29))<<(uint(Cd)%32)) | int32(uint32(Cc)>>(uint(Cd)%32))
	m.StepsLeft = b - 1
	Fn2057(m, qn, iD+8, bZ)
	a = m.M
	b = m.StepsLeft
	eo = 0
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo != 32 {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	qo = i
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qo != 0 {
		goto dr
	}
	b1 = e + 8
	av = e + 352
	Cp = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	iJ = *(*int32)(unsafe.Add(a, uint32(b1)+40))
	b2 = Cp + iJ
	*(*int32)(unsafe.Add(a, uint32(b1)+32)) = b2
	Cq = *(*int32)(unsafe.Add(a, uint32(b1)+36))
	if uint32(b2) < uint32(Cp) {
		goto ds
	}
	iK = Cq
dt:
	qw = e + 52
	Cs = 56
	if uint32(iJ) < uint32(Cs) {
		goto du
	}
	iL = 120
dv:
	Ct = iL - iJ
	if Ct != 0 {
		goto dw
	}
dx:
	Cu = qw + iL
	Cv = 5
	Cw = 65280
	Cx = 11
	Cy = 16711680
	*(*int32)(unsafe.Add(a, uint32(Cu)+4)) = int32(uint32(b2)>>21)&255 | (int32(uint32(b2)>>(uint(Cv)%32))&Cw | (b2<<(uint(Cx)%32)&Cy | b2<<27))
	Cz = iK << 3
	CA = 24
	*(*int32)(unsafe.Add(a, uint32(Cu))) = int32(uint32(iK)>>(uint(Cv)%32))&Cw | (iK<<(uint(Cx)%32)&Cy | (Cz|int32(uint32(b2)>>29))<<(uint(CA)%32)) | int32(uint32(Cz)>>(uint(CA)%32))
	m.StepsLeft = b - 1
	Fn2057(m, qw, iL+8, b1)
	a = m.M
	b = m.StepsLeft
	ep = 0
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep != 32 {
		goto dz
	}
	if 32769 <= uint32(i) {
		goto dA
	}
	qx = pi - (i+15)&-16
	m.G0 = qx
	CD = qx
	I = qx
dB:
	b3 = I
	eq = i
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32 <= uint32(eq) {
		goto dD
	}
	if eq != 0 {
		goto dE
	}
dF:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	CF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = CF
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	qy = CF
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(qy) < uint32(Q0+16) {
		goto dH
	}
	b4 = e + 8
	CP = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	iR = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	b5 = CP + iR
	*(*int32)(unsafe.Add(a, uint32(b4)+32)) = b5
	CQ = *(*int32)(unsafe.Add(a, uint32(b4)+36))
	if uint32(b5) < uint32(CP) {
		goto dI
	}
	iS = CQ
dJ:
	qG = e + 52
	CS = 56
	if uint32(iR) < uint32(CS) {
		goto dK
	}
	iT = 120
dL:
	CT = iT - iR
	if CT != 0 {
		goto dM
	}
dN:
	CU = qG + iT
	CV = 5
	CW = 65280
	CX = 11
	CY = 16711680
	*(*int32)(unsafe.Add(a, uint32(CU)+4)) = int32(uint32(b5)>>21)&255 | (int32(uint32(b5)>>(uint(CV)%32))&CW | (b5<<(uint(CX)%32)&CY | b5<<27))
	CZ = iS << 3
	C0 = 24
	*(*int32)(unsafe.Add(a, uint32(CU))) = int32(uint32(iS)>>(uint(CV)%32))&CW | (iS<<(uint(CX)%32)&CY | (CZ|int32(uint32(b5)>>29))<<(uint(C0)%32)) | int32(uint32(CZ)>>(uint(C0)%32))
	m.StepsLeft = b - 1
	Fn2057(m, qG, iT+8, b4)
	a = m.M
	b = m.StepsLeft
	er = 0
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er != 32 {
		goto dP
	}
	cY = CD - (r+15)&-16
	m.G0 = cY
	if r != 0 {
		goto dQ
	}
dR:
	a8 = 0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 != o5 {
		goto dT
	}
	Eb = 9623169
	ro = 123
	m.StepsLeft = b - 1
	Ec = Fn18585(m, Eb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ra = Fn18588(m, aV, Eb, ro)
	a = m.M
	b = m.StepsLeft
	if uint32(Ec) < uint32(ro) {
		goto dU
	}
	Ed = ro
dV:
	rp = Ra + Ed
	if Aj != 0 {
		goto dW
	}
	jt = 120
	Eg = rp
dX:
	Eh = 0
	if Eh < jt {
		goto dY
	}
	rq = Eh
dZ:
	if uint32(rq) < uint32(r) {
		goto d0
	}
	et = r
d1:
	m.StepsLeft = b - 1
	Ei = Fn18585(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Rc = Fn18588(m, Eg, L, et)
	a = m.M
	b = m.StepsLeft
	if uint32(Ei) < uint32(et) {
		goto d2
	}
	Ej = et
d3:
	rr = Rc + Ej
	rs = jt - et
	if 0 < rs {
		goto d4
	}
	El = rr
	Em = rs
d5:
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	Rg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ju = El
	rt = Re | (Rf<<8 | Rg<<16)
	jv = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	En = jv + Em
	Eo = 0
	if base.B2i32(jv == -4)|base.B2i32(En <= Eo) == Eo {
		goto d7
	}
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	jw = ju
	jx = 0
	ru = Ri | (Rj<<8 | Rk<<16)
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eq = jx + En
	Er = 0
	if base.B2i32(jx == -4)|base.B2i32(Eq <= Er) == Er {
		goto d9
	}
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	jy = jw
	rv = 4
	jz = Eq
	rw = Rm | (Rn<<8 | Ro<<16)
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = 0
	if base.B2i32(rv == rx)|base.B2i32(jz <= rx) == rx {
		goto eb
	}
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jA = jy
	jB = 0
	rz = Rq | (Rr<<8 | Rs<<16)
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Et = jB + jz
	Eu = 0
	if base.B2i32(jB == -4)|base.B2i32(Et <= Eu) == Eu {
		goto ed
	}
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	jC = jA
	jD = 0
	rA = Ru | (Rv<<8 | Rw<<16)
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ew = jD + Et
	Ex = 0
	if base.B2i32(jD == -4)|base.B2i32(Ew <= Ex) == Ex {
		goto ef
	}
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	jE = jC
	rB = 4
	jF = Ew
	rC = Ry | (Rz<<8 | RA<<16)
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = 0
	if base.B2i32(rB == rD)|base.B2i32(jF <= rD) == rD {
		goto eh
	}
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	jG = jE
	jH = 0
	rF = RC | (RD<<8 | RE<<16)
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ez = jH + jF
	EA = 0
	if base.B2i32(jH == -4)|base.B2i32(Ez <= EA) == EA {
		goto ej
	}
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	jI = jG
	jJ = 0
	rG = RG | (RH<<8 | RI<<16)
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EC = jJ + Ez
	ED = 0
	if base.B2i32(jJ == -4)|base.B2i32(EC <= ED) == ED {
		goto el
	}
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	jK = jI
	rH = 4
	jL = EC
	rI = RK | (RL<<8 | RM<<16)
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = 0
	if base.B2i32(rH == rJ)|base.B2i32(jL <= rJ) == rJ {
		goto en
	}
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+29)))
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	jM = jK
	jN = 0
	rL = RO | (RP<<8 | RQ<<16)
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EF = jN + jL
	EG = 0
	if base.B2i32(jN == -4)|base.B2i32(EF <= EG) == EG {
		goto ep
	}
	RS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+30)))
	jO = jM
	rM = RS
	jP = 0
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EI = jP + EF
	EJ = 0
	if base.B2i32(jP == -3)|base.B2i32(EI <= EJ) == EJ {
		goto er
	}
	EL = 0
	if EI <= EL {
		goto es
	}
	RU = 0
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(RU)
	rN = aV
et:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	bf = e + 180
	EM = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(bf)+40))
	b8 = EM + jQ
	*(*int32)(unsafe.Add(a, uint32(bf)+32)) = b8
	EN = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	if uint32(b8) < uint32(EM) {
		goto eu
	}
	jR = EN
ev:
	rO = e + 224
	EP = 56
	if uint32(jQ) < uint32(EP) {
		goto ew
	}
	jS = 120
ex:
	EQ = jS - jQ
	if EQ != 0 {
		goto ey
	}
ez:
	ER = rO + jS
	ES = 5
	ET = 65280
	EU = 11
	EV = 16711680
	*(*int32)(unsafe.Add(a, uint32(ER)+4)) = int32(uint32(b8)>>21)&255 | (int32(uint32(b8)>>(uint(ES)%32))&ET | (b8<<(uint(EU)%32)&EV | b8<<27))
	EW = jR << 3
	EX = 24
	*(*int32)(unsafe.Add(a, uint32(ER))) = int32(uint32(jR)>>(uint(ES)%32))&ET | (jR<<(uint(EU)%32)&EV | (EW|int32(uint32(b8)>>29))<<(uint(EX)%32)) | int32(uint32(EW)>>(uint(EX)%32))
	m.StepsLeft = b - 1
	Fn2057(m, rO, jS+8, bf)
	a = m.M
	b = m.StepsLeft
	eu = 0
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu != 32 {
		goto eB
	}
	base.MemoryFill(m, av, int32(0), int32(32))
	if i != 0 {
		goto eC
	}
eD:
	if r != 0 {
		goto eE
	}
eF:
	base.MemoryFill(m, bf, int32(0), int32(172))
	base.MemoryFill(m, e+8, int32(0), int32(172))
	if pg != 0 {
		goto eG
	}
eH:
	if pj != 0 {
		goto eI
	}
eJ:
	E0 = 0
	if base.B2i32(ph == E0)|At == E0 {
		goto eK
	}
eL:
	E1 = 0
	if Au|base.B2i32(pk == E1) == E1 {
		goto eM
	}
eN:
	if uint32(i) < 32769 {
		rP = rN
		goto K
	}
	m.StepsLeft = b - 1
	Fn4966(m, I)
	a = m.M
	b = m.StepsLeft
	RX = m.ExcPending
	if RX != 0 {
		goto a
	}
	rP = rN
K:
	m.G0 = e + 416
	if rP == 0 {
		goto eO
	}
	m.StepsLeft = b - 1
	ev = Fn18585(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ew = Fn5014(m, ev&-8+24)
	a = m.M
	b = m.StepsLeft
	RZ = m.ExcPending
	if RZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ew))) = 94489280513
	E2 = ew + 16
	if ev != 0 {
		goto eP
	}
eQ:
	R0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ev+E2))) = uint8(R0)
	base.MemoryFill(m, aV, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4966(m, aV)
	a = m.M
	b = m.StepsLeft
	R1 = m.ExcPending
	if R1 != 0 {
		goto a
	}
	A = ew
	goto b
bW:
	OF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if OF != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	aA = Fn4998(m)
	a = m.M
	b = m.StepsLeft
	OG = m.ExcPending
	if OG != 0 {
		goto a
	}
	OH = m.G0
	d = OH - 832
	m.G0 = d
	vY = 5000
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if vZ != 36 {
		goto eR
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if v0 != 54 {
		goto eS
	}
	OI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	l4 = 36 - OI
L:
	if l4 != 0 {
		goto eT
	}
	v1 = 3
eU:
	eb = l1 + v1
	v2 = 9623572
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if v3 == 0 {
		goto eV
	}
	l5 = eb + 1
	fk = v2
	l6 = 6
	l7 = v3
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v4 = 0
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	if base.B2i32(l6 == v4)|(base.B2i32(l7 != v5)|base.B2i32(v5 == v4)) != 0 {
		v8 = fk
		v9 = l7
		goto eX
	}
	l8 = 1
	v6 = fk + l8
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if v7 != 0 {
		l5 = l5 + l8
		fk = v6
		l6 = l6 - l8
		l7 = v7
		goto eW
	}
	v8 = v6
	v9 = 0
eX:
	wa = v8
	wb = v9
eY:
	OJ = int32(*(*uint8)(unsafe.Add(a, uint32(wa))))
	if wb-OJ != 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	wc = Fn18568(m, eb+7, d+360, 10)
	a = m.M
	b = m.StepsLeft
	OK = m.ExcPending
	if OK != 0 {
		goto a
	}
	wd = *(*int32)(unsafe.Add(a, uint32(d)+360))
	we = int32(*(*uint8)(unsafe.Add(a, uint32(wd))))
	if we == 36 {
		goto e0
	}
	wf = vY
	wg = eb
e1:
	l9 = wf
	at = wg
	wh = base.B2i32(we == 36)
e2:
	OL = 8932188
	OM = m.G0
	aB = OM - 32
	m.G0 = aB
	ma = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if ma != 0 {
		goto e3
	}
e4:
	m.StepsLeft = b - 1
	OO = Fn18577(m, at, base.I32_extend8_s(ma))
	a = m.M
	b = m.StepsLeft
	fl = OO
h:
	m.G0 = aB + 32
	wn = fl - at
	m.StepsLeft = b - 1
	h = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	if l0&7 != 0 {
		goto e5
	}
	F = l0
	mj = d
	mk = p
	ml = p
	wr = p
e6:
	if uint32(wn) < 16 {
		goto e7
	}
	q = 16
e8:
	ws = at & 7
	if ws == 0 {
		goto e9
	}
	fm = mj - (q+24)&-16
	fn = fm + 8
	m.G0 = fm
	if q != 0 {
		goto fa
	}
fb:
	OT = 0
	*(*uint8)(unsafe.Add(a, uint32(fn+q))) = uint8(OT)
	K = fn
	mm = fm
	mn = fn
	mo = fm
fc:
	kB = 0
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = kB
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = kB
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = kB
	x = d + 360
	to = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(to == kB) == 0 {
		goto fd
	}
	ch = F
	aC = h
fe:
	if 128 <= uint32(aC) {
		goto ff
	}
	wx = ch
	mr = aC
fg:
	if mr != 0 {
		wy = wx
		fr = mr
		goto M
	}
fh:
	tq = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(tq == 0) == 0 {
		goto fi
	}
	ci = K
	aD = q
fj:
	if 128 <= uint32(aD) {
		goto fk
	}
	wF = ci
	mx = aD
fl:
	if mx != 0 {
		wG = wF
		fw = mx
		goto N
	}
fm:
	kC = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = kC
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = kC
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = kC
	k = d + 16
	ts = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(ts == kC) == 0 {
		goto fn
	}
	cj = F
	aE = h
fo:
	if 128 <= uint32(aE) {
		goto fp
	}
	wN = cj
	mD = aE
fq:
	if mD != 0 {
		wO = wN
		fB = mD
		goto O
	}
fr:
	tu = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(tu == 0) == 0 {
		goto fs
	}
	ck = K
	aF = q
ft:
	if 128 <= uint32(aF) {
		goto fu
	}
	wV = ck
	mJ = aF
fv:
	if mJ != 0 {
		wW = wV
		fG = mJ
		goto P
	}
fw:
	tw = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(tw == 0) == 0 {
		goto fx
	}
	cl = F
	aG = h
fy:
	if 128 <= uint32(aG) {
		goto fz
	}
	w3 = cl
	mP = aG
fA:
	if mP != 0 {
		w4 = w3
		fL = mP
		goto Q
	}
fB:
	cm = d + 80
	cn = d + 424
	f = d + 768
	Jx = *(*int64)(unsafe.Add(a, uint32(k)+64))
	ty = *(*int64)(unsafe.Add(a, uint32(k)+80))
	P = Jx + ty
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = P
	Jy = *(*int64)(unsafe.Add(a, uint32(k)+72))
	if uint64(P) < uint64(Jx) {
		goto fC
	}
	bn = Jy
fD:
	mT = d + 104
	if 111 < uint64(ty) {
		goto fE
	}
	fN = 112
fF:
	w7 = base.I32_wrap_i64(ty)
	w8 = fN - w7
	if w8 != 0 {
		goto fG
	}
fH:
	w9 = mT + fN
	JA = 37
	JB = 65280
	JC = 21
	JD = 16711680
	JE = 5
	JF = 4278190080
	JG = 11
	JH = 1095216660480
	JI = 27
	JJ = 280375465082880
	JK = 43
	JL = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(w9+8))) = int64(uint64(P)>>53)&255 | (int64(uint64(P)>>(uint(JA)%64))&JB | (int64(uint64(P)>>(uint(JC)%64))&JD | (int64(uint64(P)>>(uint(JE)%64))&JF | (P<<(uint(JG)%64)&JH | (P<<(uint(JI)%64)&JJ | (P<<(uint(JK)%64)&JL | P<<59))))))
	JM = bn << 3
	JN = 56
	*(*int64)(unsafe.Add(a, uint32(w9))) = int64(uint64(bn)>>(uint(JA)%64))&JB | (int64(uint64(bn)>>(uint(JC)%64))&JD | (int64(uint64(bn)>>(uint(JE)%64))&JF | (bn<<(uint(JG)%64)&JH | (bn<<(uint(JI)%64)&JJ | (bn<<(uint(JK)%64)&JL | (JM|int64(uint64(P)>>61))<<(uint(JN)%64)))))) | int64(uint64(JM)>>(uint(JN)%64))
	m.StepsLeft = b - 1
	Fn2060(m, mT, fN+16, k)
	a = m.M
	b = m.StepsLeft
	ec = 0
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec != 64 {
		goto fJ
	}
	bG = h
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 65 <= uint32(bG) {
		goto fL
	}
	W = d + 360
	tB = *(*int64)(unsafe.Add(a, uint32(W)+80))
	if base.B2i32(tB == 0) == 0 {
		goto fM
	}
	cp = f
	aI = bG
fN:
	if 128 <= uint32(aI) {
		goto fO
	}
	xm = cp
	m2 = aI
fP:
	if m2 != 0 {
		xn = xm
		fX = m2
		goto R
	}
fQ:
	fZ = h
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fZ != 0 {
		goto fS
	}
	bL = d + 360
	JZ = *(*int64)(unsafe.Add(a, uint32(bL)+64))
	tH = *(*int64)(unsafe.Add(a, uint32(bL)+80))
	Q = JZ + tH
	*(*int64)(unsafe.Add(a, uint32(bL)+64)) = Q
	J0 = *(*int64)(unsafe.Add(a, uint32(bL)+72))
	if uint64(Q) < uint64(JZ) {
		goto fT
	}
	bp = J0
fU:
	ni = d + 448
	if 111 < uint64(tH) {
		goto fV
	}
	gb = 112
fW:
	xG = base.I32_wrap_i64(tH)
	xH = gb - xG
	if xH != 0 {
		goto fX
	}
fY:
	xI = ni + gb
	J2 = 37
	J3 = 65280
	J4 = 21
	J5 = 16711680
	J6 = 5
	J7 = 4278190080
	J8 = 11
	J9 = 1095216660480
	Ka = 27
	Kb = 280375465082880
	Kc = 43
	Kd = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(xI+8))) = int64(uint64(Q)>>53)&255 | (int64(uint64(Q)>>(uint(J2)%64))&J3 | (int64(uint64(Q)>>(uint(J4)%64))&J5 | (int64(uint64(Q)>>(uint(J6)%64))&J7 | (Q<<(uint(J8)%64)&J9 | (Q<<(uint(Ka)%64)&Kb | (Q<<(uint(Kc)%64)&Kd | Q<<59))))))
	Ke = bp << 3
	Kf = 56
	*(*int64)(unsafe.Add(a, uint32(xI))) = int64(uint64(bp)>>(uint(J2)%64))&J3 | (int64(uint64(bp)>>(uint(J4)%64))&J5 | (int64(uint64(bp)>>(uint(J6)%64))&J7 | (bp<<(uint(J8)%64)&J9 | (bp<<(uint(Ka)%64)&Kb | (bp<<(uint(Kc)%64)&Kd | (Ke|int64(uint64(Q)>>61))<<(uint(Kf)%64)))))) | int64(uint64(Ke)>>(uint(Kf)%64))
	m.StepsLeft = b - 1
	Fn2060(m, ni, gb+16, bL)
	a = m.M
	b = m.StepsLeft
	ed = 0
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ed != 64 {
		goto f0
	}
	tI = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = tI
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = tI
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = tI
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	nj = h
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nj != 0 {
		goto f2
	}
	bN = d + 16
	ct = d + 704
	Ko = *(*int64)(unsafe.Add(a, uint32(bN)+64))
	tL = *(*int64)(unsafe.Add(a, uint32(bN)+80))
	R = Ko + tL
	*(*int64)(unsafe.Add(a, uint32(bN)+64)) = R
	Kp = *(*int64)(unsafe.Add(a, uint32(bN)+72))
	if uint64(R) < uint64(Ko) {
		goto f3
	}
	br = Kp
f4:
	nq = d + 104
	if 111 < uint64(tL) {
		goto f5
	}
	gh = 112
f6:
	xR = base.I32_wrap_i64(tL)
	xS = gh - xR
	if xS != 0 {
		goto f7
	}
f8:
	xT = nq + gh
	Kr = 37
	Ks = 65280
	Kt = 21
	Ku = 16711680
	Kv = 5
	Kw = 4278190080
	Kx = 11
	Ky = 1095216660480
	Kz = 27
	KA = 280375465082880
	KB = 43
	KC = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(xT+8))) = int64(uint64(R)>>53)&255 | (int64(uint64(R)>>(uint(Kr)%64))&Ks | (int64(uint64(R)>>(uint(Kt)%64))&Ku | (int64(uint64(R)>>(uint(Kv)%64))&Kw | (R<<(uint(Kx)%64)&Ky | (R<<(uint(Kz)%64)&KA | (R<<(uint(KB)%64)&KC | R<<59))))))
	KD = br << 3
	KE = 56
	*(*int64)(unsafe.Add(a, uint32(xT))) = int64(uint64(br)>>(uint(Kr)%64))&Ks | (int64(uint64(br)>>(uint(Kt)%64))&Ku | (int64(uint64(br)>>(uint(Kv)%64))&Kw | (br<<(uint(Kx)%64)&Ky | (br<<(uint(Kz)%64)&KA | (br<<(uint(KB)%64)&KC | (KD|int64(uint64(R)>>61))<<(uint(KE)%64)))))) | int64(uint64(KD)>>(uint(KE)%64))
	m.StepsLeft = b - 1
	Fn2060(m, nq, gh+16, bN)
	a = m.M
	b = m.StepsLeft
	ee = 0
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ee != 64 {
		goto ga
	}
	if 32769 <= uint32(h) {
		goto gb
	}
	nr = mm - (h+15)&-16
	m.G0 = nr
	xU = nr
	H = nr
gc:
	ef = h
	gi = H
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 64 <= uint32(ef) {
		goto ge
	}
	if ef != 0 {
		goto gf
	}
gg:
	tM = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = tM
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = tM
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = tM
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	ns = 0
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(ns) < uint32(OW+16) {
		goto gi
	}
	bP = d + 16
	KN = *(*int64)(unsafe.Add(a, uint32(bP)+64))
	tP = *(*int64)(unsafe.Add(a, uint32(bP)+80))
	S = KN + tP
	*(*int64)(unsafe.Add(a, uint32(bP)+64)) = S
	KO = *(*int64)(unsafe.Add(a, uint32(bP)+72))
	if uint64(S) < uint64(KN) {
		goto gj
	}
	bt = KO
gk:
	nz = d + 104
	if 111 < uint64(tP) {
		goto gl
	}
	gp = 112
gm:
	x4 = base.I32_wrap_i64(tP)
	x5 = gp - x4
	if x5 != 0 {
		goto gn
	}
gp:
	x6 = nz + gp
	KQ = 37
	KR = 65280
	KS = 21
	KT = 16711680
	KU = 5
	KV = 4278190080
	KW = 11
	KX = 1095216660480
	KY = 27
	KZ = 280375465082880
	K0 = 43
	K1 = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(x6+8))) = int64(uint64(S)>>53)&255 | (int64(uint64(S)>>(uint(KQ)%64))&KR | (int64(uint64(S)>>(uint(KS)%64))&KT | (int64(uint64(S)>>(uint(KU)%64))&KV | (S<<(uint(KW)%64)&KX | (S<<(uint(KY)%64)&KZ | (S<<(uint(K0)%64)&K1 | S<<59))))))
	K2 = bt << 3
	K3 = 56
	*(*int64)(unsafe.Add(a, uint32(x6))) = int64(uint64(bt)>>(uint(KQ)%64))&KR | (int64(uint64(bt)>>(uint(KS)%64))&KT | (int64(uint64(bt)>>(uint(KU)%64))&KV | (bt<<(uint(KW)%64)&KX | (bt<<(uint(KY)%64)&KZ | (bt<<(uint(K0)%64)&K1 | (K2|int64(uint64(S)>>61))<<(uint(K3)%64)))))) | int64(uint64(K2)>>(uint(K3)%64))
	m.StepsLeft = b - 1
	Fn2060(m, nz, gp+16, bP)
	a = m.M
	b = m.StepsLeft
	eg = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg != 64 {
		goto gr
	}
	cv = xU - (q+15)&-16
	m.G0 = cv
	if q != 0 {
		goto gs
	}
gt:
	aN = 0
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN != l9 {
		goto gv
	}
	yY = 9623568
	ob = 123
	m.StepsLeft = b - 1
	yZ = Fn18585(m, yY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	OZ = Fn18588(m, aA, yY, ob)
	a = m.M
	b = m.StepsLeft
	if uint32(yZ) < uint32(ob) {
		goto gw
	}
	y0 = ob
gx:
	oc = OZ + y0
	if wh != 0 {
		goto gy
	}
	gX = 120
	y3 = oc
gz:
	y4 = 0
	if y4 < gX {
		goto gA
	}
	od = y4
gB:
	if uint32(od) < uint32(q) {
		goto gC
	}
	ei = q
gD:
	m.StepsLeft = b - 1
	y5 = Fn18585(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O1 = Fn18588(m, y3, K, ei)
	a = m.M
	b = m.StepsLeft
	if uint32(y5) < uint32(ei) {
		goto gE
	}
	y6 = ei
gF:
	oe = O1 + y6
	of = gX - ei
	if 0 < of {
		goto gG
	}
	y8 = oe
	y9 = of
gH:
	O3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	O4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	O5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	gY = y8
	og = 4
	gZ = y9
	oh = O3 | (O4<<8 | O5<<16)
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = 0
	if base.B2i32(og == oi)|base.B2i32(gZ <= oi) == oi {
		goto gJ
	}
	O7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	O9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	g0 = gY
	g1 = 0
	ok = O7 | (O8<<8 | O9<<16)
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	za = g1 + gZ
	zb = 0
	if base.B2i32(g1 == -4)|base.B2i32(za <= zb) == zb {
		goto gL
	}
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	Pc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	Pd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	g2 = g0
	g3 = 0
	ol = Pb | (Pc<<8 | Pd<<16)
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zd = g3 + za
	ze = 0
	if base.B2i32(g3 == -4)|base.B2i32(zd <= ze) == ze {
		goto gN
	}
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	g4 = g2
	om = 4
	g5 = zd
	on = Pf | (Pg<<8 | Ph<<16)
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = 0
	if base.B2i32(om == oo)|base.B2i32(g5 <= oo) == oo {
		goto gP
	}
	Pj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Pk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	Pl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	g6 = g4
	g7 = 0
	oq = Pj | (Pk<<8 | Pl<<16)
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zg = g7 + g5
	zh = 0
	if base.B2i32(g7 == -4)|base.B2i32(zg <= zh) == zh {
		goto gR
	}
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	Pp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	g8 = g6
	g9 = 0
	or = Pn | (Po<<8 | Pp<<16)
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zj = g9 + zg
	zk = 0
	if base.B2i32(g9 == -4)|base.B2i32(zj <= zk) == zk {
		goto gT
	}
	Pr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	Ps = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	ha = g8
	os = 4
	hb = zj
	ot = Pr | (Ps<<8 | Pt<<16)
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ou = 0
	if base.B2i32(os == ou)|base.B2i32(hb <= ou) == ou {
		goto gV
	}
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	hc = ha
	hd = 0
	ow = Pv | (Pw<<8 | Px<<16)
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zm = hd + hb
	zn = 0
	if base.B2i32(hd == -4)|base.B2i32(zm <= zn) == zn {
		goto gX
	}
	Pz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	PB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	he = hc
	hf = 0
	ox = Pz | (PA<<8 | PB<<16)
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zp = hf + zm
	zq = 0
	if base.B2i32(hf == -4)|base.B2i32(zp <= zq) == zq {
		goto gZ
	}
	PD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	PF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	hg = he
	oy = 4
	hh = zp
	oz = PD | (PE<<8 | PF<<16)
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = 0
	if base.B2i32(oy == oA)|base.B2i32(hh <= oA) == oA {
		goto g1
	}
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	PI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	PJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	hi = hg
	hj = 0
	oC = PH | (PI<<8 | PJ<<16)
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zs = hj + hh
	zt = 0
	if base.B2i32(hj == -4)|base.B2i32(zs <= zt) == zt {
		goto g3
	}
	PL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	PM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	PN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	hk = hi
	hl = 0
	oD = PL | (PM<<8 | PN<<16)
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zv = hl + zs
	zw = 0
	if base.B2i32(hl == -4)|base.B2i32(zv <= zw) == zw {
		goto g5
	}
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	PR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hm = hk
	oE = 4
	hn = zv
	oF = PP | (PQ<<8 | PR<<16)
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = 0
	if base.B2i32(oE == oG)|base.B2i32(hn <= oG) == oG {
		goto g7
	}
	PT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	PV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	ho = hm
	hp = 0
	oI = PT | (PU<<8 | PV<<16)
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zy = hp + hn
	zz = 0
	if base.B2i32(hp == -4)|base.B2i32(zy <= zz) == zz {
		goto g9
	}
	PX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	PY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	hq = ho
	hr = 0
	oJ = PX | (PY<<8 | PZ<<16)
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zB = hr + zy
	zC = 0
	if base.B2i32(hr == -4)|base.B2i32(zB <= zC) == zC {
		goto hb
	}
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	P3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	hs = hq
	oK = 4
	ht = zB
	oL = P1 | (P2<<8 | P3<<16)
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = 0
	if base.B2i32(oK == oM)|base.B2i32(ht <= oM) == oM {
		goto hd
	}
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	P6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	P7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	hu = hs
	hv = 0
	oO = P5 | (P6<<8 | P7<<16)
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zE = hv + ht
	zF = 0
	if base.B2i32(hv == -4)|base.B2i32(zE <= zF) == zF {
		goto hf
	}
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	hw = hu
	hx = 0
	oP = P9 | (Qa<<8 | Qb<<16)
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zH = hx + zE
	zI = 0
	if base.B2i32(hx == -4)|base.B2i32(zH <= zI) == zI {
		goto hh
	}
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	hy = hw
	oQ = 4
	hz = zH
	oR = Qd | (Qe<<8 | Qf<<16)
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = 0
	if base.B2i32(oQ == oS)|base.B2i32(hz <= oS) == oS {
		goto hj
	}
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	hA = hy
	hB = 0
	oU = Qh | (Qi<<8 | Qj<<16)
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zK = hB + hz
	zL = 0
	if base.B2i32(hB == -4)|base.B2i32(zK <= zL) == zL {
		goto hl
	}
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	Qm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	hC = hA
	hD = 0
	oV = Ql | (Qm<<8 | Qn<<16)
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zN = hD + zK
	zO = 0
	if base.B2i32(hD == -4)|base.B2i32(zN <= zO) == zO {
		goto hn
	}
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	hE = 0
	hF = zN
	oW = Qp
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zQ = hC + hE
	zR = 0
	if base.B2i32(hE == 2)|base.B2i32(hF <= zR) == zR {
		goto hp
	}
	zT = 0
	if hF <= zT {
		goto hq
	}
	Qr = 0
	*(*uint8)(unsafe.Add(a, uint32(zQ))) = uint8(Qr)
	oX = aA
hr:
	t4 = 0
	*(*int64)(unsafe.Add(a, uint32(cn))) = t4
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = t4
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = t4
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	aU = d + 360
	LF = *(*int64)(unsafe.Add(a, uint32(aU)+64))
	t5 = *(*int64)(unsafe.Add(a, uint32(aU)+80))
	U = LF + t5
	*(*int64)(unsafe.Add(a, uint32(aU)+64)) = U
	LG = *(*int64)(unsafe.Add(a, uint32(aU)+72))
	if uint64(U) < uint64(LF) {
		goto hs
	}
	bx = LG
ht:
	oY = d + 448
	if 111 < uint64(t5) {
		goto hu
	}
	hG = 112
hv:
	zU = base.I32_wrap_i64(t5)
	zV = hG - zU
	if zV != 0 {
		goto hw
	}
hx:
	zW = oY + hG
	LI = 37
	LJ = 65280
	LK = 21
	LL = 16711680
	LM = 5
	LN = 4278190080
	LO = 11
	LP = 1095216660480
	LQ = 27
	LR = 280375465082880
	LS = 43
	LT = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(zW+8))) = int64(uint64(U)>>53)&255 | (int64(uint64(U)>>(uint(LI)%64))&LJ | (int64(uint64(U)>>(uint(LK)%64))&LL | (int64(uint64(U)>>(uint(LM)%64))&LN | (U<<(uint(LO)%64)&LP | (U<<(uint(LQ)%64)&LR | (U<<(uint(LS)%64)&LT | U<<59))))))
	LU = bx << 3
	LV = 56
	*(*int64)(unsafe.Add(a, uint32(zW))) = int64(uint64(bx)>>(uint(LI)%64))&LJ | (int64(uint64(bx)>>(uint(LK)%64))&LL | (int64(uint64(bx)>>(uint(LM)%64))&LN | (bx<<(uint(LO)%64)&LP | (bx<<(uint(LQ)%64)&LR | (bx<<(uint(LS)%64)&LT | (LU|int64(uint64(U)>>61))<<(uint(LV)%64)))))) | int64(uint64(LU)>>(uint(LV)%64))
	m.StepsLeft = b - 1
	Fn2060(m, oY, hG+16, aU)
	a = m.M
	b = m.StepsLeft
	ej = 0
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ej != 64 {
		goto hz
	}
	base.MemoryFill(m, ct, int32(0), int32(64))
	if h != 0 {
		goto hA
	}
hB:
	if q != 0 {
		goto hC
	}
hD:
	base.MemoryFill(m, aU, int32(0), int32(344))
	base.MemoryFill(m, d+16, int32(0), int32(344))
	if mk != 0 {
		goto hE
	}
hF:
	if mn != 0 {
		goto hG
	}
hH:
	zX = 0
	if base.B2i32(ml == zX)|wr == zX {
		goto hI
	}
hJ:
	zY = 0
	if ws|base.B2i32(mo == zY) == zY {
		goto hK
	}
hL:
	if uint32(h) < 32769 {
		oZ = oX
		goto S
	}
	m.StepsLeft = b - 1
	Fn4966(m, H)
	a = m.M
	b = m.StepsLeft
	Qu = m.ExcPending
	if Qu != 0 {
		goto a
	}
	oZ = oX
S:
	m.G0 = d + 832
	if oZ == 0 {
		goto hM
	}
	m.StepsLeft = b - 1
	ek = Fn18585(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	el = Fn5014(m, ek&-8+24)
	a = m.M
	b = m.StepsLeft
	Qw = m.ExcPending
	if Qw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(el))) = 94489280513
	zZ = el + 16
	if ek != 0 {
		goto hN
	}
hO:
	Qx = 0
	*(*uint8)(unsafe.Add(a, uint32(ek+zZ))) = uint8(Qx)
	base.MemoryFill(m, aA, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4966(m, aA)
	a = m.M
	b = m.StepsLeft
	Qy = m.ExcPending
	if Qy != 0 {
		goto a
	}
	A = el
	goto b
bU:
	L9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if L9 != 36 {
		A = p
		goto b
	}
	Ma = m.G0
	c = Ma - 320
	m.G0 = c
	m.StepsLeft = b - 1
	j = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Mb != 36 {
		kE = 0
		goto T
	}
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Mc != 49 {
		kE = 0
		goto T
	}
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Md == 36 {
		goto hP
	}
	t6 = 0
hQ:
	kE = t6
T:
	u = kE + l1
	n = p
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+u))))
	t8 = 0
	if base.B2i32(t7 == t8)|base.B2i32(t7 == 36)|base.B2i32(n == 8) == t8 {
		goto hS
	}
	w = c + 152
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(w)))
	t9 = (kF + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = t9
	Me = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Me + base.B2i32(uint32(t9) < uint32(kF)) + int32(uint32(j)>>29)
	kG = kF & 63
	if kG != 0 {
		goto hT
	}
	kH = l0
	dw = j
hU:
	if uint32(dw) < 64 {
		goto hV
	}
	m.StepsLeft = b - 1
	Mg = Fn3210(m, w, kH, dw&-64)
	a = m.M
	b = m.StepsLeft
	uc = Mg
	kI = dw & 63
hW:
	if kI == 0 {
		goto i
	}
	base.MemoryCopy(m, c+176, uc, kI)
i:
	eS = 8932150
	dx = 3
	kJ = *(*int32)(unsafe.Add(a, uint32(w)))
	ud = (kJ + dx) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = ud
	Mh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Mh + base.B2i32(uint32(ud) < uint32(kJ)) + 0
	kK = kJ & 63
	if kK != 0 {
		goto hX
	}
	kL = eS
	dz = dx
hY:
	if uint32(dz) < 64 {
		goto hZ
	}
	m.StepsLeft = b - 1
	Mj = Fn3210(m, w, kL, dz&-64)
	a = m.M
	b = m.StepsLeft
	ug = Mj
	kM = dz & 63
h0:
	if kM == 0 {
		goto U
	}
	base.MemoryCopy(m, c+176, ug, kM)
U:
	kN = *(*int32)(unsafe.Add(a, uint32(w)))
	uh = (kN + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = uh
	Mk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Mk + base.B2i32(uint32(uh) < uint32(kN)) + int32(uint32(n)>>29)
	kO = kN & 63
	if kO != 0 {
		goto h1
	}
	kP = u
	dB = n
h2:
	if uint32(dB) < 64 {
		goto h3
	}
	m.StepsLeft = b - 1
	Mm = Fn3210(m, w, kP, dB&-64)
	a = m.M
	b = m.StepsLeft
	uk = Mm
	kQ = dB & 63
h4:
	if kQ == 0 {
		goto j
	}
	base.MemoryCopy(m, c+176, uk, kQ)
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(c)))
	ul = (kR + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = ul
	Mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mn + base.B2i32(uint32(ul) < uint32(kR)) + int32(uint32(j)>>29)
	kS = kR & 63
	if kS != 0 {
		goto h5
	}
	kT = l0
	dD = j
h6:
	if uint32(dD) < 64 {
		goto h7
	}
	m.StepsLeft = b - 1
	Mp = Fn3210(m, c, kT, dD&-64)
	a = m.M
	b = m.StepsLeft
	uo = Mp
	kU = dD & 63
h8:
	if kU == 0 {
		goto k
	}
	base.MemoryCopy(m, c+24, uo, kU)
k:
	kV = *(*int32)(unsafe.Add(a, uint32(c)))
	up = (kV + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = up
	Mq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mq + base.B2i32(uint32(up) < uint32(kV)) + int32(uint32(n)>>29)
	kW = kV & 63
	if kW != 0 {
		goto h9
	}
	kX = u
	dF = n
ia:
	if uint32(dF) < 64 {
		goto ib
	}
	m.StepsLeft = b - 1
	Ms = Fn3210(m, c, kX, dF&-64)
	a = m.M
	b = m.StepsLeft
	us = Ms
	kY = dF & 63
ic:
	if kY == 0 {
		goto l
	}
	base.MemoryCopy(m, c+24, us, kY)
l:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)))
	ut = (kZ + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = ut
	Mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mt + base.B2i32(uint32(ut) < uint32(kZ)) + int32(uint32(j)>>29)
	k0 = kZ & 63
	if k0 != 0 {
		goto id
	}
	k1 = l0
	dH = j
ie:
	if uint32(dH) < 64 {
		goto ig
	}
	m.StepsLeft = b - 1
	Mv = Fn3210(m, c, k1, dH&-64)
	a = m.M
	b = m.StepsLeft
	uw = Mv
	k2 = dH & 63
ih:
	if k2 == 0 {
		goto m
	}
	base.MemoryCopy(m, c+24, uw, k2)
m:
	C = c + 304
	dI = c + 24
	ux = *(*int32)(unsafe.Add(a, uint32(c)))
	uy = 63
	k3 = ux & uy
	Mw = 128
	*(*uint8)(unsafe.Add(a, uint32(dI+k3))) = uint8(Mw)
	uz = k3 + 1
	eT = k3 ^ uy
	if 7 < uint32(eT) {
		goto ii
	}
	if eT != 0 {
		goto ij
	}
ik:
	uA = 64
	m.StepsLeft = b - 1
	Mx = Fn3210(m, c, dI, uA)
	a = m.M
	b = m.StepsLeft
	My = *(*int32)(unsafe.Add(a, uint32(c)))
	uB = 0
	uC = uA
	uD = My
il:
	uE = uC - 8
	if uE != 0 {
		goto im
	}
in:
	uF = uD << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = uF
	*(*int32)(unsafe.Add(a, uint32(c))) = uF
	Mz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Mz
	m.StepsLeft = b - 1
	MA = Fn3210(m, c, dI, 64)
	a = m.M
	b = m.StepsLeft
	MB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(MB)
	MC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eU = 8
	MD = int32(uint32(MC) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(MD)
	ME = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(ME)
	MF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(C)+3)) = uint8(MF)
	MG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(MG)
	MH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	MI = int32(uint32(MH) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+5)) = uint8(MI)
	MJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(C)+6)) = uint8(MJ)
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(MK)
	ML = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(ML)
	MM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	MN = int32(uint32(MM) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+9)) = uint8(MN)
	MO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(C)+10)) = uint8(MO)
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(C)+11)) = uint8(MP)
	MQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(MQ)
	MR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	MS = int32(uint32(MR) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+13)) = uint8(MS)
	MT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(C)+14)) = uint8(MT)
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(C)+15)) = uint8(MU)
	m.StepsLeft = b - 1
	Fn18570(m, c, 152)
	a = m.M
	b = m.StepsLeft
	dJ = j
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dJ {
		goto ip
	}
	base.MemoryFill(m, c+304, int32(0), int32(16))
	eW = j
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eW != 0 {
		goto ir
	}
	M1 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(M1)
	M2 = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, _consts[43])) = uint16(M2)
	eX = 13683587
	cd = n + 1
	if cd == 0 {
		goto is
	}
	dQ = cd - 1
	if (eX^u)&3 != 0 {
		goto it
	}
	eY = 0
	if base.B2i32(u&3 == eY)|base.B2i32(dQ == eY) == eY {
		goto iu
	}
	az = u
	bz = dQ
	dR = base.B2i32(dQ != eY)
	bA = eX
d:
	if dR == 0 {
		fc = az
		fd = bA
		goto n
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if base.B2i32(M3 == 0)|base.B2i32(uint32(bz) < 4) != 0 {
		e7 = az
		e8 = bA
		e9 = bz
		goto V
	}
	e5 = az
	e6 = bA
	lf = bz
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = *(*int32)(unsafe.Add(a, uint32(e5)))
	uZ = -2139062144
	if (16843008-lg|lg)&uZ != uZ {
		ce = e5
		cf = e6
		cg = lf
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = lg
	lh = 4
	u0 = e6 + lh
	u1 = e5 + lh
	li = lf - lh
	if 3 < uint32(li) {
		e5 = u1
		e6 = u0
		lf = li
		goto iv
	}
	e7 = u1
	e8 = u0
	e9 = li
V:
	if e9 == 0 {
		fc = e7
		fd = e8
		goto n
	}
	ce = e7
	cf = e8
	cg = e9
c:
	fa = ce
	fb = cf
	u2 = cg
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(u3)
	if u3 == 0 {
		fc = fa
		fd = fb
		goto n
	}
	lj = 1
	u4 = fb + lj
	u5 = fa + lj
	u6 = u2 - lj
	if u6 != 0 {
		fa = u5
		fb = u4
		u2 = u6
		goto iw
	}
	fc = u5
	fd = u4
n:
	M4 = 0
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(M4)
	u7 = fc
ix:
	m.StepsLeft = b - 1
	M5 = Fn18585(m, u7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	M6 = Fn18585(m, 13683584)
	a = m.M
	b = m.StepsLeft
	M7 = 36
	*(*uint16)(unsafe.Add(a, uint32(M6)+uint32(_consts[43]))) = uint16(M7)
	D = c + 304
	t = c + 152
	dS = c + 176
	u8 = *(*int32)(unsafe.Add(a, uint32(t)))
	u9 = 63
	lk = u8 & u9
	M8 = 128
	*(*uint8)(unsafe.Add(a, uint32(dS+lk))) = uint8(M8)
	va = lk + 1
	fe = lk ^ u9
	if 7 < uint32(fe) {
		goto iy
	}
	if fe != 0 {
		goto iz
	}
iA:
	vb = 64
	m.StepsLeft = b - 1
	M9 = Fn3210(m, t, dS, vb)
	a = m.M
	b = m.StepsLeft
	Na = *(*int32)(unsafe.Add(a, uint32(t)))
	vc = 0
	vd = vb
	ve = Na
iB:
	vf = vd - 8
	if vf != 0 {
		goto iC
	}
iD:
	vg = ve << 3
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = vg
	*(*int32)(unsafe.Add(a, uint32(t))) = vg
	Nb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = Nb
	m.StepsLeft = b - 1
	Nc = Fn3210(m, t, dS, 64)
	a = m.M
	b = m.StepsLeft
	Nd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(Nd)
	Ne = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ff = 8
	Nf = int32(uint32(Ne) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(Nf)
	Ng = int32(*(*uint16)(unsafe.Add(a, uint32(t)+10)))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(Ng)
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+11)))
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(Nh)
	Ni = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(Ni)
	Nj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Nk = int32(uint32(Nj) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+5)) = uint8(Nk)
	Nl = int32(*(*uint16)(unsafe.Add(a, uint32(t)+14)))
	*(*uint8)(unsafe.Add(a, uint32(D)+6)) = uint8(Nl)
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	*(*uint8)(unsafe.Add(a, uint32(D)+7)) = uint8(Nm)
	Nn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(Nn)
	No = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Np = int32(uint32(No) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+9)) = uint8(Np)
	Nq = int32(*(*uint16)(unsafe.Add(a, uint32(t)+18)))
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(Nq)
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+19)))
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(Nr)
	Ns = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(Ns)
	Nt = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Nu = int32(uint32(Nt) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+13)) = uint8(Nu)
	Nv = int32(*(*uint16)(unsafe.Add(a, uint32(t)+22)))
	*(*uint8)(unsafe.Add(a, uint32(D)+14)) = uint8(Nv)
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+23)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(Nw)
	m.StepsLeft = b - 1
	Fn18570(m, t, 152)
	a = m.M
	b = m.StepsLeft
	dT = 0
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dT != 1000 {
		goto iF
	}
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(c)+316)))
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+310)))
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	lK = n + 13683588
	lL = Og | (Oh<<8 | Oi<<16)
	lM = 4
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lM {
		goto iH
	}
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(c)+317)))
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(c)+311)))
	Om = int32(*(*uint8)(unsafe.Add(a, uint32(c)+305)))
	lN = n + 13683592
	lO = Ok | (Ol<<8 | Om<<16)
	lP = 4
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lP {
		goto iJ
	}
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+318)))
	Op = int32(*(*uint8)(unsafe.Add(a, uint32(c)+312)))
	Oq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+306)))
	lQ = n + 13683596
	lR = Oo | (Op<<8 | Oq<<16)
	lS = 4
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lS {
		goto iL
	}
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(c)+319)))
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(c)+313)))
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(c)+307)))
	lT = n + 13683600
	lU = Os | (Ot<<8 | Ou<<16)
	lV = 4
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lV {
		goto iN
	}
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(c)+309)))
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(c)+314)))
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+308)))
	lW = n + 13683604
	lX = Ow | (Ox<<8 | Oy<<16)
	lY = 4
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lY {
		goto iP
	}
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+315)))
	lZ = n + 13683608
	l2 = OA
	l3 = 2
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < l3 {
		goto iR
	}
	OC = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = uint8(OC)
	*(*int32)(unsafe.Add(a, _consts[45])) = n + 13683610
	base.MemoryFill(m, c+304, int32(0), int32(16))
	m.G0 = c + 320
	m.StepsLeft = b - 1
	d9 = Fn18585(m, 13683584)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ea = Fn5014(m, d9&-8+24)
	a = m.M
	b = m.StepsLeft
	OD = m.ExcPending
	if OD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ea))) = 94489280513
	vX = ea + 16
	if d9 != 0 {
		goto iS
	}
iT:
	OE = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+vX))) = uint8(OE)
	A = ea
	goto b
hP:
	t6 = 3
	goto hQ
hS:
	n = n + 1
	goto hR
hT:
	ua = c + 176
	ub = ua + kG
	dv = 64 - kG
	if uint32(j) < uint32(dv) {
		goto iU
	}
	if dv != 0 {
		goto iV
	}
iW:
	m.StepsLeft = b - 1
	Mf = Fn3210(m, w, ua, 64)
	a = m.M
	b = m.StepsLeft
	kH = l0 + dv
	dw = j - dv
	goto hU
iU:
	if j == 0 {
		goto i
	}
	base.MemoryCopy(m, ub, l0, j)
	goto i
iV:
	base.MemoryCopy(m, ub, l0, dv)
	goto iW
hV:
	uc = kH
	kI = dw
	goto hW
hX:
	ue = c + 176
	uf = ue + kK
	dy = 64 - kK
	if uint32(dx) < uint32(dy) {
		goto iX
	}
	if dy != 0 {
		goto iY
	}
iZ:
	m.StepsLeft = b - 1
	Mi = Fn3210(m, w, ue, 64)
	a = m.M
	b = m.StepsLeft
	kL = eS + dy
	dz = dx - dy
	goto hY
iX:
	base.MemoryCopy(m, uf, eS, dx)
	goto U
iY:
	base.MemoryCopy(m, uf, eS, dy)
	goto iZ
hZ:
	ug = kL
	kM = dz
	goto h0
h1:
	ui = c + 176
	uj = ui + kO
	dA = 64 - kO
	if uint32(n) < uint32(dA) {
		goto i0
	}
	if dA != 0 {
		goto i1
	}
i2:
	m.StepsLeft = b - 1
	Ml = Fn3210(m, w, ui, 64)
	a = m.M
	b = m.StepsLeft
	kP = u + dA
	dB = n - dA
	goto h2
i0:
	if n == 0 {
		goto j
	}
	base.MemoryCopy(m, uj, u, n)
	goto j
i1:
	base.MemoryCopy(m, uj, u, dA)
	goto i2
h3:
	uk = kP
	kQ = dB
	goto h4
h5:
	um = c + 24
	un = um + kS
	dC = 64 - kS
	if uint32(j) < uint32(dC) {
		goto i3
	}
	if dC != 0 {
		goto i4
	}
i5:
	m.StepsLeft = b - 1
	Mo = Fn3210(m, c, um, 64)
	a = m.M
	b = m.StepsLeft
	kT = l0 + dC
	dD = j - dC
	goto h6
i3:
	if j == 0 {
		goto k
	}
	base.MemoryCopy(m, un, l0, j)
	goto k
i4:
	base.MemoryCopy(m, un, l0, dC)
	goto i5
h7:
	uo = kT
	kU = dD
	goto h8
h9:
	uq = c + 24
	ur = uq + kW
	dE = 64 - kW
	if uint32(n) < uint32(dE) {
		goto i6
	}
	if dE != 0 {
		goto i7
	}
i8:
	m.StepsLeft = b - 1
	Mr = Fn3210(m, c, uq, 64)
	a = m.M
	b = m.StepsLeft
	kX = u + dE
	dF = n - dE
	goto ia
i6:
	if n == 0 {
		goto l
	}
	base.MemoryCopy(m, ur, u, n)
	goto l
i7:
	base.MemoryCopy(m, ur, u, dE)
	goto i8
ib:
	us = kX
	kY = dF
	goto ic
id:
	uu = c + 24
	uv = uu + k0
	dG = 64 - k0
	if uint32(j) < uint32(dG) {
		goto i9
	}
	if dG != 0 {
		goto ja
	}
jb:
	m.StepsLeft = b - 1
	Mu = Fn3210(m, c, uu, 64)
	a = m.M
	b = m.StepsLeft
	k1 = l0 + dG
	dH = j - dG
	goto ie
i9:
	if j == 0 {
		goto m
	}
	base.MemoryCopy(m, uv, l0, j)
	goto m
ja:
	base.MemoryCopy(m, uv, l0, dG)
	goto jb
ig:
	uw = k1
	k2 = dH
	goto ih
ii:
	uB = uz
	uC = eT
	uD = ux
	goto il
ij:
	base.MemoryFill(m, uz+dI, int32(0), eT)
	goto ik
im:
	base.MemoryFill(m, uB+dI, int32(0), uE)
	goto in
ip:
	cb = c + 152
	eV = c + 304
	uG = 16
	if uint32(uG) <= uint32(dJ) {
		goto jc
	}
	ay = dJ
jd:
	k4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	uH = (k4 + ay) & 536870911
	*(*int32)(unsafe.Add(a, uint32(cb))) = uH
	MV = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = MV + base.B2i32(uint32(uH) < uint32(k4)) + int32(uint32(ay)>>29)
	k5 = k4 & 63
	if k5 != 0 {
		goto je
	}
	k6 = eV
	dL = ay
jf:
	if uint32(dL) < 64 {
		goto jg
	}
	m.StepsLeft = b - 1
	MX = Fn3210(m, cb, k6, dL&-64)
	a = m.M
	b = m.StepsLeft
	uK = MX
	k7 = dL & 63
jh:
	if k7 == 0 {
		goto o
	}
	base.MemoryCopy(m, c+176, uK, k7)
o:
	dJ = dJ - 16
	goto io
jc:
	ay = uG
	goto jd
je:
	uI = c + 176
	uJ = uI + k5
	dK = 64 - k5
	if uint32(ay) < uint32(dK) {
		goto ji
	}
	if dK != 0 {
		goto jj
	}
jk:
	m.StepsLeft = b - 1
	MW = Fn3210(m, cb, uI, 64)
	a = m.M
	b = m.StepsLeft
	k6 = eV + dK
	dL = ay - dK
	goto jf
ji:
	if ay == 0 {
		goto o
	}
	base.MemoryCopy(m, uJ, eV, ay)
	goto o
jj:
	base.MemoryCopy(m, uJ, eV, dK)
	goto jk
jg:
	uK = k6
	k7 = dL
	goto jh
ir:
	cc = c + 152
	if eW&1 != 0 {
		goto jl
	}
	dM = l0
jm:
	dN = 1
	k8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	uL = (k8 + dN) & 536870911
	*(*int32)(unsafe.Add(a, uint32(cc))) = uL
	MY = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = MY + base.B2i32(uint32(uL) < uint32(k8)) + 0
	k9 = k8 & 63
	if k9 != 0 {
		goto jn
	}
	la = dM
	dP = dN
jo:
	if uint32(dP) < 64 {
		goto jp
	}
	m.StepsLeft = b - 1
	M0 = Fn3210(m, cc, la, dP&-64)
	a = m.M
	b = m.StepsLeft
	uO = M0
	lb = dP & 63
jq:
	if lb == 0 {
		goto W
	}
	base.MemoryCopy(m, c+176, uO, lb)
W:
	eW = int32(uint32(eW) >> 1)
	goto iq
jl:
	dM = c + 304
	goto jm
jn:
	uM = c + 176
	uN = uM + k9
	dO = 64 - k9
	if uint32(dN) < uint32(dO) {
		goto jr
	}
	if dO != 0 {
		goto js
	}
jt:
	m.StepsLeft = b - 1
	MZ = Fn3210(m, cc, uM, 64)
	a = m.M
	b = m.StepsLeft
	la = dM + dO
	dP = dN - dO
	goto jo
jr:
	base.MemoryCopy(m, uN, dM, dN)
	goto W
js:
	base.MemoryCopy(m, uN, dM, dO)
	goto jt
jp:
	uO = la
	lb = dP
	goto jq
is:
	u7 = u
	goto ix
it:
	e7 = u
	e8 = eX
	e9 = dQ
	goto V
iu:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(uP)
	if uP == 0 {
		goto ju
	}
	eZ = cd - 2
	lc = 0
	uQ = 13683588
	e0 = u + 1
	if base.B2i32(e0&3 == lc)|base.B2i32(eZ == lc) != 0 {
		az = e0
		bz = eZ
		dR = base.B2i32(eZ != lc)
		bA = uQ
		goto d
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(uR)
	if uR == 0 {
		ce = e0
		cf = uQ
		cg = eZ
		goto c
	}
	uS = 3
	e1 = cd - uS
	ld = 0
	uT = 13683589
	e2 = u + 2
	if base.B2i32(e2&uS == ld)|base.B2i32(e1 == ld) != 0 {
		az = e2
		bz = e1
		dR = base.B2i32(e1 != ld)
		bA = uT
		goto d
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(uU)
	if uU == 0 {
		ce = e2
		cf = uT
		cg = e1
		goto c
	}
	e3 = cd - 4
	le = 0
	uV = 3
	uW = 13683590
	e4 = u + uV
	if base.B2i32(e4&uV == le)|base.B2i32(e3 == le) != 0 {
		az = e4
		bz = e3
		dR = base.B2i32(e3 != le)
		bA = uW
		goto d
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(uX)
	if uX == 0 {
		ce = e4
		cf = uW
		cg = e3
		goto c
	}
	uY = cd - 5
	az = u + 4
	bz = uY
	dR = base.B2i32(uY != 0)
	bA = 13683591
	goto d
ju:
	ce = u
	cf = eX
	cg = dQ
	goto c
iy:
	vc = va
	vd = fe
	ve = u8
	goto iB
iz:
	base.MemoryFill(m, va+dS, int32(0), fe)
	goto iA
iC:
	base.MemoryFill(m, vc+dS, int32(0), vf)
	goto iD
iF:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	vh = dT & 1
	if vh != 0 {
		goto jv
	}
	fg = c + 304
	dW = 16
	lp = *(*int32)(unsafe.Add(a, uint32(c)))
	vm = (lp + dW) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vm
	NA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NA + base.B2i32(uint32(vm) < uint32(lp)) + 0
	lq = lp & 63
	if lq != 0 {
		goto jw
	}
	lr = fg
	dY = dW
jx:
	if uint32(dY) < 64 {
		goto jy
	}
	m.StepsLeft = b - 1
	NC = Fn3210(m, c, lr, dY&-64)
	a = m.M
	b = m.StepsLeft
	vp = NC
	ls = dY & 63
jz:
	if ls == 0 {
		goto p
	}
	base.MemoryCopy(m, c+24, vp, ls)
p:
	vq = dT & 65535
	ND = base.I32_rem_u_s(vq, int32(3))
	if ND != 0 {
		goto jA
	}
jB:
	NH = base.I32_rem_u_s(vq, int32(7))
	if NH != 0 {
		goto jC
	}
jD:
	if vh != 0 {
		goto jE
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c)))
	vD = (lF + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vD
	NO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NO + base.B2i32(uint32(vD) < uint32(lF)) + int32(uint32(j)>>29)
	lG = lF & 63
	if lG != 0 {
		goto jF
	}
	lH = l0
	d7 = j
jG:
	if uint32(d7) < 64 {
		goto jH
	}
	m.StepsLeft = b - 1
	NQ = Fn3210(m, c, lH, d7&-64)
	a = m.M
	b = m.StepsLeft
	vG = NQ
	lI = d7 & 63
jI:
	if lI == 0 {
		goto e
	}
	base.MemoryCopy(m, c+24, vG, lI)
e:
	vH = 1
	E = c + 304
	d8 = c + 24
	vI = *(*int32)(unsafe.Add(a, uint32(c)))
	vJ = 63
	lJ = vI & vJ
	NR = 128
	*(*uint8)(unsafe.Add(a, uint32(d8+lJ))) = uint8(NR)
	vK = lJ + vH
	fi = lJ ^ vJ
	if 7 < uint32(fi) {
		goto jJ
	}
	if fi != 0 {
		goto jK
	}
jL:
	vL = 64
	m.StepsLeft = b - 1
	NS = Fn3210(m, c, d8, vL)
	a = m.M
	b = m.StepsLeft
	NT = *(*int32)(unsafe.Add(a, uint32(c)))
	vM = 0
	vN = vL
	vO = NT
jM:
	vP = vN - 8
	if vP != 0 {
		goto jN
	}
jO:
	vQ = vO << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = vQ
	*(*int32)(unsafe.Add(a, uint32(c))) = vQ
	NU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = NU
	m.StepsLeft = b - 1
	NV = Fn3210(m, c, d8, 64)
	a = m.M
	b = m.StepsLeft
	NW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(NW)
	NX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fj = 8
	NY = int32(uint32(NX) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(NY)
	NZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(NZ)
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(E)+3)) = uint8(N0)
	N1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(N1)
	N2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N3 = int32(uint32(N2) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+5)) = uint8(N3)
	N4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(E)+6)) = uint8(N4)
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(E)+7)) = uint8(N5)
	N6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(N6)
	N7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N8 = int32(uint32(N7) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+9)) = uint8(N8)
	N9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(N9)
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(E)+11)) = uint8(Oa)
	Ob = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(Ob)
	Oc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Od = int32(uint32(Oc) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+13)) = uint8(Od)
	Oe = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(E)+14)) = uint8(Oe)
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(Of)
	m.StepsLeft = b - 1
	Fn18570(m, c, 152)
	a = m.M
	b = m.StepsLeft
	dT = dT + vH
	goto iE
jv:
	ll = *(*int32)(unsafe.Add(a, uint32(c)))
	vi = (ll + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vi
	Nx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Nx + base.B2i32(uint32(vi) < uint32(ll)) + int32(uint32(j)>>29)
	lm = ll & 63
	if lm != 0 {
		goto jP
	}
	ln = l0
	dV = j
jQ:
	if uint32(dV) < 64 {
		goto jR
	}
	m.StepsLeft = b - 1
	Nz = Fn3210(m, c, ln, dV&-64)
	a = m.M
	b = m.StepsLeft
	vl = Nz
	lo = dV & 63
jS:
	if lo == 0 {
		goto q
	}
	base.MemoryCopy(m, c+24, vl, lo)
q:
	goto p
jP:
	vj = c + 24
	vk = vj + lm
	dU = 64 - lm
	if uint32(j) < uint32(dU) {
		goto jT
	}
	if dU != 0 {
		goto jU
	}
jV:
	m.StepsLeft = b - 1
	Ny = Fn3210(m, c, vj, 64)
	a = m.M
	b = m.StepsLeft
	ln = l0 + dU
	dV = j - dU
	goto jQ
jT:
	if j == 0 {
		goto q
	}
	base.MemoryCopy(m, vk, l0, j)
	goto q
jU:
	base.MemoryCopy(m, vk, l0, dU)
	goto jV
jR:
	vl = ln
	lo = dV
	goto jS
jw:
	vn = c + 24
	vo = vn + lq
	dX = 64 - lq
	if uint32(dW) < uint32(dX) {
		goto jW
	}
	if dX != 0 {
		goto jX
	}
jY:
	m.StepsLeft = b - 1
	NB = Fn3210(m, c, vn, 64)
	a = m.M
	b = m.StepsLeft
	lr = fg + dX
	dY = dW - dX
	goto jx
jW:
	base.MemoryCopy(m, vo, fg, dW)
	goto p
jX:
	base.MemoryCopy(m, vo, fg, dX)
	goto jY
jy:
	vp = lr
	ls = dY
	goto jz
jA:
	lt = *(*int32)(unsafe.Add(a, uint32(c)))
	vr = (lt + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vr
	NE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NE + base.B2i32(uint32(vr) < uint32(lt)) + int32(uint32(n)>>29)
	lu = lt & 63
	if lu != 0 {
		goto jZ
	}
	lv = u
	d0 = n
j0:
	if uint32(d0) < 64 {
		goto j1
	}
	m.StepsLeft = b - 1
	NG = Fn3210(m, c, lv, d0&-64)
	a = m.M
	b = m.StepsLeft
	vu = NG
	lw = d0 & 63
j2:
	if lw == 0 {
		goto r
	}
	base.MemoryCopy(m, c+24, vu, lw)
r:
	goto jB
jZ:
	vs = c + 24
	vt = vs + lu
	dZ = 64 - lu
	if uint32(n) < uint32(dZ) {
		goto j3
	}
	if dZ != 0 {
		goto j4
	}
j5:
	m.StepsLeft = b - 1
	NF = Fn3210(m, c, vs, 64)
	a = m.M
	b = m.StepsLeft
	lv = u + dZ
	d0 = n - dZ
	goto j0
j3:
	if n == 0 {
		goto r
	}
	base.MemoryCopy(m, vt, u, n)
	goto r
j4:
	base.MemoryCopy(m, vt, u, dZ)
	goto j5
j1:
	vu = lv
	lw = d0
	goto j2
jC:
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	vv = (lx + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vv
	NI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NI + base.B2i32(uint32(vv) < uint32(lx)) + int32(uint32(j)>>29)
	ly = lx & 63
	if ly != 0 {
		goto j6
	}
	lz = l0
	d2 = j
j7:
	if uint32(d2) < 64 {
		goto j8
	}
	m.StepsLeft = b - 1
	NK = Fn3210(m, c, lz, d2&-64)
	a = m.M
	b = m.StepsLeft
	vy = NK
	lA = d2 & 63
j9:
	if lA == 0 {
		goto s
	}
	base.MemoryCopy(m, c+24, vy, lA)
s:
	goto jD
j6:
	vw = c + 24
	vx = vw + ly
	d1 = 64 - ly
	if uint32(j) < uint32(d1) {
		goto ka
	}
	if d1 != 0 {
		goto kb
	}
kc:
	m.StepsLeft = b - 1
	NJ = Fn3210(m, c, vw, 64)
	a = m.M
	b = m.StepsLeft
	lz = l0 + d1
	d2 = j - d1
	goto j7
ka:
	if j == 0 {
		goto s
	}
	base.MemoryCopy(m, vx, l0, j)
	goto s
kb:
	base.MemoryCopy(m, vx, l0, d1)
	goto kc
j8:
	vy = lz
	lA = d2
	goto j9
jE:
	fh = c + 304
	d3 = 16
	lB = *(*int32)(unsafe.Add(a, uint32(c)))
	vz = (lB + d3) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vz
	NL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NL + base.B2i32(uint32(vz) < uint32(lB)) + 0
	lC = lB & 63
	if lC != 0 {
		goto kd
	}
	lD = fh
	d5 = d3
ke:
	if uint32(d5) < 64 {
		goto kf
	}
	m.StepsLeft = b - 1
	NN = Fn3210(m, c, lD, d5&-64)
	a = m.M
	b = m.StepsLeft
	vC = NN
	lE = d5 & 63
kg:
	if lE == 0 {
		goto X
	}
	base.MemoryCopy(m, c+24, vC, lE)
X:
	goto e
kd:
	vA = c + 24
	vB = vA + lC
	d4 = 64 - lC
	if uint32(d3) < uint32(d4) {
		goto kh
	}
	if d4 != 0 {
		goto ki
	}
kj:
	m.StepsLeft = b - 1
	NM = Fn3210(m, c, vA, 64)
	a = m.M
	b = m.StepsLeft
	lD = fh + d4
	d5 = d3 - d4
	goto ke
kh:
	base.MemoryCopy(m, vB, fh, d3)
	goto X
ki:
	base.MemoryCopy(m, vB, fh, d4)
	goto kj
kf:
	vC = lD
	lE = d5
	goto kg
jF:
	vE = c + 24
	vF = vE + lG
	d6 = 64 - lG
	if uint32(j) < uint32(d6) {
		goto kk
	}
	if d6 != 0 {
		goto kl
	}
km:
	m.StepsLeft = b - 1
	NP = Fn3210(m, c, vE, 64)
	a = m.M
	b = m.StepsLeft
	lH = l0 + d6
	d7 = j - d6
	goto jG
kk:
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, vF, l0, j)
	goto e
kl:
	base.MemoryCopy(m, vF, l0, d6)
	goto km
jH:
	vG = lH
	lI = d7
	goto jI
jJ:
	vM = vK
	vN = fi
	vO = vI
	goto jM
jK:
	base.MemoryFill(m, vK+d8, int32(0), fi)
	goto jL
jN:
	base.MemoryFill(m, vM+d8, int32(0), vP)
	goto jO
iH:
	Oj = int32(*(*uint8)(unsafe.Add(a, uint32(lL&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lK))) = uint8(Oj)
	vR = 1
	lK = lK + vR
	lL = int32(uint32(lL) >> 6)
	lM = lM - vR
	goto iG
iJ:
	On = int32(*(*uint8)(unsafe.Add(a, uint32(lO&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(On)
	vS = 1
	lN = lN + vS
	lO = int32(uint32(lO) >> 6)
	lP = lP - vS
	goto iI
iL:
	Or = int32(*(*uint8)(unsafe.Add(a, uint32(lR&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lQ))) = uint8(Or)
	vT = 1
	lQ = lQ + vT
	lR = int32(uint32(lR) >> 6)
	lS = lS - vT
	goto iK
iN:
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(lU&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lT))) = uint8(Ov)
	vU = 1
	lT = lT + vU
	lU = int32(uint32(lU) >> 6)
	lV = lV - vU
	goto iM
iP:
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(lX&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lW))) = uint8(Oz)
	vV = 1
	lW = lW + vV
	lX = int32(uint32(lX) >> 6)
	lY = lY - vV
	goto iO
iR:
	OB = int32(*(*uint8)(unsafe.Add(a, uint32(l2&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(OB)
	vW = 1
	lZ = lZ + vW
	l2 = int32(uint32(l2) >> 6)
	l3 = l3 - vW
	goto iQ
a:
	m.StepsLeft = b
	return 0
iS:
	base.MemoryCopy(m, vX, int32(13683584), d9)
	goto iT
kn:
	oZ = 0
	goto S
eR:
	l4 = 36 - vZ
	goto L
eS:
	l4 = 54 - v0
	goto L
eT:
	v1 = 0
	goto eU
eV:
	wa = v2
	wb = 0
	goto eY
eZ:
	l9 = vY
	at = eb
	wh = 0
	goto e2
e0:
	if uint32(wc-1000000000) < 3294968296 {
		goto kn
	}
	wf = wc
	wg = wd + 1
	goto e1
ko:
	kA = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = kA
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = kA
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = kA
	*(*int64)(unsafe.Add(a, uint32(aB))) = kA
	mb = 8932189
	mc = ma
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wi = aB + int32(uint32(mc)>>3)&28
	OP = *(*int32)(unsafe.Add(a, uint32(wi)))
	wj = 1
	*(*int32)(unsafe.Add(a, uint32(wi))) = int32(int64(OP) | int64(wj<<(uint(mc)%32)))
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	if wk != 0 {
		mb = mb + wj
		mc = wk
		goto kp
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if wl == 0 {
		fl = at
		goto h
	}
	md = at
	me = wl
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(aB+int32(uint32(me)>>3)&28)))
	if int32(uint32(OQ)>>(uint(me)%32))&1 != 0 {
		fl = md
		goto h
	}
	mf = md + 1
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	if wm != 0 {
		md = mf
		me = wm
		goto kq
	}
	fl = mf
	goto h
e3:
	ON = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ON != 0 {
		goto ko
	}
	goto e4
e5:
	wo = h + 8
	wp = base.B2i32(uint32(wo) < 32769)
	if wp == 0 {
		goto kr
	}
	mg = d - (h+23)&-16
	m.G0 = mg
	wq = mg
	mh = mg
ks:
	mi = mh&-8 + 8
	if h != 0 {
		goto kt
	}
ku:
	F = mi
	mj = wq
	mk = mi
	ml = mh
	wr = wp
	goto e6
kr:
	m.StepsLeft = b - 1
	OR = Fn5014(m, wo)
	a = m.M
	b = m.StepsLeft
	OS = m.ExcPending
	if OS != 0 {
		goto a
	}
	wq = d
	mh = OR
	goto ks
kt:
	base.MemoryCopy(m, mi, l0, h)
	goto ku
e7:
	q = wn
	goto e8
e9:
	K = at
	mm = mj
	mn = 0
	mo = p
	goto fc
fa:
	base.MemoryCopy(m, fn, at, q)
	goto fb
fd:
	fo = d + 448
	mp = base.I32_wrap_i64(to)
	wt = 256 - mp
	if uint32(wt) < uint32(h) {
		goto kv
	}
	bB = h
kw:
	if bB != 0 {
		goto kx
	}
ky:
	tp = to + base.I64_extend_i32_u(bB)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = tp
	if uint64(tp) < 129 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn2060(m, fo, base.I32_wrap_i64(tp)&-128, x)
	a = m.M
	b = m.StepsLeft
	VU = *(*int64)(unsafe.Add(a, uint32(x)+80))
	Js = VU & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = Js
	wu = base.I32_wrap_i64(Js)
	if wu == 0 {
		goto Y
	}
	base.MemoryCopy(m, fo, fo+(bB+mp)&-128, wu)
Y:
	ch = F + bB
	aC = h - bB
	goto fe
kv:
	bB = wt
	goto kw
kx:
	base.MemoryCopy(m, fo+mp, F, bB)
	goto ky
M:
	ms = d + 448
	wz = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fr != 0 {
		goto kz
	}
kA:
	mt = fr + wz
	if uint32(mt) < 128 {
		mu = mt
		goto Z
	}
	wA = 128
	m.StepsLeft = b - 1
	Fn2060(m, ms, wA, x)
	a = m.M
	b = m.StepsLeft
	fs = mt - wA
	if fs == 0 {
		mu = fs
		goto Z
	}
	base.MemoryCopy(m, ms, d+576, fs)
	mu = fs
Z:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(mu)
	goto fh
kB:
	wy = fp
	fr = aC - (aC-1)&-128
	goto M
ff:
	if ch&7 == 0 {
		ww = aC & -128
		m.StepsLeft = b - 1
		Fn2060(m, ch, ww, x)
		a = m.M
		b = m.StepsLeft
		wx = ch + ww
		mr = aC & 127
		goto fg
	}
	wv = d + 448
	fp = ch
	mq = aC
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mq) < 129 {
		goto kB
	}
	fq = 128
	base.MemoryCopy(m, wv, fp, fq)
	m.StepsLeft = b - 1
	Fn2060(m, wv, fq, x)
	a = m.M
	b = m.StepsLeft
	fp = fp + fq
	mq = mq - fq
	goto kC
kz:
	base.MemoryCopy(m, ms+wz, wy, fr)
	goto kA
fi:
	ft = d + 448
	mv = base.I32_wrap_i64(tq)
	wB = 256 - mv
	if uint32(wB) < uint32(q) {
		goto kD
	}
	bC = q
kE:
	if bC != 0 {
		goto kF
	}
kG:
	tr = tq + base.I64_extend_i32_u(bC)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = tr
	if uint64(tr) < 129 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn2060(m, ft, base.I32_wrap_i64(tr)&-128, x)
	a = m.M
	b = m.StepsLeft
	VV = *(*int64)(unsafe.Add(a, uint32(x)+80))
	Jt = VV & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = Jt
	wC = base.I32_wrap_i64(Jt)
	if wC == 0 {
		goto aa
	}
	base.MemoryCopy(m, ft, ft+(bC+mv)&-128, wC)
aa:
	ci = K + bC
	aD = q - bC
	goto fj
kD:
	bC = wB
	goto kE
kF:
	base.MemoryCopy(m, ft+mv, K, bC)
	goto kG
N:
	my = d + 448
	wH = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fw != 0 {
		goto kH
	}
kI:
	mz = fw + wH
	if uint32(mz) < 128 {
		mA = mz
		goto ab
	}
	wI = 128
	m.StepsLeft = b - 1
	Fn2060(m, my, wI, x)
	a = m.M
	b = m.StepsLeft
	fx = mz - wI
	if fx == 0 {
		mA = fx
		goto ab
	}
	base.MemoryCopy(m, my, d+576, fx)
	mA = fx
ab:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(mA)
	goto fm
kJ:
	wG = fu
	fw = aD - (aD-1)&-128
	goto N
fk:
	if ci&7 == 0 {
		wE = aD & -128
		m.StepsLeft = b - 1
		Fn2060(m, ci, wE, x)
		a = m.M
		b = m.StepsLeft
		wF = ci + wE
		mx = aD & 127
		goto fl
	}
	wD = d + 448
	fu = ci
	mw = aD
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mw) < 129 {
		goto kJ
	}
	fv = 128
	base.MemoryCopy(m, wD, fu, fv)
	m.StepsLeft = b - 1
	Fn2060(m, wD, fv, x)
	a = m.M
	b = m.StepsLeft
	fu = fu + fv
	mw = mw - fv
	goto kK
kH:
	base.MemoryCopy(m, my+wH, wG, fw)
	goto kI
fn:
	fy = d + 104
	mB = base.I32_wrap_i64(ts)
	wJ = 256 - mB
	if uint32(wJ) < uint32(h) {
		goto kL
	}
	bD = h
kM:
	if bD != 0 {
		goto kN
	}
kO:
	tt = ts + base.I64_extend_i32_u(bD)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = tt
	if uint64(tt) < 129 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn2060(m, fy, base.I32_wrap_i64(tt)&-128, k)
	a = m.M
	b = m.StepsLeft
	VW = *(*int64)(unsafe.Add(a, uint32(k)+80))
	Ju = VW & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = Ju
	wK = base.I32_wrap_i64(Ju)
	if wK == 0 {
		goto ac
	}
	base.MemoryCopy(m, fy, fy+(bD+mB)&-128, wK)
ac:
	cj = F + bD
	aE = h - bD
	goto fo
kL:
	bD = wJ
	goto kM
kN:
	base.MemoryCopy(m, fy+mB, F, bD)
	goto kO
O:
	mE = d + 104
	wP = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fB != 0 {
		goto kP
	}
kQ:
	mF = fB + wP
	if uint32(mF) < 128 {
		mG = mF
		goto ad
	}
	wQ = 128
	m.StepsLeft = b - 1
	Fn2060(m, mE, wQ, k)
	a = m.M
	b = m.StepsLeft
	fC = mF - wQ
	if fC == 0 {
		mG = fC
		goto ad
	}
	base.MemoryCopy(m, mE, d+232, fC)
	mG = fC
ad:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(mG)
	goto fr
kR:
	wO = fz
	fB = aE - (aE-1)&-128
	goto O
fp:
	if cj&7 == 0 {
		wM = aE & -128
		m.StepsLeft = b - 1
		Fn2060(m, cj, wM, k)
		a = m.M
		b = m.StepsLeft
		wN = cj + wM
		mD = aE & 127
		goto fq
	}
	wL = d + 104
	fz = cj
	mC = aE
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mC) < 129 {
		goto kR
	}
	fA = 128
	base.MemoryCopy(m, wL, fz, fA)
	m.StepsLeft = b - 1
	Fn2060(m, wL, fA, k)
	a = m.M
	b = m.StepsLeft
	fz = fz + fA
	mC = mC - fA
	goto kS
kP:
	base.MemoryCopy(m, mE+wP, wO, fB)
	goto kQ
fs:
	fD = d + 104
	mH = base.I32_wrap_i64(tu)
	wR = 256 - mH
	if uint32(wR) < uint32(q) {
		goto kT
	}
	bE = q
kU:
	if bE != 0 {
		goto kV
	}
kW:
	tv = tu + base.I64_extend_i32_u(bE)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = tv
	if uint64(tv) < 129 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn2060(m, fD, base.I32_wrap_i64(tv)&-128, k)
	a = m.M
	b = m.StepsLeft
	VX = *(*int64)(unsafe.Add(a, uint32(k)+80))
	Jv = VX & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = Jv
	wS = base.I32_wrap_i64(Jv)
	if wS == 0 {
		goto ae
	}
	base.MemoryCopy(m, fD, fD+(bE+mH)&-128, wS)
ae:
	ck = K + bE
	aF = q - bE
	goto ft
kT:
	bE = wR
	goto kU
kV:
	base.MemoryCopy(m, fD+mH, K, bE)
	goto kW
P:
	mK = d + 104
	wX = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fG != 0 {
		goto kX
	}
kY:
	mL = fG + wX
	if uint32(mL) < 128 {
		mM = mL
		goto af
	}
	wY = 128
	m.StepsLeft = b - 1
	Fn2060(m, mK, wY, k)
	a = m.M
	b = m.StepsLeft
	fH = mL - wY
	if fH == 0 {
		mM = fH
		goto af
	}
	base.MemoryCopy(m, mK, d+232, fH)
	mM = fH
af:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(mM)
	goto fw
kZ:
	wW = fE
	fG = aF - (aF-1)&-128
	goto P
fu:
	if ck&7 == 0 {
		wU = aF & -128
		m.StepsLeft = b - 1
		Fn2060(m, ck, wU, k)
		a = m.M
		b = m.StepsLeft
		wV = ck + wU
		mJ = aF & 127
		goto fv
	}
	wT = d + 104
	fE = ck
	mI = aF
k0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mI) < 129 {
		goto kZ
	}
	fF = 128
	base.MemoryCopy(m, wT, fE, fF)
	m.StepsLeft = b - 1
	Fn2060(m, wT, fF, k)
	a = m.M
	b = m.StepsLeft
	fE = fE + fF
	mI = mI - fF
	goto k0
kX:
	base.MemoryCopy(m, mK+wX, wW, fG)
	goto kY
fx:
	fI = d + 104
	mN = base.I32_wrap_i64(tw)
	wZ = 256 - mN
	if uint32(wZ) < uint32(h) {
		goto k1
	}
	bF = h
k2:
	if bF != 0 {
		goto k3
	}
k4:
	tx = tw + base.I64_extend_i32_u(bF)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = tx
	if uint64(tx) < 129 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn2060(m, fI, base.I32_wrap_i64(tx)&-128, k)
	a = m.M
	b = m.StepsLeft
	VY = *(*int64)(unsafe.Add(a, uint32(k)+80))
	Jw = VY & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = Jw
	w0 = base.I32_wrap_i64(Jw)
	if w0 == 0 {
		goto ag
	}
	base.MemoryCopy(m, fI, fI+(bF+mN)&-128, w0)
ag:
	cl = F + bF
	aG = h - bF
	goto fy
k1:
	bF = wZ
	goto k2
k3:
	base.MemoryCopy(m, fI+mN, F, bF)
	goto k4
Q:
	mQ = d + 104
	w5 = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fL != 0 {
		goto k5
	}
k6:
	mR = fL + w5
	if uint32(mR) < 128 {
		mS = mR
		goto ah
	}
	w6 = 128
	m.StepsLeft = b - 1
	Fn2060(m, mQ, w6, k)
	a = m.M
	b = m.StepsLeft
	fM = mR - w6
	if fM == 0 {
		mS = fM
		goto ah
	}
	base.MemoryCopy(m, mQ, d+232, fM)
	mS = fM
ah:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(mS)
	goto fB
k7:
	w4 = fJ
	fL = aG - (aG-1)&-128
	goto Q
fz:
	if cl&7 == 0 {
		w2 = aG & -128
		m.StepsLeft = b - 1
		Fn2060(m, cl, w2, k)
		a = m.M
		b = m.StepsLeft
		w3 = cl + w2
		mP = aG & 127
		goto fA
	}
	w1 = d + 104
	fJ = cl
	mO = aG
k8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mO) < 129 {
		goto k7
	}
	fK = 128
	base.MemoryCopy(m, w1, fJ, fK)
	m.StepsLeft = b - 1
	Fn2060(m, w1, fK, k)
	a = m.M
	b = m.StepsLeft
	fJ = fJ + fK
	mO = mO - fK
	goto k8
k5:
	base.MemoryCopy(m, mQ+w5, w4, fL)
	goto k6
fC:
	Jz = Jy + 1
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = Jz
	bn = Jz
	goto fD
fE:
	fN = 240
	goto fF
fG:
	base.MemoryCopy(m, mT+w7, int32(9624288), w8)
	goto fH
fJ:
	bo = *(*int64)(unsafe.Add(a, uint32(k+ec)))
	JO = 56
	JP = 65280
	JQ = 40
	JR = 16711680
	JS = 24
	JT = 4278190080
	JU = 8
	*(*int64)(unsafe.Add(a, uint32(f+ec))) = bo<<(uint(JO)%64) | bo&JP<<(uint(JQ)%64) | (bo&JR<<(uint(JS)%64) | bo&JT<<(uint(JU)%64)) | (int64(uint64(bo)>>(uint(JU)%64))&JT | int64(uint64(bo)>>(uint(JS)%64))&JR | (int64(uint64(bo)>>(uint(JQ)%64))&JP | int64(uint64(bo)>>(uint(JO)%64))))
	ec = ec + 8
	goto fI
fL:
	fO = 64
	V = d + 360
	tz = *(*int64)(unsafe.Add(a, uint32(V)+80))
	if base.B2i32(tz == 0) == 0 {
		goto k9
	}
	co = f
	aH = fO
la:
	if 128 <= uint32(aH) {
		goto lb
	}
	xe = co
	mW = aH
lc:
	if mW != 0 {
		xf = xe
		fS = mW
		goto ai
	}
ld:
	bG = bG + -64
	goto fK
k9:
	fP = d + 448
	mU = base.I32_wrap_i64(tz)
	xa = 256 - mU
	if uint32(xa) < uint32(fO) {
		goto le
	}
	bH = fO
lf:
	if bH != 0 {
		goto lg
	}
lh:
	tA = tz + base.I64_extend_i32_u(bH)
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = tA
	if uint64(tA) < 129 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn2060(m, fP, base.I32_wrap_i64(tA)&-128, V)
	a = m.M
	b = m.StepsLeft
	VZ = *(*int64)(unsafe.Add(a, uint32(V)+80))
	JV = VZ & 127
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = JV
	xb = base.I32_wrap_i64(JV)
	if xb == 0 {
		goto aj
	}
	base.MemoryCopy(m, fP, fP+(bH+mU)&-128, xb)
aj:
	co = f + bH
	aH = fO - bH
	goto la
le:
	bH = xa
	goto lf
lg:
	base.MemoryCopy(m, fP+mU, f, bH)
	goto lh
ai:
	mX = d + 448
	xg = *(*int32)(unsafe.Add(a, uint32(V)+80))
	if fS != 0 {
		goto li
	}
lj:
	mY = fS + xg
	if uint32(mY) < 128 {
		mZ = mY
		goto ak
	}
	xh = 128
	m.StepsLeft = b - 1
	Fn2060(m, mX, xh, V)
	a = m.M
	b = m.StepsLeft
	fT = mY - xh
	if fT == 0 {
		mZ = fT
		goto ak
	}
	base.MemoryCopy(m, mX, d+576, fT)
	mZ = fT
ak:
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = base.I64_extend_i32_u(mZ)
	goto ld
lk:
	xf = fQ
	fS = aH - (aH-1)&-128
	goto ai
lb:
	if co&7 == 0 {
		xd = aH & -128
		m.StepsLeft = b - 1
		Fn2060(m, co, xd, V)
		a = m.M
		b = m.StepsLeft
		xe = co + xd
		mW = aH & 127
		goto lc
	}
	xc = d + 448
	fQ = co
	mV = aH
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mV) < 129 {
		goto lk
	}
	fR = 128
	base.MemoryCopy(m, xc, fQ, fR)
	m.StepsLeft = b - 1
	Fn2060(m, xc, fR, V)
	a = m.M
	b = m.StepsLeft
	fQ = fQ + fR
	mV = mV - fR
	goto ll
li:
	base.MemoryCopy(m, mX+xg, xf, fS)
	goto lj
fM:
	fU = d + 448
	m0 = base.I32_wrap_i64(tB)
	xi = 256 - m0
	if uint32(xi) < uint32(bG) {
		goto lm
	}
	bI = bG
ln:
	if bI != 0 {
		goto lo
	}
lp:
	tC = tB + base.I64_extend_i32_u(bI)
	*(*int64)(unsafe.Add(a, uint32(W)+80)) = tC
	if uint64(tC) < 129 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn2060(m, fU, base.I32_wrap_i64(tC)&-128, W)
	a = m.M
	b = m.StepsLeft
	V0 = *(*int64)(unsafe.Add(a, uint32(W)+80))
	JW = V0 & 127
	*(*int64)(unsafe.Add(a, uint32(W)+80)) = JW
	xj = base.I32_wrap_i64(JW)
	if xj == 0 {
		goto al
	}
	base.MemoryCopy(m, fU, fU+(bI+m0)&-128, xj)
al:
	cp = f + bI
	aI = bG - bI
	goto fN
lm:
	bI = xi
	goto ln
lo:
	base.MemoryCopy(m, fU+m0, f, bI)
	goto lp
R:
	m3 = d + 448
	xo = *(*int32)(unsafe.Add(a, uint32(W)+80))
	if fX != 0 {
		goto lq
	}
lr:
	m4 = fX + xo
	if uint32(m4) < 128 {
		m5 = m4
		goto am
	}
	xp = 128
	m.StepsLeft = b - 1
	Fn2060(m, m3, xp, W)
	a = m.M
	b = m.StepsLeft
	fY = m4 - xp
	if fY == 0 {
		m5 = fY
		goto am
	}
	base.MemoryCopy(m, m3, d+576, fY)
	m5 = fY
am:
	*(*int64)(unsafe.Add(a, uint32(W)+80)) = base.I64_extend_i32_u(m5)
	goto fQ
ls:
	xn = fV
	fX = aI - (aI-1)&-128
	goto R
fO:
	if cp&7 == 0 {
		xl = aI & -128
		m.StepsLeft = b - 1
		Fn2060(m, cp, xl, W)
		a = m.M
		b = m.StepsLeft
		xm = cp + xl
		m2 = aI & 127
		goto fP
	}
	xk = d + 448
	fV = cp
	m1 = aI
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(m1) < 129 {
		goto ls
	}
	fW = 128
	base.MemoryCopy(m, xk, fV, fW)
	m.StepsLeft = b - 1
	Fn2060(m, xk, fW, W)
	a = m.M
	b = m.StepsLeft
	fV = fV + fW
	m1 = m1 - fW
	goto lt
lq:
	base.MemoryCopy(m, m3+xo, xn, fX)
	goto lr
fS:
	if fZ&1 != 0 {
		goto lu
	}
	Y = d + 360
	tF = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	if base.B2i32(tF == 0) == 0 {
		goto lv
	}
	cr = F
	aK = h
lw:
	if 128 <= uint32(aK) {
		goto lx
	}
	xC = cr
	ne = aK
ly:
	if ne != 0 {
		xD = xC
		f9 = ne
		goto an
	}
ao:
	fZ = int32(uint32(fZ) >> 1)
	goto fR
lu:
	f0 = 64
	X = d + 360
	tD = *(*int64)(unsafe.Add(a, uint32(X)+80))
	if base.B2i32(tD == 0) == 0 {
		goto lz
	}
	cq = f
	aJ = f0
lA:
	if 128 <= uint32(aJ) {
		goto lB
	}
	xu = cq
	m8 = aJ
lC:
	if m8 != 0 {
		xv = xu
		f4 = m8
		goto ap
	}
lD:
	goto ao
lz:
	f1 = d + 448
	m6 = base.I32_wrap_i64(tD)
	xq = 256 - m6
	if uint32(xq) < uint32(f0) {
		goto lE
	}
	bJ = f0
lF:
	if bJ != 0 {
		goto lG
	}
lH:
	tE = tD + base.I64_extend_i32_u(bJ)
	*(*int64)(unsafe.Add(a, uint32(X)+80)) = tE
	if uint64(tE) < 129 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn2060(m, f1, base.I32_wrap_i64(tE)&-128, X)
	a = m.M
	b = m.StepsLeft
	V1 = *(*int64)(unsafe.Add(a, uint32(X)+80))
	JX = V1 & 127
	*(*int64)(unsafe.Add(a, uint32(X)+80)) = JX
	xr = base.I32_wrap_i64(JX)
	if xr == 0 {
		goto aq
	}
	base.MemoryCopy(m, f1, f1+(bJ+m6)&-128, xr)
aq:
	cq = f + bJ
	aJ = f0 - bJ
	goto lA
lE:
	bJ = xq
	goto lF
lG:
	base.MemoryCopy(m, f1+m6, f, bJ)
	goto lH
ap:
	m9 = d + 448
	xw = *(*int32)(unsafe.Add(a, uint32(X)+80))
	if f4 != 0 {
		goto lI
	}
lJ:
	na = f4 + xw
	if uint32(na) < 128 {
		nb = na
		goto ar
	}
	xx = 128
	m.StepsLeft = b - 1
	Fn2060(m, m9, xx, X)
	a = m.M
	b = m.StepsLeft
	f5 = na - xx
	if f5 == 0 {
		nb = f5
		goto ar
	}
	base.MemoryCopy(m, m9, d+576, f5)
	nb = f5
ar:
	*(*int64)(unsafe.Add(a, uint32(X)+80)) = base.I64_extend_i32_u(nb)
	goto lD
lK:
	xv = f2
	f4 = aJ - (aJ-1)&-128
	goto ap
lB:
	if cq&7 == 0 {
		xt = aJ & -128
		m.StepsLeft = b - 1
		Fn2060(m, cq, xt, X)
		a = m.M
		b = m.StepsLeft
		xu = cq + xt
		m8 = aJ & 127
		goto lC
	}
	xs = d + 448
	f2 = cq
	m7 = aJ
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(m7) < 129 {
		goto lK
	}
	f3 = 128
	base.MemoryCopy(m, xs, f2, f3)
	m.StepsLeft = b - 1
	Fn2060(m, xs, f3, X)
	a = m.M
	b = m.StepsLeft
	f2 = f2 + f3
	m7 = m7 - f3
	goto lL
lI:
	base.MemoryCopy(m, m9+xw, xv, f4)
	goto lJ
lv:
	f6 = d + 448
	nc = base.I32_wrap_i64(tF)
	xy = 256 - nc
	if uint32(xy) < uint32(h) {
		goto lM
	}
	bK = h
lN:
	if bK != 0 {
		goto lO
	}
lP:
	tG = tF + base.I64_extend_i32_u(bK)
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = tG
	if uint64(tG) < 129 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn2060(m, f6, base.I32_wrap_i64(tG)&-128, Y)
	a = m.M
	b = m.StepsLeft
	V2 = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	JY = V2 & 127
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = JY
	xz = base.I32_wrap_i64(JY)
	if xz == 0 {
		goto as
	}
	base.MemoryCopy(m, f6, f6+(bK+nc)&-128, xz)
as:
	cr = F + bK
	aK = h - bK
	goto lw
lM:
	bK = xy
	goto lN
lO:
	base.MemoryCopy(m, f6+nc, F, bK)
	goto lP
an:
	nf = d + 448
	xE = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	if f9 != 0 {
		goto lQ
	}
lR:
	ng = f9 + xE
	if uint32(ng) < 128 {
		nh = ng
		goto at
	}
	xF = 128
	m.StepsLeft = b - 1
	Fn2060(m, nf, xF, Y)
	a = m.M
	b = m.StepsLeft
	ga = ng - xF
	if ga == 0 {
		nh = ga
		goto at
	}
	base.MemoryCopy(m, nf, d+576, ga)
	nh = ga
at:
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = base.I64_extend_i32_u(nh)
	goto ao
lS:
	xD = f7
	f9 = aK - (aK-1)&-128
	goto an
lx:
	if cr&7 == 0 {
		xB = aK & -128
		m.StepsLeft = b - 1
		Fn2060(m, cr, xB, Y)
		a = m.M
		b = m.StepsLeft
		xC = cr + xB
		ne = aK & 127
		goto ly
	}
	xA = d + 448
	f7 = cr
	nd = aK
lT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nd) < 129 {
		goto lS
	}
	f8 = 128
	base.MemoryCopy(m, xA, f7, f8)
	m.StepsLeft = b - 1
	Fn2060(m, xA, f8, Y)
	a = m.M
	b = m.StepsLeft
	f7 = f7 + f8
	nd = nd - f8
	goto lT
lQ:
	base.MemoryCopy(m, nf+xE, xD, f9)
	goto lR
fT:
	J1 = J0 + 1
	*(*int64)(unsafe.Add(a, uint32(bL)+72)) = J1
	bp = J1
	goto fU
fV:
	gb = 240
	goto fW
fX:
	base.MemoryCopy(m, ni+xG, int32(9624288), xH)
	goto fY
f0:
	bq = *(*int64)(unsafe.Add(a, uint32(bL+ed)))
	Kg = 56
	Kh = 65280
	Ki = 40
	Kj = 16711680
	Kk = 24
	Kl = 4278190080
	Km = 8
	*(*int64)(unsafe.Add(a, uint32(f+ed))) = bq<<(uint(Kg)%64) | bq&Kh<<(uint(Ki)%64) | (bq&Kj<<(uint(Kk)%64) | bq&Kl<<(uint(Km)%64)) | (int64(uint64(bq)>>(uint(Km)%64))&Kl | int64(uint64(bq)>>(uint(Kk)%64))&Kj | (int64(uint64(bq)>>(uint(Ki)%64))&Kh | int64(uint64(bq)>>(uint(Kg)%64))))
	ed = ed + 8
	goto fZ
f2:
	Z = d + 16
	tJ = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	if base.B2i32(tJ == 0) == 0 {
		goto lU
	}
	cs = F
	aL = h
lV:
	if 128 <= uint32(aL) {
		goto lW
	}
	xN = cs
	nm = aL
lX:
	if nm != 0 {
		xO = xN
		gf = nm
		goto au
	}
lY:
	nj = nj - 1
	goto f1
lU:
	gc = d + 104
	nk = base.I32_wrap_i64(tJ)
	xJ = 256 - nk
	if uint32(xJ) < uint32(h) {
		goto lZ
	}
	bM = h
l0:
	if bM != 0 {
		goto l1
	}
l2:
	tK = tJ + base.I64_extend_i32_u(bM)
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = tK
	if uint64(tK) < 129 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn2060(m, gc, base.I32_wrap_i64(tK)&-128, Z)
	a = m.M
	b = m.StepsLeft
	V3 = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	Kn = V3 & 127
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = Kn
	xK = base.I32_wrap_i64(Kn)
	if xK == 0 {
		goto av
	}
	base.MemoryCopy(m, gc, gc+(bM+nk)&-128, xK)
av:
	cs = F + bM
	aL = h - bM
	goto lV
lZ:
	bM = xJ
	goto l0
l1:
	base.MemoryCopy(m, gc+nk, F, bM)
	goto l2
au:
	nn = d + 104
	xP = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	if gf != 0 {
		goto l3
	}
l4:
	no = gf + xP
	if uint32(no) < 128 {
		np = no
		goto aw
	}
	xQ = 128
	m.StepsLeft = b - 1
	Fn2060(m, nn, xQ, Z)
	a = m.M
	b = m.StepsLeft
	gg = no - xQ
	if gg == 0 {
		np = gg
		goto aw
	}
	base.MemoryCopy(m, nn, d+232, gg)
	np = gg
aw:
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = base.I64_extend_i32_u(np)
	goto lY
l5:
	xO = gd
	gf = aL - (aL-1)&-128
	goto au
lW:
	if cs&7 == 0 {
		xM = aL & -128
		m.StepsLeft = b - 1
		Fn2060(m, cs, xM, Z)
		a = m.M
		b = m.StepsLeft
		xN = cs + xM
		nm = aL & 127
		goto lX
	}
	xL = d + 104
	gd = cs
	nl = aL
l6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nl) < 129 {
		goto l5
	}
	ge = 128
	base.MemoryCopy(m, xL, gd, ge)
	m.StepsLeft = b - 1
	Fn2060(m, xL, ge, Z)
	a = m.M
	b = m.StepsLeft
	gd = gd + ge
	nl = nl - ge
	goto l6
l3:
	base.MemoryCopy(m, nn+xP, xO, gf)
	goto l4
f3:
	Kq = Kp + 1
	*(*int64)(unsafe.Add(a, uint32(bN)+72)) = Kq
	br = Kq
	goto f4
f5:
	gh = 240
	goto f6
f7:
	base.MemoryCopy(m, nq+xR, int32(9624288), xS)
	goto f8
ga:
	bs = *(*int64)(unsafe.Add(a, uint32(bN+ee)))
	KF = 56
	KG = 65280
	KH = 40
	KI = 16711680
	KJ = 24
	KK = 4278190080
	KL = 8
	*(*int64)(unsafe.Add(a, uint32(ct+ee))) = bs<<(uint(KF)%64) | bs&KG<<(uint(KH)%64) | (bs&KI<<(uint(KJ)%64) | bs&KK<<(uint(KL)%64)) | (int64(uint64(bs)>>(uint(KL)%64))&KK | int64(uint64(bs)>>(uint(KJ)%64))&KI | (int64(uint64(bs)>>(uint(KH)%64))&KG | int64(uint64(bs)>>(uint(KF)%64))))
	ee = ee + 8
	goto f9
gb:
	m.StepsLeft = b - 1
	OU = Fn5014(m, h)
	a = m.M
	b = m.StepsLeft
	OV = m.ExcPending
	if OV != 0 {
		goto a
	}
	xU = mm
	H = OU
	goto gc
ge:
	base.MemoryCopy(m, gi, ct, int32(64))
	xV = -64
	ef = ef + xV
	gi = gi - xV
	goto gd
gf:
	base.MemoryCopy(m, gi, ct, ef)
	goto gg
gi:
	aa = d + 16
	tN = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	if base.B2i32(tN == 0) == 0 {
		goto l7
	}
	cu = K
	aM = q
l8:
	if 128 <= uint32(aM) {
		goto l9
	}
	x0 = cu
	nv = aM
ma:
	if nv != 0 {
		x1 = x0
		gm = nv
		goto ax
	}
mb:
	ns = ns + 1
	goto gh
l7:
	gj = d + 104
	nt = base.I32_wrap_i64(tN)
	xW = 256 - nt
	if uint32(xW) < uint32(q) {
		goto mc
	}
	bO = q
md:
	if bO != 0 {
		goto me
	}
mf:
	tO = tN + base.I64_extend_i32_u(bO)
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = tO
	if uint64(tO) < 129 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn2060(m, gj, base.I32_wrap_i64(tO)&-128, aa)
	a = m.M
	b = m.StepsLeft
	V4 = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	KM = V4 & 127
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = KM
	xX = base.I32_wrap_i64(KM)
	if xX == 0 {
		goto ay
	}
	base.MemoryCopy(m, gj, gj+(bO+nt)&-128, xX)
ay:
	cu = K + bO
	aM = q - bO
	goto l8
mc:
	bO = xW
	goto md
me:
	base.MemoryCopy(m, gj+nt, K, bO)
	goto mf
ax:
	nw = d + 104
	x2 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	if gm != 0 {
		goto mg
	}
mh:
	nx = gm + x2
	if uint32(nx) < 128 {
		ny = nx
		goto az
	}
	x3 = 128
	m.StepsLeft = b - 1
	Fn2060(m, nw, x3, aa)
	a = m.M
	b = m.StepsLeft
	gn = nx - x3
	if gn == 0 {
		ny = gn
		goto az
	}
	base.MemoryCopy(m, nw, d+232, gn)
	ny = gn
az:
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = base.I64_extend_i32_u(ny)
	goto mb
mi:
	x1 = gk
	gm = aM - (aM-1)&-128
	goto ax
l9:
	if cu&7 == 0 {
		xZ = aM & -128
		m.StepsLeft = b - 1
		Fn2060(m, cu, xZ, aa)
		a = m.M
		b = m.StepsLeft
		x0 = cu + xZ
		nv = aM & 127
		goto ma
	}
	xY = d + 104
	gk = cu
	nu = aM
mj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nu) < 129 {
		goto mi
	}
	gl = 128
	base.MemoryCopy(m, xY, gk, gl)
	m.StepsLeft = b - 1
	Fn2060(m, xY, gl, aa)
	a = m.M
	b = m.StepsLeft
	gk = gk + gl
	nu = nu - gl
	goto mj
mg:
	base.MemoryCopy(m, nw+x2, x1, gm)
	goto mh
gj:
	KP = KO + 1
	*(*int64)(unsafe.Add(a, uint32(bP)+72)) = KP
	bt = KP
	goto gk
gl:
	gp = 240
	goto gm
gn:
	base.MemoryCopy(m, nz+x4, int32(9624288), x5)
	goto gp
gr:
	bu = *(*int64)(unsafe.Add(a, uint32(bP+eg)))
	K4 = 56
	K5 = 65280
	K6 = 40
	K7 = 16711680
	K8 = 24
	K9 = 4278190080
	La = 8
	*(*int64)(unsafe.Add(a, uint32(ct+eg))) = bu<<(uint(K4)%64) | bu&K5<<(uint(K6)%64) | (bu&K7<<(uint(K8)%64) | bu&K9<<(uint(La)%64)) | (int64(uint64(bu)>>(uint(La)%64))&K9 | int64(uint64(bu)>>(uint(K8)%64))&K7 | (int64(uint64(bu)>>(uint(K6)%64))&K5 | int64(uint64(bu)>>(uint(K4)%64))))
	eg = eg + 8
	goto gq
gs:
	base.MemoryCopy(m, cv, ct, q)
	goto gt
gv:
	OX = base.I32_div_u_s(aN, int32(7))
	x7 = 3
	OY = base.I32_div_u_s(aN, x7)
	tQ = 0
	*(*int64)(unsafe.Add(a, uint32(cn))) = tQ
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = tQ
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = tQ
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	x8 = aN & 1
	if x8 != 0 {
		goto mk
	}
	gv = 64
	ac = d + 360
	tT = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	if base.B2i32(tT == 0) == 0 {
		goto ml
	}
	cx = f
	aP = gv
mm:
	if 128 <= uint32(aP) {
		goto mn
	}
	yl = cx
	nI = aP
mo:
	if nI != 0 {
		ym = yl
		gz = nI
		goto aA
	}
aB:
	if aN != OY*x7 {
		goto mp
	}
mq:
	if OX*7 != aN {
		goto mr
	}
ms:
	if x8 != 0 {
		goto mt
	}
	ag = d + 360
	t1 = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	if base.B2i32(t1 == 0) == 0 {
		goto mu
	}
	cB = H
	aT = h
mv:
	if 128 <= uint32(aT) {
		goto mw
	}
	yR = cB
	n6 = aT
mx:
	if n6 != 0 {
		yS = yR
		gU = n6
		goto aC
	}
aD:
	bW = d + 360
	Lh = *(*int64)(unsafe.Add(a, uint32(bW)+64))
	t3 = *(*int64)(unsafe.Add(a, uint32(bW)+80))
	T = Lh + t3
	*(*int64)(unsafe.Add(a, uint32(bW)+64)) = T
	Li = *(*int64)(unsafe.Add(a, uint32(bW)+72))
	if uint64(T) < uint64(Lh) {
		goto my
	}
	bv = Li
mz:
	oa = d + 448
	if 111 < uint64(t3) {
		goto mA
	}
	gW = 112
mB:
	yV = base.I32_wrap_i64(t3)
	yW = gW - yV
	if yW != 0 {
		goto mC
	}
mD:
	yX = oa + gW
	Lk = 37
	Ll = 65280
	Lm = 21
	Ln = 16711680
	Lo = 5
	Lp = 4278190080
	Lq = 11
	Lr = 1095216660480
	Ls = 27
	Lt = 280375465082880
	Lu = 43
	Lv = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(yX+8))) = int64(uint64(T)>>53)&255 | (int64(uint64(T)>>(uint(Lk)%64))&Ll | (int64(uint64(T)>>(uint(Lm)%64))&Ln | (int64(uint64(T)>>(uint(Lo)%64))&Lp | (T<<(uint(Lq)%64)&Lr | (T<<(uint(Ls)%64)&Lt | (T<<(uint(Lu)%64)&Lv | T<<59))))))
	Lw = bv << 3
	Lx = 56
	*(*int64)(unsafe.Add(a, uint32(yX))) = int64(uint64(bv)>>(uint(Lk)%64))&Ll | (int64(uint64(bv)>>(uint(Lm)%64))&Ln | (int64(uint64(bv)>>(uint(Lo)%64))&Lp | (bv<<(uint(Lq)%64)&Lr | (bv<<(uint(Ls)%64)&Lt | (bv<<(uint(Lu)%64)&Lv | (Lw|int64(uint64(T)>>61))<<(uint(Lx)%64)))))) | int64(uint64(Lw)>>(uint(Lx)%64))
	m.StepsLeft = b - 1
	Fn2060(m, oa, gW+16, bW)
	a = m.M
	b = m.StepsLeft
	eh = 0
mE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eh != 64 {
		goto mF
	}
	aN = aN + 1
	goto gu
mk:
	ab = d + 360
	tR = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	if base.B2i32(tR == 0) == 0 {
		goto mG
	}
	cw = H
	aO = h
mH:
	if 128 <= uint32(aO) {
		goto mI
	}
	yd = cw
	nC = aO
mJ:
	if nC != 0 {
		ye = yd
		gt = nC
		goto aE
	}
mK:
	goto aB
mG:
	gq = d + 448
	nA = base.I32_wrap_i64(tR)
	x9 = 256 - nA
	if uint32(x9) < uint32(h) {
		goto mL
	}
	bQ = h
mM:
	if bQ != 0 {
		goto mN
	}
mO:
	tS = tR + base.I64_extend_i32_u(bQ)
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = tS
	if uint64(tS) < 129 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn2060(m, gq, base.I32_wrap_i64(tS)&-128, ab)
	a = m.M
	b = m.StepsLeft
	V5 = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	Lb = V5 & 127
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = Lb
	ya = base.I32_wrap_i64(Lb)
	if ya == 0 {
		goto aF
	}
	base.MemoryCopy(m, gq, gq+(bQ+nA)&-128, ya)
aF:
	cw = H + bQ
	aO = h - bQ
	goto mH
mL:
	bQ = x9
	goto mM
mN:
	base.MemoryCopy(m, gq+nA, H, bQ)
	goto mO
aE:
	nD = d + 448
	yf = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	if gt != 0 {
		goto mP
	}
mQ:
	nE = gt + yf
	if uint32(nE) < 128 {
		nF = nE
		goto aG
	}
	yg = 128
	m.StepsLeft = b - 1
	Fn2060(m, nD, yg, ab)
	a = m.M
	b = m.StepsLeft
	gu = nE - yg
	if gu == 0 {
		nF = gu
		goto aG
	}
	base.MemoryCopy(m, nD, d+576, gu)
	nF = gu
aG:
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = base.I64_extend_i32_u(nF)
	goto mK
mR:
	ye = gr
	gt = aO - (aO-1)&-128
	goto aE
mI:
	if cw&7 == 0 {
		yc = aO & -128
		m.StepsLeft = b - 1
		Fn2060(m, cw, yc, ab)
		a = m.M
		b = m.StepsLeft
		yd = cw + yc
		nC = aO & 127
		goto mJ
	}
	yb = d + 448
	gr = cw
	nB = aO
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nB) < 129 {
		goto mR
	}
	gs = 128
	base.MemoryCopy(m, yb, gr, gs)
	m.StepsLeft = b - 1
	Fn2060(m, yb, gs, ab)
	a = m.M
	b = m.StepsLeft
	gr = gr + gs
	nB = nB - gs
	goto mS
mP:
	base.MemoryCopy(m, nD+yf, ye, gt)
	goto mQ
ml:
	gw = d + 448
	nG = base.I32_wrap_i64(tT)
	yh = 256 - nG
	if uint32(yh) < uint32(gv) {
		goto mT
	}
	bR = gv
mU:
	if bR != 0 {
		goto mV
	}
mW:
	tU = tT + base.I64_extend_i32_u(bR)
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = tU
	if uint64(tU) < 129 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn2060(m, gw, base.I32_wrap_i64(tU)&-128, ac)
	a = m.M
	b = m.StepsLeft
	V6 = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	Lc = V6 & 127
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = Lc
	yi = base.I32_wrap_i64(Lc)
	if yi == 0 {
		goto aH
	}
	base.MemoryCopy(m, gw, gw+(bR+nG)&-128, yi)
aH:
	cx = f + bR
	aP = gv - bR
	goto mm
mT:
	bR = yh
	goto mU
mV:
	base.MemoryCopy(m, gw+nG, f, bR)
	goto mW
aA:
	nJ = d + 448
	yn = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	if gz != 0 {
		goto mX
	}
mY:
	nK = gz + yn
	if uint32(nK) < 128 {
		nL = nK
		goto aI
	}
	yo = 128
	m.StepsLeft = b - 1
	Fn2060(m, nJ, yo, ac)
	a = m.M
	b = m.StepsLeft
	gA = nK - yo
	if gA == 0 {
		nL = gA
		goto aI
	}
	base.MemoryCopy(m, nJ, d+576, gA)
	nL = gA
aI:
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = base.I64_extend_i32_u(nL)
	goto aB
mZ:
	ym = gx
	gz = aP - (aP-1)&-128
	goto aA
mn:
	if cx&7 == 0 {
		yk = aP & -128
		m.StepsLeft = b - 1
		Fn2060(m, cx, yk, ac)
		a = m.M
		b = m.StepsLeft
		yl = cx + yk
		nI = aP & 127
		goto mo
	}
	yj = d + 448
	gx = cx
	nH = aP
m0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nH) < 129 {
		goto mZ
	}
	gy = 128
	base.MemoryCopy(m, yj, gx, gy)
	m.StepsLeft = b - 1
	Fn2060(m, yj, gy, ac)
	a = m.M
	b = m.StepsLeft
	gx = gx + gy
	nH = nH - gy
	goto m0
mX:
	base.MemoryCopy(m, nJ+yn, ym, gz)
	goto mY
mp:
	ad = d + 360
	tV = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	if base.B2i32(tV == 0) == 0 {
		goto m1
	}
	cy = cv
	aQ = q
m2:
	if 128 <= uint32(aQ) {
		goto m3
	}
	yt = cy
	nO = aQ
m4:
	if nO != 0 {
		yu = yt
		gE = nO
		goto aJ
	}
m5:
	goto mq
m1:
	gB = d + 448
	nM = base.I32_wrap_i64(tV)
	yp = 256 - nM
	if uint32(yp) < uint32(q) {
		goto m6
	}
	bS = q
m7:
	if bS != 0 {
		goto m8
	}
m9:
	tW = tV + base.I64_extend_i32_u(bS)
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = tW
	if uint64(tW) < 129 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn2060(m, gB, base.I32_wrap_i64(tW)&-128, ad)
	a = m.M
	b = m.StepsLeft
	V7 = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	Ld = V7 & 127
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = Ld
	yq = base.I32_wrap_i64(Ld)
	if yq == 0 {
		goto aK
	}
	base.MemoryCopy(m, gB, gB+(bS+nM)&-128, yq)
aK:
	cy = cv + bS
	aQ = q - bS
	goto m2
m6:
	bS = yp
	goto m7
m8:
	base.MemoryCopy(m, gB+nM, cv, bS)
	goto m9
aJ:
	nP = d + 448
	yv = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	if gE != 0 {
		goto na
	}
nb:
	nQ = gE + yv
	if uint32(nQ) < 128 {
		nR = nQ
		goto aL
	}
	yw = 128
	m.StepsLeft = b - 1
	Fn2060(m, nP, yw, ad)
	a = m.M
	b = m.StepsLeft
	gF = nQ - yw
	if gF == 0 {
		nR = gF
		goto aL
	}
	base.MemoryCopy(m, nP, d+576, gF)
	nR = gF
aL:
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = base.I64_extend_i32_u(nR)
	goto m5
nc:
	yu = gC
	gE = aQ - (aQ-1)&-128
	goto aJ
m3:
	if cy&7 == 0 {
		ys = aQ & -128
		m.StepsLeft = b - 1
		Fn2060(m, cy, ys, ad)
		a = m.M
		b = m.StepsLeft
		yt = cy + ys
		nO = aQ & 127
		goto m4
	}
	yr = d + 448
	gC = cy
	nN = aQ
nd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nN) < 129 {
		goto nc
	}
	gD = 128
	base.MemoryCopy(m, yr, gC, gD)
	m.StepsLeft = b - 1
	Fn2060(m, yr, gD, ad)
	a = m.M
	b = m.StepsLeft
	gC = gC + gD
	nN = nN - gD
	goto nd
na:
	base.MemoryCopy(m, nP+yv, yu, gE)
	goto nb
mr:
	ae = d + 360
	tX = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	if base.B2i32(tX == 0) == 0 {
		goto ne
	}
	cz = H
	aR = h
nf:
	if 128 <= uint32(aR) {
		goto ng
	}
	yB = cz
	nU = aR
nh:
	if nU != 0 {
		yC = yB
		gJ = nU
		goto aM
	}
ni:
	goto ms
ne:
	gG = d + 448
	nS = base.I32_wrap_i64(tX)
	yx = 256 - nS
	if uint32(yx) < uint32(h) {
		goto nj
	}
	bT = h
nk:
	if bT != 0 {
		goto nl
	}
nm:
	tY = tX + base.I64_extend_i32_u(bT)
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = tY
	if uint64(tY) < 129 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn2060(m, gG, base.I32_wrap_i64(tY)&-128, ae)
	a = m.M
	b = m.StepsLeft
	V8 = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	Le = V8 & 127
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = Le
	yy = base.I32_wrap_i64(Le)
	if yy == 0 {
		goto aN
	}
	base.MemoryCopy(m, gG, gG+(bT+nS)&-128, yy)
aN:
	cz = H + bT
	aR = h - bT
	goto nf
nj:
	bT = yx
	goto nk
nl:
	base.MemoryCopy(m, gG+nS, H, bT)
	goto nm
aM:
	nV = d + 448
	yD = *(*int32)(unsafe.Add(a, uint32(ae)+80))
	if gJ != 0 {
		goto nn
	}
no:
	nW = gJ + yD
	if uint32(nW) < 128 {
		nX = nW
		goto aO
	}
	yE = 128
	m.StepsLeft = b - 1
	Fn2060(m, nV, yE, ae)
	a = m.M
	b = m.StepsLeft
	gK = nW - yE
	if gK == 0 {
		nX = gK
		goto aO
	}
	base.MemoryCopy(m, nV, d+576, gK)
	nX = gK
aO:
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = base.I64_extend_i32_u(nX)
	goto ni
np:
	yC = gH
	gJ = aR - (aR-1)&-128
	goto aM
ng:
	if cz&7 == 0 {
		yA = aR & -128
		m.StepsLeft = b - 1
		Fn2060(m, cz, yA, ae)
		a = m.M
		b = m.StepsLeft
		yB = cz + yA
		nU = aR & 127
		goto nh
	}
	yz = d + 448
	gH = cz
	nT = aR
nq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nT) < 129 {
		goto np
	}
	gI = 128
	base.MemoryCopy(m, yz, gH, gI)
	m.StepsLeft = b - 1
	Fn2060(m, yz, gI, ae)
	a = m.M
	b = m.StepsLeft
	gH = gH + gI
	nT = nT - gI
	goto nq
nn:
	base.MemoryCopy(m, nV+yD, yC, gJ)
	goto no
mt:
	gL = 64
	af = d + 360
	tZ = *(*int64)(unsafe.Add(a, uint32(af)+80))
	if base.B2i32(tZ == 0) == 0 {
		goto nr
	}
	cA = f
	aS = gL
ns:
	if 128 <= uint32(aS) {
		goto nt
	}
	yJ = cA
	n0 = aS
nu:
	if n0 != 0 {
		yK = yJ
		gP = n0
		goto aP
	}
nv:
	goto aD
nr:
	gM = d + 448
	nY = base.I32_wrap_i64(tZ)
	yF = 256 - nY
	if uint32(yF) < uint32(gL) {
		goto nw
	}
	bU = gL
nx:
	if bU != 0 {
		goto ny
	}
nz:
	t0 = tZ + base.I64_extend_i32_u(bU)
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = t0
	if uint64(t0) < 129 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn2060(m, gM, base.I32_wrap_i64(t0)&-128, af)
	a = m.M
	b = m.StepsLeft
	V9 = *(*int64)(unsafe.Add(a, uint32(af)+80))
	Lf = V9 & 127
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = Lf
	yG = base.I32_wrap_i64(Lf)
	if yG == 0 {
		goto aQ
	}
	base.MemoryCopy(m, gM, gM+(bU+nY)&-128, yG)
aQ:
	cA = f + bU
	aS = gL - bU
	goto ns
nw:
	bU = yF
	goto nx
ny:
	base.MemoryCopy(m, gM+nY, f, bU)
	goto nz
aP:
	n1 = d + 448
	yL = *(*int32)(unsafe.Add(a, uint32(af)+80))
	if gP != 0 {
		goto nA
	}
nB:
	n2 = gP + yL
	if uint32(n2) < 128 {
		n3 = n2
		goto aR
	}
	yM = 128
	m.StepsLeft = b - 1
	Fn2060(m, n1, yM, af)
	a = m.M
	b = m.StepsLeft
	gQ = n2 - yM
	if gQ == 0 {
		n3 = gQ
		goto aR
	}
	base.MemoryCopy(m, n1, d+576, gQ)
	n3 = gQ
aR:
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = base.I64_extend_i32_u(n3)
	goto nv
nC:
	yK = gN
	gP = aS - (aS-1)&-128
	goto aP
nt:
	if cA&7 == 0 {
		yI = aS & -128
		m.StepsLeft = b - 1
		Fn2060(m, cA, yI, af)
		a = m.M
		b = m.StepsLeft
		yJ = cA + yI
		n0 = aS & 127
		goto nu
	}
	yH = d + 448
	gN = cA
	nZ = aS
nD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nZ) < 129 {
		goto nC
	}
	gO = 128
	base.MemoryCopy(m, yH, gN, gO)
	m.StepsLeft = b - 1
	Fn2060(m, yH, gO, af)
	a = m.M
	b = m.StepsLeft
	gN = gN + gO
	nZ = nZ - gO
	goto nD
nA:
	base.MemoryCopy(m, n1+yL, yK, gP)
	goto nB
mu:
	gR = d + 448
	n4 = base.I32_wrap_i64(t1)
	yN = 256 - n4
	if uint32(yN) < uint32(h) {
		goto nE
	}
	bV = h
nF:
	if bV != 0 {
		goto nG
	}
nH:
	t2 = t1 + base.I64_extend_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = t2
	if uint64(t2) < 129 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn2060(m, gR, base.I32_wrap_i64(t2)&-128, ag)
	a = m.M
	b = m.StepsLeft
	Wa = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	Lg = Wa & 127
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = Lg
	yO = base.I32_wrap_i64(Lg)
	if yO == 0 {
		goto aS
	}
	base.MemoryCopy(m, gR, gR+(bV+n4)&-128, yO)
aS:
	cB = H + bV
	aT = h - bV
	goto mv
nE:
	bV = yN
	goto nF
nG:
	base.MemoryCopy(m, gR+n4, H, bV)
	goto nH
aC:
	n7 = d + 448
	yT = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	if gU != 0 {
		goto nI
	}
nJ:
	n8 = gU + yT
	if uint32(n8) < 128 {
		n9 = n8
		goto aT
	}
	yU = 128
	m.StepsLeft = b - 1
	Fn2060(m, n7, yU, ag)
	a = m.M
	b = m.StepsLeft
	gV = n8 - yU
	if gV == 0 {
		n9 = gV
		goto aT
	}
	base.MemoryCopy(m, n7, d+576, gV)
	n9 = gV
aT:
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = base.I64_extend_i32_u(n9)
	goto aD
nK:
	yS = gS
	gU = aT - (aT-1)&-128
	goto aC
mw:
	if cB&7 == 0 {
		yQ = aT & -128
		m.StepsLeft = b - 1
		Fn2060(m, cB, yQ, ag)
		a = m.M
		b = m.StepsLeft
		yR = cB + yQ
		n6 = aT & 127
		goto mx
	}
	yP = d + 448
	gS = cB
	n5 = aT
nL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n5) < 129 {
		goto nK
	}
	gT = 128
	base.MemoryCopy(m, yP, gS, gT)
	m.StepsLeft = b - 1
	Fn2060(m, yP, gT, ag)
	a = m.M
	b = m.StepsLeft
	gS = gS + gT
	n5 = n5 - gT
	goto nL
nI:
	base.MemoryCopy(m, n7+yT, yS, gU)
	goto nJ
my:
	Lj = Li + 1
	*(*int64)(unsafe.Add(a, uint32(bW)+72)) = Lj
	bv = Lj
	goto mz
mA:
	gW = 240
	goto mB
mC:
	base.MemoryCopy(m, oa+yV, int32(9624288), yW)
	goto mD
mF:
	bw = *(*int64)(unsafe.Add(a, uint32(bW+eh)))
	Ly = 56
	Lz = 65280
	LA = 40
	LB = 16711680
	LC = 24
	LD = 4278190080
	LE = 8
	*(*int64)(unsafe.Add(a, uint32(f+eh))) = bw<<(uint(Ly)%64) | bw&Lz<<(uint(LA)%64) | (bw&LB<<(uint(LC)%64) | bw&LD<<(uint(LE)%64)) | (int64(uint64(bw)>>(uint(LE)%64))&LD | int64(uint64(bw)>>(uint(LC)%64))&LB | (int64(uint64(bw)>>(uint(LA)%64))&Lz | int64(uint64(bw)>>(uint(Ly)%64))))
	eh = eh + 8
	goto mE
gw:
	y0 = yZ
	goto gx
gy:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l9
	*(*int32)(unsafe.Add(a, uint32(d))) = 9623572
	y1 = 120
	m.StepsLeft = b - 1
	y2 = Fn885(m, oc, y1, 8932108, d)
	a = m.M
	b = m.StepsLeft
	O0 = m.ExcPending
	if O0 != 0 {
		goto a
	}
	gX = y1 - y2
	y3 = oc + y2
	goto gz
gA:
	od = gX
	goto gB
gC:
	ei = od
	goto gD
gE:
	y6 = y5
	goto gF
gG:
	O2 = 36
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(O2)
	y7 = 1
	y8 = oe + y7
	y9 = of - y7
	goto gH
gJ:
	oj = 1
	O6 = int32(*(*uint8)(unsafe.Add(a, uint32(oh&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(gY))) = uint8(O6)
	gY = gY + oj
	og = og - oj
	gZ = gZ - oj
	oh = int32(uint32(oh) >> 6)
	goto gI
gL:
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(ok&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(Pa)
	zc = 1
	g0 = g0 + zc
	g1 = g1 - zc
	ok = int32(uint32(ok) >> 6)
	goto gK
gN:
	Pe = int32(*(*uint8)(unsafe.Add(a, uint32(ol&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(Pe)
	zf = 1
	g2 = g2 + zf
	g3 = g3 - zf
	ol = int32(uint32(ol) >> 6)
	goto gM
gP:
	op = 1
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(on&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(Pi)
	g4 = g4 + op
	om = om - op
	g5 = g5 - op
	on = int32(uint32(on) >> 6)
	goto gO
gR:
	Pm = int32(*(*uint8)(unsafe.Add(a, uint32(oq&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(Pm)
	zi = 1
	g6 = g6 + zi
	g7 = g7 - zi
	oq = int32(uint32(oq) >> 6)
	goto gQ
gT:
	Pq = int32(*(*uint8)(unsafe.Add(a, uint32(or&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(Pq)
	zl = 1
	g8 = g8 + zl
	g9 = g9 - zl
	or = int32(uint32(or) >> 6)
	goto gS
gV:
	ov = 1
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(ot&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(ha))) = uint8(Pu)
	ha = ha + ov
	os = os - ov
	hb = hb - ov
	ot = int32(uint32(ot) >> 6)
	goto gU
gX:
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(ow&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hc))) = uint8(Py)
	zo = 1
	hc = hc + zo
	hd = hd - zo
	ow = int32(uint32(ow) >> 6)
	goto gW
gZ:
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(ox&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(he))) = uint8(PC)
	zr = 1
	he = he + zr
	hf = hf - zr
	ox = int32(uint32(ox) >> 6)
	goto gY
g1:
	oB = 1
	PG = int32(*(*uint8)(unsafe.Add(a, uint32(oz&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(PG)
	hg = hg + oB
	oy = oy - oB
	hh = hh - oB
	oz = int32(uint32(oz) >> 6)
	goto g0
g3:
	PK = int32(*(*uint8)(unsafe.Add(a, uint32(oC&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(PK)
	zu = 1
	hi = hi + zu
	hj = hj - zu
	oC = int32(uint32(oC) >> 6)
	goto g2
g5:
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(oD&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(PO)
	zx = 1
	hk = hk + zx
	hl = hl - zx
	oD = int32(uint32(oD) >> 6)
	goto g4
g7:
	oH = 1
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(oF&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(PS)
	hm = hm + oH
	oE = oE - oH
	hn = hn - oH
	oF = int32(uint32(oF) >> 6)
	goto g6
g9:
	PW = int32(*(*uint8)(unsafe.Add(a, uint32(oI&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(PW)
	zA = 1
	ho = ho + zA
	hp = hp - zA
	oI = int32(uint32(oI) >> 6)
	goto g8
hb:
	P0 = int32(*(*uint8)(unsafe.Add(a, uint32(oJ&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hq))) = uint8(P0)
	zD = 1
	hq = hq + zD
	hr = hr - zD
	oJ = int32(uint32(oJ) >> 6)
	goto ha
hd:
	oN = 1
	P4 = int32(*(*uint8)(unsafe.Add(a, uint32(oL&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(P4)
	hs = hs + oN
	oK = oK - oN
	ht = ht - oN
	oL = int32(uint32(oL) >> 6)
	goto hc
hf:
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(oO&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(P8)
	zG = 1
	hu = hu + zG
	hv = hv - zG
	oO = int32(uint32(oO) >> 6)
	goto he
hh:
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(oP&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(Qc)
	zJ = 1
	hw = hw + zJ
	hx = hx - zJ
	oP = int32(uint32(oP) >> 6)
	goto hg
hj:
	oT = 1
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(oR&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(Qg)
	hy = hy + oT
	oQ = oQ - oT
	hz = hz - oT
	oR = int32(uint32(oR) >> 6)
	goto hi
hl:
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(oU&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(Qk)
	zM = 1
	hA = hA + zM
	hB = hB - zM
	oU = int32(uint32(oU) >> 6)
	goto hk
hn:
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(oV&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(Qo)
	zP = 1
	hC = hC + zP
	hD = hD - zP
	oV = int32(uint32(oV) >> 6)
	goto hm
hp:
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(oW&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(zQ))) = uint8(Qq)
	zS = 1
	hE = hE + zS
	hF = hF - zS
	oW = int32(uint32(oW) >> 6)
	goto ho
hq:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
	oX = zT
	goto hr
hs:
	LH = LG + 1
	*(*int64)(unsafe.Add(a, uint32(aU)+72)) = LH
	bx = LH
	goto ht
hu:
	hG = 240
	goto hv
hw:
	base.MemoryCopy(m, oY+zU, int32(9624288), zV)
	goto hx
hz:
	by = *(*int64)(unsafe.Add(a, uint32(aU+ej)))
	LW = 56
	LX = 65280
	LY = 40
	LZ = 16711680
	L0 = 24
	L3 = 4278190080
	L4 = 8
	*(*int64)(unsafe.Add(a, uint32(f+ej))) = by<<(uint(LW)%64) | by&LX<<(uint(LY)%64) | (by&LZ<<(uint(L0)%64) | by&L3<<(uint(L4)%64)) | (int64(uint64(by)>>(uint(L4)%64))&L3 | int64(uint64(by)>>(uint(L0)%64))&LZ | (int64(uint64(by)>>(uint(LY)%64))&LX | int64(uint64(by)>>(uint(LW)%64))))
	ej = ej + 8
	goto hy
hA:
	base.MemoryFill(m, H, int32(0), h)
	goto hB
hC:
	base.MemoryFill(m, cv, int32(0), q)
	goto hD
hE:
	if h != 0 {
		goto nM
	}
nN:
	goto hF
nM:
	base.MemoryFill(m, mk, int32(0), h)
	goto nN
hG:
	if q != 0 {
		goto nO
	}
nP:
	goto hH
nO:
	base.MemoryFill(m, mn, int32(0), q)
	goto nP
hI:
	m.StepsLeft = b - 1
	Fn4966(m, ml)
	a = m.M
	b = m.StepsLeft
	Qs = m.ExcPending
	if Qs != 0 {
		goto a
	}
	goto hJ
hK:
	m.StepsLeft = b - 1
	Fn4966(m, mo)
	a = m.M
	b = m.StepsLeft
	Qt = m.ExcPending
	if Qt != 0 {
		goto a
	}
	goto hL
hM:
	base.MemoryFill(m, aA, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4966(m, aA)
	a = m.M
	b = m.StepsLeft
	Qv = m.ExcPending
	if Qv != 0 {
		goto a
	}
	A = p
	goto b
hN:
	base.MemoryCopy(m, zZ, aA, ek)
	goto hO
nQ:
	rP = 0
	goto K
ci:
	o0 = 36 - z1
	goto D
cj:
	o0 = 53 - z2
	goto D
ck:
	z3 = 0
	goto cl
cm:
	Ac = z4
	Ad = 0
	goto cp
cq:
	au = em
	o5 = z0
	Aj = 0
	goto ct
cr:
	if uint32(Ae-1000000000) < 3294968296 {
		goto nQ
	}
	Ah = Af + 1
	Ai = Ae
	goto cs
nR:
	kD = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = kD
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = kD
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = kD
	*(*int64)(unsafe.Add(a, uint32(aW))) = kD
	o7 = 8932189
	o8 = o6
nS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ak = aW + int32(uint32(o8)>>3)&28
	QJ = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Al = 1
	*(*int32)(unsafe.Add(a, uint32(Ak))) = int32(int64(QJ) | int64(Al<<(uint(o8)%32)))
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(o7))))
	if Am != 0 {
		o7 = o7 + Al
		o8 = Am
		goto nS
	}
	An = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if An == 0 {
		hI = au
		goto g
	}
	o9 = au
	pa = An
nT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QK = *(*int32)(unsafe.Add(a, uint32(aW+int32(uint32(pa)>>3)&28)))
	if int32(uint32(QK)>>(uint(pa)%32))&1 != 0 {
		hI = o9
		goto g
	}
	pb = o9 + 1
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(pb))))
	if Ao != 0 {
		o9 = pb
		pa = Ao
		goto nT
	}
	hI = pb
	goto g
cu:
	QH = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if QH != 0 {
		goto nR
	}
	goto cv
cw:
	Aq = i + 4
	Ar = base.B2i32(uint32(Aq) < 32769)
	if Ar == 0 {
		goto nU
	}
	pc = e - (i+19)&-16
	m.G0 = pc
	As = pc
	pd = pc
nV:
	pe = pd&-4 + 4
	if i != 0 {
		goto nW
	}
nX:
	G = pe
	pf = As
	pg = pe
	ph = pd
	At = Ar
	goto cx
nU:
	m.StepsLeft = b - 1
	QL = Fn5014(m, Aq)
	a = m.M
	b = m.StepsLeft
	QM = m.ExcPending
	if QM != 0 {
		goto a
	}
	As = e
	pd = QL
	goto nV
nW:
	base.MemoryCopy(m, pe, l0, i)
	goto nX
cy:
	r = Ap
	goto cz
cA:
	hJ = pf - (r+20)&-16
	hK = hJ + 4
	m.G0 = hJ
	if r != 0 {
		goto nY
	}
nZ:
	QN = 0
	*(*uint8)(unsafe.Add(a, uint32(hK+r))) = uint8(QN)
	L = hK
	pi = hJ
	pj = hK
	pk = hJ
	goto cB
nY:
	base.MemoryCopy(m, hK, au, r)
	goto nZ
cC:
	hM = e + 224
	Av = 128 - hL
	if uint32(Av) < uint32(i) {
		goto n0
	}
	cC = i
n1:
	if cC != 0 {
		goto n2
	}
n3:
	pl = cC + hL
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pl
	if uint32(pl) < 65 {
		goto aU
	}
	Aw = pl & -64
	m.StepsLeft = b - 1
	Fn2057(m, hM, Aw, y)
	a = m.M
	b = m.StepsLeft
	QO = *(*int32)(unsafe.Add(a, uint32(y)+40))
	pm = QO & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pm
	if pm == 0 {
		goto aU
	}
	base.MemoryCopy(m, hM, hM+Aw, pm)
aU:
	cD = G + cC
	aX = i - cC
	goto cD
n0:
	cC = Av
	goto n1
n2:
	base.MemoryCopy(m, hM+hL, G, cC)
	goto n3
E:
	pp = e + 224
	AD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hO != 0 {
		goto n4
	}
n5:
	pq = hO + AD
	if uint32(pq) < 64 {
		pr = pq
		goto aV
	}
	m.StepsLeft = b - 1
	Fn2057(m, pp, 64, y)
	a = m.M
	b = m.StepsLeft
	hP = pq + -64
	if hP == 0 {
		pr = hP
		goto aV
	}
	base.MemoryCopy(m, pp, e+288, hP)
	pr = hP
aV:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pr
	goto cG
n6:
	AC = hN
	hO = aX - (aX-1)&-64
	goto E
cE:
	if cD&3 == 0 {
		AA = aX & -64
		m.StepsLeft = b - 1
		Fn2057(m, cD, AA, y)
		a = m.M
		b = m.StepsLeft
		AB = cD + AA
		po = aX & 63
		goto cF
	}
	Ax = e + 224
	hN = cD
	pn = aX
n7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pn) < 65 {
		goto n6
	}
	Ay = 64
	base.MemoryCopy(m, Ax, hN, Ay)
	m.StepsLeft = b - 1
	Fn2057(m, Ax, Ay, y)
	a = m.M
	b = m.StepsLeft
	Az = -64
	hN = hN - Az
	pn = pn + Az
	goto n7
n4:
	base.MemoryCopy(m, pp+AD, AC, hO)
	goto n5
cH:
	hR = e + 224
	AE = 128 - hQ
	if uint32(AE) < uint32(r) {
		goto n8
	}
	cE = r
n9:
	if cE != 0 {
		goto oa
	}
ob:
	ps = cE + hQ
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = ps
	if uint32(ps) < 65 {
		goto aW
	}
	AF = ps & -64
	m.StepsLeft = b - 1
	Fn2057(m, hR, AF, y)
	a = m.M
	b = m.StepsLeft
	QP = *(*int32)(unsafe.Add(a, uint32(y)+40))
	pt = QP & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pt
	if pt == 0 {
		goto aW
	}
	base.MemoryCopy(m, hR, hR+AF, pt)
aW:
	cF = L + cE
	aY = r - cE
	goto cI
n8:
	cE = AE
	goto n9
oa:
	base.MemoryCopy(m, hR+hQ, L, cE)
	goto ob
F:
	pw = e + 224
	AM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hT != 0 {
		goto oc
	}
od:
	px = hT + AM
	if uint32(px) < 64 {
		py = px
		goto aX
	}
	m.StepsLeft = b - 1
	Fn2057(m, pw, 64, y)
	a = m.M
	b = m.StepsLeft
	hU = px + -64
	if hU == 0 {
		py = hU
		goto aX
	}
	base.MemoryCopy(m, pw, e+288, hU)
	py = hU
aX:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = py
	goto cL
oe:
	AL = hS
	hT = aY - (aY-1)&-64
	goto F
cJ:
	if cF&3 == 0 {
		AJ = aY & -64
		m.StepsLeft = b - 1
		Fn2057(m, cF, AJ, y)
		a = m.M
		b = m.StepsLeft
		AK = cF + AJ
		pv = aY & 63
		goto cK
	}
	AG = e + 224
	hS = cF
	pu = aY
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pu) < 65 {
		goto oe
	}
	AH = 64
	base.MemoryCopy(m, AG, hS, AH)
	m.StepsLeft = b - 1
	Fn2057(m, AG, AH, y)
	a = m.M
	b = m.StepsLeft
	AI = -64
	hS = hS - AI
	pu = pu + AI
	goto of
oc:
	base.MemoryCopy(m, pw+AM, AL, hT)
	goto od
cM:
	hW = e + 52
	AN = 128 - hV
	if uint32(AN) < uint32(i) {
		goto og
	}
	cG = i
oh:
	if cG != 0 {
		goto oi
	}
oj:
	pz = cG + hV
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pz
	if uint32(pz) < 65 {
		goto aY
	}
	AO = pz & -64
	m.StepsLeft = b - 1
	Fn2057(m, hW, AO, l)
	a = m.M
	b = m.StepsLeft
	QQ = *(*int32)(unsafe.Add(a, uint32(l)+40))
	pA = QQ & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pA
	if pA == 0 {
		goto aY
	}
	base.MemoryCopy(m, hW, hW+AO, pA)
aY:
	cH = G + cG
	aZ = i - cG
	goto cN
og:
	cG = AN
	goto oh
oi:
	base.MemoryCopy(m, hW+hV, G, cG)
	goto oj
G:
	pD = e + 52
	AV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if hY != 0 {
		goto ok
	}
ol:
	pE = hY + AV
	if uint32(pE) < 64 {
		pF = pE
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn2057(m, pD, 64, l)
	a = m.M
	b = m.StepsLeft
	hZ = pE + -64
	if hZ == 0 {
		pF = hZ
		goto aZ
	}
	base.MemoryCopy(m, pD, e+116, hZ)
	pF = hZ
aZ:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pF
	goto cQ
om:
	AU = hX
	hY = aZ - (aZ-1)&-64
	goto G
cO:
	if cH&3 == 0 {
		AS = aZ & -64
		m.StepsLeft = b - 1
		Fn2057(m, cH, AS, l)
		a = m.M
		b = m.StepsLeft
		AT = cH + AS
		pC = aZ & 63
		goto cP
	}
	AP = e + 52
	hX = cH
	pB = aZ
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pB) < 65 {
		goto om
	}
	AQ = 64
	base.MemoryCopy(m, AP, hX, AQ)
	m.StepsLeft = b - 1
	Fn2057(m, AP, AQ, l)
	a = m.M
	b = m.StepsLeft
	AR = -64
	hX = hX - AR
	pB = pB + AR
	goto on
ok:
	base.MemoryCopy(m, pD+AV, AU, hY)
	goto ol
cR:
	h1 = e + 52
	AW = 128 - h0
	if uint32(AW) < uint32(r) {
		goto oo
	}
	cI = r
op:
	if cI != 0 {
		goto oq
	}
or:
	pG = cI + h0
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pG
	if uint32(pG) < 65 {
		goto a0
	}
	AX = pG & -64
	m.StepsLeft = b - 1
	Fn2057(m, h1, AX, l)
	a = m.M
	b = m.StepsLeft
	QR = *(*int32)(unsafe.Add(a, uint32(l)+40))
	pH = QR & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pH
	if pH == 0 {
		goto a0
	}
	base.MemoryCopy(m, h1, h1+AX, pH)
a0:
	cJ = L + cI
	a0 = r - cI
	goto cS
oo:
	cI = AW
	goto op
oq:
	base.MemoryCopy(m, h1+h0, L, cI)
	goto or
H:
	pK = e + 52
	A4 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h3 != 0 {
		goto os
	}
ot:
	pL = h3 + A4
	if uint32(pL) < 64 {
		pM = pL
		goto a1
	}
	m.StepsLeft = b - 1
	Fn2057(m, pK, 64, l)
	a = m.M
	b = m.StepsLeft
	h4 = pL + -64
	if h4 == 0 {
		pM = h4
		goto a1
	}
	base.MemoryCopy(m, pK, e+116, h4)
	pM = h4
a1:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pM
	goto cV
ou:
	A3 = h2
	h3 = a0 - (a0-1)&-64
	goto H
cT:
	if cJ&3 == 0 {
		A1 = a0 & -64
		m.StepsLeft = b - 1
		Fn2057(m, cJ, A1, l)
		a = m.M
		b = m.StepsLeft
		A2 = cJ + A1
		pJ = a0 & 63
		goto cU
	}
	AY = e + 52
	h2 = cJ
	pI = a0
ov:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pI) < 65 {
		goto ou
	}
	AZ = 64
	base.MemoryCopy(m, AY, h2, AZ)
	m.StepsLeft = b - 1
	Fn2057(m, AY, AZ, l)
	a = m.M
	b = m.StepsLeft
	A0 = -64
	h2 = h2 - A0
	pI = pI + A0
	goto ov
os:
	base.MemoryCopy(m, pK+A4, A3, h3)
	goto ot
cW:
	h6 = e + 52
	A5 = 128 - h5
	if uint32(A5) < uint32(i) {
		goto ow
	}
	cK = i
ox:
	if cK != 0 {
		goto oy
	}
oz:
	pN = cK + h5
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pN
	if uint32(pN) < 65 {
		goto a2
	}
	A6 = pN & -64
	m.StepsLeft = b - 1
	Fn2057(m, h6, A6, l)
	a = m.M
	b = m.StepsLeft
	QS = *(*int32)(unsafe.Add(a, uint32(l)+40))
	pO = QS & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pO
	if pO == 0 {
		goto a2
	}
	base.MemoryCopy(m, h6, h6+A6, pO)
a2:
	cL = G + cK
	a1 = i - cK
	goto cX
ow:
	cK = A5
	goto ox
oy:
	base.MemoryCopy(m, h6+h5, G, cK)
	goto oz
I:
	pR = e + 52
	Bd = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h8 != 0 {
		goto oA
	}
oB:
	pS = h8 + Bd
	if uint32(pS) < 64 {
		pT = pS
		goto a3
	}
	m.StepsLeft = b - 1
	Fn2057(m, pR, 64, l)
	a = m.M
	b = m.StepsLeft
	h9 = pS + -64
	if h9 == 0 {
		pT = h9
		goto a3
	}
	base.MemoryCopy(m, pR, e+116, h9)
	pT = h9
a3:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pT
	goto c0
oC:
	Bc = h7
	h8 = a1 - (a1-1)&-64
	goto I
cY:
	if cL&3 == 0 {
		Ba = a1 & -64
		m.StepsLeft = b - 1
		Fn2057(m, cL, Ba, l)
		a = m.M
		b = m.StepsLeft
		Bb = cL + Ba
		pQ = a1 & 63
		goto cZ
	}
	A7 = e + 52
	h7 = cL
	pP = a1
oD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pP) < 65 {
		goto oC
	}
	A8 = 64
	base.MemoryCopy(m, A7, h7, A8)
	m.StepsLeft = b - 1
	Fn2057(m, A7, A8, l)
	a = m.M
	b = m.StepsLeft
	A9 = -64
	h7 = h7 - A9
	pP = pP + A9
	goto oD
oA:
	base.MemoryCopy(m, pR+Bd, Bc, h8)
	goto oB
c1:
	Bg = Bf + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = Bg
	ib = Bg
	goto c2
c3:
	ic = Bh
	goto c4
c5:
	base.MemoryCopy(m, pU+ia, int32(9623504), Bi)
	goto c6
c8:
	Bq = *(*int32)(unsafe.Add(a, uint32(l+en)))
	Br = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+en))) = base.I32_rotr(Bq&Br, int32(8)) | base.I32_rotr(Bq, int32(24))&Br
	en = en + 4
	goto c7
da:
	id = 32
	ah = e + 180
	ie = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if ie != 0 {
		goto oE
	}
	cN = g
	a2 = id
oF:
	if 64 <= uint32(a2) {
		goto oG
	}
	By = cN
	pY = a2
oH:
	if pY != 0 {
		Bz = By
		ii = pY
		goto a4
	}
oI:
	bY = bY - 32
	goto c9
oE:
	ig = e + 224
	Bs = 128 - ie
	if uint32(Bs) < uint32(id) {
		goto oJ
	}
	cM = id
oK:
	if cM != 0 {
		goto oL
	}
oM:
	pV = cM + ie
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = pV
	if uint32(pV) < 65 {
		goto a5
	}
	Bt = pV & -64
	m.StepsLeft = b - 1
	Fn2057(m, ig, Bt, ah)
	a = m.M
	b = m.StepsLeft
	QT = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	pW = QT & 63
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = pW
	if pW == 0 {
		goto a5
	}
	base.MemoryCopy(m, ig, ig+Bt, pW)
a5:
	cN = g + cM
	a2 = id - cM
	goto oF
oJ:
	cM = Bs
	goto oK
oL:
	base.MemoryCopy(m, ig+ie, g, cM)
	goto oM
a4:
	pZ = e + 224
	BA = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if ii != 0 {
		goto oN
	}
oO:
	p0 = ii + BA
	if uint32(p0) < 64 {
		p1 = p0
		goto a6
	}
	m.StepsLeft = b - 1
	Fn2057(m, pZ, 64, ah)
	a = m.M
	b = m.StepsLeft
	ij = p0 + -64
	if ij == 0 {
		p1 = ij
		goto a6
	}
	base.MemoryCopy(m, pZ, e+288, ij)
	p1 = ij
a6:
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = p1
	goto oI
oP:
	Bz = ih
	ii = a2 - (a2-1)&-64
	goto a4
oG:
	if cN&3 == 0 {
		Bx = a2 & -64
		m.StepsLeft = b - 1
		Fn2057(m, cN, Bx, ah)
		a = m.M
		b = m.StepsLeft
		By = cN + Bx
		pY = a2 & 63
		goto oH
	}
	Bu = e + 224
	ih = cN
	pX = a2
oQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pX) < 65 {
		goto oP
	}
	Bv = 64
	base.MemoryCopy(m, Bu, ih, Bv)
	m.StepsLeft = b - 1
	Fn2057(m, Bu, Bv, ah)
	a = m.M
	b = m.StepsLeft
	Bw = -64
	ih = ih - Bw
	pX = pX + Bw
	goto oQ
oN:
	base.MemoryCopy(m, pZ+BA, Bz, ii)
	goto oO
db:
	il = e + 224
	BB = 128 - ik
	if uint32(BB) < uint32(bY) {
		goto oR
	}
	cO = bY
oS:
	if cO != 0 {
		goto oT
	}
oU:
	p2 = cO + ik
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = p2
	if uint32(p2) < 65 {
		goto a7
	}
	BC = p2 & -64
	m.StepsLeft = b - 1
	Fn2057(m, il, BC, ai)
	a = m.M
	b = m.StepsLeft
	QU = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	p3 = QU & 63
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = p3
	if p3 == 0 {
		goto a7
	}
	base.MemoryCopy(m, il, il+BC, p3)
a7:
	cP = g + cO
	a3 = bY - cO
	goto dc
oR:
	cO = BB
	goto oS
oT:
	base.MemoryCopy(m, il+ik, g, cO)
	goto oU
J:
	p6 = e + 224
	BJ = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if in != 0 {
		goto oV
	}
oW:
	p7 = in + BJ
	if uint32(p7) < 64 {
		p8 = p7
		goto a8
	}
	m.StepsLeft = b - 1
	Fn2057(m, p6, 64, ai)
	a = m.M
	b = m.StepsLeft
	io = p7 + -64
	if io == 0 {
		p8 = io
		goto a8
	}
	base.MemoryCopy(m, p6, e+288, io)
	p8 = io
a8:
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = p8
	goto df
oX:
	BI = im
	in = a3 - (a3-1)&-64
	goto J
dd:
	if cP&3 == 0 {
		BG = a3 & -64
		m.StepsLeft = b - 1
		Fn2057(m, cP, BG, ai)
		a = m.M
		b = m.StepsLeft
		BH = cP + BG
		p5 = a3 & 63
		goto de
	}
	BD = e + 224
	im = cP
	p4 = a3
oY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p4) < 65 {
		goto oX
	}
	BE = 64
	base.MemoryCopy(m, BD, im, BE)
	m.StepsLeft = b - 1
	Fn2057(m, BD, BE, ai)
	a = m.M
	b = m.StepsLeft
	BF = -64
	im = im - BF
	p4 = p4 + BF
	goto oY
oV:
	base.MemoryCopy(m, p6+BJ, BI, in)
	goto oW
dh:
	if ip&1 != 0 {
		goto oZ
	}
	ak = e + 180
	iw = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iw != 0 {
		goto o0
	}
	cT = G
	a5 = i
o1:
	if 64 <= uint32(a5) {
		goto o2
	}
	BZ = cT
	qj = a5
o3:
	if qj != 0 {
		B0 = BZ
		iz = qj
		goto a9
	}
ba:
	ip = int32(uint32(ip) >> 1)
	goto dg
oZ:
	iq = 32
	aj = e + 180
	ir = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if ir != 0 {
		goto o4
	}
	cR = g
	a4 = iq
o5:
	if 64 <= uint32(a4) {
		goto o6
	}
	BQ = cR
	qc = a4
o7:
	if qc != 0 {
		BR = BQ
		iu = qc
		goto bb
	}
o8:
	goto ba
o4:
	is = e + 224
	BK = 128 - ir
	if uint32(BK) < uint32(iq) {
		goto o9
	}
	cQ = iq
pa:
	if cQ != 0 {
		goto pb
	}
pc:
	p9 = cQ + ir
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = p9
	if uint32(p9) < 65 {
		goto bc
	}
	BL = p9 & -64
	m.StepsLeft = b - 1
	Fn2057(m, is, BL, aj)
	a = m.M
	b = m.StepsLeft
	QV = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	qa = QV & 63
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = qa
	if qa == 0 {
		goto bc
	}
	base.MemoryCopy(m, is, is+BL, qa)
bc:
	cR = g + cQ
	a4 = iq - cQ
	goto o5
o9:
	cQ = BK
	goto pa
pb:
	base.MemoryCopy(m, is+ir, g, cQ)
	goto pc
bb:
	qd = e + 224
	BS = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if iu != 0 {
		goto pd
	}
pe:
	qe = iu + BS
	if uint32(qe) < 64 {
		qf = qe
		goto bd
	}
	m.StepsLeft = b - 1
	Fn2057(m, qd, 64, aj)
	a = m.M
	b = m.StepsLeft
	iv = qe + -64
	if iv == 0 {
		qf = iv
		goto bd
	}
	base.MemoryCopy(m, qd, e+288, iv)
	qf = iv
bd:
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = qf
	goto o8
pf:
	BR = it
	iu = a4 - (a4-1)&-64
	goto bb
o6:
	if cR&3 == 0 {
		BP = a4 & -64
		m.StepsLeft = b - 1
		Fn2057(m, cR, BP, aj)
		a = m.M
		b = m.StepsLeft
		BQ = cR + BP
		qc = a4 & 63
		goto o7
	}
	BM = e + 224
	it = cR
	qb = a4
pg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qb) < 65 {
		goto pf
	}
	BN = 64
	base.MemoryCopy(m, BM, it, BN)
	m.StepsLeft = b - 1
	Fn2057(m, BM, BN, aj)
	a = m.M
	b = m.StepsLeft
	BO = -64
	it = it - BO
	qb = qb + BO
	goto pg
pd:
	base.MemoryCopy(m, qd+BS, BR, iu)
	goto pe
o0:
	ix = e + 224
	BT = 128 - iw
	if uint32(BT) < uint32(i) {
		goto ph
	}
	cS = i
pi:
	if cS != 0 {
		goto pj
	}
pk:
	qg = cS + iw
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qg
	if uint32(qg) < 65 {
		goto be
	}
	BU = qg & -64
	m.StepsLeft = b - 1
	Fn2057(m, ix, BU, ak)
	a = m.M
	b = m.StepsLeft
	QW = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	qh = QW & 63
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qh
	if qh == 0 {
		goto be
	}
	base.MemoryCopy(m, ix, ix+BU, qh)
be:
	cT = G + cS
	a5 = i - cS
	goto o1
ph:
	cS = BT
	goto pi
pj:
	base.MemoryCopy(m, ix+iw, G, cS)
	goto pk
a9:
	qk = e + 224
	B1 = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iz != 0 {
		goto pl
	}
pm:
	ql = iz + B1
	if uint32(ql) < 64 {
		qm = ql
		goto bf
	}
	m.StepsLeft = b - 1
	Fn2057(m, qk, 64, ak)
	a = m.M
	b = m.StepsLeft
	iA = ql + -64
	if iA == 0 {
		qm = iA
		goto bf
	}
	base.MemoryCopy(m, qk, e+288, iA)
	qm = iA
bf:
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qm
	goto ba
pn:
	B0 = iy
	iz = a5 - (a5-1)&-64
	goto a9
o2:
	if cT&3 == 0 {
		BY = a5 & -64
		m.StepsLeft = b - 1
		Fn2057(m, cT, BY, ak)
		a = m.M
		b = m.StepsLeft
		BZ = cT + BY
		qj = a5 & 63
		goto o3
	}
	BV = e + 224
	iy = cT
	qi = a5
po:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qi) < 65 {
		goto pn
	}
	BW = 64
	base.MemoryCopy(m, BV, iy, BW)
	m.StepsLeft = b - 1
	Fn2057(m, BV, BW, ak)
	a = m.M
	b = m.StepsLeft
	BX = -64
	iy = iy - BX
	qi = qi + BX
	goto po
pl:
	base.MemoryCopy(m, qk+B1, B0, iz)
	goto pm
di:
	B4 = B3 + 1
	*(*int32)(unsafe.Add(a, uint32(bZ)+36)) = B4
	iC = B4
	goto dj
dk:
	iD = B5
	goto dl
dm:
	base.MemoryCopy(m, qn+iB, int32(9623504), B6)
	goto dn
dp:
	Ce = *(*int32)(unsafe.Add(a, uint32(bZ+eo)))
	Cf = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eo))) = base.I32_rotr(Ce&Cf, int32(8)) | base.I32_rotr(Ce, int32(24))&Cf
	eo = eo + 4
	goto do
dr:
	al = e + 8
	iE = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iE != 0 {
		goto pp
	}
	cV = G
	a6 = i
pq:
	if 64 <= uint32(a6) {
		goto pr
	}
	Cm = cV
	qs = a6
ps:
	if qs != 0 {
		Cn = Cm
		iH = qs
		goto bg
	}
pt:
	qo = qo - 1
	goto dq
pp:
	iF = e + 52
	Cg = 128 - iE
	if uint32(Cg) < uint32(i) {
		goto pu
	}
	cU = i
pv:
	if cU != 0 {
		goto pw
	}
px:
	qp = cU + iE
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qp
	if uint32(qp) < 65 {
		goto bh
	}
	Ch = qp & -64
	m.StepsLeft = b - 1
	Fn2057(m, iF, Ch, al)
	a = m.M
	b = m.StepsLeft
	QX = *(*int32)(unsafe.Add(a, uint32(al)+40))
	qq = QX & 63
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qq
	if qq == 0 {
		goto bh
	}
	base.MemoryCopy(m, iF, iF+Ch, qq)
bh:
	cV = G + cU
	a6 = i - cU
	goto pq
pu:
	cU = Cg
	goto pv
pw:
	base.MemoryCopy(m, iF+iE, G, cU)
	goto px
bg:
	qt = e + 52
	Co = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iH != 0 {
		goto py
	}
pz:
	qu = iH + Co
	if uint32(qu) < 64 {
		qv = qu
		goto bi
	}
	m.StepsLeft = b - 1
	Fn2057(m, qt, 64, al)
	a = m.M
	b = m.StepsLeft
	iI = qu + -64
	if iI == 0 {
		qv = iI
		goto bi
	}
	base.MemoryCopy(m, qt, e+116, iI)
	qv = iI
bi:
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qv
	goto pt
pA:
	Cn = iG
	iH = a6 - (a6-1)&-64
	goto bg
pr:
	if cV&3 == 0 {
		Cl = a6 & -64
		m.StepsLeft = b - 1
		Fn2057(m, cV, Cl, al)
		a = m.M
		b = m.StepsLeft
		Cm = cV + Cl
		qs = a6 & 63
		goto ps
	}
	Ci = e + 52
	iG = cV
	qr = a6
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qr) < 65 {
		goto pA
	}
	Cj = 64
	base.MemoryCopy(m, Ci, iG, Cj)
	m.StepsLeft = b - 1
	Fn2057(m, Ci, Cj, al)
	a = m.M
	b = m.StepsLeft
	Ck = -64
	iG = iG - Ck
	qr = qr + Ck
	goto pB
py:
	base.MemoryCopy(m, qt+Co, Cn, iH)
	goto pz
ds:
	Cr = Cq + 1
	*(*int32)(unsafe.Add(a, uint32(b1)+36)) = Cr
	iK = Cr
	goto dt
du:
	iL = Cs
	goto dv
dw:
	base.MemoryCopy(m, qw+iJ, int32(9623504), Ct)
	goto dx
dz:
	CB = *(*int32)(unsafe.Add(a, uint32(b1+ep)))
	CC = 16711935
	*(*int32)(unsafe.Add(a, uint32(av+ep))) = base.I32_rotr(CB&CC, int32(8)) | base.I32_rotr(CB, int32(24))&CC
	ep = ep + 4
	goto dy
dA:
	m.StepsLeft = b - 1
	QY = Fn5014(m, i)
	a = m.M
	b = m.StepsLeft
	QZ = m.ExcPending
	if QZ != 0 {
		goto a
	}
	CD = pi
	I = QY
	goto dB
dD:
	Wb = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(b3)+24)) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(b3)+16)) = Wc
	Wd = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b3))) = We
	CE = 32
	b3 = b3 + CE
	eq = eq - CE
	goto dC
dE:
	base.MemoryCopy(m, b3, av, eq)
	goto dF
dH:
	am = e + 8
	iM = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iM != 0 {
		goto pC
	}
	cX = L
	a7 = r
pD:
	if 64 <= uint32(a7) {
		goto pE
	}
	CM = cX
	qC = a7
pF:
	if qC != 0 {
		CN = CM
		iP = qC
		goto bj
	}
pG:
	qy = qy + 1
	goto dG
pC:
	iN = e + 52
	CG = 128 - iM
	if uint32(CG) < uint32(r) {
		goto pH
	}
	cW = r
pI:
	if cW != 0 {
		goto pJ
	}
pK:
	qz = cW + iM
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qz
	if uint32(qz) < 65 {
		goto bk
	}
	CH = qz & -64
	m.StepsLeft = b - 1
	Fn2057(m, iN, CH, am)
	a = m.M
	b = m.StepsLeft
	Q1 = *(*int32)(unsafe.Add(a, uint32(am)+40))
	qA = Q1 & 63
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qA
	if qA == 0 {
		goto bk
	}
	base.MemoryCopy(m, iN, iN+CH, qA)
bk:
	cX = L + cW
	a7 = r - cW
	goto pD
pH:
	cW = CG
	goto pI
pJ:
	base.MemoryCopy(m, iN+iM, L, cW)
	goto pK
bj:
	qD = e + 52
	CO = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iP != 0 {
		goto pL
	}
pM:
	qE = iP + CO
	if uint32(qE) < 64 {
		qF = qE
		goto bl
	}
	m.StepsLeft = b - 1
	Fn2057(m, qD, 64, am)
	a = m.M
	b = m.StepsLeft
	iQ = qE + -64
	if iQ == 0 {
		qF = iQ
		goto bl
	}
	base.MemoryCopy(m, qD, e+116, iQ)
	qF = iQ
bl:
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qF
	goto pG
pN:
	CN = iO
	iP = a7 - (a7-1)&-64
	goto bj
pE:
	if cX&3 == 0 {
		CL = a7 & -64
		m.StepsLeft = b - 1
		Fn2057(m, cX, CL, am)
		a = m.M
		b = m.StepsLeft
		CM = cX + CL
		qC = a7 & 63
		goto pF
	}
	CI = e + 52
	iO = cX
	qB = a7
pO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qB) < 65 {
		goto pN
	}
	CJ = 64
	base.MemoryCopy(m, CI, iO, CJ)
	m.StepsLeft = b - 1
	Fn2057(m, CI, CJ, am)
	a = m.M
	b = m.StepsLeft
	CK = -64
	iO = iO - CK
	qB = qB + CK
	goto pO
pL:
	base.MemoryCopy(m, qD+CO, CN, iP)
	goto pM
dI:
	CR = CQ + 1
	*(*int32)(unsafe.Add(a, uint32(b4)+36)) = CR
	iS = CR
	goto dJ
dK:
	iT = CS
	goto dL
dM:
	base.MemoryCopy(m, qG+iR, int32(9623504), CT)
	goto dN
dP:
	C1 = *(*int32)(unsafe.Add(a, uint32(b4+er)))
	C2 = 16711935
	*(*int32)(unsafe.Add(a, uint32(av+er))) = base.I32_rotr(C1&C2, int32(8)) | base.I32_rotr(C1, int32(24))&C2
	er = er + 4
	goto dO
dQ:
	base.MemoryCopy(m, cY, av, r)
	goto dR
dT:
	Q2 = base.I32_div_u_s(a8, int32(7))
	C3 = 3
	Q3 = base.I32_div_u_s(a8, C3)
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	C4 = a8 & 1
	if C4 != 0 {
		goto pP
	}
	iZ = 32
	ao = e + 180
	i0 = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i0 != 0 {
		goto pQ
	}
	c2 = g
	ba = iZ
pR:
	if 64 <= uint32(ba) {
		goto pS
	}
	Dk = c2
	qR = ba
pT:
	if qR != 0 {
		Dl = Dk
		i3 = qR
		goto bm
	}
bn:
	if a8 != Q3*C3 {
		goto pU
	}
pV:
	if Q2*7 != a8 {
		goto pW
	}
pX:
	if C4 != 0 {
		goto pY
	}
	as = e + 180
	jl = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jl != 0 {
		goto pZ
	}
	da = I
	be = i
p0:
	if 64 <= uint32(be) {
		goto p1
	}
	DU = da
	rj = be
p2:
	if rj != 0 {
		DV = DU
		jo = rj
		goto bo
	}
bp:
	b6 = e + 180
	DX = *(*int32)(unsafe.Add(a, uint32(b6)+32))
	jq = *(*int32)(unsafe.Add(a, uint32(b6)+40))
	b7 = DX + jq
	*(*int32)(unsafe.Add(a, uint32(b6)+32)) = b7
	DY = *(*int32)(unsafe.Add(a, uint32(b6)+36))
	if uint32(b7) < uint32(DX) {
		goto p3
	}
	jr = DY
p4:
	rn = e + 224
	D0 = 56
	if uint32(jq) < uint32(D0) {
		goto p5
	}
	js = 120
p6:
	D1 = js - jq
	if D1 != 0 {
		goto p7
	}
p8:
	D2 = rn + js
	D3 = 5
	D4 = 65280
	D5 = 11
	D6 = 16711680
	*(*int32)(unsafe.Add(a, uint32(D2)+4)) = int32(uint32(b7)>>21)&255 | (int32(uint32(b7)>>(uint(D3)%32))&D4 | (b7<<(uint(D5)%32)&D6 | b7<<27))
	D7 = jr << 3
	D8 = 24
	*(*int32)(unsafe.Add(a, uint32(D2))) = int32(uint32(jr)>>(uint(D3)%32))&D4 | (jr<<(uint(D5)%32)&D6 | (D7|int32(uint32(b7)>>29))<<(uint(D8)%32)) | int32(uint32(D7)>>(uint(D8)%32))
	m.StepsLeft = b - 1
	Fn2057(m, rn, js+8, b6)
	a = m.M
	b = m.StepsLeft
	es = 0
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if es != 32 {
		goto qa
	}
	a8 = a8 + 1
	goto dS
pP:
	an = e + 180
	iU = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iU != 0 {
		goto qb
	}
	c0 = I
	a9 = i
qc:
	if 64 <= uint32(a9) {
		goto qd
	}
	Db = c0
	qK = a9
qe:
	if qK != 0 {
		Dc = Db
		iX = qK
		goto bq
	}
qf:
	goto bn
qb:
	iV = e + 224
	C5 = 128 - iU
	if uint32(C5) < uint32(i) {
		goto qg
	}
	cZ = i
qh:
	if cZ != 0 {
		goto qi
	}
qj:
	qH = cZ + iU
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = qH
	if uint32(qH) < 65 {
		goto br
	}
	C6 = qH & -64
	m.StepsLeft = b - 1
	Fn2057(m, iV, C6, an)
	a = m.M
	b = m.StepsLeft
	Q4 = *(*int32)(unsafe.Add(a, uint32(an)+40))
	qI = Q4 & 63
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = qI
	if qI == 0 {
		goto br
	}
	base.MemoryCopy(m, iV, iV+C6, qI)
br:
	c0 = I + cZ
	a9 = i - cZ
	goto qc
qg:
	cZ = C5
	goto qh
qi:
	base.MemoryCopy(m, iV+iU, I, cZ)
	goto qj
bq:
	qL = e + 224
	Dd = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iX != 0 {
		goto qk
	}
ql:
	qM = iX + Dd
	if uint32(qM) < 64 {
		qN = qM
		goto bs
	}
	m.StepsLeft = b - 1
	Fn2057(m, qL, 64, an)
	a = m.M
	b = m.StepsLeft
	iY = qM + -64
	if iY == 0 {
		qN = iY
		goto bs
	}
	base.MemoryCopy(m, qL, e+288, iY)
	qN = iY
bs:
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = qN
	goto qf
qm:
	Dc = iW
	iX = a9 - (a9-1)&-64
	goto bq
qd:
	if c0&3 == 0 {
		Da = a9 & -64
		m.StepsLeft = b - 1
		Fn2057(m, c0, Da, an)
		a = m.M
		b = m.StepsLeft
		Db = c0 + Da
		qK = a9 & 63
		goto qe
	}
	C7 = e + 224
	iW = c0
	qJ = a9
qn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qJ) < 65 {
		goto qm
	}
	C8 = 64
	base.MemoryCopy(m, C7, iW, C8)
	m.StepsLeft = b - 1
	Fn2057(m, C7, C8, an)
	a = m.M
	b = m.StepsLeft
	C9 = -64
	iW = iW - C9
	qJ = qJ + C9
	goto qn
qk:
	base.MemoryCopy(m, qL+Dd, Dc, iX)
	goto ql
pQ:
	i1 = e + 224
	De = 128 - i0
	if uint32(De) < uint32(iZ) {
		goto qo
	}
	c1 = iZ
qp:
	if c1 != 0 {
		goto qq
	}
qr:
	qO = c1 + i0
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = qO
	if uint32(qO) < 65 {
		goto bt
	}
	Df = qO & -64
	m.StepsLeft = b - 1
	Fn2057(m, i1, Df, ao)
	a = m.M
	b = m.StepsLeft
	Q5 = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	qP = Q5 & 63
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = qP
	if qP == 0 {
		goto bt
	}
	base.MemoryCopy(m, i1, i1+Df, qP)
bt:
	c2 = g + c1
	ba = iZ - c1
	goto pR
qo:
	c1 = De
	goto qp
qq:
	base.MemoryCopy(m, i1+i0, g, c1)
	goto qr
bm:
	qS = e + 224
	Dm = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i3 != 0 {
		goto qs
	}
qt:
	qT = i3 + Dm
	if uint32(qT) < 64 {
		qU = qT
		goto bu
	}
	m.StepsLeft = b - 1
	Fn2057(m, qS, 64, ao)
	a = m.M
	b = m.StepsLeft
	i4 = qT + -64
	if i4 == 0 {
		qU = i4
		goto bu
	}
	base.MemoryCopy(m, qS, e+288, i4)
	qU = i4
bu:
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = qU
	goto bn
qu:
	Dl = i2
	i3 = ba - (ba-1)&-64
	goto bm
pS:
	if c2&3 == 0 {
		Dj = ba & -64
		m.StepsLeft = b - 1
		Fn2057(m, c2, Dj, ao)
		a = m.M
		b = m.StepsLeft
		Dk = c2 + Dj
		qR = ba & 63
		goto pT
	}
	Dg = e + 224
	i2 = c2
	qQ = ba
qv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qQ) < 65 {
		goto qu
	}
	Dh = 64
	base.MemoryCopy(m, Dg, i2, Dh)
	m.StepsLeft = b - 1
	Fn2057(m, Dg, Dh, ao)
	a = m.M
	b = m.StepsLeft
	Di = -64
	i2 = i2 - Di
	qQ = qQ + Di
	goto qv
qs:
	base.MemoryCopy(m, qS+Dm, Dl, i3)
	goto qt
pU:
	ap = e + 180
	i5 = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if i5 != 0 {
		goto qw
	}
	c4 = cY
	bb = r
qx:
	if 64 <= uint32(bb) {
		goto qy
	}
	Dt = c4
	qY = bb
qz:
	if qY != 0 {
		Du = Dt
		i8 = qY
		goto bv
	}
qA:
	goto pV
qw:
	i6 = e + 224
	Dn = 128 - i5
	if uint32(Dn) < uint32(r) {
		goto qB
	}
	c3 = r
qC:
	if c3 != 0 {
		goto qD
	}
qE:
	qV = c3 + i5
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = qV
	if uint32(qV) < 65 {
		goto bw
	}
	Do = qV & -64
	m.StepsLeft = b - 1
	Fn2057(m, i6, Do, ap)
	a = m.M
	b = m.StepsLeft
	Q6 = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	qW = Q6 & 63
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = qW
	if qW == 0 {
		goto bw
	}
	base.MemoryCopy(m, i6, i6+Do, qW)
bw:
	c4 = cY + c3
	bb = r - c3
	goto qx
qB:
	c3 = Dn
	goto qC
qD:
	base.MemoryCopy(m, i6+i5, cY, c3)
	goto qE
bv:
	qZ = e + 224
	Dv = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if i8 != 0 {
		goto qF
	}
qG:
	q0 = i8 + Dv
	if uint32(q0) < 64 {
		q1 = q0
		goto bx
	}
	m.StepsLeft = b - 1
	Fn2057(m, qZ, 64, ap)
	a = m.M
	b = m.StepsLeft
	i9 = q0 + -64
	if i9 == 0 {
		q1 = i9
		goto bx
	}
	base.MemoryCopy(m, qZ, e+288, i9)
	q1 = i9
bx:
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = q1
	goto qA
qH:
	Du = i7
	i8 = bb - (bb-1)&-64
	goto bv
qy:
	if c4&3 == 0 {
		Ds = bb & -64
		m.StepsLeft = b - 1
		Fn2057(m, c4, Ds, ap)
		a = m.M
		b = m.StepsLeft
		Dt = c4 + Ds
		qY = bb & 63
		goto qz
	}
	Dp = e + 224
	i7 = c4
	qX = bb
qI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qX) < 65 {
		goto qH
	}
	Dq = 64
	base.MemoryCopy(m, Dp, i7, Dq)
	m.StepsLeft = b - 1
	Fn2057(m, Dp, Dq, ap)
	a = m.M
	b = m.StepsLeft
	Dr = -64
	i7 = i7 - Dr
	qX = qX + Dr
	goto qI
qF:
	base.MemoryCopy(m, qZ+Dv, Du, i8)
	goto qG
pW:
	aq = e + 180
	ja = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if ja != 0 {
		goto qJ
	}
	c6 = I
	bc = i
qK:
	if 64 <= uint32(bc) {
		goto qL
	}
	DC = c6
	q5 = bc
qM:
	if q5 != 0 {
		DD = DC
		jd = q5
		goto by
	}
qN:
	goto pX
qJ:
	jb = e + 224
	Dw = 128 - ja
	if uint32(Dw) < uint32(i) {
		goto qO
	}
	c5 = i
qP:
	if c5 != 0 {
		goto qQ
	}
qR:
	q2 = c5 + ja
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = q2
	if uint32(q2) < 65 {
		goto bz
	}
	Dx = q2 & -64
	m.StepsLeft = b - 1
	Fn2057(m, jb, Dx, aq)
	a = m.M
	b = m.StepsLeft
	Q7 = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	q3 = Q7 & 63
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = q3
	if q3 == 0 {
		goto bz
	}
	base.MemoryCopy(m, jb, jb+Dx, q3)
bz:
	c6 = I + c5
	bc = i - c5
	goto qK
qO:
	c5 = Dw
	goto qP
qQ:
	base.MemoryCopy(m, jb+ja, I, c5)
	goto qR
by:
	q6 = e + 224
	DE = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if jd != 0 {
		goto qS
	}
qT:
	q7 = jd + DE
	if uint32(q7) < 64 {
		q8 = q7
		goto bA
	}
	m.StepsLeft = b - 1
	Fn2057(m, q6, 64, aq)
	a = m.M
	b = m.StepsLeft
	je = q7 + -64
	if je == 0 {
		q8 = je
		goto bA
	}
	base.MemoryCopy(m, q6, e+288, je)
	q8 = je
bA:
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = q8
	goto qN
qU:
	DD = jc
	jd = bc - (bc-1)&-64
	goto by
qL:
	if c6&3 == 0 {
		DB = bc & -64
		m.StepsLeft = b - 1
		Fn2057(m, c6, DB, aq)
		a = m.M
		b = m.StepsLeft
		DC = c6 + DB
		q5 = bc & 63
		goto qM
	}
	Dy = e + 224
	jc = c6
	q4 = bc
qV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q4) < 65 {
		goto qU
	}
	Dz = 64
	base.MemoryCopy(m, Dy, jc, Dz)
	m.StepsLeft = b - 1
	Fn2057(m, Dy, Dz, aq)
	a = m.M
	b = m.StepsLeft
	DA = -64
	jc = jc - DA
	q4 = q4 + DA
	goto qV
qS:
	base.MemoryCopy(m, q6+DE, DD, jd)
	goto qT
pY:
	jf = 32
	ar = e + 180
	jg = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jg != 0 {
		goto qW
	}
	c8 = g
	bd = jf
qX:
	if 64 <= uint32(bd) {
		goto qY
	}
	DL = c8
	rc = bd
qZ:
	if rc != 0 {
		DM = DL
		jj = rc
		goto bB
	}
q0:
	goto bp
qW:
	jh = e + 224
	DF = 128 - jg
	if uint32(DF) < uint32(jf) {
		goto q1
	}
	c7 = jf
q2:
	if c7 != 0 {
		goto q3
	}
q4:
	q9 = c7 + jg
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = q9
	if uint32(q9) < 65 {
		goto bC
	}
	DG = q9 & -64
	m.StepsLeft = b - 1
	Fn2057(m, jh, DG, ar)
	a = m.M
	b = m.StepsLeft
	Q8 = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	ra = Q8 & 63
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = ra
	if ra == 0 {
		goto bC
	}
	base.MemoryCopy(m, jh, jh+DG, ra)
bC:
	c8 = g + c7
	bd = jf - c7
	goto qX
q1:
	c7 = DF
	goto q2
q3:
	base.MemoryCopy(m, jh+jg, g, c7)
	goto q4
bB:
	rd = e + 224
	DN = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jj != 0 {
		goto q5
	}
q6:
	re = jj + DN
	if uint32(re) < 64 {
		rf = re
		goto bD
	}
	m.StepsLeft = b - 1
	Fn2057(m, rd, 64, ar)
	a = m.M
	b = m.StepsLeft
	jk = re + -64
	if jk == 0 {
		rf = jk
		goto bD
	}
	base.MemoryCopy(m, rd, e+288, jk)
	rf = jk
bD:
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = rf
	goto q0
q7:
	DM = ji
	jj = bd - (bd-1)&-64
	goto bB
qY:
	if c8&3 == 0 {
		DK = bd & -64
		m.StepsLeft = b - 1
		Fn2057(m, c8, DK, ar)
		a = m.M
		b = m.StepsLeft
		DL = c8 + DK
		rc = bd & 63
		goto qZ
	}
	DH = e + 224
	ji = c8
	rb = bd
q8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rb) < 65 {
		goto q7
	}
	DI = 64
	base.MemoryCopy(m, DH, ji, DI)
	m.StepsLeft = b - 1
	Fn2057(m, DH, DI, ar)
	a = m.M
	b = m.StepsLeft
	DJ = -64
	ji = ji - DJ
	rb = rb + DJ
	goto q8
q5:
	base.MemoryCopy(m, rd+DN, DM, jj)
	goto q6
pZ:
	jm = e + 224
	DO = 128 - jl
	if uint32(DO) < uint32(i) {
		goto q9
	}
	c9 = i
ra:
	if c9 != 0 {
		goto rb
	}
rc:
	rg = c9 + jl
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rg
	if uint32(rg) < 65 {
		goto bE
	}
	DP = rg & -64
	m.StepsLeft = b - 1
	Fn2057(m, jm, DP, as)
	a = m.M
	b = m.StepsLeft
	Q9 = *(*int32)(unsafe.Add(a, uint32(as)+40))
	rh = Q9 & 63
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rh
	if rh == 0 {
		goto bE
	}
	base.MemoryCopy(m, jm, jm+DP, rh)
bE:
	da = I + c9
	be = i - c9
	goto p0
q9:
	c9 = DO
	goto ra
rb:
	base.MemoryCopy(m, jm+jl, I, c9)
	goto rc
bo:
	rk = e + 224
	DW = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jo != 0 {
		goto rd
	}
re:
	rl = jo + DW
	if uint32(rl) < 64 {
		rm = rl
		goto bF
	}
	m.StepsLeft = b - 1
	Fn2057(m, rk, 64, as)
	a = m.M
	b = m.StepsLeft
	jp = rl + -64
	if jp == 0 {
		rm = jp
		goto bF
	}
	base.MemoryCopy(m, rk, e+288, jp)
	rm = jp
bF:
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rm
	goto bp
rf:
	DV = jn
	jo = be - (be-1)&-64
	goto bo
p1:
	if da&3 == 0 {
		DT = be & -64
		m.StepsLeft = b - 1
		Fn2057(m, da, DT, as)
		a = m.M
		b = m.StepsLeft
		DU = da + DT
		rj = be & 63
		goto p2
	}
	DQ = e + 224
	jn = da
	ri = be
rg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ri) < 65 {
		goto rf
	}
	DR = 64
	base.MemoryCopy(m, DQ, jn, DR)
	m.StepsLeft = b - 1
	Fn2057(m, DQ, DR, as)
	a = m.M
	b = m.StepsLeft
	DS = -64
	jn = jn - DS
	ri = ri + DS
	goto rg
rd:
	base.MemoryCopy(m, rk+DW, DV, jo)
	goto re
p3:
	DZ = DY + 1
	*(*int32)(unsafe.Add(a, uint32(b6)+36)) = DZ
	jr = DZ
	goto p4
p5:
	js = D0
	goto p6
p7:
	base.MemoryCopy(m, rn+jq, int32(9623504), D1)
	goto p8
qa:
	D9 = *(*int32)(unsafe.Add(a, uint32(b6+es)))
	Ea = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+es))) = base.I32_rotr(D9&Ea, int32(8)) | base.I32_rotr(D9, int32(24))&Ea
	es = es + 4
	goto p9
dU:
	Ed = Ec
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o5
	*(*int32)(unsafe.Add(a, uint32(e))) = 9623173
	Ee = 120
	m.StepsLeft = b - 1
	Ef = Fn885(m, rp, Ee, 8932108, e)
	a = m.M
	b = m.StepsLeft
	Rb = m.ExcPending
	if Rb != 0 {
		goto a
	}
	jt = Ee - Ef
	Eg = rp + Ef
	goto dX
dY:
	rq = jt
	goto dZ
d0:
	et = rq
	goto d1
d2:
	Ej = Ei
	goto d3
d4:
	Rd = 36
	*(*uint8)(unsafe.Add(a, uint32(rr))) = uint8(Rd)
	Ek = 1
	El = rr + Ek
	Em = rs - Ek
	goto d5
d7:
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(rt&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(ju))) = uint8(Rh)
	Ep = 1
	ju = ju + Ep
	rt = int32(uint32(rt) >> 6)
	jv = jv - Ep
	goto d6
d9:
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(ru&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(Rl)
	Es = 1
	jw = jw + Es
	jx = jx - Es
	ru = int32(uint32(ru) >> 6)
	goto d8
eb:
	ry = 1
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(rw&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(Rp)
	jy = jy + ry
	rv = rv - ry
	jz = jz - ry
	rw = int32(uint32(rw) >> 6)
	goto ea
ed:
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(rz&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jA))) = uint8(Rt)
	Ev = 1
	jA = jA + Ev
	jB = jB - Ev
	rz = int32(uint32(rz) >> 6)
	goto ec
ef:
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(rA&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jC))) = uint8(Rx)
	Ey = 1
	jC = jC + Ey
	jD = jD - Ey
	rA = int32(uint32(rA) >> 6)
	goto ee
eh:
	rE = 1
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(rC&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jE))) = uint8(RB)
	jE = jE + rE
	rB = rB - rE
	jF = jF - rE
	rC = int32(uint32(rC) >> 6)
	goto eg
ej:
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(rF&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jG))) = uint8(RF)
	EB = 1
	jG = jG + EB
	jH = jH - EB
	rF = int32(uint32(rF) >> 6)
	goto ei
el:
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(rG&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jI))) = uint8(RJ)
	EE = 1
	jI = jI + EE
	jJ = jJ - EE
	rG = int32(uint32(rG) >> 6)
	goto ek
en:
	rK = 1
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(rI&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jK))) = uint8(RN)
	jK = jK + rK
	rH = rH - rK
	jL = jL - rK
	rI = int32(uint32(rI) >> 6)
	goto em
ep:
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(rL&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(RR)
	EH = 1
	jM = jM + EH
	jN = jN - EH
	rL = int32(uint32(rL) >> 6)
	goto eo
er:
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(rM&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(RT)
	EK = 1
	jO = jO + EK
	rM = int32(uint32(rM) >> 6)
	jP = jP - EK
	goto eq
es:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
	rN = EL
	goto et
eu:
	EO = EN + 1
	*(*int32)(unsafe.Add(a, uint32(bf)+36)) = EO
	jR = EO
	goto ev
ew:
	jS = EP
	goto ex
ey:
	base.MemoryCopy(m, rO+jQ, int32(9623504), EQ)
	goto ez
eB:
	EY = *(*int32)(unsafe.Add(a, uint32(bf+eu)))
	EZ = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eu))) = base.I32_rotr(EY&EZ, int32(8)) | base.I32_rotr(EY, int32(24))&EZ
	eu = eu + 4
	goto eA
eC:
	base.MemoryFill(m, I, int32(0), i)
	goto eD
eE:
	base.MemoryFill(m, cY, int32(0), r)
	goto eF
eG:
	if i != 0 {
		goto rh
	}
ri:
	goto eH
rh:
	base.MemoryFill(m, pg, int32(0), i)
	goto ri
eI:
	if r != 0 {
		goto rj
	}
rk:
	goto eJ
rj:
	base.MemoryFill(m, pj, int32(0), r)
	goto rk
eK:
	m.StepsLeft = b - 1
	Fn4966(m, ph)
	a = m.M
	b = m.StepsLeft
	RV = m.ExcPending
	if RV != 0 {
		goto a
	}
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn4966(m, pk)
	a = m.M
	b = m.StepsLeft
	RW = m.ExcPending
	if RW != 0 {
		goto a
	}
	goto eN
eO:
	base.MemoryFill(m, aV, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4966(m, aV)
	a = m.M
	b = m.StepsLeft
	RY = m.ExcPending
	if RY != 0 {
		goto a
	}
	A = p
	goto b
eP:
	base.MemoryCopy(m, E2, aV, ev)
	goto eQ
bX:
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(z)+322)) = uint8(E5)
	R9 = int32(*(*uint8)(unsafe.Add(a, uint32(E5)+uint32(_consts[53]))))
	Sa = *(*int32)(unsafe.Add(a, uint32(R9&1<<2)+uint32(_consts[54])))
	E6 = Sa
	goto bY
b0:
	rU = 1
	Fc = E9 - rU
	if Fc != 0 {
		rS = rS + rU
		rT = rT + rU
		E9 = Fc
		goto bZ
	}
	Fd = 0
	goto b1
b3:
	rX = 1
	Fh = Fe - rX
	if Fh != 0 {
		rV = rV + rX
		rW = rW + rX
		Fe = Fh
		goto b2
	}
	Fi = 0
	goto b4
b6:
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = 0
	r1 = 0
	jW = r1
	dc = Fl
	r2 = r1
	r3 = r1
	r4 = r0
rl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jW == 4 {
		r5 = jU << 2
		Fu = *(*int32)(unsafe.Add(a, uint32(db+8)))
		*(*int32)(unsafe.Add(a, uint32(Fk+r5))) = Fu
		Sf = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[55])))
		*(*int32)(unsafe.Add(a, uint32(jT+r5))) = Fu ^ Sf
		Fl = dc
		jU = jU + 1
		jV = r2 ^ r3 | jV
		r0 = r4
		goto b5
	}
	Fm = 8
	Fn = r3 << (uint(Fm) % 32)
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = Fn
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	Fo = Fn | Sd
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = Fo
	Fp = r2 << (uint(Fm) % 32)
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = Fp
	Fq = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	Fr = Fp | Fq
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = Fr
	Se = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if Se != 0 {
		goto rm
	}
	Fs = Fj
rn:
	if jW != 0 {
		goto ro
	}
	Ft = 0
rp:
	jW = jW + 1
	dc = Fs
	r2 = Fr
	r3 = Fo
	r4 = Ft | r4
	goto rl
rm:
	Fs = dc + 1
	goto rn
ro:
	Ft = Fq & 128
	goto rp
b8:
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = 0
	r9 = 0
	jZ = r9
	de = Fx
	sa = r9
	sb = r9
	sc = r8
rq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jZ == 4 {
		sd = jX << 2
		FG = *(*int32)(unsafe.Add(a, uint32(dd+8)))
		*(*int32)(unsafe.Add(a, uint32(Fw+sd))) = FG
		Sk = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[55])))
		*(*int32)(unsafe.Add(a, uint32(z+sd))) = FG ^ Sk
		Fx = de
		jX = jX + 1
		jY = sa ^ sb | jY
		r8 = sc
		goto b7
	}
	Fy = 8
	Fz = sb << (uint(Fy) % 32)
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = Fz
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	FA = Fz | Si
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = FA
	FB = sa << (uint(Fy) % 32)
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = FB
	FC = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	FD = FB | FC
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = FD
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if Sj != 0 {
		goto rr
	}
	FE = Fv
rs:
	if jZ != 0 {
		goto rt
	}
	FF = 0
ru:
	jZ = jZ + 1
	de = FE
	sa = FD
	sb = FA
	sc = FF | sc
	goto rq
rr:
	FE = de + 1
	goto rs
rt:
	FF = FC & 128
	goto ru
C:
	Sn = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(Sn)
	So = 12330
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(So)
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Sp != 42 {
		goto bG
	}
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Sq != 48 {
		goto bG
	}
	Sr = 49
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(Sr)
bG:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	FT = 0
	goto cf
f:
	*(*int32)(unsafe.Add(a, _consts[38])) = E7
	goto C
ca:
	sg = 1
	FM = FJ - sg
	if FM != 0 {
		se = se + sg
		sf = sf + sg
		FJ = FM
		goto b9
	}
	FN = 0
	goto cb
cd:
	sj = 1
	FR = FO - sj
	if FR != 0 {
		sh = sh + sj
		si = si + sj
		FO = FR
		goto cc
	}
	FS = 0
	goto ce
cg:
	m.StepsLeft = b - 1
	ex = Fn18585(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ey = Fn5014(m, ex&-8+24)
	a = m.M
	b = m.StepsLeft
	Ss = m.ExcPending
	if Ss != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = ex
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ey))) = 94489280513
	FU = ey + 16
	if ex != 0 {
		goto rv
	}
rw:
	St = 0
	*(*uint8)(unsafe.Add(a, uint32(ex+FU))) = uint8(St)
	FV = ey
	goto ch
rv:
	base.MemoryCopy(m, FU, v, ex)
	goto rw
bN:
	Sv = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(Sv)
	Sw = m.G0
	B = Sw - 800
	m.G0 = B
	sk = B + 32
	j0 = p
rx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j0 == 8 {
		goto ry
	}
	FZ = 0
	sl = FZ
	df = FZ
rz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if df != 64 {
		goto rA
	}
	sk = sk - -64
	j0 = j0 + 1
	goto rx
ry:
	sm = B + 96
	sn = 13613936
	j1 = p
rB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j1 == 4 {
		goto rC
	}
	so = sn
	j2 = 0
rD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j2 == 64 {
		goto rE
	}
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(j2+(B+32+j1<<7)))))
	ez = 0
rF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ez != 64 {
		goto rG
	}
	so = so - -64
	j2 = j2 + 1
	goto rD
rA:
	F0 = 16
	F1 = 1
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(j0<<6+9622272+df&32+sl&F0+int32(uint32(df)>>(uint(F1)%32))&15))))
	*(*uint8)(unsafe.Add(a, uint32(sk+df))) = uint8(Sx)
	sl = sl + F0
	df = df + F1
	goto rz
rE:
	sm = sm + 128
	sn = sn + 4096
	j1 = j1 + 1
	goto rB
rC:
	b9 = 0
rH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 != 64 {
		goto rI
	}
	dg = 0
rJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dg == 56 {
		goto rK
	}
	SO = 255
	*(*uint8)(unsafe.Add(a, uint32(B+672+dg))) = uint8(SO)
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(B+SP+735))) = uint8(dg)
	dg = dg + 1
	goto rJ
rG:
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(sm+ez))))
	SA = Sy<<4 | Sz
	*(*uint8)(unsafe.Add(a, uint32(so+ez))) = uint8(SA)
	ez = ez + 1
	goto rF
rI:
	F2 = 255
	*(*uint8)(unsafe.Add(a, uint32(B+736+b9))) = uint8(F2)
	SB = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[57]))))
	F3 = 1
	F4 = SB - F3
	*(*uint8)(unsafe.Add(a, uint32(B+544+b9))) = uint8(F4)
	*(*uint8)(unsafe.Add(a, uint32(B+608+F4&F2))) = uint8(b9)
	b9 = b9 + F3
	goto rH
rL:
	eJ = 0
rM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ != 32 {
		goto rN
	}
	sG = B
	kb = 0
rO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kb != 4 {
		goto rP
	}
	m.G0 = B + 800
	goto bO
rK:
	eA = 0
rQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eA != 48 {
		SN = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[58]))))
		*(*uint8)(unsafe.Add(a, uint32(B+SN+671))) = uint8(eA)
		eA = eA + 1
		goto rQ
	}
	eB = p
	sp = B + 544
	sq = B + 608
	sr = B + 736
	ss = B + 672
rR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 8 {
		goto rL
	}
	j3 = eB << 10
	eC = 0
rS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eC == 256 {
		goto rT
	}
	aw = 0
	j5 = eC << 2
	F5 = j3 + 13638512 + j5
	*(*int32)(unsafe.Add(a, uint32(F5))) = aw
	F6 = j5 + (j3 + 13630320)
	*(*int32)(unsafe.Add(a, uint32(F6))) = aw
	F7 = j5 + (j3 + 13646704)
	*(*int32)(unsafe.Add(a, uint32(F7))) = aw
	F8 = j5 + (j3 + 13654896)
	*(*int32)(unsafe.Add(a, uint32(F8))) = aw
	j6 = aw
	j7 = aw
	dh = aw
	j8 = aw
	j9 = aw
rU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dh != 8 {
		goto rV
	}
	eC = eC + 1
	goto rS
rW:
	di = 0
rX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di != 128 {
		goto rY
	}
	sF = 8
	eB = eB + 1
	sp = sp + sF
	sq = sq + sF
	sr = sr + sF
	ss = ss + 7
	goto rR
rT:
	j4 = eB << 9
	goto rW
rV:
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[59]))))
	if eC&SC == 0 {
		sv = j6
		sw = j7
		sx = j8
		sy = j9
		goto bH
	}
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+sq))))
	Ga = F9 << 2
	if uint32(F9) <= 31 {
		goto rZ
	}
	SE = *(*int32)(unsafe.Add(a, uint32(Ga+9622144-128)))
	Gc = j6 | SE
	*(*int32)(unsafe.Add(a, uint32(F5))) = Gc
	st = Gc
	su = j8
r0:
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(dh+sp))))
	Ge = Gd << 2
	if uint32(Gd) <= 31 {
		goto r1
	}
	SG = *(*int32)(unsafe.Add(a, uint32(Ge+9622144-128)))
	Gg = j9 | SG
	*(*int32)(unsafe.Add(a, uint32(F8))) = Gg
	sv = st
	sw = j7
	sx = su
	sy = Gg
bH:
	j6 = sv
	j7 = sw
	dh = dh + 1
	j8 = sx
	j9 = sy
	goto rU
rZ:
	SD = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[60])))
	Gb = j8 | SD
	*(*int32)(unsafe.Add(a, uint32(F6))) = Gb
	st = j6
	su = Gb
	goto r0
r1:
	SF = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[60])))
	Gf = j7 | SF
	*(*int32)(unsafe.Add(a, uint32(F7))) = Gf
	sv = st
	sw = Gf
	sx = su
	sy = j9
	goto bH
r2:
	di = di + 1
	goto rX
rY:
	eD = 0
	ka = di << 2
	Gh = j4 + 13667184 + ka
	*(*int32)(unsafe.Add(a, uint32(Gh))) = eD
	Gi = ka + (j4 + 13663088)
	*(*int32)(unsafe.Add(a, uint32(Gi))) = eD
	sz = eD
	sA = eD
	eE = eD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = eE + 1
	if eF != 8 {
		goto r3
	}
	eG = 0
	Go = ka + (j4 + 13675376)
	*(*int32)(unsafe.Add(a, uint32(Go))) = eG
	Gp = ka + (j4 + 13671280)
	*(*int32)(unsafe.Add(a, uint32(Gp))) = eG
	sC = eG
	eH = eG
	sD = eG
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = eH + 1
	if eI == 8 {
		goto r2
	}
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[61]))))
	if di&SK == 0 {
		eH = eI
		goto u
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(eI+ss-1))))
	if sE == 255 {
		eH = eI
		goto u
	}
	Gq = sE << 2
	if uint32(sE) <= 23 {
		goto r4
	}
	SM = *(*int32)(unsafe.Add(a, uint32(Gq+9622176-96)))
	Gs = sC | SM
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gs
	Gt = Gs
	Gu = sD
r5:
	sC = Gt
	eH = eI
	sD = Gu
	goto u
r3:
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[61]))))
	if di&SH == 0 {
		eE = eF
		goto t
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(eF+sr-1))))
	if sB == 255 {
		eE = eF
		goto t
	}
	Gj = sB << 2
	if uint32(sB) <= 27 {
		goto r6
	}
	SJ = *(*int32)(unsafe.Add(a, uint32(Gj+9622160-112)))
	Gl = sA | SJ
	*(*int32)(unsafe.Add(a, uint32(Gh))) = Gl
	Gm = sz
	Gn = Gl
r7:
	sz = Gm
	sA = Gn
	eE = eF
	goto t
r6:
	SI = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[62])))
	Gk = sz | SI
	*(*int32)(unsafe.Add(a, uint32(Gi))) = Gk
	Gm = Gk
	Gn = sA
	goto r7
r4:
	SL = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[63])))
	Gr = sD | SL
	*(*int32)(unsafe.Add(a, uint32(Gp))) = Gr
	Gt = sC
	Gu = Gr
	goto r5
rN:
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[64]))))
	Gv = 1
	*(*uint8)(unsafe.Add(a, uint32(B+SQ-Gv))) = uint8(eJ)
	eJ = eJ + Gv
	goto rM
rP:
	eK = 0
r8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eK == 256 {
		sG = sG + 8
		kb = kb + 1
		goto rO
	}
	sH = 0
	Gw = kb<<10 + 13679472 + eK<<2
	*(*int32)(unsafe.Add(a, uint32(Gw))) = sH
	sI = sH
	eL = sH
r9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL == 8 {
		eK = eK + 1
		goto r8
	}
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[59]))))
	if eK&SR != 0 {
		goto sa
	}
	Gy = sI
sb:
	sI = Gy
	eL = eL + 1
	goto r9
sa:
	SS = int32(*(*uint8)(unsafe.Add(a, uint32(sG+eL))))
	ST = *(*int32)(unsafe.Add(a, uint32(SS<<2)+uint32(_consts[60])))
	Gx = sI | ST
	*(*int32)(unsafe.Add(a, uint32(Gw))) = Gx
	Gy = Gx
	goto sb
bP:
	*(*int64)(unsafe.Add(a, uint32(s)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 1
	goto bQ
bS:
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	GA = 1
	SW = Gz << (uint(GA) % 32)
	*(*uint8)(unsafe.Add(a, uint32(kd+o))) = uint8(SW)
	kc = kc + base.B2i32(Gz != 0)
	kd = kd + GA
	goto bR
sc:
	sL = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(bi == sL)|base.B2i32(bi == 10)|base.B2i32(bi == 58) != 0 {
		dt = sL
		goto v
	}
	if bi == 95 {
		goto sd
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if base.B2i32(do == 0)|base.B2i32(do == 10)|base.B2i32(do == 58) != 0 {
		dt = sL
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+276)) = uint8(bi)
	UU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+277)) = uint8(UU)
	if 96 < uint32(do) {
		goto se
	}
	IR = 11
sf:
	if base.I32_extend8_s(do) <= 64 {
		goto sg
	}
	IS = IR
sh:
	if 96 < uint32(bi) {
		goto si
	}
	IT = 11
sj:
	if base.I32_extend8_s(bi) <= 64 {
		goto sk
	}
	IU = IT
sl:
	ky = (IS+do)<<6&4032 | (IU+bi)&63
	dp = 25
	J = v + 410
sm:
	UV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if UV != ky {
		goto sn
	}
so:
	tg = 0
	IX = dp >> 31
	UW = *(*int32)(unsafe.Add(a, _consts[65]))
	UX = *(*int32)(unsafe.Add(a, _consts[66]))
	UY = *(*int32)(unsafe.Add(a, _consts[67]))
	UZ = *(*int32)(unsafe.Add(a, _consts[68]))
	U0 = *(*int32)(unsafe.Add(a, _consts[69]))
	U1 = *(*int32)(unsafe.Add(a, _consts[70]))
	U2 = *(*int32)(unsafe.Add(a, _consts[71]))
	U3 = *(*int32)(unsafe.Add(a, _consts[72]))
	U4 = *(*int32)(unsafe.Add(a, _consts[73]))
	U5 = *(*int32)(unsafe.Add(a, _consts[74]))
	U6 = *(*int32)(unsafe.Add(a, _consts[75]))
	U7 = *(*int32)(unsafe.Add(a, _consts[76]))
	U8 = *(*int32)(unsafe.Add(a, _consts[77]))
	U9 = *(*int32)(unsafe.Add(a, _consts[78]))
	Va = *(*int32)(unsafe.Add(a, _consts[79]))
	Vb = *(*int32)(unsafe.Add(a, _consts[80]))
	Vc = base.B2i32(tg < dp)
	if tg < dp {
		goto sp
	}
	IY = 204
sq:
	if tg < dp {
		goto sr
	}
	IZ = 140
ss:
	Vd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = U4 | (U5 | (U6 | (U7 | (U8 | (U9 | (Va | Vb))))))
	I0 = s
	dr = UW | (UX | (UY | (UZ | (U0 | (U1 | (U2 | U3))))))
	th = dp ^ IX - IX
st:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if th != 0 {
		goto su
	}
	Jc = 2
	bm = 1020
	Jd = dr << (uint(Jc) % 32) & bm
	Vo = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[81])))
	Je = 6
	Jf = int32(uint32(dr)>>(uint(Je)%32)) & bm
	Vp = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[82])))
	Jg = 14
	Jh = int32(uint32(dr)>>(uint(Jg)%32)) & bm
	Vq = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[83])))
	Ji = 22
	Jj = int32(uint32(dr)>>(uint(Ji)%32)) & bm
	Vr = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[84])))
	Jk = dq << (uint(Jc) % 32) & bm
	Vs = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[85])))
	Jl = int32(uint32(dq)>>(uint(Je)%32)) & bm
	Vt = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[86])))
	Jm = int32(uint32(dq)>>(uint(Jg)%32)) & bm
	Vu = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[87])))
	Jn = int32(uint32(dq)>>(uint(Ji)%32)) & bm
	Vv = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = Vo | (Vp | (Vq | (Vr | (Vs | (Vt | (Vu | Vv))))))
	Vw = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[89])))
	Vx = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[90])))
	Vy = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[91])))
	Vz = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[92])))
	VA = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[93])))
	VB = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[94])))
	VC = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[95])))
	VD = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = Vw | (Vx | (Vy | (Vz | (VA | (VB | (VC | VD))))))
	VE = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+11)) = uint8(VE)
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>26))+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(VF)
	ax = 63
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>8)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+3)) = uint8(VG)
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>14)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(VH)
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>20)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(VI)
	eP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Jo = 2
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(eP<<(uint(Jo)%32)&60)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+10)) = uint8(VJ)
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>4)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+9)) = uint8(VK)
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>10)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(VL)
	Jp = 16
	Jq = ds<<(uint(Jp)%32) | int32(uint32(eP)>>(uint(Jp)%32))
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(Jq&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+7)) = uint8(VM)
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>22)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+6)) = uint8(VN)
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>(uint(Jo)%32))&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(VO)
	VP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Jq)>>12)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+5)) = uint8(VP)
	dt = v + 408
v:
	m.G0 = o + 16
	if dt == 0 {
		A = p
		goto b
	}
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if VQ == 42 {
		goto sv
	}
sw:
	m.StepsLeft = b - 1
	eQ = Fn18585(m, dt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn5014(m, eQ&-8+24)
	a = m.M
	b = m.StepsLeft
	VS = m.ExcPending
	if VS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eR))) = 94489280513
	Jr = eR + 16
	if eQ != 0 {
		goto sx
	}
sy:
	VT = 0
	*(*uint8)(unsafe.Add(a, uint32(eQ+Jr))) = uint8(VT)
	A = eR
	goto b
z:
	goto sc
w:
	dt = 0
	goto v
sd:
	sN = l1 + 1
	sO = 0
	sP = p
	sM = sN
	kk = sO
	kl = sP
sz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kk != 24 {
		goto sA
	}
	if kl == 0 {
		goto w
	}
	Hk = 0
	sS = l1 + 5
	sT = Hk
	sV = Hk
	sR = sS
	km = sT
	sU = sV
sB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if km != 24 {
		goto sC
	}
	sX = kc
sD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	if Ty != 0 {
		goto sE
	}
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(s)+284)) = uint8(Uj)
	Wj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(s)+276)) = Wj
	Uk = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+285)) = uint8(Uk)
	ky = sU
	dp = kl
	J = v + 417
	goto sm
sA:
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(sM))))
	if 96 < uint32(sQ) {
		goto sF
	}
	Hg = 11
sG:
	Hh = base.I32_extend8_s(sQ)
	if Hh <= 64 {
		goto sH
	}
	Hi = Hg
sI:
	Hj = (Hi + sQ) & 63
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(Hj)+uint32(_consts[97]))))
	if Tw != Hh {
		goto w
	}
	sN = sM + 1
	sO = kk + 6
	sP = int32(int64(Hj<<(uint(kk)%32)) | int64(kl))
	sM = sN
	kk = sO
	kl = sP
	goto sz
sF:
	Hg = 5
	goto sG
sH:
	Hi = 18
	goto sI
sC:
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(sR))))
	if 96 < uint32(sW) {
		goto sJ
	}
	Hl = 11
sK:
	Hm = base.I32_extend8_s(sW)
	if Hm <= 64 {
		goto sL
	}
	Hn = Hl
sM:
	Ho = (Hn + sW) & 63
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(Ho)+uint32(_consts[97]))))
	if Tx != Hm {
		goto w
	}
	sS = sR + 1
	sT = km + 6
	sV = int32(int64(Ho<<(uint(km)%32)) | int64(sU))
	sR = sS
	km = sT
	sU = sV
	goto sB
sJ:
	Hl = 5
	goto sK
sL:
	Hn = 18
	goto sM
bI:
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	If = 8
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	Ih = 16
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	Ij = 24
	ta = Id | (Ie<<(uint(If)%32) | Ig<<(uint(Ih)%32) | Ii<<(uint(Ij)%32))
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	Il = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	In = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	tb = Ik | (Il<<(uint(If)%32) | Im<<(uint(Ih)%32) | In<<(uint(Ij)%32))
	if ta|tb == 0 {
		goto bJ
	}
	Ul = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if tb != Ul {
		goto bJ
	}
	Um = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if ta == Um {
		goto bK
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(s)+272)) = ta
	*(*int32)(unsafe.Add(a, uint32(s)+268)) = tb
	bk = 1
	bl = 508
	Io = Id << (uint(bk) % 32) & bl
	Un = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[1])))
	Ip = Ie << (uint(bk) % 32) & bl
	Uo = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[2])))
	Iq = Ig << (uint(bk) % 32) & bl
	Up = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[3])))
	Ir = Ii << (uint(bk) % 32) & bl
	Uq = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[4])))
	Is = Ik << (uint(bk) % 32) & bl
	Ur = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[5])))
	It = Il << (uint(bk) % 32) & bl
	Us = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[6])))
	Iu = Im << (uint(bk) % 32) & bl
	Ut = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[7])))
	Iv = In << (uint(bk) % 32) & bl
	Uu = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[8])))
	Iw = Un | (Uo | (Up | (Uq | (Ur | (Us | (Ut | Uu))))))
	Uv = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[9])))
	Uw = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[10])))
	Ux = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[11])))
	Uy = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[12])))
	Uz = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[13])))
	UA = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[14])))
	UB = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[15])))
	UC = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[16])))
	Ix = Uv | (Uw | (Ux | (Uy | (Uz | (UA | (UB | UC))))))
	ks = -16
	kt = v + 208
	ku = v + 396
	Iy = 0
sN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ks == 0 {
		goto bK
	}
	Iz = -64
	UD = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+uint32(_consts[17]))))
	kv = Iy + UD
	IA = 28 - kv
	kw = int32(int64(int32(uint32(Ix)>>(uint(IA)%32))) | int64(Ix<<(uint(kv)%32)))
	IB = 12
	dn = 508
	IC = int32(uint32(kw)>>(uint(IB)%32)) & dn
	UE = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[18])))
	ID = 19
	IE = int32(uint32(kw)>>(uint(ID)%32)) & dn
	UF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[19])))
	IF = 5
	IG = int32(uint32(kw)>>(uint(IF)%32)) & dn
	UG = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[20])))
	IH = 127
	II = 2
	IJ = kw & IH << (uint(II) % 32)
	UH = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[21])))
	kx = int32(int64(Iw<<(uint(kv)%32)) | int64(int32(uint32(Iw)>>(uint(IA)%32))))
	IK = int32(uint32(kx)>>(uint(ID)%32)) & dn
	UI = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[22])))
	IL = int32(uint32(kx)>>(uint(IB)%32)) & dn
	UJ = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[23])))
	IM = int32(uint32(kx)>>(uint(IF)%32)) & dn
	UK = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[24])))
	IN = kx & IH << (uint(II) % 32)
	UL = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[25])))
	IO = UE | UF | UG | UH | UI | UJ | UK | UL
	*(*int32)(unsafe.Add(a, uint32(kt+Iz))) = IO
	*(*int32)(unsafe.Add(a, uint32(ku+Iz))) = IO
	UM = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[26])))
	UN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[27])))
	UO = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[28])))
	UP = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[29])))
	UQ = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[30])))
	UR = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[31])))
	US = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[32])))
	UT = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[33])))
	IP = UM | (UN | (UO | (UP | (UQ | (UR | (US | UT))))))
	*(*int32)(unsafe.Add(a, uint32(kt))) = IP
	*(*int32)(unsafe.Add(a, uint32(ku))) = IP
	IQ = 4
	ks = ks + 1
	kt = kt + IQ
	ku = ku - IQ
	Iy = kv
	goto sN
sE:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ca
	Tz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if Tz != ca {
		goto sO
	}
sP:
	Hr = *(*int32)(unsafe.Add(a, uint32(o)))
	kn = 16711935
	s2 = 8
	Hs = 24
	ko = base.I32_rotr(Hr&kn, s2) | base.I32_rotr(Hr, Hs)&kn
	Ht = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kp = base.I32_rotr(Ht&kn, s2) | base.I32_rotr(Ht, Hs)&kn
	Hu = 255
	Hv = 2
	Hw = kp & Hu << (uint(Hv) % 32)
	TA = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[65])))
	Hx = 6
	dk = 1020
	Hy = int32(uint32(kp)>>(uint(Hx)%32)) & dk
	TB = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[66])))
	Hz = 14
	HA = int32(uint32(kp)>>(uint(Hz)%32)) & dk
	TC = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[67])))
	HB = 22
	HC = int32(uint32(kp)>>(uint(HB)%32)) & dk
	TD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[68])))
	HD = ko & Hu << (uint(Hv) % 32)
	TE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[69])))
	HE = int32(uint32(ko)>>(uint(Hx)%32)) & dk
	TF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[70])))
	HF = int32(uint32(ko)>>(uint(Hz)%32)) & dk
	TG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[71])))
	HG = int32(uint32(ko)>>(uint(HB)%32)) & dk
	TH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[72])))
	TI = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[73])))
	TJ = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[74])))
	TK = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[75])))
	TL = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[76])))
	TM = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[77])))
	TN = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[78])))
	TO = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[79])))
	TP = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[80])))
	TQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dl = TI | (TJ | (TK | (TL | (TM | (TN | (TO | TP))))))
	HH = s
	dm = TA | (TB | (TC | (TD | (TE | (TF | (TG | TH))))))
	s3 = 1
sQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s3 != 0 {
		goto sR
	}
	HT = 2
	bj = 1020
	HU = dm << (uint(HT) % 32) & bj
	T1 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[81])))
	HV = 6
	HW = int32(uint32(dm)>>(uint(HV)%32)) & bj
	T2 = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[82])))
	HX = 14
	HY = int32(uint32(dm)>>(uint(HX)%32)) & bj
	T3 = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[83])))
	HZ = 22
	H0 = int32(uint32(dm)>>(uint(HZ)%32)) & bj
	T4 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[84])))
	H1 = dl << (uint(HT) % 32) & bj
	T5 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[85])))
	H2 = int32(uint32(dl)>>(uint(HV)%32)) & bj
	T6 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[86])))
	H3 = int32(uint32(dl)>>(uint(HX)%32)) & bj
	T7 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[87])))
	H4 = int32(uint32(dl)>>(uint(HZ)%32)) & bj
	T8 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = T1 | (T2 | (T3 | (T4 | (T5 | (T6 | (T7 | T8))))))
	T9 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[89])))
	Ua = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[90])))
	Ub = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[91])))
	Uc = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[92])))
	Ud = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[93])))
	Ue = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[94])))
	Uf = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[95])))
	Ug = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(o+s2))) = T9 | (Ua | (Ub | (Uc | (Ud | (Ue | (Uf | Ug))))))
	H5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	kr = 16711935
	H6 = 8
	H7 = 24
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_rotr(H5&kr, H6) | base.I32_rotr(H5, H7)&kr
	H8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = base.I32_rotr(H8&kr, H6) | base.I32_rotr(H8, H7)&kr
	eN = ca
sS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H9 = sX + eN
	if 7 < uint32(eN) {
		goto bI
	}
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(H9))))
	if Ia == 0 {
		goto bI
	}
	Ib = eN + o
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(Ib))))
	Ic = 1
	Ui = Uh ^ Ia<<(uint(Ic)%32)
	*(*uint8)(unsafe.Add(a, uint32(Ib))) = uint8(Ui)
	eN = eN + Ic
	goto sS
sO:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ca
	sY = 8388608
	sZ = 24
	s0 = 1
	s1 = ca
sT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = s1
		goto sP
	}
	if ca&s0 != 0 {
		goto sU
	}
	Hp = 0
sV:
	Hq = 1
	sY = int32(uint32(sY) >> (uint(Hq) % 32))
	sZ = sZ - 1
	s0 = s0 << (uint(Hq) % 32)
	s1 = Hp | s1
	goto sT
sU:
	Hp = sY
	goto sV
sR:
	s5 = dl
	s6 = 0
	s8 = HH
	s9 = dm
	s4 = s5
	eM = s6
	s7 = s8
	N = s9
sW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eM != 64 {
		HI = 4032
		HJ = 16515072
		HK = 258048
		HL = int32(uint32(N)>>15)&63 | (int32(uint32(N)>>13)&HI | (base.I32_rotl(N, int32(23))&HJ | int32(uint32(N)>>11)&HK))
		TR = *(*int32)(unsafe.Add(a, uint32(eM+(v+144))))
		HM = N<<1&62 | (N<<3&HI | (N<<7&HJ | (N<<5&HK | int32(uint32(N)>>31))))
		HN = (HL ^ HM) & TQ
		HO = HL ^ TR ^ HN
		HP = 4095
		TS = int32(*(*uint8)(unsafe.Add(a, uint32(HO&HP)+uint32(_consts[98]))))
		kq = 2
		TT = *(*int32)(unsafe.Add(a, uint32(TS<<(uint(kq)%32))+uint32(_consts[99])))
		HQ = 12
		TU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(HO)>>(uint(HQ)%32)))+uint32(_consts[100]))))
		TV = *(*int32)(unsafe.Add(a, uint32(TU<<(uint(kq)%32))+uint32(_consts[101])))
		TW = *(*int32)(unsafe.Add(a, uint32(eM+(v+208))))
		HR = HM ^ TW ^ HN
		TX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(HR)>>(uint(HQ)%32)))+uint32(_consts[102]))))
		TY = *(*int32)(unsafe.Add(a, uint32(TX<<(uint(kq)%32))+uint32(_consts[103])))
		TZ = int32(*(*uint8)(unsafe.Add(a, uint32(HR&HP)+uint32(_consts[104]))))
		T0 = *(*int32)(unsafe.Add(a, uint32(TZ<<(uint(kq)%32))+uint32(_consts[105])))
		HS = s4 ^ (TT | TV | TY | T0)
		s5 = N
		s6 = eM + 4
		s8 = HS
		s9 = HS
		s4 = s5
		eM = s6
		s7 = s8
		N = s9
		goto sW
	}
	dl = s7
	HH = s7
	dm = s4
	s3 = s3 - 1
	goto sQ
sX:
	sX = H9
	goto sD
bK:
	goto sX
se:
	IR = 5
	goto sf
sg:
	IS = 18
	goto sh
si:
	IT = 5
	goto sj
sk:
	IU = 18
	goto sl
sn:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ky
	tc = 8388608
	td = 24
	te = 1
	tf = 0
sY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if td == 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = tf
		goto so
	}
	if ky&te != 0 {
		goto sZ
	}
	IV = 0
s0:
	IW = 1
	tc = int32(uint32(tc) >> (uint(IW) % 32))
	td = td - 1
	te = te << (uint(IW) % 32)
	tf = IV | tf
	goto sY
sZ:
	IV = tc
	goto s0
sp:
	IY = 76
	goto sq
sr:
	IZ = 12
	goto ss
su:
	tj = dq
	tk = 0
	tm = I0
	tn = dr
	ti = tj
	eO = tk
	tl = tm
	O = tn
s1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eO != 64 {
		I1 = 4032
		I2 = 16515072
		I3 = 258048
		I4 = int32(uint32(O)>>15)&63 | (int32(uint32(O)>>13)&I1 | (base.I32_rotl(O, int32(23))&I2 | int32(uint32(O)>>11)&I3))
		Ve = *(*int32)(unsafe.Add(a, uint32(eO+(s+IZ))))
		I5 = O<<1&62 | (O<<3&I1 | (O<<7&I2 | (O<<5&I3 | int32(uint32(O)>>31))))
		I6 = (I4 ^ I5) & Vd
		I7 = I4 ^ Ve ^ I6
		I8 = 4095
		Vf = int32(*(*uint8)(unsafe.Add(a, uint32(I7&I8)+uint32(_consts[98]))))
		kz = 2
		Vg = *(*int32)(unsafe.Add(a, uint32(Vf<<(uint(kz)%32))+uint32(_consts[99])))
		I9 = 12
		Vh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I7)>>(uint(I9)%32)))+uint32(_consts[100]))))
		Vi = *(*int32)(unsafe.Add(a, uint32(Vh<<(uint(kz)%32))+uint32(_consts[101])))
		Vj = *(*int32)(unsafe.Add(a, uint32(eO+(s+IY))))
		Ja = I5 ^ Vj ^ I6
		Vk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ja)>>(uint(I9)%32)))+uint32(_consts[102]))))
		Vl = *(*int32)(unsafe.Add(a, uint32(Vk<<(uint(kz)%32))+uint32(_consts[103])))
		Vm = int32(*(*uint8)(unsafe.Add(a, uint32(Ja&I8)+uint32(_consts[104]))))
		Vn = *(*int32)(unsafe.Add(a, uint32(Vm<<(uint(kz)%32))+uint32(_consts[105])))
		Jb = ti ^ (Vg | Vi | Vl | Vn)
		tj = O
		tk = eO + 4
		tm = Jb
		tn = Jb
		ti = tj
		eO = tk
		tl = tm
		O = tn
		goto s1
	}
	dq = tl
	I0 = tl
	dr = ti
	th = th - 1
	goto st
sv:
	VR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if VR == 48 {
		A = p
		goto b
	}
	goto sw
sx:
	base.MemoryCopy(m, Jr, dt, eQ)
	goto sy
}
func Fn2797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, rf, c, rg, aH, dc, hI, rh, bK, ri, bL, dd, de, hJ, rj, df int32
	var rk, hK, hL, hM, rl, dg, hN, rm, rn, d, ro, dh, hO, hP, hQ, di int32
	var dj, dk, dl, rp, rq, hR, hS, dm, hT, rr, hU, hV, hW, hX, dn, do int32
	var dp, dq, rs, rt, hY, hZ, dr, ru, h0, h1, rv, rw, h2, rx, ry, rz int32
	var bM, rA, ai, rB, rC, rD, rE, h3, rF, rG, rH, h4, rI, h5, rJ, ds int32
	var h6, h7, rK, rL, h8, rM, rN, rO, dt, rP, rQ, aI, h9, rR, ia, ib int32
	var du, dv, dw, dx, rS, rT, ic, id, dy, ie, rU, bN, rV, C, rW, ig int32
	var ih, rX, rY, ii, rZ, r0, r1, bO, r2, N, r3, r4, dz, r5, ij, ik int32
	var il, r6, t, aJ, aK, im, in, r7, io, ip, iq, r8, ir, r9, sa, is int32
	var sb, it, sc, dA, dB, dC, dD, D, bP, bQ, bR, sd, iu, iv, se, sf int32
	var iw, sg, sh, si, aL, ix, iy, iz, iA, iB, sj, sk, sl, iC, sm, iD int32
	var O, iE, bS, j, aj, sn, iF, iG, E, so, sp, sq, iH, sr, bT, ss int32
	var st, iI, su, iJ, sv, iK, sw, sx, sy, iL, iM, iN, sz, sA, iO, sB int32
	var sC, sD, iP, bU, sE, sF, iQ, iR, sG, iS, iT, sH, sI, dE, dF, iU int32
	var dG, sJ, dH, sK, sL, iV, sM, iW, iX, bV, iY, iZ, dI, bW, sN, sO int32
	var sP, i0, sQ, i1, i2, i3, i4, bX, sR, sS, sT, sU, i5, sV, dJ, sW int32
	var i6, dK, i7, bY, i8, i9, sX, ja, jb, bZ, jc, aM, sY, sZ, s0, jd int32
	var s1, je, jf, jg, dL, s2, s3, s4, jh, s5, ji, dM, jj, s6, jk, jl int32
	var s7, s8, jm, s9, ta, tb, aN, tc, dN, td, te, tf, dO, b0, tg, th int32
	var ti, tj, jn, tk, tl, tm, dP, jo, dQ, tn, dR, to, tp, jp, tq, jq int32
	var jr, dS, tr, js, ts, tt, jt, tu, ju, tv, jv, tw, dT, tx, ty, tz int32
	var jw, aO, P, tA, tB, jx, tC, tD, tE, jy, jz, tF, jA, tG, tH, tI int32
	var tJ, jB, tK, tL, tM, jC, tN, f, jD, jE, jF, jG, tO, tP, u, jH int32
	var tQ, tR, aP, tS, jI, jJ, tT, tU, jK, tV, tW, tX, aQ, tY, tZ, t0 int32
	var t1, v, jL, jM, t2, t3, jN, t4, t5, t6, b1, t7, b2, ak, dU, dV int32
	var jO, jP, jQ, dW, jR, jS, t8, dX, jT, dY, t9, dZ, ua, ub, jU, uc int32
	var d0, jV, jW, jX, jY, b3, ud, ue, uf, ug, jZ, uh, X, d1, j0, d2 int32
	var ui, d3, uj, uk, j1, ul, j2, j3, j4, d4, Y, b4, d5, b5, um, un int32
	var uo, j5, up, j6, j7, d6, b6, b7, uq, ur, us, j8, ut, j9, ka, kb int32
	var b8, uu, uv, uw, ux, kc, uy, b9, d7, uz, al, uA, uB, uC, uD, kd int32
	var uE, ke, kf, d8, ca, uF, uG, uH, kg, uI, kh, ki, kj, cb, kk, kl int32
	var km, kn, uJ, uK, ko, uL, uM, uN, aR, aS, kp, d9, uO, ea, uP, uQ int32
	var kq, uR, kr, ks, kt, ku, uS, uT, uU, uV, uW, uX, eb, kv, ec, uY int32
	var ed, uZ, u0, kw, u1, kx, ky, kz, u2, u3, ee, kA, ef, u4, eg, u5 int32
	var u6, kB, u7, eh, kC, kD, ei, kE, u8, kF, kG, u9, va, kH, vb, vc int32
	var vd, aT, kI, ve, ej, vf, vg, vh, cc, ek, Q, vi, kJ, cd, kK, el int32
	var vj, em, vk, vl, kL, vm, ce, kM, kN, kO, kP, en, vn, vo, vp, kQ int32
	var vq, kR, kS, vr, kT, kU, eo, vs, kV, cf, vt, aU, vu, vv, kW, vw int32
	var kX, vx, vy, vz, i, kY, kZ, ep, o, vA, vB, am, aV, vC, k0, vD int32
	var k1, vE, an, aW, vF, k2, vG, eq, q, e, aX, vH, vI, k3, k4, w int32
	var vJ, vK, er, es, k5, aY, et, aZ, k6, vL, ao, vM, cg, eu, vN, vO int32
	var k7, k8, x, vP, vQ, ev, ew, k9, a0, ex, a1, la, vR, ap, vS, ch int32
	var ey, vT, vU, lb, lc, y, vV, vW, ez, eA, ld, a2, eB, a3, le, vX int32
	var aq, vY, ci, eC, vZ, v0, lf, lg, z, v1, v2, eD, eE, lh, a4, eF int32
	var a5, li, v3, ar, v4, cj, eG, v5, v6, lj, lk, A, v7, v8, eH, eI int32
	var ll, a6, eJ, a7, lm, v9, as, wa, ck, eK, wb, wc, wd, we, F, ln int32
	var at, lo, wf, wg, eL, lp, au, lq, wh, wi, lr, eM, ls, av, lt, wj int32
	var wk, lu, eN, lv, aw, lw, wl, wm, lx, eO, ly, ax, lz, wn, wo, lA int32
	var eP, lB, ay, lC, wp, wq, lD, eQ, lE, az, lF, wr, ws, lG, R, aA int32
	var wt, lH, a8, cl, lI, lJ, cm, eR, eS, lK, eT, eU, lL, lM, lN, lO int32
	var wu, wv, lP, eV, eW, lQ, ww, wx, wy, r, G, B, wz, wA, lR, wB int32
	var lS, Z, aa, wC, wD, eX, wE, cn, eY, lT, eZ, wF, e0, wG, wH, lU int32
	var wI, lV, lW, lX, lY, wJ, wK, e1, wL, e2, wM, e3, wN, wO, wP, lZ int32
	var e4, wQ, l8, l9, e5, wR, co, e6, ma, e7, wS, e8, wT, wU, mb, wV int32
	var mc, md, me, mf, wW, wX, mg, e9, wY, fa, s, H, wZ, w0, w1, a9 int32
	var w2, w3, ab, w4, mh, mi, mj, mk, w5, w6, w7, fb, fc, fd, w8, cp int32
	var w9, ba, xa, fe, ml, ff, mm, fg, xb, xc, mn, xd, xe, cq, mo, mp int32
	var cr, fh, fi, bb, xf, xg, mq, xh, mr, ms, mt, mu, fj, xi, xj, xk int32
	var mv, xl, mw, mx, xm, xn, xo, bc, xp, xq, my, xr, S, p, xs, fk int32
	var mz, fl, xt, fm, xu, xv, mA, xw, mB, mC, mD, mE, xx, xy, xz, xA int32
	var xB, fn, mF, fo, xC, fp, xD, xE, mG, xF, mH, mI, mJ, xG, xH, fq int32
	var mK, fr, xI, fs, xJ, xK, mL, xL, cs, mM, mN, mO, xM, xN, mP, mQ int32
	var ft, ct, xO, xP, xQ, mR, xR, mS, mT, mU, bd, cu, cv, xS, xT, xU int32
	var xV, mV, xW, fu, xX, mW, cw, fv, mX, mY, mZ, xY, m0, m1, cx, m2 int32
	var fw, xZ, x0, x1, m3, x2, m4, m5, m6, be, m7, fx, x3, x4, x5, m8 int32
	var x6, m9, na, x7, x8, fy, nb, fz, x9, fA, ya, yb, nc, yc, fB, nd int32
	var ne, fC, yd, nf, ng, ye, yf, nh, yg, yh, yi, cy, yj, ni, fD, yk int32
	var fE, nj, fF, yl, fG, ym, yn, nk, yo, fH, nl, nm, nn, yp, yq, fI int32
	var no, fJ, yr, fK, ys, yt, np, yu, nq, nr, ns, yv, yw, nt, fL, nu int32
	var nv, yx, yy, nw, yz, yA, yB, bf, yC, yD, yE, fM, nx, fN, yF, fO int32
	var yG, yH, ny, yI, nz, nA, bg, nB, nC, yJ, yK, cz, fP, nD, nE, nF int32
	var yL, nG, nH, cA, nI, bh, yM, yN, yO, nJ, yP, nK, nL, nM, fQ, yQ int32
	var yR, yS, nN, yT, nO, nP, yU, nQ, yV, cB, nR, cC, nS, fR, yW, fS int32
	var yX, yY, nT, yZ, cD, nU, nV, nW, fT, y0, y1, y2, nX, y3, nY, nZ int32
	var y4, y5, y6, fU, n0, n1, n2, y7, y8, n3, y9, za, zb, aB, zc, zd int32
	var ze, n4, cE, n5, fV, zf, fW, zg, zh, n6, zi, n7, n8, bi, n9, oa int32
	var zj, zk, cF, fX, ob, oc, od, zl, oe, of, cG, og, bj, zm, zn, zo int32
	var oh, zp, oi, oj, ok, fY, zq, zr, zs, ol, zt, om, on, zu, oo, bk int32
	var op, fZ, zv, f0, zw, zx, oq, zy, or, os, f1, ot, zz, zA, cH, ou int32
	var f2, zB, f3, zC, zD, ov, zE, ow, cI, ox, zF, oy, oz, f4, cJ, zG int32
	var zH, zI, oA, zJ, oB, oC, oD, f5, oE, f6, zK, f7, zL, zM, oF, zN int32
	var oG, oH, oI, zO, cK, oJ, zP, zQ, zR, zS, zT, I, zU, zV, oK, zW int32
	var zX, f8, zY, f9, cL, ga, oL, oM, oN, zZ, oO, oP, oQ, oR, oS, gb int32
	var oT, oU, oV, oW, z0, oX, gc, oY, cM, oZ, o0, z1, z2, o1, z3, z4 int32
	var z5, gd, z6, z7, ge, gf, z8, z9, o2, Aa, Ab, o3, o4, o5, gg, bl int32
	var gh, bm, gi, o6, Ac, Ad, gj, o7, o8, o9, gk, gl, Ae, Af, Ag, Ah int32
	var gm, gn, cN, gp, pa, pb, pc, Ai, pd, pe, pf, pg, ph, gq, pi, pj int32
	var pk, pl, Aj, pm, gr, pn, bn, po, cO, Ak, pp, gs, Al, Am, pq, An int32
	var Ao, pr, Ap, gt, gu, bo, cP, ps, Aq, gv, Ar, pt, gw, As, At, Au int32
	var Av, T, bp, Aw, pu, Ax, Ay, Az, AA, bq, AB, AC, AD, pv, k, AE int32
	var gx, AF, AG, AH, pw, AI, AJ, AK, AL, AM, px, AN, ac, cQ, br, py int32
	var cR, AO, cS, gy, pz, gz, AP, gA, AQ, AR, pA, AS, pB, pC, pD, AT int32
	var J, AU, pE, AV, AW, AX, AY, AZ, pF, pG, A0, cT, A1, A2, A3, pH int32
	var A4, l, pI, pJ, pK, gB, bs, gC, bt, gD, pL, A5, A6, gE, pM, pN int32
	var pO, gF, gG, A7, A8, A9, pP, pQ, gH, bu, gI, bv, gJ, pR, Ba, Bb int32
	var gK, pS, pT, pU, gL, gM, Bc, Bd, Be, pV, pW, gN, bw, gO, bx, gP int32
	var pX, Bf, Bg, gQ, pY, pZ, p0, gR, gS, Bh, Bi, Bj, p1, p2, gT, by int32
	var gU, bz, gV, p3, Bk, Bl, gW, p4, p5, p6, gX, gY, Bm, Bn, Bo, Bp int32
	var p7, bA, Bq, gZ, p8, Br, Bs, Bt, Bu, Bv, Bw, g0, Bx, By, Bz, p9 int32
	var BA, BB, BC, BD, BE, qa, BF, cU, cV, cW, BG, BH, BI, qb, BJ, BK int32
	var BL, BM, BN, g1, U, BO, K, BP, BQ, BR, g2, g3, aC, BS, qc, qd int32
	var qe, g4, g5, g6, g7, BT, BU, qf, qg, g8, g9, ha, aD, BV, qh, qi int32
	var qj, hb, hc, hd, he, BW, BX, qk, ql, hf, qm, hg, qn, qo, qp, L int32
	var BY, bB, qq, qr, hh, bC, hi, bD, hj, qs, BZ, B0, hk, qt, qu, qv int32
	var hl, hm, B1, B2, B3, qw, qx, hn, bE, ho, bF, hp, qy, B4, B5, hq int32
	var qz, qA, qB, hr, hs, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg int32
	var Ch, Ci, qC, ht, qD, Cj, Ck, Cl, Cm, hu, hv, Cn, Co, qE, Cp, Cq int32
	var qF, Cr, V, g, ad, ae, af, bG, Cs, Ct, qG, Cu, bH, Cv, Cw, qH int32
	var Cx, Cy, qI, Cz, CA, hw, CB, qJ, CC, qK, qL, CD, qM, qN, CE, CF int32
	var cX, CG, CH, CI, CJ, bI, hx, qO, qP, qQ, hy, cY, qR, qS, hz, cZ int32
	var qT, qU, qV, hA, c0, qW, W, ag, bJ, ah, CK, c1, c2, hB, hC, qX int32
	var hD, qY, qZ, hE, c3, c4, c5, aE, aF, aG, c6, c7, q0, q1, hF, q2 int32
	var q3, q4, c8, c9, CL, CM, q5, CN, q6, q7, da, CO, CP, hG, q8, CQ int32
	var CR, CS, hH, q9, CT, n int32
	var ra, CU, CV, rb, rc, CW, rd, CX, CY, CZ, C0, C1, C2, C3, C4, C5 int64
	var C6, C7 int64
	var C8, C9, db, Da, Db, re float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sp, sK, sO, sS, sZ, s3, tl, to, ty, tL, ua, ue, uj, un, ur, uv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uB, uG, uP, uZ, u5, vk, vo, wG, wN, wT, xb, xf, xj, xu, xD, xJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xP, xT, x0, x4, ya, ym, ys, yG, yN, yR, yX, y1, zg, zn, zr, zw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zC, zH, zL, zP, Az, AL, AQ, AV, A2, Br, Bt, Bv, BA, BD, BJ, Cp
	_, _ = CH, CM
	h = 0
	ra = 0
	rf = m.G0
	c = rf - 1440
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = ra
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+1232)) = ra
	if l5 <= h {
		goto bo
	}
	aH = 0
	if l4 == aH {
		bK = aH
		goto t
	}
	m.StepsLeft = b - 1
	dc = Fn3199(m, l4, 8544738, 8471731)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		bK = aH
		goto t
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+8)))
	if hI == 1 {
		bK = aH
		goto t
	}
	if hI != 6 {
		bL = aH
		goto bp
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dc)))
	bK = rh
t:
	m.StepsLeft = b - 1
	ri = Fn2704(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = ri
bp:
	if bL == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	rn = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn2706(m, bL, l1, rn)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	if d == 0 {
		n = h
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	hO = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	if hO == 4 {
		goto br
	}
	hU = dh
	hV = hO
bs:
	if hV == 5 {
		goto bt
	}
bu:
	if l4 == 0 {
		goto u
	}
	ru = *(*int32)(unsafe.Add(a, uint32(l0)))
	h0 = *(*int32)(unsafe.Add(a, uint32(ru)+20))
	h1 = 8389807
	rv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rw = Fn18585(m, h0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h2 = Fn4536(m, rv, h0, rw)
	a = m.M
	b = m.StepsLeft
	if h2 == 0 {
		goto bv
	}
	rx = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.StepsLeft = b - 1
	ry = Fn18585(m, h1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rz = Fn4536(m, rx, h1, ry)
	a = m.M
	b = m.StepsLeft
	bM = rz
bw:
	if bM == 0 {
		goto u
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+8)))
	if rA != 6 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bM)))
	rB = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if rB != 0 {
		goto bx
	}
u:
	m.StepsLeft = b - 1
	Fn2707(m, d)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rD = Fn3195(m, l1, l2, 8, 0, l4)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	n = rD
b:
	m.G0 = c + 1440
	m.StepsLeft = b
	return n
bo:
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 65, 8623165, 0)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg == 0 {
		n = h
		goto b
	}
a:
	m.StepsLeft = b
	return 0
bq:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[106]))
	if de == dd {
		dg = dd
		goto S
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(de)+12))
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if rj == 1 {
		hM = hJ
		goto T
	}
	m.StepsLeft = b - 1
	df = Fn3224(m, de)
	a = m.M
	b = m.StepsLeft
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	switch rk - 1 {
	case 0:
		hM = df
		goto T
	case 1:
		goto by
	default:
		dg = dd
	}
S:
	hN = dg
bz:
	*(*int32)(unsafe.Add(a, uint32(c))) = hN
	m.StepsLeft = b - 1
	Fn4509(m, 8558120, c)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	n = h
	goto b
T:
	rl = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	dg = rl + 16
	goto S
by:
	hK = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if hK != 0 {
		goto bA
	}
	hL = 8578421
bB:
	hN = hL
	goto bz
bA:
	hL = hK + 16
	goto bB
l:
	iL = 0
	if bS&base.B2i32(E != iL)&aj == iL {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = 0
	if j != 0 {
		goto bD
	}
bE:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+1424)) = bU
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	if sE&64 != 0 {
		goto bF
	}
	sF = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = sF + 1
	iQ = 262
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+1432)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if iR != 0 {
		goto bH
	}
	iS = 0
bI:
	iT = c + 1424
	m.StepsLeft = b - 1
	Fn3200(m, iS, 8596645, 8671972, iT)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, iT)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	dE = 1
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if dF == 0 {
		goto bK
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dG = iU + 8
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(dG) < uint32(sJ) {
		iW = dF
		iX = iU
		bV = dG
		goto bL
	}
	dH = dG
bM:
	m.StepsLeft = b - 1
	sK = Fn5047(m, c+1392, dH, 0)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	sM = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	iW = iV
	iX = sM
	bV = dH
bL:
	*(*int64)(unsafe.Add(a, uint32(iW+iX)+16)) = 2329560872202948419
	iY = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(iY)+12)) = bV
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	bW = dI + bV
	sN = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(sN) <= uint32(bW) {
		goto bN
	}
	i1 = bV
	i2 = iY
bO:
	if dI != 0 {
		goto bP
	}
bQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(i4)+12)) = bW
	bX = bW + 1
	sR = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(sR) <= uint32(bX) {
		goto bR
	}
	i5 = i4
bS:
	sV = 58
	*(*uint8)(unsafe.Add(a, uint32(i5+bX+15))) = uint8(sV)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = bX
	sW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(i6)
	dK = c + 208
	i7 = i6
	bY = sW
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = 10
	i9 = base.I32_div_u_s(bY, i8)
	sX = bY - i9*i8 | 48
	*(*uint8)(unsafe.Add(a, uint32(dK+30))) = uint8(sX)
	ja = 1
	jb = dK - ja
	bZ = i7 + ja
	if 9 < uint32(bY) {
		dK = jb
		i7 = bZ
		bY = i9
		goto bT
	}
	jc = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	aM = jc + bZ
	sY = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(sY) <= uint32(aM) {
		goto bU
	}
	je = jc
	jf = dJ
bV:
	if bZ != 0 {
		goto bW
	}
bX:
	jg = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(jg)+12)) = aM
	dL = aM + 11
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(s2) <= uint32(dL) {
		goto bY
	}
	ji = aM
	dM = jg
bZ:
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = dL
	jj = ji + dM
	s6 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(jj)+23)) = s6
	CW = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(jj)+16)) = CW
	if j == 0 {
		goto f
	}
	jk = 8544738
	jl = 8538822
	s7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	s8 = Fn18585(m, jk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jm = Fn4536(m, s7, jk, s8)
	a = m.M
	b = m.StepsLeft
	if jm == 0 {
		goto b0
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(jm)))
	m.StepsLeft = b - 1
	ta = Fn18585(m, jl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tb = Fn4536(m, s9, jl, ta)
	a = m.M
	b = m.StepsLeft
	aN = tb
b1:
	if aN == 0 {
		goto f
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	switch tc - 6 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
f:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if dP == 0 {
		goto b4
	}
	jo = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = jo + 2
	tn = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(dQ) < uint32(tn) {
		jq = dP
		jr = jo
		dS = dQ
		goto b5
	}
	dR = dQ
b6:
	m.StepsLeft = b - 1
	to = Fn5047(m, c+1392, dR, 0)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	tq = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	jq = jp
	jr = tq
	dS = dR
b5:
	tr = 2573
	*(*uint16)(unsafe.Add(a, uint32(jq+jr)+16)) = uint16(tr)
	js = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(js)+12)) = dS
	m.StepsLeft = b - 1
	ts = Fn3165(m, E, js+16, dS)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	tu = *(*int32)(unsafe.Add(a, uint32(jt)+12))
	if ts == tu {
		goto b7
	}
	if dE != 0 {
		goto b8
	}
b9:
	dT = 0
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 60, 8389768, dT)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ty = Fn3155(m, E, 3)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if jw == 0 {
		f = dT
		goto v
	}
	aO = jw
	P = dT
ca:
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if tA&64 != 0 {
		goto U
	}
	tB = *(*int32)(unsafe.Add(a, uint32(aO)))
	jx = tB - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jx
	if jx != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4966(m, aO)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
U:
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = 0
	if P == 0 {
		goto cb
	}
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	tD = Fn3170(m, P, c+208, 1023, 0)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	if tD == 0 {
		goto W
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	switch jy - 10 {
	case 0, 3:
		goto W
	case 1, 2:
		goto V
	default:
	}
	if jy != 0 {
		goto V
	}
W:
	jz = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if jz != 0 {
		goto cc
	}
	jA = 0
cd:
	m.StepsLeft = b - 1
	tG = Fn820(m, P, 57, 0)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	if tG < 0 {
		goto X
	}
	m.StepsLeft = b - 1
	tI = Fn821(m, P, 1)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if tI < 0 {
		goto X
	}
	jC = P
ce:
	if dE != 0 {
		goto cf
	}
cg:
	f = jC
v:
	jD = 1
	jE = l6 & jD
	rd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1400)) = rd
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1408)) = jF
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = rd
	*(*uint8)(unsafe.Add(a, uint32(c)+1401)) = uint8(jD)
	if f == jF {
		goto ch
	}
	if l3&32 != 0 {
		goto ci
	}
	u = h
cj:
	jH = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = jH & -13
	m.StepsLeft = b - 1
	Fn3196(m, f, l4)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	if j == 0 {
		X = l5
		goto g
	}
	tR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if tR != 0 {
		goto ck
	}
cl:
	if jE == 0 {
		v = l5
		goto w
	}
	jI = 8544738
	jJ = 8468820
	tT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	tU = Fn18585(m, jI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jK = Fn4536(m, tT, jI, tU)
	a = m.M
	b = m.StepsLeft
	if jK == 0 {
		goto cm
	}
	tV = *(*int32)(unsafe.Add(a, uint32(jK)))
	m.StepsLeft = b - 1
	tW = Fn18585(m, jJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tX = Fn4536(m, tV, jJ, tW)
	a = m.M
	b = m.StepsLeft
	aQ = tX
cn:
	if aQ == 0 {
		v = l5
		goto w
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if tY == 4 {
		goto co
	}
	m.StepsLeft = b - 1
	t0 = Fn4695(m, aQ, 0)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	v = t0
w:
	jL = 8544738
	jM = 8710116
	t2 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	t3 = Fn18585(m, jL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jN = Fn4536(m, t2, jL, t3)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		goto cp
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(jN)))
	m.StepsLeft = b - 1
	t5 = Fn18585(m, jM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t6 = Fn4536(m, t4, jM, t5)
	a = m.M
	b = m.StepsLeft
	b1 = t6
cq:
	if b1 == 0 {
		X = v
		goto g
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+8)))
	if t7 != 6 {
		X = v
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ak = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ak == 0 {
		X = v
		goto g
	}
	if l6&6 != 2 {
		goto x
	}
	switch ak - 3 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
		X = v
	}
g:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if d1 == 0 {
		goto ct
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d2 = j0 + 4
	ui = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(d2) < uint32(ui) {
		j2 = d2
		j3 = d1
		j4 = j0
		goto cu
	}
	d3 = d2
cv:
	m.StepsLeft = b - 1
	uj = Fn5047(m, c+1232, d3, 0)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	ul = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	j2 = d3
	j3 = j1
	j4 = ul
cu:
	*(*int32)(unsafe.Add(a, uint32(j3+j4)+16)) = 542393671
	d4 = X
	Y = j2
cw:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = Y
	if iE != 0 {
		goto cx
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if d6 == 0 {
		goto Y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	if b6 == 0 {
		goto Y
	}
	b7 = b6 + Y
	uq = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uq) <= uint32(b7) {
		goto cy
	}
	j9 = Y
	ka = b4
cz:
	if b6 == 0 {
		b9 = b7
		goto Z
	}
	kb = 16
	base.MemoryCopy(m, j9+ka+kb, d6+kb, b6)
	b9 = b7
Z:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = b9
	uz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uz == 0 {
		kl = d7
		goto cA
	}
	al = b9 + 1
	uA = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uA) <= uint32(al) {
		goto cB
	}
	kd = d7
cC:
	uE = 63
	*(*uint8)(unsafe.Add(a, uint32(kd+al+15))) = uint8(uE)
	ke = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(ke)+12)) = al
	kf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	ca = d8 + al
	uF = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uF) <= uint32(ca) {
		goto cD
	}
	kh = al
	ki = ke
cE:
	if d8 == 0 {
		cb = ca
		goto y
	}
	kj = 16
	base.MemoryCopy(m, kh+ki+kj, kf+kj, d8)
	cb = ca
y:
	kk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(kk)+12)) = cb
	kl = kk
cA:
	if j == 0 {
		ee = kl
		goto aa
	}
	km = 8544738
	kn = 8574633
	uJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	uK = Fn18585(m, km)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ko = Fn4536(m, uJ, km, uK)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		goto cF
	}
	uL = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.StepsLeft = b - 1
	uM = Fn18585(m, kn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uN = Fn4536(m, uL, kn, uM)
	a = m.M
	b = m.StepsLeft
	aR = uN
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if aR != 0 {
		goto cH
	}
	if aS != 0 {
		ee = aS
		goto aa
	}
	eg = 11
cI:
	m.StepsLeft = b - 1
	u5 = Fn5047(m, c+1232, eg, 0)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	u7 = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	eh = kB
	kC = eg
	kD = u7
cJ:
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = kC
	ei = 0
	kE = eh + kD
	u8 = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(kE)+23)) = u8
	CX = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(kE)+16)) = CX
	if j == ei {
		Z = ei
		aa = ei
		goto z
	}
cK:
	kF = 8544738
	kG = 8538822
	u9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	va = Fn18585(m, kF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kH = Fn4536(m, u9, kF, va)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto cL
	}
	vb = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.StepsLeft = b - 1
	vc = Fn18585(m, kG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vd = Fn4536(m, vb, kG, vc)
	a = m.M
	b = m.StepsLeft
	aT = vd
cM:
	if aT == 0 {
		goto A
	}
	kI = 0
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	switch ve - 6 {
	case 0:
		goto cN
	case 1:
		goto cO
	default:
		Z = kI
		aa = kI
	}
z:
	wC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if wC == 0 {
		S = Z
		p = aa
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	wD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	eX = Fn2801(m, wD)
	a = m.M
	b = m.StepsLeft
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if eY != 0 {
		goto cP
	}
	e0 = cn
cQ:
	m.StepsLeft = b - 1
	wG = Fn5047(m, c+208, e0, 0)
	a = m.M
	b = m.StepsLeft
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c)+208))
	wI = *(*int32)(unsafe.Add(a, uint32(lU)+12))
	lV = e0
	lW = lU
	lX = wI
cR:
	if cn != 0 {
		goto cS
	}
cT:
	wJ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(wJ)+12)) = lV
	m.StepsLeft = b - 1
	Fn4966(m, eX)
	a = m.M
	b = m.StepsLeft
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if e1 == 0 {
		goto cU
	}
	wL = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	e2 = wL + 1
	wM = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(e2) < uint32(wM) {
		lZ = e1
		e4 = e2
		goto cV
	}
	e3 = e2
cW:
	m.StepsLeft = b - 1
	wN = Fn5047(m, c+208, e3, 0)
	a = m.M
	b = m.StepsLeft
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	wP = *(*int32)(unsafe.Add(a, uint32(c)+208))
	lZ = wP
	e4 = e3
cV:
	wQ = 58
	*(*uint8)(unsafe.Add(a, uint32(lZ+e4+15))) = uint8(wQ)
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(l8)+12)) = e4
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l9 != 0 {
		goto cX
	}
	e9 = l8
cY:
	wY = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(e9+wY)+16)) = uint8(fa)
	s = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if s == fa {
		fd = fa
		goto ab
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(wZ) <= uint32(H) {
		goto cZ
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if w0&64 != 0 {
		goto ac
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if w1 != 1 {
		goto ac
	}
	m.StepsLeft = b - 1
	a9 = Fn5019(m, s, 1, H, 24)
	a = m.M
	b = m.StepsLeft
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = H
	w3 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = w3 & -513
	fb = a9
	fc = H
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = fc
	fd = fb
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	cp = fd
c0:
	w9 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	m.StepsLeft = b - 1
	ba = Fn913(m, cp+16, w9)
	a = m.M
	b = m.StepsLeft
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fe == 0 {
		goto c1
	}
	ml = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ff = ml + 21
	mm = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ff) < uint32(mm) {
		cq = fe
		mo = ml
		mp = mm
		cr = ff
		goto c2
	}
	fg = ff
c3:
	m.StepsLeft = b - 1
	xb = Fn5047(m, c+1232, fg, 0)
	a = m.M
	b = m.StepsLeft
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	mn = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xd = *(*int32)(unsafe.Add(a, uint32(mn)+12))
	xe = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	cq = mn
	mo = xd
	mp = xe
	cr = fg
c2:
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = cr
	fh = cq + mo
	CY = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(fh)+29)) = CY
	CZ = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(fh)+24)) = CZ
	C0 = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(fh)+16)) = C0
	fi = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = fi + cr
	if uint32(mp) <= uint32(bb) {
		goto c4
	}
	mr = cq
	ms = cr
c5:
	if fi != 0 {
		goto c6
	}
c7:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(mu)+12)) = bb
	fj = bb + 2
	xi = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xi) <= uint32(fj) {
		goto c8
	}
	mw = mu
	mx = bb
c9:
	xm = 2573
	*(*uint16)(unsafe.Add(a, uint32(mw+mx)+16)) = uint16(xm)
	xn = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xn)+12)) = fj
	if j == 0 {
		goto ae
	}
	xo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if xo == 0 {
		goto ae
	}
	bc = 0
	m.StepsLeft = b - 1
	Fn3160(m, l4, 3, bc, bc, bc, bc, bc)
	a = m.M
	b = m.StepsLeft
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
ae:
	m.StepsLeft = b - 1
	Fn4966(m, cp)
	a = m.M
	b = m.StepsLeft
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if my&64 != 0 {
		S = Z
		p = aa
		goto m
	}
	if my&128 != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	Fn4966(m, ba)
	a = m.M
	b = m.StepsLeft
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	S = Z
	p = aa
m:
	if p&8 != 0 {
		goto af
	}
	xs = *(*int32)(unsafe.Add(a, _consts[114]))
	if xs == 0 {
		goto af
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fk == 0 {
		goto db
	}
	mz = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = mz + 6
	xt = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fl) < uint32(xt) {
		mB = fk
		mC = fl
		mD = mz
		goto dc
	}
	fm = fl
dd:
	m.StepsLeft = b - 1
	xu = Fn5047(m, c+1232, fm, 0)
	a = m.M
	b = m.StepsLeft
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xw = *(*int32)(unsafe.Add(a, uint32(mA)+12))
	mB = mA
	mC = fm
	mD = xw
dc:
	mE = mB + mD
	xx = int32(*(*uint16)(unsafe.Add(a, _consts[115])))
	*(*uint16)(unsafe.Add(a, uint32(mE)+20)) = uint16(xx)
	xy = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(mE)+16)) = xy
	xz = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xz)+12)) = mC
	xA = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	Fn2802(m, c+1232, xA, 8590702)
	a = m.M
	b = m.StepsLeft
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fn == 0 {
		goto de
	}
	mF = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	fo = mF + 2
	xC = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fo) < uint32(xC) {
		mH = fn
		mI = fo
		mJ = mF
		goto df
	}
	fp = fo
dg:
	m.StepsLeft = b - 1
	xD = Fn5047(m, c+1232, fp, 0)
	a = m.M
	b = m.StepsLeft
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xF = *(*int32)(unsafe.Add(a, uint32(mG)+12))
	mH = mG
	mI = fp
	mJ = xF
df:
	xG = 2573
	*(*uint16)(unsafe.Add(a, uint32(mH+mJ)+16)) = uint16(xG)
	xH = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xH)+12)) = mI
af:
	if p&2 == 0 {
		goto dh
	}
di:
	if p&64 == 0 {
		goto dj
	}
dk:
	if j == 0 {
		goto ag
	}
	nf = 8544738
	ng = 8442909
	ye = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yf = Fn18585(m, nf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nh = Fn4536(m, ye, nf, yf)
	a = m.M
	b = m.StepsLeft
	if nh == 0 {
		goto dl
	}
	yg = *(*int32)(unsafe.Add(a, uint32(nh)))
	m.StepsLeft = b - 1
	yh = Fn18585(m, ng)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yi = Fn4536(m, yg, ng, yh)
	a = m.M
	b = m.StepsLeft
	cy = yi
dm:
	if cy == 0 {
		goto ag
	}
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+8)))
	if yj == 6 {
		ni = cy
		goto dn
	}
ag:
	ni = 13685692
dn:
	if p&1 != 0 {
		goto B
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ni)))
	if fD == 0 {
		goto B
	}
	yk = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if yk == 0 {
		goto B
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fE == 0 {
		goto do
	}
	nj = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	fF = nj + 12
	yl = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fF) < uint32(yl) {
		fH = fE
		nl = fF
		nm = nj
		goto dp
	}
	fG = fF
dq:
	m.StepsLeft = b - 1
	ym = Fn5047(m, c+1232, fG, 0)
	a = m.M
	b = m.StepsLeft
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yo = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	fH = nk
	nl = fG
	nm = yo
dp:
	*(*int32)(unsafe.Add(a, uint32(fH)+12)) = nl
	nn = fH + nm
	yp = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(nn)+24)) = yp
	C3 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(nn)+16)) = C3
	m.StepsLeft = b - 1
	Fn2802(m, c+1232, fD, 8442920)
	a = m.M
	b = m.StepsLeft
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fI == 0 {
		goto dr
	}
	no = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = no + 2
	yr = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fJ) < uint32(yr) {
		nq = fI
		nr = fJ
		ns = no
		goto ds
	}
	fK = fJ
dt:
	m.StepsLeft = b - 1
	ys = Fn5047(m, c+1232, fK, 0)
	a = m.M
	b = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yu = *(*int32)(unsafe.Add(a, uint32(np)+12))
	nq = np
	nr = fK
	ns = yu
ds:
	yv = 2573
	*(*uint16)(unsafe.Add(a, uint32(nq+ns)+16)) = uint16(yv)
	yw = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(yw)+12)) = nr
B:
	nt = l6 & 5
	if S != 0 {
		goto du
	}
	fU = p
dv:
	n0 = 0
	if base.B2i32(nt == n0)|base.B2i32(j == n0) != 0 {
		goto n
	}
	n1 = 8544738
	n2 = 8436135
	y7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	y8 = Fn18585(m, n1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n3 = Fn4536(m, y7, n1, y8)
	a = m.M
	b = m.StepsLeft
	if n3 == 0 {
		goto dw
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(n3)))
	m.StepsLeft = b - 1
	za = Fn18585(m, n2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zb = Fn4536(m, y9, n2, za)
	a = m.M
	b = m.StepsLeft
	aB = zb
dx:
	if aB == 0 {
		goto n
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if zc != 6 {
		goto n
	}
	zd = *(*int32)(unsafe.Add(a, uint32(aB)))
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+12))
	if ze == 0 {
		goto n
	}
	n4 = 16
	cE = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fU&n4 == 0 {
		goto dy
	}
	bk = cE
dz:
	if fU&32 == 0 {
		goto dA
	}
	cH = bk
dB:
	if cH == 0 {
		goto dC
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	f2 = ou + 2
	zB = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(f2) < uint32(zB) {
		ow = ou
		cI = f2
		ox = cH
		goto dD
	}
	f3 = f2
dE:
	m.StepsLeft = b - 1
	zC = Fn5047(m, c+1232, f3, 0)
	a = m.M
	b = m.StepsLeft
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zE = *(*int32)(unsafe.Add(a, uint32(ov)+12))
	ow = zE
	cI = f3
	ox = ov
dD:
	zF = 2573
	*(*uint16)(unsafe.Add(a, uint32(ow+ox)+16)) = uint16(zF)
	oy = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(oy)+12)) = cI
	oz = *(*int32)(unsafe.Add(a, uint32(aB)))
	f4 = *(*int32)(unsafe.Add(a, uint32(oz)+12))
	cJ = f4 + cI
	zG = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zG) <= uint32(cJ) {
		goto dF
	}
	oB = cI
	oC = oy
dG:
	if f4 == 0 {
		cK = cJ
		goto ah
	}
	oD = 16
	base.MemoryCopy(m, oB+oC+oD, oz+oD, f4)
	cK = cJ
ah:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(oJ)+12)) = cK
	m.StepsLeft = b - 1
	zP = Fn3165(m, f, oJ+16, cK)
	a = m.M
	b = m.StepsLeft
	zQ = m.ExcPending
	if zQ != 0 {
		goto a
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if zR == 0 {
		goto dH
	}
dI:
	I = jH & 12
	m.StepsLeft = b - 1
	zU = Fn3163(m, f)
	a = m.M
	b = m.StepsLeft
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	if zU != 0 {
		goto ai
	}
	oK = c + 1264
	m.StepsLeft = b - 1
	zW = Fn3170(m, f, oK, 127, c+204)
	a = m.M
	b = m.StepsLeft
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	if zW == 0 {
		goto ai
	}
	f8 = 0
	zY = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if 10 <= uint32(zY) {
		goto dJ
	}
	cM = f8
dK:
	if j == 0 {
		ge = f8
		goto aj
	}
	oZ = 8544738
	o0 = 8473901
	z1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	z2 = Fn18585(m, oZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o1 = Fn4536(m, z1, oZ, z2)
	a = m.M
	b = m.StepsLeft
	if o1 == 0 {
		goto dL
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(o1)))
	m.StepsLeft = b - 1
	z4 = Fn18585(m, o0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z5 = Fn4536(m, z3, o0, z4)
	a = m.M
	b = m.StepsLeft
	gd = z5
dM:
	if gd == 0 {
		ge = f8
		goto aj
	}
	m.StepsLeft = b - 1
	z6 = Fn4721(m, gd)
	a = m.M
	b = m.StepsLeft
	z7 = m.ExcPending
	if z7 != 0 {
		goto a
	}
	ge = z6
aj:
	gf = int32(uint32(l3&512)>>9) | ge
	if base.B2i32(cM == 101)|base.B2i32(99 < uint32(cM-100)) == 0 {
		goto C
	}
	bn = cM
dN:
	po = 200
	if uint32(bn-po) < uint32(po) {
		goto dO
	}
	cO = 403
	if bn == cO {
		goto dP
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(c)+204))
	pp = Ak
	gs = bn
dQ:
	if pp == 0 {
		goto dR
	}
dS:
	if j == 0 {
		goto ak
	}
	Am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Am == 0 {
		goto ak
	}
	pq = 0
	m.StepsLeft = b - 1
	Fn3160(m, l4, 9, 2, c+1264, gs, pq, pq)
	a = m.M
	b = m.StepsLeft
	An = m.ExcPending
	if An != 0 {
		goto a
	}
ak:
	gt = gs
al:
	gu = gf
	bo = gt
am:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if cP == 0 {
		goto an
	}
	ps = c + 1264 + cP
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(ps-1))))
	if Aq != 10 {
		goto an
	}
	gv = cP - 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = gv
	if gv == 0 {
		goto dT
	}
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(ps-2))))
	if Ar != 13 {
		T = gv
		goto D
	}
	pt = cP - 2
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = pt
	T = pt
D:
	m.StepsLeft = b - 1
	bp = Fn5014(m, T&-8+24)
	a = m.M
	b = m.StepsLeft
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bp))) = 94489280513
	pu = bp + 16
	if T != 0 {
		goto dU
	}
dV:
	Ax = 0
	*(*uint8)(unsafe.Add(a, uint32(T+pu))) = uint8(Ax)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bp
	Ay = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	Az = Fn4586(m, Ay, c+208)
	a = m.M
	b = m.StepsLeft
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	bq = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	AB = Fn3163(m, f)
	a = m.M
	b = m.StepsLeft
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	if AB != 0 {
		J = bq
		goto o
	}
	if bq != 0 {
		goto dW
	}
dX:
	pv = 0
	m.StepsLeft = b - 1
	k = Fn3170(m, f, pv, pv, c+208)
	a = m.M
	b = m.StepsLeft
	AE = m.ExcPending
	if AE != 0 {
		goto a
	}
	if k == 0 {
		J = k
		goto o
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch gx - 10 {
	case 0:
		goto ap
	default:
	case 3:
		goto dY
	}
	AH = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if AH == 0 {
		goto dZ
	}
	pw = 0
d0:
	m.StepsLeft = b - 1
	AI = Fn2803(m, l0, f, l4, l3, c+1416, k, c+208, bo, l7, c+1392)
	a = m.M
	b = m.StepsLeft
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	if AI != 0 {
		bq = k
		goto ao
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1400)))
	if AK&1 == 0 {
		goto d1
	}
	m.StepsLeft = b - 1
	AL = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	AM = m.ExcPending
	if AM != 0 {
		goto a
	}
	cU = k
	cV = I
	cW = u
E:
	V = cU
	g = 0
	ad = d
	ae = cV
	af = cW
h:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if bG != 0 {
		goto d2
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+1236)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if bH != 0 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+1420)) = 0
	if V != 0 {
		goto d6
	}
d7:
	qI = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if qI != 0 {
		goto d8
	}
d9:
	m.StepsLeft = b - 1
	Fn2707(m, ad)
	a = m.M
	b = m.StepsLeft
	CA = m.ExcPending
	if CA != 0 {
		goto a
	}
	if g != 0 {
		goto ea
	}
	hH = 0
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if q9 == hH {
		n = hH
		goto b
	}
	m.StepsLeft = b - 1
	Fn1389(m, q9)
	a = m.M
	b = m.StepsLeft
	CT = m.ExcPending
	if CT != 0 {
		goto a
	}
	n = hH
	goto b
eb:
	m.StepsLeft = b - 1
	Fn4966(m, O)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto l
i:
	m.StepsLeft = b - 1
	Fn2707(m, d)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	n = h
	goto b
ec:
	m.StepsLeft = b - 1
	Fn4966(m, D)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	goto i
aq:
	*(*int64)(unsafe.Add(a, uint32(c)+1248)) = rc
	sn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iF = 0
	iG = c + 1240
	m.StepsLeft = b - 1
	E = Fn819(m, O+16, sn, l3, 2, iF, iG, l4, c+1260, iF)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if E != 0 {
		goto ed
	}
ee:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	if iH != 0 {
		goto ef
	}
eg:
	iJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if iJ&64 != 0 {
		goto l
	}
	sv = *(*int32)(unsafe.Add(a, uint32(O)))
	iK = sv - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = iK
	if iK != 0 {
		goto l
	}
	if iJ&128 == 0 {
		goto eb
	}
	m.StepsLeft = b - 1
	Fn18598(m, O)
	a = m.M
	b = m.StepsLeft
	goto l
eh:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if sj == 5 {
		goto ei
	}
	m.StepsLeft = b - 1
	C9 = Fn4706(m, aL)
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	db = C9
ej:
	if base.F64_gt(db, float64(1.844674407370955e+13)) != 0 {
		goto ek
	}
	rb = base.I64_trunc_sat_f64_s(db)
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = rb
	O = D
	iE = bP
	bS = bQ
	j = 1
	aj = bR
	rc = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(db, base.F64_convert_i64_s(rb)), float64(1e+06))))
	goto aq
ar:
	CV = int64(*(*int32)(unsafe.Add(a, _consts[119])))
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = CV
	O = ix
	iE = iy
	bS = iz
	j = iB
	aj = iA
	rc = 0
	goto aq
F:
	sd = *(*int32)(unsafe.Add(a, uint32(l0)))
	iu = *(*int32)(unsafe.Add(a, uint32(sd)+20))
	iv = 8421040
	se = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	sf = Fn18585(m, iu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iw = Fn4536(m, se, iu, sf)
	a = m.M
	b = m.StepsLeft
	if iw == 0 {
		goto el
	}
	sg = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.StepsLeft = b - 1
	sh = Fn18585(m, iv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	si = Fn4536(m, sg, iv, sh)
	a = m.M
	b = m.StepsLeft
	aL = si
em:
	if aL != 0 {
		goto eh
	}
	ix = D
	iy = bP
	iz = bQ
	iA = bR
	iB = 1
	goto ar
as:
	if l4 != 0 {
		D = dA
		bP = dB
		bQ = dC
		bR = dD
		goto F
	}
	ix = dA
	iy = dB
	iz = dC
	iA = dD
	iB = 0
	goto ar
j:
	im = 10
	m.StepsLeft = b - 1
	in = Fn18577(m, l1, im)
	a = m.M
	b = m.StepsLeft
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	if r7 == im {
		goto en
	}
	io = 0
eo:
	if io != 0 {
		goto at
	}
	ip = 13
	m.StepsLeft = b - 1
	iq = Fn18577(m, l1, ip)
	a = m.M
	b = m.StepsLeft
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if r8 == ip {
		goto ep
	}
	ir = 0
eq:
	if ir != 0 {
		goto at
	}
	dA = t
	dB = 1
	dC = aJ
	dD = aK
	goto as
au:
	m.StepsLeft = b - 1
	rH = Fn18580(m, l2, 8903284)
	a = m.M
	b = m.StepsLeft
	h4 = rH + l2
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if rI != 0 {
		goto er
	}
	h5 = 0
es:
	if h5 != 0 {
		goto et
	}
	ds = 0
	if l4 == ds {
		aI = ds
		goto av
	}
	h6 = 8544738
	h7 = 8609570
	rK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rL = Fn18585(m, h6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h8 = Fn4536(m, rK, h6, rL)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		goto eu
	}
	rM = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.StepsLeft = b - 1
	rN = Fn18585(m, h7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rO = Fn4536(m, rM, h7, rN)
	a = m.M
	b = m.StepsLeft
	dt = rO
ev:
	if dt == 0 {
		aI = ds
		goto av
	}
	m.StepsLeft = b - 1
	rP = Fn4721(m, dt)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	aI = rP
av:
	h9 = *(*int32)(unsafe.Add(a, uint32(d)))
	rR = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	if rR != 5 {
		bN = h
		goto G
	}
	ia = h9 + 16
	ib = 8479099
	if ia == ib {
		goto ew
	}
	du = ia
	dv = ib
	dw = 5
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw == 0 {
		goto ey
	}
	dx = 1
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+uint32(_consts[120]))))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(rS)+uint32(_consts[120]))))
	if ic == id {
		du = du + dx
		dv = dv + dx
		dw = dw - dx
		goto ex
	}
	dy = ic - id
aw:
	if dy != 0 {
		bN = h
		goto G
	}
	ie = 1
	rU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if rU != 0 {
		bN = ie
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 443
	C = ie
ax:
	if l4 == 0 {
		goto p
	}
	rW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ig = *(*int32)(unsafe.Add(a, uint32(rW)+20))
	ih = 8389807
	rX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rY = Fn18585(m, ig)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ii = Fn4536(m, rX, ig, rY)
	a = m.M
	b = m.StepsLeft
	if ii == 0 {
		goto ez
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ii)))
	m.StepsLeft = b - 1
	r0 = Fn18585(m, ih)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r1 = Fn4536(m, rZ, ih, r0)
	a = m.M
	b = m.StepsLeft
	bO = r1
eA:
	if bO == 0 {
		goto p
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+8)))
	if r2 != 6 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(bO)))
	r3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if r3 == 0 {
		goto p
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if r4&64 == 0 {
		goto eB
	}
	ij = 1
	if aI == 0 {
		D = N
		bP = h
		bQ = ij
		bR = C
		goto F
	}
	t = N
	aJ = ij
	aK = C
	goto j
br:
	hP = dh + 16
	hQ = 8544738
	if hP == hQ {
		goto eC
	}
	di = hP
	dj = hQ
	dk = 4
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk == 0 {
		goto eE
	}
	dl = 1
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[120]))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(rp)+uint32(_consts[120]))))
	if hR == hS {
		di = di + dl
		dj = dj + dl
		dk = dk - dl
		goto eD
	}
	dm = hR - hS
ay:
	if dm == 0 {
		goto au
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)))
	rr = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	hU = hT
	hV = rr
	goto bs
eC:
	dm = 0
	goto ay
eE:
	dm = 0
	goto ay
bt:
	hW = hU + 16
	hX = 8479099
	if hW == hX {
		goto eF
	}
	dn = hW
	do = hX
	dp = 5
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dp == 0 {
		goto eH
	}
	dq = 1
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[120]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(rs)+uint32(_consts[120]))))
	if hY == hZ {
		dn = dn + dq
		do = do + dq
		dp = dp - dq
		goto eG
	}
	dr = hY - hZ
az:
	if dr == 0 {
		goto au
	}
	goto bu
eF:
	dr = 0
	goto az
eH:
	dr = 0
	goto az
bx:
	h3 = 1
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if rF&64 != 0 {
		t = ai
		aJ = h3
		aK = h
		goto j
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = rG + 1
	t = ai
	aJ = h3
	aK = h
	goto j
bv:
	bM = 0
	goto bw
er:
	h5 = h4
	goto es
et:
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 36, 8480803, 0)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto i
eu:
	dt = 0
	goto ev
G:
	rV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if rV != 0 {
		C = bN
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 80
	C = bN
	goto ax
ew:
	dy = 0
	goto aw
ey:
	dy = 0
	goto aw
p:
	CU = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = CU
	if C != 0 {
		goto eI
	}
	ik = 8547490
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ik
	m.StepsLeft = b - 1
	il = Fn4482(m, 0, 8757266, c+192)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	if aI == 0 {
		dA = il
		dB = h
		dC = h
		dD = C
		goto as
	}
	t = il
	aJ = h
	aK = C
	goto j
ez:
	bO = 0
	goto eA
eB:
	dz = 1
	r5 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = r5 + dz
	if aI != 0 {
		t = N
		aJ = dz
		aK = C
		goto j
	}
	D = N
	bP = h
	bQ = dz
	bR = C
	goto F
eI:
	ik = 8596645
	goto eJ
at:
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 61, 8476078, 0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2707(m, d)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if is&64 != 0 {
		n = h
		goto b
	}
	sb = *(*int32)(unsafe.Add(a, uint32(t)))
	it = sb - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = it
	if it != 0 {
		n = h
		goto b
	}
	if is&128 != 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	Fn4966(m, t)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	n = h
	goto b
en:
	io = in
	goto eo
ep:
	ir = iq
	goto eq
eK:
	m.StepsLeft = b - 1
	Fn18598(m, t)
	a = m.M
	b = m.StepsLeft
	n = h
	goto b
el:
	aL = 0
	goto em
ei:
	C8 = *(*float64)(unsafe.Add(a, uint32(aL)))
	db = C8
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 64, 8417383, c+176)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if iC&64 != 0 {
		goto i
	}
	sm = *(*int32)(unsafe.Add(a, uint32(D)))
	iD = sm - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = iD
	if iD != 0 {
		goto i
	}
	if iC&128 == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	Fn18598(m, D)
	a = m.M
	b = m.StepsLeft
	goto i
ed:
	m.StepsLeft = b - 1
	sp = Fn3164(m, E, 4, 0, iG)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	goto ee
ef:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = iH + 16
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 60, 8515931, c+160)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+4)))
	if ss&64 != 0 {
		goto aA
	}
	st = *(*int32)(unsafe.Add(a, uint32(bT)))
	iI = st - 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iI
	if iI != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn4966(m, bT)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = 0
	goto eg
bC:
	f = E
	goto v
bD:
	iM = 8596645
	iN = 8671972
	sz = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	sA = Fn18585(m, iM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iO = Fn4536(m, sz, iM, sA)
	a = m.M
	b = m.StepsLeft
	if iO == 0 {
		goto eL
	}
	sB = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.StepsLeft = b - 1
	sC = Fn18585(m, iN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sD = Fn4536(m, sB, iN, sC)
	a = m.M
	b = m.StepsLeft
	iP = sD
eM:
	if iP != 0 {
		dE = h
		goto bJ
	}
	goto bE
eL:
	iP = 0
	goto eM
bF:
	iQ = 6
	goto bG
bH:
	sG = *(*int32)(unsafe.Add(a, uint32(iR)+16))
	iS = sG
	goto bI
bK:
	dH = 8
	goto bM
bN:
	m.StepsLeft = b - 1
	sO = Fn5047(m, c+1392, bW, 0)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	sQ = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	i1 = sQ
	i2 = i0
	goto bO
bP:
	i3 = 16
	base.MemoryCopy(m, i1+i2+i3, iZ+i3, dI)
	goto bQ
bR:
	m.StepsLeft = b - 1
	sS = Fn5047(m, c+1392, bX, 0)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	i5 = sU
	goto bS
bU:
	m.StepsLeft = b - 1
	sZ = Fn5047(m, c+1392, aM, 0)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	s1 = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	je = s1
	jf = jd
	goto bV
bW:
	base.MemoryCopy(m, je+jf+16, jb+31, bZ)
	goto bX
bY:
	m.StepsLeft = b - 1
	s3 = Fn5047(m, c+1392, dL, 0)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	s5 = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	ji = s5
	dM = jh
	goto bZ
b0:
	aN = 0
	goto b1
b2:
	jn = *(*int32)(unsafe.Add(a, uint32(aN)))
	tk = *(*int32)(unsafe.Add(a, uint32(jn)+12))
	if tk == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	tl = Fn2798(m, jn+16, c+1392)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	goto f
b3:
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	td = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	te = *(*int32)(unsafe.Add(a, uint32(dN)+16))
	tf = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	dO = tf
	b0 = te
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO == 0 {
		goto f
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b0+8))))
	if tg == 6 {
		goto eO
	}
eP:
	dO = dO - 1
	b0 = b0 + (td<<1&8 ^ 24)
	goto eN
eO:
	th = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.StepsLeft = b - 1
	ti = Fn2798(m, th+16, c+1392)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	if ti == 0 {
		goto f
	}
	goto eP
b4:
	dR = 2
	goto b6
b7:
	aO = jt
	P = E
	goto ca
b8:
	ju = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if ju != 0 {
		goto eQ
	}
	jv = 0
eR:
	m.StepsLeft = b - 1
	Fn3201(m, jv)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto b9
eQ:
	tv = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	jv = tv
	goto eR
cb:
	f = 0
	goto v
cc:
	tF = *(*int32)(unsafe.Add(a, uint32(jz)+16))
	jA = tF
	goto cd
X:
	jB = 0
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 56, 8389768, jB)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tL = Fn3155(m, P, 3)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	jC = jB
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3201(m, jA)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	goto cg
aB:
	m.StepsLeft = b - 1
	Cp = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	Cq = m.ExcPending
	if Cq != 0 {
		goto a
	}
	qF = 0
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 62, qE, qF)
	a = m.M
	b = m.StepsLeft
	Cr = m.ExcPending
	if Cr != 0 {
		goto a
	}
	V = k
	g = qF
	ad = d
	ae = I
	af = u
	goto h
aC:
	U = 0
	m.StepsLeft = b - 1
	BO = Fn18585(m, g1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn2706(m, bL, g1, BO)
	a = m.M
	b = m.StepsLeft
	BP = m.ExcPending
	if BP != 0 {
		goto a
	}
	if K == 0 {
		goto eS
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g2 == 0 {
		L = U
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if g3 == 0 {
		L = U
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	BS = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	if aC != BS {
		L = U
		goto c
	}
	qc = 16
	qd = g2 + qc
	qe = g3 + qc
	if qd == qe {
		goto eT
	}
	g4 = qd
	g5 = qe
	g6 = aC
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g6 == 0 {
		goto eV
	}
	g7 = 1
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(BU)+uint32(_consts[120]))))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(BT)+uint32(_consts[120]))))
	if qf == qg {
		g4 = g4 + g7
		g5 = g5 + g7
		g6 = g6 - g7
		goto eU
	}
	g8 = qf - qg
aD:
	if g8 != 0 {
		L = U
		goto c
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g9 == 0 {
		L = U
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ha == 0 {
		L = U
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	BV = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	if aD != BV {
		L = U
		goto c
	}
	qh = 16
	qi = g9 + qh
	qj = ha + qh
	if qi == qj {
		goto eW
	}
	hb = qi
	hc = qj
	hd = aD
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hd == 0 {
		goto eY
	}
	he = 1
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(BX)+uint32(_consts[120]))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(BW)+uint32(_consts[120]))))
	if qk == ql {
		hb = hb + he
		hc = hc + he
		hd = hd - he
		goto eX
	}
	hf = qk - ql
aE:
	if hf != 0 {
		L = U
		goto c
	}
	qm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto eZ
	}
	hg = 80
e0:
	if qm != 0 {
		goto e1
	}
	qn = hg
e2:
	qo = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if qo != 0 {
		goto e3
	}
	qp = hg
e4:
	L = base.B2i32(qn == qp)
c:
	m.StepsLeft = b - 1
	Fn2707(m, d)
	a = m.M
	b = m.StepsLeft
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+208))
	qq = 8898601
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if qr != 0 {
		goto e5
	}
	qv = qq
e6:
	hl = qv
	hm = 0
aF:
	m.StepsLeft = b - 1
	B1 = Fn18479(m, hm)
	a = m.M
	b = m.StepsLeft
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	m.StepsLeft = b - 1
	B3 = Fn18479(m, B2)
	a = m.M
	b = m.StepsLeft
	if B1-B3 == 0 {
		goto e7
	}
e8:
	B9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	Ca = Fn2805(m, B9)
	a = m.M
	b = m.StepsLeft
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	if Ca != 0 {
		goto H
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	Cd = Fn2805(m, Cc)
	a = m.M
	b = m.StepsLeft
	Ce = m.ExcPending
	if Ce != 0 {
		goto a
	}
	if Cd != 0 {
		goto H
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	Cg = Fn2805(m, Cf)
	a = m.M
	b = m.StepsLeft
	Ch = m.ExcPending
	if Ch != 0 {
		goto a
	}
	if Cg != 0 {
		goto H
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(c)+208))
	qC = Ci
e9:
	if L != 0 {
		goto fa
	}
	ht = 10
fb:
	if uint32(bo-307) < 2 {
		goto fc
	}
	qD = ht
fd:
	m.StepsLeft = b - 1
	Cj = Fn2797(m, l0, qC, l2, l3, l4, d4-1, qD, l7)
	a = m.M
	b = m.StepsLeft
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
	hu = K
	hv = Cj
aG:
	Cn = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	Fn4966(m, Cn)
	a = m.M
	b = m.StepsLeft
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
	V = J
	g = hv
	ad = hu
	ae = I
	af = u
	goto h
aH:
	BL = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	Fn4966(m, BL)
	a = m.M
	b = m.StepsLeft
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	BN = *(*int32)(unsafe.Add(a, uint32(c)+208))
	g1 = BN
	goto aC
aI:
	BG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	BH = *(*int32)(unsafe.Add(a, uint32(d)))
	BI = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = BI
	qb = 16
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = BH + qb
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = BG + qb
	m.StepsLeft = b - 1
	BJ = Fn4480(m, c+208, 0, 8504163, c - -64)
	a = m.M
	b = m.StepsLeft
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	goto aH
ch:
	jG = 0
	cU = jG
	cV = jG
	cW = h
	goto E
ci:
	m.StepsLeft = b - 1
	tO = Fn3164(m, f, 5, 1, 0)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	u = tO
	goto cj
ck:
	aP = 0
	m.StepsLeft = b - 1
	Fn3160(m, l4, 2, aP, aP, aP, aP, aP)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	goto cl
cm:
	aQ = 0
	goto cn
co:
	tZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	v = tZ
	goto w
cp:
	b1 = 0
	goto cq
x:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if dX != 0 {
		goto fe
	}
	dZ = ak
ff:
	m.StepsLeft = b - 1
	ua = Fn5047(m, c+1232, dZ, 0)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	uc = *(*int32)(unsafe.Add(a, uint32(jU)+12))
	d0 = dZ
	jV = jU
	jW = uc
fg:
	if ak != 0 {
		goto fh
	}
fi:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(jY)+12)) = d0
	b3 = d0 + 1
	ud = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ud) <= uint32(b3) {
		goto fj
	}
	jZ = jY
fk:
	uh = 32
	*(*uint8)(unsafe.Add(a, uint32(b3+jZ+15))) = uint8(uh)
	d4 = v
	Y = b3
	goto cw
cs:
	t8 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if t8 != 1145128264 {
		X = v
		goto g
	}
	goto x
cr:
	dU = b2 + 16
	dV = 8787374
	jO = 3
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if jP == jQ {
		goto fm
	}
	jS = jP - jQ
fn:
	if jS == 0 {
		goto x
	}
	X = v
	goto g
fm:
	dW = 1
	jR = jO - dW
	if jR != 0 {
		dU = dU + dW
		dV = dV + dW
		jO = jR
		goto fl
	}
	jS = 0
	goto fn
fe:
	jT = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	dY = jT + ak
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(dY) < uint32(t9) {
		d0 = dY
		jV = dX
		jW = jT
		goto fg
	}
	dZ = dY
	goto ff
fh:
	jX = 16
	base.MemoryCopy(m, jV+jW+jX, b2+jX, ak)
	goto fi
fj:
	m.StepsLeft = b - 1
	ue = Fn5047(m, c+1232, b3, 0)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	ug = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	jZ = ug
	goto fk
ct:
	d3 = 4
	goto cv
cx:
	m.StepsLeft = b - 1
	d5 = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	b5 = Y + d5
	um = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(um) <= uint32(b5) {
		goto fo
	}
	j6 = Y
	j7 = b4
fp:
	if d5 == 0 {
		cb = b5
		goto y
	}
	base.MemoryCopy(m, j6+j7+16, l1, d5)
	cb = b5
	goto y
fo:
	m.StepsLeft = b - 1
	un = Fn5047(m, c+1232, b5, 0)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	up = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	j6 = up
	j7 = j5
	goto fp
Y:
	b8 = Y + 1
	uu = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uu) <= uint32(b8) {
		goto fq
	}
	kc = b4
fr:
	uy = 47
	*(*uint8)(unsafe.Add(a, uint32(kc+b8+15))) = uint8(uy)
	b9 = b8
	goto Z
cy:
	m.StepsLeft = b - 1
	ur = Fn5047(m, c+1232, b7, 0)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	ut = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	j9 = ut
	ka = j8
	goto cz
fq:
	m.StepsLeft = b - 1
	uv = Fn5047(m, c+1232, b8, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	kc = ux
	goto fr
cB:
	m.StepsLeft = b - 1
	uB = Fn5047(m, c+1232, al, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	uD = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	kd = uD
	goto cC
cD:
	m.StepsLeft = b - 1
	uG = Fn5047(m, c+1232, ca, 0)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	uI = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	kh = uI
	ki = kg
	goto cE
aa:
	kA = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	ef = kA + 11
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ef) < uint32(u4) {
		eh = ee
		kC = ef
		kD = kA
		goto cJ
	}
	eg = ef
	goto cI
cF:
	aR = 0
	goto cG
cH:
	if aS == 0 {
		goto fs
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	d9 = kp + 6
	uO = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(d9) < uint32(uO) {
		kr = aS
		ks = d9
		kt = kp
		goto ft
	}
	ea = d9
fu:
	m.StepsLeft = b - 1
	uP = Fn5047(m, c+1232, ea, 0)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	uR = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	kr = kq
	ks = ea
	kt = uR
ft:
	ku = kr + kt
	uS = int32(*(*uint16)(unsafe.Add(a, _consts[121])))
	*(*uint16)(unsafe.Add(a, uint32(ku)+20)) = uint16(uS)
	uT = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(ku)+16)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(uU)+12)) = ks
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if uV == 5 {
		goto fv
	}
	m.StepsLeft = b - 1
	Db = Fn4706(m, aR)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	re = Db
fw:
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = re
	m.StepsLeft = b - 1
	Fn5050(m, c+1232, 8819260, c+144)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if eb == 0 {
		goto fx
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = kv + 2
	uY = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ec) < uint32(uY) {
		kx = eb
		ky = ec
		kz = kv
		goto fy
	}
	ed = ec
fz:
	m.StepsLeft = b - 1
	uZ = Fn5047(m, c+1232, ed, 0)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	u1 = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	kx = kw
	ky = ed
	kz = u1
fy:
	u2 = 2573
	*(*uint16)(unsafe.Add(a, uint32(kx+kz)+16)) = uint16(u2)
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(u3)+12)) = ky
	goto cK
fs:
	ea = 6
	goto fu
fv:
	Da = *(*float64)(unsafe.Add(a, uint32(aR)))
	re = Da
	goto fw
fx:
	ed = 2
	goto fz
A:
	lS = 0
	Z = lS
	aa = lS
	goto z
cL:
	aT = 0
	goto cM
e:
	if i == 0 {
		goto A
	}
	kY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if kY == 0 {
		goto fA
	}
	ep = i + 16
	m.StepsLeft = b - 1
	o = Fn5024(m, ep, kY)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if vB&64 != 0 {
		goto fB
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(k1) <= 1 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k1 - 1
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	aW = Fn5014(m, an&-8+24)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 94489280513
	k2 = aW + 16
	if an != 0 {
		goto fD
	}
fE:
	vG = 0
	*(*uint8)(unsafe.Add(a, uint32(an+k2))) = uint8(vG)
	eq = an
	q = aW
aJ:
	e = q + 16
	aX = e
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) < uint32(e+eq) {
		goto fG
	}
	if l6&5 == 0 {
		goto fH
	}
fI:
	if uint32(l6) < 8 {
		goto aK
	}
	lb = 8565152
	m.StepsLeft = b - 1
	lc = Fn18585(m, lb)
	a = m.M
	b = m.StepsLeft
	y = e
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if vV != 0 {
		goto fJ
	}
	lf = 8682782
	m.StepsLeft = b - 1
	lg = Fn18585(m, lf)
	a = m.M
	b = m.StepsLeft
	z = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if v1 != 0 {
		goto fK
	}
	if bS != 0 {
		goto aK
	}
	lj = 8565146
	m.StepsLeft = b - 1
	lk = Fn18585(m, lj)
	a = m.M
	b = m.StepsLeft
	A = e
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if v7 != 0 {
		goto fL
	}
aK:
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if wd == 0 {
		goto fM
	}
	F = o
fN:
	ln = e
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	at = Fn18593(m, ln, 8852646)
	a = m.M
	b = m.StepsLeft
	lo = 0
	if base.B2i32(at == lo)|base.B2i32(e == at) != 0 {
		goto fP
	}
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(at-1))))
	if wf != 10 {
		goto aL
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(at-2))))
	if wg != 13 {
		goto aL
	}
	eL = 1
fQ:
	lp = e
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	au = Fn18593(m, lp, 8852594)
	a = m.M
	b = m.StepsLeft
	lq = 0
	if base.B2i32(au == lq)|base.B2i32(e == au) != 0 {
		goto fS
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(au-1))))
	if wh != 10 {
		goto aM
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(au-2))))
	if wi != 13 {
		goto aM
	}
	lr = 1
fT:
	if lr != 0 {
		goto fU
	}
	eM = eL
fV:
	ls = e
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	av = Fn18593(m, ls, 8852994)
	a = m.M
	b = m.StepsLeft
	lt = 0
	if base.B2i32(av == lt)|base.B2i32(e == av) != 0 {
		goto fX
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(av-1))))
	if wj != 10 {
		goto aN
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(av-2))))
	if wk != 13 {
		goto aN
	}
	lu = 1
fY:
	if lu != 0 {
		goto fZ
	}
	eN = eM
f0:
	lv = e
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aw = Fn18593(m, lv, 8852948)
	a = m.M
	b = m.StepsLeft
	lw = 0
	if base.B2i32(aw == lw)|base.B2i32(e == aw) != 0 {
		goto f2
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(aw-1))))
	if wl != 10 {
		goto aO
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(aw-2))))
	if wm != 13 {
		goto aO
	}
	lx = 1
f3:
	if lx != 0 {
		goto f4
	}
	eO = eN
f5:
	ly = e
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ax = Fn18593(m, ly, 8853066)
	a = m.M
	b = m.StepsLeft
	lz = 0
	if base.B2i32(ax == lz)|base.B2i32(e == ax) != 0 {
		goto f7
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(ax-1))))
	if wn != 10 {
		goto aP
	}
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(ax-2))))
	if wo != 13 {
		goto aP
	}
	lA = 1
f8:
	if lA != 0 {
		goto f9
	}
	eP = eO
ga:
	lB = e
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn18593(m, lB, 8853169)
	a = m.M
	b = m.StepsLeft
	lC = 0
	if base.B2i32(ay == lC)|base.B2i32(e == ay) != 0 {
		goto gc
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(ay-1))))
	if wp != 10 {
		goto aQ
	}
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(ay-2))))
	if wq != 13 {
		goto aQ
	}
	lD = 1
gd:
	if lD != 0 {
		goto ge
	}
	eQ = eP
gf:
	lE = e
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	az = Fn18593(m, lE, 8852930)
	a = m.M
	b = m.StepsLeft
	lF = 0
	if base.B2i32(az == lF)|base.B2i32(e == az) != 0 {
		goto gh
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	if wr != 10 {
		goto aR
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(az-2))))
	if ws != 13 {
		goto aR
	}
	lG = 1
gi:
	if lG != 0 {
		goto gj
	}
	R = eQ
gk:
	if bS&aj == 0 {
		r = q
		G = F
		B = R
		goto d
	}
	m.StepsLeft = b - 1
	aA = Fn18593(m, e, 8852942)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		r = q
		G = F
		B = R
		goto d
	}
	if aA != e {
		goto gl
	}
gm:
	lH = aA - q + F
	a8 = aA
	cl = lH - 16
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a8) <= uint32(e) {
		goto aS
	}
	lI = a8 - 1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if base.B2i32(lJ != 32)&base.B2i32(lJ != 9) != 0 {
		goto aS
	}
	a8 = lI
	cl = cl - 1
	goto gn
cN:
	kX = *(*int32)(unsafe.Add(a, uint32(aT)))
	vx = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	if vx == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	vy = Fn1571(m, kX, 3)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	i = vy
	goto e
cO:
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aT)))
	vf = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	vg = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	vh = *(*int32)(unsafe.Add(a, uint32(ej)+20))
	cc = vg
	ek = vh
	Q = 0
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ek != 0 {
		goto gq
	}
	if Q == 0 {
		goto gr
	}
	eo = 0
	vs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*uint8)(unsafe.Add(a, uint32(Q+vs)+16)) = uint8(eo)
	kV = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if kV == eo {
		i = eo
		goto e
	}
	m.StepsLeft = b - 1
	cf = Fn1571(m, kV, 3)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if aU == 0 {
		i = cf
		goto e
	}
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if vu&64 != 0 {
		i = cf
		goto e
	}
	vv = *(*int32)(unsafe.Add(a, uint32(aU)))
	kW = vv - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kW
	if kW != 0 {
		i = cf
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, aU)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	i = cf
	goto e
gq:
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(cc+8))))
	if vi == 6 {
		goto gs
	}
	kU = Q
gt:
	cc = cc + (vf<<1&8 ^ 24)
	ek = ek - 1
	Q = kU
	goto gp
gs:
	kJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	if Q != 0 {
		goto gu
	}
	em = cd
gv:
	m.StepsLeft = b - 1
	vk = Fn5047(m, c+208, em, 0)
	a = m.M
	b = m.StepsLeft
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+208))
	vm = *(*int32)(unsafe.Add(a, uint32(kL)+12))
	ce = em
	kM = kL
	kN = vm
gw:
	if cd != 0 {
		goto gx
	}
gy:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(kP)+12)) = ce
	en = ce + 2
	vn = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(vn) <= uint32(en) {
		goto gz
	}
	kR = kP
	kS = ce
gA:
	vr = 2573
	*(*uint16)(unsafe.Add(a, uint32(kS+kR)+16)) = uint16(vr)
	kT = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(kT)+12)) = en
	kU = kT
	goto gt
gu:
	kK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	el = kK + cd
	vj = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(el) < uint32(vj) {
		ce = el
		kM = Q
		kN = kK
		goto gw
	}
	em = el
	goto gv
gx:
	kO = 16
	base.MemoryCopy(m, kM+kN+kO, kJ+kO, cd)
	goto gy
gz:
	m.StepsLeft = b - 1
	vo = Fn5047(m, c+208, en, 0)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	vq = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	kR = kQ
	kS = vq
	goto gA
gr:
	i = 0
	goto e
d:
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if wz&64 != 0 {
		goto aT
	}
	wA = *(*int32)(unsafe.Add(a, uint32(r)))
	lR = wA - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = lR
	if lR != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn4966(m, r)
	a = m.M
	b = m.StepsLeft
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
aT:
	if B&4 != 0 {
		S = G
		p = B
		goto m
	}
	Z = G
	aa = B
	goto z
fA:
	kZ = 0
	r = i
	G = kZ
	B = kZ
	goto d
fB:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	aV = Fn5014(m, am&-8+24)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aV))) = 94489280513
	k0 = aV + 16
	if am != 0 {
		goto gB
	}
gC:
	vD = 0
	*(*uint8)(unsafe.Add(a, uint32(am+k0))) = uint8(vD)
	eq = am
	q = aV
	goto aJ
gB:
	base.MemoryCopy(m, k0, ep, am)
	goto gC
fC:
	vE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eq = vE
	q = i
	goto aJ
fD:
	base.MemoryCopy(m, k2, ep, an)
	goto fE
fG:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(vH)+uint32(_consts[120]))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(vI)
	aX = aX + 1
	goto fF
fH:
	k3 = 8612987
	m.StepsLeft = b - 1
	k4 = Fn18585(m, k3)
	a = m.M
	b = m.StepsLeft
	w = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if vJ != 0 {
		goto gD
	}
	k7 = 8660644
	m.StepsLeft = b - 1
	k8 = Fn18585(m, k7)
	a = m.M
	b = m.StepsLeft
	x = e
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if vP != 0 {
		goto gE
	}
	goto fI
aU:
	m.StepsLeft = b - 1
	vO = Fn2806(m, w)
	a = m.M
	b = m.StepsLeft
	w = vO
	goto L
gD:
	m.StepsLeft = b - 1
	vK = Fn18587(m, w, k3, k4)
	a = m.M
	b = m.StepsLeft
	if vK != 0 {
		goto aU
	}
	er = w + k4
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if base.B2i32(es == 9)|base.B2i32(es == 32) != 0 {
		goto gG
	}
	if es != 58 {
		goto aU
	}
	k5 = w
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aY = Fn2806(m, k5)
	a = m.M
	b = m.StepsLeft
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if base.B2i32(et == 9)|base.B2i32(et == 32) != 0 {
		k5 = aY
		goto gH
	}
	if et != 0 {
		ao = w
		goto aV
	}
	aZ = w
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aZ) <= uint32(e) {
		ao = aZ
		goto aV
	}
	k6 = aZ - 1
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	switch vL - 10 {
	case 0, 3:
		aZ = k6
		goto gI
	default:
		ao = aZ
	}
aV:
	m.StepsLeft = b - 1
	vM = Fn18585(m, aY)
	a = m.M
	b = m.StepsLeft
	cg = vM + 1
	eu = 0
	vN = base.B2i32(cg == eu)
	if vN == eu {
		goto gJ
	}
gK:
	if cg == eu {
		w = ao
		goto L
	}
	base.MemoryCopy(m, ao, aY, cg)
	w = ao
	goto L
gG:
	er = er + 1
	goto gF
gJ:
	base.MemoryCopy(m, o+(ao-e), o+(aY-e), cg)
	goto gK
aW:
	m.StepsLeft = b - 1
	vU = Fn2806(m, x)
	a = m.M
	b = m.StepsLeft
	x = vU
	goto M
gE:
	m.StepsLeft = b - 1
	vQ = Fn18587(m, x, k7, k8)
	a = m.M
	b = m.StepsLeft
	if vQ != 0 {
		goto aW
	}
	ev = x + k8
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if base.B2i32(ew == 9)|base.B2i32(ew == 32) != 0 {
		goto gM
	}
	if ew != 58 {
		goto aW
	}
	k9 = x
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a0 = Fn2806(m, k9)
	a = m.M
	b = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if base.B2i32(ex == 9)|base.B2i32(ex == 32) != 0 {
		k9 = a0
		goto gN
	}
	if ex != 0 {
		ap = x
		goto aX
	}
	a1 = x
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) <= uint32(e) {
		ap = a1
		goto aX
	}
	la = a1 - 1
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	switch vR - 10 {
	case 0, 3:
		a1 = la
		goto gO
	default:
		ap = a1
	}
aX:
	m.StepsLeft = b - 1
	vS = Fn18585(m, a0)
	a = m.M
	b = m.StepsLeft
	ch = vS + 1
	ey = 0
	vT = base.B2i32(ch == ey)
	if vT == ey {
		goto gP
	}
gQ:
	if ch == ey {
		x = ap
		goto M
	}
	base.MemoryCopy(m, ap, a0, ch)
	x = ap
	goto M
gM:
	ev = ev + 1
	goto gL
gP:
	base.MemoryCopy(m, o+(ap-e), o+(a0-e), ch)
	goto gQ
aY:
	m.StepsLeft = b - 1
	v0 = Fn2806(m, y)
	a = m.M
	b = m.StepsLeft
	y = v0
	goto I
fJ:
	m.StepsLeft = b - 1
	vW = Fn18587(m, y, lb, lc)
	a = m.M
	b = m.StepsLeft
	if vW != 0 {
		goto aY
	}
	ez = y + lc
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if base.B2i32(eA == 9)|base.B2i32(eA == 32) != 0 {
		goto gS
	}
	if eA != 58 {
		goto aY
	}
	ld = y
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a2 = Fn2806(m, ld)
	a = m.M
	b = m.StepsLeft
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if base.B2i32(eB == 9)|base.B2i32(eB == 32) != 0 {
		ld = a2
		goto gT
	}
	if eB != 0 {
		aq = y
		goto aZ
	}
	a3 = y
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a3) <= uint32(e) {
		aq = a3
		goto aZ
	}
	le = a3 - 1
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	switch vX - 10 {
	case 0, 3:
		a3 = le
		goto gU
	default:
		aq = a3
	}
aZ:
	m.StepsLeft = b - 1
	vY = Fn18585(m, a2)
	a = m.M
	b = m.StepsLeft
	ci = vY + 1
	eC = 0
	vZ = base.B2i32(ci == eC)
	if vZ == eC {
		goto gV
	}
gW:
	if ci == eC {
		y = aq
		goto I
	}
	base.MemoryCopy(m, aq, a2, ci)
	y = aq
	goto I
gS:
	ez = ez + 1
	goto gR
gV:
	base.MemoryCopy(m, o+(aq-e), o+(a2-e), ci)
	goto gW
a0:
	m.StepsLeft = b - 1
	v6 = Fn2806(m, z)
	a = m.M
	b = m.StepsLeft
	z = v6
	goto J
fK:
	m.StepsLeft = b - 1
	v2 = Fn18587(m, z, lf, lg)
	a = m.M
	b = m.StepsLeft
	if v2 != 0 {
		goto a0
	}
	eD = z + lg
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if base.B2i32(eE == 9)|base.B2i32(eE == 32) != 0 {
		goto gY
	}
	if eE != 58 {
		goto a0
	}
	lh = z
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a4 = Fn2806(m, lh)
	a = m.M
	b = m.StepsLeft
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if base.B2i32(eF == 9)|base.B2i32(eF == 32) != 0 {
		lh = a4
		goto gZ
	}
	if eF != 0 {
		ar = z
		goto a1
	}
	a5 = z
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a5) <= uint32(e) {
		ar = a5
		goto a1
	}
	li = a5 - 1
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	switch v3 - 10 {
	case 0, 3:
		a5 = li
		goto g0
	default:
		ar = a5
	}
a1:
	m.StepsLeft = b - 1
	v4 = Fn18585(m, a4)
	a = m.M
	b = m.StepsLeft
	cj = v4 + 1
	eG = 0
	v5 = base.B2i32(cj == eG)
	if v5 == eG {
		goto g1
	}
g2:
	if cj == eG {
		z = ar
		goto J
	}
	base.MemoryCopy(m, ar, a4, cj)
	z = ar
	goto J
gY:
	eD = eD + 1
	goto gX
g1:
	base.MemoryCopy(m, o+(ar-e), o+(a4-e), cj)
	goto g2
a2:
	m.StepsLeft = b - 1
	wc = Fn2806(m, A)
	a = m.M
	b = m.StepsLeft
	A = wc
	goto K
fL:
	m.StepsLeft = b - 1
	v8 = Fn18587(m, A, lj, lk)
	a = m.M
	b = m.StepsLeft
	if v8 != 0 {
		goto a2
	}
	eH = A + lk
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if base.B2i32(eI == 9)|base.B2i32(eI == 32) != 0 {
		goto g4
	}
	if eI != 58 {
		goto a2
	}
	ll = A
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a6 = Fn2806(m, ll)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if base.B2i32(eJ == 9)|base.B2i32(eJ == 32) != 0 {
		ll = a6
		goto g5
	}
	if eJ != 0 {
		as = A
		goto a3
	}
	a7 = A
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a7) <= uint32(e) {
		as = a7
		goto a3
	}
	lm = a7 - 1
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	switch v9 - 10 {
	case 0, 3:
		a7 = lm
		goto g6
	default:
		as = a7
	}
a3:
	m.StepsLeft = b - 1
	wa = Fn18585(m, a6)
	a = m.M
	b = m.StepsLeft
	ck = wa + 1
	eK = 0
	wb = base.B2i32(ck == eK)
	if wb == eK {
		goto g7
	}
g8:
	if ck == eK {
		A = as
		goto K
	}
	base.MemoryCopy(m, as, a6, ck)
	A = as
	goto K
g4:
	eH = eH + 1
	goto g3
g7:
	base.MemoryCopy(m, o+(as-e), o+(a6-e), ck)
	goto g8
fM:
	m.StepsLeft = b - 1
	Fn4966(m, o)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	F = 0
	goto fN
aL:
	ln = at + 1
	goto fO
fP:
	eL = base.B2i32(at != lo)
	goto fQ
aM:
	lp = au + 1
	goto fR
fS:
	lr = base.B2i32(au != lq)
	goto fT
fU:
	eM = eL | 2
	goto fV
aN:
	ls = av + 1
	goto fW
fX:
	lu = base.B2i32(av != lt)
	goto fY
fZ:
	eN = eM | 8
	goto f0
aO:
	lv = aw + 1
	goto f1
f2:
	lx = base.B2i32(aw != lw)
	goto f3
f4:
	eO = eN | 4
	goto f5
aP:
	ly = ax + 1
	goto f6
f7:
	lA = base.B2i32(ax != lz)
	goto f8
f9:
	eP = eO | 16
	goto ga
aQ:
	lB = ay + 1
	goto gb
gc:
	lD = base.B2i32(ay != lC)
	goto gd
ge:
	eQ = eP | 32
	goto gf
aR:
	lE = az + 1
	goto gg
gh:
	lG = base.B2i32(az != lF)
	goto gi
gj:
	R = eQ | 64
	goto gk
gl:
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(aA-1))))
	if wt != 10 {
		r = q
		G = F
		B = R
		goto d
	}
	goto gm
g9:
	cm = aA + 20
	eR = lH + 4
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	switch eS - 10 {
	case 0, 3:
		goto a4
	case 1, 2:
		goto hb
	default:
	}
	if eS == 0 {
		goto a4
	}
hb:
	lK = 1
	cm = cm + lK
	eR = eR + lK
	goto ha
aS:
	goto g9
hc:
	eT = cm
	eU = eR
	lL = eS
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = lL & 255
	switch lM - 10 {
	case 0, 3:
		goto he
	case 1, 2:
		goto hf
	default:
	}
	if lM == 0 {
		goto hg
	}
hf:
	m.StepsLeft = b - 1
	wv = Fn18585(m, eT)
	a = m.M
	b = m.StepsLeft
	lP = wv + 1
	if lP == 0 {
		r = q
		G = F
		B = R
		goto d
	}
	base.MemoryCopy(m, cl, eU, lP)
	r = q
	G = F
	B = R
	goto d
a4:
	goto hc
hg:
	if a8 != e {
		goto hh
	}
	m.StepsLeft = b - 1
	Fn4966(m, F)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	r = q
	G = 0
	B = R
	goto d
he:
	lN = 1
	lO = eT + lN
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	eT = lO
	eU = eU + lN
	lL = wu
	goto hd
hh:
	eV = a8
	eW = cl
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eV) <= uint32(e) {
		goto hj
	}
	lQ = eV - 1
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(lQ))))
	switch ww - 10 {
	case 0, 3:
		goto hk
	default:
	}
hj:
	wx = 0
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(wx)
	r = q
	G = F
	B = R
	goto d
hk:
	eV = lQ
	eW = eW - 1
	goto hi
cP:
	lT = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	eZ = lT + cn
	wF = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(eZ) < uint32(wF) {
		lV = eZ
		lW = eY
		lX = lT
		goto cR
	}
	e0 = eZ
	goto cQ
cS:
	lY = 16
	base.MemoryCopy(m, lW+lX+lY, eX+lY, cn)
	goto cT
cU:
	e3 = 1
	goto cW
hl:
	w8 = *(*int32)(unsafe.Add(a, _consts[123]))
	cp = w8
	goto c0
cX:
	m.StepsLeft = b - 1
	e5 = Fn2801(m, l9)
	a = m.M
	b = m.StepsLeft
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if e6 != 0 {
		goto hm
	}
	e8 = co
hn:
	m.StepsLeft = b - 1
	wT = Fn5047(m, c+208, e8, 0)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+208))
	wV = *(*int32)(unsafe.Add(a, uint32(mb)+12))
	mc = e8
	md = mb
	me = wV
ho:
	if co != 0 {
		goto hp
	}
hq:
	wW = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(wW)+12)) = mc
	m.StepsLeft = b - 1
	Fn4966(m, e5)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if mg == 0 {
		goto hl
	}
	e9 = mg
	goto cY
hm:
	ma = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = ma + co
	wS = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(e7) < uint32(wS) {
		mc = e7
		md = e6
		me = ma
		goto ho
	}
	e8 = e7
	goto hn
hp:
	mf = 16
	base.MemoryCopy(m, md+me+mf, e5+mf, co)
	goto hq
cZ:
	fd = s
	goto ab
ac:
	m.StepsLeft = b - 1
	ab = Fn5014(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = 94489280513
	mh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(H) < uint32(mh) {
		goto hr
	}
	mi = mh
hs:
	mj = mi + 1
	if mj != 0 {
		goto ht
	}
hu:
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if w5&64 != 0 {
		fb = ab
		fc = H
		goto ad
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = w6 - 1
	w7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fb = ab
	fc = w7
	goto ad
hr:
	mi = H
	goto hs
ht:
	mk = 16
	base.MemoryCopy(m, ab+mk, s+mk, mj)
	goto hu
c1:
	fg = 21
	goto c3
c4:
	m.StepsLeft = b - 1
	xf = Fn5047(m, c+1232, bb, 0)
	a = m.M
	b = m.StepsLeft
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xh = *(*int32)(unsafe.Add(a, uint32(mq)+12))
	mr = mq
	ms = xh
	goto c5
c6:
	mt = 16
	base.MemoryCopy(m, mr+ms+mt, ba+mt, fi)
	goto c7
c8:
	m.StepsLeft = b - 1
	xj = Fn5047(m, c+1232, fj, 0)
	a = m.M
	b = m.StepsLeft
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xl = *(*int32)(unsafe.Add(a, uint32(mv)+12))
	mw = mv
	mx = xl
	goto c9
da:
	m.StepsLeft = b - 1
	Fn18598(m, ba)
	a = m.M
	b = m.StepsLeft
	S = Z
	p = aa
	goto m
db:
	fm = 6
	goto dd
de:
	fp = 2
	goto dg
dh:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fq == 0 {
		goto hv
	}
	mK = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	fr = mK + 6
	xI = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fr) < uint32(xI) {
		cs = fr
		mM = fq
		mN = mK
		goto hw
	}
	fs = fr
hx:
	m.StepsLeft = b - 1
	xJ = Fn5047(m, c+1232, fs, 0)
	a = m.M
	b = m.StepsLeft
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xL = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	cs = fs
	mM = mL
	mN = xL
hw:
	mO = mM + mN
	xM = int32(*(*uint16)(unsafe.Add(a, _consts[124])))
	*(*uint16)(unsafe.Add(a, uint32(mO)+20)) = uint16(xM)
	xN = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(mO)+16)) = xN
	mP = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(mP)+12)) = cs
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(mQ)+12))
	ct = ft + cs
	xO = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xO) <= uint32(ct) {
		goto hy
	}
	mS = cs
	mT = mP
hz:
	if ft != 0 {
		goto hA
	}
hB:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto hC
	}
	if base.B2i32(cu == 0)|base.B2i32(cu == 80) != 0 {
		be = bd
		goto N
	}
hD:
	cv = ct + 1
	xS = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xS) <= uint32(cv) {
		goto hE
	}
	mV = bd
hF:
	xW = 58
	*(*uint8)(unsafe.Add(a, uint32(mV+cv+15))) = uint8(xW)
	fu = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = cv
	xX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(mW)
	cw = xX
	fv = c + 208
	mX = mW
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = 10
	mZ = base.I32_div_u_s(cw, mY)
	xY = cw - mZ*mY | 48
	*(*uint8)(unsafe.Add(a, uint32(fv+30))) = uint8(xY)
	m0 = 1
	m1 = fv - m0
	cx = mX + m0
	if 9 < uint32(cw) {
		cw = mZ
		fv = m1
		mX = cx
		goto hG
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	fw = m2 + cx
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xZ) <= uint32(fw) {
		goto hH
	}
	m4 = m2
	m5 = fu
hI:
	if cx != 0 {
		goto hJ
	}
hK:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(m6)+12)) = fw
	be = m6
N:
	m7 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	fx = m7 + 2
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(x3) <= uint32(fx) {
		goto hL
	}
	m9 = be
	na = m7
hM:
	x7 = 2573
	*(*uint16)(unsafe.Add(a, uint32(m9+na)+16)) = uint16(x7)
	x8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(x8)+12)) = fx
	goto di
hv:
	fs = 6
	goto hx
hy:
	m.StepsLeft = b - 1
	xP = Fn5047(m, c+1232, ct, 0)
	a = m.M
	b = m.StepsLeft
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
	mR = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xR = *(*int32)(unsafe.Add(a, uint32(mR)+12))
	mS = xR
	mT = mR
	goto hz
hA:
	mU = 16
	base.MemoryCopy(m, mS+mT+mU, mQ+mU, ft)
	goto hB
hC:
	if cu == 0 {
		be = bd
		goto N
	}
	if cu != 443 {
		goto hD
	}
	be = bd
	goto N
hE:
	m.StepsLeft = b - 1
	xT = Fn5047(m, c+1232, cv, 0)
	a = m.M
	b = m.StepsLeft
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	xV = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	mV = xV
	goto hF
hH:
	m.StepsLeft = b - 1
	x0 = Fn5047(m, c+1232, fw, 0)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	x2 = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	m4 = x2
	m5 = m3
	goto hI
hJ:
	base.MemoryCopy(m, m4+m5+16, m1+31, cx)
	goto hK
hL:
	m.StepsLeft = b - 1
	x4 = Fn5047(m, c+1232, fx, 0)
	a = m.M
	b = m.StepsLeft
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	x6 = *(*int32)(unsafe.Add(a, uint32(m8)+12))
	m9 = m8
	na = x6
	goto hM
dj:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fy == 0 {
		goto hN
	}
	nb = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	fz = nb + 19
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fz) < uint32(x9) {
		fB = fy
		nd = fz
		ne = nb
		goto hO
	}
	fA = fz
hP:
	m.StepsLeft = b - 1
	ya = Fn5047(m, c+1232, fA, 0)
	a = m.M
	b = m.StepsLeft
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yc = *(*int32)(unsafe.Add(a, uint32(nc)+12))
	fB = nc
	nd = fA
	ne = yc
hO:
	*(*int32)(unsafe.Add(a, uint32(fB)+12)) = nd
	fC = fB + ne
	yd = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(fC)+31)) = yd
	C1 = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(fC)+24)) = C1
	C2 = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(fC)+16)) = C2
	goto dk
hN:
	fA = 19
	goto hP
dl:
	cy = 0
	goto dm
do:
	fG = 12
	goto dq
dr:
	fK = 2
	goto dt
du:
	fL = 0
	if j&(base.B2i32(p&16 == fL)&base.B2i32(nt != fL)) == fL {
		goto q
	}
	nu = 8544738
	nv = 8436135
	yx = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yy = Fn18585(m, nu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nw = Fn4536(m, yx, nu, yy)
	a = m.M
	b = m.StepsLeft
	if nw == 0 {
		goto hQ
	}
	yz = *(*int32)(unsafe.Add(a, uint32(nw)))
	m.StepsLeft = b - 1
	yA = Fn18585(m, nv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yB = Fn4536(m, yz, nv, yA)
	a = m.M
	b = m.StepsLeft
	bf = yB
hR:
	if bf == 0 {
		goto q
	}
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if yC != 6 {
		goto q
	}
	yD = *(*int32)(unsafe.Add(a, uint32(bf)))
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+12))
	if yE == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fM == 0 {
		goto hS
	}
	nx = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	fN = nx + 16
	yF = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fN) < uint32(yF) {
		nz = fN
		nA = nx
		bg = fM
		goto hT
	}
	fO = fN
hU:
	m.StepsLeft = b - 1
	yG = Fn5047(m, c+1232, fO, 0)
	a = m.M
	b = m.StepsLeft
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yI = *(*int32)(unsafe.Add(a, uint32(ny)+12))
	nz = fO
	nA = yI
	bg = ny
hT:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = nz
	nB = 0
	nC = nA + bg
	C4 = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(nC)+24)) = C4
	C5 = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(nC)+16)) = C5
	yJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(nB)
	cz = yK
	fP = c + 208
	nD = nB
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = 10
	nF = base.I32_div_u_s(cz, nE)
	yL = cz - nF*nE | 48
	*(*uint8)(unsafe.Add(a, uint32(fP+30))) = uint8(yL)
	nG = 1
	nH = fP - nG
	cA = nD + nG
	if 9 < uint32(cz) {
		cz = nF
		fP = nH
		nD = cA
		goto hV
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = nI + cA
	yM = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(yM) <= uint32(bh) {
		goto hW
	}
	nK = nI
	nL = bg
hX:
	if cA != 0 {
		goto hY
	}
hZ:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nM)+12)) = bh
	fQ = bh + 2
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(yQ) <= uint32(fQ) {
		goto h0
	}
	nO = nM
	nP = bh
h1:
	yU = 2573
	*(*uint16)(unsafe.Add(a, uint32(nO+nP)+16)) = uint16(yU)
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nQ)+12)) = fQ
	cB = nQ
	nR = p | 16
h2:
	m.StepsLeft = b - 1
	cC = Fn18585(m, S)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto h3
	}
	fS = cC
h4:
	m.StepsLeft = b - 1
	yX = Fn5047(m, c+1232, fS, 0)
	a = m.M
	b = m.StepsLeft
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yZ = *(*int32)(unsafe.Add(a, uint32(nT)+12))
	cD = fS
	nU = nT
	nV = yZ
h5:
	if cC != 0 {
		goto h6
	}
h7:
	nW = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nW)+12)) = cD
	fT = cD + 2
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(y0) <= uint32(fT) {
		goto h8
	}
	nY = nW
	nZ = cD
h9:
	y4 = 2573
	*(*uint16)(unsafe.Add(a, uint32(nZ+nY)+16)) = uint16(y4)
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(y5)+12)) = fT
	m.StepsLeft = b - 1
	Fn4966(m, S)
	a = m.M
	b = m.StepsLeft
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	fU = nR
	goto dv
q:
	yV = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	cB = yV
	nR = p
	goto h2
hQ:
	bf = 0
	goto hR
hS:
	fO = 16
	goto hU
hW:
	m.StepsLeft = b - 1
	yN = Fn5047(m, c+1232, bh, 0)
	a = m.M
	b = m.StepsLeft
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yP = *(*int32)(unsafe.Add(a, uint32(nJ)+12))
	nK = yP
	nL = nJ
	goto hX
hY:
	base.MemoryCopy(m, nK+nL+16, nH+31, cA)
	goto hZ
h0:
	m.StepsLeft = b - 1
	yR = Fn5047(m, c+1232, fQ, 0)
	a = m.M
	b = m.StepsLeft
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yT = *(*int32)(unsafe.Add(a, uint32(nN)+12))
	nO = nN
	nP = yT
	goto h1
h3:
	nS = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	fR = nS + cC
	yW = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fR) < uint32(yW) {
		cD = fR
		nU = cB
		nV = nS
		goto h5
	}
	fS = fR
	goto h4
h6:
	base.MemoryCopy(m, nU+nV+16, S, cC)
	goto h7
h8:
	m.StepsLeft = b - 1
	y1 = Fn5047(m, c+1232, fT, 0)
	a = m.M
	b = m.StepsLeft
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	y3 = *(*int32)(unsafe.Add(a, uint32(nX)+12))
	nY = nX
	nZ = y3
	goto h9
n:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if f5 == 0 {
		goto ia
	}
	oE = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	f6 = oE + 2
	zK = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(f6) < uint32(zK) {
		oG = f6
		oH = f5
		oI = oE
		goto ib
	}
	f7 = f6
ic:
	m.StepsLeft = b - 1
	zL = Fn5047(m, c+1232, f7, 0)
	a = m.M
	b = m.StepsLeft
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zN = *(*int32)(unsafe.Add(a, uint32(oF)+12))
	oG = f7
	oH = oF
	oI = zN
ib:
	zO = 2573
	*(*uint16)(unsafe.Add(a, uint32(oH+oI)+16)) = uint16(zO)
	cK = oG
	goto ah
dw:
	aB = 0
	goto dx
dy:
	if cE != 0 {
		goto id
	}
	fW = n4
ie:
	m.StepsLeft = b - 1
	zg = Fn5047(m, c+1232, fW, 0)
	a = m.M
	b = m.StepsLeft
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zi = *(*int32)(unsafe.Add(a, uint32(n6)+12))
	n7 = fW
	n8 = zi
	bi = n6
ig:
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = n7
	n9 = 0
	oa = n8 + bi
	C6 = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(oa)+24)) = C6
	C7 = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(oa)+16)) = C7
	zj = *(*int32)(unsafe.Add(a, uint32(aB)))
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(n9)
	cF = zk
	fX = c + 208
	ob = n9
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = 10
	od = base.I32_div_u_s(cF, oc)
	zl = cF - od*oc | 48
	*(*uint8)(unsafe.Add(a, uint32(fX+30))) = uint8(zl)
	oe = 1
	of = fX - oe
	cG = ob + oe
	if 9 < uint32(cF) {
		cF = od
		fX = of
		ob = cG
		goto ih
	}
	og = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = og + cG
	zm = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zm) <= uint32(bj) {
		goto ii
	}
	oi = og
	oj = bi
ij:
	if cG != 0 {
		goto ik
	}
il:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(ok)+12)) = bj
	fY = bj + 2
	zq = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zq) <= uint32(fY) {
		goto im
	}
	om = ok
	on = bj
in:
	zu = 2573
	*(*uint16)(unsafe.Add(a, uint32(om+on)+16)) = uint16(zu)
	oo = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(oo)+12)) = fY
	bk = oo
	goto dz
id:
	n5 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	fV = n5 + 16
	zf = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fV) < uint32(zf) {
		n7 = fV
		n8 = n5
		bi = cE
		goto ig
	}
	fW = fV
	goto ie
ii:
	m.StepsLeft = b - 1
	zn = Fn5047(m, c+1232, bj, 0)
	a = m.M
	b = m.StepsLeft
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	oh = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zp = *(*int32)(unsafe.Add(a, uint32(oh)+12))
	oi = zp
	oj = oh
	goto ij
ik:
	base.MemoryCopy(m, oi+oj+16, of+31, cG)
	goto il
im:
	m.StepsLeft = b - 1
	zr = Fn5047(m, c+1232, fY, 0)
	a = m.M
	b = m.StepsLeft
	zs = m.ExcPending
	if zs != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zt = *(*int32)(unsafe.Add(a, uint32(ol)+12))
	om = ol
	on = zt
	goto in
dA:
	if bk == 0 {
		goto io
	}
	op = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	fZ = op + 49
	zv = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fZ) < uint32(zv) {
		or = fZ
		os = op
		f1 = bk
		goto ip
	}
	f0 = fZ
iq:
	m.StepsLeft = b - 1
	zw = Fn5047(m, c+1232, f0, 0)
	a = m.M
	b = m.StepsLeft
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zy = *(*int32)(unsafe.Add(a, uint32(oq)+12))
	or = f0
	os = zy
	f1 = oq
ip:
	base.MemoryCopy(m, os+f1+16, int32(8992613), int32(49))
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = or
	ot = 0
	m.StepsLeft = b - 1
	Fn3092(m, l0, l4, l3, 8, ot, 63, 8747392, ot)
	a = m.M
	b = m.StepsLeft
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	zA = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	cH = zA
	goto dB
io:
	f0 = 49
	goto iq
dC:
	f3 = 2
	goto dE
dF:
	m.StepsLeft = b - 1
	zH = Fn5047(m, c+1232, cJ, 0)
	a = m.M
	b = m.StepsLeft
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zJ = *(*int32)(unsafe.Add(a, uint32(oA)+12))
	oB = zJ
	oC = oA
	goto dG
ia:
	f7 = 2
	goto ic
dH:
	m.StepsLeft = b - 1
	zS = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l7))) = zS
	goto dI
ai:
	m.StepsLeft = b - 1
	BD = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	qa = 0
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 60, 8944742, qa)
	a = m.M
	b = m.StepsLeft
	BF = m.ExcPending
	if BF != 0 {
		goto a
	}
	cU = qa
	cV = I
	cW = u
	goto E
dJ:
	f9 = oK | 9
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = f9 + 1
	ga = int32(*(*int8)(unsafe.Add(a, uint32(f9))))
	oL = ga & 255
	if base.B2i32(oL == 32)|base.B2i32(4294967290 < uint32(ga-14)) != 0 {
		f9 = cL
		goto ir
	}
	oM = 1
	switch oL - 43 {
	case 0:
		oN = oM
		goto a5
	default:
	case 2:
		goto is
	}
	oO = cL - 1
	oP = ga
	oQ = oM
it:
	oR = 0
	oS = oP - 48
	if uint32(oS) <= 9 {
		goto iu
	}
	gc = oR
iv:
	if oQ != 0 {
		goto iw
	}
	oY = gc
ix:
	cM = oY
	goto dK
a5:
	zZ = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	oO = cL
	oP = zZ
	oQ = oN
	goto it
is:
	oN = 0
	goto a5
iu:
	gb = oO + 1
	oT = oS
	oU = oR
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = 10
	oW = oU*oV - oT
	z0 = int32(*(*int8)(unsafe.Add(a, uint32(gb))))
	oX = z0 - 48
	if uint32(oX) < uint32(oV) {
		gb = gb + 1
		oT = oX
		oU = oW
		goto iy
	}
	gc = oW
	goto iv
iw:
	oY = 0 - gc
	goto ix
dL:
	gd = 0
	goto dM
dP:
	if j == 0 {
		gt = cO
		goto al
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Ao == 0 {
		gu = gf
		bo = cO
		goto am
	}
	pr = 0
	m.StepsLeft = b - 1
	Fn3160(m, l4, 10, 2, c+1264, 403, pr, pr)
	a = m.M
	b = m.StepsLeft
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	gt = cO
	goto al
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	z8 = Fn3163(m, f)
	a = m.M
	b = m.StepsLeft
	z9 = m.ExcPending
	if z9 != 0 {
		goto a
	}
	if z8 != 0 {
		goto a6
	}
	o2 = c + 1264
	m.StepsLeft = b - 1
	Aa = Fn3170(m, f, o2, 127, c+204)
	a = m.M
	b = m.StepsLeft
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	if Aa == 0 {
		goto a6
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if uint32(o3) < 6 {
		goto C
	}
	o4 = 8890911
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	if o5 != 0 {
		goto iz
	}
	o9 = o4
iA:
	gk = o9
	gl = 0
a7:
	m.StepsLeft = b - 1
	Ae = Fn18479(m, gl)
	a = m.M
	b = m.StepsLeft
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	m.StepsLeft = b - 1
	Ag = Fn18479(m, Af)
	a = m.M
	b = m.StepsLeft
	if Ae-Ag != 0 {
		goto C
	}
	gm = o3
iB:
	if uint32(gm) < 10 {
		pp = gm
		gs = 0
		goto dQ
	}
	gn = c + 1264 | 9
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = gn + 1
	gp = int32(*(*int8)(unsafe.Add(a, uint32(gn))))
	pa = gp & 255
	if base.B2i32(pa == 32)|base.B2i32(4294967290 < uint32(gp-14)) != 0 {
		gn = cN
		goto iC
	}
	pb = 1
	switch pa - 43 {
	case 0:
		pc = pb
		goto a8
	default:
	case 2:
		goto iD
	}
	pd = cN - 1
	pe = gp
	pf = pb
iE:
	pg = 0
	ph = pe - 48
	if uint32(ph) <= 9 {
		goto iF
	}
	gr = pg
iG:
	if pf != 0 {
		goto iH
	}
	pn = gr
iI:
	bn = pn
	goto dN
iJ:
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+204))
	gm = Ah
	goto iB
a6:
	goto iJ
iz:
	gg = c + 1265
	bl = o4
	gh = 5
	bm = o5
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	o6 = 0
	if base.B2i32(gi == o6)|base.B2i32(gh == o6) != 0 {
		gk = bl
		gl = bm
		goto a7
	}
	if bm != gi {
		goto iL
	}
iM:
	gj = 1
	o7 = bl + gj
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if o8 != 0 {
		gg = gg + gj
		bl = o7
		gh = gh - gj
		bm = o8
		goto iK
	}
	o9 = o7
	goto iA
iL:
	m.StepsLeft = b - 1
	Ac = Fn18479(m, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ad = Fn18479(m, gi)
	a = m.M
	b = m.StepsLeft
	if Ac != Ad {
		gk = bl
		gl = bm
		goto a7
	}
	goto iM
a8:
	Ai = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	pd = cN
	pe = Ai
	pf = pc
	goto iE
iD:
	pc = 0
	goto a8
iF:
	gq = pd + 1
	pi = ph
	pj = pg
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = 10
	pl = pj*pk - pi
	Aj = int32(*(*int8)(unsafe.Add(a, uint32(gq))))
	pm = Aj - 48
	if uint32(pm) < uint32(pk) {
		gq = gq + 1
		pi = pm
		pj = pl
		goto iN
	}
	gr = pl
	goto iG
iH:
	pn = 0 - gr
	goto iI
dO:
	gu = 1
	bo = bn
	goto am
dR:
	Al = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(Al)
	goto dS
an:
	gw = 0
	m.StepsLeft = b - 1
	As = Fn3170(m, f, gw, gw, gw)
	a = m.M
	b = m.StepsLeft
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, As)
	a = m.M
	b = m.StepsLeft
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	Av = *(*int32)(unsafe.Add(a, uint32(c)+204))
	T = Av
	goto D
dT:
	T = 0
	goto D
dU:
	base.MemoryCopy(m, pu, c+1264, T)
	goto dV
iO:
	AU = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if AU != 0 {
		goto iP
	}
iQ:
	if gu&1 != 0 {
		goto iR
	}
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1401)))
	if AZ != 1 {
		V = J
		g = f
		ad = d
		ae = I
		af = u
		goto h
	}
iS:
	if gf&base.B2i32(d4 < 2) != 0 {
		V = J
		g = f
		ad = d
		ae = I
		af = u
		goto h
	}
	pF = 0
	pG = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if base.B2i32(j == pF)|base.B2i32(pG == pF) != 0 {
		goto a9
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A0 == 0 {
		goto a9
	}
	cT = 0
	m.StepsLeft = b - 1
	Fn3160(m, l4, 6, cT, pG, cT, cT, cT)
	a = m.M
	b = m.StepsLeft
	A1 = m.ExcPending
	if A1 != 0 {
		goto a
	}
a9:
	m.StepsLeft = b - 1
	A2 = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	A3 = m.ExcPending
	if A3 != 0 {
		goto a
	}
	pH = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if pH != 0 {
		goto iT
	}
iU:
	l = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if l != 0 {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 1264
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 60, 8515675, c+16)
	a = m.M
	b = m.StepsLeft
	BC = m.ExcPending
	if BC != 0 {
		goto a
	}
	cU = J
	cV = I
	cW = u
	goto E
o:
	goto iO
dW:
	m.StepsLeft = b - 1
	Fn4966(m, bq)
	a = m.M
	b = m.StepsLeft
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	goto dX
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+208))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if gy != 0 {
		goto iW
	}
	gA = cS
iX:
	m.StepsLeft = b - 1
	AQ = Fn5047(m, c+1416, gA, 0)
	a = m.M
	b = m.StepsLeft
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	AS = *(*int32)(unsafe.Add(a, uint32(pA)+12))
	pB = gA
	pC = pA
	pD = AS
iY:
	if cS != 0 {
		goto iZ
	}
i0:
	AT = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	*(*int32)(unsafe.Add(a, uint32(AT)+12)) = pB
	bq = k
	goto ao
d1:
	if pw != 0 {
		J = k
		goto o
	}
	goto ba
dZ:
	if base.B2i32(gx == 9)|base.B2i32(gx == 32) != 0 {
		qE = 8944960
		goto aB
	}
	px = c + 208
	AN = *(*int32)(unsafe.Add(a, uint32(px)))
	ac = AN + k - 1
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(ac) < uint32(k) {
		goto i2
	}
	switch cQ - 9 {
	case 0:
		goto O
	case 1, 4:
		goto i3
	case 2, 3:
		goto i4
	default:
	}
	if cQ == 32 {
		goto O
	}
i4:
	cR = ac + 1
bb:
	AO = 0
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(AO)
	*(*int32)(unsafe.Add(a, uint32(px))) = cR - k
	goto ba
ap:
	AG = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if AG == 0 {
		J = k
		goto o
	}
	pw = 1
	goto d0
dY:
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if AF == 10 {
		goto ap
	}
	qE = 8945020
	goto aB
O:
	br = ac - 1
i5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(br) < uint32(k) {
		goto bc
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if base.B2i32(py != 32)&base.B2i32(py != 9) != 0 {
		goto bc
	}
	br = br - 1
	goto i5
i2:
	if base.B2i32(cQ == 9)|base.B2i32(cQ == 32) != 0 {
		goto O
	}
	cR = ac + 1
	goto bb
i3:
	ac = ac - 1
	goto i1
i6:
	cR = br + 1
	goto bb
bc:
	goto i6
iW:
	pz = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	gz = pz + cS
	AP = *(*int32)(unsafe.Add(a, uint32(c)+1420))
	if uint32(gz) < uint32(AP) {
		pB = gz
		pC = gy
		pD = pz
		goto iY
	}
	gA = gz
	goto iX
iZ:
	base.MemoryCopy(m, pC+pD+16, k, cS)
	goto i0
iP:
	pE = 0
	m.StepsLeft = b - 1
	AV = Fn2803(m, l0, f, l4, l3, c+1416, pE, pE, bo, l7, c+1392)
	a = m.M
	b = m.StepsLeft
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
	goto iQ
iR:
	AX = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if AX == 0 {
		V = J
		g = f
		ad = d
		ae = I
		af = u
		goto h
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1401)))
	if AY&1 != 0 {
		goto iS
	}
	V = J
	g = f
	ad = d
	ae = I
	af = u
	goto h
iT:
	m.StepsLeft = b - 1
	Fn1389(m, pH)
	a = m.M
	b = m.StepsLeft
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = 0
	goto iU
iV:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	pI = *(*int32)(unsafe.Add(a, uint32(c)+1408))
	if 8 <= uint32(pI) {
		goto i7
	}
i8:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 0
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Bp != 47 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1404)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l
P:
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto ja
	}
	if g0 == 80 {
		goto aI
	}
jb:
	Bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	By = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g0
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Bz
	p9 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = By + p9
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Bx + p9
	m.StepsLeft = b - 1
	BA = Fn4480(m, c+208, 0, 8504394, c+80)
	a = m.M
	b = m.StepsLeft
	BB = m.ExcPending
	if BB != 0 {
		goto a
	}
	goto aH
r:
	*(*int32)(unsafe.Add(a, uint32(c)+1404)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	g1 = l
	goto aC
i7:
	pJ = 8898601
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if pK != 0 {
		goto jc
	}
	pO = pJ
jd:
	gF = pO
	gG = 0
bd:
	m.StepsLeft = b - 1
	A7 = Fn18479(m, gG)
	a = m.M
	b = m.StepsLeft
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	m.StepsLeft = b - 1
	A9 = Fn18479(m, A8)
	a = m.M
	b = m.StepsLeft
	if A7-A9 == 0 {
		goto r
	}
	pP = 8898460
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if pQ != 0 {
		goto je
	}
	pU = pP
jf:
	gL = pU
	gM = 0
be:
	m.StepsLeft = b - 1
	Bc = Fn18479(m, gM)
	a = m.M
	b = m.StepsLeft
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	m.StepsLeft = b - 1
	Be = Fn18479(m, Bd)
	a = m.M
	b = m.StepsLeft
	if Bc-Be == 0 {
		goto r
	}
	pV = 8898609
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if pW != 0 {
		goto jg
	}
	p0 = pV
jh:
	gR = p0
	gS = 0
bf:
	m.StepsLeft = b - 1
	Bh = Fn18479(m, gS)
	a = m.M
	b = m.StepsLeft
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	m.StepsLeft = b - 1
	Bj = Fn18479(m, Bi)
	a = m.M
	b = m.StepsLeft
	if Bh-Bj == 0 {
		goto r
	}
	p1 = 8898469
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if p2 != 0 {
		goto ji
	}
	p6 = p1
jj:
	gX = p6
	gY = 0
bg:
	m.StepsLeft = b - 1
	Bm = Fn18479(m, gY)
	a = m.M
	b = m.StepsLeft
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	m.StepsLeft = b - 1
	Bo = Fn18479(m, Bn)
	a = m.M
	b = m.StepsLeft
	if Bm-Bo == 0 {
		goto r
	}
	goto i8
jc:
	gB = l + 1
	bs = pJ
	gC = 6
	bt = pK
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	pL = 0
	if base.B2i32(gD == pL)|base.B2i32(gC == pL) != 0 {
		gF = bs
		gG = bt
		goto bd
	}
	if bt != gD {
		goto jl
	}
jm:
	gE = 1
	pM = bs + gE
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if pN != 0 {
		gB = gB + gE
		bs = pM
		gC = gC - gE
		bt = pN
		goto jk
	}
	pO = pM
	goto jd
jl:
	m.StepsLeft = b - 1
	A5 = Fn18479(m, bt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A6 = Fn18479(m, gD)
	a = m.M
	b = m.StepsLeft
	if A5 != A6 {
		gF = bs
		gG = bt
		goto bd
	}
	goto jm
je:
	gH = l + 1
	bu = pP
	gI = 7
	bv = pQ
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	pR = 0
	if base.B2i32(gJ == pR)|base.B2i32(gI == pR) != 0 {
		gL = bu
		gM = bv
		goto be
	}
	if bv != gJ {
		goto jo
	}
jp:
	gK = 1
	pS = bu + gK
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if pT != 0 {
		gH = gH + gK
		bu = pS
		gI = gI - gK
		bv = pT
		goto jn
	}
	pU = pS
	goto jf
jo:
	m.StepsLeft = b - 1
	Ba = Fn18479(m, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bb = Fn18479(m, gJ)
	a = m.M
	b = m.StepsLeft
	if Ba != Bb {
		gL = bu
		gM = bv
		goto be
	}
	goto jp
jg:
	gN = l + 1
	bw = pV
	gO = 5
	bx = pW
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	pX = 0
	if base.B2i32(gP == pX)|base.B2i32(gO == pX) != 0 {
		gR = bw
		gS = bx
		goto bf
	}
	if bx != gP {
		goto jr
	}
js:
	gQ = 1
	pY = bw + gQ
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if pZ != 0 {
		gN = gN + gQ
		bw = pY
		gO = gO - gQ
		bx = pZ
		goto jq
	}
	p0 = pY
	goto jh
jr:
	m.StepsLeft = b - 1
	Bf = Fn18479(m, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bg = Fn18479(m, gP)
	a = m.M
	b = m.StepsLeft
	if Bf != Bg {
		gR = bw
		gS = bx
		goto bf
	}
	goto js
ji:
	gT = l + 1
	by = p1
	gU = 6
	bz = p2
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	p3 = 0
	if base.B2i32(gV == p3)|base.B2i32(gU == p3) != 0 {
		gX = by
		gY = bz
		goto bg
	}
	if bz != gV {
		goto ju
	}
jv:
	gW = 1
	p4 = by + gW
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if p5 != 0 {
		gT = gT + gW
		by = p4
		gU = gU - gW
		bz = p5
		goto jt
	}
	p6 = p4
	goto jj
ju:
	m.StepsLeft = b - 1
	Bk = Fn18479(m, bz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bl = Fn18479(m, gV)
	a = m.M
	b = m.StepsLeft
	if Bk != Bl {
		gX = by
		gY = bz
		goto bg
	}
	goto jv
i9:
	if uint32(pI) < 2 {
		goto bh
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p7 == 0 {
		goto bh
	}
	bA = p7 + 16
	m.StepsLeft = b - 1
	Bq = Fn18585(m, bA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gZ = Fn18573(m, bA, 47, Bq+1)
	a = m.M
	b = m.StepsLeft
	if gZ != bA {
		goto jw
	}
	p8 = 0
jx:
	if p8 == 0 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gZ - bA + 1
	m.StepsLeft = b - 1
	Bt = Fn4480(m, c+204, 0, 8506156, c+128)
	a = m.M
	b = m.StepsLeft
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	goto P
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l
	m.StepsLeft = b - 1
	Bv = Fn4480(m, c+204, 0, 8506196, c+96)
	a = m.M
	b = m.StepsLeft
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	goto P
jw:
	p8 = gZ
	goto jx
jy:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	m.StepsLeft = b - 1
	Br = Fn4480(m, c+204, 0, 8506196, c+112)
	a = m.M
	b = m.StepsLeft
	Bs = m.ExcPending
	if Bs != 0 {
		goto a
	}
	goto P
ja:
	if g0 != 443 {
		goto jb
	}
	goto aI
eS:
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = BQ
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 61, 8515699, c+32)
	a = m.M
	b = m.StepsLeft
	BR = m.ExcPending
	if BR != 0 {
		goto a
	}
	hu = d
	hv = 0
	goto aG
eT:
	g8 = 0
	goto aD
eV:
	g8 = base.B2i32(uint32(aC) < uint32(aC)) - base.B2i32(uint32(aC) < uint32(aC))
	goto aD
eW:
	hf = 0
	goto aE
eY:
	hf = base.B2i32(uint32(aD) < uint32(aD)) - base.B2i32(uint32(aD) < uint32(aD))
	goto aE
eZ:
	hg = 443
	goto e0
e1:
	qn = qm
	goto e2
e3:
	qp = qo
	goto e4
H:
	Cl = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Cl
	m.StepsLeft = b - 1
	Fn3094(m, l0, l4, l3, 61, 8515699, c+48)
	a = m.M
	b = m.StepsLeft
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	hu = K
	hv = 0
	goto aG
e5:
	hh = bB + 1
	bC = qq
	hi = 6
	bD = qr
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	qs = 0
	if base.B2i32(hj == qs)|base.B2i32(hi == qs) != 0 {
		hl = bC
		hm = bD
		goto aF
	}
	if bD != hj {
		goto jA
	}
jB:
	hk = 1
	qt = bC + hk
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	if qu != 0 {
		hh = hh + hk
		bC = qt
		hi = hi - hk
		bD = qu
		goto jz
	}
	qv = qt
	goto e6
jA:
	m.StepsLeft = b - 1
	BZ = Fn18479(m, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B0 = Fn18479(m, hj)
	a = m.M
	b = m.StepsLeft
	if BZ != B0 {
		hl = bC
		hm = bD
		goto aF
	}
	goto jB
e7:
	qw = 8898460
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if qx != 0 {
		goto jC
	}
	qB = qw
jD:
	hr = qB
	hs = 0
bi:
	m.StepsLeft = b - 1
	B6 = Fn18479(m, hs)
	a = m.M
	b = m.StepsLeft
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	m.StepsLeft = b - 1
	B8 = Fn18479(m, B7)
	a = m.M
	b = m.StepsLeft
	if B6-B8 == 0 {
		qC = bB
		goto e9
	}
	goto e8
jC:
	hn = bB + 1
	bE = qw
	ho = 7
	bF = qx
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	qy = 0
	if base.B2i32(hp == qy)|base.B2i32(ho == qy) != 0 {
		hr = bE
		hs = bF
		goto bi
	}
	if bF != hp {
		goto jF
	}
jG:
	hq = 1
	qz = bE + hq
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	if qA != 0 {
		hn = hn + hq
		bE = qz
		ho = ho - hq
		bF = qA
		goto jE
	}
	qB = qz
	goto jD
jF:
	m.StepsLeft = b - 1
	B4 = Fn18479(m, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B5 = Fn18479(m, hp)
	a = m.M
	b = m.StepsLeft
	if B4 != B5 {
		hr = bE
		hs = bF
		goto bi
	}
	goto jG
fa:
	ht = l6&8 | 2
	goto fb
fc:
	qD = ht | 4
	goto fd
d2:
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if Cs&64 != 0 {
		goto bj
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(bG)))
	qG = Ct - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qG
	if qG != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn4966(m, bG)
	a = m.M
	b = m.StepsLeft
	Cu = m.ExcPending
	if Cu != 0 {
		goto a
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+1232)) = 0
	goto d3
d4:
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if Cv&64 != 0 {
		goto bk
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(bH)))
	qH = Cw - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qH
	if qH != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn4966(m, bH)
	a = m.M
	b = m.StepsLeft
	Cx = m.ExcPending
	if Cx != 0 {
		goto a
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+1416)) = 0
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn4966(m, V)
	a = m.M
	b = m.StepsLeft
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn4966(m, qI)
	a = m.M
	b = m.StepsLeft
	Cz = m.ExcPending
	if Cz != 0 {
		goto a
	}
	goto d9
ea:
	if jE == 0 {
		goto bl
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l7)))
	CB = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = qJ
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = CB
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hw
	if qJ&65280 == 0 {
		goto bl
	}
	CC = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = CC + 1
bl:
	if j == 0 {
		goto Q
	}
	qK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if qK == 0 {
		goto Q
	}
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(qK)+16)) = qL
	CD = *(*int32)(unsafe.Add(a, uint32(l4)))
	qM = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	*(*int32)(unsafe.Add(a, uint32(CD)+20)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(l4)))
	CE = *(*int32)(unsafe.Add(a, uint32(qN)+12))
	*(*int32)(unsafe.Add(a, uint32(qN)+12)) = CE | 1
	CF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if CF == qL {
		goto Q
	}
	cX = 0
	m.StepsLeft = b - 1
	Fn3160(m, l4, 7, cX, cX, cX, cX, qM)
	a = m.M
	b = m.StepsLeft
	CG = m.ExcPending
	if CG != 0 {
		goto a
	}
Q:
	if l3&32 != 0 {
		goto jH
	}
jI:
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 0
	CJ = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = CJ | ae
	bI = g + 66
	hx = 15
	if (bI^l2)&3 != 0 {
		goto jJ
	}
	qO = 0
	if base.B2i32(l2&3 == qO)|0 == qO {
		goto jK
	}
	W = l2
	ag = hx
	bJ = 1
	ah = bI
s:
	if bJ == 0 {
		c8 = W
		c9 = ah
		goto R
	}
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(CK == 0)|base.B2i32(uint32(ag) < 4) != 0 {
		c3 = W
		c4 = ah
		c5 = ag
		goto bm
	}
	c1 = W
	c2 = ah
	hB = ag
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c1)))
	qX = -2139062144
	if (16843008-hC|hC)&qX != qX {
		aE = c1
		aF = c2
		aG = hB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hC
	hD = 4
	qY = c2 + hD
	qZ = c1 + hD
	hE = hB - hD
	if 3 < uint32(hE) {
		c1 = qZ
		c2 = qY
		hB = hE
		goto jL
	}
	c3 = qZ
	c4 = qY
	c5 = hE
bm:
	if c5 == 0 {
		c8 = c3
		c9 = c4
		goto R
	}
	aE = c3
	aF = c4
	aG = c5
k:
	c6 = aE
	c7 = aF
	q0 = aG
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(q1)
	if q1 == 0 {
		c8 = c6
		c9 = c7
		goto R
	}
	hF = 1
	q2 = c7 + hF
	q3 = c6 + hF
	q4 = q0 - hF
	if q4 != 0 {
		c6 = q3
		c7 = q2
		q0 = q4
		goto jM
	}
	c8 = q3
	c9 = q2
R:
	CL = 0
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(CL)
	m.StepsLeft = b - 1
	CM = Fn18585(m, c8)
	a = m.M
	b = m.StepsLeft
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if q5 != 0 {
		goto jN
	}
bn:
	q6 = *(*int32)(unsafe.Add(a, uint32(g)+120))
	q7 = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if base.B2i32(j == 0)|base.B2i32(q6 <= q7) != 0 {
		n = g
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(l4)))
	if da == 0 {
		n = g
		goto b
	}
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(da)+12)))
	if CO&1 == 0 {
		n = g
		goto b
	}
	CP = *(*int32)(unsafe.Add(a, uint32(da)+16))
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = CP + (q6 - q7)
	hG = 0
	q8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	CQ = *(*int32)(unsafe.Add(a, uint32(q8)+16))
	CR = *(*int32)(unsafe.Add(a, uint32(q8)+20))
	m.StepsLeft = b - 1
	Fn3160(m, l4, 7, hG, hG, hG, CQ, CR)
	a = m.M
	b = m.StepsLeft
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	n = g
	goto b
jH:
	m.StepsLeft = b - 1
	CH = Fn3164(m, g, 5, af, 0)
	a = m.M
	b = m.StepsLeft
	CI = m.ExcPending
	if CI != 0 {
		goto a
	}
	goto jI
jJ:
	c3 = l2
	c4 = bI
	c5 = hx
	goto bm
jK:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(qP)
	if qP == 0 {
		goto jO
	}
	qQ = 14
	hy = g + 67
	cY = l2 + 1
	if base.B2i32(cY&3 == 0)|0 != 0 {
		W = cY
		ag = qQ
		bJ = 1
		ah = hy
		goto s
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(qR)
	if qR == 0 {
		aE = cY
		aF = hy
		aG = qQ
		goto k
	}
	qS = 13
	hz = g + 68
	cZ = l2 + 2
	if base.B2i32(cZ&3 == 0)|0 != 0 {
		W = cZ
		ag = qS
		bJ = 1
		ah = hz
		goto s
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(qT)
	if qT == 0 {
		aE = cZ
		aF = hz
		aG = qS
		goto k
	}
	qU = 12
	qV = 3
	hA = g + 69
	c0 = l2 + qV
	if base.B2i32(c0&qV == 0)|0 != 0 {
		W = c0
		ag = qU
		bJ = 1
		ah = hA
		goto s
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(qW)
	if qW == 0 {
		aE = c0
		aF = hA
		aG = qU
		goto k
	}
	W = l2 + 4
	ag = 11
	bJ = 1
	ah = g + 70
	goto s
jO:
	aE = l2
	aF = bI
	aG = hx
	goto k
jN:
	m.StepsLeft = b - 1
	Fn1392(m, g+8, q5)
	a = m.M
	b = m.StepsLeft
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
	goto bn
	goto bn
}
func Fn4482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn4481(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn13785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eC, qu, h, aL, aM, aN, n, qv, ho, hp, bX, hq, qw, hr, hs, ht int32
	var qx, hu, qy, qz, qA, cD, hv, hw, eD, hx, qB, qC, bC, cE, eE, hy int32
	var qD, hz, qE, qF, cF, qG, hA, qH, qI, hB, eF, qJ, qK, bD, hC, hD int32
	var hE, cG, qL, qM, qN, bY, qO, hF, hG, hH, qP, hI, qQ, qR, qS, cH int32
	var hJ, hK, eG, hL, qT, qU, bE, eH, qV, hM, qW, qX, qY, eI, eJ, hN int32
	var hO, qZ, hP, hQ, hR, q0, hS, q1, q2, q3, hT, cI, hU, cJ, hV, q4 int32
	var q5, hW, hX, hY, eK, hZ, q6, q7, h0, h1, h2, h3, q8, h4, q9, ra int32
	var rb, cK, h5, h6, eL, h7, rc, h8, rd, re, rf, rg, y, cL, bZ, cM int32
	var h9, b0, eM, ia, rh, ib, ic, bb, cN, E, cO, b1, ri, b2, id, rj int32
	var rk, W, rl, cP, rm, rn, ro, ie, cQ, ig, rp, ih, cR, cS, eN, cT int32
	var eO, ii, ij, rq, b3, rr, ik, il, cU, rs, cV, rt, ru, rv, im, cW int32
	var in, rw, eP, io, eQ, eR, eS, aO, ip, iq, rx, ir, ry, is, rz, it int32
	var rA, eT, iu, iv, rB, eU, eV, eW, iw, ix, rC, iy, bF, bG, iz, rD int32
	var rE, cX, O, iA, iB, eX, eY, rF, cY, iC, rG, iD, rH, iE, rI, bc int32
	var iF, iG, cZ, iH, iI, iJ, iK, iL, iM, iN, iO, eZ, rJ, iP, iQ, iR int32
	var b4, iS, iT, iU, iV, iW, rK, rL, G, e0, rM, iX, iY, iZ, i0, f int32
	var q, c, z, g, e, j, k, d, i, A, o, r, I, s, P, Q int32
	var X, Y, Z, aa, ab, ac, i1, i2, e1, as, i3, rN, i4, rO, rP, i5 int32
	var rQ, rR, rS, i6, i7, i8, ad, ak, i9, rT, rU, ja, rV, jb, jc, jd int32
	var rW, v, b5, e2, bH, c0, je, rX, rY, rZ, jf, r0, r1, r2, jg, jh int32
	var ji, jj, b6, b7, w, R, e3, bI, c1, jk, r3, r4, r5, jl, r6, r7 int32
	var r8, jm, jn, jo, jp, b8, at, jq, bd, jr, r9, sa, c2, S, js, jt int32
	var e4, e5, sb, c3, ju, sc, jv, sd, jw, se, be, jx, e6, jy, c4, jz int32
	var jA, jB, jC, jD, jE, jF, e7, jG, sf, jH, jI, jJ, b9, jK, jL, jM int32
	var c5, e8, ca, jN, c6, c7, c8, jO, jP, jQ, jR, cb, jS, au, jT, jU int32
	var jV, sg, jW, jX, bf, bJ, F, jY, J, c9, jZ, j0, x, j1, j2, e9 int32
	var fa, j3, j4, fb, j5, j6, j7, j8, j9, da, db, ka, cc, dc, kb, kc int32
	var kd, dd, ke, fc, fd, fe, kf, kg, kh, ff, fg, bK, cd, ce, ki, sh int32
	var kj, fh, si, kk, sj, sk, de, kl, km, kn, fi, ko, fj, fk, kp, fl int32
	var sl, kq, al, ae, sm, cf, bL, cg, B, kr, bM, df, sn, so, sp, sq int32
	var sr, ss, ks, kt, ch, aP, st, fm, bN, ci, C, ku, bO, dg, su, sv int32
	var sw, sx, sy, sz, kv, kw, cj, aQ, sA, K, fn, kx, ky, fo, kz, kA int32
	var fp, kB, kC, fq, kD, kE, kF, kG, sB, dh, kH, kI, fr, kJ, kK, fs int32
	var kL, kM, ft, kN, kO, fu, kP, kQ, di, bP, ck, D, kR, bQ, dj, sC int32
	var sD, sE, sF, sG, sH, kS, kT, cl, aR, kU, cm, kV, sI, p, sJ, kW int32
	var sK, av, cn, kX, sL, sM, dk, fv, kY, kZ, k0, k1, sN, k2, k3, k4 int32
	var k5, sO, sP, sQ, aw, sR, dl, k6, k7, sS, sT, sU, sV, bR, k8, sW int32
	var k9, sX, dm, la, lb, lc, dn, ld, co, sY, do, sZ, fw, le, s0, s1 int32
	var lf, lg, s2, s3, lh, li, s4, s5, fx, lj, lk, dp, ll, fy, s6, s7 int32
	var lm, ln, s8, s9, af, ta, ax, lo, tb, lp, tc, td, am, lq, te, tf int32
	var tg, fz, lr, th, ti, dq, tj, tk, dr, tl, ls, tm, ds, tn, lt, to int32
	var dt, tp, tq, du, tr, ts, dv, tt, lu, tu, lv, tv, lw, tw, tx, fA int32
	var fB, lx, ly, lz, lA, bg, fC, fD, lB, fE, fF, fG, fH, fI, lC, lD int32
	var fJ, lE, ty, lF, lG, lH, lI, lJ, lK, lL, lM, fK, fL, lN, fM, lO int32
	var fN, lP, fO, lQ, lR, lS, dw, dx, dy, lT, dz, dA, dB, dC, dD, fP int32
	var lU, lV, lW, fQ, fR, lX, lY, lZ, l4, l5, tz, l6, dE, fS, fT, l7 int32
	var l8, bh, fU, fV, fW, l9, fX, fY, fZ, ma, mb, f0, mc, tA, md, me int32
	var mf, mg, mh, mi, mj, mk, ml, f1, f2, f3, mm, f4, mn, f5, mo, mp int32
	var mq, dF, dG, dH, mr, dI, dJ, dK, dL, dM, f6, ms, mt, mu, cp, cq int32
	var mv, mw, mx, f7, tB, f8, my, mz, bi, f9, ga, gb, mA, gc, gd, ge int32
	var mB, mC, gf, mD, tC, mE, mF, mG, mH, mI, mJ, mK, mL, mM, gg, gh int32
	var gi, mN, gj, mO, gk, mP, mQ, mR, dN, dO, dP, mS, dQ, dR, dS, dT int32
	var dU, gl, mT, mU, mV, cr, cs, mW, mX, mY, gm, tD, gn, mZ, m0, m1 int32
	var dV, ct, ay, m2, m3, gp, gq, gr, gs, tE, tF, dW, dX, tG, m4, m5 int32
	var m6, m7, tH, tI, bS, ag, tJ, m8, m9, dY, na, dZ, nb, nc, tK, tL int32
	var gt, nd, tM, tN, tO, tP, H, ah, d0, ne, bj, bT, nf, tQ, tR, d1 int32
	var T, ng, nh, gu, gv, tS, d2, ni, tT, nj, tU, nk, tV, bk, nl, gw int32
	var nm, d3, nn, no, np, nq, nr, ns, gx, nt, nu, tW, nv, nw, nx, cu int32
	var ny, nz, nA, nB, d4, cv, l, d5, nC, nD, U, an, nE, gy, d6, gz int32
	var nF, nG, nH, nI, nJ, nK, gA, nL, d7, d8, gB, nM, tX, tY, nN, nO int32
	var cw, gC, tZ, gD, az, ao, nP, gE, nQ, aA, cx, nR, t0, nS, gF, gG int32
	var nT, gH, nU, nV, nW, t1, d9, aS, nX, nY, ea, gI, eb, nZ, n0, t2 int32
	var n1, t3, n2, n3, gJ, t4, n4, t5, t6, t7, n5, ec, n6, n7, n8, n9 int32
	var bU, oa, gK, ob, gL, oc, od, t8, t9, ai, ap, aj, oe, aB, gM, ua int32
	var ub, cy, cz, uc, aC, ud, ue, uf, ug, of, og, oh, oi, gN, oj, ok int32
	var ol, om, gO, ed, uh, on, ui, aT, oo, op, ee, gP, ef, oq, or, uj int32
	var os, uk, ot, gQ, ou, ul, ov, um, un, uo, ow, eg, ox, oy, oz, oA int32
	var bV, oB, gR, oC, gS, oD, oE, up, uq, oF, oG, ur, aD, eh, gT, us int32
	var ut, uu, uv, uw, ux, oH, uy, uz, oI, uA, uB, uC, oJ, oK, uD, uE int32
	var oL, uF, uG, uH, oM, uI, uJ, uK, oN, uL, uM, ei, oO, uN, uO, uP int32
	var oP, oQ, oR, uQ, gU, uR, uS, oS, uT, oT, uU, oU, oV, oW, oX, oY int32
	var gV, oZ, o0, o1, uV, uW, uX, o2, o3, o4, uY, ej, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int32
	var hg, hh, uZ, u0, aU, aV, aE, aW, aX, bl, bm, aY, aZ, bn, bo, a0 int32
	var bp, a1, bq, br, bs, bt, bu, bv, bw, bx, o5, aF, L, aq, aG, V int32
	var aH, aI, aJ, u1, u2, t, by, ar, N, a2, bz, bA, o6, u3, o7, o8 int32
	var a3, o9, pa, pb, ek, hi, el, pc, pd, u4, pe, u5, pf, hj, pg, u6 int32
	var ph, u7, u8, u9, em, pi, pj, pk, pl, bW, pm, hk, pn, hl, po, pp int32
	var pq, va, vb, pr, vc, vd, en, ps, pt, ve, cA, cB int32
	var vf, vg, vh, vi, cC, vj, vk, vl, vm, u, hm, pu, pv, pw, eo, ep int64
	var eq, vn, px, py, vo, pz, pA, vp, pB, vq, pC, pD, er, pE, pF, vr int64
	var pG, pH, es, pI, pJ, vs, pK, pL, pM, a4, a5, a6, pN, pO, pP, pQ int64
	var pR, pS, pT, pU, pV, pW, pX, pY, pZ, vt, vu, p0, vv, p1, et, eu int64
	var ev, p2, vw, p3, vx, p4, vy, p5, ew, vz, vA, vB, vC, vD, p6, p7 int64
	var p8, a7, a8, a9, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk int64
	var ql, qm, vE, qn, ex, ey, ez, qo, vF, qp, vG, qq, vH, qr, vI, vJ int64
	var vK, vL, vM, qs, qt, vN, eA, vO, vP, hn, ba, aK, vQ, vR, bB, eB int64
	var vS, vT int64
	_, _, _, _ = qH, rl, rr, rs
	eC = 0
	qu = m.G0
	h = qu - 1440
	m.G0 = h
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+936))
	if aL == eC {
		goto ao
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if aN != 0 {
		y = aN
		goto o
	}
	m.StepsLeft = b - 1
	n = Fn13602(m, aM, 144, h+920)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(h)+920))
	if ho != 0 {
		cA = ho
		cB = h
		goto x
	}
	hp = 0
	base.MemoryFill(m, n, hp, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l0)+940)) = n
	bX = 6
	hq = h + 928
	if hq == hp {
		bC = bX
		goto p
	}
	if l0 == 0 {
		cE = 35
		goto ap
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if qw&1 == 0 {
		bC = bX
		goto p
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+32))
	switch hs + 2 {
	case 0:
		bC = bX
		goto p
	default:
		eD = hs
	case 2:
		goto aq
	}
ar:
	if eD == 0 {
		bC = bX
		goto p
	}
	hx = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	if hx == 0 {
		bC = bX
		goto p
	}
	m.StepsLeft = b - 1
	qB = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, l0, hq)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	bC = qB
p:
	cE = bC
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = cE
	if cE != 0 {
		goto W
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)+928))
	if eE == 0 {
		goto W
	}
	hy = *(*int32)(unsafe.Add(a, uint32(eE)))
	if hy != 0 {
		goto as
	}
at:
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	hz = *(*int32)(unsafe.Add(a, uint32(qD)+4))
	if hz != 0 {
		goto au
	}
av:
	bD = 1
q:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if hD == hC {
		y = n
		goto o
	}
	hE = 0
	m.StepsLeft = b - 1
	cG = Fn13607(m, aM, 4, hE, hD, hE, h+920)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = cG
	qM = *(*int32)(unsafe.Add(a, uint32(h)+920))
	if qM != 0 {
		y = n
		goto o
	}
	if bD != 0 {
		goto aw
	}
	qV = *(*int32)(unsafe.Add(a, uint32(n)+100))
	hM = qV << 2
	if hM != 0 {
		goto ax
	}
ay:
	qY = *(*int32)(unsafe.Add(a, uint32(h)+920))
	if qY != 0 {
		goto X
	}
	vf = *(*int64)(unsafe.Add(a, uint32(n)+96))
	*(*int64)(unsafe.Add(a, uint32(n)+104)) = vf
	y = n
o:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	vh = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = vi
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 15 < uint32(bZ) {
		goto Y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+108))
	h9 = *(*int32)(unsafe.Add(a, uint32(y)+104))
	b0 = *(*int32)(unsafe.Add(a, uint32(cL)+24))
	cC = *(*int64)(unsafe.Add(a, uint32(cL)+16))
	if bZ == 0 {
		goto az
	}
	eM = y + 4
	ia = bZ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eM)))
	if rh == l2 {
		goto Y
	}
	ib = ia - 1
	if ib != 0 {
		eM = eM + 4
		ia = ib
		goto aA
	}
az:
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(y+bZ<<2)+4)) = l2
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = ic
	bb = *(*int32)(unsafe.Add(a, uint32(aL)+36))
	if bb == ic {
		goto j
	}
	cN = -1
	E = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if E == 0 {
		bF = cN
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	if uint32(E) < uint32(cO) {
		bF = cN
		goto r
	}
	b1 = E + 4
	ri = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	b2 = cO + ri
	if uint32(b2) < uint32(b1) {
		bF = cN
		goto r
	}
	id = E + 2
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	W = rj | rk<<8
	switch W - 1 {
	case 0, 2:
		goto aB
	default:
	}
	switch W - 2 {
	case 0, 2:
		goto aC
	default:
		bF = cN
	}
r:
	bG = bF
aD:
	if bG < 0 {
		goto aE
	}
	iz = bb + 4
	rD = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	rE = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	cX = rD + rE
	if base.B2i32(uint32(cX) < uint32(iz))|base.B2i32(uint32(cX) <= uint32(iz)) != 0 {
		goto j
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if 3 < uint32((O-1)&255) {
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bb)))
	iB = 16711935
	eX = base.I32_rotr(iA&iB, int32(8)) | base.I32_rotr(iA, int32(24))&iB
	if uint32(eX) <= uint32(bG) {
		goto j
	}
	eY = bb + 5
	rF = base.I32_div_u_s(cX-eY, O)
	if uint32(rF) <= uint32(eX) {
		goto j
	}
	cY = eY + O*bG
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if O == 1 {
		bc = iC
		goto J
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+1)))
	iD = rG | iC<<8
	if O == 2 {
		bc = iD
		goto J
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+2)))
	iE = rH | iD<<8
	if O == 3 {
		bc = iE
		goto J
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+3)))
	bc = rI | iE<<8
J:
	iF = O & 3
	if 4 <= uint32(O) {
		goto aF
	}
	iL = 0
	iM = eC
aG:
	iN = iL
	iO = iF
	eZ = iM + (bG+1)*O + bb + 5
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	iP = rJ | iN<<8
	iQ = 1
	iR = iO - iQ
	if iR != 0 {
		iN = iP
		iO = iR
		eZ = eZ + iQ
		goto aH
	}
	b4 = iP
aI:
	if uint32(b4) <= uint32(bc-1) {
		goto j
	}
	iS = 1
	iT = eY + (eX+iS)*O
	if uint32(cX-iT) < uint32(b4-iS) {
		goto j
	}
	iU = b4 - bc
	if uint32(iU) < 65536 {
		goto aJ
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = 8
	t = l0
	by = l1
	ar = h
	N = y
	a2 = aM
	bz = aN
	bA = b0
	bB = cC
m:
	o6 = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if by != o6 {
		goto aK
	}
aL:
	o7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if o7 != 0 {
		goto aM
	}
aN:
	if bz == 0 {
		goto aO
	}
	en = *(*int32)(unsafe.Add(a, uint32(t)+128))
	*(*int64)(unsafe.Add(a, uint32(en)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(en)+8)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(en))) = 65536
	ps = en
	pt = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(ps)+24)) = pt
	ve = *(*int32)(unsafe.Add(a, uint32(ar)+920))
	cA = ve
	cB = ar
x:
	m.G0 = cB + 1440
	m.StepsLeft = b
	return cA
ao:
	cA = 8
	cB = h
	goto x
a:
	m.StepsLeft = b
	return 0
aq:
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qx = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(qx)+32))
	if hu == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	qy = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, ht, 8474318)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cD = qy
	hv = qA
aR:
	if cD != 0 {
		goto aS
	}
	hw = -2
aT:
	*(*int32)(unsafe.Add(a, uint32(hv)+32)) = hw
	eD = cD
	goto ar
aQ:
	cD = 0
	hv = hr
	goto aR
aS:
	hw = cD
	goto aT
W:
	if cE == 0 {
		goto aU
	}
	cF = 1
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if qG&cF != 0 {
		bD = cF
		goto q
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if hA == 0 {
		goto aV
	}
	eF = hA
aW:
	qJ = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	if qJ != 0 {
		bD = cF
		goto q
	}
	qK = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(n)+100)) = qK
	bD = 0
	goto q
as:
	*(*int32)(unsafe.Add(a, uint32(n)+100)) = hy
	goto at
au:
	qE = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.StepsLeft = b - 1
	Fn13604(m, qE, eE)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	goto av
aU:
	bD = 1
	goto q
aV:
	m.StepsLeft = b - 1
	qH = Fn13823(m, l0)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if hB == 0 {
		bD = cF
		goto q
	}
	eF = hB
	goto aW
X:
	rf = *(*int32)(unsafe.Add(a, uint32(n)+96))
	m.StepsLeft = b - 1
	Fn13604(m, aM, rf)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+96)) = 0
	y = n
	goto o
aX:
	vg = *(*int64)(unsafe.Add(a, uint32(l0)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(n)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+100))
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = eJ
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	hN = 0
	if eI != 0 {
		goto aY
	}
	hO = eJ
aZ:
	if base.B2i32(l0 == hN)|hO != 0 {
		goto f
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if qZ&1 == 0 {
		goto f
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+32))
	switch hQ + 2 {
	case 0:
		goto f
	default:
		cJ = hQ
	case 2:
		goto a0
	}
a1:
	if cJ == 0 {
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if hV == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	q4 = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, l0, eJ, eI)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	hW = 2
	hX = q4 + hW
	if uint32(hW) < uint32(hX) {
		goto f
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch hX {
	case 0:
		goto a2
	case 1:
		goto f
	default:
	}
	eK = hY & -32769
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eK
	hZ = *(*int32)(unsafe.Add(a, uint32(cJ)+44))
	if hZ != 0 {
		goto a4
	}
	h0 = eK
a5:
	if h0&256 == 0 {
		goto y
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+36))
	switch h2 + 2 {
	case 0:
		goto y
	default:
		eL = h2
	case 2:
		goto a6
	}
a7:
	if eL == 0 {
		goto y
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(eL)+28))
	if h7 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	m.T0[h7].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
y:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if h8 == 0 {
		goto f
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	m.T0[h8].(func(*base.Module, int32))(m, rd)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = vg
	y = n
	goto o
aw:
	qN = *(*int32)(unsafe.Add(a, uint32(n)+100))
	bY = 6
	if cG == 0 {
		bE = bY
		goto s
	}
	if l0 == 0 {
		eH = 35
		goto a8
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if qO&1 == 0 {
		bE = bY
		goto s
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+32))
	switch hG + 2 {
	case 0:
		bE = bY
		goto s
	default:
		eG = hG
	case 2:
		goto a9
	}
ba:
	if eG == 0 {
		bE = bY
		goto s
	}
	hL = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	if hL == 0 {
		bE = bY
		goto s
	}
	m.StepsLeft = b - 1
	qT = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, l0, qN, cG)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	bE = qT
s:
	eH = bE
a8:
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = eH
	if eH == 0 {
		goto aX
	}
	goto X
a9:
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qP = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(qP)+32))
	if hI == 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	qQ = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, hH, 8474318)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cH = qQ
	hJ = qS
bc:
	if cH != 0 {
		goto bd
	}
	hK = -2
be:
	*(*int32)(unsafe.Add(a, uint32(hJ)+32)) = hK
	eG = cH
	goto ba
bb:
	cH = 0
	hJ = hF
	goto bc
bd:
	hK = cH
	goto be
ax:
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+8))
	base.MemoryCopy(m, cG, qX, hM)
	goto ay
aY:
	hO = hN
	goto aZ
a0:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q0 = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(q0)+32))
	if hS == 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	q1 = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, hR, 8474318)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hT = q3
	cI = q1
bg:
	if cI != 0 {
		goto bh
	}
	hU = -2
bi:
	*(*int32)(unsafe.Add(a, uint32(hT)+32)) = hU
	cJ = cI
	goto a1
bf:
	hT = hP
	cI = 0
	goto bg
bh:
	hU = cI
	goto bi
a2:
	eK = hY | 32768
	goto a3
a4:
	m.StepsLeft = b - 1
	m.T0[hZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h0 = q7
	goto a5
a6:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q8 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(q8)+32))
	if h4 == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	q9 = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, h3, 8481469)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cK = q9
	h5 = rb
bk:
	if cK != 0 {
		goto bl
	}
	h6 = -2
bm:
	*(*int32)(unsafe.Add(a, uint32(h5)+36)) = h6
	eL = cK
	goto a7
bj:
	cK = 0
	h5 = h1
	goto bk
bl:
	h6 = cK
	goto bm
Y:
	if aN == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+940)) = 0
		cA = 8
		cB = h
		goto x
	}
	cA = 8
	cB = h
	goto x
aJ:
	iV = h + 928
	m.StepsLeft = b - 1
	iW = Fn13630(m, l0, iV)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = iW
	if iW != 0 {
		t = l0
		by = l1
		ar = h
		N = y
		a2 = aM
		bz = aN
		bA = b0
		bB = cC
		goto m
	}
	rL = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	G = *(*int32)(unsafe.Add(a, uint32(rL)))
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = e0
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = e0
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = e0
	vj = *(*int64)(unsafe.Add(a, uint32(G)+28))
	*(*int64)(unsafe.Add(a, uint32(G)+64)) = vj
	rM = *(*int32)(unsafe.Add(a, uint32(G)+52))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = rM
	vk = *(*int64)(unsafe.Add(a, uint32(G)+20))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(G)+36))
	*(*int64)(unsafe.Add(a, uint32(G)+72)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(G)+44))
	*(*int64)(unsafe.Add(a, uint32(G)+80)) = vm
	if b4 == bc {
		aF = l0
		L = l1
		aq = h
		aG = y
		V = G
		aH = aM
		aI = aN
		aJ = b0
		aK = cC
		goto g
	}
	iX = 1
	iY = iT + bc - iX
	iZ = 2
	i0 = 0
	f = l0
	q = l1
	c = h
	z = iY
	g = y
	e = iY + iU
	j = aL
	k = cM
	d = G
	i = aM
	A = h9
	o = y + 68
	r = aN
	I = cM << (uint(iZ) % 32)
	s = b0
	P = h + 112
	Q = base.B2i32(uint32(cM) < 65)
	X = l3 & iX
	Y = l3&-2051 | iZ
	Z = base.B2i32(cM == i0) | base.B2i32(h9 == i0)
	aa = iV | 4
	ab = h + 88
	ac = h + 84
	u = cC
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	i2 = 0
	base.MemoryFill(m, c+56, i2, int32(72))
	e1 = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = e1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if i2 <= base.I32_extend8_s(as) {
		ad = as
		ak = e1
		goto z
	}
	if uint32(as) <= 191 {
		goto bo
	}
	if uint32(as) <= 223 {
		goto bp
	}
	if uint32(as) <= 239 {
		goto bq
	}
	if base.B2i32(as != 240)|base.B2i32(uint32(e) <= uint32(z+4)) != 0 {
		p = 8
		goto b
	}
	i6 = z + 5
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(z)+1))
	i8 = 16711935
	ad = base.I32_rotr(i7&i8, int32(8)) | base.I32_rotr(i7, int32(24))&i8
	ak = i6
z:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ad
	if ad&4096 != 0 {
		goto br
	}
	ja = ak + 1
	if uint32(e) <= uint32(ja) {
		goto bs
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	jb = 2
	jc = ja
	jd = rV << 8
bt:
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	v = ak + jb
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = rW | jd
	if ad&128 == 0 {
		goto bu
	}
	b5 = 8
	if uint32(e) <= uint32(v) {
		p = b5
		goto b
	}
	e2 = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = e2
	bH = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	c0 = bH & 255
	if 0 <= bH {
		b6 = c0
		b7 = e2
		goto A
	}
	if uint32(bH) <= 4294967231 {
		goto bv
	}
	if uint32(bH) <= 4294967263 {
		goto bw
	}
	if uint32(bH) <= 4294967279 {
		goto bx
	}
	if base.B2i32(bH != -16)|base.B2i32(uint32(e) <= uint32(v+4)) != 0 {
		p = b5
		goto b
	}
	jh = *(*int32)(unsafe.Add(a, uint32(v)+1))
	ji = v + 5
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = ji
	jj = 16711935
	b6 = base.I32_rotr(jh, int32(24))&jj | base.I32_rotr(jh&jj, int32(8))
	b7 = ji
A:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b6
	w = b7
by:
	if ad&2 == 0 {
		cf = ad
		goto K
	}
	R = 8
	if uint32(e) <= uint32(w) {
		p = R
		goto b
	}
	e3 = w + 1
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = e3
	bI = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	c1 = bI & 255
	if 0 <= bI {
		b8 = e3
		at = c1
		goto B
	}
	if uint32(bI) <= 4294967231 {
		goto bz
	}
	if uint32(bI) <= 4294967263 {
		goto bA
	}
	if uint32(bI) <= 4294967279 {
		goto bB
	}
	if base.B2i32(bI != -16)|base.B2i32(uint32(e) <= uint32(w+4)) != 0 {
		p = R
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(w)+1))
	jo = w + 5
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jo
	jp = 16711935
	b8 = jo
	at = base.I32_rotr(jn, int32(24))&jp | base.I32_rotr(jn&jp, int32(8))
B:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = jq
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = at
	bd = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bd == jq {
		p = R
		goto b
	}
	jr = bd + 4
	r9 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	sa = *(*int32)(unsafe.Add(a, uint32(j)+52))
	c2 = r9 + sa
	if base.B2i32(uint32(c2) < uint32(jr))|base.B2i32(uint32(c2) <= uint32(jr)) != 0 {
		p = R
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if 3 < uint32((S-1)&255) {
		p = R
		goto b
	}
	js = *(*int32)(unsafe.Add(a, uint32(bd)))
	jt = 16711935
	e4 = base.I32_rotr(js&jt, int32(8)) | base.I32_rotr(js, int32(24))&jt
	if uint32(e4) <= uint32(at) {
		p = R
		goto b
	}
	e5 = bd + 5
	sb = base.I32_div_u_s(c2-e5, S)
	if uint32(sb) <= uint32(e4) {
		p = R
		goto b
	}
	c3 = e5 + S*at
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if S == 1 {
		be = ju
		goto L
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+1)))
	jv = sc | ju<<8
	if S == 2 {
		be = jv
		goto L
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
	jw = sd | jv<<8
	if S == 3 {
		be = jw
		goto L
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+3)))
	be = se | jw<<8
L:
	jx = S & 3
	e6 = 0
	if 4 <= uint32(S) {
		goto bC
	}
	jD = e6
	jE = e6
bD:
	jF = jx
	e7 = bd + (jD + (at+1)*S) + 5
	jG = jE
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	jH = sf | jG<<8
	jI = 1
	jJ = jF - jI
	if jJ != 0 {
		jF = jJ
		e7 = e7 + jI
		jG = jH
		goto bE
	}
	b9 = jH
bF:
	if uint32(b9) <= uint32(be-1) {
		p = R
		goto b
	}
	jK = 1
	jL = e5 + (e4+jK)*S
	if uint32(c2-jL) < uint32(b9-jK) {
		p = R
		goto b
	}
	if b9 != be {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	cf = ad
K:
	if cf&4 != 0 {
		goto bH
	}
	fm = cf
bI:
	if fm&8 != 0 {
		goto bJ
	}
	K = fm
bK:
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = hm
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = hm
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 65536
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = hm
	if K&16 != 0 {
		goto bL
	}
bM:
	if K&32 != 0 {
		goto bN
	}
bO:
	if K&64 != 0 {
		goto bP
	}
bQ:
	if K&256 != 0 {
		goto bR
	}
	if K&512 == 0 {
		goto Z
	}
	sB = *(*int32)(unsafe.Add(a, uint32(c)+916))
	dh = sB
bS:
	if uint32(e) <= uint32(dh+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = dh + 2
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kI = 8
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = base.I32_extend16_s(kH<<(uint(kI)%32)|int32(uint32(kH)>>(uint(kI)%32))) << 6
Z:
	if K&8192 != 0 {
		goto bT
	}
bU:
	if K&16384 != 0 {
		goto bV
	}
bW:
	if K&1024 != 0 {
		goto bX
	}
bY:
	if K&2048 != 0 {
		goto bZ
	}
b0:
	di = K & -32768
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di == 0 {
		goto b2
	}
	bP = c + 916
	ck = 8
	D = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(e) <= uint32(D) {
		aR = ck
		goto t
	}
	kR = D + 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kR
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	dj = bQ & 255
	if 0 <= bQ {
		cl = dj
		goto C
	}
	if uint32(bQ) <= 4294967231 {
		goto b3
	}
	if uint32(bQ) <= 4294967263 {
		goto b4
	}
	if uint32(bQ) <= 4294967279 {
		goto b5
	}
	if base.B2i32(bQ != -16)|base.B2i32(uint32(e) <= uint32(D+4)) != 0 {
		aR = ck
		goto t
	}
	kS = *(*int32)(unsafe.Add(a, uint32(D)+1))
	*(*int32)(unsafe.Add(a, uint32(bP))) = D + 5
	kT = 16711935
	cl = base.I32_rotr(kS, int32(24))&kT | base.I32_rotr(kS&kT, int32(8))
C:
	*(*int32)(unsafe.Add(a, uint32(c+924))) = cl
	aR = 0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = aR
	if aR == 0 {
		di = (di - 1) & di
		goto b1
	}
	cm = aR
M:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if kV == 0 {
		p = cm
		goto b
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if sI != 0 {
		goto b6
	}
	p = cm
b:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = p
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
g:
	u1 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+22)))
	if u1 != 0 {
		goto b7
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(aq)+920)) = 0
	t = aF
	by = L
	ar = aq
	N = aG
	a2 = aH
	bz = aI
	bA = aJ
	bB = aK
	goto m
b9:
	eW = aO + cV<<1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+1)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if W == 2 {
		goto ca
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+2)))
	iy = rC | (iw<<8 | ix<<16)
cb:
	bF = iy + (l2 - eT)
	goto r
h:
	bG = -1
	goto aD
aB:
	rl = base.B2i32(W == 1)
	if W == 1 {
		goto cc
	}
	cP = 3
cd:
	if uint32(b2) < uint32(id+cP) {
		goto h
	}
	if W == 1 {
		goto ce
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	ie = b1
	cQ = E + 5
	ig = rn<<8 | ro<<16
cf:
	if uint32(cQ) < uint32(cO) {
		goto h
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	ih = ig | rp
	if uint32(b2) < uint32(cQ+ih*cP) {
		goto h
	}
	cR = ih
	cS = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cR) <= uint32(cS) {
		goto h
	}
	eN = 1
	cT = int32(uint32(cR+cS) >> (uint(eN) % 32))
	eO = cQ + cT*cP
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+1)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if W == eN {
		goto ch
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+2)))
	b3 = rq | (ii<<8 | ij<<16)
ci:
	rr = base.B2i32(uint32(b3) < uint32(l2))
	if uint32(b3) < uint32(l2) {
		goto cj
	}
	ik = cS
ck:
	if uint32(b3) < uint32(l2) {
		goto cl
	}
	il = cT
cm:
	if l2 != b3 {
		cR = il
		cS = ik
		goto cg
	}
	bF = cT
	goto r
cc:
	cP = 2
	goto cd
ce:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	ie = E + 3
	cQ = b1
	ig = rm << 8
	goto cf
ch:
	b3 = ij<<8 | ii
	goto ci
cj:
	ik = cT + eN
	goto ck
cl:
	il = cR
	goto cm
aC:
	cU = 2
	rs = base.B2i32(W == cU)
	if W == cU {
		goto cn
	}
	cV = 3
co:
	if uint32(b2) < uint32(id+cV) {
		goto h
	}
	if W == cU {
		goto cp
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	im = b1
	cW = E + 5
	in = ru<<8 | rv<<16
cq:
	if uint32(cW) < uint32(cO) {
		goto h
	}
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	eP = in | rw
	io = cV * 3
	if base.B2i32(uint32(b2) < uint32(cW+eP*io))|base.B2i32(eP == 0) != 0 {
		goto h
	}
	eQ = 0
	eR = eP
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(uint32(eQ+eR) >> 1)
	aO = cW + eS*io
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if base.B2i32(W != 2) == 0 {
		goto cs
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	is = 8
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+3)))
	it = 16
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	eT = rA | (ip<<(uint(is)%32) | iq<<(uint(it)%32))
	iu = ry<<(uint(is)%32) | rz<<(uint(it)%32)
	iv = 5
ct:
	if uint32(l2) < uint32(eT) {
		goto cu
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(aO+iv))))
	if uint32(l2) <= uint32(iu|rB) {
		goto b9
	}
	eU = eS + 1
	eV = eR
cv:
	if uint32(eU) < uint32(eV) {
		eQ = eU
		eR = eV
		goto cr
	}
	goto h
cn:
	cV = cU
	goto co
cp:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	im = E + 3
	cW = b1
	in = rt << 8
	goto cq
cs:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	ir = 8
	eT = iq<<(uint(ir)%32) | ip
	iu = rx << (uint(ir) % 32)
	iv = 3
	goto ct
cu:
	eU = eQ
	eV = eS
	goto cv
ca:
	iy = ix<<8 | iw
	goto cb
aE:
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = 16
	t = l0
	by = l1
	ar = h
	N = y
	a2 = aM
	bz = aN
	bA = b0
	bB = cC
	goto m
aF:
	iG = eC
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = iG + 4
	if O&4 != cZ {
		iG = cZ
		goto cw
	}
	iH = 1
	iI = *(*int32)(unsafe.Add(a, uint32(bb+(bG+iH)*O+cZ+iH)))
	iJ = 16711935
	iK = base.I32_rotr(iI&iJ, int32(8)) | base.I32_rotr(iI, int32(24))&iJ
	if iF == 0 {
		b4 = iK
		goto aI
	}
	iL = iK
	iM = cZ
	goto aG
cx:
	aF = aU
	L = aV
	aq = aE
	aG = aW
	V = aY
	aH = aZ
	aI = a0
	aJ = a1
	aK = ba
	goto g
aa:
	if av&128 == 0 {
		aw = av
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if cn == 0 {
		aw = av
		goto k
	}
	kX = cn + 4
	sL = *(*int32)(unsafe.Add(a, uint32(j)+48))
	sM = *(*int32)(unsafe.Add(a, uint32(j)+52))
	dk = sL + sM
	if uint32(dk) < uint32(kX) {
		aw = av
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kY = *(*int32)(unsafe.Add(a, uint32(cn)))
	kZ = 16711935
	if uint32(base.I32_rotr(kY&kZ, int32(8))|base.I32_rotr(kY, int32(24))&kZ) <= uint32(fv) {
		aw = av
		goto k
	}
	k0 = dk - cn
	k1 = 4
	sN = base.I32_div_s(k0-k1, k1)
	if uint32(sN) < uint32(fv) {
		aw = av
		goto k
	}
	k2 = kX + fv<<2
	if uint32(dk) < uint32(k2+4) {
		aw = av
		goto k
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = 16711935
	k5 = base.I32_rotr(k3&k4, int32(8)) | base.I32_rotr(k3, int32(24))&k4
	if uint32(k0) <= uint32(k5) {
		aw = av
		goto k
	}
	m.StepsLeft = b - 1
	sO = Fn13840(m, f, j, cn+k5, dk, A, k, 0)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	if sO == 0 {
		goto cy
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aw = sQ
k:
	if aw&4 != 0 {
		goto cz
	}
	af = aw
cA:
	if af&8 == 0 {
		goto u
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if ta == 0 {
		goto u
	}
	ax = 1
	lo = int32(uint32(af)>>4)&ax + int32(uint32(af)>>5)&ax + int32(uint32(af)>>6)&ax + int32(uint32(af)>>8)&ax + int32(uint32(af)>>9)&ax + int32(uint32(af)>>13)&ax + int32(uint32(af)>>14)&ax + int32(uint32(af)>>10)&ax + int32(uint32(af)>>11)&ax
	if lo == 0 {
		goto u
	}
	tb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lp = c + 928
	m.StepsLeft = b - 1
	tc = Fn13841(m, f, j, tb, lo, lp, 4, A, k, 0)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	if tc != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if am&16 != 0 {
		goto cB
	}
	fz = 0
	lr = lp
cC:
	if am&32 != 0 {
		goto cD
	}
	dq = fz
cE:
	if am&64 != 0 {
		goto cF
	}
	dr = dq
cG:
	if am&256 != 0 {
		goto cH
	}
	ds = dr
cI:
	if am&512 != 0 {
		goto cJ
	}
	dt = ds
cK:
	if am&8192 != 0 {
		goto cL
	}
	du = dt
cM:
	if am&16384 != 0 {
		goto cN
	}
	dv = du
cO:
	if am&1024 != 0 {
		goto cP
	}
	lv = dv
cQ:
	if am&2048 != 0 {
		goto cR
	}
cS:
	if am&768 != 256 {
		goto u
	}
	tx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = tx
u:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+116))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+104))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if lz == 0 {
		goto cT
	}
	pu = base.I64_extend_i32_s(lz) * 11796480
	bg = base.I32_wrap_i64(int64(uint64(pu>>63+pu+32768) >> 16))
	fC = 0
	fD = c + 928
	if fD != 0 {
		goto cU
	}
cV:
	tz = *(*int32)(unsafe.Add(a, uint32(c)+928))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+932))
	dE = tz
	fS = l6
	fT = 0 - l6
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dE
	l7 = 65536
	if base.B2i32(ly == l7)&base.B2i32(lx == l7) == 0 {
		goto cX
	}
cY:
	if fA|fB != 0 {
		goto cZ
	}
c0:
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+120))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if gp|gq != 0 {
		goto c1
	}
	gr = m3
	gs = m2
c2:
	tE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if tE != 0 {
		goto c3
	}
c4:
	dW = 1
	dX = 0
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if tG&dW == dX {
		goto c5
	}
	if k != 0 {
		goto c6
	}
	ai = dW
	ap = dX
	aj = 0
d:
	vz = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(g)+84))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if oe != 0 {
		goto c7
	}
	cy = gr
	cz = gs
c8:
	vI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o))) = vJ
	uc = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(uc)
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = cz
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = cy
	if ai == 0 {
		goto c9
	}
da:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+128))
	vK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(aC))) = vL
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 0
	ud = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ue = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ud|ue != 0 {
		goto ab
	}
	uf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uf != 65536 {
		goto ab
	}
	ug = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ug == 65536 {
		of = 2
		goto db
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 1
	of = 3
db:
	if X != 0 {
		goto dc
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if gN != 0 {
		goto dd
	}
	ok = 32
	ol = 6
	om = (cy + ok) >> (uint(ol) % 32)
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = om
	gO = om
	ed = (cz + ok) >> (uint(ol) % 32)
ac:
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = ed
	if gO|ed != 0 {
		goto de
	}
df:
	uh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	on = Fn13601(m, f, uh, Y)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = on
	if ai == 0 {
		goto dg
	}
	oF = on
dh:
	vO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = vP
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(oe)
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = vD
	if oF != 0 {
		goto di
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+84))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+110)))
	if eh != 0 {
		goto dj
	}
dk:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if o4 == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if uY == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	ej = f
	gW = q
	gX = o4
	gY = c
	gZ = g
	g0 = e
	g1 = j
	g2 = k
	g3 = d
	g4 = i
	g5 = A
	g6 = o
	g7 = r
	g8 = I
	g9 = s
	ha = P
	hb = Q
	hc = X
	hd = Y
	he = Z
	hf = aa
	hg = ab
	hh = ac
	hn = u
ad:
	uZ = *(*int32)(unsafe.Add(a, uint32(ej)+100))
	m.StepsLeft = b - 1
	Fn13604(m, uZ, gX)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	aU = ej
	aV = gW
	aE = gY
	aW = gZ
	aX = g0
	bl = g1
	bm = g2
	aY = g3
	aZ = g4
	bn = g5
	bo = g6
	a0 = g7
	bp = g8
	a1 = g9
	bq = ha
	br = hb
	bs = hc
	bt = hd
	bu = he
	bv = hf
	bw = hg
	bx = hh
	ba = hn
n:
	o5 = *(*int32)(unsafe.Add(a, uint32(aE)+916))
	if uint32(o5) < uint32(aX) {
		f = aU
		q = aV
		c = aE
		z = o5
		g = aW
		e = aX
		j = bl
		k = bm
		d = aY
		i = aZ
		A = bn
		o = bo
		r = a0
		I = bp
		s = a1
		P = bq
		Q = br
		X = bs
		Y = bt
		Z = bu
		aa = bv
		ab = bw
		ac = bx
		u = ba
		goto bn
	}
	goto cx
b6:
	m.StepsLeft = b - 1
	Fn13604(m, i1, kV)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(c)+928))
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = kW
	if kW != 0 {
		aF = f
		L = q
		aq = c
		aG = g
		V = d
		aH = i
		aI = r
		aJ = s
		aK = u
		goto g
	}
	sK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	av = sK
	goto aa
bo:
	if !(uint32(e) <= uint32(e1)) {
		i3 = z + 2
		*(*int32)(unsafe.Add(a, uint32(c)+916)) = i3
		rN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
		ad = rN | as<<8 - 32768
		ak = i3
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
bp:
	if !(uint32(e) <= uint32(z+2)) {
		i4 = z + 3
		*(*int32)(unsafe.Add(a, uint32(c)+916)) = i4
		rO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
		rP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
		ad = rO | (as<<16 | rP<<8) - 12582912
		ak = i4
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
bq:
	if !(uint32(e) <= uint32(z+3)) {
		i5 = z + 4
		*(*int32)(unsafe.Add(a, uint32(c)+916)) = i5
		rQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
		rR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
		rS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
		ad = rQ | (as<<24 | rR<<16 | rS<<8) + 536870912
		ak = i5
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
br:
	i9 = ak + 2
	if !(uint32(e) <= uint32(i9)) {
		rT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
		rU = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
		jb = 3
		jc = i9
		jd = rT<<8 | rU<<16
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
bu:
	w = v
	goto by
bv:
	if uint32(e) <= uint32(e2) {
		p = b5
		goto b
	}
	je = v + 2
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = je
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	b6 = rX | c0<<8 - 32768
	b7 = je
	goto A
bw:
	if uint32(e) <= uint32(v+2) {
		p = b5
		goto b
	}
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	jf = v + 3
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jf
	b6 = rY | (c0<<16 | rZ<<8) - 12582912
	b7 = jf
	goto A
bx:
	if uint32(e) <= uint32(v+3) {
		p = b5
		goto b
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	jg = v + 4
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jg
	b6 = r0 | (c0<<24 | r2<<16 | r1<<8) + 536870912
	b7 = jg
	goto A
c:
	kU = 8
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = kU
	cm = kU
	goto M
bz:
	if uint32(e) <= uint32(e3) {
		p = R
		goto b
	}
	jk = w + 2
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jk
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	b8 = jk
	at = r3 | c1<<8 - 32768
	goto B
bA:
	if uint32(e) <= uint32(w+2) {
		p = R
		goto b
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	jl = w + 3
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jl
	b8 = jl
	at = r4 | (c1<<16 | r5<<8) - 12582912
	goto B
bB:
	if uint32(e) <= uint32(w+3) {
		p = R
		goto b
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	jm = w + 4
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jm
	b8 = jm
	at = r6 | (c1<<24 | r8<<16 | r7<<8) + 536870912
	goto B
bC:
	jy = e6
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = jy + 4
	if S&4 != c4 {
		jy = c4
		goto dl
	}
	jz = 1
	jA = *(*int32)(unsafe.Add(a, uint32(bd+(at+jz)*S+c4+jz)))
	jB = 16711935
	jC = base.I32_rotr(jA&jB, int32(8)) | base.I32_rotr(jA, int32(24))&jB
	if jx == 0 {
		b9 = jC
		goto bF
	}
	jD = c4
	jE = jC
	goto bD
bG:
	jM = jL + be - 1
	c5 = jM + (b9 - be)
	e8 = jM
	ca = 0
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = 1
	c6 = e8 + jN
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	c8 = c7&63 + jN
	jO = 192
	if c7&jO == jO {
		goto dn
	}
	if base.I32_extend8_s(c7) < 0 {
		goto do
	}
	if 64 <= uint32(c7) {
		goto dp
	}
	jR = c6 + c8
	if uint32(c5) < uint32(jR) {
		au = ca
		goto N
	}
	cb = jR
O:
	jS = c8 + ca
	if uint32(cb) < uint32(c5) {
		e8 = cb
		ca = jS
		goto dm
	}
	au = jS
N:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = au
	if au == 0 {
		cf = ad
		goto K
	}
	if uint32(au) <= 64 {
		goto dq
	}
	jU = 0
	m.StepsLeft = b - 1
	jV = Fn13607(m, i1, 4, jU, au, jU, c+928)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(c)+928))
	if jW != 0 {
		p = jW
		goto b
	}
	jX = 1
	bf = jV
dr:
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(jX)
	bJ = b8
	F = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(bJ) {
		goto c
	}
	jY = 1
	J = bJ + jY
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = J
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	jZ = c9 & 63
	j0 = au - F
	if uint32(jZ) < uint32(j0) {
		goto dt
	}
	x = j0
du:
	j1 = 192
	if c9&j1 == j1 {
		goto dv
	}
	if base.I32_extend8_s(c9) < 0 {
		goto dw
	}
	if 64 <= uint32(c9) {
		goto dx
	}
	if uint32(e) < uint32(x+J) {
		goto c
	}
	if x == 0 {
		goto dy
	}
	ff = x & 3
	if uint32(x) < 4 {
		goto dz
	}
	fg = 0
	bK = bf + F<<2
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = fg + bJ
	ce = 2
	ki = cd + ce
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = ki
	sh = int32(*(*int8)(unsafe.Add(a, uint32(cd+1))))
	*(*int32)(unsafe.Add(a, uint32(bK))) = sh << (uint(ce) % 32)
	kj = cd + 3
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kj
	fh = 4
	si = int32(*(*int8)(unsafe.Add(a, uint32(ki))))
	*(*int32)(unsafe.Add(a, uint32(bK+fh))) = si << (uint(ce) % 32)
	kk = cd + fh
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kk
	sj = int32(*(*int8)(unsafe.Add(a, uint32(kj))))
	*(*int32)(unsafe.Add(a, uint32(bK+8))) = sj << (uint(ce) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = cd + 5
	sk = int32(*(*int8)(unsafe.Add(a, uint32(kk))))
	*(*int32)(unsafe.Add(a, uint32(bK+12))) = sk << (uint(ce) % 32)
	de = fg + fh
	if x&-4 != de {
		fg = de
		bK = bK + 16
		goto dA
	}
	kl = de + F
	km = de + bJ + 1
	if ff == 0 {
		al = km
		ae = kl
		goto e
	}
	kn = km
	fi = kl
dB:
	ko = ff
	fj = bf + fi<<2
	fk = kn
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = 1
	fl = fk + kp
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fl
	sl = int32(*(*int8)(unsafe.Add(a, uint32(fk))))
	*(*int32)(unsafe.Add(a, uint32(fj))) = sl << 2
	kq = ko - kp
	if kq != 0 {
		ko = kq
		fj = fj + 4
		fk = fl
		goto dC
	}
	al = fl
	ae = ff + fi
e:
	if uint32(ae) < uint32(au) {
		bJ = al
		F = ae
		goto ds
	}
	sm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cf = sm
	goto K
dn:
	jP = c6 + c8<<2
	if uint32(jP) <= uint32(c5) {
		cb = jP
		goto O
	}
	au = ca
	goto N
do:
	cb = c6
	goto O
dp:
	jQ = c6 + c8<<1
	if uint32(jQ) <= uint32(c5) {
		cb = jQ
		goto O
	}
	au = ca
	goto N
dq:
	jT = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = jT
	jX = 0
	bf = jT
	goto dr
dt:
	x = jZ + jY
	goto du
dv:
	if uint32(e) < uint32(J+x<<2) {
		goto c
	}
	if x == 0 {
		goto dD
	}
	j2 = x
	e9 = J
	fa = bf + F<<2
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = (base.I32_rotr(j3&16711743, int32(8)) | base.I32_rotr(j3, int32(24))&16711935) << 2
	j4 = 4
	fb = e9 + j4
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fb
	j5 = j2 - 1
	if j5 != 0 {
		j2 = j5
		e9 = fb
		fa = fa + j4
		goto dE
	}
	al = fb
	ae = x + F
	goto e
dD:
	al = J
	ae = F
	goto e
dw:
	if x == 0 {
		goto dF
	}
	j6 = x << 2
	if j6 != 0 {
		goto dG
	}
dH:
	al = J
	ae = x + F
	goto e
dF:
	al = J
	ae = F
	goto e
dG:
	base.MemoryFill(m, bf+F<<2, int32(0), j6)
	goto dH
dx:
	if uint32(e) < uint32(J+x<<1) {
		goto c
	}
	if x == 0 {
		goto dI
	}
	if x == 1 {
		goto dJ
	}
	j7 = x & -2
	j8 = F + j7
	j9 = j7
	da = J
	db = bf + F<<2
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	cc = 8
	dc = 2
	*(*int32)(unsafe.Add(a, uint32(db))) = base.I32_extend16_s(ka<<(uint(cc)%32)|int32(uint32(ka)>>(uint(cc)%32))) << (uint(dc) % 32)
	kb = da + dc
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kb
	kc = 4
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(kb))))
	*(*int32)(unsafe.Add(a, uint32(db+kc))) = base.I32_extend16_s(kd<<(uint(cc)%32)|int32(uint32(kd)>>(uint(cc)%32))) << (uint(dc) % 32)
	dd = da + kc
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = dd
	ke = j9 - dc
	if ke != 0 {
		j9 = ke
		da = dd
		db = db + cc
		goto dK
	}
	if x&1 == 0 {
		al = dd
		ae = j8
		goto e
	}
	fc = j8
	fd = dd
dL:
	fe = 2
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	kg = 8
	*(*int32)(unsafe.Add(a, uint32(bf+fc<<(uint(fe)%32)))) = base.I32_extend16_s(kf<<(uint(kg)%32)|int32(uint32(kf)>>(uint(kg)%32))) << (uint(fe) % 32)
	kh = fd + fe
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kh
	al = kh
	ae = fc + 1
	goto e
dI:
	al = J
	ae = F
	goto e
dJ:
	fc = F
	fd = J
	goto dL
dy:
	al = J
	ae = F
	goto e
dz:
	kn = J
	fi = F
	goto dB
bH:
	bL = c + 916
	cg = 8
	B = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(e) <= uint32(B) {
		aP = cg
		goto v
	}
	kr = B + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kr
	bM = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	df = bM & 255
	if 0 <= bM {
		ch = df
		goto D
	}
	if uint32(bM) <= 4294967231 {
		goto dM
	}
	if uint32(bM) <= 4294967263 {
		goto dN
	}
	if uint32(bM) <= 4294967279 {
		goto dO
	}
	if base.B2i32(bM != -16)|base.B2i32(uint32(e) <= uint32(B+4)) != 0 {
		aP = cg
		goto v
	}
	ks = *(*int32)(unsafe.Add(a, uint32(B)+1))
	*(*int32)(unsafe.Add(a, uint32(bL))) = B + 5
	kt = 16711935
	ch = base.I32_rotr(ks, int32(24))&kt | base.I32_rotr(ks&kt, int32(8))
D:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	aP = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = aP
	if aP != 0 {
		cm = aP
		goto M
	}
	st = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fm = st
	goto bI
dM:
	if uint32(e) <= uint32(kr) {
		aP = cg
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = B + 2
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ch = sn | df<<8 - 32768
	goto D
dN:
	if uint32(e) <= uint32(B+2) {
		aP = cg
		goto v
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = B + 3
	ch = so | (df<<16 | sp<<8) - 12582912
	goto D
dO:
	if uint32(e) <= uint32(B+3) {
		aP = cg
		goto v
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = B + 4
	ch = sq | (df<<24 | ss<<16 | sr<<8) + 536870912
	goto D
bJ:
	bN = c + 916
	ci = 8
	C = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(e) <= uint32(C) {
		aQ = ci
		goto w
	}
	ku = C + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ku
	bO = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	dg = bO & 255
	if 0 <= bO {
		cj = dg
		goto E
	}
	if uint32(bO) <= 4294967231 {
		goto dP
	}
	if uint32(bO) <= 4294967263 {
		goto dQ
	}
	if uint32(bO) <= 4294967279 {
		goto dR
	}
	if base.B2i32(bO != -16)|base.B2i32(uint32(e) <= uint32(C+4)) != 0 {
		aQ = ci
		goto w
	}
	kv = *(*int32)(unsafe.Add(a, uint32(C)+1))
	*(*int32)(unsafe.Add(a, uint32(bN))) = C + 5
	kw = 16711935
	cj = base.I32_rotr(kv, int32(24))&kw | base.I32_rotr(kv&kw, int32(8))
E:
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	aQ = 0
w:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = aQ
	if aQ != 0 {
		cm = aQ
		goto M
	}
	sA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	K = sA
	goto bK
dP:
	if uint32(e) <= uint32(ku) {
		aQ = ci
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = C + 2
	su = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	cj = su | dg<<8 - 32768
	goto E
dQ:
	if uint32(e) <= uint32(C+2) {
		aQ = ci
		goto w
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = C + 3
	cj = sv | (dg<<16 | sw<<8) - 12582912
	goto E
dR:
	if uint32(e) <= uint32(C+3) {
		aQ = ci
		goto w
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = C + 4
	cj = sx | (dg<<24 | sz<<16 | sy<<8) + 536870912
	goto E
bL:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fn+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fn + 2
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	ky = 8
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = base.I32_extend16_s(kx<<(uint(ky)%32)|int32(uint32(kx)>>(uint(ky)%32))) << 6
	goto bM
bN:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fo+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fo + 2
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kA = 8
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = base.I32_extend16_s(kz<<(uint(kA)%32)|int32(uint32(kz)>>(uint(kA)%32))) << 6
	goto bO
bP:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fp+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fp + 2
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(fp))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kC = 8
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = base.I32_extend16_s(kB<<(uint(kC)%32)|int32(uint32(kB)>>(uint(kC)%32))) << 4
	goto bQ
bR:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fq+1) {
		goto c
	}
	kD = fq + 2
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kD
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(fq))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kF = 8
	kG = base.I32_extend16_s(kE<<(uint(kF)%32)|int32(uint32(kE)>>(uint(kF)%32))) << 6
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = kG
	if K&512 != 0 {
		dh = kD
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = kG
	goto Z
bT:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fr+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fr + 2
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kK = 8
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = base.I32_extend16_s(kJ<<(uint(kK)%32)|int32(uint32(kJ)>>(uint(kK)%32))) << 4
	goto bU
bV:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fs+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fs + 2
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(fs))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kM = 8
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = base.I32_extend16_s(kL<<(uint(kM)%32)|int32(uint32(kL)>>(uint(kM)%32))) << 4
	goto bW
bX:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(ft+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = ft + 2
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(ft))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kO = 8
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = base.I32_extend16_s(kN<<(uint(kO)%32)|int32(uint32(kN)>>(uint(kO)%32))) << 6
	goto bY
bZ:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fu+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fu + 2
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(fu))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kQ = 8
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = base.I32_extend16_s(kP<<(uint(kQ)%32)|int32(uint32(kP)>>(uint(kQ)%32))) << 6
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 0
	av = K
	goto aa
b3:
	if uint32(e) <= uint32(kR) {
		aR = ck
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = D + 2
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	cl = sC | dj<<8 - 32768
	goto C
b4:
	if uint32(e) <= uint32(D+2) {
		aR = ck
		goto t
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = D + 3
	cl = sD | (dj<<16 | sE<<8) - 12582912
	goto C
b5:
	if uint32(e) <= uint32(D+3) {
		aR = ck
		goto t
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = D + 4
	cl = sF | (dj<<24 | sH<<16 | sG<<8) + 536870912
	goto C
cB:
	tf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	tg = *(*int32)(unsafe.Add(a, uint32(c)+928))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = tf + tg<<2
	fz = 1
	lr = aa
	goto cC
cy:
	lq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if lq == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if te == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	ej = f
	gW = q
	gX = lq
	gY = c
	gZ = g
	g0 = e
	g1 = j
	g2 = k
	g3 = d
	g4 = i
	g5 = A
	g6 = o
	g7 = r
	g8 = I
	g9 = s
	ha = P
	hb = Q
	hc = X
	hd = Y
	he = Z
	hf = aa
	hg = ab
	hh = ac
	hn = u
	goto ad
cz:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if sR == 0 {
		goto F
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dl == 0 {
		goto F
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if 129 <= uint32(dl) {
		goto dS
	}
	bR = c + 928
	k8 = dl
dT:
	sW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	k9 = Fn13841(m, f, j, sW, k8, bR, 2, A, k, 0)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+924)) = k9
	if k9 != 0 {
		goto P
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dm == 0 {
		goto P
	}
	la = dm & 3
	lb = 0
	lc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 4 <= uint32(dm) {
		goto dU
	}
	lj = lb
dV:
	lk = lj << 2
	dp = lk + lc
	ll = la
	fy = bR + lk
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	s7 = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = s6 + s7
	lm = 4
	ln = ll - 1
	if ln != 0 {
		dp = dp + lm
		ll = ln
		fy = fy + lm
		goto dW
	}
P:
	if bR == c+928 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn13604(m, k6, bR)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
F:
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	af = s9
	goto cA
dS:
	k7 = 0
	m.StepsLeft = b - 1
	sS = Fn13607(m, k6, 4, k7, dl, k7, c+924)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, uint32(c)+924))
	if sU != 0 {
		goto F
	}
	sV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bR = sS
	k8 = sV
	goto dT
dU:
	dn = 0
	ld = lb
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = dn + lc
	sY = *(*int32)(unsafe.Add(a, uint32(co)))
	do = bR + dn
	sZ = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(co))) = sY + sZ
	fw = 4
	le = co + fw
	s0 = *(*int32)(unsafe.Add(a, uint32(le)))
	s1 = *(*int32)(unsafe.Add(a, uint32(do+fw)))
	*(*int32)(unsafe.Add(a, uint32(le))) = s0 + s1
	lf = 8
	lg = co + lf
	s2 = *(*int32)(unsafe.Add(a, uint32(lg)))
	s3 = *(*int32)(unsafe.Add(a, uint32(do+lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = s2 + s3
	lh = 12
	li = co + lh
	s4 = *(*int32)(unsafe.Add(a, uint32(li)))
	s5 = *(*int32)(unsafe.Add(a, uint32(do+lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = s4 + s5
	fx = ld + fw
	if dm&-4 != fx {
		dn = dn + 16
		ld = fx
		goto dX
	}
	if la == 0 {
		goto P
	}
	lj = fx
	goto dV
cD:
	th = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ti = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = th + ti<<2
	dq = fz + 1
	goto cE
cF:
	tj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	tk = *(*int32)(unsafe.Add(a, uint32(c+928|dq<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = tj + tk
	dr = dq + 1
	goto cG
cH:
	tl = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ls = 2
	tm = *(*int32)(unsafe.Add(a, uint32(c+928+dr<<(uint(ls)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = tl + tm<<(uint(ls)%32)
	ds = dr + 1
	goto cI
cJ:
	tn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	lt = 2
	to = *(*int32)(unsafe.Add(a, uint32(c+928+ds<<(uint(lt)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = tn + to<<(uint(lt)%32)
	dt = ds + 1
	goto cK
cL:
	tp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	tq = *(*int32)(unsafe.Add(a, uint32(c+928+dt<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = tp + tq
	du = dt + 1
	goto cM
cN:
	tr = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ts = *(*int32)(unsafe.Add(a, uint32(c+928+du<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = tr + ts
	dv = du + 1
	goto cO
cP:
	tt = *(*int32)(unsafe.Add(a, uint32(c)+120))
	lu = 2
	tu = *(*int32)(unsafe.Add(a, uint32(c+928+dv<<(uint(lu)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = tt + tu<<(uint(lu)%32)
	lv = dv + 1
	goto cQ
cR:
	tv = *(*int32)(unsafe.Add(a, uint32(c)+124))
	lw = 2
	tw = *(*int32)(unsafe.Add(a, uint32(c+928+lv<<(uint(lw)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = tv + tw<<(uint(lw)%32)
	goto cS
cT:
	lA = 0
	dE = 65536
	fS = lA
	fT = lA
	goto cW
cU:
	if bg <= -2949121 {
		goto dY
	}
	fJ = 14408027
	if bg < 2949121 {
		dw = fJ
		dx = fC
		dy = bg
		goto Q
	}
	lE = bg - 2949121
	ty = base.I32_div_u_s(lE, int32(5898240))
	lF = ty + 1
	lG = lF & 7
	if 41287680 <= uint32(lE) {
		goto dZ
	}
	lM = bg
d0:
	fL = fJ
	fM = lM
	fN = 0
	fO = lG
	fK = fL
	lN = fM
	lO = fN
	lP = fO
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = lN - 5898240
	lR = 0 - lO
	lS = lP - 1
	if lS != 0 {
		fL = lR
		fM = lQ
		fN = fK
		fO = lS
		fK = fL
		lN = fM
		lO = fN
		lP = fO
		goto d1
	}
	dw = lR
	dx = fK
	dy = lQ
Q:
	lT = 1
	dz = dw
	dA = dx
	dB = dy
	dC = lT
	dD = lT
	fP = 11233504
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lU = (dz + dD) >> (uint(dC) % 32)
	lV = (dA + dD) >> (uint(dC) % 32)
	lW = *(*int32)(unsafe.Add(a, uint32(fP)))
	if dB < 0 {
		goto d3
	}
	fQ = dz - lV
	fR = dA + lU
	lX = dB - lW
d4:
	lY = 1
	lZ = dC + lY
	if lZ != 23 {
		dz = fQ
		dA = fR
		dB = lX
		dC = lZ
		dD = dD << (uint(lY) % 32)
		fP = fP + 4
		goto d2
	}
	l4 = 128
	l5 = 8
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = (fR + l4) >> (uint(l5) % 32)
	*(*int32)(unsafe.Add(a, uint32(fD))) = (fQ + l4) >> (uint(l5) % 32)
	goto cV
dY:
	fE = 14408027
	fG = fC
	fI = bg
	lB = fE
	fF = fG
	fH = fI
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = fH + 5898240
	lD = 0 - lB
	if uint32(fH) < 4286119936 {
		fE = fF
		fG = lD
		fI = lC
		lB = fE
		fF = fG
		fH = fI
		goto d5
	}
	dw = fF
	dx = lD
	dy = lC
	goto Q
dZ:
	lH = lF & 2040
	lI = 47185920
	lJ = bg - int32(uint32(lH-8)>>3)*lI - lI
	lK = lH
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = lK - 8
	if lL != 0 {
		lK = lL
		goto d6
	}
	if lG == 0 {
		dw = fJ
		dx = fC
		dy = lJ
		goto Q
	}
	lM = lJ
	goto d0
d3:
	fQ = dz + lV
	fR = dA - lU
	lX = dB + lW
	goto d4
cX:
	pv = base.I64_extend_i32_s(ly)
	pw = pv * base.I64_extend_i32_s(fS)
	eo = 63
	ep = 32768
	eq = 16
	vn = int64(uint64(pw+pw>>(uint(eo)%64)+ep) >> (uint(eq) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(vn)
	px = base.I64_extend_i32_s(dE)
	py = pv * px
	vo = int64(uint64(py+py>>(uint(eo)%64)+ep) >> (uint(eq) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(vo)
	pz = base.I64_extend_i32_s(lx)
	pA = px * pz
	vp = int64(uint64(pA+pA>>(uint(eo)%64)+ep) >> (uint(eq) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(vp)
	pB = base.I64_extend_i32_s(fT) * pz
	vq = int64(uint64(pB+pB>>(uint(eo)%64)+ep) >> (uint(eq) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(vq)
	goto cY
cZ:
	l8 = 0
	if fB != 0 {
		goto d7
	}
	mz = l8
d8:
	if fA != 0 {
		goto d9
	}
	m0 = l8
ea:
	m1 = 65536
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = m1
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = m0
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = m1
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = dV - mz
	ct = c + 40
	ay = c + 928
	if base.B2i32(ct == dV)|base.B2i32(ay == dV) == dV {
		goto eb
	}
ec:
	vt = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(c)+928))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = vu
	goto c0
d7:
	pC = base.I64_extend_i32_s(fB) * 11796480
	bh = base.I32_wrap_i64(int64(uint64(pC>>63+pC+32768) >> 16))
	fU = 0
	if bh <= -2949121 {
		goto ed
	}
	f0 = 16777216
	if bh < 2949121 {
		dF = bh
		dG = f0
		dH = fU
		goto R
	}
	mc = bh - 2949121
	tA = base.I32_div_u_s(mc, int32(5898240))
	md = tA + 1
	me = md & 7
	if 41287680 <= uint32(mc) {
		goto ee
	}
	mk = bh
ef:
	f1 = mk
	f3 = f0
	f4 = 0
	f5 = me
	ml = f1
	f2 = f3
	mm = f4
	mn = f5
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = ml - 5898240
	mp = 0 - mm
	mq = mn - 1
	if mq != 0 {
		f1 = mo
		f3 = mp
		f4 = f2
		f5 = mq
		ml = f1
		f2 = f3
		mm = f4
		mn = f5
		goto eg
	}
	dF = mo
	dG = mp
	dH = f2
R:
	mr = 1
	dI = dF
	dJ = dG
	dK = mr
	dL = dH
	dM = mr
	f6 = 11233504
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = (dJ + dM) >> (uint(dK) % 32)
	mt = (dL + dM) >> (uint(dK) % 32)
	mu = *(*int32)(unsafe.Add(a, uint32(f6)))
	if dI < 0 {
		goto ei
	}
	cp = dJ - mt
	cq = dL + ms
	mv = dI - mu
ej:
	mw = 1
	mx = dK + mw
	if mx != 23 {
		dI = mv
		dJ = cp
		dK = mx
		dL = cq
		dM = dM << (uint(mw) % 32)
		f6 = f6 + 4
		goto eh
	}
	f7 = 0
	pD = base.I64_extend_i32_s(cp)
	tB = base.B2i32(cp < f7)
	if cp < f7 {
		goto ek
	}
	er = pD
el:
	if er == 0 {
		goto em
	}
	pE = base.I64_extend_i32_s(cq)
	if cq < 0 {
		goto en
	}
	pF = pE
eo:
	vr = base.I64_div_u_s(pF<<16+int64(uint64(er)>>1), er)
	f8 = base.I32_wrap_i64(vr)
ep:
	if tB^base.B2i32(cq < 0) != 0 {
		goto eq
	}
	my = f8
er:
	mz = my
	goto d8
ed:
	fW = bh
	fX = 16777216
	fZ = fU
	fV = fW
	l9 = fX
	fY = fZ
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = fV + 5898240
	mb = 0 - l9
	if uint32(fV) < 4286119936 {
		fW = ma
		fX = fY
		fZ = mb
		fV = fW
		l9 = fX
		fY = fZ
		goto es
	}
	dF = ma
	dG = fY
	dH = mb
	goto R
ee:
	mf = md & 2040
	mg = 47185920
	mh = bh - int32(uint32(mf-8)>>3)*mg - mg
	mi = mf
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = mi - 8
	if mj != 0 {
		mi = mj
		goto et
	}
	if me == 0 {
		dF = mh
		dG = f0
		dH = fU
		goto R
	}
	mk = mh
	goto ef
ei:
	cp = dJ + mt
	cq = dL - ms
	mv = dI + mu
	goto ej
ek:
	er = 0 - pD
	goto el
em:
	f8 = 2147483647
	goto ep
en:
	pF = 0 - pE
	goto eo
eq:
	my = f7 - f8
	goto er
d9:
	pG = base.I64_extend_i32_s(fA) * 11796480
	bi = base.I32_wrap_i64(int64(uint64(pG>>63+pG+32768) >> 16))
	f9 = 0
	if bi <= -2949121 {
		goto eu
	}
	gf = 16777216
	if bi < 2949121 {
		dN = bi
		dO = gf
		dP = f9
		goto S
	}
	mD = bi - 2949121
	tC = base.I32_div_u_s(mD, int32(5898240))
	mE = tC + 1
	mF = mE & 7
	if 41287680 <= uint32(mD) {
		goto ev
	}
	mL = bi
ew:
	gg = mL
	gi = gf
	gj = 0
	gk = mF
	mM = gg
	gh = gi
	mN = gj
	mO = gk
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = mM - 5898240
	mQ = 0 - mN
	mR = mO - 1
	if mR != 0 {
		gg = mP
		gi = mQ
		gj = gh
		gk = mR
		mM = gg
		gh = gi
		mN = gj
		mO = gk
		goto ex
	}
	dN = mP
	dO = mQ
	dP = gh
S:
	mS = 1
	dQ = dN
	dR = dO
	dS = mS
	dT = dP
	dU = mS
	gl = 11233504
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = (dR + dU) >> (uint(dS) % 32)
	mU = (dT + dU) >> (uint(dS) % 32)
	mV = *(*int32)(unsafe.Add(a, uint32(gl)))
	if dQ < 0 {
		goto ez
	}
	cr = dR - mU
	cs = dT + mT
	mW = dQ - mV
eA:
	mX = 1
	mY = dS + mX
	if mY != 23 {
		dQ = mW
		dR = cr
		dS = mY
		dT = cs
		dU = dU << (uint(mX) % 32)
		gl = gl + 4
		goto ey
	}
	gm = 0
	pH = base.I64_extend_i32_s(cr)
	tD = base.B2i32(cr < gm)
	if cr < gm {
		goto eB
	}
	es = pH
eC:
	if es == 0 {
		goto eD
	}
	pI = base.I64_extend_i32_s(cs)
	if cs < 0 {
		goto eE
	}
	pJ = pI
eF:
	vs = base.I64_div_u_s(pJ<<16+int64(uint64(es)>>1), es)
	gn = base.I32_wrap_i64(vs)
eG:
	if tD^base.B2i32(cs < 0) != 0 {
		goto eH
	}
	mZ = gn
eI:
	m0 = mZ
	goto ea
eu:
	gb = bi
	gc = 16777216
	ge = f9
	ga = gb
	mA = gc
	gd = ge
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = ga + 5898240
	mC = 0 - mA
	if uint32(ga) < 4286119936 {
		gb = mB
		gc = gd
		ge = mC
		ga = gb
		mA = gc
		gd = ge
		goto eJ
	}
	dN = mB
	dO = gd
	dP = mC
	goto S
ev:
	mG = mE & 2040
	mH = 47185920
	mI = bi - int32(uint32(mG-8)>>3)*mH - mH
	mJ = mG
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = mJ - 8
	if mK != 0 {
		mJ = mK
		goto eK
	}
	if mF == 0 {
		dN = mI
		dO = gf
		dP = f9
		goto S
	}
	mL = mI
	goto ew
ez:
	cr = dR + mU
	cs = dT - mT
	mW = dQ + mV
	goto eA
eB:
	es = 0 - pH
	goto eC
eD:
	gn = 2147483647
	goto eG
eE:
	pJ = 0 - pI
	goto eF
eH:
	mZ = gm - gn
	goto eI
eb:
	pK = int64(*(*int32)(unsafe.Add(a, uint32(ct)+12)))
	pL = int64(*(*int32)(unsafe.Add(a, uint32(ay)+12)))
	pM = pK * pL
	a4 = 63
	a5 = 32768
	a6 = 16
	pN = int64(*(*int32)(unsafe.Add(a, uint32(ct)+8)))
	pO = int64(*(*int32)(unsafe.Add(a, uint32(ay)+4)))
	pP = pN * pO
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = base.I32_wrap_i64(int64(uint64(pM+pM>>(uint(a4)%64)+a5)>>(uint(a6)%64))) + base.I32_wrap_i64(int64(uint64(pP+pP>>(uint(a4)%64)+a5)>>(uint(a6)%64)))
	pQ = int64(*(*int32)(unsafe.Add(a, uint32(ay)+8)))
	pR = pK * pQ
	pS = int64(*(*int32)(unsafe.Add(a, uint32(ay))))
	pT = pN * pS
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = base.I32_wrap_i64(int64(uint64(pR+pR>>(uint(a4)%64)+a5)>>(uint(a6)%64))) + base.I32_wrap_i64(int64(uint64(pT+pT>>(uint(a4)%64)+a5)>>(uint(a6)%64)))
	pU = int64(*(*int32)(unsafe.Add(a, uint32(ct)+4)))
	pV = pL * pU
	pW = int64(*(*int32)(unsafe.Add(a, uint32(ct))))
	pX = pO * pW
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = base.I32_wrap_i64(int64(uint64(pV+pV>>(uint(a4)%64)+a5)>>(uint(a6)%64))) + base.I32_wrap_i64(int64(uint64(pX+pX>>(uint(a4)%64)+a5)>>(uint(a6)%64)))
	pY = pU * pQ
	pZ = pS * pW
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.I32_wrap_i64(int64(uint64(pY+pY>>(uint(a4)%64)+a5)>>(uint(a6)%64))) + base.I32_wrap_i64(int64(uint64(pZ+pZ>>(uint(a4)%64)+a5)>>(uint(a6)%64)))
	goto ec
c1:
	p0 = base.I64_extend_i32_s(gp)
	vv = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	p1 = p0 * vv
	et = 63
	eu = 32768
	ev = 16
	p2 = base.I64_extend_i32_s(gq)
	vw = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	p3 = p2 * vw
	vx = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	p4 = vx * p0
	vy = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	p5 = vy * p2
	gr = m3 + gp - (base.I32_wrap_i64(int64(uint64(p4+p4>>(uint(et)%64)+eu)>>(uint(ev)%64))) + base.I32_wrap_i64(int64(uint64(p5+p5>>(uint(et)%64)+eu)>>(uint(ev)%64))))
	gs = gq + m2 - (base.I32_wrap_i64(int64(uint64(p1+p1>>(uint(et)%64)+eu)>>(uint(ev)%64))) + base.I32_wrap_i64(int64(uint64(p3+p3>>(uint(et)%64)+eu)>>(uint(ev)%64))))
	goto c2
ae:
	if Q != 0 {
		goto eL
	}
	m6 = 0
	m.StepsLeft = b - 1
	m7 = Fn13607(m, i, 4, m6, k, m6, c+920)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	tI = *(*int32)(unsafe.Add(a, uint32(c)+920))
	if tI == 0 {
		bS = 1
		ag = m7
		goto af
	}
	ai = 1
	ap = 0
	aj = m7
	goto d
c6:
	m5 = 0
	if A == m5 {
		ai = dW
		ap = dX
		aj = m5
		goto d
	}
	goto ae
eM:
	if Z == 0 {
		goto ae
	}
	m4 = 0
	ai = 1
	ap = m4
	aj = m4
	goto d
c3:
	tF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if tF != 0 {
		goto eM
	}
	goto c4
c5:
	ai = dW
	ap = dX
	aj = 0
	goto d
af:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if tJ&1 != 0 {
		goto eN
	}
	if I == 0 {
		goto G
	}
	base.MemoryCopy(m, ag, A, I)
G:
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if tK&2 == 0 {
		goto T
	}
	tL = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if tL == 0 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 65 <= uint32(gt) {
		goto eO
	}
	H = gt
	ah = c + 400
eP:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ne = 6
	if ah == 0 {
		aA = ne
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bj == 0 {
		aA = ne
		goto i
	}
	bT = 8
	nf = bj + 4
	tQ = *(*int32)(unsafe.Add(a, uint32(j)+48))
	tR = *(*int32)(unsafe.Add(a, uint32(j)+52))
	d1 = tQ + tR
	if base.B2i32(uint32(d1) < uint32(nf))|base.B2i32(uint32(d1) <= uint32(nf)) != 0 {
		aA = bT
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	if 3 < uint32((T-1)&255) {
		aA = bT
		goto i
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bj)))
	nh = 16711935
	gu = base.I32_rotr(ng&nh, int32(8)) | base.I32_rotr(ng, int32(24))&nh
	if uint32(gu) <= uint32(d0) {
		aA = bT
		goto i
	}
	gv = bj + 5
	tS = base.I32_div_u_s(d1-gv, T)
	if uint32(tS) <= uint32(gu) {
		aA = bT
		goto i
	}
	d2 = gv + T*d0
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if T == 1 {
		bk = ni
		goto U
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+1)))
	nj = tT | ni<<8
	if T == 2 {
		bk = nj
		goto U
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+2)))
	nk = tU | nj<<8
	if T == 3 {
		bk = nk
		goto U
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+3)))
	bk = tV | nk<<8
U:
	nl = T & 3
	gw = 0
	if 4 <= uint32(T) {
		goto eQ
	}
	nr = gw
	ns = gw
eR:
	gx = nr + (d0+1)*T + bj + 5
	nt = ns
	nu = nl
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	nv = tW | nt<<8
	nw = 1
	nx = nu - nw
	if nx != 0 {
		gx = gx + nw
		nt = nv
		nu = nx
		goto eS
	}
	cu = nv
eT:
	if uint32(cu) <= uint32(bk-1) {
		aA = bT
		goto i
	}
	ny = 1
	nz = gv + (gu+ny)*T
	if uint32(d1-nz) < uint32(cu-ny) {
		aA = bT
		goto i
	}
	nA = 0
	if base.B2i32(H == nA)|base.B2i32(cu == bk) != 0 {
		gE = base.B2i32(H != nA)
		goto ag
	}
	nB = nz + bk - 1
	d4 = nB + (cu - bk)
	cv = nB
	l = 0
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	nC = d5 & 63
	nD = H - l
	if uint32(nC) < uint32(nD) {
		goto eV
	}
	U = nD
eW:
	an = cv + 1
	nE = 192
	if d5&nE == nE {
		goto eX
	}
	if base.I32_extend8_s(d5) < 0 {
		goto eY
	}
	if 64 <= uint32(d5) {
		goto eZ
	}
	if uint32(d4) < uint32(an+U) {
		cx = 8
		goto V
	}
	if base.B2i32(U == 0)|base.B2i32(uint32(H) <= uint32(l)) != 0 {
		az = an
		ao = l
		goto l
	}
	cw = 1
	gC = ah + l<<2
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(cw+cv))))
	*(*int32)(unsafe.Add(a, uint32(gC))) = tZ
	gD = cw + 1
	if uint32(U) <= uint32(cw) {
		goto e1
	}
	if uint32(cw+l) < uint32(H) {
		cw = gD
		gC = gC + 4
		goto e0
	}
e1:
	az = cv + gD
	ao = gD + l - 1
l:
	nP = base.B2i32(uint32(ao) < uint32(H))
	if uint32(H) <= uint32(ao) {
		gE = nP
		goto ag
	}
	if uint32(az) < uint32(d4) {
		cv = az
		l = ao
		goto eU
	}
	gE = nP
ag:
	if gE != 0 {
		goto e2
	}
	nQ = 0
e3:
	aA = nQ
i:
	cx = aA
V:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = cx
	if cx != 0 {
		goto e4
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if nR != 0 {
		goto e5
	}
e6:
	if ah == c+400 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn13604(m, i, ah)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
T:
	d9 = 0
	aS = *(*int32)(unsafe.Add(a, uint32(f)+784))
	if aS == d9 {
		ai = d9
		ap = bS
		aj = ag
		goto d
	}
	nX = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if nX == 0 {
		ai = d9
		ap = bS
		aj = ag
		goto d
	}
	nY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(k) < uint32(nY) {
		goto e7
	}
	ea = nY
e8:
	gI = ea << 2
	if gI != 0 {
		goto e9
	}
fa:
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(ea) < uint32(eb) {
		goto fb
	}
	n1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(n1)
	if eb == n1 {
		goto ah
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	n2 = t3
fc:
	n3 = eb
	gJ = n2
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if t4 == 0 {
		goto fe
	}
	t5 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(t5)
	t6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n5 = t6 | 32768
ff:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n5
	ec = *(*int32)(unsafe.Add(a, uint32(aS)+60))
	if ec == 0 {
		ai = d9
		ap = bS
		aj = ag
		goto d
	}
	n6 = ec & 7
	n7 = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	n8 = 0
	if 8 <= uint32(ec) {
		goto fg
	}
	ob = n8
fh:
	gL = n7 + ob<<2
	oc = n6
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = -131072
	od = oc - 1
	if od != 0 {
		gL = gL + 4
		oc = od
		goto fi
	}
fj:
	ai = 0
	ap = bS
	aj = ag
	goto d
eL:
	bS = 0
	ag = c + 656
	goto af
eN:
	m8 = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if m8 == 0 {
		goto fk
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(m9) < uint32(k) {
		goto fl
	}
	dY = k
fm:
	na = dY << 2
	if na == 0 {
		dZ = dY
		goto ai
	}
	base.MemoryCopy(m, ag, m8, na)
	dZ = dY
ai:
	if uint32(k) <= uint32(dZ) {
		goto G
	}
	nb = dZ << 2
	nc = I - nb
	if nc == 0 {
		goto G
	}
	base.MemoryFill(m, nb+ag, int32(0), nc)
	goto G
fk:
	dZ = 0
	goto ai
fl:
	dY = m9
	goto fm
aj:
	if Q == 0 {
		goto fn
	}
fo:
	ai = 1
	ap = bS
	aj = 0
	goto d
e4:
	if c+400 != ah {
		goto fp
	}
fq:
	goto aj
eO:
	nd = 0
	m.StepsLeft = b - 1
	tM = Fn13607(m, i, 4, nd, gt, nd, c+920)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(c)+920))
	if tO != 0 {
		goto aj
	}
	tP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	H = tP
	ah = tM
	goto eP
eQ:
	nm = gw
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = nm + 4
	if T&4 != d3 {
		nm = d3
		goto fr
	}
	nn = 1
	no = *(*int32)(unsafe.Add(a, uint32(bj+(d0+nn)*T+d3+nn)))
	np = 16711935
	nq = base.I32_rotr(no&np, int32(8)) | base.I32_rotr(no, int32(24))&np
	if nl == 0 {
		cu = nq
		goto eT
	}
	nr = d3
	ns = nq
	goto eR
eV:
	U = nC + 1
	goto eW
eX:
	if uint32(d4) < uint32(an+U<<2) {
		cx = 8
		goto V
	}
	if base.B2i32(U == 0)|base.B2i32(uint32(H) <= uint32(l)) != 0 {
		az = an
		ao = l
		goto l
	}
	gy = an
	d6 = 1
	gz = ah + l<<2
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = *(*int32)(unsafe.Add(a, uint32(gy)))
	nG = 16711935
	*(*int32)(unsafe.Add(a, uint32(gz))) = base.I32_rotr(nF&nG, int32(8)) | base.I32_rotr(nF, int32(24))&nG
	nH = gy + 4
	nI = d6 + 1
	if uint32(U) <= uint32(d6) {
		goto ft
	}
	if uint32(d6+l) < uint32(H) {
		gy = nH
		d6 = nI
		gz = gz + 4
		goto fs
	}
ft:
	az = nH
	ao = nI + l - 1
	goto l
eY:
	if base.B2i32(U == 0)|base.B2i32(uint32(H) <= uint32(l)) != 0 {
		az = an
		ao = l
		goto l
	}
	nJ = H + (l ^ -1)
	nK = U - 1
	if uint32(nJ) < uint32(nK) {
		goto fu
	}
	gA = nK
fv:
	nL = gA<<2 + 4
	if nL != 0 {
		goto fw
	}
fx:
	az = an
	ao = gA + l + 1
	goto l
fu:
	gA = nJ
	goto fv
fw:
	base.MemoryFill(m, ah+l<<2, int32(0), nL)
	goto fx
eZ:
	if uint32(d4) < uint32(an+U<<1) {
		cx = 8
		goto V
	}
	if base.B2i32(U == 0)|base.B2i32(uint32(H) <= uint32(l)) != 0 {
		az = an
		ao = l
		goto l
	}
	d7 = an
	d8 = 1
	gB = ah + l<<2
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = 1
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(d7+nM))))
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	*(*int32)(unsafe.Add(a, uint32(gB))) = tX | tY<<8
	nN = d7 + 2
	nO = d8 + nM
	if uint32(U) <= uint32(d8) {
		goto fz
	}
	if uint32(d8+l) < uint32(H) {
		d7 = nN
		d8 = nO
		gB = gB + 4
		goto fy
	}
fz:
	az = nN
	ao = nO + l - 1
	goto l
e2:
	nQ = 8
	goto e3
e5:
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	nS = nR
	gF = ah
	gG = t0
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nT = *(*int32)(unsafe.Add(a, uint32(gF)))
	if uint32(nT) < uint32(k) {
		goto fB
	}
fC:
	nV = 4
	nW = nS - 1
	if nW != 0 {
		nS = nW
		gF = gF + nV
		gG = gG + nV
		goto fA
	}
	goto e6
fB:
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 0 <= gH {
		goto fD
	}
	nU = 0 - (2-gH)&-4
fE:
	*(*int32)(unsafe.Add(a, uint32(ag+nT<<2))) = nU
	goto fC
fD:
	nU = (gH + 2) & 2147483644
	goto fE
e7:
	ea = k
	goto e8
e9:
	base.MemoryCopy(m, nX, ag, gI)
	goto fa
ah:
	t7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n5 = t7 & -32769
	goto ff
fb:
	nZ = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	n0 = (eb - ea) << 2
	if n0 != 0 {
		goto fF
	}
fG:
	t2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(t2)
	n2 = nZ
	goto fc
fF:
	base.MemoryFill(m, nZ+gI, int32(0), n0)
	goto fG
fe:
	n4 = n3 - 1
	if n4 != 0 {
		n3 = n4
		gJ = gJ + 4
		goto fd
	}
	goto ah
fg:
	n9 = n8
	bU = n7
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = -562945658585088
	*(*int64)(unsafe.Add(a, uint32(bU))) = ew
	*(*int64)(unsafe.Add(a, uint32(bU+24))) = ew
	*(*int64)(unsafe.Add(a, uint32(bU+16))) = ew
	oa = 8
	*(*int64)(unsafe.Add(a, uint32(bU+oa))) = ew
	gK = n9 + oa
	if ec&-8 != gK {
		n9 = gK
		bU = bU + 32
		goto fH
	}
	if n6 == 0 {
		goto fj
	}
	ob = gK
	goto fh
fp:
	m.StepsLeft = b - 1
	Fn13604(m, i, ah)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	goto fq
fn:
	m.StepsLeft = b - 1
	Fn13604(m, i, ag)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	goto fo
c7:
	aB = c + 24
	gM = 0
	if base.B2i32(o == gM)|base.B2i32(aB == gM) == gM {
		goto fI
	}
fJ:
	qm = base.I64_extend_i32_s(gs)
	vE = int64(*(*int32)(unsafe.Add(a, uint32(g)+80)))
	qn = qm * vE
	ex = 63
	ey = 32768
	ez = 16
	ua = *(*int32)(unsafe.Add(a, uint32(g)+88))
	qo = base.I64_extend_i32_s(gr)
	vF = int64(*(*int32)(unsafe.Add(a, uint32(g)+76)))
	qp = qo * vF
	vG = int64(*(*int32)(unsafe.Add(a, uint32(g)+72)))
	qq = qm * vG
	ub = *(*int32)(unsafe.Add(a, uint32(g)+84))
	vH = int64(*(*int32)(unsafe.Add(a, uint32(g)+68)))
	qr = vH * qo
	cy = base.I32_wrap_i64(int64(uint64(qq+qq>>(uint(ex)%64)+ey)>>(uint(ez)%64))) + (ub + base.I32_wrap_i64(int64(uint64(qr+qr>>(uint(ex)%64)+ey)>>(uint(ez)%64))))
	cz = base.I32_wrap_i64(int64(uint64(qn+qn>>(uint(ex)%64)+ey)>>(uint(ez)%64))) + (ua + base.I32_wrap_i64(int64(uint64(qp+qp>>(uint(ex)%64)+ey)>>(uint(ez)%64))))
	goto c8
fI:
	p6 = int64(*(*int32)(unsafe.Add(a, uint32(o)+12)))
	p7 = int64(*(*int32)(unsafe.Add(a, uint32(aB)+12)))
	p8 = p6 * p7
	a7 = 63
	a8 = 32768
	a9 = 16
	p9 = int64(*(*int32)(unsafe.Add(a, uint32(o)+8)))
	qa = int64(*(*int32)(unsafe.Add(a, uint32(aB)+4)))
	qb = p9 * qa
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = base.I32_wrap_i64(int64(uint64(p8+p8>>(uint(a7)%64)+a8)>>(uint(a9)%64))) + base.I32_wrap_i64(int64(uint64(qb+qb>>(uint(a7)%64)+a8)>>(uint(a9)%64)))
	qc = int64(*(*int32)(unsafe.Add(a, uint32(aB)+8)))
	qd = p6 * qc
	qe = int64(*(*int32)(unsafe.Add(a, uint32(aB))))
	qf = p9 * qe
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = base.I32_wrap_i64(int64(uint64(qd+qd>>(uint(a7)%64)+a8)>>(uint(a9)%64))) + base.I32_wrap_i64(int64(uint64(qf+qf>>(uint(a7)%64)+a8)>>(uint(a9)%64)))
	qg = int64(*(*int32)(unsafe.Add(a, uint32(o)+4)))
	qh = p7 * qg
	qi = int64(*(*int32)(unsafe.Add(a, uint32(o))))
	qj = qa * qi
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = base.I32_wrap_i64(int64(uint64(qh+qh>>(uint(a7)%64)+a8)>>(uint(a9)%64))) + base.I32_wrap_i64(int64(uint64(qj+qj>>(uint(a7)%64)+a8)>>(uint(a9)%64)))
	qk = qg * qc
	ql = qe * qi
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.I32_wrap_i64(int64(uint64(qk+qk>>(uint(a7)%64)+a8)>>(uint(a9)%64))) + base.I32_wrap_i64(int64(uint64(ql+ql>>(uint(a7)%64)+a8)>>(uint(a9)%64)))
	goto fJ
c9:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = aj
	goto da
dc:
	og = 32
	oh = 6
	oi = (cy + og) >> (uint(oh) % 32)
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = oi
	gO = oi
	ed = (cz + og) >> (uint(oh) % 32)
	goto ac
dd:
	vM = int64(*(*int32)(unsafe.Add(a, uint32(gN)+16)))
	qs = 2097152
	qt = 22
	oj = base.I32_wrap_i64(int64(uint64(vM*base.I64_extend_i32_s(cy)+qs) >> (uint(qt) % 64)))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = oj
	vN = int64(*(*int32)(unsafe.Add(a, uint32(gN)+20)))
	gO = oj
	ed = base.I32_wrap_i64(int64(uint64(vN*base.I64_extend_i32_s(cz)+qs) >> (uint(qt) % 64)))
	goto ac
de:
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = of
	goto df
dg:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+784))
	if aT == 0 {
		goto H
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if oo == 0 {
		goto H
	}
	op = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(k) < uint32(op) {
		goto fK
	}
	ee = op
fL:
	gP = ee << 2
	if gP != 0 {
		goto fM
	}
fN:
	ef = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(ee) < uint32(ef) {
		goto fO
	}
	os = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(os)
	if ef == os {
		goto ak
	}
	uk = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ot = uk
fP:
	gQ = ot
	ou = ef
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ul = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if ul == 0 {
		goto fR
	}
	um = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(um)
	un = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ow = un | 32768
fS:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ow
	eg = *(*int32)(unsafe.Add(a, uint32(aT)+60))
	if eg == 0 {
		goto H
	}
	ox = eg & 7
	oy = *(*int32)(unsafe.Add(a, uint32(aT)+68))
	oz = 0
	if 8 <= uint32(eg) {
		goto fT
	}
	oC = oz
fU:
	gS = oy + oC<<2
	oD = ox
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = -131072
	oE = oD - 1
	if oE != 0 {
		gS = gS + 4
		oD = oE
		goto fV
	}
H:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = A
	if ap != 0 {
		goto fW
	}
fX:
	uq = *(*int32)(unsafe.Add(a, uint32(c)+920))
	oF = uq
	goto dh
fK:
	ee = k
	goto fL
fM:
	base.MemoryCopy(m, oo, A, gP)
	goto fN
ak:
	uo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ow = uo & -32769
	goto fS
fO:
	oq = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	or = (ef - ee) << 2
	if or != 0 {
		goto fY
	}
fZ:
	uj = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(uj)
	ot = oq
	goto fP
fY:
	base.MemoryFill(m, oq+gP, int32(0), or)
	goto fZ
fR:
	ov = ou - 1
	if ov != 0 {
		gQ = gQ + 4
		ou = ov
		goto fQ
	}
	goto ak
fT:
	oA = oz
	bV = oy
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = -562945658585088
	*(*int64)(unsafe.Add(a, uint32(bV))) = eA
	*(*int64)(unsafe.Add(a, uint32(bV+24))) = eA
	*(*int64)(unsafe.Add(a, uint32(bV+16))) = eA
	oB = 8
	*(*int64)(unsafe.Add(a, uint32(bV+oB))) = eA
	gR = oA + oB
	if eg&-8 != gR {
		oA = gR
		bV = bV + 32
		goto f0
	}
	if ox == 0 {
		goto H
	}
	oC = gR
	goto fU
fW:
	m.StepsLeft = b - 1
	Fn13604(m, i, aj)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	goto fX
di:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if oG == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if ur != 0 {
		ej = f
		gW = q
		gX = oG
		gY = c
		gZ = g
		g0 = e
		g1 = j
		g2 = k
		g3 = d
		g4 = i
		g5 = A
		g6 = o
		g7 = r
		g8 = I
		g9 = s
		ha = P
		hb = Q
		hc = X
		hd = Y
		he = Z
		hf = aa
		hg = ab
		hh = ac
		hn = u
		goto ad
	}
	aU = f
	aV = q
	aE = c
	aW = g
	aX = e
	bl = j
	bm = k
	aY = d
	aZ = i
	bn = A
	bo = o
	a0 = r
	bp = I
	a1 = s
	bq = P
	br = Q
	bs = X
	bt = Y
	bu = Z
	bv = aa
	bw = ab
	bx = ac
	ba = u
	goto n
dj:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+108)))
	us = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ut = int32(*(*uint16)(unsafe.Add(a, uint32(d)+58)))
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(us) < uint32(ut+(uu+eh)) {
		goto al
	}
	if gT != 0 {
		goto f1
	}
f2:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 0
	oJ = eh
f3:
	oK = oJ << 3
	if oK != 0 {
		goto f4
	}
f5:
	oL = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+110)))
	if oL != 0 {
		goto f6
	}
f7:
	uH = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+108)))
	oM = uH << 1
	if oM != 0 {
		goto f8
	}
f9:
	uK = *(*int32)(unsafe.Add(a, uint32(aD)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = uK
	oN = 0
	if d != 0 {
		goto ga
	}
gb:
	goto dk
al:
	m.StepsLeft = b - 1
	oH = Fn13608(m, d, eh, gT)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = oH
	if oH == 0 {
		goto gc
	}
	oI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if oI == 0 {
		t = f
		by = q
		ar = c
		N = g
		a2 = i
		bz = r
		bA = s
		bB = u
		goto m
	}
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if uA == 0 {
		t = f
		by = q
		ar = c
		N = g
		a2 = i
		bz = r
		bA = s
		bB = u
		goto m
	}
	uB = *(*int32)(unsafe.Add(a, uint32(f)+100))
	m.StepsLeft = b - 1
	Fn13604(m, uB, oI)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	t = f
	by = q
	ar = c
	N = g
	a2 = i
	bz = r
	bA = s
	bB = u
	goto m
f1:
	uv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	ux = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if uint32(uv) < uint32(uw+(ux+gT)) {
		goto al
	}
	goto f2
gc:
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+110)))
	oJ = uz
	goto f3
f4:
	uD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	uE = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	base.MemoryCopy(m, uD, uE, oK)
	goto f5
f6:
	uF = *(*int32)(unsafe.Add(a, uint32(d)+64))
	uG = *(*int32)(unsafe.Add(a, uint32(aD)+116))
	base.MemoryCopy(m, uF, uG, oL)
	goto f7
f8:
	uI = *(*int32)(unsafe.Add(a, uint32(d)+68))
	uJ = *(*int32)(unsafe.Add(a, uint32(aD)+120))
	base.MemoryCopy(m, uI, uJ, oM)
	goto f9
ga:
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if uL != 0 {
		goto gd
	}
	oR = oN
ge:
	uQ = *(*int32)(unsafe.Add(a, uint32(d)+84))
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = gU
	uR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+58)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gU
	uS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	oS = uR + uS
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(oS)
	uT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	oT = uT + oR
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(oT)
	uU = *(*int32)(unsafe.Add(a, uint32(d)+48))
	oU = uQ + uU
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	oW = oS & 65535
	if oV != 0 {
		goto gf
	}
	oX = gU
gg:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gV = oW << 3
	if oY != 0 {
		goto gh
	}
	oZ = 0
gi:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if o0 != 0 {
		goto gj
	}
	o1 = 0
gk:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = o1
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uV != 0 {
		goto gl
	}
gm:
	o2 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if o2 != 0 {
		goto gn
	}
	o3 = 0
gp:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = o3
	goto gb
gd:
	uM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ei = uM
	oO = oN
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	uO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	uP = uN + uO
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(uP)
	oP = oO + 1
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if uint32(oP) < uint32(oQ) {
		ei = ei + 2
		oO = oP
		goto gq
	}
	oR = oQ
	goto ge
gf:
	oX = oV + oW
	goto gg
gh:
	oZ = oY + gV
	goto gi
gj:
	o1 = o0 + oT&65535<<1
	goto gk
gl:
	uW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = uW + gV
	uX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = uX + gV
	goto gm
gn:
	o3 = o2 + oU<<5
	goto gp
b7:
	u2 = *(*int32)(unsafe.Add(a, uint32(V)+36))
	*(*int32)(unsafe.Add(a, uint32(L)+124)) = u2
	vQ = *(*int64)(unsafe.Add(a, uint32(V)+28))
	*(*int64)(unsafe.Add(a, uint32(L)+116)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(V)+20))
	*(*int64)(unsafe.Add(a, uint32(L)+108)) = vR
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = 1869968492
	goto b8
aK:
	m.StepsLeft = b - 1
	Fn13632(m, o6)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(N))) = o7 - 1
	goto aN
aO:
	o8 = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if o8 == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+784))
	if a3 == 0 {
		goto I
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if o9 == 0 {
		goto I
	}
	pa = *(*int32)(unsafe.Add(a, uint32(N)+100))
	pb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(pa) < uint32(pb) {
		goto gr
	}
	ek = pb
gs:
	hi = ek << 2
	if hi != 0 {
		goto gt
	}
gu:
	el = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(ek) < uint32(el) {
		goto gv
	}
	pe = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+781)) = uint8(pe)
	if el == pe {
		goto an
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	pf = u5
gw:
	hj = pf
	pg = el
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if u6 == 0 {
		goto gy
	}
	u7 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+781)) = uint8(u7)
	u8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u8 | 32768
gz:
	em = *(*int32)(unsafe.Add(a, uint32(a3)+60))
	if em == 0 {
		goto I
	}
	pi = em & 7
	pj = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	pk = 0
	if 8 <= uint32(em) {
		goto gA
	}
	pn = pk
gB:
	hl = pj + pn<<2
	po = pi
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = -131072
	pp = po - 1
	if pp != 0 {
		hl = hl + 4
		po = pp
		goto gC
	}
I:
	pq = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if pq == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn13604(m, a2, pq)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+96)) = 0
am:
	m.StepsLeft = b - 1
	Fn13604(m, a2, N)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+940)) = 0
	pr = *(*int32)(unsafe.Add(a, uint32(t)+128))
	vS = *(*int64)(unsafe.Add(a, uint32(ar)+136))
	*(*int64)(unsafe.Add(a, uint32(pr)+8)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(ar)+128))
	*(*int64)(unsafe.Add(a, uint32(pr))) = vT
	vc = *(*int32)(unsafe.Add(a, uint32(t)+128))
	*(*int64)(unsafe.Add(a, uint32(vc)+16)) = bB
	vd = *(*int32)(unsafe.Add(a, uint32(t)+128))
	ps = vd
	pt = bA
	goto aP
gr:
	ek = pa
	goto gs
gt:
	base.MemoryCopy(m, o9, o8, hi)
	goto gu
an:
	u9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u9 & -32769
	goto gz
gv:
	pc = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	pd = (el - ek) << 2
	if pd != 0 {
		goto gD
	}
gE:
	u4 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+781)) = uint8(u4)
	pf = pc
	goto gw
gD:
	base.MemoryFill(m, hi+pc, int32(0), pd)
	goto gE
gy:
	ph = pg - 1
	if ph != 0 {
		hj = hj + 4
		pg = ph
		goto gx
	}
	goto an
gA:
	pl = pk
	bW = pj
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = -562945658585088
	*(*int64)(unsafe.Add(a, uint32(bW))) = eB
	*(*int64)(unsafe.Add(a, uint32(bW+24))) = eB
	*(*int64)(unsafe.Add(a, uint32(bW+16))) = eB
	pm = 8
	*(*int64)(unsafe.Add(a, uint32(bW+pm))) = eB
	hk = pl + pm
	if em&-8 != hk {
		pl = hk
		bW = bW + 32
		goto gF
	}
	if pi == 0 {
		goto I
	}
	pn = hk
	goto gB
}
func Fn16939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, iw, d, c, e, b0, ix, iy, iz, v, dY, b1, x, b2, dZ, d0 int32
	var iA, iB, iC, d1, iD, d2, iE, iF, iG, iH, iI, iJ, iK, iL, k, iM int32
	var av, d3, d4, iN, iO, iP, iQ, d5, aw, d6, d7, b3, iR, iS, iT, iU int32
	var ax, b4, iV, b5, iW, iX, iY, aV, iZ, i0, i1, i2, i3, i4, i5, d8 int32
	var d9, ea, b6, i6, i7, i8, i9, ay, eb, X, K, C, b7, Y, ja, jb int32
	var jc, jd, je, b8, ec, jf, jg, jh, ji, ed, jj, jk, jl, jm, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, b9, jw, ee, ca, ef, jx, jy, eg, cb int32
	var eh, jz, jA, cc, aW, y, az, Z, jB, cd, aa, ei, ej, jC, aX, aY int32
	var aZ, jD, jE, jF, ce, cf, ek, el, cg, em, en, jG, eo, ep, eq, a0 int32
	var jH, jI, ch, er, a1, jJ, R, a2, jK, jL, es, jM, jN, et, jO, jP int32
	var jQ, jR, jS, jT, jU, ci, jV, F, eu, jW, G, jX, jY, jZ, j0, L int32
	var j1, ev, a3, j2, ew, j3, j4, j5, ex, a4, ey, j6, j7, cj, j8, H int32
	var j9, I, ka, a5, kb, kc, kd, a6, ck, ke, kf, kg, kh, ez, ki, eA int32
	var eB, kj, kk, kl, aA, km, cl, eC, kn, ko, kp, a7, kq, kr, eD, ks int32
	var kt, ku, eE, eF, ab, cm, cn, kv, kw, kx, ky, co, kz, kA, kB, kC int32
	var eG, cp, eH, eI, kD, eJ, aB, eK, kE, kF, eL, cq, eM, cr, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, cs, eN, kS, eO, a8, kT int32
	var kU, kV, a9, kW, eP, ct, cu, eQ, ba, eR, eS, eT, eU, kX, eV, eW int32
	var eX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, eY, k7, eZ, e0, e1, ac int32
	var bb, e2, k8, D, k9, la, lb, e3, lc, aC, aD, cv, ld, le, e4, N int32
	var cw, cx, e5, o, aE, lf, e6, e7, lg, e8, lh, li, lj, e9, fa, lk int32
	var fb, ll, lm, bc, s, i, ln, S, lo, cy, lp, fc, fd, lq, fe, lr int32
	var ls, ff, lt, lu, lv, lw, lx, fg, fh, ly, lz, fi, fj, fk, fl, lA int32
	var lB, fm, fn, A, cz, ad, cA, fo, lC, lD, lE, fp, lF, fq, fr, lG int32
	var fs, lH, lI, cB, lJ, ft, fu, lK, lL, lM, lN, lO, fv, lP, lQ, bd int32
	var ae, fw, fx, lR, fy, lS, lT, cC, lU, fz, fA, lV, lW, lX, lY, lZ int32
	var fB, l3, l4, be, af, fC, cD, l5, fD, cE, l6, fE, cF, l7, bf, l8 int32
	var cG, l9, ma, mb, bg, mc, aF, fF, ag, fG, md, me, mf, bh, fH, mg int32
	var mh, mi, aG, fI, ah, mj, mk, ml, aH, fJ, fK, mm, mn, mo, bi, fL int32
	var fM, cH, mp, mq, mr, ms, fN, mt, mu, mv, cI, mw, mx, my, mz, mA int32
	var mB, mC, mD, cJ, cK, mE, mF, mG, mH, bj, fO, mI, cL, cM, mJ, mK int32
	var mL, fP, ai, fQ, mM, mN, mO, bk, fR, mP, mQ, mR, aI, mS, mT, mU int32
	var mV, mW, mX, mY, fS, mZ, m0, h, aj, m1, cN, m2, cO, fT, fU, fV int32
	var fW, cP, cQ, bl, m3, cR, m4, m5, m6, m7, aJ, fX, aK, fY, m8, fZ int32
	var m9, bm, na, bn, nb, f0, nc, nd, ne, ak, cS, f1, nf, ng, nh, bo int32
	var ni, nj, nk, bp, nl, f2, nm, nn, no, al, cT, f3, f4, f5, np, nq int32
	var nr, aL, cU, cV, cW, cX, ns, nt, nu, nv, T, cY, bq, f6, nw, f7 int32
	var nx, ny, nz, br, f8, bs, nA, nB, nC, f9, nD, nE, nF, nG, aM, nH int32
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, cZ, c0, c1, c2, nS, nT int32
	var nU, nV, U, c3, bt, ga, nW, gb, nX, nY, nZ, bu, gc, bv, n0, n1 int32
	var n2, gd, n3, ge, n4, n5, n6, bw, gf, c4, n7, n8, n9, oa, ob, oc int32
	var od, oe, of, og, oh, oi, oj, gg, ok, c5, ol, om, on, oo, V, bx int32
	var op, oq, or, c6, gh, aN, gi, os, ot, gj, c7, gk, c8, ou, ov, gl int32
	var ow, ox, oy, c9, oz, oA, oB, oC, by, gm, oD, gn, oE, bz, oF, gp int32
	var oG, oH, oI, am, da, gq, db, oJ, gr, oK, oL, oM, bA, gs, oN, oO int32
	var oP, oQ, gt, bB, dc, oR, oS, oT, oU, oV, oW, oX, W, oY, oZ, o0 int32
	var o1, o2, o3, o4, o5, n, o6, q, o7, l, o8, o9, dd, pa, pb, de int32
	var pc, gu, B, f, gv, gw, df, pd, pe, dg, gx, dh, pf, pg, ph, pi int32
	var aO, gy, pj, pk, gz, pl, pm, pn, po, gA, gB, pp, gC, pq, pr, gD int32
	var gE, bC, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, gF int32
	var pF, di, pG, pH, pI, pJ, aP, gG, pK, pL, gH, pM, dj, pN, pO, pP int32
	var pQ, aQ, gI, gJ, pR, pS, pT, gK, pU, dk, pV, pW, pX, pY, aR, gL int32
	var dl, pZ, gM, p0, p1, p2, bD, gN, p3, gO, p4, gP, bE, p5, gQ, p6 int32
	var p7, p8, bF, gR, dm, p9, qa, qb, qc, gS, qd, u, qe, dn, bG, bH int32
	var bI, gT, qf, qg, qh, qi, an, qj, gU, qk, ql, qm, aS, gV, gW, gX int32
	var gY, gZ, qn, qo, qp, qq, qr, qs, g0, qt, qu, qv, qw, J, g1, g2 int32
	var qx, g3, qy, g4, g5, g6, g7, g8, g9, ha, qz, hb, qA, qB, do, qC int32
	var qD, hc, qE, hd, dp, qF, qG, he, qH, qI, qJ, qK, qL, qM, qN, hf int32
	var qO, qP, qQ, qR, qS, qT, aT, z, ao, qU, dq, ap, hg, hh, qV, bJ int32
	var bK, bL, qW, qX, qY, dr, ds, hi, hj, dt, hk, hl, qZ, hm, hn, ho int32
	var bM, q0, q1, du, hp, q2, q3, hq, q4, q5, q6, q7, q8, q9, ra, rb int32
	var aq, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq int32
	var rr, rs, rt, ru, rv, rw, rx, ry, hr, dv, dw, rz, bN, bO, dx, hs int32
	var w, rA, rB, rC, ht, rD, O, dy, rE, hu, hv, rF, hw, rG, bP, rH int32
	var rI, rJ, rK, hx, dz, hy, bQ, dA, rL, aU, rM, rN, rO, rP, rQ, rR int32
	var rS, rT, hz, dB, hA, rU, rV, dC, bR, rW, rX, rY, hB, hC, bS, E int32
	var dD, rZ, hD, hE, hF, r0, dE, r1, hG, r2, dF, hH, hI, bT, hJ, hK int32
	var hL, dG, hM, hN, r3, r4, r5, dH, r6, hO, r7, r8, r9, bU, hP, hQ int32
	var hR, bV, sa, sb, sc, sd, se, hS, sf, sg, sh, si, sj, sk, sl, sm int32
	var sn, hT, hU, so, hV, sp, sq, sr, ss, hW, st, hX, hY, dI, su, sv int32
	var sw, hZ, sx, sy, sz, sA, sB, sC, sD, sE, g, h0, dJ, sF, h1, dK int32
	var sG, h2, h3, h4, sH, h5, h6, sI, h7, h8, h9, bW, bX, ia, ib, sJ int32
	var ic, id, sK, sL, ie, dL, dM, sM, ig, dN, sN, P, dO, sO, dP, sP int32
	var ih, dQ, sQ, ii, sR, ij, sS, sT, sU, ik, sV, bY, sW, sX, sY, sZ int32
	var t, il, dR, s0, dS, s1, s2, s3, Q, dT, s4, dU, s5, im, s6, s7 int32
	var s8, in, s9, ta, dV, dW, tb, tc, io, dX, td, ip, te, tf, tg, bZ int32
	var iq, j, p int32
	var ir, is, it, ar, as, iu, at, au, iv, th, ti, tj, tk, tl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iF, iJ, iO, iS, iW, i7, jh, jl, jq, js, jz, jQ, jS, kj, kn, kI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kP, kZ, k2, ld, lA, md, mg, mj, mm, mu, mF, mM, mP, mT, mZ, m5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nt, nx, nE, nT, nX, n4, oh, om, ox, oA, oK, o1, pg, pH, pO, pW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p0, qg, qF, qI, qL, qS, q4, q8, rk, rO, rS, r7, sh, sx, sD, s6
	_ = te
	r = 0
	iw = m.G0
	d = iw - 208
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = r
	if l1 == r {
		goto y
	}
	e = l1
	b0 = r
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ix == 0 {
		K = b0
		goto z
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if iy&128 != 0 {
		K = b0
		goto z
	}
	iz = m.G0
	v = iz - 32
	m.G0 = v
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if dY == 0 {
		goto j
	}
	b1 = v + 12
	x = dY
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if b2 < 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dZ == 0 {
		goto am
	}
	if b2 != dZ-1 {
		goto f
	}
	d0 = -1
an:
	iA = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	iB = Fn16989(m, 0, e, iA, d0)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	d1 = Fn16909(m, e)
	a = m.M
	b = m.StepsLeft
	if uint32(d1) <= 65 {
		goto ao
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if d1 == 66 {
		goto ap
	}
	if d2 != 67 {
		goto f
	}
A:
	iE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if iE < 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 10731
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 10732
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l0
	iI = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(iI)
	m.StepsLeft = b - 1
	iJ = Fn16396(m, v+4, e)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(v)+24)))
	if iL != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if iM != 0 {
		goto as
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if i6 <= b6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = b6 + 1
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+104))
	ay = i9 + b6*20
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(ay))) = 95
	X = l2
k:
	m.G0 = v + 32
	if 0 <= X {
		p = X
		goto d
	}
	K = X
z:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch C - 19 {
	case 0, 96:
		goto au
	case 1, 120:
		goto av
	default:
	case 17:
		goto aw
	case 24, 25:
		goto ax
	case 26, 27:
		goto ay
	case 30:
		goto az
	case 31:
		goto aA
	case 32, 33:
		goto aB
	case 34, 35, 36, 37, 38, 39:
		goto aC
	case 53:
		goto aD
	case 59:
		goto aE
	case 64:
		goto aF
	case 84, 85, 86, 87, 88, 89, 90, 91, 92, 93:
		goto aG
	case 95:
		goto aH
	case 99:
		goto aI
	case 135:
		goto aJ
	case 136:
		goto aK
	case 137:
		goto aL
	case 138:
		goto aM
	case 139:
		goto aN
	case 149:
		goto B
	case 150:
		goto aO
	case 151:
		goto aP
	case 152:
		goto aQ
	case 153:
		goto aR
	case 154, 162:
		goto C
	case 155:
		goto aS
	case 156:
		goto aT
	case 157:
		goto aU
	case 158:
		goto aV
	case 159:
		goto aW
	case 160:
		goto aX
	}
y:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	td = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if td <= dX {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dX + 1
	tg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bZ = tg + dX*20
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = iq
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = iq
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bZ))) = 76
	j = l2
c:
	p = j
d:
	m.G0 = d + 208
	m.StepsLeft = b
	return p
j:
	X = -1
	goto k
f:
	eb = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if eb != 0 {
		x = eb
		goto al
	}
	goto j
am:
	d0 = b2
	goto an
a:
	m.StepsLeft = b
	return 0
ao:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if iD != 65 {
		goto f
	}
	goto A
ap:
	if d2 == 66 {
		goto A
	}
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = 0
	ir = 0
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = ir
	*(*int64)(unsafe.Add(a, uint32(b1))) = ir
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 10794
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l0
	m.StepsLeft = b - 1
	iF = Fn16396(m, v+4, e)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(v)+24)))
	if iH != 0 {
		goto f
	}
	goto ar
as:
	av = *(*int32)(unsafe.Add(a, uint32(k)+108))
	d3 = av + 3
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if iN <= av {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = av + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(k)+104))
	d5 = 20
	aw = iQ + av*d5
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	iR = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if iR <= b3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = b3 + 1
	iU = *(*int32)(unsafe.Add(a, uint32(k)+104))
	ax = iU + b3*20
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(ax))) = 95
a2:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	iV = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if iV <= b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = b4 + 1
	iY = *(*int32)(unsafe.Add(a, uint32(k)+104))
	aV = iY + b4*20
	is = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+1)) = is
	iZ = 9
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(iZ)
	*(*int64)(unsafe.Add(a, uint32(aV)+9)) = is
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 0
a4:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	m.StepsLeft = b - 1
	Fn16808(m, l0, e, l2)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i0
	i2 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	i3 = *(*int32)(unsafe.Add(a, uint32(k)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+83)))
	if i4 != 0 {
		goto a5
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(k)+104))
	d8 = i5 + av*20 + 40
a6:
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = i2
	X = l2
	goto k
aZ:
	m.StepsLeft = b - 1
	iO = Fn16410(m, k, 20, d4, d3, l2)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	iS = Fn16410(m, k, 95, d7, d6, l2)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto a2
a3:
	b5 = 0
	m.StepsLeft = b - 1
	iW = Fn16410(m, k, 9, b5, b5, b5)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto a4
a5:
	d8 = 13710664
	goto a6
at:
	m.StepsLeft = b - 1
	i7 = Fn16410(m, k, 95, ea, d9, l2)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	X = l2
	goto k
C:
	io = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if io != 0 {
		e = io
		b0 = K
		goto ak
	}
	goto y
D:
	if 2 <= q {
		goto a7
	}
	if q != 1 {
		dT = l
		goto a8
	}
a9:
	ig = 8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(ig+n)))
	sN = m.G0
	P = sN - 16
	m.G0 = P
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dO
	if dN == dO {
		goto bb
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if sO != 168 {
		goto bc
	}
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+44))
	if dP == 0 {
		goto bd
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+43)))
	if sP != 1 {
		goto be
	}
	ih = dP + 52
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ih)))
	sQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if sQ != W {
		ih = dQ + 24
		goto bf
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	sR = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(sR)+72))
	if ij == 0 {
		goto bg
	}
	sS = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	sT = m.T0[ij].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ii, q, sS, P+12, P+8)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	if sT == 0 {
		goto bh
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if ik != 0 {
		goto bi
	}
	bY = 41
bj:
	iv = base.I64_extend_i32_u(bY)
	if W != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	sY = Fn16244(m, iv)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	t = sY
bl:
	if t == 0 {
		goto bm
	}
	if bY != 0 {
		goto bn
	}
bo:
	th = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(t))) = tl
	il = t + 40
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = il
	dR = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if dR != 0 {
		goto bp
	}
	dS = 1
bq:
	if dS != 0 {
		goto br
	}
bs:
	s1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s3 | 16
	Q = t
g:
	m.G0 = P + 16
	dT = Q
a8:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+4)))
	if s4&32 != 0 {
		goto bt
	}
	in = ie
bu:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	m.StepsLeft = b - 1
	Fn16988(m, l0, dM, in, l2, q, dT, s9)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	if base.B2i32(q == 0)|dM != 0 {
		j = l2
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if q == 1 {
		goto bv
	}
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q <= tc {
		j = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	j = l2
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bX
	sJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ic = sJ & 192
	if ic == 0 {
		goto F
	}
	id = *(*int32)(unsafe.Add(a, uint32(n)+8))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	if sK&253 != 168 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(id)+2)) = uint8(ic)
F:
	m.StepsLeft = b - 1
	Fn16885(m, l0, n, bX, 0, 2)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	ie = bX
	dL = ia
	dM = ib
	goto D
G:
	if q == 1 {
		goto bw
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q <= h7 {
		goto bx
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h9 + q
	bW = h9 + 1
l:
	bX = bW
	ia = h3
	ib = 0
	goto E
by:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h2 + q
	bX = h2 + 1
	ia = aS
	ib = an
	goto E
b:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if h0 == 0 {
		goto H
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dJ) {
		goto H
	}
	sF = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(sF)
	*(*int32)(unsafe.Add(a, uint32(l0+dJ<<2)+132)) = h0
H:
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if h1 == 0 {
		j = g
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dK) {
		j = g
		goto c
	}
	sG = dK + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(sG)
	*(*int32)(unsafe.Add(a, uint32(l0+dK<<2)+132)) = h1
	j = g
	goto c
aD:
	ss = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ss == 0 {
		goto bz
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hX == 2 {
		goto bA
	}
	hZ = hX
bB:
	if hZ&255 == 4 {
		goto bC
	}
	sz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	sA = Fn16981(m, l0, sz, d+84)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	sC = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	m.StepsLeft = b - 1
	sD = Fn16676(m, c, 71, 1811, sC, sA)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	g = l2
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	dv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bN = rz - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dx != 0 {
		goto bD
	}
	dF = r
	hH = 0
bE:
	hI = dw - 1
	if 2 <= dw {
		goto bF
	}
bG:
	if dw&1 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	sh = Fn16675(m, c, 76, 0, l2)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
bI:
	if dF != 0 {
		goto bJ
	}
bK:
	sk = *(*int32)(unsafe.Add(a, uint32(c)))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(sk)+83)))
	if sl != 0 {
		goto bL
	}
	sm = *(*int32)(unsafe.Add(a, uint32(c)+104))
	sn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hT = 20
	hU = sm + sn*hT - hT
bM:
	so = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	if so != 81 {
		goto I
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if hV <= 0 {
		goto I
	}
	sp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	sq = 1
	*(*uint16)(unsafe.Add(a, uint32(sp+hV*20-18))) = uint16(sq)
I:
	m.StepsLeft = b - 1
	Fn16877(m, c, bN)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	g = l2
	goto b
aX:
	rb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aq == 0 {
		goto J
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if rc == 0 {
		goto bN
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if rf == 0 {
		goto J
	}
	rg = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	rh = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	ri = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	rj = *(*int32)(unsafe.Add(a, uint32(rh+ri*20)+16))
	m.StepsLeft = b - 1
	rk = Fn16676(m, c, 95, rg, rj, l2)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	g = l2
	goto b
aV:
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8733457, 0)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	g = l2
	goto b
aE:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	ao = 0
	if z < ao {
		du = z
		goto K
	}
	qU = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	if qU&32 == 0 {
		du = z
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if z == 0 {
		bM = ao
		goto L
	}
	if 4 <= uint32(z) {
		goto bO
	}
	hi = ao
	hj = ao
bP:
	dt = hj*12 + dq + 10
	hk = hi
	hl = z & 3
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	hm = 1
	hn = int32(uint32(qZ^-1)>>5)&hm + hk
	ho = hl - hm
	if ho != 0 {
		dt = dt + 12
		hk = hn
		hl = ho
		goto bQ
	}
	bM = hn
L:
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(dq+z*12)+10)))
	if q0&32 == 0 {
		goto bR
	}
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+36)))
	du = q1 + (z - bM)
K:
	hp = base.I32_extend16_s(du)
bS:
	q2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	q3 = int32(*(*int16)(unsafe.Add(a, uint32(aT)+34)))
	hq = 1
	m.StepsLeft = b - 1
	q4 = Fn16675(m, c, 161, hp+q2*(q3+hq)+hq, l2)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if z < 0 {
		g = l2
		goto b
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(q6+z*12)+5)))
	if q7 != 69 {
		g = l2
		goto b
	}
	m.StepsLeft = b - 1
	q8 = Fn16814(m, c, 88, l2)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	g = l2
	goto b
aH:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if qP&2 != 0 {
		goto C
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn16808(m, l0, qQ, l2)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qS = Fn16814(m, c, 184, l2)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	j = l2
	goto c
az:
	hf = 0
	m.StepsLeft = b - 1
	Fn16987(m, l0, e, l2, hf, hf)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	j = l2
	goto c
aA:
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dp = hd - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dp
	m.StepsLeft = b - 1
	qF = Fn16675(m, c, 76, 0, l2)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	he = hd - 1
	m.StepsLeft = b - 1
	Fn16986(m, l0, e, he, dp)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qI = Fn16675(m, c, 72, 1, l2)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16877(m, c, he)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qL = Fn16675(m, c, 87, l2, 0)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16877(m, c, dp)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	j = l2
	goto c
aW:
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if g1 != 0 {
		goto bT
	}
bU:
	m.StepsLeft = b - 1
	g3 = Fn16980(m, l0, J)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = g3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(g4)
	g5 = g3
	g6 = g4
bV:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if g8 == 176 {
		goto bW
	}
	g9 = g8
bX:
	ha = g9 & 255
	if ha != 177 {
		goto bY
	}
	hb = J
bZ:
	qA = *(*int32)(unsafe.Add(a, uint32(hb)+20))
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	do = qB
b0:
	if g7 != do {
		goto b1
	}
	hc = g5
b2:
	qE = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	p = hc + qE
	goto d
av:
	qo = *(*int32)(unsafe.Add(a, uint32(l0)))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(qo)+83)))
	if qp != 0 {
		p = 0
		goto d
	}
	if C != 139 {
		goto m
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if qq&16 == 0 {
		goto m
	}
	qr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(qs)))
	if g0 == 1 {
		goto m
	}
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if qt != 0 {
		g = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g0
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8759673, d+48)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	g = l2
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if oV&1 != 0 {
		goto b3
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(W)+80)))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if oZ&128 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 10731
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 10732
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = l0
	o0 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(o0)
	m.StepsLeft = b - 1
	o1 = Fn16396(m, d+144, e)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+164)))
	if o3 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	o4 = Fn16984(m, l0, e, -1)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	p = o4
	goto d
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bB == 0 {
		goto N
	}
	dc = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if dc < 0 {
		goto N
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bB)+40))
	if dc < oR {
		goto b4
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8922764, d+16)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	g = l2
	goto b
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oz <= c9 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c9 + 1
	oC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	by = oC + c9*20
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = gm
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = gm
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(by))) = 4294967368
b6:
	oD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	gn = Fn16981(m, l0, oD, d+84)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oF <= bz {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bz + 1
	oI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	am = oI + bz*20
	da = 0
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = da
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = gn
	*(*uint16)(unsafe.Add(a, uint32(am)+2)) = uint16(da)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(da)
	gq = bz
b8:
	db = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oJ <= db {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = db + 1
	oM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bA = oM + db*20
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = gs
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = gs
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bA))) = 72
ca:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oO = *(*int32)(unsafe.Add(a, uint32(c)))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+83)))
	if oP != 0 {
		goto cb
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gt = oQ + gq*20
cc:
	*(*int32)(unsafe.Add(a, uint32(gt)+8)) = oN
	g = l2
	goto b
aT:
	op = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	oq = Fn16981(m, l0, op, d+84)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if gh&532480 == 0 {
		c8 = c6
		goto O
	}
	aN = c6
	gi = gh
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gi&524288 != 0 {
		goto ce
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ot != 114 {
		c8 = aN
		goto O
	}
	gj = aN + 12
cf:
	c7 = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if gk&532480 != 0 {
		aN = c7
		gi = gk
		goto cd
	}
	c8 = c7
O:
	ou = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+4)))
	gl = base.B2i32(ov == 0)
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	m.StepsLeft = b - 1
	ox = Fn16411(m, c, 92, oq, l2, gl^1, gl^base.B2i32(ow == 45))
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	g = l2
	goto b
au:
	oj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	gg = Fn16981(m, l0, oj, d+84)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ol <= c5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c5 + 1
	oo = *(*int32)(unsafe.Add(a, uint32(c)+104))
	V = oo + c5*20
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = gg
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(bx)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(bx)
	g = l2
	goto b
aS:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	switch n7 - 154 {
	case 0:
		goto ch
	default:
	case 2:
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 67584
	ob = 156
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(ob)
	m.StepsLeft = b - 1
	oc = Fn16981(m, l0, d+144, d+84)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	of = Fn16981(m, l0, oe, d+80)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oh = Fn16676(m, c, 108, of, oc, l2)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	g = l2
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if nH&64 != 0 {
		goto cj
	}
	nM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	nN = Fn16981(m, l0, nM, d+84)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	nQ = Fn16981(m, l0, nP, d+80)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	cZ = 0
	c0 = nN
	c1 = nQ
ck:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	nS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if nS <= c2 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c2 + 1
	nV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	U = nV + c2*20
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c1
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(c3)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(c3)
cm:
	if cZ == 0 {
		g = l2
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ga = bt + 2
	nW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if nW <= bt {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bt + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bu = nZ + bt*20
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ga
	*(*int64)(unsafe.Add(a, uint32(bu))) = 9
co:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	n0 = *(*int32)(unsafe.Add(a, uint32(c)))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(n0)+83)))
	if n1 != 0 {
		goto cp
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gd = n2 + cZ*20
cq:
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = bv
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if n3 <= bv {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bv + 1
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bw = n6 + bv*20
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = gf
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = gf
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bw))) = 76
	g = l2
	goto b
ax:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 1 < uint32((aj-43)&255) {
		cP = e
		goto n
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	cN = Fn16991(m, m1)
	a = m.M
	b = m.StepsLeft
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	cO = Fn16991(m, m2)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if fT&268435457 != 268435456 {
		goto cs
	}
ct:
	if aj == 44 {
		goto cu
	}
	fV = cO
cv:
	cQ = fV
cw:
	if e != cQ {
		goto cx
	}
	fX = d + 84
	if aj == 44 {
		goto cy
	}
	aK = 16
cz:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+6)))
	if m8&64 == 0 {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+6)))
	if m9&64 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bm = Fn16939(m, l0, fZ, l2)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+108))
	nb = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if nb <= bn {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = bn + 1
	ne = *(*int32)(unsafe.Add(a, uint32(h)+104))
	ak = ne + bn*20
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bm
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(cS)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(ak)+1)) = uint8(cS)
	f1 = bn
cB:
	nf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	ng = Fn16981(m, l0, nf, fX)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	aL = bm
	cU = ng
	cV = f1
	cW = bm
cC:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+108))
	ns = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if ns <= cX {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = cX + 1
	nv = *(*int32)(unsafe.Add(a, uint32(h)+104))
	T = nv + cX*20
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cW
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(cY)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(T)+1)) = uint8(cY)
cE:
	if cV != 0 {
		goto cF
	}
h:
	g = l2
	goto b
Q:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aE == 176 {
		goto cG
	}
	e6 = aE
cH:
	e7 = e6 & 255
	if e7 != 177 {
		goto cI
	}
	e8 = o
cJ:
	lh = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	if li < 2 {
		goto R
	}
	if aE == 176 {
		goto cK
	}
	e9 = aE
cL:
	fa = e9 & 255
	if fa != 177 {
		goto cM
	}
	fb = o
cN:
	ll = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	bc = lm
cO:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	S = ln - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = S
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if lo != 0 {
		g = l2
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cy == 176 {
		goto cP
	}
	fc = cy
cQ:
	fd = fc & 255
	if fd != 177 {
		goto cR
	}
	fe = s
cS:
	lr = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	ff = ls
cT:
	if ff != bc {
		goto cU
	}
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aE == 139 {
		goto cV
	}
	fg = r
	fh = cy
cW:
	if fh&255 == 139 {
		goto cX
	}
	fi = r
cY:
	if N == 56 {
		goto cZ
	}
	fj = N
c0:
	if N == 58 {
		goto c1
	}
	fk = fj
c2:
	if N == 53 {
		goto c3
	}
	fl = fk
c4:
	m.StepsLeft = b - 1
	lA = Fn16675(m, i, 72, 1, l2)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	fm = bc - 1
	fn = l0 + 132
	A = 0
	cz = r
	ad = 8
	cA = fl
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = fo
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = fo
	if cz != 0 {
		goto c6
	}
c7:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch fq - 176 {
	case 0:
		goto c8
	case 1:
		goto c9
	default:
	}
	ft = 0
	if fq != 139 {
		bd = ft
		ae = ft
		goto o
	}
	fu = fg
da:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = ar
	lK = 178
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(lK)
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = o
	lL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+20))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = lN
	*(*uint16)(unsafe.Add(a, uint32(d)+176)) = uint16(A)
	bd = d + 144
	ae = A + fu
o:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch fw - 176 {
	case 0:
		goto db
	case 1:
		goto dc
	default:
	}
	fz = 0
	if fw != 139 {
		be = fz
		af = fz
		goto p
	}
	fA = fi
dd:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = as
	lV = 178
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(lV)
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	lW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+20))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = lY
	*(*uint16)(unsafe.Add(a, uint32(d)+120)) = uint16(A)
	be = d + 88
	af = A + fA
p:
	fC = *(*int32)(unsafe.Add(a, uint32(i)+108))
	cD = cA & 255
	m.StepsLeft = b - 1
	Fn16982(m, l0, bd, be, cD, ae, af, S, cw, int32(uint32(lu)>>10)&1)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if fD == 0 {
		goto S
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(cE) {
		goto S
	}
	l6 = cE + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(l6)
	*(*int32)(unsafe.Add(a, uint32(fn+cE<<2))) = fD
S:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if fE == 0 {
		goto T
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(cF) {
		goto T
	}
	l7 = cF + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(l7)
	*(*int32)(unsafe.Add(a, uint32(fn+cF<<2))) = fE
T:
	switch cD - 55 {
	case 0, 2:
		goto de
	default:
		aF = fC
	}
q:
	fF = *(*int32)(unsafe.Add(a, uint32(i)+112))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if cx == 0 {
		goto df
	}
	if fF <= ag {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = ag + 1
	mi = *(*int32)(unsafe.Add(a, uint32(i)+104))
	aG = mi + ag*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aG))) = 93
r:
	if A != fm {
		goto dh
	}
	mp = *(*int32)(unsafe.Add(a, uint32(i)+108))
	mq = *(*int32)(unsafe.Add(a, uint32(i)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+83)))
	if mr != 0 {
		goto di
	}
	ms = *(*int32)(unsafe.Add(a, uint32(i)+104))
	fN = ms + aF*20
dj:
	*(*int32)(unsafe.Add(a, uint32(fN)+8)) = mp
	m.StepsLeft = b - 1
	Fn16877(m, i, S)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if N != 53 {
		g = l2
		goto b
	}
	m.StepsLeft = b - 1
	mu = Fn16675(m, i, 19, l2, l2)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	g = l2
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	N = C
	cw = r
	cx = 1
	e5 = 0
	goto Q
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	if C == 45 {
		goto dk
	}
	e4 = 53
dl:
	N = e4
	cw = 128
	cx = r
	e5 = 1
	goto Q
aw:
	k5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn16808(m, l0, k5, l2)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k7 = m.G0
	eZ = k7 - 16
	m.G0 = eZ
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if e0 == 0 {
		goto dm
	}
	e1 = 0
	ac = eY + 1
	bb = 67
	e2 = e0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[131]))))
	D = k8 | e1<<8
	if D <= 1668050785 {
		goto do
	}
	if base.B2i32(D != 1668050786)&base.B2i32(D != 1952807028) != 0 {
		goto s
	}
	e3 = 66
dp:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aC = e3
	aD = lc
t:
	if aD != 0 {
		e1 = D
		ac = ac + 1
		bb = aC
		e2 = aD
		goto dn
	}
	cv = aC
U:
	m.G0 = eZ + 16
	m.StepsLeft = b - 1
	ld = Fn16675(m, c, 89, l2, base.I32_extend8_s(cv))
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	j = l2
	goto c
aU:
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p = k4
	goto d
aM:
	k1 = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	m.StepsLeft = b - 1
	k2 = Fn16675(m, c, 79, k1, l2)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	j = l2
	goto c
aK:
	kR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cs = 2
	eN = kR + cs
	m.StepsLeft = b - 1
	kS = Fn18585(m, eN)
	a = m.M
	b = m.StepsLeft
	eO = 1
	a8 = kS&1073741823 - eO
	kT = base.I32_div_s(a8, cs)
	kU = *(*int32)(unsafe.Add(a, uint32(c)))
	kV = base.I32_div_s(a8, cs)
	m.StepsLeft = b - 1
	a9 = Fn16258(m, kU, base.I64_extend_i32_u(kV+eO))
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if a9 != 0 {
		goto dq
	}
dr:
	m.StepsLeft = b - 1
	kZ = Fn16806(m, c, 78, kT, l2, 0, a9, -7)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	j = l2
	goto c
aF:
	kO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	m.StepsLeft = b - 1
	kP = Fn16676(m, c, 76, 0, l2, l2+kO-1)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	j = l2
	goto c
aI:
	kM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn16951(m, c, l2, kM)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	j = l2
	goto c
aJ:
	kK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn16979(m, c, kK, 0, l2)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	j = l2
	goto c
aQ:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eJ&532480 == 0 {
		cr = e
		goto V
	}
	aB = e
	eK = eJ
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eK&524288 != 0 {
		goto dt
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if kF != 114 {
		cr = aB
		goto V
	}
	eL = aB + 12
du:
	cq = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if eM&532480 != 0 {
		aB = cq
		eK = eM
		goto ds
	}
	cr = cq
V:
	kG = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+4)))
	m.StepsLeft = b - 1
	kI = Fn16675(m, c, 72, base.B2i32(kH == 0), l2)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	j = l2
	goto c
aL:
	m.StepsLeft = b - 1
	Fn16977(m, l0, e, 0, l2)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	j = l2
	goto c
B:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ju&32 != 0 {
		goto dv
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cc < 0 {
		goto dw
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if jU == 0 {
		cm = cc
		goto W
	}
	ci = 0
	jV = m.G0
	F = jV - 32
	m.G0 = F
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if eu == ci {
		ab = ci
		goto i
	}
	jW = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	G = eu
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if jX != jW {
		goto X
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if jY != jZ {
		goto X
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if j1 != 0 {
		goto dy
	}
	cj = r
dz:
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	H = Fn16939(m, l0, j8, l2)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(I)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+108))
	if ka <= a5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = a5 + 1
	kd = *(*int32)(unsafe.Add(a, uint32(I)+104))
	a6 = kd + a5*20
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(a6))) = 97
	ck = a5
dB:
	ke = *(*int32)(unsafe.Add(a, uint32(I)))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+83)))
	if kf == 0 {
		goto dC
	}
dD:
	eA = *(*int32)(unsafe.Add(a, uint32(G)))
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = eB
	it = 0
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = it
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = it
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 10794
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l0
	if eA == eB {
		goto u
	}
	m.StepsLeft = b - 1
	kj = Fn16396(m, F+4, eA)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	if kl == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	km = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+108))
	if km <= cl {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+108)) = cl + 1
	kp = *(*int32)(unsafe.Add(a, uint32(aA)+104))
	a7 = kp + cl*20
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(a7))) = 184
u:
	if cj == 0 {
		ab = H
		goto i
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	kr = kq&65407 | j0&128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(kr)
	eD = *(*int32)(unsafe.Add(a, uint32(L)+108))
	ks = *(*int32)(unsafe.Add(a, uint32(L)))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+83)))
	if kt != 0 {
		goto dF
	}
	ku = *(*int32)(unsafe.Add(a, uint32(L)+104))
	eE = ku + cj*20
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = H
	ab = H
i:
	m.G0 = F + 32
	if ab != 0 {
		p = ab
		goto d
	}
	cm = cc
W:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(e)+44))
	kx = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	m.StepsLeft = b - 1
	Fn16916(m, kv, kw, cm, kx, l2)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	if cn == 0 {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(co)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz)+83)))
	if kA == 0 {
		goto dG
	}
	cp = 13710664
dH:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if eH != 95 {
		goto dI
	}
	eI = cn
dJ:
	*(*uint16)(unsafe.Add(a, uint32(cp)+2)) = uint16(eI)
Y:
	p = l2
	goto d
aP:
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ja = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if b7 < ja {
		goto dK
	}
	m.StepsLeft = b - 1
	js = Fn16675(m, c, 76, 0, l2)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	g = l2
	goto b
dK:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if jb == 0 {
		goto dL
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if jd != 0 {
		goto dM
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if jn != 0 {
		goto B
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jp = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	m.StepsLeft = b - 1
	jq = Fn16676(m, c, 95, jo, jp, l2)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	j = l2
	goto c
dL:
	jc = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	p = jc + b7
	goto d
dM:
	je = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	b8 = je + b7*20
	ec = *(*int32)(unsafe.Add(a, uint32(b8)))
	jf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	m.StepsLeft = b - 1
	jh = Fn16676(m, c, 95, jf, jg, l2)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if ec == 0 {
		j = l2
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if ed < 0 {
		j = l2
		goto c
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj+ed*12)+5)))
	if jk != 69 {
		j = l2
		goto c
	}
	m.StepsLeft = b - 1
	jl = Fn16814(m, c, 88, l2)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	j = l2
	goto c
dv:
	jv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	b9 = Fn16939(m, l0, jv, l2)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	ee = 68
	ca = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if ca < 0 {
		cb = ee
		goto Z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+44))
	jx = int32(*(*int16)(unsafe.Add(a, uint32(ef)+34)))
	if jx <= ca {
		cb = ee
		goto Z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	eg = int32(*(*int8)(unsafe.Add(a, uint32(jy+ca*12)+5)))
	if eg < 66 {
		p = b9
		goto d
	}
	cb = eg
Z:
	eh = 1
	m.StepsLeft = b - 1
	jz = Fn16806(m, c, 97, b9, eh, 0, cb<<(uint(eh)%32)&254+12250908, -1)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	p = b9
	goto d
dw:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if !(aW < 0) {
		cm = aW - 1
		goto W
	}
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if y < 0 {
		goto dN
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Z = 0
	if y < Z {
		ch = y
		goto aa
	}
	jB = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if jB&32 == 0 {
		ch = y
		goto aa
	}
	cd = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if y == 0 {
		a0 = Z
		goto ab
	}
	if 4 <= uint32(y) {
		goto dO
	}
	ek = Z
	el = Z
dP:
	cg = el*12 + cd + 10
	em = ek
	en = y & 3
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	eo = 1
	ep = int32(uint32(jG^-1)>>5)&eo + em
	eq = en - eo
	if eq != 0 {
		cg = cg + 12
		em = ep
		en = eq
		goto dQ
	}
	a0 = ep
ab:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cd+y*12)+10)))
	if jH&32 == 0 {
		goto dR
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(az)+36)))
	ch = jI + (y - a0)
aa:
	er = base.I32_extend16_s(ch)
dS:
	a1 = er - aW
	jJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	R = jJ + y*12
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+10)))
	if a2&96 != 0 {
		goto dT
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if jP != 69 {
		p = a1
		goto d
	}
	m.StepsLeft = b - 1
	jQ = Fn16675(m, c, 82, a1, l2)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jS = Fn16814(m, c, 88, l2)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	j = l2
	goto c
dN:
	p = aW ^ -1
	goto d
dO:
	aa = cd + 46
	ei = Z
	ej = Z
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(aa-36))))
	aX = -1
	aY = 5
	aZ = 1
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(aa-24))))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(aa-12))))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ce = int32(uint32(jC^aX)>>(uint(aY)%32))&aZ + ei + int32(uint32(jD^aX)>>(uint(aY)%32))&aZ + int32(uint32(jE^aX)>>(uint(aY)%32))&aZ + int32(uint32(jF^aX)>>(uint(aY)%32))&aZ
	cf = ej + 4
	if y&32764 != cf {
		aa = aa + 48
		ei = ce
		ej = cf
		goto dU
	}
	if y&3 == 0 {
		a0 = ce
		goto ab
	}
	ek = ce
	el = cf
	goto dP
dR:
	er = base.I32_extend16_s(a0)
	goto dS
dT:
	if a2&256 != 0 {
		goto dV
	}
	es = a2 | 256
	*(*uint16)(unsafe.Add(a, uint32(R)+10)) = uint16(es)
	if a2&128 != 0 {
		goto dW
	}
	et = es
dX:
	jO = et & 65151
	*(*uint16)(unsafe.Add(a, uint32(R)+10)) = uint16(jO)
	p = a1
	goto d
dV:
	jK = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jK
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8937342, d)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	p = 0
	goto d
dW:
	m.StepsLeft = b - 1
	Fn16976(m, l0, az, R, a1)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(R)+10)))
	et = jN
	goto dX
dY:
	ab = ci
	goto i
X:
	eF = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if eF != 0 {
		G = eF
		goto dx
	}
	goto dY
dy:
	ev = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+108))
	j2 = *(*int32)(unsafe.Add(a, uint32(L)+112))
	if j2 <= a3 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(L)+108)) = a3 + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+104))
	ex = 20
	a4 = j5 + a3*ex
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(a4))) = ex
	ey = a3
d0:
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	j7 = j6 & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(j7)
	cj = ey
	goto dz
dZ:
	ew = 0
	m.StepsLeft = b - 1
	j3 = Fn16410(m, L, 20, ev, ew, ew)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	ey = j3
	goto d0
dA:
	m.StepsLeft = b - 1
	kb = Fn16410(m, I, 97, H, 1, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	ck = kb
	goto dB
dC:
	kg = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if ck < 0 {
		goto d1
	}
	ez = ck
d2:
	m.StepsLeft = b - 1
	Fn16400(m, I, kg+ez*20, G+17, 1)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto dD
d1:
	kh = *(*int32)(unsafe.Add(a, uint32(I)+108))
	ez = kh - 1
	goto d2
dE:
	eC = 0
	m.StepsLeft = b - 1
	kn = Fn16410(m, aA, 184, H, eC, eC)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto u
dF:
	*(*int32)(unsafe.Add(a, _consts[132])) = eD
	*(*int32)(unsafe.Add(a, _consts[133])) = H
	ab = H
	goto i
dG:
	kB = *(*int32)(unsafe.Add(a, uint32(co)+104))
	kC = *(*int32)(unsafe.Add(a, uint32(co)+108))
	eG = 20
	cp = kB + kC*eG - eG
	goto dH
dI:
	if eH != 180 {
		goto Y
	}
	eI = cn & 1
	goto dJ
dt:
	kE = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	eL = kE + 8
	goto du
dq:
	eP = 0
	if 2 <= a8 {
		goto d3
	}
	eX = eP
d4:
	kY = 0
	*(*uint8)(unsafe.Add(a, uint32(eX+a9))) = uint8(kY)
	goto dr
d3:
	ct = 0
	cu = eP
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = ct + eN
	ba = 1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+ba))))
	eS = 7
	eT = 9
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	kX = (int32(uint32(base.I32_extend8_s(eR<<(uint(ba)%32)))>>(uint(eS)%32))&eT+eR)&15 | (int32(uint32(base.I32_extend8_s(eU<<(uint(ba)%32)))>>(uint(eS)%32))&eT+eU)<<4
	*(*uint8)(unsafe.Add(a, uint32(cu+a9))) = uint8(kX)
	eV = cu + ba
	eW = ct + 2
	if eW < a8-1 {
		ct = eW
		cu = eV
		goto d5
	}
	eX = eV
	goto d4
dm:
	cv = 67
	goto U
s:
	if base.B2i32(D != 1919246700)&base.B2i32(D != 1718382433)&base.B2i32(D != 1685026146)|base.B2i32(bb != 67) == 0 {
		goto d6
	}
	if D&16777215 != 6909556 {
		e3 = bb
		goto dp
	}
	cv = 68
	goto U
d7:
	switch bb - 67 {
	case 0, 2:
		goto d8
	default:
		goto s
	}
do:
	if D == 1651273570 {
		goto d7
	}
	if D != 1667785074 {
		goto s
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aC = 66
	aD = k9
	goto t
d8:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aC = 65
	aD = la
	goto t
d6:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aC = 69
	aD = lb
	goto t
dk:
	e4 = 54
	goto dl
R:
	cI = 0
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if base.B2i32(cx == cI)|base.B2i32(mw&64 == cI) == cI {
		goto d9
	}
	m.StepsLeft = b - 1
	mz = Fn16981(m, l0, o, d+84)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = mz
	mB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	mC = Fn16981(m, l0, mB, d+80)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = mC
	cJ = 0
ea:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if mE <= cK {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cK + 1
	mH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bj = mH + cK*20
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = fO
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = fO
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bj))) = 4294967368
ec:
	mI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+144))
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn16982(m, l0, o, mI, N, cL, cM, mJ+2, cw, int32(uint32(mK)>>10)&1)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if e5 != 0 {
		goto ed
	}
	if fP <= ai {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai + 1
	mR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aI = mR + ai*20
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(aI))) = 93
ef:
	if cJ == 0 {
		g = l2
		goto b
	}
	mS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	mT = Fn16675(m, c, 9, 0, mS+2)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mW = *(*int32)(unsafe.Add(a, uint32(c)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+83)))
	if mX != 0 {
		goto eg
	}
	mY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fS = mY + cJ*20
eh:
	*(*int32)(unsafe.Add(a, uint32(fS)+8)) = mV
	m.StepsLeft = b - 1
	mZ = Fn16675(m, c, 76, 0, l2)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	g = l2
	goto b
cG:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	e6 = lf
	goto cH
cI:
	if e7 != 139 {
		goto R
	}
	lg = *(*int32)(unsafe.Add(a, uint32(o)+20))
	e8 = lg
	goto cJ
cK:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	e9 = lj
	goto cL
cM:
	if fa != 139 {
		bc = 1
		goto cO
	}
	lk = *(*int32)(unsafe.Add(a, uint32(o)+20))
	fb = lk
	goto cN
cP:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	fc = lp
	goto cQ
cR:
	if fd != 139 {
		ff = 1
		goto cT
	}
	lq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fe = lq
	goto cS
cU:
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8733457, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	g = l2
	goto b
cV:
	m.StepsLeft = b - 1
	lv = Fn16980(m, l0, o)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	fg = lv
	fh = lx
	goto cW
cX:
	m.StepsLeft = b - 1
	ly = Fn16980(m, l0, s)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	fi = ly
	goto cY
cZ:
	fj = 57
	goto c0
c1:
	fk = 55
	goto c2
c3:
	fl = 54
	goto c4
c6:
	lC = *(*int32)(unsafe.Add(a, uint32(i)))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lC)+83)))
	if lD != 0 {
		goto ei
	}
	lE = *(*int32)(unsafe.Add(a, uint32(i)+104))
	fp = lE + cz*20
ej:
	lF = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = lF
	goto c7
ei:
	fp = 13710664
	goto ej
c9:
	lO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(lO+ad)))
	m.StepsLeft = b - 1
	lP = Fn16981(m, l0, fv, d+204)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	bd = fv
	ae = lP
	goto o
c8:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if fr != 177 {
		goto ek
	}
	fs = *(*int32)(unsafe.Add(a, uint32(o)+20))
	lH = *(*int32)(unsafe.Add(a, uint32(fs)))
	if lH < 2 {
		cB = o
		goto ac
	}
	lI = *(*int32)(unsafe.Add(a, uint32(fs+ad)))
	cB = lI
ac:
	lJ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bd = cB
	ae = A + lJ
	goto o
ek:
	if fr != 139 {
		cB = o
		goto ac
	}
	lG = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fu = lG
	goto da
dc:
	lZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(lZ+ad)))
	m.StepsLeft = b - 1
	l3 = Fn16981(m, l0, fB, d+200)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	be = fB
	af = l3
	goto p
db:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if fx != 177 {
		goto el
	}
	fy = *(*int32)(unsafe.Add(a, uint32(s)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(fy)))
	if lS < 2 {
		cC = s
		goto ad
	}
	lT = *(*int32)(unsafe.Add(a, uint32(fy+ad)))
	cC = lT
ad:
	lU = *(*int32)(unsafe.Add(a, uint32(s)+28))
	be = cC
	af = A + lU
	goto p
el:
	if fx != 139 {
		cC = s
		goto ad
	}
	lR = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fA = lR
	goto dd
de:
	if fm <= A {
		aF = fC
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+108))
	l8 = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if !(l8 <= bf) {
		*(*int32)(unsafe.Add(a, uint32(i)+108)) = bf + 1
		mb = *(*int32)(unsafe.Add(a, uint32(i)+104))
		bg = mb + bf*20
		iu = 0
		*(*int64)(unsafe.Add(a, uint32(bg)+1)) = iu
		mc = 59
		*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(mc)
		*(*int64)(unsafe.Add(a, uint32(bg)+9)) = iu
		*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 0
		aF = bf
		goto q
	}
	cG = 0
	m.StepsLeft = b - 1
	l9 = Fn16410(m, i, 59, cG, cG, cG)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	aF = l9
	goto q
df:
	if !(fF <= ag) {
		*(*int32)(unsafe.Add(a, uint32(i)+108)) = ag + 1
		mf = *(*int32)(unsafe.Add(a, uint32(i)+104))
		bh = mf + ag*20
		fH = 0
		*(*int32)(unsafe.Add(a, uint32(bh)+16)) = fH
		*(*int32)(unsafe.Add(a, uint32(bh)+12)) = fH
		*(*int32)(unsafe.Add(a, uint32(bh)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(bh))) = 72
		goto r
	}
	fG = 0
	m.StepsLeft = b - 1
	md = Fn16410(m, i, 72, fG, l2, fG)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto r
dg:
	m.StepsLeft = b - 1
	mg = Fn16410(m, i, 93, ae, l2, af)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	goto r
dh:
	fI = *(*int32)(unsafe.Add(a, uint32(i)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if cD == 54 {
		goto em
	}
	if fI <= ah {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = ah + 1
	mo = *(*int32)(unsafe.Add(a, uint32(i)+104))
	bi = mo + ah*20
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = fL
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(bi))) = 9
eo:
	if A == bc-2 {
		goto ep
	}
	fM = cA
eq:
	cH = fM
ae:
	A = A + 1
	cz = aF
	ad = ad + 16
	cA = cH
	goto c5
em:
	if !(fI <= ah) {
		*(*int32)(unsafe.Add(a, uint32(i)+108)) = ah + 1
		ml = *(*int32)(unsafe.Add(a, uint32(i)+104))
		aH = ml + ah*20
		fJ = 0
		*(*int32)(unsafe.Add(a, uint32(aH)+16)) = fJ
		*(*int32)(unsafe.Add(a, uint32(aH)+12)) = fJ
		*(*int32)(unsafe.Add(a, uint32(aH)+8)) = S
		*(*int32)(unsafe.Add(a, uint32(aH)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(aH))) = 52
		cH = 54
		goto ae
	}
	m.StepsLeft = b - 1
	mj = Fn16410(m, i, 52, l2, S, 0)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	cH = 54
	goto ae
en:
	fK = 0
	m.StepsLeft = b - 1
	mm = Fn16410(m, i, 9, fK, S, fK)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto eo
ep:
	fM = N
	goto eq
di:
	fN = 13710664
	goto dj
d9:
	m.StepsLeft = b - 1
	mx = Fn16983(m, l0, e, d+76, d+144, d+84, d+80)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	cJ = mx
	goto ea
eb:
	m.StepsLeft = b - 1
	mF = Fn16410(m, c, 72, 1, l2, 0)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	goto ec
ed:
	if !(fP <= ai) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai + 1
		mO = *(*int32)(unsafe.Add(a, uint32(c)+104))
		bk = mO + ai*20
		fR = 0
		*(*int32)(unsafe.Add(a, uint32(bk)+16)) = fR
		*(*int32)(unsafe.Add(a, uint32(bk)+12)) = fR
		*(*int32)(unsafe.Add(a, uint32(bk)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(bk))) = 72
		g = l2
		goto b
	}
	fQ = 0
	m.StepsLeft = b - 1
	mM = Fn16410(m, c, 72, fQ, l2, fQ)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	g = l2
	goto b
ee:
	m.StepsLeft = b - 1
	mP = Fn16410(m, c, 93, cL, l2, cM)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto ef
eg:
	fS = 13710664
	goto eh
n:
	cQ = cP
	goto cw
er:
	if base.B2i32(fT&536870913 != 536870912)&base.B2i32(fU&268435457 != 268435456) != 0 {
		cP = e
		goto n
	}
	if aj == 44 {
		goto es
	}
	fW = cN
et:
	cP = fW
	goto n
cs:
	fU = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if fU&536870913 != 536870912 {
		goto er
	}
	goto ct
cu:
	fV = cN
	goto cv
es:
	fW = cO
	goto et
cx:
	m.StepsLeft = b - 1
	bl = Fn16939(m, l0, cQ, l2)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+108))
	m4 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if !(m4 <= cR) {
		*(*int32)(unsafe.Add(a, uint32(h)+108)) = cR + 1
		m7 = *(*int32)(unsafe.Add(a, uint32(h)+104))
		aJ = m7 + cR*20
		*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bl
		*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bl
		*(*int32)(unsafe.Add(a, uint32(aJ))) = 44
		goto h
	}
	m.StepsLeft = b - 1
	m5 = Fn16410(m, h, 44, bl, bl, l2)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto h
cy:
	aK = 17
	goto cz
P:
	m.StepsLeft = b - 1
	bo = Fn16939(m, l0, fY, l2)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj)+6)))
	if nk&64 != 0 {
		goto eu
	}
	f4 = 0
	f5 = r
ev:
	np = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	nq = Fn16981(m, l0, np, fX)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	aL = f4
	cU = bo
	cV = f5
	cW = nq
	goto cC
cA:
	f0 = 0
	m.StepsLeft = b - 1
	nc = Fn16410(m, h, aK, bm, f0, f0)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	f1 = nc
	goto cB
eu:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+108))
	nl = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if nl <= bp {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = bp + 1
	no = *(*int32)(unsafe.Add(a, uint32(h)+104))
	al = no + bp*20
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cT
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bo
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(cT)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(al)+1)) = uint8(cT)
	f3 = bp
ex:
	f4 = bo
	f5 = f3
	goto ev
ew:
	f2 = 0
	m.StepsLeft = b - 1
	nm = Fn16410(m, h, aK, bo, f2, f2)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	f3 = nm
	goto ex
cD:
	m.StepsLeft = b - 1
	nt = Fn16410(m, h, aj, cW, cU, l2)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	goto cE
cF:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+108))
	f6 = bq + 2
	nw = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if nw <= bq {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = bq + 1
	nz = *(*int32)(unsafe.Add(a, uint32(h)+104))
	br = nz + bq*20
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = f8
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = f8
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = f6
	*(*int64)(unsafe.Add(a, uint32(br))) = 9
ez:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+108))
	nA = *(*int32)(unsafe.Add(a, uint32(h)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA)+83)))
	if nB != 0 {
		goto eA
	}
	nC = *(*int32)(unsafe.Add(a, uint32(h)+104))
	f9 = nC + cV*20
eB:
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = bs
	nD = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if nD <= bs {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = bs + 1
	nG = *(*int32)(unsafe.Add(a, uint32(h)+104))
	aM = nG + bs*20
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = 43
	goto h
ey:
	f7 = 0
	m.StepsLeft = b - 1
	nx = Fn16410(m, h, 9, f7, f6, f7)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto ez
eA:
	f9 = 13710664
	goto eB
eC:
	m.StepsLeft = b - 1
	nE = Fn16410(m, h, 43, aL, aL, l2)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto h
cj:
	m.StepsLeft = b - 1
	nI = Fn16983(m, l0, e, d+76, d+144, d+84, d+80)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	nK = *(*int32)(unsafe.Add(a, uint32(d)+76))
	nL = *(*int32)(unsafe.Add(a, uint32(d)+144))
	cZ = nI
	c0 = nK
	c1 = nL
	goto ck
cl:
	m.StepsLeft = b - 1
	nT = Fn16410(m, c, C, c1, c0, l2)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	goto cm
cn:
	gb = 0
	m.StepsLeft = b - 1
	nX = Fn16410(m, c, 9, gb, ga, gb)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto co
cp:
	gd = 13710664
	goto cq
cr:
	ge = 0
	m.StepsLeft = b - 1
	n4 = Fn16410(m, c, 76, ge, l2, ge)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	g = l2
	goto b
ch:
	n9 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	m.StepsLeft = b - 1
	Fn16979(m, c, n9, 1, l2)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	j = l2
	goto c
ci:
	m.StepsLeft = b - 1
	Fn16977(m, l0, c4, 1, l2)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	j = l2
	goto c
cg:
	m.StepsLeft = b - 1
	om = Fn16410(m, c, C, gg, l2, 0)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	g = l2
	goto b
ce:
	os = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	gj = os + 8
	goto cf
b5:
	m.StepsLeft = b - 1
	oA = Fn16410(m, c, 72, 1, l2, 0)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto b6
b7:
	gp = 0
	m.StepsLeft = b - 1
	oG = Fn16410(m, c, C, gn, gp, gp)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	gq = oG
	goto b8
b9:
	gr = 0
	m.StepsLeft = b - 1
	oK = Fn16410(m, c, 72, gr, l2, gr)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	goto ca
cb:
	gt = 13710664
	goto cc
b4:
	oT = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	oU = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	p = oT + (oU + dc)
	goto d
b3:
	oW = *(*int32)(unsafe.Add(a, uint32(e)+44))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+56))
	p = oX
	goto d
M:
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if n != 0 {
		goto eD
	}
	q = r
eE:
	o7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	l = Fn16441(m, W, o7, q, oY, 0)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	if l == 0 {
		goto v
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if o9 != 0 {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dd&262144 == 0 {
		goto af
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if pa != 0 {
		goto af
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if pb&32 == 0 {
		goto v
	}
af:
	de = 0
	if base.B2i32(n == de)|base.B2i32(dd&4194304 == de) == de {
		goto eF
	}
	if dd&2621440 != 0 {
		goto eG
	}
eH:
	if 0 < q {
		goto eI
	}
	gW = 0
	if n != 0 {
		h3 = gW
		goto G
	}
	gX = r
	gY = gW
eJ:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = gZ
	ie = gZ
	dL = gX
	dM = gY
	goto D
eD:
	o6 = *(*int32)(unsafe.Add(a, uint32(n)))
	q = o6
	goto eE
v:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8922740, d+32)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	g = l2
	goto b
eF:
	pc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gu = m.G0
	B = gu + -64
	m.G0 = B
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch pc {
	case 0:
		goto eK
	case 1:
		goto eL
	case 2:
		goto eM
	case 3:
		goto eN
	case 4:
		goto eO
	case 5:
		goto eP
	default:
	}
	pA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	pB = Fn16939(m, l0, pA, l2)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	u = pB
e:
	m.G0 = B - -64
	p = u
	goto d
eO:
	p3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	gO = Fn16909(m, p3)
	a = m.M
	b = m.StepsLeft
	if 65 <= gO {
		goto eQ
	}
	gP = 8667882
eR:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+108))
	p5 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if p5 <= bE {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = bE + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bF = p8 + bE*20
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = gR
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = gR
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bF))) = 118
	dm = bE
eT:
	p9 = *(*int32)(unsafe.Add(a, uint32(f)))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(p9)+83)))
	if qa != 0 {
		u = l2
		goto e
	}
	qb = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if dm < 0 {
		goto eU
	}
	gS = dm
eV:
	m.StepsLeft = b - 1
	Fn16400(m, f, qb+gS*20, gP, 0)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	u = l2
	goto e
eL:
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if pR == 168 {
		goto eW
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pZ = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pZ <= dl {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = dl + 1
	p2 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bD = p2 + dl*20
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = gN
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bD))) = 76
	u = l2
	goto e
eM:
	pK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	m.StepsLeft = b - 1
	gH = Fn16992(m, l0, pK, pL, -1)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pN = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pN <= dj {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = dj + 1
	pQ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aQ = pQ + dj*20
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = gI
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = gI
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 72
	u = l2
	goto e
eN:
	pD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(n)+24))
	m.StepsLeft = b - 1
	gF = Fn16989(m, 0, pD, pE, -1)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pG = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pG <= di {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = di + 1
	pJ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aP = pJ + di*20
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = gG
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gG
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = gF
	*(*int32)(unsafe.Add(a, uint32(aP))) = 72
	u = l2
	goto e
eP:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	px = 158
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(px)
	m.StepsLeft = b - 1
	py = Fn16939(m, l0, gu+-56, l2)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	u = py
	goto e
eK:
	gv = *(*int32)(unsafe.Add(a, uint32(n)))
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	df = gw - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = df
	pd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn16808(m, l0, pd, l2)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if 2 <= gv {
		goto e0
	}
e1:
	pl = *(*int32)(unsafe.Add(a, uint32(f)))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(pl)+83)))
	if pm != 0 {
		goto e2
	}
	pn = *(*int32)(unsafe.Add(a, uint32(f)+104))
	po = *(*int32)(unsafe.Add(a, uint32(f)+108))
	gA = 20
	gB = pn + po*gA - gA
e3:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if pp != 81 {
		goto ag
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if gC <= 0 {
		goto ag
	}
	pq = *(*int32)(unsafe.Add(a, uint32(f)+104))
	pr = 1
	*(*uint16)(unsafe.Add(a, uint32(pq+gC*20-18))) = uint16(pr)
ag:
	gD = 0
	gE = gD - gw
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(bC)+64))
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+68))
	if ps+pt < gD {
		goto e4
	}
	pv = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	pw = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(pv+gE<<2))) = pw
	u = l2
	goto e
e0:
	dg = n + 24
	gx = gv - 1
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pf = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pf <= dh {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = dh + 1
	pi = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aO = pi + dh*20
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = gy
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aO))) = 52
e7:
	pj = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.StepsLeft = b - 1
	Fn16808(m, l0, pj, l2)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	gz = gx - 1
	if gz != 0 {
		dg = dg + 16
		gx = gz
		goto e5
	}
	goto e1
e6:
	m.StepsLeft = b - 1
	pg = Fn16410(m, f, 52, l2, df, 0)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto e7
e2:
	gB = 13710664
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn16954(m, bC, f, gE)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	u = l2
	goto e
eZ:
	m.StepsLeft = b - 1
	pH = Fn16410(m, f, 72, gF, l2, 0)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	u = l2
	goto e
eY:
	m.StepsLeft = b - 1
	pO = Fn16410(m, f, 72, gH, l2, 0)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	u = l2
	goto e
eW:
	pS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(gJ)+28))
	m.StepsLeft = b - 1
	gK = Fn16865(m, pS, pT, 1)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pV = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if !(pV <= dk) {
		*(*int32)(unsafe.Add(a, uint32(f)+108)) = dk + 1
		pY = *(*int32)(unsafe.Add(a, uint32(f)+104))
		aR = pY + dk*20
		gL = 0
		*(*int32)(unsafe.Add(a, uint32(aR)+16)) = gL
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gL
		*(*int32)(unsafe.Add(a, uint32(aR)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gK
		*(*int32)(unsafe.Add(a, uint32(aR))) = 72
		u = l2
		goto e
	}
	m.StepsLeft = b - 1
	pW = Fn16410(m, f, 72, gK, l2, 0)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	u = l2
	goto e
eX:
	gM = 0
	m.StepsLeft = b - 1
	p0 = Fn16410(m, f, 76, gM, l2, gM)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	u = l2
	goto e
eQ:
	p4 = *(*int32)(unsafe.Add(a, uint32(gO<<2)+uint32(_consts[134])))
	gP = p4
	goto eR
eS:
	gQ = 0
	m.StepsLeft = b - 1
	p6 = Fn16410(m, f, 118, gQ, l2, gQ)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	dm = p6
	goto eT
eU:
	qc = *(*int32)(unsafe.Add(a, uint32(f)+108))
	gS = qc - 1
	goto eV
eG:
	m.StepsLeft = b - 1
	Fn16985(m, l0, e, l)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	goto eH
eI:
	dn = r
	bG = 0
	bH = n + 8
	bI = r
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 31 < uint32(bG) {
		an = bI
		goto ah
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 10731
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 10732
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = l0
	qf = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(qf)
	if gT != 0 {
		goto e9
	}
fa:
	an = int32(int64(int32(1)<<(uint(bG)%32)) | int64(bI))
ah:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	gU = 0
	if base.B2i32(qj&32 == gU)|dn == gU {
		goto fb
	}
	aS = dn
fc:
	gV = bG + 1
	if q != gV {
		dn = aS
		bG = gV
		bH = bH + 16
		bI = an
		goto e8
	}
	if n == 0 {
		goto fd
	}
	if an != 0 {
		goto by
	}
	h3 = aS
	goto G
e9:
	m.StepsLeft = b - 1
	qg = Fn16396(m, d+144, gT)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+164)))
	if qi == 0 {
		an = bI
		goto ah
	}
	goto fa
fb:
	qk = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.StepsLeft = b - 1
	ql = Fn16431(m, l0, qk)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	aS = ql
	goto fc
fd:
	gX = aS
	gY = an
	goto eJ
m:
	m.StepsLeft = b - 1
	qv = Fn16980(m, l0, e)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	p = qv
	goto d
bT:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	if uint32(qx) <= uint32(g2) {
		g5 = g1
		g6 = g2
		goto bV
	}
	goto bU
bW:
	g9 = g6
	goto bX
bY:
	if ha != 139 {
		do = 1
		goto b0
	}
	qz = *(*int32)(unsafe.Add(a, uint32(J)+20))
	hb = qz
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = do
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = g7
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8490701, d - -64)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(J)+28))
	hc = qD
	goto b2
bO:
	ap = dq + 46
	hg = ao
	hh = ao
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(ap-36))))
	bJ = -1
	bK = 5
	bL = 1
	qW = int32(*(*uint16)(unsafe.Add(a, uint32(ap-24))))
	qX = int32(*(*uint16)(unsafe.Add(a, uint32(ap-12))))
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	dr = int32(uint32(qV^bJ)>>(uint(bK)%32))&bL + hg + int32(uint32(qW^bJ)>>(uint(bK)%32))&bL + int32(uint32(qX^bJ)>>(uint(bK)%32))&bL + int32(uint32(qY^bJ)>>(uint(bK)%32))&bL
	ds = hh + 4
	if z&32764 != ds {
		ap = ap + 48
		hg = dr
		hh = ds
		goto fe
	}
	if z&3 == 0 {
		bM = dr
		goto L
	}
	hi = dr
	hj = ds
	goto bP
bR:
	hp = base.I32_extend16_s(bM)
	goto bS
J:
	rm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	rn = Fn16676(m, c, 20, rm, 0, l2)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	rq = rp & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(rq)
	rr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn16808(m, l0, rr, l2)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ru = rt&65407 | rb&128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ru)
	rv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	rw = *(*int32)(unsafe.Add(a, uint32(c)))
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(rw)+83)))
	if rx != 0 {
		goto ff
	}
	ry = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hr = ry + rn*20
fg:
	*(*int32)(unsafe.Add(a, uint32(hr)+8)) = rv
	g = l2
	goto b
bN:
	rd = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	re = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	g = rd + re
	goto b
ff:
	hr = 13710664
	goto fg
bD:
	hs = 0
	m.StepsLeft = b - 1
	w = Fn16828(m, bO, dx, hs, hs)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+83)))
	if rB != 0 {
		goto fh
	}
	ht = d + 84
	rD = m.G0
	O = rD - 32
	m.G0 = O
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dy == 176 {
		goto fi
	}
	hu = dy
fj:
	hv = hu & 255
	if hv != 177 {
		goto fk
	}
	hw = w
fl:
	rG = *(*int32)(unsafe.Add(a, uint32(hw)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(rG)))
	if bP != 1 {
		goto fm
	}
fn:
	m.StepsLeft = b - 1
	rH = Fn16981(m, l0, w, ht)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	bS = rH
w:
	m.G0 = O + 32
	if w == 0 {
		goto x
	}
	E = w
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if dD&532480 != 0 {
		goto fp
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dE = r0
fq:
	if dE == 176 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bS
	r1 = 176
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(r1)
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dD & -8193
x:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = au
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = hG
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = hG
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = w
	r2 = 54
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(r2)
	dF = w
	hH = d + 144
	goto bE
fh:
	if w == 0 {
		g = l2
		goto b
	}
	m.StepsLeft = b - 1
	Fn16239(m, bO, w)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	g = l2
	goto b
fm:
	*(*int32)(unsafe.Add(a, uint32(ht))) = 0
	if dy == 139 {
		goto fr
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hx + bP
	dz = hx + 1
	if bP <= 0 {
		bS = dz
		goto w
	}
	hy = bP
	bQ = dz
	dA = 8
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rL = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(rL+dA)))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if rM&128 != 0 {
		goto ft
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU != 0 {
		dB = hz
		goto ai
	}
	dC = hz
	bR = 0
fu:
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+83)))
	if rW == 0 {
		goto fv
	}
fw:
	if bR == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn16239(m, dC, bR)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
aj:
	hB = 1
	hC = hy - hB
	if hC != 0 {
		hy = hC
		bQ = bQ + hB
		dA = dA + 16
		goto fs
	}
	bS = dz
	goto w
fi:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	hu = rE
	goto fj
fk:
	if hv != 139 {
		goto fn
	}
	rF = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hw = rF
	goto fl
fr:
	m.StepsLeft = b - 1
	rJ = Fn16980(m, l0, w)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	bS = rJ
	goto w
ai:
	hA = 0
	m.StepsLeft = b - 1
	rU = Fn16828(m, dB, aU, hA, hA)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	dC = dB
	bR = rU
	goto fu
ft:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 10731
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 10732
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l0
	rN = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+24)) = uint16(rN)
	if aU == 0 {
		goto fx
	}
	m.StepsLeft = b - 1
	rO = Fn16396(m, O+4, aU)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(O)+24)))
	if rQ == 0 {
		rR = *(*int32)(unsafe.Add(a, uint32(l0)))
		dB = rR
		goto ai
	}
fx:
	m.StepsLeft = b - 1
	rS = Fn16984(m, l0, aU, bQ)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto aj
fv:
	m.StepsLeft = b - 1
	Fn16808(m, l0, bR, bQ)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	goto fw
fp:
	if dD&524288 != 0 {
		goto fy
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if hD != 114 {
		dE = hD
		goto fq
	}
	hE = E + 12
fz:
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	if hF != 0 {
		E = hF
		goto fo
	}
	goto x
fy:
	rZ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	hE = rZ + 8
	goto fz
bF:
	bT = dv + 24
	hJ = hH
	hK = 0
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bT-16)))
	if dx == 0 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = hL
	dG = hJ
fC:
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hN = hM - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = hN
	m.StepsLeft = b - 1
	Fn16890(m, l0, dG, hN, 16)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.StepsLeft = b - 1
	Fn16808(m, l0, r4, l2)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if r6 <= dH {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dH + 1
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bU = r9 + dH*20
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(bU))) = 9
fE:
	hQ = 0
	hR = hQ - hM
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sa = *(*int32)(unsafe.Add(a, uint32(bV)+64))
	sb = *(*int32)(unsafe.Add(a, uint32(bV)+68))
	if sa+sb < hQ {
		goto fF
	}
	sd = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	se = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(sd+hR<<2))) = se
fG:
	hS = hK + 2
	if hS < hI {
		bT = bT + 32
		hJ = dG
		hK = hS
		goto fA
	}
	goto bG
fB:
	dG = hL
	goto fC
fD:
	hO = 0
	m.StepsLeft = b - 1
	r7 = Fn16410(m, c, 9, hO, bN, hO)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	goto fE
fF:
	m.StepsLeft = b - 1
	Fn16954(m, bV, c, hR)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	goto fG
bH:
	sf = *(*int32)(unsafe.Add(a, uint32(dv+8+hI<<4)))
	m.StepsLeft = b - 1
	Fn16808(m, l0, sf, l2)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn16239(m, bO, dF)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	goto bK
bL:
	hU = 13710664
	goto bM
bz:
	hW = 0
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8594585, hW)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	p = hW
	goto d
bA:
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if hY != 0 {
		goto fH
	}
	dI = l0
fI:
	su = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+27)))
	sv = su | 2
	*(*uint16)(unsafe.Add(a, uint32(dI)+27)) = uint16(sv)
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	hZ = sw
	goto bB
fH:
	dI = hY
	goto fI
bC:
	m.StepsLeft = b - 1
	sx = Fn16675(m, c, 71, 0, 4)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	g = l2
	goto b
bw:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if h4 != 0 {
		h6 = h4 - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(h6)
		sI = *(*int32)(unsafe.Add(a, uint32(l0+h6&255<<2)+132))
		bW = sI
		goto l
	}
	sH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h5 = sH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h5
	bW = h5
	goto l
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h7 - q
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h8 + q
	bW = h8
	goto l
a7:
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if sM&1 == 0 {
		goto a9
	}
	ig = 24
	goto ba
bb:
	Q = l
	goto g
bc:
	Q = l
	goto g
bd:
	Q = l
	goto g
be:
	Q = l
	goto g
bg:
	Q = l
	goto g
bh:
	Q = l
	goto g
bi:
	m.StepsLeft = b - 1
	sV = Fn18585(m, ik)
	a = m.M
	b = m.StepsLeft
	bY = sV&1073741823 + 41
	goto bj
bk:
	m.StepsLeft = b - 1
	sW = Fn16258(m, W, iv)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	t = sW
	goto bl
bm:
	Q = l
	goto g
bn:
	base.MemoryFill(m, t, int32(0), bY)
	goto bo
bp:
	m.StepsLeft = b - 1
	s0 = Fn18585(m, dR)
	a = m.M
	b = m.StepsLeft
	dS = s0&1073741823 + 1
	goto bq
br:
	base.MemoryCopy(m, il, dR, dS)
	goto bs
bt:
	dU = 0
	if dL != 0 {
		goto fJ
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	im = s5
fK:
	m.StepsLeft = b - 1
	s6 = Fn16806(m, c, 86, dU, dU, dU, im, -2)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	in = s8
	goto bu
fJ:
	im = dL
	goto fK
bv:
	if dV == 0 {
		j = l2
		goto c
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dW) {
		j = l2
		goto c
	}
	tb = dW + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(tb)
	*(*int32)(unsafe.Add(a, uint32(l0+dW<<2)+132)) = dV
	j = l2
	goto c
aY:
	ip = 0
	m.StepsLeft = b - 1
	te = Fn16410(m, c, 76, ip, l2, ip)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	j = l2
	goto c
}
func Fn17227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, en, cq, k4, cr, k5, R, eo, ep, eq, cs, k6, ct, er, cu, k7 int64
	var cv, es, et, S, eu, ev, T, ew, ex, k8, k9, cw, ey, U, ez, la int64
	var lb, V, eA, eB, lc, W, X, eC, eD, ld, Y, eE, eF, le, eG, eH int64
	var cx, eI, Z, eJ, eK, eL, aa, eM, lf, lg, eN, ab, eO, lh, li, ac int64
	var eP, eQ, lj, eR, ad, eS, eT, eU, ae, eV, lk, ll, af, eW, eX, eY int64
	var lm, a6, cy, eZ, e0, ag, e1, e2, e3, e4, e5, aE, cz, ah, ai, e6 int64
	var e7, ln, e8, aF, e9, aj, fa, ak, fb, fc, lo int64
	var lp, c, cA, lq, lr, fd, a7, ls, lt, aG, lu, fe, lv, lw, lx, ly int32
	var lz, ff, lA, cB, lB, lC, x, al, lD, fg, lE, lF, a8, fh, lG, fi int32
	var lH, lI, fj, lJ, lK, s, fk, lL, fl, lM, aH, a9, am, an, lN, lO int32
	var lP, fm, fn, fo, cC, cD, fp, fq, fr, fs, cE, aI, ft, lQ, lR, fu int32
	var fv, lS, fw, ba, lT, fx, fy, bb, fz, lU, lV, y, ao, lW, fA, fB int32
	var fC, lX, lY, aJ, fD, lZ, fE, l4, l5, l6, l7, ap, z, l8, cF, l9 int32
	var ma, aK, fF, mb, mc, md, bc, cG, me, mf, fG, mg, mh, A, bd, be int32
	var fH, mi, mj, mk, fI, fJ, ml, fK, fL, mm, fM, mn, mo, mp, mq, mr int32
	var fN, fO, ms, mt, bf, cH, fP, mu, mv, fQ, bg, mw, mx, aL, my, fR int32
	var mz, mA, mB, mC, mD, mE, mF, fS, mG, fT, mH, mI, fU, mJ, bh, cI int32
	var fV, mK, mL, bi, cJ, fW, mM, mN, mO, mP, mQ, mR, fX, bj, mS, mT int32
	var aM, mU, fY, mV, mW, mX, mY, mZ, fZ, m0, f0, m1, m2, f1, m3, m4 int32
	var f2, m5, aN, aO, aq, f3, ar, f4, f5, m6, m7, m8, m9, na, aP, e int32
	var cK, nb, nc, nd, f, k, ne, t, w, B, bk, f6, cL, f7, f8, nf int32
	var f9, ga, ng, nh, ni, nj, nk, bl, gb, cM, gc, nl, nm, bm, cN, nn int32
	var no, gd, np, nq, C, bn, bo, ge, nr, ns, nt, gf, gg, nu, gh, gi int32
	var nv, gj, nw, nx, ny, nz, nA, gk, gl, nB, nC, nD, nE, cO, bp, gm int32
	var cP, gn, nF, nG, bq, cQ, nH, nI, gp, nJ, nK, D, br, bs, gq, nL int32
	var nM, nN, gr, gs, nO, gt, gu, nP, gv, nQ, nR, nS, nT, nU, gw, gx int32
	var nV, cR, nW, nX, nY, bt, gy, cS, gz, nZ, gA, n0, n1, n2, n3, bu int32
	var gB, cT, gC, n4, n5, gD, n6, n7, n8, gE, gF, n9, oa, ob, oc, gG int32
	var bv, gH, cU, gI, gJ, od, oe, of, gK, gL, og, oh, cV, cW, gM, aQ int32
	var oi, r, u, gN, bw, oj, ok, aR, bx, as, at, ol, om, on, gO, gP int32
	var gQ, cX, cY, gR, gS, gT, gU, cZ, aS, gV, oo, op, gW, gX, oq, gY int32
	var by, or, aT, bz, au, av, os, ot, ou, gZ, g0, g1, c0, c1, g2, g3 int32
	var g4, g5, c2, aU, g6, ov, ow, g7, g8, ox, g9, bA, o, oy, ha, oz int32
	var oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP int32
	var oQ, oR, hb, oS, aV, bB, aw, ax, oT, oU, oV, hc, hd, he, c3, c4 int32
	var hf, hg, hh, hi, c5, aW, hj, oW, oX, hk, hl, oY, hm, bC, oZ, aX int32
	var bD, ay, az, o0, o1, o2, hn, ho, hp, c6, c7, hq, hr, hs, ht, c8 int32
	var aY, hu, o3, o4, hv, hw, o5, hx, bE, bF, c9, da, o6, o7, o8, hy int32
	var o9, hz, hA, pa, hB, db, hC, hD, hE, hF, hG, pb, pc, pd, pe, pf int32
	var dc, pg, hH, hI, ph, pi, hJ, hK, hL, hM, hN, hO, aZ, pj, hP, pk int32
	var dd, bG, de, hQ, pl, pm, a0, hR, pn, po, bH, df, pp, pq, hS, pr int32
	var ps, E, bI, bJ, hT, pt, pu, pv, hU, hV, pw, hW, hX, px, hY, py int32
	var pz, pA, pB, pC, hZ, h0, pD, h1, h2, dg, pE, h3, pF, a1, bK, aA int32
	var aB, pG, pH, pI, h4, h5, h6, dh, di, h7, h8, h9, ia, dj, a2, ib int32
	var pJ, pK, ic, id, pL, ie, bL, dk, dl, a3, pM, pN, g, pO, pP, pQ int32
	var pR, bM, dm, pS, pT, ig, pU, pV, F, bN, bO, ih, pW, pX, pY, ii int32
	var ij, pZ, ik, il, p0, im, p1, p2, p3, p4, p5, in, io, p6, p7, p8 int32
	var bP, dn, p9, qa, ip, qb, qc, G, bQ, bR, iq, qd, qe, qf, ir, is int32
	var qg, it, iu, qh, iv, qi, qj, qk, ql, qm, iw, ix, qn, do, qo, iy int32
	var iz, a4, qp, qq, qr, dp, qs, qt, qu, bS, dq, qv, qw, iA, qx, qy int32
	var H, bT, bU, iB, qz, qA, qB, iC, iD, qC, iE, iF, qD, iG, qE, qF int32
	var qG, qH, qI, iH, iI, qJ, iJ, iK, dr, bV, ds, qK, bW, iL, iM, iN int32
	var qL, iO, iP, qM, qN, iQ, iR, iS, qO, qP, qQ, iT, qR, iU, iV, qS int32
	var iW, dt, iX, iY, iZ, i0, i1, qT, qU, qV, qW, qX, du, qY, i2, i3 int32
	var qZ, i4, q0, bX, q1, i5, q2, dv, q3, q4, q5, q6, i6, q7, i7, i8 int32
	var q8, i9, dw, ja, jb, jc, jd, je, q9, ra, rb, rc, rd, dx, re, jf int32
	var jg, rf, jh, rg, ji, jj, jk, dy, rh, ri, a5, jl, rj, rk, rl, bY int32
	var dz, rm, rn, jm, ro, rp, I, bZ, b0, jn, rq, rr, rs, jo, jp, rt int32
	var jq, jr, ru, js, rv, rw, rx, ry, rz, jt, ju, rA, jv, jw, jx, dA int32
	var rB, dB, rC, dC, rD, dD, rE, dE, rF, dF, rG, dG, rH, dH, rI, i int32
	var j, rJ, rK, jy, b1, jz, dI, jA, rL, rM, b2, jB, dJ, jC, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, rV, dK, rW, rX, jD, rY, jE, jF, rZ, jG int32
	var dL, jH, jI, jJ, jK, jL, jM, r0, aC, r1, dM, r2, r3, b3, dN, jN int32
	var r4, r5, b4, dO, jO, r6, r7, b5, dP, jP, r8, r9, sa, sb, sc, dQ int32
	var sd, dR, se, dS, sf, dT, sg, dU, sh, dV, si, l, n, sj, sk, jQ int32
	var sl, dW, sm, sn, so, jR, sp, jS, jT, sq, jU, dX, jV, jW, jX, jY int32
	var jZ, sr, ss, st, su, sv, dY, sw, j0, j1, sx, j2, sy, sz, b6, dZ int32
	var sA, sB, j3, sC, sD, J, b7, b8, j4, sE, sF, sG, j5, j6, sH, j7 int32
	var j8, sI, j9, sJ, sK, sL, sM, sN, ka, kb, sO, kc, kd, ke, sP, kf int32
	var d0, b9, kg, d1, kh, sQ, sR, ki, sS, sT, ca, d2, sU, sV, kj, sW int32
	var sX, K, cb, cc, kk, sY, sZ, s0, kl, km, s1, kn, ko, s2, kp, s3 int32
	var s4, s5, s6, s7, kq, kr, s8, d3, ks, s9, ta, tb, tc, h, td, te int32
	var cd, d4, tf, tg, kt, th, ti, L, ce, cf, ku, tj, tk, tl, kv, kw int32
	var tm, kx, ky, tn, kz, to, tp, tq, tr, ts, kA, kB, tt, tu, tv, tw int32
	var tx, ty, v, tz, d5, tA, d6, tB, d7, tC, d8, tD, d9, tE, p, q int32
	var tF, tG, tH, tI, tJ, ea, tK, tL, kC, tM, kD, kE, tN, kF, eb, kG int32
	var kH, kI, kJ, kK, kL, tO, aD, tP, ec, tQ, tR, cg, ed, kM, tS, tT int32
	var ch, ee, kN, tU, tV, ci, ef, kO, tW, tX, tY, kP, eg, tZ, t0, cj int32
	var t1, t2, kQ, t3, t4, ck, eh, t5, t6, kR, t7, t8, N, cl, cm, kS int32
	var t9, ua, ub, kT, kU, uc, kV, kW, ud, kX, ue, uf, ug, uh, ui, kY int32
	var kZ, uj, k0, uk, cn, ul, um, un, d int32
	var uo, ei, up, uq, O, ur, us, ej, ut, ek, co, el, uu, uv, uw, em float64
	var ux, uy, uz, uA, P, k1, k2, uB, cp, uC, uD, uE, uF float64
	var k3, uG float32
	_, _, _ = nc, oL, oN
	Q = 0
	lp = m.G0
	c = lp - 176
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	if l1 == 0 {
		goto aN
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(al&63)+uint32(_consts[135]))))
	fg = 1
	if uint32((lD-fg)&255) <= uint32(fg) {
		goto aO
	}
	fi = 514
	if al&fi != fi {
		goto ac
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if lH != 1 {
		goto ac
	}
	lI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	s = lI
aP:
	if s == 0 {
		goto aQ
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 120
	lL = base.B2i32(fk == 45)
	fl = s + lL
	lM = m.G0
	aH = lM - 16
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c + 80
	a9 = fl
	am = 8756773
	an = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = int32(*(*int8)(unsafe.Add(a, uint32(am)+1)))
	lO = int32(*(*int8)(unsafe.Add(a, uint32(am)+2)))
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lO<<1)+uint32(_consts[136]))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fn == 48 {
		goto aS
	}
	fo = fn - 49
	cC = a9
	cD = fo
	fp = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if uint32((fq-58)&255) < 246 {
		ba = an
		goto j
	}
	fr = 1
	fs = fp*10 + fq - 48
	if cD&255 != 0 {
		cC = cC + fr
		cD = cD - fr
		fp = fs
		goto aT
	}
	cE = a9 + fo&255 + 1
	aI = fs
aU:
	if base.B2i32(aI < base.I32_extend8_s(lN-48))|base.B2i32(lP < aI) != 0 {
		ba = an
		goto j
	}
	if fm == 0 {
		goto aV
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fm != lR {
		ba = an
		goto j
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	fv = 4
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = fu + fv
	lS = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = aI
	fw = 1
	a9 = cE + fw
	am = am + fv
	an = an + fw
	goto aR
a:
	m.G0 = c + 176
	m.StepsLeft = b
	return d
g:
	if 2 <= l1 {
		goto aW
	}
aX:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if t3 != 0 {
		goto k
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if t4 == 0 {
		goto aY
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(kR-10000) < 4294952583 {
		goto aZ
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	t8 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	N = t7
	cl = kR
	cm = t8
D:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if kS&1 == 0 {
		goto a0
	}
aZ:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3))) = ak
	t9 = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(t9)
a1:
	k0 = 1
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if uk&2 != 0 {
		d = k0
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060799999 < uint64(lo) {
		d = k0
		goto a
	}
	cn = 0
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if ul == cn {
		d = cn
		goto a
	}
	um = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if um < 29 {
		d = cn
		goto a
	}
	un = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(un)
	d = cn
	goto a
a2:
	co = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = co
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	m4 = m3 | 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(m4)
	f2 = 0
	if base.B2i32(base.F64_ge(co, float64(0)) == f2)|base.B2i32(base.F64_lt(co, float64(5.3734845e+06)) == f2) != 0 {
		goto g
	}
	m5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(m5)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(co, float64(8.64e+07)), float64(0.5)))
	goto g
i:
	d = 1
	goto a
ad:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(f1))) = et
	*(*int64)(unsafe.Add(a, uint32(l3))) = et
	goto i
a3:
	es = 0
	*(*int64)(unsafe.Add(a, uint32(a7))) = es
	*(*int64)(unsafe.Add(a, uint32(l3))) = es
	d = cA
	goto a
aN:
	cA = 1
	m.StepsLeft = b - 1
	lq = Fn17239(m, l0)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto b
	}
	if lq == 0 {
		d = cA
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	en = *(*int64)(unsafe.Add(a, uint32(fd)+56))
	if en == 0 {
		goto a4
	}
	cr = en
a5:
	*(*int64)(unsafe.Add(a, uint32(l3))) = cr
	if cr <= 0 {
		d = cA
		goto a
	}
	lA = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(lA)
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = cB
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	lC = lB&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(lC)
	d = cB
	goto a
b:
	m.StepsLeft = b
	return 0
a4:
	a7 = fd + 56
	ls = *(*int32)(unsafe.Add(a, uint32(l0)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if lu < 2 {
		goto ae
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if fe == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	lv = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, aG, a7)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto b
	}
	ff = lv
a6:
	if ff != 0 {
		goto a3
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(a7)))
	cr = k4
	goto a5
ae:
	lx = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	m.StepsLeft = b - 1
	ly = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, aG, c+120)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto b
	}
	uo = *(*float64)(unsafe.Add(a, uint32(c)+120))
	ei = base.F64_mul(uo, float64(8.64e+07))
	if base.F64_lt(ei, float64(-9.223372036854775e+18)) != 0 {
		cq = int64(-9223372036854775807 - 1)
		goto af
	}
	if base.F64_gt(ei, float64(9.223372036854775e+18)) != 0 {
		cq = 9223372036854775807
		goto af
	}
	cq = base.I64_trunc_sat_f64_s(ei)
af:
	*(*int64)(unsafe.Add(a, uint32(a7))) = cq
	ff = ly
	goto a6
aO:
	if al&8 != 0 {
		goto a7
	}
	if al&36 != 0 {
		goto a8
	}
	if al&18 == 0 {
		O = float64(0)
		a8 = 1
		goto E
	}
	m.StepsLeft = b - 1
	uq = Fn16250(m, x)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto b
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	O = uq
	a8 = lF | 1
E:
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = O
	fh = 0
	if base.B2i32(base.F64_ge(O, float64(0)) == fh)|base.B2i32(base.F64_lt(O, float64(5.3734845e+06)) == fh) != 0 {
		goto g
	}
	lG = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(lG)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, float64(8.64e+07)), float64(0.5)))
	goto g
a7:
	up = *(*float64)(unsafe.Add(a, uint32(x)))
	O = up
	a8 = 1
	goto E
a8:
	k5 = *(*int64)(unsafe.Add(a, uint32(x)))
	O = base.F64_convert_i64_s(k5)
	a8 = 1
	goto E
ac:
	fj = 1
	if al&fj != 0 {
		d = fj
		goto a
	}
	m.StepsLeft = b - 1
	lJ = Fn16251(m, x, 1)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto b
	}
	s = lJ
	goto aP
aQ:
	d = 1
	goto a
ag:
	m.StepsLeft = b - 1
	mt = Fn17241(m, s, l3, 1)
	a = m.M
	b = m.StepsLeft
	if mt == 0 {
		goto g
	}
	bf = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bf+s))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[137]))))
	if cH == fP {
		goto ba
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[131]))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[131]))))
	if mB != mC {
		goto ah
	}
bb:
	bf = bf + 1
	goto a9
bc:
	if ba != 3 {
		goto ag
	}
	if fk == 45 {
		goto bd
	}
be:
	fx = fl + 9
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = 1
	bb = fx + fy
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[138]))))
	if lU&fy|base.B2i32(fz == 84) != 0 {
		fx = bb
		goto bf
	}
	m.StepsLeft = b - 1
	lV = Fn17241(m, bb, l3, 1)
	a = m.M
	b = m.StepsLeft
	if lV == 0 {
		goto bg
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if l4 != 0 {
		goto ag
	}
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(l5)
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ap = l6
	z = l7
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z
	l8 = 256
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(l8)
	cF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = cF
	if int32(1)<<(uint(ap)%32)&5546 != 0 {
		aK = 31
		goto G
	}
	if ap != 2 {
		aK = 30
		goto G
	}
	if z&3 == 0 {
		goto bh
	}
bi:
	aK = 28
G:
	if aK < cF {
		goto bj
	}
	fF = 0
bk:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(fF)
	mb = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if mb == 0 {
		goto g
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if mc != 0 {
		goto l
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if md == 0 {
		goto bl
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(fG-10000) < 4294952583 {
		goto bm
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	mh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	A = mg
	bd = fG
	be = mh
H:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if fH&1 == 0 {
		goto bn
	}
bm:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l3))) = R
	mi = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mi)
bo:
	goto g
j:
	goto bc
aS:
	cE = a9
	aI = 0
	goto aU
aV:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = ft + 4
	lQ = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = aI
	ba = an + 1
	goto j
bd:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0 - lT
	goto be
bg:
	y = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+120))
	lW = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if lW != 24 {
		ap = y
		z = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fB = 1
	fC = fA + fB
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fC
	if fB<<(uint(y)%32)&5546 != 0 {
		aJ = 31
		goto I
	}
	if y != 2 {
		aJ = 30
		goto I
	}
	if ao&3 == 0 {
		goto bp
	}
bq:
	aJ = 28
I:
	if fA < aJ {
		ap = y
		z = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fC - aJ
	fD = 1
	lZ = base.B2i32(11 < y)
	if 11 < y {
		goto br
	}
	fE = y + fD
bs:
	ap = fE
	z = ao + lZ
	goto F
bp:
	lX = base.I32_rem_s(ao, int32(400))
	lY = base.I32_rem_s(ao, int32(100))
	if base.B2i32(lX == 0)|lY != 0 {
		aJ = 29
		goto I
	}
	goto bq
br:
	fE = fD
	goto bs
bh:
	l9 = base.I32_rem_s(z, int32(400))
	ma = base.I32_rem_s(z, int32(100))
	if base.B2i32(l9 == 0)|ma != 0 {
		aK = 29
		goto G
	}
	goto bi
bj:
	fF = cF - aK
	goto bk
l:
	goto bo
bn:
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(mj)
	mk = base.B2i32(A < 3)
	if A < 3 {
		goto bt
	}
	fI = A
bu:
	fJ = 306001
	ml = base.I32_div_s(fI*fJ+fJ, int32(10000))
	fK = bd - mk
	fL = 100
	mm = base.I32_div_u_s(fK*36525+172251900, fL)
	fM = (fK + 4800) & 65535
	mn = base.I32_div_u_s(fM, fL)
	mo = base.I32_div_u_s(fM, int32(400))
	eo = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(be+ml+mm-mn+mo+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eo
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if mp == 0 {
		goto l
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	mr = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ur = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	ep = base.I64_extend_i32_s(mq*60000+mr*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(ur, float64(1000)), float64(0.5))) + eo)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ep
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if fN == 0 {
		goto l
	}
	fO = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(fO)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = fO
	ms = fH&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(ms)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ep - base.I64_extend_i32_s(fN*60000)
	goto l
bl:
	bc = 1
	cG = 2000
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if me == 0 {
		A = bc
		bd = cG
		be = bc
		goto H
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if mf != 24 {
		A = bc
		bd = cG
		be = 1
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	A = bc
	bd = cG
	be = 2
	goto H
bt:
	fI = A + 12
	goto bu
ah:
	fU = 0
	m.StepsLeft = b - 1
	mJ = Fn16461(m, s, c+168)
	a = m.M
	b = m.StepsLeft
	if fU < mJ {
		goto a2
	}
	bh = fU
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bh+s))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[139]))))
	if cI == fV {
		goto bw
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[131]))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[131]))))
	if mK == mL {
		goto ai
	}
	bi = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bi+s))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[140]))))
	if cJ == fW {
		goto by
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[131]))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[131]))))
	if mM != mN {
		goto i
	}
bz:
	bi = bi + 1
	goto bx
aj:
	*(*int64)(unsafe.Add(a, uint32(l3))) = ct
	if ct <= 0 {
		goto i
	}
	mG = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(mG)
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = fT
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	mI = mH&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mI)
	goto g
ak:
	if fS != 0 {
		f1 = bg
		goto ad
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(bg)))
	ct = k6
	goto aj
bA:
	mD = *(*int32)(unsafe.Add(a, uint32(aL)+64))
	m.StepsLeft = b - 1
	mE = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, aL, c+120)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto b
	}
	us = *(*float64)(unsafe.Add(a, uint32(c)+120))
	ej = base.F64_mul(us, float64(8.64e+07))
	if base.F64_lt(ej, float64(-9.223372036854775e+18)) != 0 {
		cs = int64(-9223372036854775807 - 1)
		goto al
	}
	if base.F64_gt(ej, float64(9.223372036854775e+18)) != 0 {
		cs = 9223372036854775807
		goto al
	}
	cs = base.I64_trunc_sat_f64_s(ej)
al:
	*(*int64)(unsafe.Add(a, uint32(bg))) = cs
	fS = mE
	goto ak
am:
	goto bA
ba:
	if cH != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	mu = Fn17239(m, l0)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto b
	}
	if mu == 0 {
		goto ah
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eq = *(*int64)(unsafe.Add(a, uint32(fQ)+56))
	if eq != 0 {
		ct = eq
		goto aj
	}
	bg = fQ + 56
	mw = *(*int32)(unsafe.Add(a, uint32(l0)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(aL)))
	if my < 2 {
		goto am
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if fR == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	mz = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, aL, bg)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto b
	}
	fS = mz
	goto ak
ai:
	bh = bh + 1
	goto bv
an:
	m.StepsLeft = b - 1
	mO = Fn17239(m, l0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto b
	}
	if mO == 0 {
		goto i
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	mR = mQ | 4
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mR)
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	er = *(*int64)(unsafe.Add(a, uint32(fX)+56))
	if er == 0 {
		goto bB
	}
	cv = er
bC:
	*(*int64)(unsafe.Add(a, uint32(l3))) = cv
	if cv <= 0 {
		goto i
	}
	m0 = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(m0)
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(f0)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = f0
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	m2 = m1&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(m2)
	goto g
bw:
	if cI == 0 {
		goto an
	}
	goto ai
by:
	if cJ != 0 {
		goto bz
	}
	goto an
bD:
	f1 = bj
	goto ad
bB:
	bj = fX + 56
	mS = *(*int32)(unsafe.Add(a, uint32(l0)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if mU < 2 {
		goto ao
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if fY == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	mV = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, aM, bj)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto b
	}
	fZ = mV
bE:
	if fZ != 0 {
		goto bD
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(bj)))
	cv = k7
	goto bC
ao:
	mX = *(*int32)(unsafe.Add(a, uint32(aM)+64))
	m.StepsLeft = b - 1
	mY = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, aM, c+120)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto b
	}
	ut = *(*float64)(unsafe.Add(a, uint32(c)+120))
	ek = base.F64_mul(ut, float64(8.64e+07))
	if base.F64_lt(ek, float64(-9.223372036854775e+18)) != 0 {
		cu = int64(-9223372036854775807 - 1)
		goto ap
	}
	if base.F64_gt(ek, float64(9.223372036854775e+18)) != 0 {
		cu = 9223372036854775807
		goto ap
	}
	cu = base.I64_trunc_sat_f64_s(ek)
ap:
	*(*int64)(unsafe.Add(a, uint32(bj))) = cu
	fZ = mY
	goto bE
aW:
	aN = l3 + 8
	aO = c + 128
	aq = 1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = l2 + aq<<2
	ar = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+16)))
	f5 = 514
	if f4&f5 != f5 {
		goto aq
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	if m6 != 1 {
		goto aq
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aP = ar
	e = m7
ar:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+16)))
	if cK&2 != 0 {
		goto bG
	}
	if cK&17 != 0 {
		goto J
	}
bH:
	m.StepsLeft = b - 1
	nc = Fn16357(m, aP, 1)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto b
	}
J:
	f = 1
	if e == 0 {
		d = f
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[131]))))
	switch ne - 43 {
	case 0, 2, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto bI
	default:
		d = f
		goto a
	case 54:
		goto bJ
	case 56:
		goto bK
	case 58:
		goto bL
	case 59:
		goto bM
	case 63:
		goto bN
	case 65:
		goto bO
	case 72:
		goto bP
	case 74:
		goto bQ
	case 76:
		goto bR
	}
bS:
	goto aX
aq:
	if f4&1 != 0 {
		aP = ar
		e = 0
		goto ar
	}
	m.StepsLeft = b - 1
	m8 = Fn16251(m, ar, 1)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto b
	}
	na = *(*int32)(unsafe.Add(a, uint32(f3)))
	aP = na
	e = m8
	goto ar
bG:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+18)))
	if nb == 1 {
		goto J
	}
	if cK&17 == 0 {
		goto bH
	}
	goto J
c:
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if t2&2 != 0 {
		d = f
		goto a
	}
	kQ = aq + 1
	if kQ != l1 {
		aq = kQ
		goto bF
	}
	goto bS
as:
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if tH == 0 {
		goto bT
	}
	ea = e + 7
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if tK != 0 {
		aD = ea
		goto K
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(e9) {
		goto bU
	}
	fa = base.I64_div_u_s(e9+43200000, int64(86400000))
	kC = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(fa), float64(32044.75)), float64(36524.25)))
	tM = base.I32_div_s(kC+48, int32(-4))
	kD = base.I32_wrap_i64(fa) + kC + tM + 1498
	kE = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(kD), float64(-122.1)), float64(365.25)))
	tN = base.I32_div_u_s(kE&32767*36525, int32(100))
	kF = kD - tN
	eb = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(kF), float64(30.6001)))
	if eb < 14 {
		goto bV
	}
	kG = -13
bW:
	kH = kG + eb
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = kH
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = kF - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(eb), float64(30.6001)))
	if 2 < kH {
		goto bX
	}
	kI = -4715
bY:
	kJ = kI + kE
	kK = ea
	kL = 8
bZ:
	tO = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(tO)
	*(*int32)(unsafe.Add(a, uint32(l3+kL))) = kJ
	aD = kK
K:
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = 4633640925873330717
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 253403070487
	tP = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(tP)
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ec
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	tR = tQ & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(tR)
	cg = ec
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cg+aD))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[141]))))
	if ed == kM {
		goto b1
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[131]))))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+uint32(_consts[131]))))
	if tS == tT {
		goto at
	}
	ch = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ch+aD))))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[142]))))
	if ee == kN {
		goto b3
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[131]))))
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+uint32(_consts[131]))))
	if tU == tV {
		goto au
	}
	ci = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ci+aD))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[143]))))
	if ef == kO {
		goto b5
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[131]))))
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[131]))))
	if tW != tX {
		d = f
		goto a
	}
b6:
	ci = ci + 1
	goto b4
f:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(tF)+uint32(_consts[131]))))
	if tG != p {
		d = f
		goto a
	}
	goto as
b7:
	if cO&223 != 78 {
		goto b8
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if d5 == 0 {
		p = B
		q = 8947496
		goto f
	}
	if d5&223 != 68 {
		goto b9
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if d6 == 0 {
		p = B
		q = 8947497
		goto f
	}
	if d6 != 32 {
		goto ca
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d7 == 0 {
		p = B
		q = 8947498
		goto f
	}
	if d7&223 != 79 {
		goto cb
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if d8 == 0 {
		p = B
		q = 8947499
		goto f
	}
	if d8&223 != 70 {
		goto cc
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if d9 == 0 {
		p = B
		q = 8947500
		goto f
	}
	if d9 == 32 {
		goto as
	}
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[131]))))
	p = tE
	q = 8947500
	goto f
h:
	if v == 0 {
		goto c
	}
	d = f
	goto a
av:
	b9 = 0
	kg = k
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = kg & 255
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[144]))))
	if d1 == kh {
		goto ce
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[131]))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(kh)+uint32(_consts[131]))))
	if tw != tx {
		d = f
		goto a
	}
cf:
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(b9+gG))))
	b9 = b9 + 1
	kg = ty
	goto cd
m:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = d0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(d0)
	goto c
aw:
	jQ = e + 8
	m.StepsLeft = b - 1
	sl = Fn16461(m, jQ, c+168)
	a = m.M
	b = m.StepsLeft
	if sl <= 0 {
		d = f
		goto a
	}
	cp = *(*float64)(unsafe.Add(a, uint32(c)+168))
	if base.F64_le(base.F64_abs(cp), float64(6)) == 0 {
		d = f
		goto a
	}
	dW = base.I32_trunc_sat_f64_s(cp)
	if base.B2i32(base.I64_reinterpret_f64(cp) != base.I64_reinterpret_f64(base.F64_convert_i32_s(dW)))&base.F64_ne(cp, float64(0)) != 0 {
		d = f
		goto a
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if sm != 0 {
		goto ax
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if sn == 0 {
		goto cg
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(eU) {
		goto ch
	}
	eV = base.I64_div_u_s(eU+43200000, int64(86400000))
	jR = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(eV), float64(32044.75)), float64(36524.25)))
	sp = base.I32_div_s(jR+48, int32(-4))
	jS = base.I32_wrap_i64(eV) + jR + sp + 1498
	jT = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(jS), float64(-122.1)), float64(365.25)))
	sq = base.I32_div_u_s(jT&32767*36525, int32(100))
	jU = jS - sq
	dX = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(jU), float64(30.6001)))
	if dX < 14 {
		goto ci
	}
	jV = -13
cj:
	jW = jV + dX
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = jW
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = jU - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(dX), float64(30.6001)))
	if 2 < jW {
		goto ck
	}
	jX = -4715
cl:
	jY = jX + jT
	jZ = 8
cm:
	sr = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(sr)
	*(*int32)(unsafe.Add(a, uint32(l3+jZ))) = jY
ax:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if ss == 0 {
		goto cn
	}
co:
	j2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(j2)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = j2
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if sy != 0 {
		goto n
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if sz == 0 {
		goto cp
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(j3-10000) < 4294952583 {
		goto cq
	}
	sC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	sD = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	J = sC
	b7 = j3
	b8 = sD
L:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if j4&1 == 0 {
		goto cr
	}
cq:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l3))) = af
	sE = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(sE)
cs:
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	lm = base.I64_div_s(eY+129600000, int64(86400000))
	a6 = base.I64_rem_s(lm, int64(7))
	kc = dW >> 31
	cy = base.I64_extend_i32_u(dW ^ kc - kc)
	if a6 == cy {
		goto m
	}
	if cy < a6 {
		goto ct
	}
	eZ = a6
cu:
	e0 = (cy-eZ)*86400000 + eY
	*(*int64)(unsafe.Add(a, uint32(l3))) = e0
	kd = 45
	m.StepsLeft = b - 1
	ke = Fn18577(m, jQ, kd)
	a = m.M
	b = m.StepsLeft
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(ke))))
	if sP == kd {
		goto cv
	}
	kf = 0
cw:
	if kf == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = e0 - 604800000
	goto m
e:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(sj)+uint32(_consts[131]))))
	if sk != l {
		d = f
		goto a
	}
	goto aw
cx:
	if cV&223 != 69 {
		goto cy
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dQ == 0 {
		l = w
		n = 8945427
		goto e
	}
	if dQ&223 != 69 {
		goto cz
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if dR == 0 {
		l = w
		n = 8945428
		goto e
	}
	if dR&223 != 75 {
		goto cA
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dS == 0 {
		l = w
		n = 8945429
		goto e
	}
	if dS&223 != 68 {
		goto cB
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if dT == 0 {
		l = w
		n = 8945430
		goto e
	}
	if dT&223 != 65 {
		goto cC
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if dU == 0 {
		l = w
		n = 8945431
		goto e
	}
	if dU&223 != 89 {
		goto cD
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if dV == 0 {
		l = w
		n = 8945432
		goto e
	}
	if dV == 32 {
		goto aw
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[131]))))
	l = si
	n = 8945432
	goto e
ay:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if rT == 0 {
		goto cE
	}
	dK = e + 9
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if rW != 0 {
		aC = dK
		goto M
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(eR) {
		goto cF
	}
	eS = base.I64_div_u_s(eR+43200000, int64(86400000))
	jD = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(eS), float64(32044.75)), float64(36524.25)))
	rY = base.I32_div_s(jD+48, int32(-4))
	jE = base.I32_wrap_i64(eS) + jD + rY + 1498
	jF = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(jE), float64(-122.1)), float64(365.25)))
	rZ = base.I32_div_u_s(jF&32767*36525, int32(100))
	jG = jE - rZ
	dL = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(jG), float64(30.6001)))
	if dL < 14 {
		goto cG
	}
	jH = -13
cH:
	jI = jH + dL
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = jI
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = jG - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(dL), float64(30.6001)))
	if 2 < jI {
		goto cI
	}
	jJ = -4715
cJ:
	jK = jJ + jF
	jL = dK
	jM = 8
cK:
	r0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(r0)
	*(*int32)(unsafe.Add(a, uint32(l3+jM))) = jK
	aC = jL
M:
	r1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(r1)
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = eT
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = eT
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = dM
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	r3 = r2 & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(r3)
	b3 = dM
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b3+aC))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[141]))))
	if dN == jN {
		goto cM
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[131]))))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+uint32(_consts[131]))))
	if r4 == r5 {
		goto az
	}
	b4 = 0
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b4+aC))))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[142]))))
	if dO == jO {
		goto cO
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[131]))))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+uint32(_consts[131]))))
	if r6 == r7 {
		goto aA
	}
	b5 = 0
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b5+aC))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[143]))))
	if dP == jP {
		goto cQ
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[131]))))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+uint32(_consts[131]))))
	if r8 != r9 {
		d = f
		goto a
	}
cR:
	b5 = b5 + 1
	goto cP
d:
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(rJ)+uint32(_consts[131]))))
	if rK == i {
		goto ay
	}
	jy = e + 1
	b1 = 0
	jz = k
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = jz & 255
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[139]))))
	if dI == jA {
		goto cT
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[131]))))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[131]))))
	if rL == rM {
		goto aB
	}
	b2 = 0
	jB = k
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = jB & 255
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[140]))))
	if dJ == jC {
		goto cV
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[131]))))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+uint32(_consts[131]))))
	if rN != rO {
		d = f
		goto a
	}
cW:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(b2+jy))))
	b2 = b2 + 1
	jB = rP
	goto cU
cX:
	if cW&223 != 84 {
		goto cY
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dB == 0 {
		i = t
		j = 8947383
		goto d
	}
	if dB&223 != 65 {
		goto cZ
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if dC == 0 {
		i = t
		j = 8947384
		goto d
	}
	if dC&223 != 82 {
		goto c0
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dD == 0 {
		i = t
		j = 8947385
		goto d
	}
	if dD&223 != 84 {
		goto c1
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if dE == 0 {
		i = t
		j = 8947386
		goto d
	}
	if dE != 32 {
		goto c2
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if dF == 0 {
		i = t
		j = 8947387
		goto d
	}
	if dF&223 != 79 {
		goto c3
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if dG == 0 {
		i = t
		j = 8947388
		goto d
	}
	if dG&223 != 70 {
		goto c4
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dH == 0 {
		i = t
		j = 8947389
		goto d
	}
	if dH == 32 {
		goto ay
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[131]))))
	i = rI
	j = 8947389
	goto d
bI:
	gM = 1
	aQ = e + gM
	oi = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(oi)+20))
	u = gM
	cw = 2
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = e + u
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if base.B2i32(bw == 0)|base.B2i32(bw == 58) != 0 {
		goto o
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[138]))))
	if oj&1 != 0 {
		goto o
	}
	if bw != 45 {
		goto N
	}
	switch u - 5 {
	case 0:
		goto c6
	case 1:
		goto c7
	default:
	}
N:
	u = u + 1
	cw = cw + 1
	goto c5
c8:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cW != 0 {
		goto cX
	}
	i = t
	j = 8947382
	goto d
c9:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cV != 0 {
		goto cx
	}
	l = w
	n = 8945426
	goto e
bQ:
	gG = e + 1
	bv = 0
	gH = k
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = gH & 255
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[145]))))
	if cU == gI {
		goto db
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[131]))))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+uint32(_consts[131]))))
	if od != oe {
		goto av
	}
dc:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(bv+gG))))
	bv = bv + 1
	gH = of
	goto da
bO:
	bu = 0
	gB = k
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = gB & 255
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[146]))))
	if cT == gC {
		goto de
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[131]))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[131]))))
	if oa != ob {
		d = f
		goto a
	}
df:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(bu+(e+1)))))
	bu = bu + 1
	gB = oc
	goto dd
bN:
	bt = 0
	gy = k
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = gy & 255
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[147]))))
	if cS == gz {
		goto dh
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[131]))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[131]))))
	if n1 != n2 {
		d = f
		goto a
	}
di:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(bt+(e+1)))))
	bt = bt + 1
	gy = n3
	goto dg
bM:
	bp = 0
	gm = k
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = gm & 255
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[148]))))
	if cP == gn {
		goto dk
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[131]))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[131]))))
	if nW != nX {
		d = f
		goto a
	}
dl:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(bp+(e+1)))))
	bp = bp + 1
	gm = nY
	goto dj
dm:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cO != 0 {
		goto b7
	}
	p = B
	q = 8947495
	goto f
bK:
	bl = 0
	gb = k
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = gb & 255
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[149]))))
	if cM == gc {
		goto do
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[131]))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[131]))))
	if nC != nD {
		d = f
		goto a
	}
dp:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(bl+(e+1)))))
	bl = bl + 1
	gb = nE
	goto dn
bJ:
	bk = 0
	f6 = k
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = f6 & 255
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[150]))))
	if cL == f7 {
		goto dr
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[131]))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[131]))))
	if ni != nj {
		d = f
		goto a
	}
ds:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(bk+(e+1)))))
	bk = bk + 1
	f6 = nk
	goto dq
bL:
	B = 0
	if k != 0 {
		goto dm
	}
	p = B
	q = 8947494
	goto f
bR:
	w = 0
	if k != 0 {
		goto c9
	}
	l = w
	n = 8945425
	goto e
bP:
	t = 0
	if k != 0 {
		goto c8
	}
	i = t
	j = 8947381
	goto d
dr:
	if cL != 0 {
		goto ds
	}
	if 1 < uint32(aq) {
		d = f
		goto a
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if f8&1 == 0 {
		goto aC
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nf != 0 {
		goto aC
	}
	el = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	f9 = 0
	if base.B2i32(base.F64_ge(el, float64(-2.1086676e+11)) == f9)|base.B2i32(base.F64_le(el, float64(2.53402300799e+11)) == f9) != 0 {
		goto c
	}
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(ga)
	ng = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(ng)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ga
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(el, float64(1000)), float64(2.1086676e+14)), float64(0.5)))
aC:
	nh = f8 & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nh)
	goto c
do:
	if cM != 0 {
		goto dp
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nl != 0 {
		goto p
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if nm == 0 {
		goto dt
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(gd-10000) < 4294952583 {
		goto du
	}
	np = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	nq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	C = np
	bn = gd
	bo = nq
O:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if ge&1 == 0 {
		goto dv
	}
du:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l3))) = S
	nr = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nr)
dw:
	goto m
p:
	goto dw
dv:
	ns = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(ns)
	nt = base.B2i32(C < 3)
	if C < 3 {
		goto dx
	}
	gf = C
dy:
	gg = 306001
	nu = base.I32_div_s(gf*gg+gg, int32(10000))
	gh = bn - nt
	gi = 100
	nv = base.I32_div_u_s(gh*36525+172251900, gi)
	gj = (gh + 4800) & 65535
	nw = base.I32_div_u_s(gj, gi)
	nx = base.I32_div_u_s(gj, int32(400))
	eu = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bo+nu+nv-nw+nx+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eu
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if ny == 0 {
		goto p
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	nA = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uu = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	ev = base.I64_extend_i32_s(nz*60000+nA*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uu, float64(1000)), float64(0.5))) + eu)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ev
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if gk == 0 {
		goto p
	}
	gl = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(gl)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gl
	nB = ge&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nB)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ev - base.I64_extend_i32_s(gk*60000)
	goto p
dt:
	bm = 1
	cN = 2000
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if nn == 0 {
		C = bm
		bn = cN
		bo = bm
		goto O
	}
	no = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if no != 24 {
		C = bm
		bn = cN
		bo = 1
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	C = bm
	bn = cN
	bo = 2
	goto O
dx:
	gf = C + 12
	goto dy
dk:
	if cP != 0 {
		goto dl
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nF != 0 {
		goto q
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if nG == 0 {
		goto dz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(gp-10000) < 4294952583 {
		goto dA
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	D = nJ
	br = gp
	bs = nK
P:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if gq&1 == 0 {
		goto dB
	}
dA:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l3))) = T
	nL = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nL)
dC:
	cR = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = cR
	k8 = int64(*(*int8)(unsafe.Add(a, uint32(l3)+43)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(cR)
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = k9 - k8*371085174374400000>>32
	goto c
q:
	goto dC
dB:
	nM = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(nM)
	nN = base.B2i32(D < 3)
	if D < 3 {
		goto dD
	}
	gr = D
dE:
	gs = 306001
	nO = base.I32_div_s(gr*gs+gs, int32(10000))
	gt = br - nN
	gu = 100
	nP = base.I32_div_u_s(gt*36525+172251900, gu)
	gv = (gt + 4800) & 65535
	nQ = base.I32_div_u_s(gv, gu)
	nR = base.I32_div_u_s(gv, int32(400))
	ew = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bs+nO+nP-nQ+nR+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ew
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if nS == 0 {
		goto q
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	nU = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uv = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	ex = base.I64_extend_i32_s(nT*60000+nU*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uv, float64(1000)), float64(0.5))) + ew)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ex
	gw = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if gw == 0 {
		goto q
	}
	gx = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(gx)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gx
	nV = gq&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nV)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ex - base.I64_extend_i32_s(gw*60000)
	goto q
dz:
	bq = 1
	cQ = 2000
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if nH == 0 {
		D = bq
		br = cQ
		bs = bq
		goto P
	}
	nI = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if nI != 24 {
		D = bq
		br = cQ
		bs = 1
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	D = bq
	br = cQ
	bs = 2
	goto P
dD:
	gr = D + 12
	goto dE
dh:
	if cS != 0 {
		goto di
	}
	if 1 < uint32(aq) {
		d = f
		goto a
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nZ == 0 {
		d = f
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if gA&1 == 0 {
		d = f
		goto a
	}
	n0 = gA & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(n0)
	goto c
de:
	if cT != 0 {
		goto df
	}
	m.StepsLeft = b - 1
	n4 = Fn17239(m, l0)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto b
	}
	if n4 == 0 {
		d = f
		goto a
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if gD&16 != 0 {
		goto dF
	}
	m.StepsLeft = b - 1
	n6 = Fn17242(m, l3, l0)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto b
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	gE = n6
	gF = n8
dG:
	n9 = gF&231 | 16
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(n9)
	v = gE
	goto h
dF:
	gE = 0
	gF = gD
	goto dG
dH:
	if 1 < uint32(aq) {
		d = f
		goto a
	}
	uw = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	em = base.F64_add(base.F64_mul(uw, float64(1000)), float64(2.1086676e+14))
	gK = 0
	if base.B2i32(base.F64_ge(em, float64(0)) == gK)|base.B2i32(base.F64_lt(em, float64(4.642690608e+14)) == gK) != 0 {
		d = f
		goto a
	}
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(gL)
	og = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(og)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gL
	oh = gJ & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(oh)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(em, float64(0.5)))
	goto c
db:
	if cU != 0 {
		goto dc
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if gJ&1 != 0 {
		goto dH
	}
	goto av
o:
	m.StepsLeft = b - 1
	o = Fn16258(m, r, cw)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto b
	}
	if o == 0 {
		d = f
		goto a
	}
	if u != 0 {
		goto dI
	}
dJ:
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(o+u))) = uint8(ha)
	m.StepsLeft = b - 1
	oz = Fn16461(m, o, c+168)
	a = m.M
	b = m.StepsLeft
	if r == ha {
		goto aD
	}
	oA = *(*int32)(unsafe.Add(a, uint32(r)+364))
	if uint32(oA) <= uint32(o) {
		goto aE
	}
	oB = *(*int32)(unsafe.Add(a, uint32(r)+356))
	if uint32(oB) <= uint32(o) {
		goto dK
	}
	oD = *(*int32)(unsafe.Add(a, uint32(r)+360))
	if uint32(o) < uint32(oD) {
		goto aE
	}
	oE = *(*int32)(unsafe.Add(a, uint32(r)+344))
	*(*int32)(unsafe.Add(a, uint32(o))) = oE
	*(*int32)(unsafe.Add(a, uint32(r)+344)) = o
Q:
	if oz <= 0 {
		d = f
		goto a
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if oR != 45 {
		goto dL
	}
	switch k - 43 {
	case 0, 2:
		goto dM
	default:
		v = 1
		goto h
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 116
	or = m.G0
	aT = or - 16
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = c + 48
	bz = aQ
	au = 8636100
	av = 0
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = int32(*(*int8)(unsafe.Add(a, uint32(au)+1)))
	ot = int32(*(*int8)(unsafe.Add(a, uint32(au)+2)))
	ou = int32(*(*uint16)(unsafe.Add(a, uint32(ot<<1)+uint32(_consts[136]))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if g0 == 48 {
		goto dO
	}
	g1 = g0 - 49
	c0 = bz
	c1 = g1
	g2 = 0
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if uint32((g3-58)&255) < 246 {
		bA = av
		goto r
	}
	g4 = 1
	g5 = g2*10 + g3 - 48
	if c1&255 != 0 {
		c0 = c0 + g4
		c1 = c1 - g4
		g2 = g5
		goto dP
	}
	c2 = bz + g1&255 + 1
	aU = g5
dQ:
	if base.B2i32(aU < base.I32_extend8_s(os-48))|base.B2i32(ou < aU) != 0 {
		bA = av
		goto r
	}
	if gZ == 0 {
		goto dR
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if gZ != ow {
		bA = av
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	g8 = 4
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = g7 + g8
	ox = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = aU
	g9 = 1
	bz = c2 + g9
	au = au + g8
	av = av + g9
	goto dN
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 116
	ok = m.G0
	aR = ok - 16
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = c - -64
	bx = aQ
	as = 8636096
	at = 0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = int32(*(*int8)(unsafe.Add(a, uint32(as)+1)))
	om = int32(*(*int8)(unsafe.Add(a, uint32(as)+2)))
	on = int32(*(*uint16)(unsafe.Add(a, uint32(om<<1)+uint32(_consts[136]))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(as)+3)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if gP == 48 {
		goto dT
	}
	gQ = gP - 49
	cX = bx
	cY = gQ
	gR = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if uint32((gS-58)&255) < 246 {
		by = at
		goto s
	}
	gT = 1
	gU = gR*10 + gS - 48
	if cY&255 != 0 {
		cX = cX + gT
		cY = cY - gT
		gR = gU
		goto dU
	}
	cZ = bx + gQ&255 + 1
	aS = gU
dV:
	if base.B2i32(aS < base.I32_extend8_s(ol-48))|base.B2i32(on < aS) != 0 {
		by = at
		goto s
	}
	if gO == 0 {
		goto dW
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if gO != op {
		by = at
		goto s
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	gX = 4
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gW + gX
	oq = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = aS
	gY = 1
	bx = cZ + gY
	as = as + gX
	at = at + gY
	goto dS
dX:
	if by == 1 {
		goto o
	}
	goto N
s:
	goto dX
dT:
	cZ = bx
	aS = 0
	goto dV
dW:
	gV = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gV + 4
	oo = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = aS
	by = at + 1
	goto s
dY:
	if bA != 1 {
		goto N
	}
	goto o
r:
	goto dY
dO:
	c2 = bz
	aU = 0
	goto dQ
dR:
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = g6 + 4
	ov = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = aU
	bA = av + 1
	goto r
dI:
	base.MemoryCopy(m, o, e, u)
	goto dJ
aD:
	oH = *(*int32)(unsafe.Add(a, _consts[151]))
	if oH != 0 {
		goto dZ
	}
d0:
	oP = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	m.T0[oP].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto b
	}
	goto Q
aE:
	oF = *(*int32)(unsafe.Add(a, uint32(r)+536))
	if oF == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn16238(m, r, o)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto b
	}
	goto Q
dK:
	oC = *(*int32)(unsafe.Add(a, uint32(r)+352))
	*(*int32)(unsafe.Add(a, uint32(o))) = oC
	*(*int32)(unsafe.Add(a, uint32(r)+352)) = o
	goto Q
dZ:
	oI = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	oJ = m.T0[oI].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto b
	}
	oL = 13710252
	oM = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = oM - oJ
	oN = 13710288
	oO = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = oO - 1
	goto d0
aF:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(dl+a3))))
	if pM == 58 {
		goto d1
	}
	iy = dk + dl - 1
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 1
	a4 = iy + iz
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp)+uint32(_consts[138]))))
	if qq&iz != 0 {
		iy = a4
		goto d2
	}
	m.StepsLeft = b - 1
	qr = Fn18585(m, a4)
	a = m.M
	b = m.StepsLeft
	dp = qr & 1073741823
	if uint32(dp-11) < 4294967288 {
		v = 1
		goto h
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(a4+dp-1))))
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if qt != 0 {
		goto t
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if qu == 0 {
		goto d3
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(iA-10000) < 4294952583 {
		goto d4
	}
	qx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	qy = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	H = qx
	bT = iA
	bU = qy
R:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if iB&1 == 0 {
		goto d5
	}
d4:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3))) = Z
	qz = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qz)
d6:
	iJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(iJ)
	P = *(*float64)(unsafe.Add(a, uint32(c)+168))
	if base.F64_lt(P, float64(0)) != 0 {
		goto d7
	}
	k1 = float64(0.5)
d8:
	iK = dp - base.B2i32(qs&223 == 83)
	dr = 12253137
	bV = iJ
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = bV << 4
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+uint32(_consts[156]))))
	if iK != qK {
		goto S
	}
	bW = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = bW + a4
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bW+dr))))
	if iM == 0 {
		goto eb
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+uint32(_consts[131]))))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(qL)+uint32(_consts[131]))))
	if iN != iO {
		iQ = iN
		iR = iO
		goto aG
	}
	iP = bW + 1
	if iK != iP {
		bW = iP
		goto ea
	}
ec:
	k3 = *(*float32)(unsafe.Add(a, uint32(ds)+uint32(_consts[157])))
	iS = 0
	if base.B2i32(base.F64_gt(P, base.F64_promote_f32(base.F32_neg(k3))) == iS)|base.B2i32(base.F64_lt(P, base.F64_promote_f32(k3)) == iS) != 0 {
		goto S
	}
	switch bV - 4 {
	case 0:
		goto ed
	case 1:
		goto ee
	default:
		k2 = P
	}
ef:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if rk != 0 {
		goto u
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if rl == 0 {
		goto eg
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(jm-10000) < 4294952583 {
		goto eh
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	rp = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	I = ro
	bZ = jm
	b0 = rp
T:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if jn&1 == 0 {
		goto ei
	}
eh:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3))) = ac
	rq = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rq)
ej:
	lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	uG = *(*float32)(unsafe.Add(a, uint32(ds)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = lj + base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_mul(k2, float64(1000)), base.F64_promote_f32(uG)), k1))
	jx = 0
ek:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = dA
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(dA)
	if jx == dA {
		goto c
	}
	d = f
	goto a
dL:
	dk = e
	dl = u
	a3 = e
	goto aF
dM:
	if u == 5 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 116
	oZ = m.G0
	aX = oZ - 16
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = c + 32
	bD = aQ
	ay = 8756785
	az = 0
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = int32(*(*int8)(unsafe.Add(a, uint32(ay)+1)))
	o1 = int32(*(*int8)(unsafe.Add(a, uint32(ay)+2)))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1<<1)+uint32(_consts[136]))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if ho == 48 {
		goto en
	}
	hp = ho - 49
	c6 = bD
	c7 = hp
	hq = 0
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if uint32((hr-58)&255) < 246 {
		bE = az
		goto v
	}
	hs = 1
	ht = hq*10 + hr - 48
	if c7&255 != 0 {
		c6 = c6 + hs
		c7 = c7 - hs
		hq = ht
		goto eo
	}
	c8 = bD + hp&255 + 1
	aY = ht
ep:
	if base.B2i32(aY < base.I32_extend8_s(o0-48))|base.B2i32(o2 < aY) != 0 {
		bE = az
		goto v
	}
	if hn == 0 {
		goto eq
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if hn != o4 {
		bE = az
		goto v
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hw = 4
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = hv + hw
	o5 = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = aY
	hx = 1
	bD = c8 + hx
	ay = ay + hw
	az = az + hx
	goto em
aH:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 11 < c9 {
		d = f
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 30 < da {
		d = f
		goto a
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if o6 != 0 {
		goto aI
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if o7 == 0 {
		goto er
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(ey) {
		goto es
	}
	ez = base.I64_div_u_s(ey+43200000, int64(86400000))
	hy = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ez), float64(32044.75)), float64(36524.25)))
	o9 = base.I32_div_s(hy+48, int32(-4))
	hz = base.I32_wrap_i64(ez) + hy + o9 + 1498
	hA = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(hz), float64(-122.1)), float64(365.25)))
	pa = base.I32_div_u_s(hA&32767*36525, int32(100))
	hB = hz - pa
	db = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(hB), float64(30.6001)))
	if db < 14 {
		goto et
	}
	hC = -13
eu:
	hD = hC + db
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = hB - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(db), float64(30.6001)))
	if 2 < hD {
		goto ev
	}
	hE = -4715
ew:
	hF = hE + hA
	hG = 8
ex:
	pb = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(pb)
	*(*int32)(unsafe.Add(a, uint32(l3+hG))) = hF
aI:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if pc == 0 {
		goto ey
	}
ez:
	pi = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(pi)
	hJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if k == 45 {
		goto eA
	}
	hN = da
	hO = hK + hL
	aZ = hJ + c9
eB:
	if 0 < aZ {
		goto eC
	}
	hP = 12
	pk = base.I32_div_u_s(hP-aZ, hP)
	dd = 0 - pk
eD:
	bG = dd + hO
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bG
	de = dd*-12 + aZ
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = de
	hQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if int32(1)<<(uint(de)%32)&5546 != 0 {
		a0 = 31
		goto U
	}
	if de != 2 {
		a0 = 30
		goto U
	}
	if bG&3 == 0 {
		goto eE
	}
eF:
	a0 = 28
U:
	if a0 < hQ {
		goto eG
	}
	hR = 0
eH:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(hR)
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if pn != 0 {
		goto w
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if po == 0 {
		goto eI
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(hS-10000) < 4294952583 {
		goto eJ
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	E = pr
	bI = hS
	bJ = ps
V:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if hT&1 == 0 {
		goto eK
	}
eJ:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l3))) = V
	pt = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pt)
eL:
	h1 = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(h1)
	lc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = lc + base.I64_extend_i32_s(hN)*86400000
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+11)))
	if h2 == h1 {
		v = 0
		goto h
	}
	dg = 1
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[138]))))
	if pE&dg == 0 {
		v = dg
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 104
	h3 = bF + 12
	pF = m.G0
	a1 = pF - 16
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = c
	bK = h3
	aA = 8707586
	aB = 0
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = int32(*(*int8)(unsafe.Add(a, uint32(aA)+1)))
	pH = int32(*(*int8)(unsafe.Add(a, uint32(aA)+2)))
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(pH<<1)+uint32(_consts[136]))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+3)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if h5 == 48 {
		goto eN
	}
	h6 = h5 - 49
	dh = bK
	di = h6
	h7 = 0
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if uint32((h8-58)&255) < 246 {
		bL = aB
		goto x
	}
	h9 = 1
	ia = h7*10 + h8 - 48
	if di&255 != 0 {
		dh = dh + h9
		di = di - h9
		h7 = ia
		goto eO
	}
	dj = bK + h6&255 + 1
	a2 = ia
eP:
	if base.B2i32(a2 < base.I32_extend8_s(pG-48))|base.B2i32(pI < a2) != 0 {
		bL = aB
		goto x
	}
	if h4 == 0 {
		goto eQ
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if h4 != pK {
		bL = aB
		goto x
	}
	ic = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	id = 4
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ic + id
	pL = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = a2
	ie = 1
	bK = dj + ie
	aA = aA + id
	aB = aB + ie
	goto eM
el:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 116
	hb = 16
	oS = m.G0
	aV = oS - hb
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = c + hb
	bB = aQ
	aw = 8756797
	ax = 0
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	oU = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(oU<<1)+uint32(_consts[136]))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+3)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if hd == 48 {
		goto eS
	}
	he = hd - 49
	c3 = bB
	c4 = he
	hf = 0
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if uint32((hg-58)&255) < 246 {
		bC = ax
		goto y
	}
	hh = 1
	hi = hf*10 + hg - 48
	if c4&255 != 0 {
		c3 = c3 + hh
		c4 = c4 - hh
		hf = hi
		goto eT
	}
	c5 = bB + he&255 + 1
	aW = hi
eU:
	if base.B2i32(aW < base.I32_extend8_s(oT-48))|base.B2i32(oV < aW) != 0 {
		bC = ax
		goto y
	}
	if hc == 0 {
		goto eV
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if hc != oX {
		bC = ax
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	hl = 4
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = hk + hl
	oY = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = aW
	hm = 1
	bB = c5 + hm
	aw = aw + hl
	ax = ax + hm
	goto eR
eW:
	if bC == 3 {
		bF = e
		goto aH
	}
	d = f
	goto a
y:
	goto eW
eS:
	c5 = bB
	aW = 0
	goto eU
eV:
	hj = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = hj + 4
	oW = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = aW
	bC = ax + 1
	goto y
eX:
	if bE == 3 {
		bF = aQ
		goto aH
	}
	d = f
	goto a
v:
	goto eX
en:
	c8 = bD
	aY = 0
	goto ep
eq:
	hu = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = hu + 4
	o3 = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = aY
	bE = az + 1
	goto v
er:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	hF = 1
	hG = 16
	goto ex
es:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l3))) = U
	o8 = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(o8)
	goto aI
et:
	hC = -1
	goto eu
ev:
	hE = -4716
	goto ew
ey:
	m.StepsLeft = b - 1
	Fn17228(m, l3)
	a = m.M
	b = m.StepsLeft
	pd = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(pd)
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	pf = pe & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pf)
	la = *(*int64)(unsafe.Add(a, uint32(l3)))
	lb = base.I64_rem_s(la+43200000, int64(86400000))
	dc = base.I32_wrap_i64(lb)
	pg = base.I32_div_s(dc, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = pg
	hH = 60000
	hI = base.I32_div_s(dc, hH)
	ph = base.I32_rem_s(base.I32_extend16_s(hI), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ph
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(dc-hI*hH), float64(1000))
	goto ez
eA:
	hM = 0 - da
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = hM
	hN = hM
	hO = hK - hL
	aZ = hJ - c9
	goto eB
eC:
	pj = base.I32_div_u_s(aZ-1, int32(12))
	dd = pj
	goto eD
eE:
	pl = base.I32_rem_s(bG, int32(400))
	pm = base.I32_rem_s(bG, int32(100))
	if base.B2i32(pl == 0)|pm != 0 {
		a0 = 29
		goto U
	}
	goto eF
eG:
	hR = hQ - a0
	goto eH
w:
	goto eL
eK:
	pu = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(pu)
	pv = base.B2i32(E < 3)
	if E < 3 {
		goto eY
	}
	hU = E
eZ:
	hV = 306001
	pw = base.I32_div_s(hU*hV+hV, int32(10000))
	hW = bI - pv
	hX = 100
	px = base.I32_div_u_s(hW*36525+172251900, hX)
	hY = (hW + 4800) & 65535
	py = base.I32_div_u_s(hY, hX)
	pz = base.I32_div_u_s(hY, int32(400))
	eA = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bJ+pw+px-py+pz+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eA
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if pA == 0 {
		goto w
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	pC = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ux = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eB = base.I64_extend_i32_s(pB*60000+pC*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(ux, float64(1000)), float64(0.5))) + eA)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eB
	hZ = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if hZ == 0 {
		goto w
	}
	h0 = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(h0)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = h0
	pD = hT&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pD)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eB - base.I64_extend_i32_s(hZ*60000)
	goto w
eI:
	bH = 1
	df = 2000
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if pp == 0 {
		E = bH
		bI = df
		bJ = bH
		goto V
	}
	pq = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if pq != 24 {
		E = bH
		bI = df
		bJ = 1
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	E = bH
	bI = df
	bJ = 2
	goto V
eY:
	hU = E + 12
	goto eZ
e0:
	if bL != 2 {
		v = dg
		goto h
	}
	dk = bF
	dl = 2
	a3 = h3
	goto aF
x:
	goto e0
eN:
	dj = bK
	a2 = 0
	goto eP
eQ:
	ib = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ib + 4
	pJ = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = a2
	bL = aB + 1
	goto x
d1:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = W
	g = c + 120
	m.StepsLeft = b - 1
	pO = Fn17241(m, a3+base.B2i32(uint32((pN-58)&255) < 246), g, 0)
	a = m.M
	b = m.StepsLeft
	if pO != 0 {
		v = 1
		goto h
	}
	pP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if pQ != 0 {
		goto z
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if pR == 0 {
		goto e1
	}
	ig = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ig-10000) < 4294952583 {
		goto e2
	}
	pU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = pU
	bN = ig
	bO = pV
W:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if ih&1 == 0 {
		goto e3
	}
e2:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(g))) = X
	pW = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(pW)
e4:
	ld = *(*int64)(unsafe.Add(a, uint32(c)+120))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if p7 != 0 {
		goto A
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if p8 == 0 {
		goto e5
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(ip-10000) < 4294952583 {
		goto e6
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	qc = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	G = qb
	bQ = ip
	bR = qc
X:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if iq&1 == 0 {
		goto e7
	}
e6:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3))) = Y
	qd = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qd)
e8:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = do
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(do)
	le = *(*int64)(unsafe.Add(a, uint32(l3)))
	eG = 86400000
	eH = base.I64_rem_s(ld-43200000, eG)
	if pP == 24 {
		goto e9
	}
	cx = eH
fa:
	if k == 45 {
		goto fb
	}
	eI = cx
fc:
	*(*int64)(unsafe.Add(a, uint32(l3))) = le + eI
	if dk != a3 {
		v = do
		goto h
	}
	qo = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(qo)
	goto c
z:
	goto e4
e3:
	pX = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(pX)
	pY = base.B2i32(F < 3)
	if F < 3 {
		goto fd
	}
	ii = F
fe:
	ij = 306001
	pZ = base.I32_div_s(ii*ij+ij, int32(10000))
	ik = bN - pY
	il = 100
	p0 = base.I32_div_u_s(ik*36525+172251900, il)
	im = (ik + 4800) & 65535
	p1 = base.I32_div_u_s(im, il)
	p2 = base.I32_div_u_s(im, int32(400))
	eC = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bO+pZ+p0-p1+p2+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eC
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if p3 == 0 {
		goto z
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	p5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	uy = *(*float64)(unsafe.Add(a, uint32(g)+32))
	eD = base.I64_extend_i32_s(p4*60000+p5*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uy, float64(1000)), float64(0.5))) + eC)
	*(*int64)(unsafe.Add(a, uint32(g))) = eD
	in = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if in == 0 {
		goto z
	}
	io = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+41)) = uint16(io)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = io
	p6 = ih&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(p6)
	*(*int64)(unsafe.Add(a, uint32(g))) = eD - base.I64_extend_i32_s(in*60000)
	goto z
e1:
	bM = 1
	dm = 2000
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if pS == 0 {
		F = bM
		bN = dm
		bO = bM
		goto W
	}
	pT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if pT != 24 {
		F = bM
		bN = dm
		bO = 1
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	F = bM
	bN = dm
	bO = 2
	goto W
fd:
	ii = F + 12
	goto fe
A:
	goto e8
e7:
	qe = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(qe)
	qf = base.B2i32(G < 3)
	if G < 3 {
		goto ff
	}
	ir = G
fg:
	is = 306001
	qg = base.I32_div_s(ir*is+is, int32(10000))
	it = bQ - qf
	iu = 100
	qh = base.I32_div_u_s(it*36525+172251900, iu)
	iv = (it + 4800) & 65535
	qi = base.I32_div_u_s(iv, iu)
	qj = base.I32_div_u_s(iv, int32(400))
	eE = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bR+qg+qh-qi+qj+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eE
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qk == 0 {
		goto A
	}
	ql = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	qm = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uz = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eF = base.I64_extend_i32_s(ql*60000+qm*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uz, float64(1000)), float64(0.5))) + eE)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eF
	iw = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if iw == 0 {
		goto A
	}
	ix = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(ix)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ix
	qn = iq&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qn)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eF - base.I64_extend_i32_s(iw*60000)
	goto A
e5:
	bP = 1
	dn = 2000
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if p9 == 0 {
		G = bP
		bQ = dn
		bR = bP
		goto X
	}
	qa = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if qa != 24 {
		G = bP
		bQ = dn
		bR = 1
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	G = bP
	bQ = dn
	bR = 2
	goto X
ff:
	ir = G + 12
	goto fg
e9:
	cx = eH + eG
	goto fa
fb:
	eI = 0 - cx
	goto fc
t:
	goto d6
d5:
	qA = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(qA)
	qB = base.B2i32(H < 3)
	if H < 3 {
		goto fh
	}
	iC = H
fi:
	iD = 306001
	qC = base.I32_div_s(iC*iD+iD, int32(10000))
	iE = bT - qB
	iF = 100
	qD = base.I32_div_u_s(iE*36525+172251900, iF)
	iG = (iE + 4800) & 65535
	qE = base.I32_div_u_s(iG, iF)
	qF = base.I32_div_u_s(iG, int32(400))
	eJ = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bU+qC+qD-qE+qF+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eJ
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qG == 0 {
		goto t
	}
	qH = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	qI = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uA = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eK = base.I64_extend_i32_s(qH*60000+qI*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uA, float64(1000)), float64(0.5))) + eJ)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eK
	iH = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if iH == 0 {
		goto t
	}
	iI = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(iI)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = iI
	qJ = iB&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qJ)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eK - base.I64_extend_i32_s(iH*60000)
	goto t
d3:
	bS = 1
	dq = 2000
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qv == 0 {
		H = bS
		bT = dq
		bU = bS
		goto R
	}
	qw = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if qw != 24 {
		H = bS
		bT = dq
		bU = 1
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	H = bS
	bT = dq
	bU = 2
	goto R
fh:
	iC = H + 12
	goto fi
d7:
	k1 = float64(-0.5)
	goto d8
S:
	jv = 1
	jw = bV + jv
	if jw != 6 {
		dr = dr + 16
		bV = jw
		goto d9
	}
	jx = jv
	goto ek
aG:
	if iQ != iR&255 {
		goto S
	}
	goto ec
eb:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(qM)+uint32(_consts[131]))))
	iQ = 0
	iR = qN
	goto aG
aJ:
	jj = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	jk = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if int32(1)<<(uint(jk)%32)&5546 != 0 {
		a5 = 31
		goto Y
	}
	if jk != 2 {
		a5 = 30
		goto Y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dy&3 == 0 {
		goto fj
	}
fk:
	a5 = 28
Y:
	if a5 < jj {
		goto fl
	}
	jl = 0
fm:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(jl)
	rj = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(rj)
	k2 = base.F64_sub(P, base.F64_convert_i32_s(ji))
	goto ef
ee:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if q4 != 0 {
		goto aK
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if q5 == 0 {
		goto fn
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(eN) {
		goto fo
	}
	eO = base.I64_div_u_s(eN+43200000, int64(86400000))
	i6 = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(eO), float64(32044.75)), float64(36524.25)))
	q7 = base.I32_div_s(i6+48, int32(-4))
	i7 = base.I32_wrap_i64(eO) + i6 + q7 + 1498
	i8 = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(i7), float64(-122.1)), float64(365.25)))
	q8 = base.I32_div_u_s(i8&32767*36525, int32(100))
	i9 = i7 - q8
	dw = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(i9), float64(30.6001)))
	if dw < 14 {
		goto fp
	}
	ja = -13
fq:
	jb = ja + dw
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = jb
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = i9 - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(dw), float64(30.6001)))
	if 2 < jb {
		goto fr
	}
	jc = -4715
fs:
	jd = jc + i8
	je = 8
ft:
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(q9)
	*(*int32)(unsafe.Add(a, uint32(l3+je))) = jd
aK:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if ra == 0 {
		goto fu
	}
fv:
	jh = base.I32_trunc_sat_f64_s(P)
	rg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = jh + rg
	ji = jh
	goto aJ
ed:
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if qO != 0 {
		goto aL
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if qP == 0 {
		goto fw
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(eL) {
		goto fx
	}
	eM = base.I64_div_u_s(eL+43200000, int64(86400000))
	iT = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(eM), float64(32044.75)), float64(36524.25)))
	qR = base.I32_div_s(iT+48, int32(-4))
	iU = base.I32_wrap_i64(eM) + iT + qR + 1498
	iV = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(iU), float64(-122.1)), float64(365.25)))
	qS = base.I32_div_u_s(iV&32767*36525, int32(100))
	iW = iU - qS
	dt = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(iW), float64(30.6001)))
	if dt < 14 {
		goto fy
	}
	iX = -13
fz:
	iY = iX + dt
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = iY
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = iW - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(dt), float64(30.6001)))
	if 2 < iY {
		goto fA
	}
	iZ = -4715
fB:
	i0 = iZ + iV
	i1 = 8
fC:
	qT = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(qT)
	*(*int32)(unsafe.Add(a, uint32(l3+i1))) = i0
aL:
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qU == 0 {
		goto fD
	}
fE:
	i4 = base.I32_trunc_sat_f64_s(P)
	q0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bX = i4 + q0
	if 0 < bX {
		goto fF
	}
	i5 = 12
	q2 = base.I32_div_u_s(i5-bX, i5)
	dv = 0 - q2
fG:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = dv*-12 + bX
	q3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q3 + dv
	ji = i4
	goto aJ
fw:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	i0 = 1
	i1 = 16
	goto fC
fx:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3))) = aa
	qQ = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qQ)
	goto aL
fy:
	iX = -1
	goto fz
fA:
	iZ = -4716
	goto fB
fD:
	m.StepsLeft = b - 1
	Fn17228(m, l3)
	a = m.M
	b = m.StepsLeft
	qV = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(qV)
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	qX = qW & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qX)
	lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	lg = base.I64_rem_s(lf+43200000, int64(86400000))
	du = base.I32_wrap_i64(lg)
	qY = base.I32_div_s(du, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = qY
	i2 = 60000
	i3 = base.I32_div_s(du, i2)
	qZ = base.I32_rem_s(base.I32_extend16_s(i3), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = qZ
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(du-i3*i2), float64(1000))
	goto fE
fF:
	q1 = base.I32_div_u_s(bX-1, int32(12))
	dv = q1
	goto fG
fn:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	jd = 1
	je = 16
	goto ft
fo:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3))) = ab
	q6 = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(q6)
	goto aK
fp:
	ja = -1
	goto fq
fr:
	jc = -4716
	goto fs
fu:
	m.StepsLeft = b - 1
	Fn17228(m, l3)
	a = m.M
	b = m.StepsLeft
	rb = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(rb)
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	rd = rc & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rd)
	lh = *(*int64)(unsafe.Add(a, uint32(l3)))
	li = base.I64_rem_s(lh+43200000, int64(86400000))
	dx = base.I32_wrap_i64(li)
	re = base.I32_div_s(dx, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = re
	jf = 60000
	jg = base.I32_div_s(dx, jf)
	rf = base.I32_rem_s(base.I32_extend16_s(jg), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = rf
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(dx-jg*jf), float64(1000))
	goto fv
fj:
	rh = base.I32_rem_s(dy, int32(400))
	ri = base.I32_rem_s(dy, int32(100))
	if base.B2i32(rh == 0)|ri != 0 {
		a5 = 29
		goto Y
	}
	goto fk
fl:
	jl = jj - a5
	goto fm
u:
	goto ej
ei:
	rr = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(rr)
	rs = base.B2i32(I < 3)
	if I < 3 {
		goto fH
	}
	jo = I
fI:
	jp = 306001
	rt = base.I32_div_s(jo*jp+jp, int32(10000))
	jq = bZ - rs
	jr = 100
	ru = base.I32_div_u_s(jq*36525+172251900, jr)
	js = (jq + 4800) & 65535
	rv = base.I32_div_u_s(js, jr)
	rw = base.I32_div_u_s(js, int32(400))
	eP = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(b0+rt+ru-rv+rw+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eP
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if rx == 0 {
		goto u
	}
	ry = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	rz = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uB = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eQ = base.I64_extend_i32_s(ry*60000+rz*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uB, float64(1000)), float64(0.5))) + eP)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eQ
	jt = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if jt == 0 {
		goto u
	}
	ju = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(ju)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ju
	rA = jn&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rA)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eQ - base.I64_extend_i32_s(jt*60000)
	goto u
eg:
	bY = 1
	dz = 2000
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if rm == 0 {
		I = bY
		bZ = dz
		b0 = bY
		goto T
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if rn != 24 {
		I = bY
		bZ = dz
		b0 = 1
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	I = bY
	bZ = dz
	b0 = 2
	goto T
fH:
	jo = I + 12
	goto fI
cY:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[131]))))
	i = rB
	j = 8947382
	goto d
cZ:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[131]))))
	i = rC
	j = 8947383
	goto d
c0:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[131]))))
	i = rD
	j = 8947384
	goto d
c1:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[131]))))
	i = rE
	j = 8947385
	goto d
c2:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[131]))))
	i = rF
	j = 8947386
	goto d
c3:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[131]))))
	i = rG
	j = 8947387
	goto d
c4:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[131]))))
	i = rH
	j = 8947388
	goto d
aB:
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(b1+jy))))
	b1 = b1 + 1
	jz = rS
	goto cS
aM:
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	rR = rQ | 4
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rR)
	goto c
cT:
	if dI == 0 {
		goto aM
	}
	goto aB
cV:
	if dJ != 0 {
		goto cW
	}
	goto aM
cE:
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if rU != 0 {
		aC = e + 9
		goto M
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if rV == 0 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	jK = 1
	jL = e + 9
	jM = 16
	goto cK
cF:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3))) = ad
	rX = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rX)
	aC = dK
	goto M
cG:
	jH = -1
	goto cH
cI:
	jJ = -4716
	goto cJ
az:
	b3 = b3 + 1
	goto cL
fJ:
	sb = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(sb)
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 1
	goto c
cM:
	if dN == 0 {
		goto fJ
	}
	goto az
aA:
	b4 = b4 + 1
	goto cN
fK:
	sa = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(sa)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 4294967297
	goto c
cO:
	if dO == 0 {
		goto fK
	}
	goto aA
cQ:
	if dP != 0 {
		goto cR
	}
	goto c
cy:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[131]))))
	l = sc
	n = 8945426
	goto e
cz:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[131]))))
	l = sd
	n = 8945427
	goto e
cA:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[131]))))
	l = se
	n = 8945428
	goto e
cB:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[131]))))
	l = sf
	n = 8945429
	goto e
cC:
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[131]))))
	l = sg
	n = 8945430
	goto e
cD:
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[131]))))
	l = sh
	n = 8945431
	goto e
cg:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	jY = 1
	jZ = 16
	goto cm
ch:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3))) = ae
	so = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(so)
	goto ax
ci:
	jV = -1
	goto cj
ck:
	jX = -4716
	goto cl
cn:
	m.StepsLeft = b - 1
	Fn17228(m, l3)
	a = m.M
	b = m.StepsLeft
	st = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(st)
	su = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	sv = su & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(sv)
	lk = *(*int64)(unsafe.Add(a, uint32(l3)))
	ll = base.I64_rem_s(lk+43200000, int64(86400000))
	dY = base.I32_wrap_i64(ll)
	sw = base.I32_div_s(dY, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = sw
	j0 = 60000
	j1 = base.I32_div_s(dY, j0)
	sx = base.I32_rem_s(base.I32_extend16_s(j1), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = sx
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(dY-j1*j0), float64(1000))
	goto co
n:
	goto cs
cr:
	sF = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(sF)
	sG = base.B2i32(J < 3)
	if J < 3 {
		goto fL
	}
	j5 = J
fM:
	j6 = 306001
	sH = base.I32_div_s(j5*j6+j6, int32(10000))
	j7 = b7 - sG
	j8 = 100
	sI = base.I32_div_u_s(j7*36525+172251900, j8)
	j9 = (j7 + 4800) & 65535
	sJ = base.I32_div_u_s(j9, j8)
	sK = base.I32_div_u_s(j9, int32(400))
	eW = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(b8+sH+sI-sJ+sK+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eW
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if sL == 0 {
		goto n
	}
	sM = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	sN = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uC = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eX = base.I64_extend_i32_s(sM*60000+sN*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uC, float64(1000)), float64(0.5))) + eW)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eX
	ka = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if ka == 0 {
		goto n
	}
	kb = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(kb)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = kb
	sO = j4&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(sO)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eX - base.I64_extend_i32_s(ka*60000)
	goto n
cp:
	b6 = 1
	dZ = 2000
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if sA == 0 {
		J = b6
		b7 = dZ
		b8 = b6
		goto L
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if sB != 24 {
		J = b6
		b7 = dZ
		b8 = 1
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	J = b6
	b7 = dZ
	b8 = 2
	goto L
fL:
	j5 = J + 12
	goto fM
ct:
	eZ = a6 - 7
	goto cu
cv:
	kf = ke
	goto cw
ce:
	if d1 != 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	sQ = Fn17239(m, l0)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto b
	}
	if sQ == 0 {
		d = f
		goto a
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if ki&8 != 0 {
		goto c
	}
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if sS != 0 {
		goto B
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if sT == 0 {
		goto fN
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(kj-10000) < 4294952583 {
		goto fO
	}
	sW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	sX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	K = sW
	cb = kj
	cc = sX
Z:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if kk&1 == 0 {
		goto fP
	}
fO:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3))) = ag
	sY = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(sY)
fQ:
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	d3 = 0
	e4 = e3
	e5 = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(aO))) = aE
	ks = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(ks)
	cz = e4 - e5
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cz
	m.StepsLeft = b - 1
	s9 = Fn17242(m, c+120, l0)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto b
	}
	if s9 != 0 {
		v = ks
		goto h
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if tb&2 != 0 {
		goto fS
	}
	h = c + 120
	td = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if td != 0 {
		goto C
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(h)+41)))
	if te == 0 {
		goto fT
	}
	kt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(kt-10000) < 4294952583 {
		goto fU
	}
	th = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ti = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = th
	ce = kt
	cf = ti
aa:
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if ku&1 == 0 {
		goto fV
	}
fU:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(h))) = ai
	tj = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(tj)
fW:
	ln = *(*int64)(unsafe.Add(a, uint32(c)+120))
	e8 = ln - e3
	if base.B2i32(e8 == 0) == 0 {
		goto fX
	}
fY:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(aN))) = aF
	*(*int64)(unsafe.Add(a, uint32(l3))) = cz
	tu = ki&4 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(tu)
	tv = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(tv)
	goto c
B:
	goto fQ
fP:
	sZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(sZ)
	s0 = base.B2i32(K < 3)
	if K < 3 {
		goto fZ
	}
	kl = K
f0:
	km = 306001
	s1 = base.I32_div_s(kl*km+km, int32(10000))
	kn = cb - s0
	ko = 100
	s2 = base.I32_div_u_s(kn*36525+172251900, ko)
	kp = (kn + 4800) & 65535
	s3 = base.I32_div_u_s(kp, ko)
	s4 = base.I32_div_u_s(kp, int32(400))
	e1 = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(cc+s1+s2-s3+s4+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = e1
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if s5 == 0 {
		goto B
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	s7 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uD = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	e2 = base.I64_extend_i32_s(s6*60000+s7*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uD, float64(1000)), float64(0.5))) + e1)
	*(*int64)(unsafe.Add(a, uint32(l3))) = e2
	kq = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if kq == 0 {
		goto B
	}
	kr = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(kr)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = kr
	s8 = kk&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(s8)
	*(*int64)(unsafe.Add(a, uint32(l3))) = e2 - base.I64_extend_i32_s(kq*60000)
	goto B
fN:
	ca = 1
	d2 = 2000
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if sU == 0 {
		K = ca
		cb = d2
		cc = ca
		goto Z
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if sV != 24 {
		K = ca
		cb = d2
		cc = 1
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	K = ca
	cb = d2
	cc = 2
	goto Z
fZ:
	kl = K + 12
	goto f0
fS:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3))) = ah
	tc = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(tc)
	goto c
C:
	goto fW
fV:
	tk = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(tk)
	tl = base.B2i32(L < 3)
	if L < 3 {
		goto f1
	}
	kv = L
f2:
	kw = 306001
	tm = base.I32_div_s(kv*kw+kw, int32(10000))
	kx = ce - tl
	ky = 100
	tn = base.I32_div_u_s(kx*36525+172251900, ky)
	kz = (kx + 4800) & 65535
	to = base.I32_div_u_s(kz, ky)
	tp = base.I32_div_u_s(kz, int32(400))
	e6 = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(cf+tm+tn-to+tp+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(h))) = e6
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if tq == 0 {
		goto C
	}
	tr = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ts = *(*int32)(unsafe.Add(a, uint32(h)+20))
	uE = *(*float64)(unsafe.Add(a, uint32(h)+32))
	e7 = base.I64_extend_i32_s(tr*60000+ts*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uE, float64(1000)), float64(0.5))) + e6)
	*(*int64)(unsafe.Add(a, uint32(h))) = e7
	kA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if kA == 0 {
		goto C
	}
	kB = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+41)) = uint16(kB)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = kB
	tt = ku&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(tt)
	*(*int64)(unsafe.Add(a, uint32(h))) = e7 - base.I64_extend_i32_s(kA*60000)
	goto C
fT:
	cd = 1
	d4 = 2000
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if tf == 0 {
		L = cd
		ce = d4
		cf = cd
		goto aa
	}
	tg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if tg != 24 {
		L = cd
		ce = d4
		cf = 1
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	L = cd
	ce = d4
	cf = 2
	goto aa
f1:
	kv = L + 12
	goto f2
fX:
	if uint32(d3) < 3 {
		d3 = d3 + 1
		e4 = cz
		e5 = e8
		goto fR
	}
	goto fY
b8:
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[131]))))
	p = tz
	q = 8947495
	goto f
b9:
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[131]))))
	p = tA
	q = 8947496
	goto f
ca:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[131]))))
	p = tB
	q = 8947497
	goto f
cb:
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[131]))))
	p = tC
	q = 8947498
	goto f
cc:
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[131]))))
	p = tD
	q = 8947499
	goto f
bT:
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if tI != 0 {
		aD = e + 7
		goto K
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if tJ == 0 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	kJ = 1
	kK = e + 7
	kL = 16
	goto bZ
bU:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj
	tL = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(tL)
	aD = ea
	goto K
bV:
	kG = -1
	goto bW
bX:
	kI = -4716
	goto bY
at:
	cg = cg + 1
	goto b0
f3:
	kP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if int32(1)<<(uint(kP)%32)&5546 != 0 {
		cj = 31
		goto ab
	}
	if kP != 2 {
		cj = 30
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eg&3 == 0 {
		goto f4
	}
f5:
	cj = 28
ab:
	t1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(t1)
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = cj
	goto c
b1:
	if ed == 0 {
		goto f3
	}
	goto at
au:
	ch = ch + 1
	goto b2
f6:
	tY = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(tY)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 133143986188
	goto c
b3:
	if ee == 0 {
		goto f6
	}
	goto au
b5:
	if ef != 0 {
		goto b6
	}
	goto c
f4:
	tZ = base.I32_rem_s(eg, int32(400))
	t0 = base.I32_rem_s(eg, int32(100))
	if base.B2i32(tZ == 0)|t0 != 0 {
		cj = 29
		goto ab
	}
	goto f5
k:
	goto a1
a0:
	ua = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(ua)
	ub = base.B2i32(N < 3)
	if N < 3 {
		goto f7
	}
	kT = N
f8:
	kU = 306001
	uc = base.I32_div_s(kT*kU+kU, int32(10000))
	kV = cl - ub
	kW = 100
	ud = base.I32_div_u_s(kV*36525+172251900, kW)
	kX = (kV + 4800) & 65535
	ue = base.I32_div_u_s(kX, kW)
	uf = base.I32_div_u_s(kX, int32(400))
	fb = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(cm+uc+ud-ue+uf+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fb
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if ug == 0 {
		goto k
	}
	uh = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ui = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uF = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	fc = base.I64_extend_i32_s(uh*60000+ui*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uF, float64(1000)), float64(0.5))) + fb)
	*(*int64)(unsafe.Add(a, uint32(l3))) = fc
	kY = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if kY == 0 {
		goto k
	}
	kZ = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(kZ)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = kZ
	uj = kS&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(uj)
	*(*int64)(unsafe.Add(a, uint32(l3))) = fc - base.I64_extend_i32_s(kY*60000)
	goto k
aY:
	ck = 1
	eh = 2000
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if t5 == 0 {
		N = ck
		cl = eh
		cm = ck
		goto D
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if t6 != 24 {
		N = ck
		cl = eh
		cm = 1
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	N = ck
	cl = eh
	cm = 2
	goto D
f7:
	kT = N + 12
	goto f8
}
func Fn17528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, gv, c, gw, gx, gy, gz, cy, D, gA, gB, by, gC, d, a1, gD int32
	var au, gE, bz, gF, gG, gH, a2, gI, a3, gJ, gK, gL, gM, cz, gN, gO int32
	var gP, gQ, gR, gS, gT, bA, S, gU, gV, gW, gX, gY, gZ, g0, j, a4 int32
	var g1, g2, g3, g4, g5, cA, cB, cC, g6, g7, cD, g8, x, cE, av, g9 int32
	var a5, cF, cG, cH, cI, cJ, cK, aw, ha, ah, cL, cM, cN, bB, hb, cO int32
	var hc, hd, ax, ay, I, cP, cQ, az, he, hf, hg, hh, hi, ai, hj, aj int32
	var cR, cS, cT, cU, bC, hk, hl, hm, hn, ho, aA, hp, hq, hr, cV, cW int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, T, hB, hC, hD, hE, hF, hG int32
	var hH, k, a6, hI, hJ, hK, U, hL, hM, hN, hO, hP, hQ, hR, hS, cX int32
	var cY, hT, hU, r, hV, cZ, a7, c0, hW, hX, bD, bE, hY, c1, bF, c2 int32
	var a8, a9, hZ, c3, h0, h1, c4, bG, c5, bH, c6, bI, h2, h3, h4, h5 int32
	var h6, h7, l, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, n, ba, is, it, iu, g, bJ, iv, bK, iw int32
	var ix, iy, bL, c7, iz, ak, aB, c8, c9, iA, da, iB, iC, iD, iE, db int32
	var iF, iG, C, iH, dc, iI, dd, iJ, i, iK, iL, de, V, iM, iN, df int32
	var iO, iP, dg, iQ, dh, iR, iS, iT, iU, iV, di, iW, dj, iX, iY, iZ int32
	var i0, i1, bM, i2, i3, i4, s, i5, i6, i7, i8, i9, ja, jb, bb, jc int32
	var dk, jd, je, dl, jf, jg, dm, jh, ji, jj, jk, jl, jm, dn, jn, jo int32
	var jp, jq, do, jr, dp, js, dq, jt, ju, jv, jw, J, jx, jy, jz, dr int32
	var jA, jB, jC, jD, jE, jF, ds, jG, dt, jH, du, jI, dv, jJ, dw, jK int32
	var jL, jM, jN, bN, dx, dy, dz, jO, jP, dA, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, dB, j4, j5, j6, j7, j8, j9, ka int32
	var dC, dD, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, dE, dF int32
	var kn, dG, ko, kp, kq, dH, dI, kr, dJ, ks, kt, ku, dK, kv, kw, kx int32
	var dL, dM, ky, kz, kA, kB, kC, kD, kE, kF, dN, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, bO, kP, kQ, kR, kS, kT, kU, kV, kW, dO, kX, kY int32
	var kZ, k0, k1, k2, k3, aC, k4, e, dP, k5, aD, k6, k7, k8, dQ, bP int32
	var k9, la, lb, lc, bc, ld, le, lf, lg, dR, lh, li, lj, lk, ll, lm int32
	var ln, lo, W, lp, lq, lr, ls, lt, lu, lv, bQ, lw, lx, ly, lz, dS int32
	var aE, lA, bd, dT, dU, dV, dW, dX, dY, aF, lB, al, dZ, d0, d1, bR int32
	var lC, d2, lD, lE, aG, aH, K, d3, d4, aI, lF, lG, lH, lI, lJ, am int32
	var lK, an, d5, d6, d7, d8, bS, lL, lM, lN, lO, lP, aJ, lQ, lR, lS int32
	var d9, ea, lT, lU, lV, lW, lX, lY, lZ, l4, l5, X, l6, l7, l8, l9 int32
	var ma, mb, mc, bT, md, me, ao, mf, mg, mh, mi, mj, mk, ml, mm, eb int32
	var ec, mn, mo, ed, t, mp, ee, be, ef, mq, mr, bU, bV, ms, eg, bW int32
	var eh, bf, bg, mt, ei, mu, mv, ej, bX, ek, bY, el, bZ, mw, mx, my int32
	var mz, mA, mB, b0, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, mQ, b1, mR, mS, b2, mT, b3, mU, mV, mW, b4, em, mX, G int32
	var E, u, mY, mZ, m0, en, m1, m2, bh, m3, m4, eo, b5, ep, m5, m6 int32
	var m7, eq, m8, m9, F, na, er, nb, b6, nc, nd, ne, nf, ng, nh, A int32
	var aK, es, ni, et, nj, nk, nl, nm, nn, no, np, nq, nr, ns, eu, nt int32
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, v, nH, nI int32
	var nJ, nK, nL, nM, bi, nN, nO, nP, nQ, nR, ev, nS, nT, nU, nV, nW int32
	var ew, nX, nY, nZ, n0, ex, n1, n2, n3, n4, L, n5, n6, n7, ey, n8 int32
	var n9, oa, ob, ez, oc, od, oe, of, og, oh, eA, oi, oj, ok, ol, om int32
	var on, eB, eC, oo, eD, op, oq, or, eE, eF, os, eG, ot, ou, ov, ow int32
	var ox, bj, oy, oz, oA, oB, eH, bk, oC, oD, oE, oF, eI, oG, oH, eJ int32
	var oI, oJ, oK, bl, oL, oM, oN, eK, eL, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, b7, o6, o7, o8, o9 int32
	var pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var N, pq, b8, eM, pr, ps, pt, b9, eN, pu, o, q, f, pv, pw, px int32
	var py, pz, aL, pA, bm, eO, eP, eQ, eR, eS, eT, aM, pB, ap, eU, eV int32
	var eW, ca, pC, eX, pD, pE, aN, aO, O, eY, eZ, aP, pF, pG, pH, pI int32
	var pJ, aq, pK, ar, e0, e1, e2, e3, cb, pL, pM, pN, pO, pP, pQ, pR int32
	var pS, pT, e4, e5, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, e6 int32
	var cc, p5, cd, as, p6, e7, e8, p7, p8, e9, p9, qa, qb, qc, aQ, qd int32
	var qe, qf, qg, qh, fa, qi, qj, qk, ql, fb, qm, qn, qo, qp, ce, bn int32
	var qq, qr, fc, qs, fd, qt, qu, qv, qw, qx, qy, qz, qA, qB, bo, cf int32
	var y, aR, H, aS, aT, qC, w, fe, qD, qE, qF, ff, qG, qH, qI, cg int32
	var qJ, qK, qL, qM, qN, qO, qP, qQ, fg, ch, qR, fh, bp, qS, fi, ci int32
	var fj, fk, qT, fl, fm, fn, fo, qU, fp, qV, qW, qX, fq, qY, qZ, q0 int32
	var q1, q2, q3, q4, q5, q6, fr, q7, fs, q8, q9, bq, cj, ra, rb, aU int32
	var rc, rd, ft, re, rf, rg, rh, ri, rj, rk, rl, fu, aV, rm, rn, fv int32
	var ro, rp, rq, ck, br, rr, B, fw, rs, rt, ru, rv, fx, fy, rw, rx int32
	var ry, rz, rA, rB, rC, rD, rE, rF, fz, fA, rG, fB, rH, rI, rJ, rK int32
	var aW, rL, rM, rN, rO, rP, aX, rQ, fC, rR, rS, fD, rT, rU, rV, rW int32
	var rX, rY, rZ, r0, fE, r1, r2, fF, r3, r4, r5, r6, r7, r8, r9, sa int32
	var sb, sc, sd, bs, cl, at, se, p, sf, cm, sg, sh, si, fG, sj, fH int32
	var sk, sl, sm, sn, so, sp, sq, sr, fI, ss, st, su, sv, sw, sx, sy int32
	var sz, fJ, sA, sB, sC, sD, fK, sE, sF, fL, sG, P, sH, sI, sJ, sK int32
	var sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, fM int32
	var s0, s1, s2, s3, s4, s5, fN, fO, s6, fP, s7, s8, s9, fQ, fR, ta int32
	var fS, tb, tc, td, te, tf, tg, th, fT, ti, tj, tk, tl, fU, bt, tm int32
	var tn, to, tp, fV, tq, tr, fW, ts, tt, tu, bu, tv, tw, tx, ty, tz int32
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, cn, tN, tO int32
	var tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, fX int32
	var fY, t4, t5, t6, t7, t8, t9, fZ, f0, ua, ub, uc, ud, ue, uf, ug int32
	var uh, f1, ui, uj, uk, ul, um, f2, f3, un, uo, co, up, uq, ur, us int32
	var bv, f4, ut, uu, f5, f6, uv, f7, f8, cp, aY, aZ, cq, a0, cr, uw int32
	var ux, uy, f9, uz, uA, uB, h, cs, uC, uD, uE, uF, uG, uH, uI, uJ int32
	var uK, ga, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, gb, gc, gd int32
	var ge, Y, uW, uX, uY, uZ, u0, u1, u2, u3, gf, gg, u4, u5, ct, u6 int32
	var u7, u8, u9, va, vb, bw, vc, vd, ve, gh, vf, vg, vh, gi, vi, vj int32
	var vk, vl, vm, vn, vo, gj, gk, vp, vq, vr, vs, vt, vu, vv, vw, vx int32
	var vy, vz, vA, vB, gl, vC, vD, vE, Z, aa, ab, ac, ad, gm, cu, vF int32
	var vG, vH, vI, gn, vJ, vK, cv, vL, vM, vN, vO, bx, cw, vP, cx, vQ int32
	var gp, gq, z int32
	var Q, gr, vR, vS, vT, vU, ae, vV, vW, af, vX, vY, vZ, v0, v1, v2 int64
	var v3, v4, v5, ag, gs, v6, v7, gt, v8, v9, wa, wb, wc, wd, we, wf int64
	var wg, wh, wi, wj, gu, wk, wl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gE, gG, gP, gS, g2, g4, hl, hx, hz, hJ, hQ, hT, hW, id, ii
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ik, it, iw, iD, iO, iR, iU, iX, i0, i3, i8, jh, jt, jv, jA, jC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jK, jQ, jY, j1, j9, kf, kl, kp, kt, kz, kD, kG, kK, kN, kP, kS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kV, kX, kZ, k2, k6, la, lk, lm, lw, ly, lM, lY, l4, md, mk, mn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mq, mD, mH, mJ, mR, mU, m1, m8, nl, np, nr, nv, nx, nB, nD, nJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n3, n8, oe, og, oj, om, oq, ou, oy, oE, oO, oQ, oT, oX, oZ, o3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pa, pc, pg, pi, pk, pm, po, pr, py, pL, pN, pQ, pY, p0, p3, p9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qd, qf, qi, qk, qq, qD, q0, q2, q5, rf, rh, rk, rB, rD, rI, rL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rV, rX, r1, r5, r7, sh, sm, so, ss, su, sw, sA, sC, sE, sJ, sN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sP, sS, sW, s2, s4, s8, tc, te, ti, to, tz, tE, tG, tK, tR, tT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tX, tZ, t1, t8, uc, ue, ui, ur, ut, uF, uH, uL, uO, uX, uZ, u4
	_, _, _, _, _, _, _, _, _ = va, vd, vp, vr, vu, vy, vF, vJ, vL
	R = 0
	gv = m.G0
	c = gv - 432
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = 0
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if gw&1 != 0 {
		goto at
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = cy
	D = -1
	if l1 == cy {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn4601(m, l0+80)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if by&32 != 0 {
		goto aw
	}
	if by&64 != 0 {
		goto ax
	}
	pq = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if pq != 0 {
		z = D
		goto c
	}
	if by&8 != 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if b8 == 0 {
		goto y
	}
	eM = 0
	m.StepsLeft = b - 1
	pr = Fn3174(m, b8, eM, eM)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	o = b8
	q = R
ay:
	m.StepsLeft = b - 1
	f = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	if f == 0 {
		goto az
	}
	if l1 != 0 {
		goto aA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cc = 0
	if base.B2i32(e6 == cc)|base.B2i32(o == cc) == cc {
		goto aB
	}
aC:
	cd = 0
	m.StepsLeft = b - 1
	as = Fn17547(m, cd, cd, cd)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e7
	m.StepsLeft = b - 1
	e8 = Fn3165(m, f, as+16, e7)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e8
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e8 != p8 {
		aQ = as
		goto z
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if e9&64 != 0 {
		goto i
	}
	if e9&128 == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn18598(m, as)
	a = m.M
	b = m.StepsLeft
i:
	qo = *(*int32)(unsafe.Add(a, uint32(f)+104))
	m.StepsLeft = b - 1
	Fn4603(m, l0+36, 11241)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if ce != 0 {
		goto aE
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if qu == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	qv = Fn1922(m)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = qv
	m.StepsLeft = b - 1
	Fn1914(m, c+344, l0+208, c+356)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn1923(m, qy)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
A:
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bo = qB
	cf = qA * 24
	y = R
	aR = R
	H = R
	aS = R
	aT = R
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf != 0 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if qS&1 != 0 {
		goto aH
	}
	ci = bp
aI:
	fj = 0
	fk = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fk != 0 {
		goto aJ
	}
	fl = fj
aK:
	fm = ci + aS + fl
	fn = fm + 18
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = fn
	switch fn&255 - 10 {
	case 0, 3:
		goto aL
	default:
		fo = fj
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+414)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+410)) = H | 65536
	qU = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(qU)
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = aR
	if aT&1 != 0 {
		goto aN
	}
	fp = 0
aO:
	*(*uint8)(unsafe.Add(a, uint32(c)+409)) = uint8(fp)
	m.StepsLeft = b - 1
	qV = Fn3165(m, f, c+400, 18)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	if qV == 18 {
		goto aP
	}
aQ:
	if q != 0 {
		goto aR
	}
aS:
	m.StepsLeft = b - 1
	q2 = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = q4 + 16
	m.StepsLeft = b - 1
	q5 = Fn4480(m, l3, 0, 8934141, c+192)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
e:
	if y == 0 {
		goto aT
	}
	cv = y
B:
	m.StepsLeft = b - 1
	vL = Fn3155(m, cv, 3)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
aT:
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bx = vO
	cw = vN * 24
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cw == 0 {
		goto f
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(bx+8))))
	if vP == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bx)))
	vQ = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	if vQ == 0 {
		goto C
	}
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(cx)+60)) = gp
	*(*int32)(unsafe.Add(a, uint32(cx)+68)) = gp
C:
	gq = 24
	bx = bx + gq
	cw = cw - gq
	goto aU
c:
	m.G0 = c + 432
	m.StepsLeft = b
	return z
f:
	z = -1
	goto c
at:
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = gx + 16
	m.StepsLeft = b - 1
	gy = Fn4480(m, l3, 0, 8937237, c+304)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
au:
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if gA == 0 {
		z = D
		goto c
	}
	goto av
aw:
	gC = m.G0
	d = gC - 336
	m.G0 = d
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = Q
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+262)) = Q
	gD = m.G0
	au = gD - 16
	m.G0 = au
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = Q
	gr = 1000000000
	m.StepsLeft = b - 1
	gE = Fn18408(m, a1, gr, au+8)
	a = m.M
	b = m.StepsLeft
	vR = *(*int64)(unsafe.Add(a, uint32(au)+8))
	vS = base.I64_div_u_s(vR, gr)
	m.G0 = au + 16
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if bz&256 != 0 {
		goto aV
	}
	if bz&128 != 0 {
		goto aW
	}
	a2 = base.I32_wrap_i64(vS)
	if bz&1 != 0 {
		goto D
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gI == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a3 = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if a3 == 0 {
		goto aX
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	gN = Fn3165(m, a3, gM, cz)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN != cz {
		goto aY
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	S = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(S))) = 94489280513
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+31)) = uint8(gV)
	vT = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = vT
	vU = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(S)+23)) = vU
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if gW&128 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	gZ = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	j = gZ
a0:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 1881195675648
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = ae
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = a4
	*(*int64)(unsafe.Add(a, uint32(j)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = a4
	*(*int64)(unsafe.Add(a, uint32(j)+76)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(j)+98)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = a4
	g1 = 130
	*(*uint16)(unsafe.Add(a, uint32(j)+106)) = uint16(g1)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = j
	m.StepsLeft = b - 1
	g2 = Fn4572(m, l0+36, S, d+232)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cA = bA
a1:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cB != 0 {
		goto a2
	}
	x = l0
a3:
	cE = 0
	if base.B2i32(l1 == cE)|l2 == cE {
		goto a4
	}
	m.StepsLeft = b - 1
	U = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if U == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	hO = Fn3165(m, U, 12254816, 60)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO != 60 {
		goto a6
	}
	m.StepsLeft = b - 1
	r = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+30)) = uint8(cZ)
	vX = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = vX
	vY = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(r)+22)) = vY
	a7 = x + 36
	if l2 == cZ {
		goto a7
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if in&128 != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	iq = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	n = iq
a9:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 60
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = ag
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = ag
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = ba
	*(*int64)(unsafe.Add(a, uint32(n)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = ba
	*(*int64)(unsafe.Add(a, uint32(n)+76)) = ag
	*(*int64)(unsafe.Add(a, uint32(n)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(n)+98)) = ag
	*(*int64)(unsafe.Add(a, uint32(n)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = ba
	is = 130
	*(*uint16)(unsafe.Add(a, uint32(n)+106)) = uint16(is)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = n
	m.StepsLeft = b - 1
	it = Fn4572(m, a7, r, d+232)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	g = x
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if bJ == 0 {
		goto E
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+236)))
	if iv&8 != 0 {
		goto E
	}
	bK = 0
	m.StepsLeft = b - 1
	iw = Fn3174(m, bJ, bK, bK)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	ak = bJ
	aB = bK
ba:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = c8
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = d + 220
	m.StepsLeft = b - 1
	c9 = Fn3057(m, c8)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = c9
	if c9 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	da = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = da
	if da == 0 {
		goto bb
	}
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+236)) = gs
	db = 0
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = db
	*(*int64)(unsafe.Add(a, uint32(d)+244)) = gs
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 101010256
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+236)))
	if iF&128 != 0 {
		goto G
	}
	iG = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if iG != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 3
G:
	C = d + 200
	m.StepsLeft = b - 1
	Fn4604(m, g+36, 11116, C)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	dc = g + 208
	m.StepsLeft = b - 1
	Fn17529(m, dc)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if dd == 0 {
		goto bc
	}
	dv = dd
bd:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dv
	dw = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jJ + dw
	m.StepsLeft = b - 1
	jK = Fn4480(m, l3, 4096, 8513628, d+dw)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	m.StepsLeft = b - 1
	Fn4966(m, jM)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
be:
	kR = *(*int32)(unsafe.Add(a, uint32(d)+204))
	m.StepsLeft = b - 1
	kS = Fn3155(m, kR, 3)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
p:
	kU = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	kV = Fn3155(m, kU, 3)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dO = -1
	if aB == 0 {
		aC = dO
		goto k
	}
	m.StepsLeft = b - 1
	kX = Fn3155(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	aC = dO
k:
	m.G0 = d + 336
	z = aC
	goto c
d:
	aC = -1
	goto k
aV:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = gF + 16
	m.StepsLeft = b - 1
	gG = Fn4480(m, l3, 0, 8937237, d+192)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto d
aW:
	g = l0
	goto j
D:
	m.StepsLeft = b - 1
	g4 = Fn4596(m, l0+36, 8417993, 15)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cA = R
	goto a1
aX:
	m.StepsLeft = b - 1
	gK = Fn5023(m, 8677221)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gK
	goto d
aY:
	m.StepsLeft = b - 1
	gP = Fn3155(m, a3, 3)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = gR + 16
	m.StepsLeft = b - 1
	gS = Fn4480(m, l3, 0, 8935685, d+176)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto d
aZ:
	m.StepsLeft = b - 1
	gX = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	j = gX
	goto a0
a2:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cD = Fn17355(m, cC+16, g6, g7, cB, l3)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if cD == 0 {
		goto d
	}
	x = cD
	goto a3
a4:
	av = l1 + 16
	g9 = 12254880
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cF = 18
	if uint32(a5) < uint32(cF) {
		goto bf
	}
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[165]))))
	cI = base.I32_extend8_s(cH)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[120]))))
	cK = base.I32_extend8_s(cJ)
	m.StepsLeft = b - 1
	aw = Fn18571(m, av, cK, a5)
	a = m.M
	b = m.StepsLeft
	if cH != cJ {
		goto bg
	}
	ah = 0
bh:
	if uint32(aw) < uint32(ah) {
		goto bi
	}
	cL = ah
bj:
	if aw != 0 {
		goto bk
	}
	cM = ah
bl:
	if ah != 0 {
		goto bm
	}
	cN = aw
bn:
	bB = av + a5 - cF
	hb = 12254897
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[120]))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[165]))))
	ax = aw
	ay = ah
	I = cN
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = 0
	if base.B2i32(I == cP)|base.B2i32(uint32(bB) < uint32(I)) != 0 {
		cU = cP
		goto H
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(I+17))))
	if base.B2i32(cQ != hc)&base.B2i32(cQ != hd) == 0 {
		goto bp
	}
bq:
	if ax == I {
		goto br
	}
	ai = ax
bs:
	if ay == I {
		goto bt
	}
	aj = ay
bu:
	if uint32(ai) < uint32(aj) {
		goto bv
	}
	cR = aj
bw:
	if ai != 0 {
		goto bx
	}
	cS = aj
by:
	if aj != 0 {
		goto bz
	}
	cT = ai
bA:
	ax = ai
	ay = aj
	I = cT
	goto bo
I:
	if bC == 0 {
		goto bB
	}
	hn = int32(*(*uint16)(unsafe.Add(a, _consts[167])))
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(hn)
	ho = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = ho
	m.StepsLeft = b - 1
	aA = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if aA == 0 {
		goto bC
	}
	cV = bC - av
	cW = cV + 18
	m.StepsLeft = b - 1
	hs = Fn3165(m, aA, av, cW)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == cW {
		goto bD
	}
bE:
	hw = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = hw + 16
	m.StepsLeft = b - 1
	hx = Fn4480(m, l3, 0, 8935046, d+160)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hz = Fn3155(m, aA, 3)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto d
H:
	bC = cU
	goto I
bf:
	cU = 0
	goto H
bg:
	m.StepsLeft = b - 1
	ha = Fn18571(m, av, cI, a5)
	a = m.M
	b = m.StepsLeft
	ah = ha
	goto bh
bi:
	cL = aw
	goto bj
bk:
	cM = cL
	goto bl
bm:
	cN = cM
	goto bn
bF:
	bC = I
	goto I
bp:
	az = 1
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hb) <= uint32(g9+az) {
		goto bF
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[164]))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[120]))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(az+I))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[120]))))
	if hf == hh {
		az = az + 1
		goto bG
	}
	goto bq
br:
	m.StepsLeft = b - 1
	hi = Fn18571(m, ax+1, cK, bB-ax)
	a = m.M
	b = m.StepsLeft
	ai = hi
	goto bs
bt:
	m.StepsLeft = b - 1
	hj = Fn18571(m, ay+1, cI, bB-ay)
	a = m.M
	b = m.StepsLeft
	aj = hj
	goto bu
bv:
	cR = ai
	goto bw
bx:
	cS = cR
	goto by
bz:
	cT = cS
	goto bA
bB:
	hk = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = hk + 16
	m.StepsLeft = b - 1
	hl = Fn4480(m, l3, 0, 8935107, d+144)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto d
bC:
	m.StepsLeft = b - 1
	hq = Fn5023(m, 8677221)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hq
	goto d
bH:
	m.StepsLeft = b - 1
	T = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(T))) = 94489280513
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+30)) = uint8(hC)
	vV = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(T)+22)) = vV
	vW = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = vW
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if hD&128 != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	hG = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	k = hG
bJ:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 1881195675648
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(k))) = cV + 23
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = af
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = a6
	*(*int64)(unsafe.Add(a, uint32(k)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = a6
	*(*int64)(unsafe.Add(a, uint32(k)+76)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(k)+98)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = a6
	hI = 130
	*(*uint16)(unsafe.Add(a, uint32(k)+106)) = uint16(hI)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = k
	m.StepsLeft = b - 1
	hJ = Fn4572(m, x+36, T, d+232)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	g = x
	goto j
bD:
	m.StepsLeft = b - 1
	hu = Fn3165(m, aA, d+224, 5)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu == 5 {
		goto bH
	}
	goto bE
bI:
	m.StepsLeft = b - 1
	hE = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	k = hE
	goto bJ
a5:
	m.StepsLeft = b - 1
	hM = Fn5023(m, 8677221)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hM
	goto d
a6:
	m.StepsLeft = b - 1
	hQ = Fn3155(m, U, 3)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(x)))
	if l1 != 0 {
		goto bK
	}
	cX = 8945673
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = cX
	if l1 != 0 {
		goto bM
	}
	cY = 8649241
bN:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = cY
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = hS + 16
	m.StepsLeft = b - 1
	hT = Fn4480(m, l3, 0, 8742554, d+128)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto d
bK:
	cX = 8952340
	goto bL
bM:
	cY = 8646780
	goto bN
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if c0 == 0 {
		goto bO
	}
	bD = c0
bP:
	bE = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bE+(hY|bD)<<2)))
	if c1 == -1 {
		goto J
	}
	bF = c1 + bE
	c2 = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if c2 == r {
		bH = bF
		goto K
	}
	a8 = bF
	a9 = c2
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if base.B2i32(a9 == 0)|base.B2i32(hZ != bD) != 0 {
		goto L
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c3 != h0 {
		goto L
	}
	m.StepsLeft = b - 1
	h1 = Fn18572(m, a9+16, r+16, c3)
	a = m.M
	b = m.StepsLeft
	if h1 == 0 {
		bH = a8
		goto K
	}
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if c4 == -1 {
		goto J
	}
	bG = c4 + bE
	c5 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if c5 != r {
		a8 = bG
		a9 = c5
		goto bQ
	}
	bH = bG
K:
	c6 = bH
bR:
	if c6 == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	ik = Fn3155(m, U, 3)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, r)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	g = x
	goto j
bO:
	m.StepsLeft = b - 1
	hW = Fn4520(m, r)
	a = m.M
	b = m.StepsLeft
	hX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bD = hX
	goto bP
J:
	c6 = 0
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 0
	m.StepsLeft = b - 1
	bI = Fn4571(m, a7, r, d+232)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if bI != 0 {
		goto bT
	}
bU:
	m.StepsLeft = b - 1
	id = Fn3155(m, U, 3)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, r)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ih + 16
	m.StepsLeft = b - 1
	ii = Fn4480(m, l3, 0, 8936126, d+112)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto d
bT:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if h3&128 != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	h6 = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	l = h6
bW:
	*(*int32)(unsafe.Add(a, uint32(bI))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 60
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	vZ = *(*int64)(unsafe.Add(a, uint32(d)+304))
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(d)+312))
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(d)+320))
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = v1
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = h8
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = r
	v2 = *(*int64)(unsafe.Add(a, uint32(d)+288))
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = v2
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = h9
	*(*int64)(unsafe.Add(a, uint32(l)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = 0
	ia = 130
	*(*uint16)(unsafe.Add(a, uint32(l)+106)) = uint16(ia)
	v3 = *(*int64)(unsafe.Add(a, uint32(d)+272))
	*(*int64)(unsafe.Add(a, uint32(l)+76)) = v3
	ib = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = ib
	v4 = *(*int64)(unsafe.Add(a, uint32(d)+256))
	*(*int64)(unsafe.Add(a, uint32(l)+92)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(d)+262))
	*(*int64)(unsafe.Add(a, uint32(l)+98)) = v5
	ic = *(*int32)(unsafe.Add(a, uint32(bI)))
	if ic != 0 {
		g = x
		goto j
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	h4 = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	l = h4
	goto bW
a8:
	m.StepsLeft = b - 1
	io = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	n = io
	goto a9
E:
	iy = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = 0
	m.StepsLeft = b - 1
	c7 = Fn3195(m, iy+16, 8766836, bL, bL, bL)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	ak = c7
	aB = base.B2i32(c7 != 0)
	goto ba
F:
	if aB != 0 {
		goto bX
	}
bY:
	k1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k1 + 16
	m.StepsLeft = b - 1
	k2 = Fn4480(m, l3, 4096, 8677130, d)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto d
bb:
	iC = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	iD = Fn3155(m, iC, 3)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto F
bZ:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(bN)
	dx = int32(uint32(bN) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+241)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(d)+243)) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(d)+204))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+104))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+200))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = jP
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = dz
	dA = 0
	m.StepsLeft = b - 1
	jQ = Fn3174(m, dy, dA, dA)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)+204))
	jT = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	jU = Fn3181(m, jS, jT, -1, d+224)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU == 0 {
		goto b0
	}
b1:
	jX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = jX + 16
	m.StepsLeft = b - 1
	jY = Fn4480(m, l3, 4096, 8393825, d+96)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto be
bc:
	iJ = m.G0
	i = iJ - 144
	m.G0 = i
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+236)))
	if iK&128 != 0 {
		goto b2
	}
b3:
	de = 0
	base.MemoryFill(m, i+24, de, int32(112))
	m.StepsLeft = b - 1
	V = Fn3057(m, de)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if V == 0 {
		goto b4
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)+104))
	dh = 0
	m.StepsLeft = b - 1
	iR = Fn3174(m, dg, dh, dh)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	iU = Fn3181(m, iT, V, iQ, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(di)+104))
	dj = 0
	m.StepsLeft = b - 1
	iX = Fn3174(m, di, dj, dj)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	i0 = Fn3181(m, iZ, V, iW, 0)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if bM != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	m.StepsLeft = b - 1
	s = Fn17373(m, g, V, i+20)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if s == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	bb = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	dk = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+130)) = uint16(dk)
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = dk
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = bb
	if bb == 0 {
		goto b8
	}
	jj = *(*int32)(unsafe.Add(a, uint32(g)+192))
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = jk
	m.StepsLeft = b - 1
	jl = Fn3165(m, bb, i+136, 8)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl == 8 {
		goto b9
	}
ca:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jp&64 != 0 {
		goto M
	}
	jq = *(*int32)(unsafe.Add(a, uint32(s)))
	do = jq - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4966(m, s)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
M:
	dp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dp == 0 {
		goto q
	}
	js = *(*int32)(unsafe.Add(a, uint32(g)))
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = js + dq
	m.StepsLeft = b - 1
	jt = Fn4480(m, dp, 0, 8508350, i+dq)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	jv = Fn3155(m, V, 3)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
N:
	du = -1
cb:
	m.G0 = i + 144
	if du != -1 {
		goto bZ
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+220))
	dv = jI
	goto bd
r:
	du = 0
	goto cb
b2:
	iL = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if iL == 0 {
		goto r
	}
	goto b3
b4:
	iN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	df = 0
	m.StepsLeft = b - 1
	iO = Fn4480(m, iN, df, 8677727, df)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto N
b5:
	i2 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	m.StepsLeft = b - 1
	i3 = Fn3165(m, V, bM+16, i2)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto b6
cc:
	J = i - 48
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 81604378624
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+35)) = uint8(jx)
	v6 = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = v6
	v7 = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = v7
	jy = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(J)+31)) = jy
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = J
	jz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = g
	dr = jz + 8
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dr
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dr
	m.StepsLeft = b - 1
	jA = Fn17375(m, i+24, C)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jC = Fn3155(m, V, 3)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jE&64 != 0 {
		goto O
	}
	jF = *(*int32)(unsafe.Add(a, uint32(s)))
	ds = jF - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4966(m, s)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
O:
	dt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dt == 0 {
		goto r
	}
	jH = *(*int32)(unsafe.Add(a, uint32(dt)))
	if jH == 0 {
		goto r
	}
	goto N
b7:
	i6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i))) = i7
	m.StepsLeft = b - 1
	i8 = Fn4480(m, i6, 0, 8511775, i)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	Fn4966(m, ja)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto q
b8:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jd&64 != 0 {
		goto P
	}
	je = *(*int32)(unsafe.Add(a, uint32(s)))
	dl = je - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dl
	if dl != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4966(m, s)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
P:
	jg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dm = 0
	m.StepsLeft = b - 1
	jh = Fn4480(m, jg, dm, 8656432, dm)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto q
b9:
	dn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	jn = Fn3165(m, bb, s+16, dn)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn == dn {
		goto cc
	}
	goto ca
cd:
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+204))
	m.StepsLeft = b - 1
	j1 = Fn3155(m, j0, 3)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17529(m, dc)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if dB != 0 {
		goto ce
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	ki = Fn3165(m, kh, d+232, 22)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if ki == 22 {
		goto Q
	}
	kk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kk + 16
	m.StepsLeft = b - 1
	kl = Fn4480(m, l3, 4096, 8393753, d+48)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto p
b0:
	jW = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if jW == dz {
		goto cd
	}
	goto b1
Q:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if dE == 0 {
		goto R
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if dF == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	kn = Fn4610(m, dF, dE)
	a = m.M
	b = m.StepsLeft
	dG = base.B2i32(kn != 0)
cg:
	if dG != 0 {
		goto R
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)+180))
	m.StepsLeft = b - 1
	kp = Fn3155(m, ko, 3)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
R:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if dH != 0 {
		goto ch
	}
ci:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+236)))
	kv = dK & 65527
	*(*uint16)(unsafe.Add(a, uint32(g)+236)) = uint16(kv)
	if dK&16 != 0 {
		goto cj
	}
	kx = *(*int32)(unsafe.Add(a, uint32(g)))
	dL = 0
	m.StepsLeft = b - 1
	dM = Fn3195(m, kx+16, 8768800, 26, dL, dL)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = dM
	if dM == 0 {
		goto ck
	}
	kF = *(*int32)(unsafe.Add(a, uint32(d)+200))
	dN = 0
	m.StepsLeft = b - 1
	kG = Fn3174(m, kF, dN, dN)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(d)+200))
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+180))
	m.StepsLeft = b - 1
	kK = Fn3181(m, kI, kJ, -1, 0)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	kN = Fn3155(m, kM, 3)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
cl:
	bO = 0
	if aB == bO {
		aC = bO
		goto k
	}
	m.StepsLeft = b - 1
	kP = Fn3155(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	aC = bO
	goto k
ce:
	j4 = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	j6 = Fn3165(m, j5, d+232, 22)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 != 22 {
		goto cm
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+224))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	kc = Fn3165(m, kb, dC+16, dD)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc == dD {
		goto Q
	}
	ke = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ke + 16
	m.StepsLeft = b - 1
	kf = Fn4480(m, l3, 4096, 8440141, d - -64)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto p
cm:
	j8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = j8 + 16
	m.StepsLeft = b - 1
	j9 = Fn4480(m, l3, 4096, 8393753, d+80)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto p
cf:
	dG = 0
	goto cg
ch:
	dI = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if dI == 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	kr = Fn4610(m, dI, dH)
	a = m.M
	b = m.StepsLeft
	dJ = base.B2i32(kr != 0)
co:
	if dJ == 0 {
		goto cp
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = 0
	goto ci
cn:
	dJ = 0
	goto co
cp:
	ks = *(*int32)(unsafe.Add(a, uint32(g)+184))
	m.StepsLeft = b - 1
	kt = Fn3155(m, ks, 3)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto cq
cj:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = kw
	goto cl
ck:
	if aB != 0 {
		goto cr
	}
cs:
	kB = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kC + 16
	m.StepsLeft = b - 1
	kD = Fn4480(m, l3, 4096, 8623368, d+32)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto d
cr:
	m.StepsLeft = b - 1
	kz = Fn3155(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto cs
bX:
	m.StepsLeft = b - 1
	kZ = Fn3155(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto bY
ax:
	k4 = m.G0
	e = k4 - 320
	m.G0 = e
	dP = 0
	base.MemoryFill(m, e+192, dP, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 438
	k5 = m.G0
	aD = k5 - 16
	m.G0 = aD
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	gt = 1000000000
	m.StepsLeft = b - 1
	k6 = Fn18408(m, dP, gt, aD+8)
	a = m.M
	b = m.StepsLeft
	v8 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	v9 = base.I64_div_u_s(v8, gt)
	m.G0 = aD + 16
	k7 = 67
	*(*uint16)(unsafe.Add(a, uint32(e)+298)) = uint16(k7)
	*(*uint32)(unsafe.Add(a, uint32(e)+196)) = uint32(v9)
	k8 = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+288)) = uint8(k8)
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = 2
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = dQ
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if bP&256 != 0 {
		goto ct
	}
	if bP&128 != 0 {
		goto l
	}
	if bP&1 != 0 {
		goto S
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lc == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bc = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = bc
	if bc == 0 {
		goto cu
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	lh = Fn3165(m, bc, lg, dR)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh != dR {
		goto cv
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = lo
	m.StepsLeft = b - 1
	W = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	lq = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+31)) = uint8(lq)
	wa = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = wa
	wb = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(W)+23)) = wb
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = W
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if lr&128 != 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	lu = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	bQ = lu
cx:
	base.MemoryCopy(m, bQ, e+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = bQ
	m.StepsLeft = b - 1
	lw = Fn4572(m, l0+36, W, e+304)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
cy:
	dS = 0
	if base.B2i32(l1 == dS)|l2 == dS {
		goto cz
	}
	m.StepsLeft = b - 1
	ao = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = ao
	if ao == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	mi = Fn3165(m, ao, 12255936, 60)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if mi != 60 {
		goto cB
	}
	ed = 60
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ed
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ed
	m.StepsLeft = b - 1
	t = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+30)) = uint8(ee)
	we = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = we
	wf = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(t)+22)) = wf
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = t
	be = l0 + 36
	if l2 == ee {
		goto cC
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mM&128 != 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	mP = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	b1 = mP
cE:
	base.MemoryCopy(m, b1, e+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = b1
	m.StepsLeft = b - 1
	mR = Fn4572(m, be, t, e+304)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
l:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if b2 == 0 {
		goto T
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if mT&8 != 0 {
		goto T
	}
	b3 = 0
	m.StepsLeft = b - 1
	mU = Fn3174(m, b2, b3, b3)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	G = b3
	E = b2
cF:
	m.StepsLeft = b - 1
	u = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if u == 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = E
	bh = l0 + 208
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if m3 != 0 {
		goto cH
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	eo = base.B2i32(m4 != 0)
cI:
	if eo == 0 {
		goto s
	}
	b5 = l0 + 36
	m.StepsLeft = b - 1
	ep = Fn4536(m, b5, 8578185, 19)
	a = m.M
	b = m.StepsLeft
	if ep != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	F = Fn4991(m)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+35)) = uint8(er)
	wg = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = wg
	wh = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = wh
	nb = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(F)+31)) = nb
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = er
	m.StepsLeft = b - 1
	b6 = Fn4571(m, b5, F, e+304)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if b6 != 0 {
		goto cK
	}
cL:
	m.StepsLeft = b - 1
	Fn4966(m, F)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nk + 16
	m.StepsLeft = b - 1
	nl = Fn4480(m, l3, 0, 8938073, e)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
cM:
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	nr = Fn3155(m, E, 3)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
b:
	N = -1
g:
	m.G0 = e + 320
	z = N
	goto c
ct:
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = k9 + 16
	m.StepsLeft = b - 1
	la = Fn4480(m, l3, 0, 8934986, e+160)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	ly = Fn4596(m, l0+36, 8417993, 15)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto cy
cu:
	m.StepsLeft = b - 1
	le = Fn5023(m, 8677221)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = le
	goto b
cv:
	lj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = lj + 16
	m.StepsLeft = b - 1
	lk = Fn4480(m, l3, 0, 8934786, e+144)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lm = Fn3155(m, bc, 3)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	goto b
cw:
	m.StepsLeft = b - 1
	ls = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	bQ = ls
	goto cx
cz:
	aE = l1 + 16
	lA = 12256000
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dT = 18
	if uint32(bd) < uint32(dT) {
		goto cN
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[165]))))
	dW = base.I32_extend8_s(dV)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[120]))))
	dY = base.I32_extend8_s(dX)
	m.StepsLeft = b - 1
	aF = Fn18571(m, aE, dY, bd)
	a = m.M
	b = m.StepsLeft
	if dV != dX {
		goto cO
	}
	al = 0
cP:
	if uint32(aF) < uint32(al) {
		goto cQ
	}
	dZ = al
cR:
	if aF != 0 {
		goto cS
	}
	d0 = al
cT:
	if al != 0 {
		goto cU
	}
	d1 = aF
cV:
	bR = aE + bd - dT
	lC = 12256017
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[120]))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[165]))))
	aG = aF
	aH = al
	K = d1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = 0
	if base.B2i32(K == d3)|base.B2i32(uint32(bR) < uint32(K)) != 0 {
		d8 = d3
		goto U
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(K+17))))
	if base.B2i32(d4 != lD)&base.B2i32(d4 != lE) == 0 {
		goto cX
	}
cY:
	if aG == K {
		goto cZ
	}
	am = aG
c0:
	if aH == K {
		goto c1
	}
	an = aH
c2:
	if uint32(am) < uint32(an) {
		goto c3
	}
	d5 = an
c4:
	if am != 0 {
		goto c5
	}
	d6 = an
c6:
	if an != 0 {
		goto c7
	}
	d7 = am
c8:
	aG = am
	aH = an
	K = d7
	goto cW
V:
	if bS == 0 {
		goto c9
	}
	lO = int32(*(*uint16)(unsafe.Add(a, _consts[167])))
	*(*uint16)(unsafe.Add(a, uint32(e)+184)) = uint16(lO)
	lP = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = lP
	m.StepsLeft = b - 1
	aJ = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = aJ
	if aJ == 0 {
		goto da
	}
	d9 = bS - aE
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = d9 + 23
	ea = d9 + 18
	m.StepsLeft = b - 1
	lT = Fn3165(m, aJ, aE, ea)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT == ea {
		goto db
	}
dc:
	lX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = lX + 16
	m.StepsLeft = b - 1
	lY = Fn4480(m, l3, 0, 8934688, e+128)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l4 = Fn3155(m, aJ, 3)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	goto b
U:
	bS = d8
	goto V
cN:
	d8 = 0
	goto U
cO:
	m.StepsLeft = b - 1
	lB = Fn18571(m, aE, dW, bd)
	a = m.M
	b = m.StepsLeft
	al = lB
	goto cP
cQ:
	dZ = aF
	goto cR
cS:
	d0 = dZ
	goto cT
cU:
	d1 = d0
	goto cV
dd:
	bS = K
	goto V
cX:
	aI = 1
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(lC) <= uint32(lA+aI) {
		goto dd
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[175]))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(lF)+uint32(_consts[120]))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aI+K))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH)+uint32(_consts[120]))))
	if lG == lI {
		aI = aI + 1
		goto de
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	lJ = Fn18571(m, aG+1, dY, bR-aG)
	a = m.M
	b = m.StepsLeft
	am = lJ
	goto c0
c1:
	m.StepsLeft = b - 1
	lK = Fn18571(m, aH+1, dW, bR-aH)
	a = m.M
	b = m.StepsLeft
	an = lK
	goto c2
c3:
	d5 = am
	goto c4
c5:
	d6 = d5
	goto c6
c7:
	d7 = d6
	goto c8
c9:
	lL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = lL + 16
	m.StepsLeft = b - 1
	lM = Fn4480(m, l3, 0, 8934749, e+112)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto b
da:
	m.StepsLeft = b - 1
	lR = Fn5023(m, 8677221)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = lR
	goto b
df:
	m.StepsLeft = b - 1
	X = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(X))) = 94489280513
	l7 = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+30)) = uint8(l7)
	wc = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = wc
	wd = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(X)+22)) = wd
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = X
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if l8&128 != 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	mb = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	bT = mb
dh:
	base.MemoryCopy(m, bT, e+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = bT
	m.StepsLeft = b - 1
	md = Fn4572(m, l0+36, X, e+304)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto l
db:
	m.StepsLeft = b - 1
	lV = Fn3165(m, aJ, e+180, 5)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV == 5 {
		goto df
	}
	goto dc
dg:
	m.StepsLeft = b - 1
	l9 = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	bT = l9
	goto dh
cA:
	m.StepsLeft = b - 1
	mg = Fn5023(m, 8677221)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mg
	goto b
cB:
	m.StepsLeft = b - 1
	mk = Fn3155(m, ao, 3)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto di
	}
	eb = 8945673
dj:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = eb
	if l1 != 0 {
		goto dk
	}
	ec = 8649241
dl:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = ec
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = mm + 16
	m.StepsLeft = b - 1
	mn = Fn4480(m, l3, 0, 8742504, e+96)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto b
di:
	eb = 8952340
	goto dj
dk:
	ec = 8646780
	goto dl
cC:
	ef = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ef == 0 {
		goto dm
	}
	bU = ef
dn:
	bV = *(*int32)(unsafe.Add(a, uint32(be)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(be)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bV+(ms|bU)<<2)))
	if eg == -1 {
		goto W
	}
	bW = eg + bV
	eh = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	if eh == t {
		bY = bW
		goto X
	}
	bf = bW
	bg = eh
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if base.B2i32(bg == 0)|base.B2i32(mt != bU) != 0 {
		goto Y
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	mu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ei != mu {
		goto Y
	}
	m.StepsLeft = b - 1
	mv = Fn18572(m, bg+16, t+16, ei)
	a = m.M
	b = m.StepsLeft
	if mv == 0 {
		bY = bf
		goto X
	}
Y:
	ej = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if ej == -1 {
		goto W
	}
	bX = ej + bV
	ek = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if ek != t {
		bf = bX
		bg = ek
		goto do
	}
	bY = bX
X:
	el = bY
dp:
	if el == 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	mJ = Fn3155(m, ao, 3)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, t)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto l
dm:
	m.StepsLeft = b - 1
	mq = Fn4520(m, t)
	a = m.M
	b = m.StepsLeft
	mr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bU = mr
	goto dn
W:
	el = 0
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = 0
	m.StepsLeft = b - 1
	bZ = Fn4571(m, be, t, e+304)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if bZ != 0 {
		goto dr
	}
ds:
	m.StepsLeft = b - 1
	mD = Fn3155(m, ao, 3)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, t)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = mG + 16
	m.StepsLeft = b - 1
	mH = Fn4480(m, l3, 0, 8934829, e+80)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto b
dr:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mx&128 != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	mA = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	b0 = mA
du:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	base.MemoryCopy(m, b0, e+192, int32(112))
	mC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if mC != 0 {
		goto l
	}
	goto ds
dt:
	m.StepsLeft = b - 1
	my = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	b0 = my
	goto du
cD:
	m.StepsLeft = b - 1
	mN = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	b1 = mN
	goto cE
T:
	mW = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = 0
	m.StepsLeft = b - 1
	em = Fn3195(m, mW+16, 8766836, b4, b4, b4)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	G = base.B2i32(em != 0)
	E = em
	goto cF
cG:
	m.StepsLeft = b - 1
	mZ = Fn5023(m, 8677320)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mZ
	en = -1
	if G == 0 {
		N = en
		goto g
	}
	m.StepsLeft = b - 1
	m1 = Fn3155(m, E, 3)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	N = en
	goto g
s:
	eu = l0 + 36
	m.StepsLeft = b - 1
	Fn4604(m, eu, 11117, e+180)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nu != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	Fn4604(m, eu, 11118, e+180)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nA != 0 {
		goto dw
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if nF&128 != 0 {
		goto dx
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = 0
	m.StepsLeft = b - 1
	v = Fn17373(m, l0, u, e+304)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if v == 0 {
		goto dz
	}
	m.StepsLeft = b - 1
	bi = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = bi
	if bi == 0 {
		goto dA
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = nU
	m.StepsLeft = b - 1
	nV = Fn3165(m, bi, e+172, 8)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if nV == 8 {
		goto dB
	}
dC:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if nZ&64 != 0 {
		goto Z
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(v)))
	ex = n0 - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ex
	if ex != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4966(m, v)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
Z:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = n2 + 16
	m.StepsLeft = b - 1
	n3 = Fn4480(m, l3, 0, 8508291, e - -64)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
m:
	if G != 0 {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	po = Fn3155(m, u, 3)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto b
cH:
	eo = 1
	goto cI
cJ:
	m5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.StepsLeft = b - 1
	m6 = Fn17378(m, bh, m5, l3)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 == 0 {
		goto s
	}
	eq = -1
	if G == 0 {
		N = eq
		goto g
	}
	m.StepsLeft = b - 1
	m8 = Fn3155(m, E, 3)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	N = eq
	goto g
dF:
	m.StepsLeft = b - 1
	nn = Fn17378(m, bh, et, l3)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if nn == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	np = Fn4594(m, b5, F)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto cM
cK:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nd&128 != 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	ng = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	A = ng
dH:
	*(*int32)(unsafe.Add(a, uint32(b6))) = A
	aK = 0
	es = 48
	base.MemoryFill(m, A, aK, es)
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = F
	base.MemoryFill(m, A+52, aK, int32(36))
	*(*int64)(unsafe.Add(a, uint32(A)+97)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+96)) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(A)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = l0
	*(*uint8)(unsafe.Add(a, uint32(A)+105)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(A)+108)) = aK
	ni = 64
	*(*uint16)(unsafe.Add(a, uint32(A)+106)) = uint16(ni)
	et = *(*int32)(unsafe.Add(a, uint32(b6)))
	if et != 0 {
		goto dF
	}
	goto cL
dG:
	m.StepsLeft = b - 1
	ne = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	A = ne
	goto dH
dv:
	if G != 0 {
		goto dI
	}
dJ:
	m.StepsLeft = b - 1
	nx = Fn3155(m, u, 3)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto b
dI:
	m.StepsLeft = b - 1
	nv = Fn3155(m, E, 3)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto dJ
dw:
	if G != 0 {
		goto dK
	}
dL:
	m.StepsLeft = b - 1
	nD = Fn3155(m, u, 3)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	goto b
dK:
	m.StepsLeft = b - 1
	nB = Fn3155(m, E, 3)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto dL
aa:
	m.StepsLeft = b - 1
	eA = Fn5022(m, 1024, 1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oj = Fn3165(m, u, eA, 1024)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, eA)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if G != 0 {
		goto dM
	}
dN:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if eB == 0 {
		goto ab
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eC == 0 {
		goto dO
	}
	m.StepsLeft = b - 1
	oo = Fn4610(m, eC, eB)
	a = m.M
	b = m.StepsLeft
	eD = base.B2i32(oo != 0)
dP:
	if eD != 0 {
		goto ab
	}
	op = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	oq = Fn3155(m, op, 3)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if eE != 0 {
		goto dQ
	}
dR:
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	ox = ow & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(ox)
	bj = 0
	m.StepsLeft = b - 1
	oy = Fn3174(m, u, bj, bj)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if oA&16 != 0 {
		goto t
	}
	oB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = 0
	m.StepsLeft = b - 1
	bk = Fn3195(m, oB+16, 8768800, 26, eH, eH)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bk
	if bk == 0 {
		goto dS
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if eI&1048576 != 0 {
		goto dT
	}
	if eI&2097152 != 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	pi = Fn3181(m, u, bk, -1, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pk = Fn3155(m, u, 3)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	N = bj
	goto g
dx:
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if nG == 0 {
		goto aa
	}
	goto dy
dz:
	nI = *(*int32)(unsafe.Add(a, uint32(e)+304))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = nI
	m.StepsLeft = b - 1
	nJ = Fn4480(m, l3, 0, 8511715, e+16)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	nL = *(*int32)(unsafe.Add(a, uint32(e)+304))
	m.StepsLeft = b - 1
	Fn4966(m, nL)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto m
dA:
	m.StepsLeft = b - 1
	nO = Fn5023(m, 8677221)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = nO
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if nQ&64 != 0 {
		goto m
	}
	nR = *(*int32)(unsafe.Add(a, uint32(v)))
	ev = nR - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ev
	if ev != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4966(m, v)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	goto m
dV:
	L = e - 48
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 81604378624
	n5 = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+35)) = uint8(n5)
	wi = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = wi
	wj = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = wj
	n6 = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(L)+31)) = n6
	*(*int64)(unsafe.Add(a, uint32(L))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = L
	n7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ey = n7 + 8
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ey
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ey
	m.StepsLeft = b - 1
	n8 = Fn17381(m, e+192, e+180)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if oa&64 != 0 {
		goto ac
	}
	ob = *(*int32)(unsafe.Add(a, uint32(v)))
	ez = ob - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4966(m, v)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
ac:
	od = *(*int32)(unsafe.Add(a, uint32(l3)))
	if od == 0 {
		goto aa
	}
	if G != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	og = Fn3155(m, u, 3)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto b
dB:
	ew = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	nX = Fn3165(m, bi, v+16, ew)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX == ew {
		goto dV
	}
	goto dC
dW:
	m.StepsLeft = b - 1
	oe = Fn3155(m, E, 3)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	goto dX
dM:
	m.StepsLeft = b - 1
	om = Fn3155(m, E, 3)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto dN
dO:
	eD = 0
	goto dP
dQ:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eF == 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	os = Fn4610(m, eF, eE)
	a = m.M
	b = m.StepsLeft
	eG = base.B2i32(os != 0)
dZ:
	if eG == 0 {
		goto d0
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto dR
dY:
	eG = 0
	goto dZ
d0:
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	ou = Fn3155(m, ot, 3)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	goto d1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	N = bj
	goto g
dS:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	oD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = oD + 16
	m.StepsLeft = b - 1
	oE = Fn4480(m, l3, 0, 8623368, e+32)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	goto b
dT:
	m.StepsLeft = b - 1
	oG = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = oG
	eJ = e + 304
	m.StepsLeft = b - 1
	Fn722(m, eJ, 8414202, 6, 31)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(oJ)+64)))
	m.StepsLeft = b - 1
	bl = Fn1386(m, 8648909, eJ, oK&1)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(e)+304))
	m.StepsLeft = b - 1
	Fn4600(m, oM)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if bl == 0 {
		goto d2
	}
	m.StepsLeft = b - 1
	Fn1392(m, eK+24, bl)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	oX = Fn3181(m, u, oW, -1, 0)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oZ = Fn1393(m, bl)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1394(m, bl)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	o3 = Fn3155(m, o2, 3)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto t
d2:
	eL = -1
	m.StepsLeft = b - 1
	oO = Fn3181(m, u, eK, eL, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oQ = Fn3155(m, u, 3)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = oS + 16
	m.StepsLeft = b - 1
	oT = Fn4480(m, l3, 4096, 8767348, e+48)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	N = eL
	goto g
dU:
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+64)))
	m.StepsLeft = b - 1
	b7 = Fn1386(m, 8469859, 0, o5&1)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1392(m, o7+24, b7)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	pa = Fn3181(m, u, o9, -1, 0)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pc = Fn1393(m, b7)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1394(m, b7)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	pg = Fn3155(m, pf, 3)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto t
dD:
	m.StepsLeft = b - 1
	pm = Fn3155(m, E, 3)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto dE
y:
	pt = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = 0
	m.StepsLeft = b - 1
	eN = Fn3195(m, pt+16, 8766836, b9, b9, b9)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	o = eN
	q = base.B2i32(eN != 0)
	goto ay
az:
	m.StepsLeft = b - 1
	pw = Fn5023(m, 8677320)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = pw
	if q == 0 {
		z = D
		goto c
	}
	m.StepsLeft = b - 1
	py = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	z = D
	goto c
d3:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e4 + 23
	goto i
aA:
	aL = l1 + 16
	pA = 12262576
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eO = 18
	if uint32(bm) < uint32(eO) {
		goto d4
	}
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[165]))))
	eR = base.I32_extend8_s(eQ)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[120]))))
	eT = base.I32_extend8_s(eS)
	m.StepsLeft = b - 1
	aM = Fn18571(m, aL, eT, bm)
	a = m.M
	b = m.StepsLeft
	if eQ != eS {
		goto d5
	}
	ap = 0
d6:
	if uint32(aM) < uint32(ap) {
		goto d7
	}
	eU = ap
d8:
	if aM != 0 {
		goto d9
	}
	eV = ap
ea:
	if ap != 0 {
		goto eb
	}
	eW = aM
ec:
	ca = aL + bm - eO
	pC = 12262593
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[120]))))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[165]))))
	aN = aM
	aO = ap
	O = eW
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 0
	if base.B2i32(O == eY)|base.B2i32(uint32(ca) < uint32(O)) != 0 {
		e3 = eY
		goto ad
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+17))))
	if base.B2i32(eZ != pD)&base.B2i32(eZ != pE) == 0 {
		goto ee
	}
ef:
	if aN == O {
		goto eg
	}
	aq = aN
eh:
	if aO == O {
		goto ei
	}
	ar = aO
ej:
	if uint32(aq) < uint32(ar) {
		goto ek
	}
	e0 = ar
el:
	if aq != 0 {
		goto em
	}
	e1 = ar
en:
	if ar != 0 {
		goto eo
	}
	e2 = aq
ep:
	aN = aq
	aO = ar
	O = e2
	goto ed
ae:
	if cb == 0 {
		goto eq
	}
	pS = int32(*(*uint16)(unsafe.Add(a, _consts[167])))
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(pS)
	pT = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = pT
	e4 = cb - aL
	e5 = e4 + 18
	m.StepsLeft = b - 1
	pU = Fn3165(m, f, aL, e5)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if pU == e5 {
		goto er
	}
es:
	if q != 0 {
		goto et
	}
eu:
	m.StepsLeft = b - 1
	p0 = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = p2 + 16
	m.StepsLeft = b - 1
	p3 = Fn4480(m, l3, 0, 8933633, c+256)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	z = D
	goto c
ad:
	cb = e3
	goto ae
d4:
	e3 = 0
	goto ad
d5:
	m.StepsLeft = b - 1
	pB = Fn18571(m, aL, eR, bm)
	a = m.M
	b = m.StepsLeft
	ap = pB
	goto d6
d7:
	eU = aM
	goto d8
d9:
	eV = eU
	goto ea
eb:
	eW = eV
	goto ec
ev:
	cb = O
	goto ae
ee:
	aP = 1
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pC) <= uint32(pA+aP) {
		goto ev
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[177]))))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(pF)+uint32(_consts[120]))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(aP+O))))
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(pH)+uint32(_consts[120]))))
	if pG == pI {
		aP = aP + 1
		goto ew
	}
	goto ef
eg:
	m.StepsLeft = b - 1
	pJ = Fn18571(m, aN+1, eT, ca-aN)
	a = m.M
	b = m.StepsLeft
	aq = pJ
	goto eh
ei:
	m.StepsLeft = b - 1
	pK = Fn18571(m, aO+1, eR, ca-aO)
	a = m.M
	b = m.StepsLeft
	ar = pK
	goto ej
ek:
	e0 = aq
	goto el
em:
	e1 = e0
	goto en
eo:
	e2 = e1
	goto ep
eq:
	if q != 0 {
		goto ex
	}
ey:
	m.StepsLeft = b - 1
	pN = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = pP + 16
	m.StepsLeft = b - 1
	pQ = Fn4480(m, l3, 0, 8909582, c)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	z = D
	goto c
ex:
	m.StepsLeft = b - 1
	pL = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto ey
er:
	m.StepsLeft = b - 1
	pW = Fn3165(m, f, c+368, 5)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if pW == 5 {
		goto d3
	}
	goto es
et:
	m.StepsLeft = b - 1
	pY = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto eu
ez:
	m.StepsLeft = b - 1
	Fn4966(m, aQ)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	z = D
	goto c
aD:
	m.StepsLeft = b - 1
	Fn4966(m, as)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	goto i
z:
	if q != 0 {
		goto eA
	}
eB:
	m.StepsLeft = b - 1
	qf = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	qh = *(*int32)(unsafe.Add(a, uint32(l0)))
	fa = qh + 16
	if aQ == 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = fa
	m.StepsLeft = b - 1
	qk = Fn4480(m, l3, 0, 8933684, c+288)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if fb&64 != 0 {
		z = D
		goto c
	}
	if fb&128 == 0 {
		goto ez
	}
	m.StepsLeft = b - 1
	Fn18598(m, aQ)
	a = m.M
	b = m.StepsLeft
	z = D
	goto c
eD:
	m.StepsLeft = b - 1
	p9 = Fn3181(m, o, f, e6, c+368)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	qc = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if qb == qc {
		goto i
	}
	aQ = 0
	goto z
aB:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if p5&8 == 0 {
		goto eD
	}
	goto aC
eA:
	m.StepsLeft = b - 1
	qd = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = fa
	m.StepsLeft = b - 1
	qi = Fn4480(m, l3, 0, 8933480, c+272)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	z = D
	goto c
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	m.StepsLeft = b - 1
	qq = Fn5047(m, c+344, bn, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	if bn != 0 {
		goto eE
	}
eF:
	qt = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(qt)+12)) = bn
	goto A
eE:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+344))
	qs = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	fd = 16
	base.MemoryCopy(m, fc+qs+fd, ce+fd, bn)
	goto eF
eG:
	m.StepsLeft = b - 1
	vF = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	vH = *(*int32)(unsafe.Add(a, uint32(h)+48))
	vI = *(*int32)(unsafe.Add(a, uint32(l0)))
	gn = 16
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = vI + gn
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = vH + gn
	m.StepsLeft = b - 1
	vJ = Fn4480(m, l3, 0, cu, c+240)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	cv = bw
	goto B
u:
	goto eG
h:
	gm = 24
	bo = bo + gm
	cf = cf - gm
	y = Z
	aR = aa
	H = ab
	aS = ac
	aT = ad
	goto aF
af:
	cp = 1
	aY = aR + cp
	aZ = aT | int32(uint32(qI&8)>>3)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(w)+106)))
	a0 = f7 + aS + f8 + int32(uint32(cq)>>3)&cp + 28
	cr = 0
	if base.B2i32(cq&8 == cr)&(base.B2i32(o == cr)|int32(uint32(cq&2)>>(uint(cp)%32))) == cr {
		goto eH
	}
	m.StepsLeft = b - 1
	ux = Fn17345(m, w, 0)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	if ux != 0 {
		h = w
		goto ag
	}
	m.StepsLeft = b - 1
	f9 = Fn17369(m, l0, w, l3)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	if f9 != 0 {
		h = f9
		goto ag
	}
	uA = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4966(m, uA)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	Z = y
	aa = aY
	ab = H
	ac = a0
	ad = aZ
	goto h
ah:
	uv = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	f7 = f6
	f8 = uv
	goto af
aG:
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(bo+8))))
	if qC == 0 {
		Z = y
		aa = aR
		ab = H
		ac = aS
		ad = aT
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(bo)))
	fe = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if fe != 0 {
		goto eI
	}
eJ:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+106)))
	if qF&20 != 0 {
		Z = y
		aa = aR
		ab = H
		ac = aS
		ad = aT
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(w)+48))
	qG = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	m.StepsLeft = b - 1
	Fn17367(m, l0, ff+16, qG)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+106)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+40))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+32)))
	if qJ != 0 {
		goto eK
	}
	ch = cg
eL:
	qR = *(*int32)(unsafe.Add(a, uint32(w)+48))
	fh = *(*int32)(unsafe.Add(a, uint32(qR)+12))
	if ch != 0 {
		f5 = ch
		f6 = fh
		goto ah
	}
	f7 = fh
	f8 = 0
	goto af
eI:
	m.StepsLeft = b - 1
	qD = Fn3155(m, fe, 3)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = 0
	goto eJ
eK:
	if cg != 0 {
		goto eM
	}
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 0
	m.StepsLeft = b - 1
	qM = Fn1922(m)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = qM
	m.StepsLeft = b - 1
	Fn1914(m, c+368, w+24, c+356)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn1923(m, qP)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = fg
	ch = fg
	goto eL
eM:
	qK = *(*int32)(unsafe.Add(a, uint32(w)+48))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+12))
	f5 = cg
	f6 = qL
	goto ah
aH:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fi
	ci = fi
	goto aI
aJ:
	qT = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = qT
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = fm + 19
	fo = 1
	goto aM
aN:
	fp = 16
	goto aO
eN:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp
	fr = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fr != 0 {
		goto eO
	}
	fs = 0
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = fs
	m.StepsLeft = b - 1
	q8 = Fn3165(m, f, c+400, 4)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	if q8 == 4 {
		goto eQ
	}
eR:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if aU != 0 {
		goto eS
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 0
	if q != 0 {
		goto eU
	}
eV:
	m.StepsLeft = b - 1
	rh = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp
	rj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = rj + 16
	m.StepsLeft = b - 1
	rk = Fn4480(m, l3, 0, 8934190, c+176)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	goto e
aP:
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	qY = Fn3165(m, f, qX, fq)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if qY == fq {
		goto eN
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	q0 = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	goto aS
eO:
	q7 = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	fs = q7
	goto eP
v:
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 0
	rp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ck = rp * 24
	br = rq
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck != 0 {
		goto eX
	}
	if fo == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	r3 = Fn3165(m, f, c+400, 1)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	if r3 == 1 {
		goto ai
	}
	if q != 0 {
		goto eY
	}
eZ:
	m.StepsLeft = b - 1
	r7 = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r9 = Fn5023(m, 8644912)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r9
	goto e
aj:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	if rm&64 != 0 {
		goto ak
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aV)))
	fv = rn - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fv
	if fv != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4966(m, aV)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	goto v
e0:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fu == 0 {
		goto v
	}
	aV = fu
	goto aj
eQ:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if bq == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if cj == 0 {
		aV = bq
		goto aj
	}
	m.StepsLeft = b - 1
	ra = Fn3165(m, f, bq+16, cj)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if ra == cj {
		goto e0
	}
	goto eR
eS:
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if rc&64 != 0 {
		goto al
	}
	rd = *(*int32)(unsafe.Add(a, uint32(aU)))
	ft = rd - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ft
	if ft != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4966(m, aU)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	goto eT
eU:
	m.StepsLeft = b - 1
	rf = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	goto eV
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = fB
	m.StepsLeft = b - 1
	ut = Fn4480(m, l3, 0, 8934074, c+144)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	goto e
eX:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(br+8))))
	if rr == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(br)))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(B)+106)))
	if fw&20 != 0 {
		goto n
	}
	rs = *(*int32)(unsafe.Add(a, uint32(B)+48))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = rt + int32(uint32(fw)>>3)&1
	m.StepsLeft = b - 1
	ru = Fn3165(m, f, c+368, 4)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	if ru != 4 {
		goto am
	}
	fx = *(*int32)(unsafe.Add(a, uint32(B)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	m.StepsLeft = b - 1
	rw = Fn3165(m, f, fx+16, fy)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	if rw != fy {
		goto am
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(B)+106)))
	if ry&8 == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	rz = Fn3165(m, f, 8899711, 1)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	if rz == 1 {
		goto an
	}
am:
	if q != 0 {
		goto e2
	}
e3:
	m.StepsLeft = b - 1
	rD = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = 16
	fA = rF + fz
	rG = *(*int32)(unsafe.Add(a, uint32(B)+48))
	fB = rG + fz
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+106)))
	if rH&8 == 0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fB
	m.StepsLeft = b - 1
	rI = Fn4480(m, l3, 0, 8933925, c+160)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto e
n:
	fF = 24
	ck = ck - fF
	br = br + fF
	goto eW
an:
	rK = m.G0
	aW = rK - 16
	m.G0 = aW
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 0
	gu = 1000000000
	m.StepsLeft = b - 1
	rL = Fn18408(m, 0, gu, aW+8)
	a = m.M
	b = m.StepsLeft
	wk = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	wl = base.I64_div_u_s(wk, gu)
	m.G0 = aW + 16
	rM = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*uint32)(unsafe.Add(a, uint32(c)+372)) = uint32(wl)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	rP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = rP
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = rO
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = rN
	aX = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if aX != 0 {
		goto e4
	}
	fC = 0
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = fC
	m.StepsLeft = b - 1
	rR = Fn3165(m, f, c+368, 24)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	if rR == 24 {
		goto e6
	}
e7:
	if q != 0 {
		goto e8
	}
e9:
	m.StepsLeft = b - 1
	rX = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(B)+48))
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fE = 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = r0 + fE
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = rZ + fE
	m.StepsLeft = b - 1
	r1 = Fn4480(m, l3, 0, 8933997, c+128)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto e
e2:
	m.StepsLeft = b - 1
	rB = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	goto e3
e4:
	rQ = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	fC = rQ
	goto e5
e6:
	if aX == 0 {
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m.StepsLeft = b - 1
	rT = Fn3165(m, f, aX+16, fD)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if rT == fD {
		goto n
	}
	goto e7
e8:
	m.StepsLeft = b - 1
	rV = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	goto e9
ai:
	sb = *(*int32)(unsafe.Add(a, uint32(f)+104))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bs = sd
	cl = sc * 24
	at = sb
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl != 0 {
		goto fb
	}
	if y != 0 {
		goto fc
	}
fd:
	fK = 0
	m.StepsLeft = b - 1
	sE = Fn3174(m, f, fK, fK)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if fL != 0 {
		goto fe
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 0
	m.StepsLeft = b - 1
	P = Fn17373(m, l0, f, c+340)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if P == 0 {
		goto fg
	}
	sR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	sS = Fn3165(m, f, P+16, sR)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if uint32(sU-16) <= 2 {
		goto fh
	}
fi:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if sY&64 != 0 {
		goto ao
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(P)))
	fM = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = fM
	if fM != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn4966(m, P)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
ao:
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = s1
	m.StepsLeft = b - 1
	s2 = Fn3165(m, f, c+320, 4)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s4 = Fn3165(m, f, 8830855, 4)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if fN == 0 {
		goto ap
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if fO == 0 {
		goto fj
	}
	m.StepsLeft = b - 1
	s6 = Fn4610(m, fO, fN)
	a = m.M
	b = m.StepsLeft
	fP = base.B2i32(s6 != 0)
fk:
	if fP != 0 {
		goto ap
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	s8 = Fn3155(m, s7, 3)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
ap:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if fQ != 0 {
		goto fl
	}
fm:
	if q != 0 {
		goto fn
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = qo
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	th = tg & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(th)
	fT = 0
	m.StepsLeft = b - 1
	ti = Fn3174(m, f, fT, fT)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if tk&16 != 0 {
		goto w
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l0)))
	fU = 0
	m.StepsLeft = b - 1
	bt = Fn3195(m, tl+16, 8768800, 26, fU, fU)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bt
	if bt == 0 {
		goto fp
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fV&1048576 != 0 {
		goto fq
	}
	if fV&2097152 != 0 {
		goto fr
	}
	m.StepsLeft = b - 1
	tZ = Fn3181(m, f, bt, -1, 0)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t1 = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	fX = t3
fs:
	fY = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	t5 = Fn3174(m, fX, t4, fY)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	if t5 != -1 {
		z = fY
		goto c
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t7 + 16
	m.StepsLeft = b - 1
	t8 = Fn4480(m, l3, 0, 8933723, c+48)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	goto f
eY:
	m.StepsLeft = b - 1
	r5 = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	goto eZ
o:
	f4 = 24
	bs = bs + f4
	cl = cl - f4
	at = bv
	goto fa
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = at
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	ua = Fn3181(m, fZ, f, f0, c+364)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	if ua == -1 {
		goto ft
	}
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(p)+106)))
	ul = uk & 65533
	*(*uint16)(unsafe.Add(a, uint32(p)+106)) = uint16(ul)
	um = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if um != 0 {
		goto fu
	}
fv:
	f3 = at + f0
	un = *(*int32)(unsafe.Add(a, uint32(p)+72))
	switch un - 1 {
	case 0:
		goto ar
	case 1:
		goto fw
	default:
		bv = f3
		goto o
	}
fb:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(bs+8))))
	if se == 0 {
		bv = at
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+106)))
	if sf&28 != 0 {
		bv = at
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if cm != 0 {
		goto fx
	}
	m.StepsLeft = b - 1
	fG = Fn17345(m, p, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	fH = 0
	m.StepsLeft = b - 1
	sk = Fn17350(m, p, fH, fH)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if sk == -1 {
		goto fy
	}
	if fG != 0 {
		fZ = fG
		goto aq
	}
	if q != 0 {
		goto fz
	}
fA:
	m.StepsLeft = b - 1
	sw = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	sy = *(*int32)(unsafe.Add(a, uint32(p)+48))
	sz = *(*int32)(unsafe.Add(a, uint32(l0)))
	fJ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = sz + fJ
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = sy + fJ
	m.StepsLeft = b - 1
	sA = Fn4480(m, l3, 0, 8933777, c+96)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	goto e
fx:
	sg = *(*int32)(unsafe.Add(a, uint32(p)+60))
	m.StepsLeft = b - 1
	sh = Fn3174(m, cm, sg, 0)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	fZ = cm
	goto aq
fy:
	if q != 0 {
		goto fB
	}
fC:
	m.StepsLeft = b - 1
	so = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	sq = *(*int32)(unsafe.Add(a, uint32(p)+48))
	sr = *(*int32)(unsafe.Add(a, uint32(l0)))
	fI = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = sr + fI
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = sq + fI
	m.StepsLeft = b - 1
	ss = Fn4480(m, l3, 0, 8933777, c+80)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	goto e
fB:
	m.StepsLeft = b - 1
	sm = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	goto fC
fz:
	m.StepsLeft = b - 1
	su = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	goto fA
fc:
	m.StepsLeft = b - 1
	sC = Fn3155(m, y, 3)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn4966(m, fL)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 0
	goto ff
fg:
	sI = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = sI
	m.StepsLeft = b - 1
	sJ = Fn4480(m, l3, 0, 8512614, c+16)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	sL = *(*int32)(unsafe.Add(a, uint32(c)+340))
	m.StepsLeft = b - 1
	Fn4966(m, sL)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	if q != 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	sP = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	goto f
fD:
	m.StepsLeft = b - 1
	sN = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	goto fE
fh:
	sV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = sV
	m.StepsLeft = b - 1
	sW = Fn3165(m, f, c+320, 4)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	goto fi
fj:
	fP = 0
	goto fk
fl:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if fR == 0 {
		goto fF
	}
	m.StepsLeft = b - 1
	ta = Fn4610(m, fR, fQ)
	a = m.M
	b = m.StepsLeft
	fS = base.B2i32(ta != 0)
fG:
	if fS == 0 {
		goto fH
	}
fI:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto fm
fF:
	fS = 0
	goto fG
fH:
	tb = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	tc = Fn3155(m, tb, 3)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	goto fI
fn:
	m.StepsLeft = b - 1
	te = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	goto fo
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f
	fX = f
	goto fs
fp:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f
	tn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = tn + 16
	m.StepsLeft = b - 1
	to = Fn4480(m, l3, 4096, 8623368, c+32)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	goto f
fq:
	m.StepsLeft = b - 1
	tq = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = tq
	fW = c + 320
	m.StepsLeft = b - 1
	Fn722(m, fW, 8414202, 6, 31)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(tt)+64)))
	m.StepsLeft = b - 1
	bu = Fn1386(m, 8648909, fW, tu&1)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	tw = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4600(m, tw)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if bu == 0 {
		goto fJ
	}
	tB = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1392(m, tB+24, bu)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tE = Fn3181(m, f, tD, -1, 0)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tG = Fn1393(m, bu)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1394(m, bu)
	a = m.M
	b = m.StepsLeft
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tK = Fn3155(m, tJ, 3)
	a = m.M
	b = m.StepsLeft
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	goto w
fJ:
	ty = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ty + 16
	m.StepsLeft = b - 1
	tz = Fn4480(m, l3, 4096, 8767348, c - -64)
	a = m.M
	b = m.StepsLeft
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	goto f
fr:
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+64)))
	m.StepsLeft = b - 1
	cn = Fn1386(m, 8469859, 0, tM&1)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1392(m, tO+24, cn)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tR = Fn3181(m, f, tQ, -1, 0)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tT = Fn1393(m, cn)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1394(m, cn)
	a = m.M
	b = m.StepsLeft
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tX = Fn3155(m, tW, 3)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	goto w
ft:
	if q != 0 {
		goto fK
	}
fL:
	m.StepsLeft = b - 1
	ue = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	ug = *(*int32)(unsafe.Add(a, uint32(p)+48))
	uh = *(*int32)(unsafe.Add(a, uint32(l0)))
	f1 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = uh + f1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ug + f1
	m.StepsLeft = b - 1
	ui = Fn4480(m, l3, 0, 8933578, c+112)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	goto e
fK:
	m.StepsLeft = b - 1
	uc = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	goto fL
fu:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = f2
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = f2
	goto fv
ar:
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 0
	bv = f3
	goto o
fw:
	uo = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if uo != 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)+64))
	up = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if co == up {
		goto x
	}
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if co == uq {
		goto x
	}
	m.StepsLeft = b - 1
	ur = Fn3155(m, co, 3)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = 0
	goto ar
eH:
	uw = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if uw != 1 {
		Z = y
		aa = aY
		ab = H
		ac = a0
		ad = aZ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = 0
	Z = y
	aa = aY
	ab = H
	ac = a0
	ad = aZ
	goto h
ag:
	m.StepsLeft = b - 1
	cs = Fn17345(m, h, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uD = Fn17350(m, h, 0, 1)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if uD == -1 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = -1
	uN = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	uO = Fn2862(m, c+360, cs, uN)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = uQ ^ -1
	uR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+106)))
	uS = uR | 1
	*(*uint16)(unsafe.Add(a, uint32(h)+106)) = uint16(uS)
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uT&240 == 0 {
		goto fN
	}
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	gb = uV & 61440
	if gb == 8192 {
		goto fO
	}
	gc = 0
fP:
	if gb == 4096 {
		goto fQ
	}
	gd = gc
fR:
	ge = 0
	m.StepsLeft = b - 1
	Y = Fn1386(m, gd, ge, ge)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	if Y == 0 {
		goto fS
	}
	if y != 0 {
		goto fT
	}
	m.StepsLeft = b - 1
	ct = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ct
	if ct != 0 {
		bw = ct
		goto as
	}
	m.StepsLeft = b - 1
	Fn1389(m, Y)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u8 = Fn5023(m, 8677320)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u8
	if q != 0 {
		goto fU
	}
fV:
	cv = f
	goto B
fM:
	if q != 0 {
		goto fW
	}
fX:
	m.StepsLeft = b - 1
	uH = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(h)+48))
	uK = *(*int32)(unsafe.Add(a, uint32(l0)))
	ga = 16
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = uK + ga
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = uJ + ga
	m.StepsLeft = b - 1
	uL = Fn4480(m, l3, 0, 8933777, c+208)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	goto f
fW:
	m.StepsLeft = b - 1
	uF = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto fX
fN:
	uU = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = uU
	Z = y
	aa = aY
	ab = H
	ac = a0
	ad = aZ
	goto h
fO:
	gc = 8469859
	goto fP
fQ:
	gd = 8648909
	goto fR
fS:
	if q != 0 {
		goto fY
	}
fZ:
	m.StepsLeft = b - 1
	uZ = Fn3155(m, f, 3)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u2 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	u3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gf = 16
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = u3 + gf
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = u2 + gf
	if u1&4096 != 0 {
		goto f0
	}
	gg = 8879023
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = gg
	m.StepsLeft = b - 1
	u4 = Fn4480(m, l3, 0, 8933529, c+224)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	goto f
fY:
	m.StepsLeft = b - 1
	uX = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	goto fZ
f0:
	gg = 8546075
	goto f1
as:
	vc = *(*int32)(unsafe.Add(a, uint32(bw)+104))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = vc
	m.StepsLeft = b - 1
	vd = Fn3172(m, cs)
	a = m.M
	b = m.StepsLeft
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	gh = 0
	m.StepsLeft = b - 1
	vf = Fn17350(m, h, gh, gh)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	if vf == -1 {
		goto f2
	}
	vi = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	Fn1392(m, vi+24, Y)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	vk = *(*int32)(unsafe.Add(a, uint32(h)+68))
	vl = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	vm = Fn3181(m, cs, vk, vl, 0)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	if vm == 0 {
		goto f3
	}
	m.StepsLeft = b - 1
	Fn1394(m, Y)
	a = m.M
	b = m.StepsLeft
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	gj = 8933843
	if q == 0 {
		cu = gj
		goto u
	}
	gk = gj
f4:
	m.StepsLeft = b - 1
	vp = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	cu = gk
	goto u
fT:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = y
	bw = y
	goto as
fU:
	m.StepsLeft = b - 1
	va = Fn3155(m, o, 3)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	goto fV
f3:
	m.StepsLeft = b - 1
	vr = Fn1393(m, Y)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	vt = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	vu = Fn3172(m, vt)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1394(m, Y)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	vx = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	vy = Fn3174(m, vx, 0, 2)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	vA = *(*int32)(unsafe.Add(a, uint32(h)+68))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+104))
	gl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = gl
	vC = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = vB - vC
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(h)+106)))
	vE = vD | 2
	*(*uint16)(unsafe.Add(a, uint32(h)+106)) = uint16(vE)
	Z = bw
	aa = aY
	ab = gl&61440 | H
	ac = a0
	ad = aZ
	goto h
f2:
	m.StepsLeft = b - 1
	Fn1389(m, Y)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	gi = 8933777
	if q != 0 {
		gk = gi
		goto f4
	}
	cu = gi
	goto u
}
