//go:build !arm64 && !amd64

package p6

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p0"
	"math"
	"unsafe"
)

func Fn1365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Ov, q, dF, Ow, Ox, Oy, c, Oz, e6, OA, e7, OB, u4, e8, OC int32
	var ld, cc, u5, u6, u7, u8, le, u9, va, vb, lf, vc, vd, OD, dG, j int32
	var OE, OF, OG, ve, lg, v, n, vf, vg, w, lh, vh, OH, li, vi, vj int32
	var dH, OI, lj, dI, OJ, vk, lk, e9, dJ, ll, vl, OK, lm, vm, vn, dK int32
	var OL, ln, dL, OM, vo, lo, lp, vp, ON, lq, vq, vr, dM, OO, lr, dN int32
	var OP, vs, ls, lt, vt, OQ, lu, vu, vv, dO, OR, lv, dP, OS, vw, lw int32
	var lx, vx, OT, ly, vy, vz, dQ, OU, lz, dR, OV, vA, lA, lB, vB, OW int32
	var lC, vC, vD, dS, OX, lD, dT, OY, vE, lE, C, dU, vF, vG, lF, OZ int32
	var vH, fa, vI, O0, O1, vJ, vK, vL, vM, vN, O2, O3, O4, O5, fb, O6 int32
	var O7, O8, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj, Pk, Pl, Pm int32
	var Pn, dV, cd, fc, vO, aB, lG, vP, Po, lH, vQ, vR, dW, Pp, lI, dX int32
	var Pq, vS, lJ, fd, ce, dY, dZ, lK, vT, Pr, lL, vU, vV, d0, Ps, lM int32
	var d1, Pt, vW, lN, Pu, Pv, fe, cf, d2, ff, vX, fg, lO, vY, fh, vZ int32
	var v0, fi, lP, v1, fj, v2, fk, lQ, v3, v4, fl, v5, v6, aC, bA, d3 int32
	var bB, Pw, fm, lR, fn, lS, v7, lT, v8, v9, lU, fo, fp, fq, cg, ch int32
	var ci, fr, wa, fs, wb, lV, wc, wd, we, ft, fu, Px, wf, Py, wg, wh int32
	var wi, wj, lW, wk, wl, wm, lX, wn, wo, Pz, PA, D, u, d4, wp, wq int32
	var lY, PB, wr, fv, ws, PC, PD, wt, wu, wv, ww, wx, PE, PF, PG, PH int32
	var fw, PI, PJ, PK, PL, PM, PN, PO, PP, PQ, PR, PS, PT, PU, PV, PW int32
	var PX, PY, PZ, d5, wy, lZ, wz, P0, l2, wA, wB, d6, P1, l3, d7, P2 int32
	var wC, l4, fx, d8, l5, wD, P3, l6, wE, wF, d9, P4, l7, ea, P5, wG int32
	var l8, wH, P6, l9, wI, P7, ma, wJ, wK, eb, P8, mb, ec, P9, wL, mc int32
	var Qa, md, wM, Qb, me, wN, wO, ed, Qc, mf, ee, Qd, wP, mg, fy, ef int32
	var mh, wQ, Qe, mi, wR, wS, eg, Qf, mj, eh, Qg, wT, mk, ml, wU, Qh int32
	var mm, wV, wW, ei, Qi, mn, ej, Qj, wX, mo, wY, E, ek, wZ, w0, mp int32
	var Qk, w1, fz, w2, Ql, Qm, w3, w4, w5, w6, w7, Qn, Qo, Qp, Qq, fA int32
	var Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz, QA, QB, QC, QD, QE, QF, QG int32
	var QH, QI, QJ, QK, QL, mq, mr, ms, QM, w8, QN, QO, QP, mt, mu, mv int32
	var QQ, w9, QR, QS, QT, mw, mx, my, QU, xa, QV, QW, QX, mz, mA, mB int32
	var QY, xb, QZ, Q0, Q1, mC, mD, mE, Q2, xc, Q3, mF, mG, mH, Q4, xd int32
	var Q5, xe, xf, xg, xh, mI, xi, xj, xk, mJ, xl, xm, Q6, el, em, Q7 int32
	var xn, Q8, Q9, H, Ra, Rb, d, xo, xp, xq, Rc, mK, xr, en, xs, xt int32
	var mL, fB, mM, mN, xu, xv, mO, xw, xx, xy, xz, xA, xB, Rd, xC, Re int32
	var xD, xE, xF, xG, mP, aw, xH, Rf, Rg, aD, mQ, Rh, Ri, mR, mS, xI int32
	var Rj, xJ, xK, xL, mT, mU, Rk, mV, xM, fC, xN, Rl, fD, Rm, fE, Rn int32
	var xO, fF, Ro, mW, cj, xP, xQ, xR, xS, mX, xT, xU, xV, mY, xW, xX int32
	var Rp, eo, h, xY, xZ, Rq, Rr, mZ, x0, m0, m1, F, m2, m3, m4, x1 int32
	var r, x2, fG, fH, Rs, O, m5, m6, m7, x, fI, m8, x3, bC, x4, ck int32
	var aE, x5, fJ, m9, fK, x6, x7, na, x8, fL, nb, x9, nc, ya, fM, nd int32
	var fN, ne, yb, bD, yc, cl, aF, yd, fO, nf, fP, ye, yf, ng, yg, fQ int32
	var nh, yh, ni, yi, fR, nj, k, fS, nk, yj, bE, yk, cm, aG, yl, fT int32
	var nl, fU, ym, yn, nm, yo, fV, nn, yp, no, yq, fW, np, fX, nq, yr int32
	var bF, ys, cn, aH, yt, fY, nr, fZ, yu, yv, ns, yw, f0, nt, yx, nu int32
	var yy, f1, nv, f2, nw, yz, bG, yA, co, aI, yB, f3, nx, f4, yC, yD int32
	var ny, yE, f5, nz, yF, nA, yG, f6, nB, cp, cq, f, nC, f7, yH, yI int32
	var yJ, ep, bH, f8, Y, f9, nD, yK, bI, yL, cr, aJ, yM, ga, nE, gb int32
	var yN, yO, nF, yP, gc, nG, yQ, nH, yR, gd, nI, Z, ge, nJ, yS, bJ int32
	var yT, cs, aK, yU, gf, nK, gg, yV, yW, nL, yX, gh, nM, yY, nN, yZ int32
	var gi, nO, gj, gk, aa, gl, nP, y0, bK, y1, ct, aL, y2, gm, nQ, gn int32
	var y3, y4, nR, y5, gp, nS, y6, nT, y7, gq, nU, ab, gr, nV, y8, bL int32
	var y9, cu, aM, za, gs, nW, gt, zb, zc, nX, zd, gu, nY, ze, nZ, zf int32
	var gv, n0, bM, n1, gw, zg, zh, zi, eq, n2, ac, gx, n3, zj, bN, zk int32
	var cv, aN, zl, gy, n4, gz, zm, zn, n5, zo, gA, n6, zp, n7, zq, gB int32
	var n8, bO, cw, n9, gC, zr, zs, zt, er, Rt, Ru, oa, zu, J, es, gD int32
	var zv, ob, Rv, ad, gE, oc, zw, bP, zx, cx, aO, zy, gF, od, gG, zz int32
	var zA, oe, zB, gH, of, zC, og, zD, gI, oh, bQ, oi, gJ, zE, zF, zG int32
	var et, cy, aP, Rw, zH, Rx, zI, ae, gK, oj, zJ, bR, zK, cz, aQ, zL int32
	var gL, ok, gM, zM, zN, ol, zO, gN, om, zP, on, zQ, gO, oo, gP, af int32
	var gQ, op, zR, bS, zS, cA, aR, zT, gR, oq, gS, zU, zV, or, zW, gT int32
	var os, zX, ot, zY, gU, ou, ag, gV, ov, zZ, bT, z0, cB, aS, z1, gW int32
	var ow, gX, z2, z3, ox, z4, gY, oy, z5, oz, z6, gZ, oA, ah, g0, oB int32
	var z7, bU, z8, cC, aT, z9, g1, oC, g2, Aa, Ab, oD, Ac, g3, oE, Ad int32
	var oF, Ae, g4, oG, g5, ai, g6, oH, Af, bV, Ag, cD, aU, Ah, g7, oI int32
	var g8, Ai, Aj, oJ, Ak, g9, oK, Al, oL, Am, ha, oM, aj, hb, oN, An int32
	var bW, Ao, cE, aV, Ap, hc, oO, hd, Aq, Ar, oP, As, he, oQ, At, oR int32
	var Au, hf, oS, bX, oT, hg, Av, Aw, Ax, eu, Ay, oU, Az, Ry, AA, oV int32
	var AB, AC, Rz, hh, AD, AE, oW, ev, AF, RA, AG, oX, oY, RB, AH, AI int32
	var AJ, RC, RD, RE, hi, oZ, hj, o0, o1, o2, RF, RG, RH, RI, hk, hl int32
	var o3, AK, AL, RJ, AM, RK, RL, RM, hm, hn, o4, AN, AO, RN, AP, RO int32
	var RP, RQ, ho, o5, hp, o6, o7, o8, RR, RS, RT, RU, hq, hr, o9, AQ int32
	var AR, RV, AS, RW, RX, RY, hs, ht, pa, AT, AU, RZ, AV, R0, R1, R2 int32
	var hu, pb, hv, pc, pd, pe, R3, R4, R5, R6, hw, hx, pf, AW, AX, R7 int32
	var AY, R8, R9, Sa, hy, hz, pg, AZ, A0, Sb, A1, Sc, Sd, Se, hA, ph int32
	var hB, pi, pj, pk, Sf, Sg, Sh, Si, hC, hD, pl, A2, A3, Sj, A4, Sk int32
	var Sl, Sm, hE, hF, pm, A5, A6, Sn, A7, So, Sp, Sq, hG, pn, hH, po int32
	var pp, pq, Sr, Ss, St, Su, hI, hJ, pr, A8, A9, Sv, Ba, Sw, Sx, Sy int32
	var hK, hL, ps, Bb, Bc, Sz, Bd, SA, SB, SC, hM, pt, hN, pu, pv, pw int32
	var SD, SE, SF, SG, hO, hP, px, Be, Bf, SH, Bg, SI, SJ, SK, hQ, hR int32
	var py, Bh, Bi, SL, Bj, SM, SN, SO, hS, pz, hT, pA, pB, pC, SP, SQ int32
	var SR, SS, hU, hV, pD, Bk, Bl, ST, Bm, SU, SV, SW, hW, hX, pE, Bn int32
	var Bo, SX, Bp, SY, hY, hZ, pF, Bq, Br, SZ, Bs, Bt, S0, pG, aW, pH int32
	var h0, Bu, Bv, Bw, ew, Bx, S1, By, S2, S3, pI, S4, S5, h1, S6, h2 int32
	var S7, Bz, h3, S8, pJ, cF, BA, BB, BC, BD, pK, BE, BF, BG, pL, BH int32
	var BI, S9, ex, cG, ey, Ta, BJ, Tb, Tc, Td, I, Te, Tf, e, BK, BL int32
	var BM, Tg, pM, BN, ez, BO, BP, pN, h4, pO, pP, BQ, BR, pQ, BS, BT int32
	var BU, BV, BW, BX, Th, BY, Ti, BZ, B0, B1, B2, ax, pR, B3, Tj, Tk int32
	var aX, pS, Tl, Tm, pT, pU, B4, Tn, B5, B6, B7, pV, pW, To, pX, B8 int32
	var h5, B9, Tp, h6, Tq, h7, Tr, Ca, h8, Ts, pY, cH, Cb, Cc, Cd, Ce int32
	var pZ, Cf, Cg, Ch, p0, Ci, Cj, Tt, eA, i, Ck, Cl, Tu, Tv, p1, Cm int32
	var p2, p3, G, p4, p5, p6, Cn, s, Co, h9, ia, Tw, P, p7, p8, p9 int32
	var y, ib, ic, Cp, cI, qa, Cq, Tx, qb, cJ, aY, Cr, id, qc, Cs, Ct int32
	var Cu, Cv, qd, Cw, ie, qe, Cx, qf, ig, qg, ih, ii, Cy, cK, qh, Cz int32
	var Ty, qi, cL, aZ, CA, ij, qj, CB, CC, CD, CE, qk, CF, ik, ql, CG int32
	var qm, il, qn, l, im, in, CH, cM, qo, CI, Tz, qp, cN, a0, CJ, io int32
	var qq, CK, CL, CM, CN, qr, CO, ip, qs, CP, qt, iq, qu, ir, is, CQ int32
	var cO, qv, CR, TA, qw, cP, a1, CS, it, qx, CT, CU, CV, CW, qy, CX int32
	var iu, qz, CY, qA, iv, qB, iw, ix, CZ, cQ, qC, C0, TB, qD, cR, a2 int32
	var C1, iy, qE, C2, C3, C4, C5, qF, C6, iz, qG, C7, qH, iA, qI, g int32
	var C8, iB, bY, C9, Da, iC, qJ, Db, iD, Dc, Dd, De, Df, Dg, Dh, Di int32
	var Dj, eB, Dk, Dl, bZ, iE, ak, iF, iG, Dm, cS, qK, Dn, TC, qL, cT int32
	var a3, Do, iH, qM, Dp, Dq, Dr, Ds, qN, Dt, iI, qO, Du, qP, iJ, qQ int32
	var al, iK, iL, Dv, cU, qR, Dw, TD, qS, cV, a4, Dx, iM, qT, Dy, Dz int32
	var DA, DB, qU, DC, iN, qV, DD, qW, iO, qX, iP, iQ, am, iR, iS, DE int32
	var cW, qY, DF, TE, qZ, cX, a5, DG, iT, q0, DH, DI, DJ, DK, q1, DL int32
	var iU, q2, DM, q3, iV, q4, an, iW, iX, DN, cY, q5, DO, TF, q6, cZ int32
	var a6, DP, iY, q7, DQ, DR, DS, DT, q8, DU, iZ, q9, DV, ra, i0, rb int32
	var b0, DW, i1, b1, DX, DY, i2, rc, DZ, i3, D0, D1, D2, D3, D4, D5 int32
	var D6, D7, eC, D8, D9, rd, ao, i4, i5, Ea, c0, re, Eb, TG, rf, c1 int32
	var a7, Ec, i6, rg, Ed, Ee, Ef, Eg, rh, Eh, i7, ri, Ei, rj, i8, rk int32
	var b2, ay, Ej, i9, b3, Ek, El, ja, rl, Em, jb, En, Eo, Ep, Eq, Er int32
	var Es, Et, Eu, eD, Ev, Ew, TH, TI, rm, Ex, K, b4, eE, Ey, Ez, rn int32
	var TJ, ap, jc, jd, EA, c2, ro, EB, TK, rp, c3, a8, EC, je, rq, ED int32
	var EE, EF, EG, rr, EH, jf, rs, EI, rt, jg, ru, b5, EJ, jh, b6, EK int32
	var EL, ji, rv, EM, jj, EN, EO, EP, EQ, ER, ES, ET, EU, eF, EV, EW int32
	var c4, a9, TL, EX, TM, EY, aq, jk, jl, EZ, c5, rw, E0, TN, rx, c6 int32
	var ba, E1, jm, ry, E2, E3, E4, E5, rz, E6, jn, rA, E7, rB, jo, rC int32
	var jp, ar, jq, jr, E8, c7, rD, E9, TO, rE, c8, bb, Fa, js, rF, Fb int32
	var Fc, Fd, Fe, rG, Ff, jt, rH, Fg, rI, ju, rJ, as, jv, jw, Fh, c9 int32
	var rK, Fi, TP, rL, da, bc, Fj, jx, rM, Fk, Fl, Fm, Fn, rN, Fo, jy int32
	var rO, Fp, rP, jz, rQ, at, jA, jB, Fq, db, rR, Fr, TQ, rS, dc, bd int32
	var Fs, jC, rT, Ft, Fu, Fv, Fw, rU, Fx, jD, rV, Fy, rW, jE, rX, jF int32
	var au, jG, jH, Fz, dd, rY, FA, TR, rZ, de, be, FB, jI, r0, FC, FD int32
	var FE, FF, r1, FG, jJ, r2, FH, r3, jK, r4, av, jL, jM, FI, df, r5 int32
	var FJ, TS, r6, dg, bf, FK, jN, r7, FL, FM, FN, FO, r8, FP, jO, r9 int32
	var FQ, sa, jP, sb, b7, FR, jQ, b8, FS, FT, jR, sc, FU, jS, FV, FW int32
	var FX, FY, FZ, F0, F1, F2, eG, F3, F4, F5, sd, F6, TT, F7, se, F8 int32
	var F9, TU, jT, Ga, Gb, sf, eH, Gc, TV, Gd, sg, sh, TW, Ge, Gf, Gg int32
	var TX, TY, TZ, jU, si, jV, Gh, Gi, T0, Gj, T1, T2, T3, jW, jX, sj int32
	var Gk, Gl, T4, Gm, T5, T6, T7, jY, sk, jZ, sl, sm, sn, T8, T9, Ua int32
	var Ub, j0, j1, so, Gn, Go, Uc, Gp, Ud, Ue, Uf, j2, j3, sp, Gq, Gr int32
	var Ug, Gs, Uh, Ui, Uj, j4, sq, j5, sr, ss, st, Uk, Ul, Um, Un, j6 int32
	var j7, su, Gt, Gu, Uo, Gv, Up, Uq, Ur, j8, j9, sv, Gw, Gx, Us, Gy int32
	var Ut, Uu, Uv, ka, sw, kb, sx, sy, sz, Uw, Ux, Uy, Uz, kc, kd, sA int32
	var Gz, GA, UA, GB, UB, ke, sB, kf, GC, GD, UC, GE, GF, UD, sC, bg int32
	var GG, kg, b9, GH, GI, kh, sD, GJ, ki, GK, GL, GM, GN, GO, GP, GQ int32
	var GR, eI, GS, GT, GU, UE, GV, UF, UG, sE, UH, UI, kj, UJ, kk, UK int32
	var GW, kl, UL, sF, dh, GX, GY, GZ, G1, sG, G2, G3, G4, sH, G5, G6 int32
	var UM, eJ, di, eK, UN, G7, UO, UP, UQ, UR, G8, US, z, UT, UU, UV int32
	var UW, G9, Ha, UX, UY, Hb, Hc, sI, UZ, Hd, sJ, sK, sL, He, Hf, Hg int32
	var sM, Hh, Hi, sN, sO, Hj, Hk, Hl, sP, Hm, Hn, sQ, Ho, Hp, km, sR int32
	var U0, dj, Hq, kn, ko, sS, sT, kp, dk, sU, sV, sW, Hr, Hs, U1, Ht int32
	var Hu, Hv, Hw, U2, Hx, Hy, sX, Hz, U3, U4, sY, HA, HB, sZ, U5, dl int32
	var HC, kq, kr, s0, s1, ks, dm, s2, s3, s4, HD, HE, U6, HF, HG, HH int32
	var HI, U7, HJ, HK, s5, HL, U8, U9, HM, HN, Va, s6, s7, HO, HP, HQ int32
	var s8, HR, HS, s9, ta, HT, HU, HV, tb, HW, HX, Vb, Vc, Vd, Ve, Vf int32
	var HY, Vg, kt, Vh, ku, Vi, HZ, kv, Vj, tc, dn, H0, H1, H2, H3, td int32
	var H4, H5, H6, te, H7, H8, Vk, eL, do, eM, Vl, H9, Vm, Ia, Ib, Ic int32
	var t, Id, Vn, Vo, Vp, B, tf, kw, Ie, tg, dp, If, Ig, Vq, th, ti int32
	var kx, tj, ky, Vr, eN, Vs, Vt, ca, Ih, Vu, Ii, Ij, dq, eO, eP, tk int32
	var tl, tm, tn, kz, eQ, kA, az, kB, Ik, Il, Im, In, kC, kD, dr, kE int32
	var kF, Vv, Io, Ip, Vw, Iq, Vx, Ir, to, tp, Is, It, Vy, Iu, Vz, Iv int32
	var tq, tr, ts, tt, ds, eR, kG, Iw, Ix, tu, tv, eS, eT, VA, tw, Iy int32
	var VB, Iz, VC, IA, IB, IC, eU, ID, IE, tx, eV, ty, eW, VD, tz, IF int32
	var VE, IG, VF, IH, II, IJ, tA, VG, VH, VI, eX, VJ, IK, tB, kH, eY int32
	var tC, IL, tD, eZ, VK, VL, VM, IM, IN, VN, o, VO, kI, kJ, IO, IP int32
	var VP, IQ, IR, IS, IT, IU, IV, IW, tE, IX, IY, IZ, I0, tF, VQ, VR int32
	var bh, bi, I1, VS, I2, VT, I3, VU, I4, VV, I5, VW, I6, VX, I7, VY int32
	var I8, VZ, I9, V0, V1, V2, V3, V4, V5, V6, V7, Ja, kK, kL, kM, Jb int32
	var Jc, V8, kN, Jd, kO, Je, dt, Jf, V9, Jg, Jh, Wa, Ji, Jj, Wb, Jk int32
	var Jl, Jm, Wc, kP, Jn, Wd, Jo, We, Jp, Wf, Jq, Wg, Jr, Wh, Wi, Wj int32
	var Wk, Wl, Wm, Wn, Wo, Js, Jt, tG, bj, tH, tI, kQ, tJ, kR, tK, tL int32
	var Ju, Jv, Jw, Jx, Wp, Jy, tM, tN, kS, tO, tP, tQ, tR, Jz, JA, JB int32
	var JC, Wq, tS, Wr, cb, Ws, tT, tU, tV, tW, JD, JE, JF, kT, tX, JG int32
	var kU, JH, kV, JI, JJ, JK, Wt, JL, du, JM, Wu, JN, JO, Wv, JP, JQ int32
	var Ww, JR, Wx, JS, Wy, JT, Wz, JU, WA, WB, WC, WD, WE, WF, WG, WH int32
	var WI, WJ, dv, JV, dw, tY, tZ, t0, e0, t1, t2, t3, Q, t4, JW, JX int32
	var JY, JZ, WK, J0, J1, J2, J3, WL, kW, WM, J4, WN, WO, WP, J5, WQ int32
	var WR, WS, WT, J6, J7, bk, J8, WU, J9, Ka, WV, Kb, Kc, WW, Kd, Ke int32
	var WX, Kf, WY, Kg, WZ, Kh, W0, Ki, W1, W2, W3, W4, W5, W6, W7, W8 int32
	var W9, Kj, kX, Kk, Kl, Km, e1, Kn, Ko, Kp, Xa, Kq, Xb, Xc, Xd, Kr int32
	var Ks, Kt, Ku, Kv, Kw, Kx, t5, Ky, Kz, KA, KB, t6, Xe, Xf, bl, bm int32
	var KC, Xg, KD, Xh, KE, Xi, KF, Xj, KG, Xk, KH, Xl, KI, Xm, KJ, Xn int32
	var KK, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, KL, kY, kZ, k0, KM, KN, Xw int32
	var k1, KO, k2, KP, dx, KQ, Xx, KR, KS, Xy, KT, KU, Xz, KV, KW, KX int32
	var XA, k3, KY, XB, KZ, XC, K0, XD, K1, XE, K2, XF, XG, XH, XI, XJ int32
	var XK, XL, XM, K3, K4, dy, XN, K5, K6, K7, K8, k4, dz, L, XO, t7 int32
	var t8, t9, ua, K9, La, ub, Lb, XP, XQ, XR, XS, XT, XU, XV, XW, XX int32
	var XY, XZ, X0, X1, X2, X3, X4, X5, Lc, Ld, X6, dA, Le, dB, uc, ud int32
	var ue, e2, uf, ug, uh, R, ui, Lf, Lg, Lh, Li, X7, Lj, Lk, Ll, Lm int32
	var X8, k5, X9, Ln, Ya, Yb, Yc, Lo, Yd, Ye, Yf, Yg, Lp, Lq, bn, Lr int32
	var Yh, Ls, Lt, Yi, Lu, Lv, Yj, Lw, Lx, Yk, Ly, Yl, Lz, Ym, LA, Yn int32
	var LB, Yo, Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, dC, Yy, aA, Yz, YA int32
	var YB, e3, LC, YC, YD, YE, LD, LE, YF, YG, YH, YI, N, YJ, YK, YL int32
	var k6, YM, k7, YN, LF, k8, YO, uj, dD, LG, LH, LI, LJ, uk, LK, LL int32
	var LM, ul, LN, LO, YP, e4, dE, e5, YQ, LP, YR, A int32
	var k9, la, um, un, YS, LQ, uo, up, YT, LR, lb, uq, ur, YU, LS, us int64
	var ut, YV, LT, uu, uv, YW, LU, LV, uw, S, LW, LX, bo, LY, LZ, L0 int64
	var L3, L4, L6, L8, L9, Ma, Mb, Mc, Md, Me, Mf, bp, Mg, Mh, Mi, Mj int64
	var Mk, Ml, Mm, ux, uy, YX, Mn, uz, uA, YY, Mo, uB, uC, YZ, Mp, uD int64
	var uE, Y0, Mq, Mr, uF, T, Ms, Mt, bq, Mu, Mv, Mw, Mx, My, Mz, MA int64
	var MB, MC, MD, ME, MF, MG, MH, br, MI, MJ, MK, ML, MM, MN, MO, uG int64
	var uH, uI, Y1, MP, MQ, uJ, U, MR, MS, bs, MT, MU, MV, MW, MX, MY int64
	var MZ, M0, M1, M2, M3, M4, M5, M6, bt, M7, M8, M9, Na, Nb, Nc, Nd int64
	var uK, uL, uM, Y2, Ne, Nf, uN, V, Ng, Nh, bu, Ni, Nj, Nk, Nl, Nm int64
	var Nn, No, Np, Nq, Nr, Ns, Nt, Nu, Nv, bv, Nw, Nx, Ny, Nz, NA, NB int64
	var NC, uO, uP, uQ, Y3, ND, uR, uS, Y4, NE, uT, uU, Y5, NF, uV, uW int64
	var Y6, NG, uX, uY, Y7, NH, uZ, u0, Y8, NI, NJ, u1, W, NK, NL, bw int64
	var NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ, bx, N0 int64
	var N1, N2, N3, N4, N5, N6, u2, N7, u3, X, N8, N9, by, Oa, Ob, Oc int64
	var Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, Om, On, bz, Oo, Op, Oq, Or int64
	var Os, Ot, Ou, lc, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = OI, OL, OO, OR, OU, OX, O0, O3, Pp, Ps, Py, PC, PF, P1, P4, P8
	_, _, _, _, _, _, _, _ = Qc, Qf, Qi, Ql, Qo, Rf, Tj, X5
	p = 0
	Ov = m.G0
	q = Ov - 432
	m.G0 = q
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dF == 42 {
		goto bZ
	}
	if dF == 95 {
		goto L
	}
	if dF == 36 {
		goto b0
	}
	Ib = 255
	if base.B2i32(25 < uint32((dF&223-65)&Ib))&base.B2i32(12 <= uint32((dF-46)&Ib)) != 0 {
		A = p
		goto b
	}
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((Ic-46)&255) < 12 {
		goto L
	}
	if 25 < uint32((Ic&-33-65)&255) {
		A = p
		goto b
	}
L:
	t = q + 132
	Id = 0
	base.MemoryFill(m, t, Id, int32(300))
	Vn = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if Vn == Id {
		goto b1
	}
b2:
	VN = m.G0
	o = VN - 16
	m.G0 = o
	VO = *(*int32)(unsafe.Add(a, uint32(t)))
	if VO == 0 {
		goto b3
	}
b4:
	kI = l0
	kJ = p
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kJ) <= 7 {
		goto b6
	}
	IQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	IS = 8
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	IU = 16
	IV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	IW = 24
	tE = IQ | (IR<<(uint(IS)%32) | IT<<(uint(IU)%32) | IV<<(uint(IW)%32))
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	IY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	IZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	tF = IX | (IY<<(uint(IS)%32) | IZ<<(uint(IU)%32) | I0<<(uint(IW)%32))
	if tE|tF == 0 {
		goto M
	}
	VQ = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if tF != VQ {
		goto M
	}
	VR = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if tE == VR {
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(t)+272)) = tE
	*(*int32)(unsafe.Add(a, uint32(t)+268)) = tF
	bh = 1
	bi = 508
	I1 = IQ << (uint(bh) % 32) & bi
	VS = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[1])))
	I2 = IR << (uint(bh) % 32) & bi
	VT = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[2])))
	I3 = IT << (uint(bh) % 32) & bi
	VU = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[3])))
	I4 = IV << (uint(bh) % 32) & bi
	VV = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[4])))
	I5 = IX << (uint(bh) % 32) & bi
	VW = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[5])))
	I6 = IY << (uint(bh) % 32) & bi
	VX = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[6])))
	I7 = IZ << (uint(bh) % 32) & bi
	VY = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[7])))
	I8 = I0 << (uint(bh) % 32) & bi
	VZ = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[8])))
	I9 = VS | (VT | (VU | (VV | (VW | (VX | (VY | VZ))))))
	V0 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[9])))
	V1 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[10])))
	V2 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[11])))
	V3 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[12])))
	V4 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[13])))
	V5 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[14])))
	V6 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[15])))
	V7 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[16])))
	Ja = V0 | (V1 | (V2 | (V3 | (V4 | (V5 | (V6 | V7))))))
	kK = -16
	kL = q + 208
	kM = q + 396
	Jb = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kK == 0 {
		goto N
	}
	Jc = -64
	V8 = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+uint32(_consts[17]))))
	kN = Jb + V8
	Jd = 28 - kN
	kO = int32(int64(int32(uint32(Ja)>>(uint(Jd)%32))) | int64(Ja<<(uint(kN)%32)))
	Je = 12
	dt = 508
	Jf = int32(uint32(kO)>>(uint(Je)%32)) & dt
	V9 = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[18])))
	Jg = 19
	Jh = int32(uint32(kO)>>(uint(Jg)%32)) & dt
	Wa = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[19])))
	Ji = 5
	Jj = int32(uint32(kO)>>(uint(Ji)%32)) & dt
	Wb = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[20])))
	Jk = 127
	Jl = 2
	Jm = kO & Jk << (uint(Jl) % 32)
	Wc = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[21])))
	kP = int32(int64(I9<<(uint(kN)%32)) | int64(int32(uint32(I9)>>(uint(Jd)%32))))
	Jn = int32(uint32(kP)>>(uint(Jg)%32)) & dt
	Wd = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[22])))
	Jo = int32(uint32(kP)>>(uint(Je)%32)) & dt
	We = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[23])))
	Jp = int32(uint32(kP)>>(uint(Ji)%32)) & dt
	Wf = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[24])))
	Jq = kP & Jk << (uint(Jl) % 32)
	Wg = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[25])))
	Jr = V9 | Wa | Wb | Wc | Wd | We | Wf | Wg
	*(*int32)(unsafe.Add(a, uint32(kL+Jc))) = Jr
	*(*int32)(unsafe.Add(a, uint32(kM+Jc))) = Jr
	Wh = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[26])))
	Wi = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[27])))
	Wj = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[28])))
	Wk = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[29])))
	Wl = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[30])))
	Wm = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[31])))
	Wn = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[32])))
	Wo = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[33])))
	Js = Wh | (Wi | (Wj | (Wk | (Wl | (Wm | (Wn | Wo))))))
	*(*int32)(unsafe.Add(a, uint32(kL))) = Js
	*(*int32)(unsafe.Add(a, uint32(kM))) = Js
	Jt = 4
	kK = kK + 1
	kL = kL + Jt
	kM = kM - Jt
	Jb = kN
	goto b7
b:
	m.G0 = q + 432
	m.StepsLeft = b
	return A
bZ:
	A = p
	goto b
b0:
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch Ow - 49 {
	case 0:
		goto b8
	case 1:
	default:
		A = p
		goto b
	case 4:
		goto b9
	case 5:
		goto ca
	}
	UQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if UQ == 0 {
		A = p
		goto b
	}
	UR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if UR != 36 {
		A = p
		goto b
	}
	G8 = 0
	base.MemoryFill(m, q, G8, int32(124))
	US = m.G0
	z = US - 416
	m.G0 = z
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(G8)
	UT = 12330
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(UT)
	UU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if UU != 42 {
		goto O
	}
	UV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if UV != 48 {
		goto O
	}
	UW = 49
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(UW)
O:
	m.StepsLeft = b - 1
	G9 = Fn1362(m, l0, l1, q, 124, 16)
	a = m.M
	b = m.StepsLeft
	Zd = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(z)+320)) = Zd
	Ze = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(z)+328)) = Ze
	Zf = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(z)+336)) = Zf
	Zg = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(z)+342)) = Zg
	if G9 != 0 {
		goto cb
	}
	Hb = 9200552
cc:
	Hc = *(*int32)(unsafe.Add(a, _consts[38]))
	sI = z + 350
	base.MemoryFill(m, sI, int32(85), int32(62))
	UZ = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+412)) = uint8(UZ)
	Hd = z + 320
	m.StepsLeft = b - 1
	sJ = Fn1362(m, 8388608, Hd, sI, 61, 1)
	a = m.M
	b = m.StepsLeft
	if sI != sJ {
		sQ = p
		goto P
	}
	sK = sJ
	sL = Hd
	He = 29
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(sK))))
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(sL))))
	if Hf == Hg {
		goto ce
	}
	Hi = Hf - Hg
cf:
	if Hi != 0 {
		sQ = p
		goto P
	}
	sN = sJ + 29
	sO = Hb
	Hj = 34
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(sN))))
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(sO))))
	if Hk == Hl {
		goto ch
	}
	Hn = Hk - Hl
ci:
	sQ = base.B2i32(Hn == 0)
P:
	Ho = 8552408
	Hp = z + 240
	km = z + 160
	sR = 0
	U0 = m.G0
	dj = U0 - 16
	Hq = Ho
	kn = sR
	ko = sR
	sS = sR
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kn != 18 {
		goto ck
	}
	U4 = *(*int32)(unsafe.Add(a, uint32(km)))
	sY = 65536
	*(*int32)(unsafe.Add(a, uint32(km))) = U4 ^ (sY-(ko&65535|int32(uint32(ko)>>16)))&(sY&(sS<<9))&sY
	HA = 8552408
	HB = z + 80
	sZ = 0
	U5 = m.G0
	dl = U5 - 16
	HC = HA
	kq = sZ
	kr = sZ
	s0 = sZ
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kq != 18 {
		goto cm
	}
	U9 = *(*int32)(unsafe.Add(a, uint32(z)))
	HM = 65536
	*(*int32)(unsafe.Add(a, uint32(z))) = U9 ^ (HM-(kr&65535|int32(uint32(kr)>>16)))&(131072&(s0<<9))&HM
	HN = *(*int32)(unsafe.Add(a, uint32(z)+160))
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = HN ^ 65536
	if base.B2i32(sQ == 0)|base.B2i32(HN != -610444868) != 0 {
		goto t
	}
	Va = *(*int32)(unsafe.Add(a, uint32(z)+148))
	if Va != 859059456 {
		goto t
	}
	s6 = Hp
	s7 = HB
	HO = 72
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(s6))))
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(s7))))
	if HP == HQ {
		goto co
	}
	HS = HP - HQ
cp:
	if HS != 0 {
		goto t
	}
	s9 = km
	ta = z
	HT = 72
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HU = int32(*(*uint8)(unsafe.Add(a, uint32(s9))))
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(ta))))
	if HU == HV {
		goto cr
	}
	HX = HU - HV
cs:
	*(*int32)(unsafe.Add(a, _consts[38])) = Hc
	if HX != 0 {
		goto Q
	}
	HY = G9
ct:
	m.G0 = z + 416
	if HY != 0 {
		goto cu
	}
	Ia = p
cv:
	base.MemoryFill(m, q, int32(0), int32(124))
	A = Ia
	goto b
b9:
	Td = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Td != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn4595(m)
	a = m.M
	b = m.StepsLeft
	Te = m.ExcPending
	if Te != 0 {
		goto a
	}
	Tf = m.G0
	e = Tf - 416
	m.G0 = e
	BK = 5000
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if BL != 36 {
		goto cw
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if BM != 53 {
		goto cx
	}
	Tg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	pM = 36 - Tg
R:
	if pM != 0 {
		goto cy
	}
	BN = 3
cz:
	ez = l1 + BN
	BO = 9199301
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if BP == 0 {
		goto cA
	}
	pN = ez + 1
	h4 = BO
	pO = 6
	pP = BP
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BQ = 0
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if base.B2i32(pO == BQ)|(base.B2i32(pP != BR)|base.B2i32(BR == BQ)) != 0 {
		BU = h4
		BV = pP
		goto cC
	}
	pQ = 1
	BS = h4 + pQ
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(pN))))
	if BT != 0 {
		pN = pN + pQ
		h4 = BS
		pO = pO - pQ
		pP = BT
		goto cB
	}
	BU = BS
	BV = 0
cC:
	BW = BU
	BX = BV
cD:
	Th = int32(*(*uint8)(unsafe.Add(a, uint32(BW))))
	if BX-Th != 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	BY = Fn6127(m, ez+7, e+180, 10)
	a = m.M
	b = m.StepsLeft
	Ti = m.ExcPending
	if Ti != 0 {
		goto a
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(e)+180))
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(BZ))))
	if B0 == 36 {
		goto cF
	}
	B1 = ez
	B2 = BK
cG:
	ax = B1
	pR = B2
	B3 = base.B2i32(B0 == 36)
cH:
	Tj = 8564967
	Tk = m.G0
	aX = Tk - 32
	m.G0 = aX
	pS = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if pS != 0 {
		goto cI
	}
cJ:
	m.StepsLeft = b - 1
	Tm = Fn6136(m, ax, base.I32_extend8_s(pS))
	a = m.M
	b = m.StepsLeft
	h5 = Tm
u:
	m.G0 = aX + 32
	B9 = h5 - ax
	if l0&3 == 0 {
		cH = l0
		goto d
	}
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Tp == 0 {
		goto cK
	}
	h6 = l0 + 1
	if h6&3 == 0 {
		cH = h6
		goto d
	}
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	if Tq == 0 {
		eA = h6
		goto e
	}
	h7 = l0 + 2
	if h7&3 == 0 {
		cH = h7
		goto d
	}
	Tr = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	if Tr == 0 {
		eA = h7
		goto e
	}
	Ca = 3
	h8 = l0 + Ca
	if h8&Ca == 0 {
		cH = h8
		goto d
	}
	Ts = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if Ts == 0 {
		eA = h8
		goto e
	}
	pY = l0 + 4
	if pY&3 != 0 {
		eA = pY
		goto e
	}
	cH = pY
d:
	Cb = cH - 5
	Cc = cH - 4
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cd = 4
	Ce = Cb + Cd
	pZ = Cc + Cd
	Cf = *(*int32)(unsafe.Add(a, uint32(pZ)))
	Cg = -2139062144
	if (16843008-Cf|Cf)&Cg == Cg {
		Cb = Ce
		Cc = pZ
		goto cL
	}
	Ch = Ce
	p0 = pZ
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ci = 1
	Cj = Ch + Ci
	Tt = int32(*(*uint8)(unsafe.Add(a, uint32(p0))))
	if Tt != 0 {
		Ch = Cj
		p0 = p0 + Ci
		goto cM
	}
	eA = Cj
e:
	i = eA - l0
cN:
	if l0&3 != 0 {
		goto cO
	}
	G = l0
	p4 = e
	p5 = p
	p6 = p
	Cn = p
cP:
	if uint32(B9) < 16 {
		goto cQ
	}
	s = 16
cR:
	Co = ax & 3
	if Co != 0 {
		goto cS
	}
	P = ax
	p7 = p4
	p8 = p
	p9 = p
cT:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	y = e + 180
	ib = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ib != 0 {
		goto cU
	}
	cJ = G
	aY = i
cV:
	if 64 <= uint32(aY) {
		goto cW
	}
	Cv = cJ
	qd = aY
cX:
	if qd != 0 {
		Cw = Cv
		ie = qd
		goto S
	}
cY:
	ih = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ih != 0 {
		goto cZ
	}
	cL = P
	aZ = s
c0:
	if 64 <= uint32(aZ) {
		goto c1
	}
	CE = cL
	qk = aZ
c2:
	if qk != 0 {
		CF = CE
		ik = qk
		goto T
	}
c3:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	l = e + 8
	im = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if im != 0 {
		goto c4
	}
	cN = G
	a0 = i
c5:
	if 64 <= uint32(a0) {
		goto c6
	}
	CN = cN
	qr = a0
c7:
	if qr != 0 {
		CO = CN
		ip = qr
		goto U
	}
c8:
	ir = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if ir != 0 {
		goto c9
	}
	cP = P
	a1 = s
da:
	if 64 <= uint32(a1) {
		goto db
	}
	CW = cP
	qy = a1
dc:
	if qy != 0 {
		CX = CW
		iu = qy
		goto V
	}
dd:
	iw = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if iw != 0 {
		goto de
	}
	cR = G
	a2 = i
df:
	if 64 <= uint32(a2) {
		goto dg
	}
	C5 = cR
	qF = a2
dh:
	if qF != 0 {
		C6 = C5
		iz = qF
		goto W
	}
di:
	g = e + 384
	C8 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(l)+40))
	bY = C8 + iB
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bY
	C9 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if uint32(bY) < uint32(C8) {
		goto dj
	}
	iC = C9
dk:
	qJ = e + 52
	Db = 56
	if uint32(iB) < uint32(Db) {
		goto dl
	}
	iD = 120
dm:
	Dc = iD - iB
	if Dc != 0 {
		goto dn
	}
do:
	Dd = qJ + iD
	De = 5
	Df = 65280
	Dg = 11
	Dh = 16711680
	*(*int32)(unsafe.Add(a, uint32(Dd)+4)) = int32(uint32(bY)>>21)&255 | (int32(uint32(bY)>>(uint(De)%32))&Df | (bY<<(uint(Dg)%32)&Dh | bY<<27))
	Di = iC << 3
	Dj = 24
	*(*int32)(unsafe.Add(a, uint32(Dd))) = int32(uint32(iC)>>(uint(De)%32))&Df | (iC<<(uint(Dg)%32)&Dh | (Di|int32(uint32(bY)>>29))<<(uint(Dj)%32)) | int32(uint32(Di)>>(uint(Dj)%32))
	m.StepsLeft = b - 1
	Fn1357(m, qJ, iD+8, l)
	a = m.M
	b = m.StepsLeft
	eB = 0
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB != 32 {
		goto dq
	}
	bZ = i
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 33 <= uint32(bZ) {
		goto ds
	}
	al = e + 180
	iK = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iK != 0 {
		goto dt
	}
	cV = g
	a4 = bZ
du:
	if 64 <= uint32(a4) {
		goto dv
	}
	DB = cV
	qU = a4
dw:
	if qU != 0 {
		DC = DB
		iN = qU
		goto X
	}
dx:
	iP = i
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iP != 0 {
		goto dz
	}
	b0 = e + 180
	DW = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	i1 = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	b1 = DW + i1
	*(*int32)(unsafe.Add(a, uint32(b0)+32)) = b1
	DX = *(*int32)(unsafe.Add(a, uint32(b0)+36))
	if uint32(b1) < uint32(DW) {
		goto dA
	}
	i2 = DX
dB:
	rc = e + 224
	DZ = 56
	if uint32(i1) < uint32(DZ) {
		goto dC
	}
	i3 = 120
dD:
	D0 = i3 - i1
	if D0 != 0 {
		goto dE
	}
dF:
	D1 = rc + i3
	D2 = 5
	D3 = 65280
	D4 = 11
	D5 = 16711680
	*(*int32)(unsafe.Add(a, uint32(D1)+4)) = int32(uint32(b1)>>21)&255 | (int32(uint32(b1)>>(uint(D2)%32))&D3 | (b1<<(uint(D4)%32)&D5 | b1<<27))
	D6 = i2 << 3
	D7 = 24
	*(*int32)(unsafe.Add(a, uint32(D1))) = int32(uint32(i2)>>(uint(D2)%32))&D3 | (i2<<(uint(D4)%32)&D5 | (D6|int32(uint32(b1)>>29))<<(uint(D7)%32)) | int32(uint32(D6)>>(uint(D7)%32))
	m.StepsLeft = b - 1
	Fn1357(m, rc, i3+8, b0)
	a = m.M
	b = m.StepsLeft
	eC = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eC != 32 {
		goto dH
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	rd = i
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rd != 0 {
		goto dJ
	}
	b2 = e + 8
	ay = e + 352
	Ej = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	b3 = Ej + i9
	*(*int32)(unsafe.Add(a, uint32(b2)+32)) = b3
	Ek = *(*int32)(unsafe.Add(a, uint32(b2)+36))
	if uint32(b3) < uint32(Ej) {
		goto dK
	}
	ja = Ek
dL:
	rl = e + 52
	Em = 56
	if uint32(i9) < uint32(Em) {
		goto dM
	}
	jb = 120
dN:
	En = jb - i9
	if En != 0 {
		goto dO
	}
dP:
	Eo = rl + jb
	Ep = 5
	Eq = 65280
	Er = 11
	Es = 16711680
	*(*int32)(unsafe.Add(a, uint32(Eo)+4)) = int32(uint32(b3)>>21)&255 | (int32(uint32(b3)>>(uint(Ep)%32))&Eq | (b3<<(uint(Er)%32)&Es | b3<<27))
	Et = ja << 3
	Eu = 24
	*(*int32)(unsafe.Add(a, uint32(Eo))) = int32(uint32(ja)>>(uint(Ep)%32))&Eq | (ja<<(uint(Er)%32)&Es | (Et|int32(uint32(b3)>>29))<<(uint(Eu)%32)) | int32(uint32(Et)>>(uint(Eu)%32))
	m.StepsLeft = b - 1
	Fn1357(m, rl, jb+8, b2)
	a = m.M
	b = m.StepsLeft
	eD = 0
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eD != 32 {
		goto dR
	}
	if 32769 <= uint32(i) {
		goto dS
	}
	rm = p7 - (i+15)&-16
	m.G0 = rm
	Ex = rm
	K = rm
dT:
	b4 = K
	eE = i
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32 <= uint32(eE) {
		goto dV
	}
	if eE != 0 {
		goto dW
	}
dX:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	Ez = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Ez
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	rn = Ez
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(rn) < uint32(TJ+16) {
		goto dZ
	}
	b5 = e + 8
	EJ = *(*int32)(unsafe.Add(a, uint32(b5)+32))
	jh = *(*int32)(unsafe.Add(a, uint32(b5)+40))
	b6 = EJ + jh
	*(*int32)(unsafe.Add(a, uint32(b5)+32)) = b6
	EK = *(*int32)(unsafe.Add(a, uint32(b5)+36))
	if uint32(b6) < uint32(EJ) {
		goto d0
	}
	ji = EK
d1:
	rv = e + 52
	EM = 56
	if uint32(jh) < uint32(EM) {
		goto d2
	}
	jj = 120
d3:
	EN = jj - jh
	if EN != 0 {
		goto d4
	}
d5:
	EO = rv + jj
	EP = 5
	EQ = 65280
	ER = 11
	ES = 16711680
	*(*int32)(unsafe.Add(a, uint32(EO)+4)) = int32(uint32(b6)>>21)&255 | (int32(uint32(b6)>>(uint(EP)%32))&EQ | (b6<<(uint(ER)%32)&ES | b6<<27))
	ET = ji << 3
	EU = 24
	*(*int32)(unsafe.Add(a, uint32(EO))) = int32(uint32(ji)>>(uint(EP)%32))&EQ | (ji<<(uint(ER)%32)&ES | (ET|int32(uint32(b6)>>29))<<(uint(EU)%32)) | int32(uint32(ET)>>(uint(EU)%32))
	m.StepsLeft = b - 1
	Fn1357(m, rv, jj+8, b5)
	a = m.M
	b = m.StepsLeft
	eF = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eF != 32 {
		goto d7
	}
	c4 = Ex - (s+15)&-16
	m.G0 = c4
	if s != 0 {
		goto d8
	}
d9:
	a9 = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 != pR {
		goto eb
	}
	F5 = 9199297
	sd = 123
	m.StepsLeft = b - 1
	F6 = Fn6144(m, F5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	TT = Fn6147(m, I, F5, sd)
	a = m.M
	b = m.StepsLeft
	if uint32(F6) < uint32(sd) {
		goto ec
	}
	F7 = sd
ed:
	se = TT + F7
	if B3 != 0 {
		goto ee
	}
	jT = 120
	Ga = se
ef:
	Gb = 0
	if Gb < jT {
		goto eg
	}
	sf = Gb
eh:
	if uint32(sf) < uint32(s) {
		goto ei
	}
	eH = s
ej:
	m.StepsLeft = b - 1
	Gc = Fn6144(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	TV = Fn6147(m, Ga, P, eH)
	a = m.M
	b = m.StepsLeft
	if uint32(Gc) < uint32(eH) {
		goto ek
	}
	Gd = eH
el:
	sg = TV + Gd
	sh = jT - eH
	if 0 < sh {
		goto em
	}
	Gf = sg
	Gg = sh
en:
	TX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	TZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	jU = Gf
	si = TX | (TY<<8 | TZ<<16)
	jV = 0
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gh = jV + Gg
	Gi = 0
	if base.B2i32(jV == -4)|base.B2i32(Gh <= Gi) == Gi {
		goto ep
	}
	T1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	T2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	T3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	jW = jU
	jX = 0
	sj = T1 | (T2<<8 | T3<<16)
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gk = jX + Gh
	Gl = 0
	if base.B2i32(jX == -4)|base.B2i32(Gk <= Gl) == Gl {
		goto er
	}
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	T6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	T7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	jY = jW
	sk = 4
	jZ = Gk
	sl = T5 | (T6<<8 | T7<<16)
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = 0
	if base.B2i32(sk == sm)|base.B2i32(jZ <= sm) == sm {
		goto et
	}
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	Ua = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	Ub = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	j0 = jY
	j1 = 0
	so = T9 | (Ua<<8 | Ub<<16)
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gn = j1 + jZ
	Go = 0
	if base.B2i32(j1 == -4)|base.B2i32(Gn <= Go) == Go {
		goto ev
	}
	Ud = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	Ue = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	Uf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	j2 = j0
	j3 = 0
	sp = Ud | (Ue<<8 | Uf<<16)
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gq = j3 + Gn
	Gr = 0
	if base.B2i32(j3 == -4)|base.B2i32(Gq <= Gr) == Gr {
		goto ex
	}
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	Ui = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	j4 = j2
	sq = 4
	j5 = Gq
	sr = Uh | (Ui<<8 | Uj<<16)
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ss = 0
	if base.B2i32(sq == ss)|base.B2i32(j5 <= ss) == ss {
		goto ez
	}
	Ul = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	Un = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	j6 = j4
	j7 = 0
	su = Ul | (Um<<8 | Un<<16)
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gt = j7 + j5
	Gu = 0
	if base.B2i32(j7 == -4)|base.B2i32(Gt <= Gu) == Gu {
		goto eB
	}
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	j8 = j6
	j9 = 0
	sv = Up | (Uq<<8 | Ur<<16)
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gw = j9 + Gt
	Gx = 0
	if base.B2i32(j9 == -4)|base.B2i32(Gw <= Gx) == Gx {
		goto eD
	}
	Ut = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	Uu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	ka = j8
	sw = 4
	kb = Gw
	sx = Ut | (Uu<<8 | Uv<<16)
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sy = 0
	if base.B2i32(sw == sy)|base.B2i32(kb <= sy) == sy {
		goto eF
	}
	Ux = int32(*(*uint8)(unsafe.Add(a, uint32(g)+29)))
	Uy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	Uz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	kc = ka
	kd = 0
	sA = Ux | (Uy<<8 | Uz<<16)
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gz = kd + kb
	GA = 0
	if base.B2i32(kd == -4)|base.B2i32(Gz <= GA) == GA {
		goto eH
	}
	UB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+30)))
	ke = kc
	sB = UB
	kf = 0
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GC = kf + Gz
	GD = 0
	if base.B2i32(kf == -3)|base.B2i32(GC <= GD) == GD {
		goto eJ
	}
	GF = 0
	if GC <= GF {
		goto eK
	}
	UD = 0
	*(*uint8)(unsafe.Add(a, uint32(ke))) = uint8(UD)
	sC = I
eL:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	bg = e + 180
	GG = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	kg = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	b9 = GG + kg
	*(*int32)(unsafe.Add(a, uint32(bg)+32)) = b9
	GH = *(*int32)(unsafe.Add(a, uint32(bg)+36))
	if uint32(b9) < uint32(GG) {
		goto eM
	}
	kh = GH
eN:
	sD = e + 224
	GJ = 56
	if uint32(kg) < uint32(GJ) {
		goto eO
	}
	ki = 120
eP:
	GK = ki - kg
	if GK != 0 {
		goto eQ
	}
eR:
	GL = sD + ki
	GM = 5
	GN = 65280
	GO = 11
	GP = 16711680
	*(*int32)(unsafe.Add(a, uint32(GL)+4)) = int32(uint32(b9)>>21)&255 | (int32(uint32(b9)>>(uint(GM)%32))&GN | (b9<<(uint(GO)%32)&GP | b9<<27))
	GQ = kh << 3
	GR = 24
	*(*int32)(unsafe.Add(a, uint32(GL))) = int32(uint32(kh)>>(uint(GM)%32))&GN | (kh<<(uint(GO)%32)&GP | (GQ|int32(uint32(b9)>>29))<<(uint(GR)%32)) | int32(uint32(GQ)>>(uint(GR)%32))
	m.StepsLeft = b - 1
	Fn1357(m, sD, ki+8, bg)
	a = m.M
	b = m.StepsLeft
	eI = 0
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eI != 32 {
		goto eT
	}
	base.MemoryFill(m, ay, int32(0), int32(32))
	if i != 0 {
		goto eU
	}
eV:
	if s != 0 {
		goto eW
	}
eX:
	base.MemoryFill(m, bg, int32(0), int32(172))
	base.MemoryFill(m, e+8, int32(0), int32(172))
	if p5 != 0 {
		goto eY
	}
eZ:
	if p8 != 0 {
		goto e0
	}
e1:
	GU = 0
	if base.B2i32(p6 == GU)|Cn == GU {
		goto e2
	}
e3:
	GV = 0
	if Co|base.B2i32(p9 == GV) == GV {
		goto e4
	}
e5:
	if uint32(i) < 32769 {
		sE = sC
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4610(m, K)
	a = m.M
	b = m.StepsLeft
	UG = m.ExcPending
	if UG != 0 {
		goto a
	}
	sE = sC
Y:
	m.G0 = e + 416
	if sE == 0 {
		goto e6
	}
	if I&3 == 0 {
		dh = I
		goto f
	}
	UI = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if UI == 0 {
		goto e7
	}
	kj = I + 1
	if kj&3 == 0 {
		dh = kj
		goto f
	}
	UJ = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	if UJ == 0 {
		eJ = kj
		goto g
	}
	kk = I + 2
	if kk&3 == 0 {
		dh = kk
		goto f
	}
	UK = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	if UK == 0 {
		eJ = kk
		goto g
	}
	GW = 3
	kl = I + GW
	if kl&GW == 0 {
		dh = kl
		goto f
	}
	UL = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	if UL == 0 {
		eJ = kl
		goto g
	}
	sF = I + 4
	if sF&3 != 0 {
		eJ = sF
		goto g
	}
	dh = sF
f:
	GX = dh - 5
	GY = dh - 4
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GZ = 4
	G1 = GX + GZ
	sG = GY + GZ
	G2 = *(*int32)(unsafe.Add(a, uint32(sG)))
	G3 = -2139062144
	if (16843008-G2|G2)&G3 == G3 {
		GX = G1
		GY = sG
		goto e8
	}
	G4 = G1
	sH = sG
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G5 = 1
	G6 = G4 + G5
	UM = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	if UM != 0 {
		G4 = G6
		sH = sH + G5
		goto e9
	}
	eJ = G6
g:
	di = eJ - I
fa:
	m.StepsLeft = b - 1
	eK = Fn4609(m, di&-8+24)
	a = m.M
	b = m.StepsLeft
	UN = m.ExcPending
	if UN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(eK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eK))) = 94489280513
	G7 = eK + 16
	if di != 0 {
		goto fb
	}
fc:
	UO = 0
	*(*uint8)(unsafe.Add(a, uint32(di+G7))) = uint8(UO)
	base.MemoryFill(m, I, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4610(m, I)
	a = m.M
	b = m.StepsLeft
	UP = m.ExcPending
	if UP != 0 {
		goto a
	}
	A = eK
	goto b
ca:
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Q9 != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn4595(m)
	a = m.M
	b = m.StepsLeft
	Ra = m.ExcPending
	if Ra != 0 {
		goto a
	}
	Rb = m.G0
	d = Rb - 832
	m.G0 = d
	xo = 5000
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if xp != 36 {
		goto fd
	}
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if xq != 54 {
		goto fe
	}
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	mK = 36 - Rc
Z:
	if mK != 0 {
		goto ff
	}
	xr = 3
fg:
	en = l1 + xr
	xs = 9199700
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if xt == 0 {
		goto fh
	}
	mL = en + 1
	fB = xs
	mM = 6
	mN = xt
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xu = 0
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	if base.B2i32(mM == xu)|(base.B2i32(mN != xv)|base.B2i32(xv == xu)) != 0 {
		xy = fB
		xz = mN
		goto fj
	}
	mO = 1
	xw = fB + mO
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(mL))))
	if xx != 0 {
		mL = mL + mO
		fB = xw
		mM = mM - mO
		mN = xx
		goto fi
	}
	xy = xw
	xz = 0
fj:
	xA = xy
	xB = xz
fk:
	Rd = int32(*(*uint8)(unsafe.Add(a, uint32(xA))))
	if xB-Rd != 0 {
		goto fl
	}
	m.StepsLeft = b - 1
	xC = Fn6127(m, en+7, d+360, 10)
	a = m.M
	b = m.StepsLeft
	Re = m.ExcPending
	if Re != 0 {
		goto a
	}
	xD = *(*int32)(unsafe.Add(a, uint32(d)+360))
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(xD))))
	if xE == 36 {
		goto fm
	}
	xF = xo
	xG = en
fn:
	mP = xF
	aw = xG
	xH = base.B2i32(xE == 36)
fo:
	Rf = 8564967
	Rg = m.G0
	aD = Rg - 32
	m.G0 = aD
	mQ = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if mQ != 0 {
		goto fp
	}
fq:
	m.StepsLeft = b - 1
	Ri = Fn6136(m, aw, base.I32_extend8_s(mQ))
	a = m.M
	b = m.StepsLeft
	fC = Ri
v:
	m.G0 = aD + 32
	xN = fC - aw
	if l0&3 == 0 {
		cj = l0
		goto h
	}
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Rl == 0 {
		goto fr
	}
	fD = l0 + 1
	if fD&3 == 0 {
		cj = fD
		goto h
	}
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if Rm == 0 {
		eo = fD
		goto i
	}
	fE = l0 + 2
	if fE&3 == 0 {
		cj = fE
		goto h
	}
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if Rn == 0 {
		eo = fE
		goto i
	}
	xO = 3
	fF = l0 + xO
	if fF&xO == 0 {
		cj = fF
		goto h
	}
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if Ro == 0 {
		eo = fF
		goto i
	}
	mW = l0 + 4
	if mW&3 != 0 {
		eo = mW
		goto i
	}
	cj = mW
h:
	xP = cj - 5
	xQ = cj - 4
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xR = 4
	xS = xP + xR
	mX = xQ + xR
	xT = *(*int32)(unsafe.Add(a, uint32(mX)))
	xU = -2139062144
	if (16843008-xT|xT)&xU == xU {
		xP = xS
		xQ = mX
		goto fs
	}
	xV = xS
	mY = mX
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xW = 1
	xX = xV + xW
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(mY))))
	if Rp != 0 {
		xV = xX
		mY = mY + xW
		goto ft
	}
	eo = xX
i:
	h = eo - l0
fu:
	if l0&7 != 0 {
		goto fv
	}
	F = l0
	m2 = d
	m3 = p
	m4 = p
	x1 = p
fw:
	if uint32(xN) < 16 {
		goto fx
	}
	r = 16
fy:
	x2 = aw & 7
	if x2 == 0 {
		goto fz
	}
	fG = m2 - (r+24)&-16
	fH = fG + 8
	m.G0 = fG
	if r != 0 {
		goto fA
	}
fB:
	Rs = 0
	*(*uint8)(unsafe.Add(a, uint32(fH+r))) = uint8(Rs)
	O = fH
	m5 = fG
	m6 = fH
	m7 = fG
fC:
	la = 0
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = la
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = la
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = la
	x = d + 360
	um = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(um == la) == 0 {
		goto fD
	}
	ck = F
	aE = h
fE:
	if 128 <= uint32(aE) {
		goto fF
	}
	x7 = ck
	na = aE
fG:
	if na != 0 {
		x8 = x7
		fL = na
		goto aa
	}
fH:
	uo = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(uo == 0) == 0 {
		goto fI
	}
	cl = O
	aF = r
fJ:
	if 128 <= uint32(aF) {
		goto fK
	}
	yf = cl
	ng = aF
fL:
	if ng != 0 {
		yg = yf
		fQ = ng
		goto ab
	}
fM:
	lb = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = lb
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = lb
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = lb
	k = d + 16
	uq = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(uq == lb) == 0 {
		goto fN
	}
	cm = F
	aG = h
fO:
	if 128 <= uint32(aG) {
		goto fP
	}
	yn = cm
	nm = aG
fQ:
	if nm != 0 {
		yo = yn
		fV = nm
		goto ac
	}
fR:
	us = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(us == 0) == 0 {
		goto fS
	}
	cn = O
	aH = r
fT:
	if 128 <= uint32(aH) {
		goto fU
	}
	yv = cn
	ns = aH
fV:
	if ns != 0 {
		yw = yv
		f0 = ns
		goto ad
	}
fW:
	uu = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(uu == 0) == 0 {
		goto fX
	}
	co = F
	aI = h
fY:
	if 128 <= uint32(aI) {
		goto fZ
	}
	yD = co
	ny = aI
f0:
	if ny != 0 {
		yE = yD
		f5 = ny
		goto ae
	}
f1:
	cp = d + 80
	cq = d + 424
	f = d + 768
	LV = *(*int64)(unsafe.Add(a, uint32(k)+64))
	uw = *(*int64)(unsafe.Add(a, uint32(k)+80))
	S = LV + uw
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = S
	LW = *(*int64)(unsafe.Add(a, uint32(k)+72))
	if uint64(S) < uint64(LV) {
		goto f2
	}
	bo = LW
f3:
	nC = d + 104
	if 111 < uint64(uw) {
		goto f4
	}
	f7 = 112
f5:
	yH = base.I32_wrap_i64(uw)
	yI = f7 - yH
	if yI != 0 {
		goto f6
	}
f7:
	yJ = nC + f7
	LY = 37
	LZ = 65280
	L0 = 21
	L3 = 16711680
	L4 = 5
	L6 = 4278190080
	L8 = 11
	L9 = 1095216660480
	Ma = 27
	Mb = 280375465082880
	Mc = 43
	Md = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(yJ+8))) = int64(uint64(S)>>53)&255 | (int64(uint64(S)>>(uint(LY)%64))&LZ | (int64(uint64(S)>>(uint(L0)%64))&L3 | (int64(uint64(S)>>(uint(L4)%64))&L6 | (S<<(uint(L8)%64)&L9 | (S<<(uint(Ma)%64)&Mb | (S<<(uint(Mc)%64)&Md | S<<59))))))
	Me = bo << 3
	Mf = 56
	*(*int64)(unsafe.Add(a, uint32(yJ))) = int64(uint64(bo)>>(uint(LY)%64))&LZ | (int64(uint64(bo)>>(uint(L0)%64))&L3 | (int64(uint64(bo)>>(uint(L4)%64))&L6 | (bo<<(uint(L8)%64)&L9 | (bo<<(uint(Ma)%64)&Mb | (bo<<(uint(Mc)%64)&Md | (Me|int64(uint64(S)>>61))<<(uint(Mf)%64)))))) | int64(uint64(Me)>>(uint(Mf)%64))
	m.StepsLeft = b - 1
	Fn1360(m, nC, f7+16, k)
	a = m.M
	b = m.StepsLeft
	ep = 0
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep != 64 {
		goto f9
	}
	bH = h
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 65 <= uint32(bH) {
		goto gb
	}
	Z = d + 360
	uz = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	if base.B2i32(uz == 0) == 0 {
		goto gc
	}
	cs = f
	aK = bH
gd:
	if 128 <= uint32(aK) {
		goto ge
	}
	yW = cs
	nL = aK
gf:
	if nL != 0 {
		yX = yW
		gh = nL
		goto af
	}
gg:
	gj = h
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gj != 0 {
		goto gi
	}
	bM = d + 360
	Mr = *(*int64)(unsafe.Add(a, uint32(bM)+64))
	uF = *(*int64)(unsafe.Add(a, uint32(bM)+80))
	T = Mr + uF
	*(*int64)(unsafe.Add(a, uint32(bM)+64)) = T
	Ms = *(*int64)(unsafe.Add(a, uint32(bM)+72))
	if uint64(T) < uint64(Mr) {
		goto gj
	}
	bq = Ms
gk:
	n1 = d + 448
	if 111 < uint64(uF) {
		goto gl
	}
	gw = 112
gm:
	zg = base.I32_wrap_i64(uF)
	zh = gw - zg
	if zh != 0 {
		goto gn
	}
gp:
	zi = n1 + gw
	Mu = 37
	Mv = 65280
	Mw = 21
	Mx = 16711680
	My = 5
	Mz = 4278190080
	MA = 11
	MB = 1095216660480
	MC = 27
	MD = 280375465082880
	ME = 43
	MF = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(zi+8))) = int64(uint64(T)>>53)&255 | (int64(uint64(T)>>(uint(Mu)%64))&Mv | (int64(uint64(T)>>(uint(Mw)%64))&Mx | (int64(uint64(T)>>(uint(My)%64))&Mz | (T<<(uint(MA)%64)&MB | (T<<(uint(MC)%64)&MD | (T<<(uint(ME)%64)&MF | T<<59))))))
	MG = bq << 3
	MH = 56
	*(*int64)(unsafe.Add(a, uint32(zi))) = int64(uint64(bq)>>(uint(Mu)%64))&Mv | (int64(uint64(bq)>>(uint(Mw)%64))&Mx | (int64(uint64(bq)>>(uint(My)%64))&Mz | (bq<<(uint(MA)%64)&MB | (bq<<(uint(MC)%64)&MD | (bq<<(uint(ME)%64)&MF | (MG|int64(uint64(T)>>61))<<(uint(MH)%64)))))) | int64(uint64(MG)>>(uint(MH)%64))
	m.StepsLeft = b - 1
	Fn1360(m, n1, gw+16, bM)
	a = m.M
	b = m.StepsLeft
	eq = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eq != 64 {
		goto gr
	}
	uG = 0
	*(*int64)(unsafe.Add(a, uint32(cp))) = uG
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = uG
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = uG
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	n2 = h
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n2 != 0 {
		goto gt
	}
	bO = d + 16
	cw = d + 704
	MQ = *(*int64)(unsafe.Add(a, uint32(bO)+64))
	uJ = *(*int64)(unsafe.Add(a, uint32(bO)+80))
	U = MQ + uJ
	*(*int64)(unsafe.Add(a, uint32(bO)+64)) = U
	MR = *(*int64)(unsafe.Add(a, uint32(bO)+72))
	if uint64(U) < uint64(MQ) {
		goto gu
	}
	bs = MR
gv:
	n9 = d + 104
	if 111 < uint64(uJ) {
		goto gw
	}
	gC = 112
gx:
	zr = base.I32_wrap_i64(uJ)
	zs = gC - zr
	if zs != 0 {
		goto gy
	}
gz:
	zt = n9 + gC
	MT = 37
	MU = 65280
	MV = 21
	MW = 16711680
	MX = 5
	MY = 4278190080
	MZ = 11
	M0 = 1095216660480
	M1 = 27
	M2 = 280375465082880
	M3 = 43
	M4 = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(zt+8))) = int64(uint64(U)>>53)&255 | (int64(uint64(U)>>(uint(MT)%64))&MU | (int64(uint64(U)>>(uint(MV)%64))&MW | (int64(uint64(U)>>(uint(MX)%64))&MY | (U<<(uint(MZ)%64)&M0 | (U<<(uint(M1)%64)&M2 | (U<<(uint(M3)%64)&M4 | U<<59))))))
	M5 = bs << 3
	M6 = 56
	*(*int64)(unsafe.Add(a, uint32(zt))) = int64(uint64(bs)>>(uint(MT)%64))&MU | (int64(uint64(bs)>>(uint(MV)%64))&MW | (int64(uint64(bs)>>(uint(MX)%64))&MY | (bs<<(uint(MZ)%64)&M0 | (bs<<(uint(M1)%64)&M2 | (bs<<(uint(M3)%64)&M4 | (M5|int64(uint64(U)>>61))<<(uint(M6)%64)))))) | int64(uint64(M5)>>(uint(M6)%64))
	m.StepsLeft = b - 1
	Fn1360(m, n9, gC+16, bO)
	a = m.M
	b = m.StepsLeft
	er = 0
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er != 64 {
		goto gB
	}
	if 32769 <= uint32(h) {
		goto gC
	}
	oa = m5 - (h+15)&-16
	m.G0 = oa
	zu = oa
	J = oa
gD:
	es = h
	gD = J
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 64 <= uint32(es) {
		goto gF
	}
	if es != 0 {
		goto gG
	}
gH:
	uK = 0
	*(*int64)(unsafe.Add(a, uint32(cp))) = uK
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = uK
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = uK
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	ob = 0
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(ob) < uint32(Rv+16) {
		goto gJ
	}
	bQ = d + 16
	Nf = *(*int64)(unsafe.Add(a, uint32(bQ)+64))
	uN = *(*int64)(unsafe.Add(a, uint32(bQ)+80))
	V = Nf + uN
	*(*int64)(unsafe.Add(a, uint32(bQ)+64)) = V
	Ng = *(*int64)(unsafe.Add(a, uint32(bQ)+72))
	if uint64(V) < uint64(Nf) {
		goto gK
	}
	bu = Ng
gL:
	oi = d + 104
	if 111 < uint64(uN) {
		goto gM
	}
	gJ = 112
gN:
	zE = base.I32_wrap_i64(uN)
	zF = gJ - zE
	if zF != 0 {
		goto gO
	}
gP:
	zG = oi + gJ
	Ni = 37
	Nj = 65280
	Nk = 21
	Nl = 16711680
	Nm = 5
	Nn = 4278190080
	No = 11
	Np = 1095216660480
	Nq = 27
	Nr = 280375465082880
	Ns = 43
	Nt = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(zG+8))) = int64(uint64(V)>>53)&255 | (int64(uint64(V)>>(uint(Ni)%64))&Nj | (int64(uint64(V)>>(uint(Nk)%64))&Nl | (int64(uint64(V)>>(uint(Nm)%64))&Nn | (V<<(uint(No)%64)&Np | (V<<(uint(Nq)%64)&Nr | (V<<(uint(Ns)%64)&Nt | V<<59))))))
	Nu = bu << 3
	Nv = 56
	*(*int64)(unsafe.Add(a, uint32(zG))) = int64(uint64(bu)>>(uint(Ni)%64))&Nj | (int64(uint64(bu)>>(uint(Nk)%64))&Nl | (int64(uint64(bu)>>(uint(Nm)%64))&Nn | (bu<<(uint(No)%64)&Np | (bu<<(uint(Nq)%64)&Nr | (bu<<(uint(Ns)%64)&Nt | (Nu|int64(uint64(V)>>61))<<(uint(Nv)%64)))))) | int64(uint64(Nu)>>(uint(Nv)%64))
	m.StepsLeft = b - 1
	Fn1360(m, oi, gJ+16, bQ)
	a = m.M
	b = m.StepsLeft
	et = 0
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et != 64 {
		goto gR
	}
	cy = zu - (r+15)&-16
	m.G0 = cy
	if r != 0 {
		goto gS
	}
gT:
	aP = 0
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP != mP {
		goto gV
	}
	Ay = 9199696
	oU = 123
	m.StepsLeft = b - 1
	Az = Fn6144(m, Ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ry = Fn6147(m, H, Ay, oU)
	a = m.M
	b = m.StepsLeft
	if uint32(Az) < uint32(oU) {
		goto gW
	}
	AA = oU
gX:
	oV = Ry + AA
	if xH != 0 {
		goto gY
	}
	hh = 120
	AD = oV
gZ:
	AE = 0
	if AE < hh {
		goto g0
	}
	oW = AE
g1:
	if uint32(oW) < uint32(r) {
		goto g2
	}
	ev = r
g3:
	m.StepsLeft = b - 1
	AF = Fn6144(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	RA = Fn6147(m, AD, O, ev)
	a = m.M
	b = m.StepsLeft
	if uint32(AF) < uint32(ev) {
		goto g4
	}
	AG = ev
g5:
	oX = RA + AG
	oY = hh - ev
	if 0 < oY {
		goto g6
	}
	AI = oX
	AJ = oY
g7:
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	hi = AI
	oZ = 4
	hj = AJ
	o0 = RC | (RD<<8 | RE<<16)
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = 0
	if base.B2i32(oZ == o1)|base.B2i32(hj <= o1) == o1 {
		goto g9
	}
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	hk = hi
	hl = 0
	o3 = RG | (RH<<8 | RI<<16)
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AK = hl + hj
	AL = 0
	if base.B2i32(hl == -4)|base.B2i32(AK <= AL) == AL {
		goto hb
	}
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	hm = hk
	hn = 0
	o4 = RK | (RL<<8 | RM<<16)
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AN = hn + AK
	AO = 0
	if base.B2i32(hn == -4)|base.B2i32(AN <= AO) == AO {
		goto hd
	}
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ho = hm
	o5 = 4
	hp = AN
	o6 = RO | (RP<<8 | RQ<<16)
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o7 = 0
	if base.B2i32(o5 == o7)|base.B2i32(hp <= o7) == o7 {
		goto hf
	}
	RS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	hq = ho
	hr = 0
	o9 = RS | (RT<<8 | RU<<16)
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AQ = hr + hp
	AR = 0
	if base.B2i32(hr == -4)|base.B2i32(AQ <= AR) == AR {
		goto hh
	}
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	RX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	RY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	hs = hq
	ht = 0
	pa = RW | (RX<<8 | RY<<16)
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AT = ht + AQ
	AU = 0
	if base.B2i32(ht == -4)|base.B2i32(AT <= AU) == AU {
		goto hj
	}
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	hu = hs
	pb = 4
	hv = AT
	pc = R0 | (R1<<8 | R2<<16)
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = 0
	if base.B2i32(pb == pd)|base.B2i32(hv <= pd) == pd {
		goto hl
	}
	R4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	R5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	hw = hu
	hx = 0
	pf = R4 | (R5<<8 | R6<<16)
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AW = hx + hv
	AX = 0
	if base.B2i32(hx == -4)|base.B2i32(AW <= AX) == AX {
		goto hn
	}
	R8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	R9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	Sa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	hy = hw
	hz = 0
	pg = R8 | (R9<<8 | Sa<<16)
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AZ = hz + AW
	A0 = 0
	if base.B2i32(hz == -4)|base.B2i32(AZ <= A0) == A0 {
		goto hp
	}
	Sc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	Se = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	hA = hy
	ph = 4
	hB = AZ
	pi = Sc | (Sd<<8 | Se<<16)
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = 0
	if base.B2i32(ph == pj)|base.B2i32(hB <= pj) == pj {
		goto hr
	}
	Sg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	Sh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	hC = hA
	hD = 0
	pl = Sg | (Sh<<8 | Si<<16)
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A2 = hD + hB
	A3 = 0
	if base.B2i32(hD == -4)|base.B2i32(A2 <= A3) == A3 {
		goto ht
	}
	Sk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	Sl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	Sm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	hE = hC
	hF = 0
	pm = Sk | (Sl<<8 | Sm<<16)
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A5 = hF + A2
	A6 = 0
	if base.B2i32(hF == -4)|base.B2i32(A5 <= A6) == A6 {
		goto hv
	}
	So = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hG = hE
	pn = 4
	hH = A5
	po = So | (Sp<<8 | Sq<<16)
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = 0
	if base.B2i32(pn == pp)|base.B2i32(hH <= pp) == pp {
		goto hx
	}
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	St = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	Su = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	hI = hG
	hJ = 0
	pr = Ss | (St<<8 | Su<<16)
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A8 = hJ + hH
	A9 = 0
	if base.B2i32(hJ == -4)|base.B2i32(A8 <= A9) == A9 {
		goto hz
	}
	Sw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	hK = hI
	hL = 0
	ps = Sw | (Sx<<8 | Sy<<16)
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bb = hL + A8
	Bc = 0
	if base.B2i32(hL == -4)|base.B2i32(Bb <= Bc) == Bc {
		goto hB
	}
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	SB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	hM = hK
	pt = 4
	hN = Bb
	pu = SA | (SB<<8 | SC<<16)
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = 0
	if base.B2i32(pt == pv)|base.B2i32(hN <= pv) == pv {
		goto hD
	}
	SE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	SF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	SG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	hO = hM
	hP = 0
	px = SE | (SF<<8 | SG<<16)
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Be = hP + hN
	Bf = 0
	if base.B2i32(hP == -4)|base.B2i32(Be <= Bf) == Bf {
		goto hF
	}
	SI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	SJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	hQ = hO
	hR = 0
	py = SI | (SJ<<8 | SK<<16)
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bh = hR + Be
	Bi = 0
	if base.B2i32(hR == -4)|base.B2i32(Bh <= Bi) == Bi {
		goto hH
	}
	SM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	SN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	SO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	hS = hQ
	pz = 4
	hT = Bh
	pA = SM | (SN<<8 | SO<<16)
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = 0
	if base.B2i32(pz == pB)|base.B2i32(hT <= pB) == pB {
		goto hJ
	}
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	SS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	hU = hS
	hV = 0
	pD = SQ | (SR<<8 | SS<<16)
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bk = hV + hT
	Bl = 0
	if base.B2i32(hV == -4)|base.B2i32(Bk <= Bl) == Bl {
		goto hL
	}
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	SW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	hW = hU
	hX = 0
	pE = SU | (SV<<8 | SW<<16)
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bn = hX + Bk
	Bo = 0
	if base.B2i32(hX == -4)|base.B2i32(Bn <= Bo) == Bo {
		goto hN
	}
	SY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	hY = 0
	hZ = Bn
	pF = SY
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bq = hW + hY
	Br = 0
	if base.B2i32(hY == 2)|base.B2i32(hZ <= Br) == Br {
		goto hP
	}
	Bt = 0
	if hZ <= Bt {
		goto hQ
	}
	S0 = 0
	*(*uint8)(unsafe.Add(a, uint32(Bq))) = uint8(S0)
	pG = H
hR:
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(cq))) = u2
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(cq)+16)) = u2
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	aW = d + 360
	N7 = *(*int64)(unsafe.Add(a, uint32(aW)+64))
	u3 = *(*int64)(unsafe.Add(a, uint32(aW)+80))
	X = N7 + u3
	*(*int64)(unsafe.Add(a, uint32(aW)+64)) = X
	N8 = *(*int64)(unsafe.Add(a, uint32(aW)+72))
	if uint64(X) < uint64(N7) {
		goto hS
	}
	by = N8
hT:
	pH = d + 448
	if 111 < uint64(u3) {
		goto hU
	}
	h0 = 112
hV:
	Bu = base.I32_wrap_i64(u3)
	Bv = h0 - Bu
	if Bv != 0 {
		goto hW
	}
hX:
	Bw = pH + h0
	Oa = 37
	Ob = 65280
	Oc = 21
	Od = 16711680
	Oe = 5
	Of = 4278190080
	Og = 11
	Oh = 1095216660480
	Oi = 27
	Oj = 280375465082880
	Ok = 43
	Ol = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(Bw+8))) = int64(uint64(X)>>53)&255 | (int64(uint64(X)>>(uint(Oa)%64))&Ob | (int64(uint64(X)>>(uint(Oc)%64))&Od | (int64(uint64(X)>>(uint(Oe)%64))&Of | (X<<(uint(Og)%64)&Oh | (X<<(uint(Oi)%64)&Oj | (X<<(uint(Ok)%64)&Ol | X<<59))))))
	Om = by << 3
	On = 56
	*(*int64)(unsafe.Add(a, uint32(Bw))) = int64(uint64(by)>>(uint(Oa)%64))&Ob | (int64(uint64(by)>>(uint(Oc)%64))&Od | (int64(uint64(by)>>(uint(Oe)%64))&Of | (by<<(uint(Og)%64)&Oh | (by<<(uint(Oi)%64)&Oj | (by<<(uint(Ok)%64)&Ol | (Om|int64(uint64(X)>>61))<<(uint(On)%64)))))) | int64(uint64(Om)>>(uint(On)%64))
	m.StepsLeft = b - 1
	Fn1360(m, pH, h0+16, aW)
	a = m.M
	b = m.StepsLeft
	ew = 0
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ew != 64 {
		goto hZ
	}
	base.MemoryFill(m, cw, int32(0), int32(64))
	if h != 0 {
		goto h0
	}
h1:
	if r != 0 {
		goto h2
	}
h3:
	base.MemoryFill(m, aW, int32(0), int32(344))
	base.MemoryFill(m, d+16, int32(0), int32(344))
	if m3 != 0 {
		goto h4
	}
h5:
	if m6 != 0 {
		goto h6
	}
h7:
	Bx = 0
	if base.B2i32(m4 == Bx)|x1 == Bx {
		goto h8
	}
h9:
	By = 0
	if x2|base.B2i32(m7 == By) == By {
		goto ia
	}
ib:
	if uint32(h) < 32769 {
		pI = pG
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4610(m, J)
	a = m.M
	b = m.StepsLeft
	S3 = m.ExcPending
	if S3 != 0 {
		goto a
	}
	pI = pG
ag:
	m.G0 = d + 832
	if pI == 0 {
		goto ic
	}
	if H&3 == 0 {
		cF = H
		goto j
	}
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if S5 == 0 {
		goto id
	}
	h1 = H + 1
	if h1&3 == 0 {
		cF = h1
		goto j
	}
	S6 = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if S6 == 0 {
		ex = h1
		goto k
	}
	h2 = H + 2
	if h2&3 == 0 {
		cF = h2
		goto j
	}
	S7 = int32(*(*uint8)(unsafe.Add(a, uint32(h2))))
	if S7 == 0 {
		ex = h2
		goto k
	}
	Bz = 3
	h3 = H + Bz
	if h3&Bz == 0 {
		cF = h3
		goto j
	}
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	if S8 == 0 {
		ex = h3
		goto k
	}
	pJ = H + 4
	if pJ&3 != 0 {
		ex = pJ
		goto k
	}
	cF = pJ
j:
	BA = cF - 5
	BB = cF - 4
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BC = 4
	BD = BA + BC
	pK = BB + BC
	BE = *(*int32)(unsafe.Add(a, uint32(pK)))
	BF = -2139062144
	if (16843008-BE|BE)&BF == BF {
		BA = BD
		BB = pK
		goto ie
	}
	BG = BD
	pL = pK
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BH = 1
	BI = BG + BH
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(pL))))
	if S9 != 0 {
		BG = BI
		pL = pL + BH
		goto ig
	}
	ex = BI
k:
	cG = ex - H
ih:
	m.StepsLeft = b - 1
	ey = Fn4609(m, cG&-8+24)
	a = m.M
	b = m.StepsLeft
	Ta = m.ExcPending
	if Ta != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ey))) = 94489280513
	BJ = ey + 16
	if cG != 0 {
		goto ii
	}
ij:
	Tb = 0
	*(*uint8)(unsafe.Add(a, uint32(cG+BJ))) = uint8(Tb)
	base.MemoryFill(m, H, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4610(m, H)
	a = m.M
	b = m.StepsLeft
	Tc = m.ExcPending
	if Tc != 0 {
		goto a
	}
	A = ey
	goto b
b8:
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Ox != 36 {
		A = p
		goto b
	}
	Oy = m.G0
	c = Oy - 320
	m.G0 = c
	if l0&3 == 0 {
		cc = l0
		goto l
	}
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Oz == 0 {
		goto ik
	}
	e6 = l0 + 1
	if e6&3 == 0 {
		cc = e6
		goto l
	}
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if OA == 0 {
		dG = e6
		goto m
	}
	e7 = l0 + 2
	if e7&3 == 0 {
		cc = e7
		goto l
	}
	OB = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if OB == 0 {
		dG = e7
		goto m
	}
	u4 = 3
	e8 = l0 + u4
	if e8&u4 == 0 {
		cc = e8
		goto l
	}
	OC = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if OC == 0 {
		dG = e8
		goto m
	}
	ld = l0 + 4
	if ld&3 != 0 {
		dG = ld
		goto m
	}
	cc = ld
l:
	u5 = cc - 5
	u6 = cc - 4
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = 4
	u8 = u5 + u7
	le = u6 + u7
	u9 = *(*int32)(unsafe.Add(a, uint32(le)))
	va = -2139062144
	if (16843008-u9|u9)&va == va {
		u5 = u8
		u6 = le
		goto il
	}
	vb = u8
	lf = le
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vc = 1
	vd = vb + vc
	OD = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	if OD != 0 {
		vb = vd
		lf = lf + vc
		goto im
	}
	dG = vd
m:
	j = dG - l0
in:
	OE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if OE != 36 {
		lg = 0
		goto ah
	}
	OF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if OF != 49 {
		lg = 0
		goto ah
	}
	OG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if OG == 36 {
		goto io
	}
	ve = 0
ip:
	lg = ve
ah:
	v = lg + l1
	n = p
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(n+v))))
	vg = 0
	if base.B2i32(vf == vg)|base.B2i32(vf == 36)|base.B2i32(n == 8) == vg {
		goto ir
	}
	w = c + 152
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(w)))
	vh = (lh + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = vh
	OH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = OH + base.B2i32(uint32(vh) < uint32(lh)) + int32(uint32(j)>>29)
	li = lh & 63
	if li != 0 {
		goto is
	}
	lj = l0
	dI = j
it:
	if uint32(dI) < 64 {
		goto iu
	}
	m.StepsLeft = b - 1
	OJ = Fn2429(m, w, lj, dI&-64)
	a = m.M
	b = m.StepsLeft
	vk = OJ
	lk = dI & 63
iv:
	if lk == 0 {
		goto w
	}
	base.MemoryCopy(m, c+176, vk, lk)
w:
	e9 = 8564961
	dJ = 3
	ll = *(*int32)(unsafe.Add(a, uint32(w)))
	vl = (ll + dJ) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = vl
	OK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = OK + base.B2i32(uint32(vl) < uint32(ll)) + 0
	lm = ll & 63
	if lm != 0 {
		goto iw
	}
	ln = e9
	dL = dJ
ix:
	if uint32(dL) < 64 {
		goto iy
	}
	m.StepsLeft = b - 1
	OM = Fn2429(m, w, ln, dL&-64)
	a = m.M
	b = m.StepsLeft
	vo = OM
	lo = dL & 63
iz:
	if lo == 0 {
		goto ai
	}
	base.MemoryCopy(m, c+176, vo, lo)
ai:
	lp = *(*int32)(unsafe.Add(a, uint32(w)))
	vp = (lp + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = vp
	ON = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ON + base.B2i32(uint32(vp) < uint32(lp)) + int32(uint32(n)>>29)
	lq = lp & 63
	if lq != 0 {
		goto iA
	}
	lr = v
	dN = n
iB:
	if uint32(dN) < 64 {
		goto iC
	}
	m.StepsLeft = b - 1
	OP = Fn2429(m, w, lr, dN&-64)
	a = m.M
	b = m.StepsLeft
	vs = OP
	ls = dN & 63
iD:
	if ls == 0 {
		goto x
	}
	base.MemoryCopy(m, c+176, vs, ls)
x:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(c)))
	vt = (lt + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vt
	OQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = OQ + base.B2i32(uint32(vt) < uint32(lt)) + int32(uint32(j)>>29)
	lu = lt & 63
	if lu != 0 {
		goto iE
	}
	lv = l0
	dP = j
iF:
	if uint32(dP) < 64 {
		goto iG
	}
	m.StepsLeft = b - 1
	OS = Fn2429(m, c, lv, dP&-64)
	a = m.M
	b = m.StepsLeft
	vw = OS
	lw = dP & 63
iH:
	if lw == 0 {
		goto y
	}
	base.MemoryCopy(m, c+24, vw, lw)
y:
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	vx = (lx + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vx
	OT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = OT + base.B2i32(uint32(vx) < uint32(lx)) + int32(uint32(n)>>29)
	ly = lx & 63
	if ly != 0 {
		goto iI
	}
	lz = v
	dR = n
iJ:
	if uint32(dR) < 64 {
		goto iK
	}
	m.StepsLeft = b - 1
	OV = Fn2429(m, c, lz, dR&-64)
	a = m.M
	b = m.StepsLeft
	vA = OV
	lA = dR & 63
iL:
	if lA == 0 {
		goto z
	}
	base.MemoryCopy(m, c+24, vA, lA)
z:
	lB = *(*int32)(unsafe.Add(a, uint32(c)))
	vB = (lB + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vB
	OW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = OW + base.B2i32(uint32(vB) < uint32(lB)) + int32(uint32(j)>>29)
	lC = lB & 63
	if lC != 0 {
		goto iM
	}
	lD = l0
	dT = j
iN:
	if uint32(dT) < 64 {
		goto iO
	}
	m.StepsLeft = b - 1
	OY = Fn2429(m, c, lD, dT&-64)
	a = m.M
	b = m.StepsLeft
	vE = OY
	lE = dT & 63
iP:
	if lE == 0 {
		goto A
	}
	base.MemoryCopy(m, c+24, vE, lE)
A:
	C = c + 304
	dU = c + 24
	vF = *(*int32)(unsafe.Add(a, uint32(c)))
	vG = 63
	lF = vF & vG
	OZ = 128
	*(*uint8)(unsafe.Add(a, uint32(dU+lF))) = uint8(OZ)
	vH = lF + 1
	fa = lF ^ vG
	if 7 < uint32(fa) {
		goto iQ
	}
	if fa != 0 {
		goto iR
	}
iS:
	vI = 64
	m.StepsLeft = b - 1
	O0 = Fn2429(m, c, dU, vI)
	a = m.M
	b = m.StepsLeft
	O1 = *(*int32)(unsafe.Add(a, uint32(c)))
	vJ = 0
	vK = vI
	vL = O1
iT:
	vM = vK - 8
	if vM != 0 {
		goto iU
	}
iV:
	vN = vL << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = vN
	*(*int32)(unsafe.Add(a, uint32(c))) = vN
	O2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = O2
	m.StepsLeft = b - 1
	O3 = Fn2429(m, c, dU, 64)
	a = m.M
	b = m.StepsLeft
	O4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(O4)
	O5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fb = 8
	O6 = int32(uint32(O5) >> (uint(fb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(O6)
	O7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(O7)
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(C)+3)) = uint8(O8)
	O9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(O9)
	Pa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Pb = int32(uint32(Pa) >> (uint(fb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+5)) = uint8(Pb)
	Pc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(C)+6)) = uint8(Pc)
	Pd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(Pd)
	Pe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(Pe)
	Pf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Pg = int32(uint32(Pf) >> (uint(fb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+9)) = uint8(Pg)
	Ph = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(C)+10)) = uint8(Ph)
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(C)+11)) = uint8(Pi)
	Pj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(Pj)
	Pk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Pl = int32(uint32(Pk) >> (uint(fb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+13)) = uint8(Pl)
	Pm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(C)+14)) = uint8(Pm)
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(C)+15)) = uint8(Pn)
	m.StepsLeft = b - 1
	Fn6129(m, c, 152)
	a = m.M
	b = m.StepsLeft
	dV = j
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dV {
		goto iX
	}
	base.MemoryFill(m, c+304, int32(0), int32(16))
	fd = j
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fd != 0 {
		goto iZ
	}
	Pu = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(Pu)
	Pv = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, _consts[43])) = uint16(Pv)
	fe = 11246611
	cf = n + 1
	if cf == 0 {
		goto i0
	}
	d2 = cf - 1
	if (fe^v)&3 != 0 {
		goto i1
	}
	ff = 0
	if base.B2i32(v&3 == ff)|base.B2i32(d2 == ff) == ff {
		goto i2
	}
	aC = v
	bA = d2
	d3 = base.B2i32(d2 != ff)
	bB = fe
n:
	if d3 == 0 {
		ft = aC
		fu = bB
		goto B
	}
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if base.B2i32(Pw == 0)|base.B2i32(uint32(bA) < 4) != 0 {
		fo = aC
		fp = bA
		fq = bB
		goto aj
	}
	fm = aC
	lR = bA
	fn = bB
i3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = *(*int32)(unsafe.Add(a, uint32(fm)))
	v7 = -2139062144
	if (16843008-lS|lS)&v7 != v7 {
		cg = fm
		ch = lR
		ci = fn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = lS
	lT = 4
	v8 = fn + lT
	v9 = fm + lT
	lU = lR - lT
	if 3 < uint32(lU) {
		fm = v9
		lR = lU
		fn = v8
		goto i3
	}
	fo = v9
	fp = lU
	fq = v8
aj:
	if fp == 0 {
		ft = fo
		fu = fq
		goto B
	}
	cg = fo
	ch = fp
	ci = fq
c:
	fr = cg
	wa = ch
	fs = ci
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(wb)
	if wb == 0 {
		ft = fr
		fu = fs
		goto B
	}
	lV = 1
	wc = fs + lV
	wd = fr + lV
	we = wa - lV
	if we != 0 {
		fr = wd
		wa = we
		fs = wc
		goto i4
	}
	ft = wd
	fu = wc
B:
	Px = 0
	*(*uint8)(unsafe.Add(a, uint32(fu))) = uint8(Px)
	wf = ft
i5:
	m.StepsLeft = b - 1
	Py = Fn6144(m, wf)
	a = m.M
	b = m.StepsLeft
	wg = 11246603
	wh = 11246604
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wi = 4
	wj = wg + wi
	lW = wh + wi
	wk = *(*int32)(unsafe.Add(a, uint32(lW)))
	wl = -2139062144
	if (16843008-wk|wk)&wl == wl {
		wg = wj
		wh = lW
		goto i6
	}
	wm = wj
	lX = lW
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wn = 1
	wo = wm + wn
	Pz = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	if Pz != 0 {
		wm = wo
		lX = lX + wn
		goto i7
	}
	PA = 36
	*(*uint16)(unsafe.Add(a, uint32(wo-11246608)+uint32(_consts[43]))) = uint16(PA)
	D = c + 304
	u = c + 152
	d4 = c + 176
	wp = *(*int32)(unsafe.Add(a, uint32(u)))
	wq = 63
	lY = wp & wq
	PB = 128
	*(*uint8)(unsafe.Add(a, uint32(d4+lY))) = uint8(PB)
	wr = lY + 1
	fv = lY ^ wq
	if 7 < uint32(fv) {
		goto i8
	}
	if fv != 0 {
		goto i9
	}
ja:
	ws = 64
	m.StepsLeft = b - 1
	PC = Fn2429(m, u, d4, ws)
	a = m.M
	b = m.StepsLeft
	PD = *(*int32)(unsafe.Add(a, uint32(u)))
	wt = 0
	wu = ws
	wv = PD
jb:
	ww = wu - 8
	if ww != 0 {
		goto jc
	}
jd:
	wx = wv << 3
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = wx
	*(*int32)(unsafe.Add(a, uint32(u))) = wx
	PE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = PE
	m.StepsLeft = b - 1
	PF = Fn2429(m, u, d4, 64)
	a = m.M
	b = m.StepsLeft
	PG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(PG)
	PH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fw = 8
	PI = int32(uint32(PH) >> (uint(fw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(PI)
	PJ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(PJ)
	PK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+11)))
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(PK)
	PL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(PL)
	PM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	PN = int32(uint32(PM) >> (uint(fw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+5)) = uint8(PN)
	PO = int32(*(*uint16)(unsafe.Add(a, uint32(u)+14)))
	*(*uint8)(unsafe.Add(a, uint32(D)+6)) = uint8(PO)
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+15)))
	*(*uint8)(unsafe.Add(a, uint32(D)+7)) = uint8(PP)
	PQ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(PQ)
	PR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	PS = int32(uint32(PR) >> (uint(fw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+9)) = uint8(PS)
	PT = int32(*(*uint16)(unsafe.Add(a, uint32(u)+18)))
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(PT)
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(PU)
	PV = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(PV)
	PW = *(*int32)(unsafe.Add(a, uint32(u)+20))
	PX = int32(uint32(PW) >> (uint(fw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+13)) = uint8(PX)
	PY = int32(*(*uint16)(unsafe.Add(a, uint32(u)+22)))
	*(*uint8)(unsafe.Add(a, uint32(D)+14)) = uint8(PY)
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+23)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(PZ)
	m.StepsLeft = b - 1
	Fn6129(m, u, 152)
	a = m.M
	b = m.StepsLeft
	d5 = 0
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 != 1000 {
		goto jf
	}
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+316)))
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+310)))
	QL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	mq = n + 11246612
	mr = QJ | (QK<<8 | QL<<16)
	ms = 4
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < ms {
		goto jh
	}
	QN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+317)))
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+311)))
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+305)))
	mt = n + 11246616
	mu = QN | (QO<<8 | QP<<16)
	mv = 4
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < mv {
		goto jj
	}
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+318)))
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+312)))
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+306)))
	mw = n + 11246620
	mx = QR | (QS<<8 | QT<<16)
	my = 4
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < my {
		goto jl
	}
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+319)))
	QW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+313)))
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+307)))
	mz = n + 11246624
	mA = QV | (QW<<8 | QX<<16)
	mB = 4
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < mB {
		goto jn
	}
	QZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+309)))
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+314)))
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+308)))
	mC = n + 11246628
	mD = QZ | (Q0<<8 | Q1<<16)
	mE = 4
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < mE {
		goto jp
	}
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+315)))
	mF = n + 11246632
	mG = Q3
	mH = 2
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < mH {
		goto jr
	}
	Q5 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = uint8(Q5)
	*(*int32)(unsafe.Add(a, _consts[45])) = n + 11246634
	base.MemoryFill(m, c+304, int32(0), int32(16))
	m.G0 = c + 320
	xe = 11246603
	xf = 11246604
js:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xg = 4
	xh = xe + xg
	mI = xf + xg
	xi = *(*int32)(unsafe.Add(a, uint32(mI)))
	xj = -2139062144
	if (16843008-xi|xi)&xj == xj {
		xe = xh
		xf = mI
		goto js
	}
	xk = xh
	mJ = mI
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xl = 1
	xm = xk + xl
	Q6 = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	if Q6 != 0 {
		xk = xm
		mJ = mJ + xl
		goto jt
	}
	el = xm - 11246608
	m.StepsLeft = b - 1
	em = Fn4609(m, el&-8+24)
	a = m.M
	b = m.StepsLeft
	Q7 = m.ExcPending
	if Q7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(em))) = 94489280513
	xn = em + 16
	if el != 0 {
		goto ju
	}
jv:
	Q8 = 0
	*(*uint8)(unsafe.Add(a, uint32(el+xn))) = uint8(Q8)
	A = em
	goto b
ik:
	j = 0
	goto in
io:
	ve = 3
	goto ip
ir:
	n = n + 1
	goto iq
is:
	vi = c + 176
	vj = vi + li
	dH = 64 - li
	if uint32(j) < uint32(dH) {
		goto jw
	}
	if dH != 0 {
		goto jx
	}
jy:
	m.StepsLeft = b - 1
	OI = Fn2429(m, w, vi, 64)
	a = m.M
	b = m.StepsLeft
	lj = l0 + dH
	dI = j - dH
	goto it
jw:
	if j == 0 {
		goto w
	}
	base.MemoryCopy(m, vj, l0, j)
	goto w
jx:
	base.MemoryCopy(m, vj, l0, dH)
	goto jy
iu:
	vk = lj
	lk = dI
	goto iv
iw:
	vm = c + 176
	vn = vm + lm
	dK = 64 - lm
	if uint32(dJ) < uint32(dK) {
		goto jz
	}
	if dK != 0 {
		goto jA
	}
jB:
	m.StepsLeft = b - 1
	OL = Fn2429(m, w, vm, 64)
	a = m.M
	b = m.StepsLeft
	ln = e9 + dK
	dL = dJ - dK
	goto ix
jz:
	base.MemoryCopy(m, vn, e9, dJ)
	goto ai
jA:
	base.MemoryCopy(m, vn, e9, dK)
	goto jB
iy:
	vo = ln
	lo = dL
	goto iz
iA:
	vq = c + 176
	vr = vq + lq
	dM = 64 - lq
	if uint32(n) < uint32(dM) {
		goto jC
	}
	if dM != 0 {
		goto jD
	}
jE:
	m.StepsLeft = b - 1
	OO = Fn2429(m, w, vq, 64)
	a = m.M
	b = m.StepsLeft
	lr = v + dM
	dN = n - dM
	goto iB
jC:
	if n == 0 {
		goto x
	}
	base.MemoryCopy(m, vr, v, n)
	goto x
jD:
	base.MemoryCopy(m, vr, v, dM)
	goto jE
iC:
	vs = lr
	ls = dN
	goto iD
iE:
	vu = c + 24
	vv = vu + lu
	dO = 64 - lu
	if uint32(j) < uint32(dO) {
		goto jF
	}
	if dO != 0 {
		goto jG
	}
jH:
	m.StepsLeft = b - 1
	OR = Fn2429(m, c, vu, 64)
	a = m.M
	b = m.StepsLeft
	lv = l0 + dO
	dP = j - dO
	goto iF
jF:
	if j == 0 {
		goto y
	}
	base.MemoryCopy(m, vv, l0, j)
	goto y
jG:
	base.MemoryCopy(m, vv, l0, dO)
	goto jH
iG:
	vw = lv
	lw = dP
	goto iH
iI:
	vy = c + 24
	vz = vy + ly
	dQ = 64 - ly
	if uint32(n) < uint32(dQ) {
		goto jI
	}
	if dQ != 0 {
		goto jJ
	}
jK:
	m.StepsLeft = b - 1
	OU = Fn2429(m, c, vy, 64)
	a = m.M
	b = m.StepsLeft
	lz = v + dQ
	dR = n - dQ
	goto iJ
jI:
	if n == 0 {
		goto z
	}
	base.MemoryCopy(m, vz, v, n)
	goto z
jJ:
	base.MemoryCopy(m, vz, v, dQ)
	goto jK
iK:
	vA = lz
	lA = dR
	goto iL
iM:
	vC = c + 24
	vD = vC + lC
	dS = 64 - lC
	if uint32(j) < uint32(dS) {
		goto jL
	}
	if dS != 0 {
		goto jM
	}
jN:
	m.StepsLeft = b - 1
	OX = Fn2429(m, c, vC, 64)
	a = m.M
	b = m.StepsLeft
	lD = l0 + dS
	dT = j - dS
	goto iN
jL:
	if j == 0 {
		goto A
	}
	base.MemoryCopy(m, vD, l0, j)
	goto A
jM:
	base.MemoryCopy(m, vD, l0, dS)
	goto jN
iO:
	vE = lD
	lE = dT
	goto iP
iQ:
	vJ = vH
	vK = fa
	vL = vF
	goto iT
iR:
	base.MemoryFill(m, vH+dU, int32(0), fa)
	goto iS
iU:
	base.MemoryFill(m, vJ+dU, int32(0), vM)
	goto iV
iX:
	cd = c + 152
	fc = c + 304
	vO = 16
	if uint32(vO) <= uint32(dV) {
		goto jO
	}
	aB = dV
jP:
	lG = *(*int32)(unsafe.Add(a, uint32(cd)))
	vP = (lG + aB) & 536870911
	*(*int32)(unsafe.Add(a, uint32(cd))) = vP
	Po = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = Po + base.B2i32(uint32(vP) < uint32(lG)) + int32(uint32(aB)>>29)
	lH = lG & 63
	if lH != 0 {
		goto jQ
	}
	lI = fc
	dX = aB
jR:
	if uint32(dX) < 64 {
		goto jS
	}
	m.StepsLeft = b - 1
	Pq = Fn2429(m, cd, lI, dX&-64)
	a = m.M
	b = m.StepsLeft
	vS = Pq
	lJ = dX & 63
jT:
	if lJ == 0 {
		goto C
	}
	base.MemoryCopy(m, c+176, vS, lJ)
C:
	dV = dV - 16
	goto iW
jO:
	aB = vO
	goto jP
jQ:
	vQ = c + 176
	vR = vQ + lH
	dW = 64 - lH
	if uint32(aB) < uint32(dW) {
		goto jU
	}
	if dW != 0 {
		goto jV
	}
jW:
	m.StepsLeft = b - 1
	Pp = Fn2429(m, cd, vQ, 64)
	a = m.M
	b = m.StepsLeft
	lI = fc + dW
	dX = aB - dW
	goto jR
jU:
	if aB == 0 {
		goto C
	}
	base.MemoryCopy(m, vR, fc, aB)
	goto C
jV:
	base.MemoryCopy(m, vR, fc, dW)
	goto jW
jS:
	vS = lI
	lJ = dX
	goto jT
iZ:
	ce = c + 152
	if fd&1 != 0 {
		goto jX
	}
	dY = l0
jY:
	dZ = 1
	lK = *(*int32)(unsafe.Add(a, uint32(ce)))
	vT = (lK + dZ) & 536870911
	*(*int32)(unsafe.Add(a, uint32(ce))) = vT
	Pr = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = Pr + base.B2i32(uint32(vT) < uint32(lK)) + 0
	lL = lK & 63
	if lL != 0 {
		goto jZ
	}
	lM = dY
	d1 = dZ
j0:
	if uint32(d1) < 64 {
		goto j1
	}
	m.StepsLeft = b - 1
	Pt = Fn2429(m, ce, lM, d1&-64)
	a = m.M
	b = m.StepsLeft
	vW = Pt
	lN = d1 & 63
j2:
	if lN == 0 {
		goto ak
	}
	base.MemoryCopy(m, c+176, vW, lN)
ak:
	fd = int32(uint32(fd) >> 1)
	goto iY
jX:
	dY = c + 304
	goto jY
jZ:
	vU = c + 176
	vV = vU + lL
	d0 = 64 - lL
	if uint32(dZ) < uint32(d0) {
		goto j3
	}
	if d0 != 0 {
		goto j4
	}
j5:
	m.StepsLeft = b - 1
	Ps = Fn2429(m, ce, vU, 64)
	a = m.M
	b = m.StepsLeft
	lM = dY + d0
	d1 = dZ - d0
	goto j0
j3:
	base.MemoryCopy(m, vV, dY, dZ)
	goto ak
j4:
	base.MemoryCopy(m, vV, dY, d0)
	goto j5
j1:
	vW = lM
	lN = d1
	goto j2
i0:
	wf = v
	goto i5
i1:
	fo = v
	fp = d2
	fq = fe
	goto aj
i2:
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(vX)
	if vX == 0 {
		goto j6
	}
	fg = cf - 2
	lO = 0
	vY = 11246612
	fh = v + 1
	if base.B2i32(fh&3 == lO)|base.B2i32(fg == lO) != 0 {
		aC = fh
		bA = fg
		d3 = base.B2i32(fg != lO)
		bB = vY
		goto n
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(vZ)
	if vZ == 0 {
		cg = fh
		ch = fg
		ci = vY
		goto c
	}
	v0 = 3
	fi = cf - v0
	lP = 0
	v1 = 11246613
	fj = v + 2
	if base.B2i32(fj&v0 == lP)|base.B2i32(fi == lP) != 0 {
		aC = fj
		bA = fi
		d3 = base.B2i32(fi != lP)
		bB = v1
		goto n
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(v2)
	if v2 == 0 {
		cg = fj
		ch = fi
		ci = v1
		goto c
	}
	fk = cf - 4
	lQ = 0
	v3 = 3
	v4 = 11246614
	fl = v + v3
	if base.B2i32(fl&v3 == lQ)|base.B2i32(fk == lQ) != 0 {
		aC = fl
		bA = fk
		d3 = base.B2i32(fk != lQ)
		bB = v4
		goto n
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(v5)
	if v5 == 0 {
		cg = fl
		ch = fk
		ci = v4
		goto c
	}
	v6 = cf - 5
	aC = v + 4
	bA = v6
	d3 = base.B2i32(v6 != 0)
	bB = 11246615
	goto n
j6:
	cg = v
	ch = d2
	ci = fe
	goto c
i8:
	wt = wr
	wu = fv
	wv = wp
	goto jb
i9:
	base.MemoryFill(m, wr+d4, int32(0), fv)
	goto ja
jc:
	base.MemoryFill(m, wt+d4, int32(0), ww)
	goto jd
jf:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	wy = d5 & 1
	if wy != 0 {
		goto j7
	}
	fx = c + 304
	d8 = 16
	l5 = *(*int32)(unsafe.Add(a, uint32(c)))
	wD = (l5 + d8) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wD
	P3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P3 + base.B2i32(uint32(wD) < uint32(l5)) + 0
	l6 = l5 & 63
	if l6 != 0 {
		goto j8
	}
	l7 = fx
	ea = d8
j9:
	if uint32(ea) < 64 {
		goto ka
	}
	m.StepsLeft = b - 1
	P5 = Fn2429(m, c, l7, ea&-64)
	a = m.M
	b = m.StepsLeft
	wG = P5
	l8 = ea & 63
kb:
	if l8 == 0 {
		goto D
	}
	base.MemoryCopy(m, c+24, wG, l8)
D:
	wH = d5 & 65535
	P6 = base.I32_rem_u_s(wH, int32(3))
	if P6 != 0 {
		goto kc
	}
kd:
	Qa = base.I32_rem_u_s(wH, int32(7))
	if Qa != 0 {
		goto ke
	}
kf:
	if wy != 0 {
		goto kg
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c)))
	wU = (ml + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wU
	Qh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Qh + base.B2i32(uint32(wU) < uint32(ml)) + int32(uint32(j)>>29)
	mm = ml & 63
	if mm != 0 {
		goto kh
	}
	mn = l0
	ej = j
ki:
	if uint32(ej) < 64 {
		goto kj
	}
	m.StepsLeft = b - 1
	Qj = Fn2429(m, c, mn, ej&-64)
	a = m.M
	b = m.StepsLeft
	wX = Qj
	mo = ej & 63
kk:
	if mo == 0 {
		goto o
	}
	base.MemoryCopy(m, c+24, wX, mo)
o:
	wY = 1
	E = c + 304
	ek = c + 24
	wZ = *(*int32)(unsafe.Add(a, uint32(c)))
	w0 = 63
	mp = wZ & w0
	Qk = 128
	*(*uint8)(unsafe.Add(a, uint32(ek+mp))) = uint8(Qk)
	w1 = mp + wY
	fz = mp ^ w0
	if 7 < uint32(fz) {
		goto kl
	}
	if fz != 0 {
		goto km
	}
kn:
	w2 = 64
	m.StepsLeft = b - 1
	Ql = Fn2429(m, c, ek, w2)
	a = m.M
	b = m.StepsLeft
	Qm = *(*int32)(unsafe.Add(a, uint32(c)))
	w3 = 0
	w4 = w2
	w5 = Qm
ko:
	w6 = w4 - 8
	if w6 != 0 {
		goto kp
	}
kq:
	w7 = w5 << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w7
	*(*int32)(unsafe.Add(a, uint32(c))) = w7
	Qn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Qn
	m.StepsLeft = b - 1
	Qo = Fn2429(m, c, ek, 64)
	a = m.M
	b = m.StepsLeft
	Qp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(Qp)
	Qq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fA = 8
	Qr = int32(uint32(Qq) >> (uint(fA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(Qr)
	Qs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(Qs)
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(E)+3)) = uint8(Qt)
	Qu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(Qu)
	Qv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Qw = int32(uint32(Qv) >> (uint(fA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+5)) = uint8(Qw)
	Qx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(E)+6)) = uint8(Qx)
	Qy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(E)+7)) = uint8(Qy)
	Qz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(Qz)
	QA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	QB = int32(uint32(QA) >> (uint(fA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+9)) = uint8(QB)
	QC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(QC)
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(E)+11)) = uint8(QD)
	QE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(QE)
	QF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	QG = int32(uint32(QF) >> (uint(fA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+13)) = uint8(QG)
	QH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(E)+14)) = uint8(QH)
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(QI)
	m.StepsLeft = b - 1
	Fn6129(m, c, 152)
	a = m.M
	b = m.StepsLeft
	d5 = d5 + wY
	goto je
j7:
	lZ = *(*int32)(unsafe.Add(a, uint32(c)))
	wz = (lZ + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wz
	P0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P0 + base.B2i32(uint32(wz) < uint32(lZ)) + int32(uint32(j)>>29)
	l2 = lZ & 63
	if l2 != 0 {
		goto kr
	}
	l3 = l0
	d7 = j
ks:
	if uint32(d7) < 64 {
		goto kt
	}
	m.StepsLeft = b - 1
	P2 = Fn2429(m, c, l3, d7&-64)
	a = m.M
	b = m.StepsLeft
	wC = P2
	l4 = d7 & 63
ku:
	if l4 == 0 {
		goto E
	}
	base.MemoryCopy(m, c+24, wC, l4)
E:
	goto D
kr:
	wA = c + 24
	wB = wA + l2
	d6 = 64 - l2
	if uint32(j) < uint32(d6) {
		goto kv
	}
	if d6 != 0 {
		goto kw
	}
kx:
	m.StepsLeft = b - 1
	P1 = Fn2429(m, c, wA, 64)
	a = m.M
	b = m.StepsLeft
	l3 = l0 + d6
	d7 = j - d6
	goto ks
kv:
	if j == 0 {
		goto E
	}
	base.MemoryCopy(m, wB, l0, j)
	goto E
kw:
	base.MemoryCopy(m, wB, l0, d6)
	goto kx
kt:
	wC = l3
	l4 = d7
	goto ku
j8:
	wE = c + 24
	wF = wE + l6
	d9 = 64 - l6
	if uint32(d8) < uint32(d9) {
		goto ky
	}
	if d9 != 0 {
		goto kz
	}
kA:
	m.StepsLeft = b - 1
	P4 = Fn2429(m, c, wE, 64)
	a = m.M
	b = m.StepsLeft
	l7 = fx + d9
	ea = d8 - d9
	goto j9
ky:
	base.MemoryCopy(m, wF, fx, d8)
	goto D
kz:
	base.MemoryCopy(m, wF, fx, d9)
	goto kA
ka:
	wG = l7
	l8 = ea
	goto kb
kc:
	l9 = *(*int32)(unsafe.Add(a, uint32(c)))
	wI = (l9 + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wI
	P7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P7 + base.B2i32(uint32(wI) < uint32(l9)) + int32(uint32(n)>>29)
	ma = l9 & 63
	if ma != 0 {
		goto kB
	}
	mb = v
	ec = n
kC:
	if uint32(ec) < 64 {
		goto kD
	}
	m.StepsLeft = b - 1
	P9 = Fn2429(m, c, mb, ec&-64)
	a = m.M
	b = m.StepsLeft
	wL = P9
	mc = ec & 63
kE:
	if mc == 0 {
		goto F
	}
	base.MemoryCopy(m, c+24, wL, mc)
F:
	goto kd
kB:
	wJ = c + 24
	wK = wJ + ma
	eb = 64 - ma
	if uint32(n) < uint32(eb) {
		goto kF
	}
	if eb != 0 {
		goto kG
	}
kH:
	m.StepsLeft = b - 1
	P8 = Fn2429(m, c, wJ, 64)
	a = m.M
	b = m.StepsLeft
	mb = v + eb
	ec = n - eb
	goto kC
kF:
	if n == 0 {
		goto F
	}
	base.MemoryCopy(m, wK, v, n)
	goto F
kG:
	base.MemoryCopy(m, wK, v, eb)
	goto kH
kD:
	wL = mb
	mc = ec
	goto kE
ke:
	md = *(*int32)(unsafe.Add(a, uint32(c)))
	wM = (md + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wM
	Qb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Qb + base.B2i32(uint32(wM) < uint32(md)) + int32(uint32(j)>>29)
	me = md & 63
	if me != 0 {
		goto kI
	}
	mf = l0
	ee = j
kJ:
	if uint32(ee) < 64 {
		goto kK
	}
	m.StepsLeft = b - 1
	Qd = Fn2429(m, c, mf, ee&-64)
	a = m.M
	b = m.StepsLeft
	wP = Qd
	mg = ee & 63
kL:
	if mg == 0 {
		goto G
	}
	base.MemoryCopy(m, c+24, wP, mg)
G:
	goto kf
kI:
	wN = c + 24
	wO = wN + me
	ed = 64 - me
	if uint32(j) < uint32(ed) {
		goto kM
	}
	if ed != 0 {
		goto kN
	}
kO:
	m.StepsLeft = b - 1
	Qc = Fn2429(m, c, wN, 64)
	a = m.M
	b = m.StepsLeft
	mf = l0 + ed
	ee = j - ed
	goto kJ
kM:
	if j == 0 {
		goto G
	}
	base.MemoryCopy(m, wO, l0, j)
	goto G
kN:
	base.MemoryCopy(m, wO, l0, ed)
	goto kO
kK:
	wP = mf
	mg = ee
	goto kL
kg:
	fy = c + 304
	ef = 16
	mh = *(*int32)(unsafe.Add(a, uint32(c)))
	wQ = (mh + ef) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = wQ
	Qe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Qe + base.B2i32(uint32(wQ) < uint32(mh)) + 0
	mi = mh & 63
	if mi != 0 {
		goto kP
	}
	mj = fy
	eh = ef
kQ:
	if uint32(eh) < 64 {
		goto kR
	}
	m.StepsLeft = b - 1
	Qg = Fn2429(m, c, mj, eh&-64)
	a = m.M
	b = m.StepsLeft
	wT = Qg
	mk = eh & 63
kS:
	if mk == 0 {
		goto al
	}
	base.MemoryCopy(m, c+24, wT, mk)
al:
	goto o
kP:
	wR = c + 24
	wS = wR + mi
	eg = 64 - mi
	if uint32(ef) < uint32(eg) {
		goto kT
	}
	if eg != 0 {
		goto kU
	}
kV:
	m.StepsLeft = b - 1
	Qf = Fn2429(m, c, wR, 64)
	a = m.M
	b = m.StepsLeft
	mj = fy + eg
	eh = ef - eg
	goto kQ
kT:
	base.MemoryCopy(m, wS, fy, ef)
	goto al
kU:
	base.MemoryCopy(m, wS, fy, eg)
	goto kV
kR:
	wT = mj
	mk = eh
	goto kS
kh:
	wV = c + 24
	wW = wV + mm
	ei = 64 - mm
	if uint32(j) < uint32(ei) {
		goto kW
	}
	if ei != 0 {
		goto kX
	}
kY:
	m.StepsLeft = b - 1
	Qi = Fn2429(m, c, wV, 64)
	a = m.M
	b = m.StepsLeft
	mn = l0 + ei
	ej = j - ei
	goto ki
kW:
	if j == 0 {
		goto o
	}
	base.MemoryCopy(m, wW, l0, j)
	goto o
kX:
	base.MemoryCopy(m, wW, l0, ei)
	goto kY
kj:
	wX = mn
	mo = ej
	goto kk
kl:
	w3 = w1
	w4 = fz
	w5 = wZ
	goto ko
km:
	base.MemoryFill(m, w1+ek, int32(0), fz)
	goto kn
kp:
	base.MemoryFill(m, w3+ek, int32(0), w6)
	goto kq
jh:
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(mr&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(mq))) = uint8(QM)
	w8 = 1
	mq = mq + w8
	mr = int32(uint32(mr) >> 6)
	ms = ms - w8
	goto jg
jj:
	QQ = int32(*(*uint8)(unsafe.Add(a, uint32(mu&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(mt))) = uint8(QQ)
	w9 = 1
	mt = mt + w9
	mu = int32(uint32(mu) >> 6)
	mv = mv - w9
	goto ji
jl:
	QU = int32(*(*uint8)(unsafe.Add(a, uint32(mx&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(mw))) = uint8(QU)
	xa = 1
	mw = mw + xa
	mx = int32(uint32(mx) >> 6)
	my = my - xa
	goto jk
jn:
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(mA&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(QY)
	xb = 1
	mz = mz + xb
	mA = int32(uint32(mA) >> 6)
	mB = mB - xb
	goto jm
jp:
	Q2 = int32(*(*uint8)(unsafe.Add(a, uint32(mD&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(mC))) = uint8(Q2)
	xc = 1
	mC = mC + xc
	mD = int32(uint32(mD) >> 6)
	mE = mE - xc
	goto jo
jr:
	Q4 = int32(*(*uint8)(unsafe.Add(a, uint32(mG&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(mF))) = uint8(Q4)
	xd = 1
	mF = mF + xd
	mG = int32(uint32(mG) >> 6)
	mH = mH - xd
	goto jq
a:
	m.StepsLeft = b
	return 0
ju:
	base.MemoryCopy(m, xn, int32(11246608), el)
	goto jv
kZ:
	pI = 0
	goto ag
fd:
	mK = 36 - xp
	goto Z
fe:
	mK = 54 - xq
	goto Z
ff:
	xr = 0
	goto fg
fh:
	xA = xs
	xB = 0
	goto fk
fl:
	mP = xo
	aw = en
	xH = 0
	goto fo
fm:
	if uint32(xC-1000000000) < 3294968296 {
		goto kZ
	}
	xF = xC
	xG = xD + 1
	goto fn
k0:
	k9 = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = k9
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = k9
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = k9
	*(*int64)(unsafe.Add(a, uint32(aD))) = k9
	mR = 8564968
	mS = mQ
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xI = aD + int32(uint32(mS)>>3)&28
	Rj = *(*int32)(unsafe.Add(a, uint32(xI)))
	xJ = 1
	*(*int32)(unsafe.Add(a, uint32(xI))) = int32(int64(Rj) | int64(xJ<<(uint(mS)%32)))
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	if xK != 0 {
		mR = mR + xJ
		mS = xK
		goto k1
	}
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if xL == 0 {
		fC = aw
		goto v
	}
	mT = aw
	mU = xL
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rk = *(*int32)(unsafe.Add(a, uint32(aD+int32(uint32(mU)>>3)&28)))
	if int32(uint32(Rk)>>(uint(mU)%32))&1 != 0 {
		fC = mT
		goto v
	}
	mV = mT + 1
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(mV))))
	if xM != 0 {
		mT = mV
		mU = xM
		goto k2
	}
	fC = mV
	goto v
fp:
	Rh = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if Rh != 0 {
		goto k0
	}
	goto fq
fr:
	h = 0
	goto fu
fv:
	xY = h + 8
	xZ = base.B2i32(uint32(xY) < 32769)
	if xZ == 0 {
		goto k3
	}
	mZ = d - (h+23)&-16
	m.G0 = mZ
	x0 = mZ
	m0 = mZ
k4:
	m1 = m0&-8 + 8
	if h != 0 {
		goto k5
	}
k6:
	F = m1
	m2 = x0
	m3 = m1
	m4 = m0
	x1 = xZ
	goto fw
k3:
	m.StepsLeft = b - 1
	Rq = Fn4609(m, xY)
	a = m.M
	b = m.StepsLeft
	Rr = m.ExcPending
	if Rr != 0 {
		goto a
	}
	x0 = d
	m0 = Rq
	goto k4
k5:
	base.MemoryCopy(m, m1, l0, h)
	goto k6
fx:
	r = xN
	goto fy
fz:
	O = aw
	m5 = m2
	m6 = 0
	m7 = p
	goto fC
fA:
	base.MemoryCopy(m, fH, aw, r)
	goto fB
fD:
	fI = d + 448
	m8 = base.I32_wrap_i64(um)
	x3 = 256 - m8
	if uint32(x3) < uint32(h) {
		goto k7
	}
	bC = h
k8:
	if bC != 0 {
		goto k9
	}
la:
	un = um + base.I64_extend_i32_u(bC)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = un
	if uint64(un) < 129 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1360(m, fI, base.I32_wrap_i64(un)&-128, x)
	a = m.M
	b = m.StepsLeft
	YS = *(*int64)(unsafe.Add(a, uint32(x)+80))
	LQ = YS & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = LQ
	x4 = base.I32_wrap_i64(LQ)
	if x4 == 0 {
		goto am
	}
	base.MemoryCopy(m, fI, fI+(bC+m8)&-128, x4)
am:
	ck = F + bC
	aE = h - bC
	goto fE
k7:
	bC = x3
	goto k8
k9:
	base.MemoryCopy(m, fI+m8, F, bC)
	goto la
aa:
	nb = d + 448
	x9 = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fL != 0 {
		goto lb
	}
lc:
	nc = fL + x9
	if uint32(nc) < 128 {
		nd = nc
		goto an
	}
	ya = 128
	m.StepsLeft = b - 1
	Fn1360(m, nb, ya, x)
	a = m.M
	b = m.StepsLeft
	fM = nc - ya
	if fM == 0 {
		nd = fM
		goto an
	}
	base.MemoryCopy(m, nb, d+576, fM)
	nd = fM
an:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(nd)
	goto fH
ld:
	x8 = fJ
	fL = aE - (aE-1)&-128
	goto aa
fF:
	if ck&7 == 0 {
		x6 = aE & -128
		m.StepsLeft = b - 1
		Fn1360(m, ck, x6, x)
		a = m.M
		b = m.StepsLeft
		x7 = ck + x6
		na = aE & 127
		goto fG
	}
	x5 = d + 448
	fJ = ck
	m9 = aE
le:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(m9) < 129 {
		goto ld
	}
	fK = 128
	base.MemoryCopy(m, x5, fJ, fK)
	m.StepsLeft = b - 1
	Fn1360(m, x5, fK, x)
	a = m.M
	b = m.StepsLeft
	fJ = fJ + fK
	m9 = m9 - fK
	goto le
lb:
	base.MemoryCopy(m, nb+x9, x8, fL)
	goto lc
fI:
	fN = d + 448
	ne = base.I32_wrap_i64(uo)
	yb = 256 - ne
	if uint32(yb) < uint32(r) {
		goto lf
	}
	bD = r
lg:
	if bD != 0 {
		goto lh
	}
li:
	up = uo + base.I64_extend_i32_u(bD)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = up
	if uint64(up) < 129 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1360(m, fN, base.I32_wrap_i64(up)&-128, x)
	a = m.M
	b = m.StepsLeft
	YT = *(*int64)(unsafe.Add(a, uint32(x)+80))
	LR = YT & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = LR
	yc = base.I32_wrap_i64(LR)
	if yc == 0 {
		goto ao
	}
	base.MemoryCopy(m, fN, fN+(bD+ne)&-128, yc)
ao:
	cl = O + bD
	aF = r - bD
	goto fJ
lf:
	bD = yb
	goto lg
lh:
	base.MemoryCopy(m, fN+ne, O, bD)
	goto li
ab:
	nh = d + 448
	yh = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fQ != 0 {
		goto lj
	}
lk:
	ni = fQ + yh
	if uint32(ni) < 128 {
		nj = ni
		goto ap
	}
	yi = 128
	m.StepsLeft = b - 1
	Fn1360(m, nh, yi, x)
	a = m.M
	b = m.StepsLeft
	fR = ni - yi
	if fR == 0 {
		nj = fR
		goto ap
	}
	base.MemoryCopy(m, nh, d+576, fR)
	nj = fR
ap:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(nj)
	goto fM
ll:
	yg = fO
	fQ = aF - (aF-1)&-128
	goto ab
fK:
	if cl&7 == 0 {
		ye = aF & -128
		m.StepsLeft = b - 1
		Fn1360(m, cl, ye, x)
		a = m.M
		b = m.StepsLeft
		yf = cl + ye
		ng = aF & 127
		goto fL
	}
	yd = d + 448
	fO = cl
	nf = aF
lm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nf) < 129 {
		goto ll
	}
	fP = 128
	base.MemoryCopy(m, yd, fO, fP)
	m.StepsLeft = b - 1
	Fn1360(m, yd, fP, x)
	a = m.M
	b = m.StepsLeft
	fO = fO + fP
	nf = nf - fP
	goto lm
lj:
	base.MemoryCopy(m, nh+yh, yg, fQ)
	goto lk
fN:
	fS = d + 104
	nk = base.I32_wrap_i64(uq)
	yj = 256 - nk
	if uint32(yj) < uint32(h) {
		goto ln
	}
	bE = h
lo:
	if bE != 0 {
		goto lp
	}
lq:
	ur = uq + base.I64_extend_i32_u(bE)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = ur
	if uint64(ur) < 129 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1360(m, fS, base.I32_wrap_i64(ur)&-128, k)
	a = m.M
	b = m.StepsLeft
	YU = *(*int64)(unsafe.Add(a, uint32(k)+80))
	LS = YU & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = LS
	yk = base.I32_wrap_i64(LS)
	if yk == 0 {
		goto aq
	}
	base.MemoryCopy(m, fS, fS+(bE+nk)&-128, yk)
aq:
	cm = F + bE
	aG = h - bE
	goto fO
ln:
	bE = yj
	goto lo
lp:
	base.MemoryCopy(m, fS+nk, F, bE)
	goto lq
ac:
	nn = d + 104
	yp = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fV != 0 {
		goto lr
	}
ls:
	no = fV + yp
	if uint32(no) < 128 {
		np = no
		goto ar
	}
	yq = 128
	m.StepsLeft = b - 1
	Fn1360(m, nn, yq, k)
	a = m.M
	b = m.StepsLeft
	fW = no - yq
	if fW == 0 {
		np = fW
		goto ar
	}
	base.MemoryCopy(m, nn, d+232, fW)
	np = fW
ar:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(np)
	goto fR
lt:
	yo = fT
	fV = aG - (aG-1)&-128
	goto ac
fP:
	if cm&7 == 0 {
		ym = aG & -128
		m.StepsLeft = b - 1
		Fn1360(m, cm, ym, k)
		a = m.M
		b = m.StepsLeft
		yn = cm + ym
		nm = aG & 127
		goto fQ
	}
	yl = d + 104
	fT = cm
	nl = aG
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nl) < 129 {
		goto lt
	}
	fU = 128
	base.MemoryCopy(m, yl, fT, fU)
	m.StepsLeft = b - 1
	Fn1360(m, yl, fU, k)
	a = m.M
	b = m.StepsLeft
	fT = fT + fU
	nl = nl - fU
	goto lu
lr:
	base.MemoryCopy(m, nn+yp, yo, fV)
	goto ls
fS:
	fX = d + 104
	nq = base.I32_wrap_i64(us)
	yr = 256 - nq
	if uint32(yr) < uint32(r) {
		goto lv
	}
	bF = r
lw:
	if bF != 0 {
		goto lx
	}
ly:
	ut = us + base.I64_extend_i32_u(bF)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = ut
	if uint64(ut) < 129 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1360(m, fX, base.I32_wrap_i64(ut)&-128, k)
	a = m.M
	b = m.StepsLeft
	YV = *(*int64)(unsafe.Add(a, uint32(k)+80))
	LT = YV & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = LT
	ys = base.I32_wrap_i64(LT)
	if ys == 0 {
		goto as
	}
	base.MemoryCopy(m, fX, fX+(bF+nq)&-128, ys)
as:
	cn = O + bF
	aH = r - bF
	goto fT
lv:
	bF = yr
	goto lw
lx:
	base.MemoryCopy(m, fX+nq, O, bF)
	goto ly
ad:
	nt = d + 104
	yx = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if f0 != 0 {
		goto lz
	}
lA:
	nu = f0 + yx
	if uint32(nu) < 128 {
		nv = nu
		goto at
	}
	yy = 128
	m.StepsLeft = b - 1
	Fn1360(m, nt, yy, k)
	a = m.M
	b = m.StepsLeft
	f1 = nu - yy
	if f1 == 0 {
		nv = f1
		goto at
	}
	base.MemoryCopy(m, nt, d+232, f1)
	nv = f1
at:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(nv)
	goto fW
lB:
	yw = fY
	f0 = aH - (aH-1)&-128
	goto ad
fU:
	if cn&7 == 0 {
		yu = aH & -128
		m.StepsLeft = b - 1
		Fn1360(m, cn, yu, k)
		a = m.M
		b = m.StepsLeft
		yv = cn + yu
		ns = aH & 127
		goto fV
	}
	yt = d + 104
	fY = cn
	nr = aH
lC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nr) < 129 {
		goto lB
	}
	fZ = 128
	base.MemoryCopy(m, yt, fY, fZ)
	m.StepsLeft = b - 1
	Fn1360(m, yt, fZ, k)
	a = m.M
	b = m.StepsLeft
	fY = fY + fZ
	nr = nr - fZ
	goto lC
lz:
	base.MemoryCopy(m, nt+yx, yw, f0)
	goto lA
fX:
	f2 = d + 104
	nw = base.I32_wrap_i64(uu)
	yz = 256 - nw
	if uint32(yz) < uint32(h) {
		goto lD
	}
	bG = h
lE:
	if bG != 0 {
		goto lF
	}
lG:
	uv = uu + base.I64_extend_i32_u(bG)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = uv
	if uint64(uv) < 129 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1360(m, f2, base.I32_wrap_i64(uv)&-128, k)
	a = m.M
	b = m.StepsLeft
	YW = *(*int64)(unsafe.Add(a, uint32(k)+80))
	LU = YW & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = LU
	yA = base.I32_wrap_i64(LU)
	if yA == 0 {
		goto au
	}
	base.MemoryCopy(m, f2, f2+(bG+nw)&-128, yA)
au:
	co = F + bG
	aI = h - bG
	goto fY
lD:
	bG = yz
	goto lE
lF:
	base.MemoryCopy(m, f2+nw, F, bG)
	goto lG
ae:
	nz = d + 104
	yF = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if f5 != 0 {
		goto lH
	}
lI:
	nA = f5 + yF
	if uint32(nA) < 128 {
		nB = nA
		goto av
	}
	yG = 128
	m.StepsLeft = b - 1
	Fn1360(m, nz, yG, k)
	a = m.M
	b = m.StepsLeft
	f6 = nA - yG
	if f6 == 0 {
		nB = f6
		goto av
	}
	base.MemoryCopy(m, nz, d+232, f6)
	nB = f6
av:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(nB)
	goto f1
lJ:
	yE = f3
	f5 = aI - (aI-1)&-128
	goto ae
fZ:
	if co&7 == 0 {
		yC = aI & -128
		m.StepsLeft = b - 1
		Fn1360(m, co, yC, k)
		a = m.M
		b = m.StepsLeft
		yD = co + yC
		ny = aI & 127
		goto f0
	}
	yB = d + 104
	f3 = co
	nx = aI
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nx) < 129 {
		goto lJ
	}
	f4 = 128
	base.MemoryCopy(m, yB, f3, f4)
	m.StepsLeft = b - 1
	Fn1360(m, yB, f4, k)
	a = m.M
	b = m.StepsLeft
	f3 = f3 + f4
	nx = nx - f4
	goto lK
lH:
	base.MemoryCopy(m, nz+yF, yE, f5)
	goto lI
f2:
	LX = LW + 1
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = LX
	bo = LX
	goto f3
f4:
	f7 = 240
	goto f5
f6:
	base.MemoryCopy(m, nC+yH, int32(9200416), yI)
	goto f7
f9:
	bp = *(*int64)(unsafe.Add(a, uint32(k+ep)))
	Mg = 56
	Mh = 65280
	Mi = 40
	Mj = 16711680
	Mk = 24
	Ml = 4278190080
	Mm = 8
	*(*int64)(unsafe.Add(a, uint32(f+ep))) = bp<<(uint(Mg)%64) | bp&Mh<<(uint(Mi)%64) | (bp&Mj<<(uint(Mk)%64) | bp&Ml<<(uint(Mm)%64)) | (int64(uint64(bp)>>(uint(Mm)%64))&Ml | int64(uint64(bp)>>(uint(Mk)%64))&Mj | (int64(uint64(bp)>>(uint(Mi)%64))&Mh | int64(uint64(bp)>>(uint(Mg)%64))))
	ep = ep + 8
	goto f8
gb:
	f8 = 64
	Y = d + 360
	ux = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	if base.B2i32(ux == 0) == 0 {
		goto lL
	}
	cr = f
	aJ = f8
lM:
	if 128 <= uint32(aJ) {
		goto lN
	}
	yO = cr
	nF = aJ
lO:
	if nF != 0 {
		yP = yO
		gc = nF
		goto aw
	}
lP:
	bH = bH + -64
	goto ga
lL:
	f9 = d + 448
	nD = base.I32_wrap_i64(ux)
	yK = 256 - nD
	if uint32(yK) < uint32(f8) {
		goto lQ
	}
	bI = f8
lR:
	if bI != 0 {
		goto lS
	}
lT:
	uy = ux + base.I64_extend_i32_u(bI)
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = uy
	if uint64(uy) < 129 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn1360(m, f9, base.I32_wrap_i64(uy)&-128, Y)
	a = m.M
	b = m.StepsLeft
	YX = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	Mn = YX & 127
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = Mn
	yL = base.I32_wrap_i64(Mn)
	if yL == 0 {
		goto ax
	}
	base.MemoryCopy(m, f9, f9+(bI+nD)&-128, yL)
ax:
	cr = f + bI
	aJ = f8 - bI
	goto lM
lQ:
	bI = yK
	goto lR
lS:
	base.MemoryCopy(m, f9+nD, f, bI)
	goto lT
aw:
	nG = d + 448
	yQ = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	if gc != 0 {
		goto lU
	}
lV:
	nH = gc + yQ
	if uint32(nH) < 128 {
		nI = nH
		goto ay
	}
	yR = 128
	m.StepsLeft = b - 1
	Fn1360(m, nG, yR, Y)
	a = m.M
	b = m.StepsLeft
	gd = nH - yR
	if gd == 0 {
		nI = gd
		goto ay
	}
	base.MemoryCopy(m, nG, d+576, gd)
	nI = gd
ay:
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = base.I64_extend_i32_u(nI)
	goto lP
lW:
	yP = ga
	gc = aJ - (aJ-1)&-128
	goto aw
lN:
	if cr&7 == 0 {
		yN = aJ & -128
		m.StepsLeft = b - 1
		Fn1360(m, cr, yN, Y)
		a = m.M
		b = m.StepsLeft
		yO = cr + yN
		nF = aJ & 127
		goto lO
	}
	yM = d + 448
	ga = cr
	nE = aJ
lX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nE) < 129 {
		goto lW
	}
	gb = 128
	base.MemoryCopy(m, yM, ga, gb)
	m.StepsLeft = b - 1
	Fn1360(m, yM, gb, Y)
	a = m.M
	b = m.StepsLeft
	ga = ga + gb
	nE = nE - gb
	goto lX
lU:
	base.MemoryCopy(m, nG+yQ, yP, gc)
	goto lV
gc:
	ge = d + 448
	nJ = base.I32_wrap_i64(uz)
	yS = 256 - nJ
	if uint32(yS) < uint32(bH) {
		goto lY
	}
	bJ = bH
lZ:
	if bJ != 0 {
		goto l0
	}
l1:
	uA = uz + base.I64_extend_i32_u(bJ)
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = uA
	if uint64(uA) < 129 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1360(m, ge, base.I32_wrap_i64(uA)&-128, Z)
	a = m.M
	b = m.StepsLeft
	YY = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	Mo = YY & 127
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = Mo
	yT = base.I32_wrap_i64(Mo)
	if yT == 0 {
		goto az
	}
	base.MemoryCopy(m, ge, ge+(bJ+nJ)&-128, yT)
az:
	cs = f + bJ
	aK = bH - bJ
	goto gd
lY:
	bJ = yS
	goto lZ
l0:
	base.MemoryCopy(m, ge+nJ, f, bJ)
	goto l1
af:
	nM = d + 448
	yY = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	if gh != 0 {
		goto l2
	}
l3:
	nN = gh + yY
	if uint32(nN) < 128 {
		nO = nN
		goto aA
	}
	yZ = 128
	m.StepsLeft = b - 1
	Fn1360(m, nM, yZ, Z)
	a = m.M
	b = m.StepsLeft
	gi = nN - yZ
	if gi == 0 {
		nO = gi
		goto aA
	}
	base.MemoryCopy(m, nM, d+576, gi)
	nO = gi
aA:
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = base.I64_extend_i32_u(nO)
	goto gg
l4:
	yX = gf
	gh = aK - (aK-1)&-128
	goto af
ge:
	if cs&7 == 0 {
		yV = aK & -128
		m.StepsLeft = b - 1
		Fn1360(m, cs, yV, Z)
		a = m.M
		b = m.StepsLeft
		yW = cs + yV
		nL = aK & 127
		goto gf
	}
	yU = d + 448
	gf = cs
	nK = aK
l5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nK) < 129 {
		goto l4
	}
	gg = 128
	base.MemoryCopy(m, yU, gf, gg)
	m.StepsLeft = b - 1
	Fn1360(m, yU, gg, Z)
	a = m.M
	b = m.StepsLeft
	gf = gf + gg
	nK = nK - gg
	goto l5
l2:
	base.MemoryCopy(m, nM+yY, yX, gh)
	goto l3
gi:
	if gj&1 != 0 {
		goto l6
	}
	ab = d + 360
	uD = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	if base.B2i32(uD == 0) == 0 {
		goto l7
	}
	cu = F
	aM = h
l8:
	if 128 <= uint32(aM) {
		goto l9
	}
	zc = cu
	nX = aM
ma:
	if nX != 0 {
		zd = zc
		gu = nX
		goto aB
	}
aC:
	gj = int32(uint32(gj) >> 1)
	goto gh
l6:
	gk = 64
	aa = d + 360
	uB = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	if base.B2i32(uB == 0) == 0 {
		goto mb
	}
	ct = f
	aL = gk
mc:
	if 128 <= uint32(aL) {
		goto md
	}
	y4 = ct
	nR = aL
me:
	if nR != 0 {
		y5 = y4
		gp = nR
		goto aD
	}
mf:
	goto aC
mb:
	gl = d + 448
	nP = base.I32_wrap_i64(uB)
	y0 = 256 - nP
	if uint32(y0) < uint32(gk) {
		goto mg
	}
	bK = gk
mh:
	if bK != 0 {
		goto mi
	}
mj:
	uC = uB + base.I64_extend_i32_u(bK)
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = uC
	if uint64(uC) < 129 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1360(m, gl, base.I32_wrap_i64(uC)&-128, aa)
	a = m.M
	b = m.StepsLeft
	YZ = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	Mp = YZ & 127
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = Mp
	y1 = base.I32_wrap_i64(Mp)
	if y1 == 0 {
		goto aE
	}
	base.MemoryCopy(m, gl, gl+(bK+nP)&-128, y1)
aE:
	ct = f + bK
	aL = gk - bK
	goto mc
mg:
	bK = y0
	goto mh
mi:
	base.MemoryCopy(m, gl+nP, f, bK)
	goto mj
aD:
	nS = d + 448
	y6 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	if gp != 0 {
		goto mk
	}
ml:
	nT = gp + y6
	if uint32(nT) < 128 {
		nU = nT
		goto aF
	}
	y7 = 128
	m.StepsLeft = b - 1
	Fn1360(m, nS, y7, aa)
	a = m.M
	b = m.StepsLeft
	gq = nT - y7
	if gq == 0 {
		nU = gq
		goto aF
	}
	base.MemoryCopy(m, nS, d+576, gq)
	nU = gq
aF:
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = base.I64_extend_i32_u(nU)
	goto mf
mm:
	y5 = gm
	gp = aL - (aL-1)&-128
	goto aD
md:
	if ct&7 == 0 {
		y3 = aL & -128
		m.StepsLeft = b - 1
		Fn1360(m, ct, y3, aa)
		a = m.M
		b = m.StepsLeft
		y4 = ct + y3
		nR = aL & 127
		goto me
	}
	y2 = d + 448
	gm = ct
	nQ = aL
mn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nQ) < 129 {
		goto mm
	}
	gn = 128
	base.MemoryCopy(m, y2, gm, gn)
	m.StepsLeft = b - 1
	Fn1360(m, y2, gn, aa)
	a = m.M
	b = m.StepsLeft
	gm = gm + gn
	nQ = nQ - gn
	goto mn
mk:
	base.MemoryCopy(m, nS+y6, y5, gp)
	goto ml
l7:
	gr = d + 448
	nV = base.I32_wrap_i64(uD)
	y8 = 256 - nV
	if uint32(y8) < uint32(h) {
		goto mo
	}
	bL = h
mp:
	if bL != 0 {
		goto mq
	}
mr:
	uE = uD + base.I64_extend_i32_u(bL)
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = uE
	if uint64(uE) < 129 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1360(m, gr, base.I32_wrap_i64(uE)&-128, ab)
	a = m.M
	b = m.StepsLeft
	Y0 = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	Mq = Y0 & 127
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = Mq
	y9 = base.I32_wrap_i64(Mq)
	if y9 == 0 {
		goto aG
	}
	base.MemoryCopy(m, gr, gr+(bL+nV)&-128, y9)
aG:
	cu = F + bL
	aM = h - bL
	goto l8
mo:
	bL = y8
	goto mp
mq:
	base.MemoryCopy(m, gr+nV, F, bL)
	goto mr
aB:
	nY = d + 448
	ze = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	if gu != 0 {
		goto ms
	}
mt:
	nZ = gu + ze
	if uint32(nZ) < 128 {
		n0 = nZ
		goto aH
	}
	zf = 128
	m.StepsLeft = b - 1
	Fn1360(m, nY, zf, ab)
	a = m.M
	b = m.StepsLeft
	gv = nZ - zf
	if gv == 0 {
		n0 = gv
		goto aH
	}
	base.MemoryCopy(m, nY, d+576, gv)
	n0 = gv
aH:
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = base.I64_extend_i32_u(n0)
	goto aC
mu:
	zd = gs
	gu = aM - (aM-1)&-128
	goto aB
l9:
	if cu&7 == 0 {
		zb = aM & -128
		m.StepsLeft = b - 1
		Fn1360(m, cu, zb, ab)
		a = m.M
		b = m.StepsLeft
		zc = cu + zb
		nX = aM & 127
		goto ma
	}
	za = d + 448
	gs = cu
	nW = aM
mv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nW) < 129 {
		goto mu
	}
	gt = 128
	base.MemoryCopy(m, za, gs, gt)
	m.StepsLeft = b - 1
	Fn1360(m, za, gt, ab)
	a = m.M
	b = m.StepsLeft
	gs = gs + gt
	nW = nW - gt
	goto mv
ms:
	base.MemoryCopy(m, nY+ze, zd, gu)
	goto mt
gj:
	Mt = Ms + 1
	*(*int64)(unsafe.Add(a, uint32(bM)+72)) = Mt
	bq = Mt
	goto gk
gl:
	gw = 240
	goto gm
gn:
	base.MemoryCopy(m, n1+zg, int32(9200416), zh)
	goto gp
gr:
	br = *(*int64)(unsafe.Add(a, uint32(bM+eq)))
	MI = 56
	MJ = 65280
	MK = 40
	ML = 16711680
	MM = 24
	MN = 4278190080
	MO = 8
	*(*int64)(unsafe.Add(a, uint32(f+eq))) = br<<(uint(MI)%64) | br&MJ<<(uint(MK)%64) | (br&ML<<(uint(MM)%64) | br&MN<<(uint(MO)%64)) | (int64(uint64(br)>>(uint(MO)%64))&MN | int64(uint64(br)>>(uint(MM)%64))&ML | (int64(uint64(br)>>(uint(MK)%64))&MJ | int64(uint64(br)>>(uint(MI)%64))))
	eq = eq + 8
	goto gq
gt:
	ac = d + 16
	uH = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	if base.B2i32(uH == 0) == 0 {
		goto mw
	}
	cv = F
	aN = h
mx:
	if 128 <= uint32(aN) {
		goto my
	}
	zn = cv
	n5 = aN
mz:
	if n5 != 0 {
		zo = zn
		gA = n5
		goto aI
	}
mA:
	n2 = n2 - 1
	goto gs
mw:
	gx = d + 104
	n3 = base.I32_wrap_i64(uH)
	zj = 256 - n3
	if uint32(zj) < uint32(h) {
		goto mB
	}
	bN = h
mC:
	if bN != 0 {
		goto mD
	}
mE:
	uI = uH + base.I64_extend_i32_u(bN)
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = uI
	if uint64(uI) < 129 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1360(m, gx, base.I32_wrap_i64(uI)&-128, ac)
	a = m.M
	b = m.StepsLeft
	Y1 = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	MP = Y1 & 127
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = MP
	zk = base.I32_wrap_i64(MP)
	if zk == 0 {
		goto aJ
	}
	base.MemoryCopy(m, gx, gx+(bN+n3)&-128, zk)
aJ:
	cv = F + bN
	aN = h - bN
	goto mx
mB:
	bN = zj
	goto mC
mD:
	base.MemoryCopy(m, gx+n3, F, bN)
	goto mE
aI:
	n6 = d + 104
	zp = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	if gA != 0 {
		goto mF
	}
mG:
	n7 = gA + zp
	if uint32(n7) < 128 {
		n8 = n7
		goto aK
	}
	zq = 128
	m.StepsLeft = b - 1
	Fn1360(m, n6, zq, ac)
	a = m.M
	b = m.StepsLeft
	gB = n7 - zq
	if gB == 0 {
		n8 = gB
		goto aK
	}
	base.MemoryCopy(m, n6, d+232, gB)
	n8 = gB
aK:
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = base.I64_extend_i32_u(n8)
	goto mA
mH:
	zo = gy
	gA = aN - (aN-1)&-128
	goto aI
my:
	if cv&7 == 0 {
		zm = aN & -128
		m.StepsLeft = b - 1
		Fn1360(m, cv, zm, ac)
		a = m.M
		b = m.StepsLeft
		zn = cv + zm
		n5 = aN & 127
		goto mz
	}
	zl = d + 104
	gy = cv
	n4 = aN
mI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n4) < 129 {
		goto mH
	}
	gz = 128
	base.MemoryCopy(m, zl, gy, gz)
	m.StepsLeft = b - 1
	Fn1360(m, zl, gz, ac)
	a = m.M
	b = m.StepsLeft
	gy = gy + gz
	n4 = n4 - gz
	goto mI
mF:
	base.MemoryCopy(m, n6+zp, zo, gA)
	goto mG
gu:
	MS = MR + 1
	*(*int64)(unsafe.Add(a, uint32(bO)+72)) = MS
	bs = MS
	goto gv
gw:
	gC = 240
	goto gx
gy:
	base.MemoryCopy(m, n9+zr, int32(9200416), zs)
	goto gz
gB:
	bt = *(*int64)(unsafe.Add(a, uint32(bO+er)))
	M7 = 56
	M8 = 65280
	M9 = 40
	Na = 16711680
	Nb = 24
	Nc = 4278190080
	Nd = 8
	*(*int64)(unsafe.Add(a, uint32(cw+er))) = bt<<(uint(M7)%64) | bt&M8<<(uint(M9)%64) | (bt&Na<<(uint(Nb)%64) | bt&Nc<<(uint(Nd)%64)) | (int64(uint64(bt)>>(uint(Nd)%64))&Nc | int64(uint64(bt)>>(uint(Nb)%64))&Na | (int64(uint64(bt)>>(uint(M9)%64))&M8 | int64(uint64(bt)>>(uint(M7)%64))))
	er = er + 8
	goto gA
gC:
	m.StepsLeft = b - 1
	Rt = Fn4609(m, h)
	a = m.M
	b = m.StepsLeft
	Ru = m.ExcPending
	if Ru != 0 {
		goto a
	}
	zu = m5
	J = Rt
	goto gD
gF:
	base.MemoryCopy(m, gD, cw, int32(64))
	zv = -64
	es = es + zv
	gD = gD - zv
	goto gE
gG:
	base.MemoryCopy(m, gD, cw, es)
	goto gH
gJ:
	ad = d + 16
	uL = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	if base.B2i32(uL == 0) == 0 {
		goto mJ
	}
	cx = O
	aO = r
mK:
	if 128 <= uint32(aO) {
		goto mL
	}
	zA = cx
	oe = aO
mM:
	if oe != 0 {
		zB = zA
		gH = oe
		goto aL
	}
mN:
	ob = ob + 1
	goto gI
mJ:
	gE = d + 104
	oc = base.I32_wrap_i64(uL)
	zw = 256 - oc
	if uint32(zw) < uint32(r) {
		goto mO
	}
	bP = r
mP:
	if bP != 0 {
		goto mQ
	}
mR:
	uM = uL + base.I64_extend_i32_u(bP)
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = uM
	if uint64(uM) < 129 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1360(m, gE, base.I32_wrap_i64(uM)&-128, ad)
	a = m.M
	b = m.StepsLeft
	Y2 = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	Ne = Y2 & 127
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = Ne
	zx = base.I32_wrap_i64(Ne)
	if zx == 0 {
		goto aM
	}
	base.MemoryCopy(m, gE, gE+(bP+oc)&-128, zx)
aM:
	cx = O + bP
	aO = r - bP
	goto mK
mO:
	bP = zw
	goto mP
mQ:
	base.MemoryCopy(m, gE+oc, O, bP)
	goto mR
aL:
	of = d + 104
	zC = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	if gH != 0 {
		goto mS
	}
mT:
	og = gH + zC
	if uint32(og) < 128 {
		oh = og
		goto aN
	}
	zD = 128
	m.StepsLeft = b - 1
	Fn1360(m, of, zD, ad)
	a = m.M
	b = m.StepsLeft
	gI = og - zD
	if gI == 0 {
		oh = gI
		goto aN
	}
	base.MemoryCopy(m, of, d+232, gI)
	oh = gI
aN:
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = base.I64_extend_i32_u(oh)
	goto mN
mU:
	zB = gF
	gH = aO - (aO-1)&-128
	goto aL
mL:
	if cx&7 == 0 {
		zz = aO & -128
		m.StepsLeft = b - 1
		Fn1360(m, cx, zz, ad)
		a = m.M
		b = m.StepsLeft
		zA = cx + zz
		oe = aO & 127
		goto mM
	}
	zy = d + 104
	gF = cx
	od = aO
mV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(od) < 129 {
		goto mU
	}
	gG = 128
	base.MemoryCopy(m, zy, gF, gG)
	m.StepsLeft = b - 1
	Fn1360(m, zy, gG, ad)
	a = m.M
	b = m.StepsLeft
	gF = gF + gG
	od = od - gG
	goto mV
mS:
	base.MemoryCopy(m, of+zC, zB, gH)
	goto mT
gK:
	Nh = Ng + 1
	*(*int64)(unsafe.Add(a, uint32(bQ)+72)) = Nh
	bu = Nh
	goto gL
gM:
	gJ = 240
	goto gN
gO:
	base.MemoryCopy(m, oi+zE, int32(9200416), zF)
	goto gP
gR:
	bv = *(*int64)(unsafe.Add(a, uint32(bQ+et)))
	Nw = 56
	Nx = 65280
	Ny = 40
	Nz = 16711680
	NA = 24
	NB = 4278190080
	NC = 8
	*(*int64)(unsafe.Add(a, uint32(cw+et))) = bv<<(uint(Nw)%64) | bv&Nx<<(uint(Ny)%64) | (bv&Nz<<(uint(NA)%64) | bv&NB<<(uint(NC)%64)) | (int64(uint64(bv)>>(uint(NC)%64))&NB | int64(uint64(bv)>>(uint(NA)%64))&Nz | (int64(uint64(bv)>>(uint(Ny)%64))&Nx | int64(uint64(bv)>>(uint(Nw)%64))))
	et = et + 8
	goto gQ
gS:
	base.MemoryCopy(m, cy, cw, r)
	goto gT
gV:
	Rw = base.I32_div_u_s(aP, int32(7))
	zH = 3
	Rx = base.I32_div_u_s(aP, zH)
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(cq))) = uO
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = uO
	*(*int64)(unsafe.Add(a, uint32(cq)+16)) = uO
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	zI = aP & 1
	if zI != 0 {
		goto mW
	}
	gP = 64
	af = d + 360
	uR = *(*int64)(unsafe.Add(a, uint32(af)+80))
	if base.B2i32(uR == 0) == 0 {
		goto mX
	}
	cA = f
	aR = gP
mY:
	if 128 <= uint32(aR) {
		goto mZ
	}
	zV = cA
	or = aR
m0:
	if or != 0 {
		zW = zV
		gT = or
		goto aO
	}
aP:
	if aP != Rx*zH {
		goto m1
	}
m2:
	if Rw*7 != aP {
		goto m3
	}
m4:
	if zI != 0 {
		goto m5
	}
	aj = d + 360
	uZ = *(*int64)(unsafe.Add(a, uint32(aj)+80))
	if base.B2i32(uZ == 0) == 0 {
		goto m6
	}
	cE = J
	aV = h
m7:
	if 128 <= uint32(aV) {
		goto m8
	}
	Ar = cE
	oP = aV
m9:
	if oP != 0 {
		As = Ar
		he = oP
		goto aQ
	}
aR:
	bX = d + 360
	NJ = *(*int64)(unsafe.Add(a, uint32(bX)+64))
	u1 = *(*int64)(unsafe.Add(a, uint32(bX)+80))
	W = NJ + u1
	*(*int64)(unsafe.Add(a, uint32(bX)+64)) = W
	NK = *(*int64)(unsafe.Add(a, uint32(bX)+72))
	if uint64(W) < uint64(NJ) {
		goto na
	}
	bw = NK
nb:
	oT = d + 448
	if 111 < uint64(u1) {
		goto nc
	}
	hg = 112
nd:
	Av = base.I32_wrap_i64(u1)
	Aw = hg - Av
	if Aw != 0 {
		goto ne
	}
nf:
	Ax = oT + hg
	NM = 37
	NN = 65280
	NO = 21
	NP = 16711680
	NQ = 5
	NR = 4278190080
	NS = 11
	NT = 1095216660480
	NU = 27
	NV = 280375465082880
	NW = 43
	NX = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(Ax+8))) = int64(uint64(W)>>53)&255 | (int64(uint64(W)>>(uint(NM)%64))&NN | (int64(uint64(W)>>(uint(NO)%64))&NP | (int64(uint64(W)>>(uint(NQ)%64))&NR | (W<<(uint(NS)%64)&NT | (W<<(uint(NU)%64)&NV | (W<<(uint(NW)%64)&NX | W<<59))))))
	NY = bw << 3
	NZ = 56
	*(*int64)(unsafe.Add(a, uint32(Ax))) = int64(uint64(bw)>>(uint(NM)%64))&NN | (int64(uint64(bw)>>(uint(NO)%64))&NP | (int64(uint64(bw)>>(uint(NQ)%64))&NR | (bw<<(uint(NS)%64)&NT | (bw<<(uint(NU)%64)&NV | (bw<<(uint(NW)%64)&NX | (NY|int64(uint64(W)>>61))<<(uint(NZ)%64)))))) | int64(uint64(NY)>>(uint(NZ)%64))
	m.StepsLeft = b - 1
	Fn1360(m, oT, hg+16, bX)
	a = m.M
	b = m.StepsLeft
	eu = 0
ng:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu != 64 {
		goto nh
	}
	aP = aP + 1
	goto gU
mW:
	ae = d + 360
	uP = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	if base.B2i32(uP == 0) == 0 {
		goto ni
	}
	cz = J
	aQ = h
nj:
	if 128 <= uint32(aQ) {
		goto nk
	}
	zN = cz
	ol = aQ
nl:
	if ol != 0 {
		zO = zN
		gN = ol
		goto aS
	}
nm:
	goto aP
ni:
	gK = d + 448
	oj = base.I32_wrap_i64(uP)
	zJ = 256 - oj
	if uint32(zJ) < uint32(h) {
		goto nn
	}
	bR = h
no:
	if bR != 0 {
		goto np
	}
nq:
	uQ = uP + base.I64_extend_i32_u(bR)
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = uQ
	if uint64(uQ) < 129 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1360(m, gK, base.I32_wrap_i64(uQ)&-128, ae)
	a = m.M
	b = m.StepsLeft
	Y3 = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	ND = Y3 & 127
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = ND
	zK = base.I32_wrap_i64(ND)
	if zK == 0 {
		goto aT
	}
	base.MemoryCopy(m, gK, gK+(bR+oj)&-128, zK)
aT:
	cz = J + bR
	aQ = h - bR
	goto nj
nn:
	bR = zJ
	goto no
np:
	base.MemoryCopy(m, gK+oj, J, bR)
	goto nq
aS:
	om = d + 448
	zP = *(*int32)(unsafe.Add(a, uint32(ae)+80))
	if gN != 0 {
		goto nr
	}
ns:
	on = gN + zP
	if uint32(on) < 128 {
		oo = on
		goto aU
	}
	zQ = 128
	m.StepsLeft = b - 1
	Fn1360(m, om, zQ, ae)
	a = m.M
	b = m.StepsLeft
	gO = on - zQ
	if gO == 0 {
		oo = gO
		goto aU
	}
	base.MemoryCopy(m, om, d+576, gO)
	oo = gO
aU:
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = base.I64_extend_i32_u(oo)
	goto nm
nt:
	zO = gL
	gN = aQ - (aQ-1)&-128
	goto aS
nk:
	if cz&7 == 0 {
		zM = aQ & -128
		m.StepsLeft = b - 1
		Fn1360(m, cz, zM, ae)
		a = m.M
		b = m.StepsLeft
		zN = cz + zM
		ol = aQ & 127
		goto nl
	}
	zL = d + 448
	gL = cz
	ok = aQ
nu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ok) < 129 {
		goto nt
	}
	gM = 128
	base.MemoryCopy(m, zL, gL, gM)
	m.StepsLeft = b - 1
	Fn1360(m, zL, gM, ae)
	a = m.M
	b = m.StepsLeft
	gL = gL + gM
	ok = ok - gM
	goto nu
nr:
	base.MemoryCopy(m, om+zP, zO, gN)
	goto ns
mX:
	gQ = d + 448
	op = base.I32_wrap_i64(uR)
	zR = 256 - op
	if uint32(zR) < uint32(gP) {
		goto nv
	}
	bS = gP
nw:
	if bS != 0 {
		goto nx
	}
ny:
	uS = uR + base.I64_extend_i32_u(bS)
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = uS
	if uint64(uS) < 129 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn1360(m, gQ, base.I32_wrap_i64(uS)&-128, af)
	a = m.M
	b = m.StepsLeft
	Y4 = *(*int64)(unsafe.Add(a, uint32(af)+80))
	NE = Y4 & 127
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = NE
	zS = base.I32_wrap_i64(NE)
	if zS == 0 {
		goto aV
	}
	base.MemoryCopy(m, gQ, gQ+(bS+op)&-128, zS)
aV:
	cA = f + bS
	aR = gP - bS
	goto mY
nv:
	bS = zR
	goto nw
nx:
	base.MemoryCopy(m, gQ+op, f, bS)
	goto ny
aO:
	os = d + 448
	zX = *(*int32)(unsafe.Add(a, uint32(af)+80))
	if gT != 0 {
		goto nz
	}
nA:
	ot = gT + zX
	if uint32(ot) < 128 {
		ou = ot
		goto aW
	}
	zY = 128
	m.StepsLeft = b - 1
	Fn1360(m, os, zY, af)
	a = m.M
	b = m.StepsLeft
	gU = ot - zY
	if gU == 0 {
		ou = gU
		goto aW
	}
	base.MemoryCopy(m, os, d+576, gU)
	ou = gU
aW:
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = base.I64_extend_i32_u(ou)
	goto aP
nB:
	zW = gR
	gT = aR - (aR-1)&-128
	goto aO
mZ:
	if cA&7 == 0 {
		zU = aR & -128
		m.StepsLeft = b - 1
		Fn1360(m, cA, zU, af)
		a = m.M
		b = m.StepsLeft
		zV = cA + zU
		or = aR & 127
		goto m0
	}
	zT = d + 448
	gR = cA
	oq = aR
nC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oq) < 129 {
		goto nB
	}
	gS = 128
	base.MemoryCopy(m, zT, gR, gS)
	m.StepsLeft = b - 1
	Fn1360(m, zT, gS, af)
	a = m.M
	b = m.StepsLeft
	gR = gR + gS
	oq = oq - gS
	goto nC
nz:
	base.MemoryCopy(m, os+zX, zW, gT)
	goto nA
m1:
	ag = d + 360
	uT = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	if base.B2i32(uT == 0) == 0 {
		goto nD
	}
	cB = cy
	aS = r
nE:
	if 128 <= uint32(aS) {
		goto nF
	}
	z3 = cB
	ox = aS
nG:
	if ox != 0 {
		z4 = z3
		gY = ox
		goto aX
	}
nH:
	goto m2
nD:
	gV = d + 448
	ov = base.I32_wrap_i64(uT)
	zZ = 256 - ov
	if uint32(zZ) < uint32(r) {
		goto nI
	}
	bT = r
nJ:
	if bT != 0 {
		goto nK
	}
nL:
	uU = uT + base.I64_extend_i32_u(bT)
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = uU
	if uint64(uU) < 129 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn1360(m, gV, base.I32_wrap_i64(uU)&-128, ag)
	a = m.M
	b = m.StepsLeft
	Y5 = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	NF = Y5 & 127
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = NF
	z0 = base.I32_wrap_i64(NF)
	if z0 == 0 {
		goto aY
	}
	base.MemoryCopy(m, gV, gV+(bT+ov)&-128, z0)
aY:
	cB = cy + bT
	aS = r - bT
	goto nE
nI:
	bT = zZ
	goto nJ
nK:
	base.MemoryCopy(m, gV+ov, cy, bT)
	goto nL
aX:
	oy = d + 448
	z5 = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	if gY != 0 {
		goto nM
	}
nN:
	oz = gY + z5
	if uint32(oz) < 128 {
		oA = oz
		goto aZ
	}
	z6 = 128
	m.StepsLeft = b - 1
	Fn1360(m, oy, z6, ag)
	a = m.M
	b = m.StepsLeft
	gZ = oz - z6
	if gZ == 0 {
		oA = gZ
		goto aZ
	}
	base.MemoryCopy(m, oy, d+576, gZ)
	oA = gZ
aZ:
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = base.I64_extend_i32_u(oA)
	goto nH
nO:
	z4 = gW
	gY = aS - (aS-1)&-128
	goto aX
nF:
	if cB&7 == 0 {
		z2 = aS & -128
		m.StepsLeft = b - 1
		Fn1360(m, cB, z2, ag)
		a = m.M
		b = m.StepsLeft
		z3 = cB + z2
		ox = aS & 127
		goto nG
	}
	z1 = d + 448
	gW = cB
	ow = aS
nP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ow) < 129 {
		goto nO
	}
	gX = 128
	base.MemoryCopy(m, z1, gW, gX)
	m.StepsLeft = b - 1
	Fn1360(m, z1, gX, ag)
	a = m.M
	b = m.StepsLeft
	gW = gW + gX
	ow = ow - gX
	goto nP
nM:
	base.MemoryCopy(m, oy+z5, z4, gY)
	goto nN
m3:
	ah = d + 360
	uV = *(*int64)(unsafe.Add(a, uint32(ah)+80))
	if base.B2i32(uV == 0) == 0 {
		goto nQ
	}
	cC = J
	aT = h
nR:
	if 128 <= uint32(aT) {
		goto nS
	}
	Ab = cC
	oD = aT
nT:
	if oD != 0 {
		Ac = Ab
		g3 = oD
		goto a0
	}
nU:
	goto m4
nQ:
	g0 = d + 448
	oB = base.I32_wrap_i64(uV)
	z7 = 256 - oB
	if uint32(z7) < uint32(h) {
		goto nV
	}
	bU = h
nW:
	if bU != 0 {
		goto nX
	}
nY:
	uW = uV + base.I64_extend_i32_u(bU)
	*(*int64)(unsafe.Add(a, uint32(ah)+80)) = uW
	if uint64(uW) < 129 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1360(m, g0, base.I32_wrap_i64(uW)&-128, ah)
	a = m.M
	b = m.StepsLeft
	Y6 = *(*int64)(unsafe.Add(a, uint32(ah)+80))
	NG = Y6 & 127
	*(*int64)(unsafe.Add(a, uint32(ah)+80)) = NG
	z8 = base.I32_wrap_i64(NG)
	if z8 == 0 {
		goto a1
	}
	base.MemoryCopy(m, g0, g0+(bU+oB)&-128, z8)
a1:
	cC = J + bU
	aT = h - bU
	goto nR
nV:
	bU = z7
	goto nW
nX:
	base.MemoryCopy(m, g0+oB, J, bU)
	goto nY
a0:
	oE = d + 448
	Ad = *(*int32)(unsafe.Add(a, uint32(ah)+80))
	if g3 != 0 {
		goto nZ
	}
n0:
	oF = g3 + Ad
	if uint32(oF) < 128 {
		oG = oF
		goto a2
	}
	Ae = 128
	m.StepsLeft = b - 1
	Fn1360(m, oE, Ae, ah)
	a = m.M
	b = m.StepsLeft
	g4 = oF - Ae
	if g4 == 0 {
		oG = g4
		goto a2
	}
	base.MemoryCopy(m, oE, d+576, g4)
	oG = g4
a2:
	*(*int64)(unsafe.Add(a, uint32(ah)+80)) = base.I64_extend_i32_u(oG)
	goto nU
n1:
	Ac = g1
	g3 = aT - (aT-1)&-128
	goto a0
nS:
	if cC&7 == 0 {
		Aa = aT & -128
		m.StepsLeft = b - 1
		Fn1360(m, cC, Aa, ah)
		a = m.M
		b = m.StepsLeft
		Ab = cC + Aa
		oD = aT & 127
		goto nT
	}
	z9 = d + 448
	g1 = cC
	oC = aT
n2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oC) < 129 {
		goto n1
	}
	g2 = 128
	base.MemoryCopy(m, z9, g1, g2)
	m.StepsLeft = b - 1
	Fn1360(m, z9, g2, ah)
	a = m.M
	b = m.StepsLeft
	g1 = g1 + g2
	oC = oC - g2
	goto n2
nZ:
	base.MemoryCopy(m, oE+Ad, Ac, g3)
	goto n0
m5:
	g5 = 64
	ai = d + 360
	uX = *(*int64)(unsafe.Add(a, uint32(ai)+80))
	if base.B2i32(uX == 0) == 0 {
		goto n3
	}
	cD = f
	aU = g5
n4:
	if 128 <= uint32(aU) {
		goto n5
	}
	Aj = cD
	oJ = aU
n6:
	if oJ != 0 {
		Ak = Aj
		g9 = oJ
		goto a3
	}
n7:
	goto aR
n3:
	g6 = d + 448
	oH = base.I32_wrap_i64(uX)
	Af = 256 - oH
	if uint32(Af) < uint32(g5) {
		goto n8
	}
	bV = g5
n9:
	if bV != 0 {
		goto oa
	}
ob:
	uY = uX + base.I64_extend_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(ai)+80)) = uY
	if uint64(uY) < 129 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn1360(m, g6, base.I32_wrap_i64(uY)&-128, ai)
	a = m.M
	b = m.StepsLeft
	Y7 = *(*int64)(unsafe.Add(a, uint32(ai)+80))
	NH = Y7 & 127
	*(*int64)(unsafe.Add(a, uint32(ai)+80)) = NH
	Ag = base.I32_wrap_i64(NH)
	if Ag == 0 {
		goto a4
	}
	base.MemoryCopy(m, g6, g6+(bV+oH)&-128, Ag)
a4:
	cD = f + bV
	aU = g5 - bV
	goto n4
n8:
	bV = Af
	goto n9
oa:
	base.MemoryCopy(m, g6+oH, f, bV)
	goto ob
a3:
	oK = d + 448
	Al = *(*int32)(unsafe.Add(a, uint32(ai)+80))
	if g9 != 0 {
		goto oc
	}
od:
	oL = g9 + Al
	if uint32(oL) < 128 {
		oM = oL
		goto a5
	}
	Am = 128
	m.StepsLeft = b - 1
	Fn1360(m, oK, Am, ai)
	a = m.M
	b = m.StepsLeft
	ha = oL - Am
	if ha == 0 {
		oM = ha
		goto a5
	}
	base.MemoryCopy(m, oK, d+576, ha)
	oM = ha
a5:
	*(*int64)(unsafe.Add(a, uint32(ai)+80)) = base.I64_extend_i32_u(oM)
	goto n7
oe:
	Ak = g7
	g9 = aU - (aU-1)&-128
	goto a3
n5:
	if cD&7 == 0 {
		Ai = aU & -128
		m.StepsLeft = b - 1
		Fn1360(m, cD, Ai, ai)
		a = m.M
		b = m.StepsLeft
		Aj = cD + Ai
		oJ = aU & 127
		goto n6
	}
	Ah = d + 448
	g7 = cD
	oI = aU
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oI) < 129 {
		goto oe
	}
	g8 = 128
	base.MemoryCopy(m, Ah, g7, g8)
	m.StepsLeft = b - 1
	Fn1360(m, Ah, g8, ai)
	a = m.M
	b = m.StepsLeft
	g7 = g7 + g8
	oI = oI - g8
	goto of
oc:
	base.MemoryCopy(m, oK+Al, Ak, g9)
	goto od
m6:
	hb = d + 448
	oN = base.I32_wrap_i64(uZ)
	An = 256 - oN
	if uint32(An) < uint32(h) {
		goto og
	}
	bW = h
oh:
	if bW != 0 {
		goto oi
	}
oj:
	u0 = uZ + base.I64_extend_i32_u(bW)
	*(*int64)(unsafe.Add(a, uint32(aj)+80)) = u0
	if uint64(u0) < 129 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1360(m, hb, base.I32_wrap_i64(u0)&-128, aj)
	a = m.M
	b = m.StepsLeft
	Y8 = *(*int64)(unsafe.Add(a, uint32(aj)+80))
	NI = Y8 & 127
	*(*int64)(unsafe.Add(a, uint32(aj)+80)) = NI
	Ao = base.I32_wrap_i64(NI)
	if Ao == 0 {
		goto a6
	}
	base.MemoryCopy(m, hb, hb+(bW+oN)&-128, Ao)
a6:
	cE = J + bW
	aV = h - bW
	goto m7
og:
	bW = An
	goto oh
oi:
	base.MemoryCopy(m, hb+oN, J, bW)
	goto oj
aQ:
	oQ = d + 448
	At = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	if he != 0 {
		goto ok
	}
ol:
	oR = he + At
	if uint32(oR) < 128 {
		oS = oR
		goto a7
	}
	Au = 128
	m.StepsLeft = b - 1
	Fn1360(m, oQ, Au, aj)
	a = m.M
	b = m.StepsLeft
	hf = oR - Au
	if hf == 0 {
		oS = hf
		goto a7
	}
	base.MemoryCopy(m, oQ, d+576, hf)
	oS = hf
a7:
	*(*int64)(unsafe.Add(a, uint32(aj)+80)) = base.I64_extend_i32_u(oS)
	goto aR
om:
	As = hc
	he = aV - (aV-1)&-128
	goto aQ
m8:
	if cE&7 == 0 {
		Aq = aV & -128
		m.StepsLeft = b - 1
		Fn1360(m, cE, Aq, aj)
		a = m.M
		b = m.StepsLeft
		Ar = cE + Aq
		oP = aV & 127
		goto m9
	}
	Ap = d + 448
	hc = cE
	oO = aV
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oO) < 129 {
		goto om
	}
	hd = 128
	base.MemoryCopy(m, Ap, hc, hd)
	m.StepsLeft = b - 1
	Fn1360(m, Ap, hd, aj)
	a = m.M
	b = m.StepsLeft
	hc = hc + hd
	oO = oO - hd
	goto on
ok:
	base.MemoryCopy(m, oQ+At, As, he)
	goto ol
na:
	NL = NK + 1
	*(*int64)(unsafe.Add(a, uint32(bX)+72)) = NL
	bw = NL
	goto nb
nc:
	hg = 240
	goto nd
ne:
	base.MemoryCopy(m, oT+Av, int32(9200416), Aw)
	goto nf
nh:
	bx = *(*int64)(unsafe.Add(a, uint32(bX+eu)))
	N0 = 56
	N1 = 65280
	N2 = 40
	N3 = 16711680
	N4 = 24
	N5 = 4278190080
	N6 = 8
	*(*int64)(unsafe.Add(a, uint32(f+eu))) = bx<<(uint(N0)%64) | bx&N1<<(uint(N2)%64) | (bx&N3<<(uint(N4)%64) | bx&N5<<(uint(N6)%64)) | (int64(uint64(bx)>>(uint(N6)%64))&N5 | int64(uint64(bx)>>(uint(N4)%64))&N3 | (int64(uint64(bx)>>(uint(N2)%64))&N1 | int64(uint64(bx)>>(uint(N0)%64))))
	eu = eu + 8
	goto ng
gW:
	AA = Az
	goto gX
gY:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = mP
	*(*int32)(unsafe.Add(a, uint32(d))) = 9199700
	AB = 120
	m.StepsLeft = b - 1
	AC = Fn399(m, oV, AB, 8564932, d)
	a = m.M
	b = m.StepsLeft
	Rz = m.ExcPending
	if Rz != 0 {
		goto a
	}
	hh = AB - AC
	AD = oV + AC
	goto gZ
g0:
	oW = hh
	goto g1
g2:
	ev = oW
	goto g3
g4:
	AG = AF
	goto g5
g6:
	RB = 36
	*(*uint8)(unsafe.Add(a, uint32(oX))) = uint8(RB)
	AH = 1
	AI = oX + AH
	AJ = oY - AH
	goto g7
g9:
	o2 = 1
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(o0&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(RF)
	hi = hi + o2
	oZ = oZ - o2
	hj = hj - o2
	o0 = int32(uint32(o0) >> 6)
	goto g8
hb:
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(o3&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(RJ)
	AM = 1
	hk = hk + AM
	hl = hl - AM
	o3 = int32(uint32(o3) >> 6)
	goto ha
hd:
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(o4&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(RN)
	AP = 1
	hm = hm + AP
	hn = hn - AP
	o4 = int32(uint32(o4) >> 6)
	goto hc
hf:
	o8 = 1
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(o6&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(RR)
	ho = ho + o8
	o5 = o5 - o8
	hp = hp - o8
	o6 = int32(uint32(o6) >> 6)
	goto he
hh:
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(o9&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hq))) = uint8(RV)
	AS = 1
	hq = hq + AS
	hr = hr - AS
	o9 = int32(uint32(o9) >> 6)
	goto hg
hj:
	RZ = int32(*(*uint8)(unsafe.Add(a, uint32(pa&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(RZ)
	AV = 1
	hs = hs + AV
	ht = ht - AV
	pa = int32(uint32(pa) >> 6)
	goto hi
hl:
	pe = 1
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(pc&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(R3)
	hu = hu + pe
	pb = pb - pe
	hv = hv - pe
	pc = int32(uint32(pc) >> 6)
	goto hk
hn:
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(pf&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(R7)
	AY = 1
	hw = hw + AY
	hx = hx - AY
	pf = int32(uint32(pf) >> 6)
	goto hm
hp:
	Sb = int32(*(*uint8)(unsafe.Add(a, uint32(pg&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(Sb)
	A1 = 1
	hy = hy + A1
	hz = hz - A1
	pg = int32(uint32(pg) >> 6)
	goto ho
hr:
	pk = 1
	Sf = int32(*(*uint8)(unsafe.Add(a, uint32(pi&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(Sf)
	hA = hA + pk
	ph = ph - pk
	hB = hB - pk
	pi = int32(uint32(pi) >> 6)
	goto hq
ht:
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(pl&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(Sj)
	A4 = 1
	hC = hC + A4
	hD = hD - A4
	pl = int32(uint32(pl) >> 6)
	goto hs
hv:
	Sn = int32(*(*uint8)(unsafe.Add(a, uint32(pm&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hE))) = uint8(Sn)
	A7 = 1
	hE = hE + A7
	hF = hF - A7
	pm = int32(uint32(pm) >> 6)
	goto hu
hx:
	pq = 1
	Sr = int32(*(*uint8)(unsafe.Add(a, uint32(po&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(Sr)
	hG = hG + pq
	pn = pn - pq
	hH = hH - pq
	po = int32(uint32(po) >> 6)
	goto hw
hz:
	Sv = int32(*(*uint8)(unsafe.Add(a, uint32(pr&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hI))) = uint8(Sv)
	Ba = 1
	hI = hI + Ba
	hJ = hJ - Ba
	pr = int32(uint32(pr) >> 6)
	goto hy
hB:
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(ps&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hK))) = uint8(Sz)
	Bd = 1
	hK = hK + Bd
	hL = hL - Bd
	ps = int32(uint32(ps) >> 6)
	goto hA
hD:
	pw = 1
	SD = int32(*(*uint8)(unsafe.Add(a, uint32(pu&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hM))) = uint8(SD)
	hM = hM + pw
	pt = pt - pw
	hN = hN - pw
	pu = int32(uint32(pu) >> 6)
	goto hC
hF:
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(px&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hO))) = uint8(SH)
	Bg = 1
	hO = hO + Bg
	hP = hP - Bg
	px = int32(uint32(px) >> 6)
	goto hE
hH:
	SL = int32(*(*uint8)(unsafe.Add(a, uint32(py&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hQ))) = uint8(SL)
	Bj = 1
	hQ = hQ + Bj
	hR = hR - Bj
	py = int32(uint32(py) >> 6)
	goto hG
hJ:
	pC = 1
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(pA&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hS))) = uint8(SP)
	hS = hS + pC
	pz = pz - pC
	hT = hT - pC
	pA = int32(uint32(pA) >> 6)
	goto hI
hL:
	ST = int32(*(*uint8)(unsafe.Add(a, uint32(pD&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(ST)
	Bm = 1
	hU = hU + Bm
	hV = hV - Bm
	pD = int32(uint32(pD) >> 6)
	goto hK
hN:
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(pE&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hW))) = uint8(SX)
	Bp = 1
	hW = hW + Bp
	hX = hX - Bp
	pE = int32(uint32(pE) >> 6)
	goto hM
hP:
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(pF&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(Bq))) = uint8(SZ)
	Bs = 1
	hY = hY + Bs
	hZ = hZ - Bs
	pF = int32(uint32(pF) >> 6)
	goto hO
hQ:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
	pG = Bt
	goto hR
hS:
	N9 = N8 + 1
	*(*int64)(unsafe.Add(a, uint32(aW)+72)) = N9
	by = N9
	goto hT
hU:
	h0 = 240
	goto hV
hW:
	base.MemoryCopy(m, pH+Bu, int32(9200416), Bv)
	goto hX
hZ:
	bz = *(*int64)(unsafe.Add(a, uint32(aW+ew)))
	Oo = 56
	Op = 65280
	Oq = 40
	Or = 16711680
	Os = 24
	Ot = 4278190080
	Ou = 8
	*(*int64)(unsafe.Add(a, uint32(f+ew))) = bz<<(uint(Oo)%64) | bz&Op<<(uint(Oq)%64) | (bz&Or<<(uint(Os)%64) | bz&Ot<<(uint(Ou)%64)) | (int64(uint64(bz)>>(uint(Ou)%64))&Ot | int64(uint64(bz)>>(uint(Os)%64))&Or | (int64(uint64(bz)>>(uint(Oq)%64))&Op | int64(uint64(bz)>>(uint(Oo)%64))))
	ew = ew + 8
	goto hY
h0:
	base.MemoryFill(m, J, int32(0), h)
	goto h1
h2:
	base.MemoryFill(m, cy, int32(0), r)
	goto h3
h4:
	if h != 0 {
		goto oo
	}
op:
	goto h5
oo:
	base.MemoryFill(m, m3, int32(0), h)
	goto op
h6:
	if r != 0 {
		goto oq
	}
or:
	goto h7
oq:
	base.MemoryFill(m, m6, int32(0), r)
	goto or
h8:
	m.StepsLeft = b - 1
	Fn4610(m, m4)
	a = m.M
	b = m.StepsLeft
	S1 = m.ExcPending
	if S1 != 0 {
		goto a
	}
	goto h9
ia:
	m.StepsLeft = b - 1
	Fn4610(m, m7)
	a = m.M
	b = m.StepsLeft
	S2 = m.ExcPending
	if S2 != 0 {
		goto a
	}
	goto ib
ic:
	base.MemoryFill(m, H, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4610(m, H)
	a = m.M
	b = m.StepsLeft
	S4 = m.ExcPending
	if S4 != 0 {
		goto a
	}
	A = p
	goto b
id:
	cG = 0
	goto ih
ii:
	base.MemoryCopy(m, BJ, H, cG)
	goto ij
os:
	sE = 0
	goto Y
cw:
	pM = 36 - BL
	goto R
cx:
	pM = 53 - BM
	goto R
cy:
	BN = 0
	goto cz
cA:
	BW = BO
	BX = 0
	goto cD
cE:
	ax = ez
	pR = BK
	B3 = 0
	goto cH
cF:
	if uint32(BY-1000000000) < 3294968296 {
		goto os
	}
	B1 = BZ + 1
	B2 = BY
	goto cG
ot:
	lc = 0
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = lc
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = lc
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = lc
	*(*int64)(unsafe.Add(a, uint32(aX))) = lc
	pT = 8564968
	pU = pS
ou:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B4 = aX + int32(uint32(pU)>>3)&28
	Tn = *(*int32)(unsafe.Add(a, uint32(B4)))
	B5 = 1
	*(*int32)(unsafe.Add(a, uint32(B4))) = int32(int64(Tn) | int64(B5<<(uint(pU)%32)))
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(pT))))
	if B6 != 0 {
		pT = pT + B5
		pU = B6
		goto ou
	}
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if B7 == 0 {
		h5 = ax
		goto u
	}
	pV = ax
	pW = B7
ov:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	To = *(*int32)(unsafe.Add(a, uint32(aX+int32(uint32(pW)>>3)&28)))
	if int32(uint32(To)>>(uint(pW)%32))&1 != 0 {
		h5 = pV
		goto u
	}
	pX = pV + 1
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(pX))))
	if B8 != 0 {
		pV = pX
		pW = B8
		goto ov
	}
	h5 = pX
	goto u
cI:
	Tl = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if Tl != 0 {
		goto ot
	}
	goto cJ
cK:
	i = 0
	goto cN
cO:
	Ck = i + 4
	Cl = base.B2i32(uint32(Ck) < 32769)
	if Cl == 0 {
		goto ow
	}
	p1 = e - (i+19)&-16
	m.G0 = p1
	Cm = p1
	p2 = p1
ox:
	p3 = p2&-4 + 4
	if i != 0 {
		goto oy
	}
oz:
	G = p3
	p4 = Cm
	p5 = p3
	p6 = p2
	Cn = Cl
	goto cP
ow:
	m.StepsLeft = b - 1
	Tu = Fn4609(m, Ck)
	a = m.M
	b = m.StepsLeft
	Tv = m.ExcPending
	if Tv != 0 {
		goto a
	}
	Cm = e
	p2 = Tu
	goto ox
oy:
	base.MemoryCopy(m, p3, l0, i)
	goto oz
cQ:
	s = B9
	goto cR
cS:
	h9 = p4 - (s+20)&-16
	ia = h9 + 4
	m.G0 = h9
	if s != 0 {
		goto oA
	}
oB:
	Tw = 0
	*(*uint8)(unsafe.Add(a, uint32(ia+s))) = uint8(Tw)
	P = ia
	p7 = h9
	p8 = ia
	p9 = h9
	goto cT
oA:
	base.MemoryCopy(m, ia, ax, s)
	goto oB
cU:
	ic = e + 224
	Cp = 128 - ib
	if uint32(Cp) < uint32(i) {
		goto oC
	}
	cI = i
oD:
	if cI != 0 {
		goto oE
	}
oF:
	qa = cI + ib
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qa
	if uint32(qa) < 65 {
		goto a8
	}
	Cq = qa & -64
	m.StepsLeft = b - 1
	Fn1357(m, ic, Cq, y)
	a = m.M
	b = m.StepsLeft
	Tx = *(*int32)(unsafe.Add(a, uint32(y)+40))
	qb = Tx & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qb
	if qb == 0 {
		goto a8
	}
	base.MemoryCopy(m, ic, ic+Cq, qb)
a8:
	cJ = G + cI
	aY = i - cI
	goto cV
oC:
	cI = Cp
	goto oD
oE:
	base.MemoryCopy(m, ic+ib, G, cI)
	goto oF
S:
	qe = e + 224
	Cx = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ie != 0 {
		goto oG
	}
oH:
	qf = ie + Cx
	if uint32(qf) < 64 {
		qg = qf
		goto a9
	}
	m.StepsLeft = b - 1
	Fn1357(m, qe, 64, y)
	a = m.M
	b = m.StepsLeft
	ig = qf + -64
	if ig == 0 {
		qg = ig
		goto a9
	}
	base.MemoryCopy(m, qe, e+288, ig)
	qg = ig
a9:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qg
	goto cY
oI:
	Cw = id
	ie = aY - (aY-1)&-64
	goto S
cW:
	if cJ&3 == 0 {
		Cu = aY & -64
		m.StepsLeft = b - 1
		Fn1357(m, cJ, Cu, y)
		a = m.M
		b = m.StepsLeft
		Cv = cJ + Cu
		qd = aY & 63
		goto cX
	}
	Cr = e + 224
	id = cJ
	qc = aY
oJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qc) < 65 {
		goto oI
	}
	Cs = 64
	base.MemoryCopy(m, Cr, id, Cs)
	m.StepsLeft = b - 1
	Fn1357(m, Cr, Cs, y)
	a = m.M
	b = m.StepsLeft
	Ct = -64
	id = id - Ct
	qc = qc + Ct
	goto oJ
oG:
	base.MemoryCopy(m, qe+Cx, Cw, ie)
	goto oH
cZ:
	ii = e + 224
	Cy = 128 - ih
	if uint32(Cy) < uint32(s) {
		goto oK
	}
	cK = s
oL:
	if cK != 0 {
		goto oM
	}
oN:
	qh = cK + ih
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qh
	if uint32(qh) < 65 {
		goto ba
	}
	Cz = qh & -64
	m.StepsLeft = b - 1
	Fn1357(m, ii, Cz, y)
	a = m.M
	b = m.StepsLeft
	Ty = *(*int32)(unsafe.Add(a, uint32(y)+40))
	qi = Ty & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qi
	if qi == 0 {
		goto ba
	}
	base.MemoryCopy(m, ii, ii+Cz, qi)
ba:
	cL = P + cK
	aZ = s - cK
	goto c0
oK:
	cK = Cy
	goto oL
oM:
	base.MemoryCopy(m, ii+ih, P, cK)
	goto oN
T:
	ql = e + 224
	CG = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ik != 0 {
		goto oO
	}
oP:
	qm = ik + CG
	if uint32(qm) < 64 {
		qn = qm
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1357(m, ql, 64, y)
	a = m.M
	b = m.StepsLeft
	il = qm + -64
	if il == 0 {
		qn = il
		goto bb
	}
	base.MemoryCopy(m, ql, e+288, il)
	qn = il
bb:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = qn
	goto c3
oQ:
	CF = ij
	ik = aZ - (aZ-1)&-64
	goto T
c1:
	if cL&3 == 0 {
		CD = aZ & -64
		m.StepsLeft = b - 1
		Fn1357(m, cL, CD, y)
		a = m.M
		b = m.StepsLeft
		CE = cL + CD
		qk = aZ & 63
		goto c2
	}
	CA = e + 224
	ij = cL
	qj = aZ
oR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qj) < 65 {
		goto oQ
	}
	CB = 64
	base.MemoryCopy(m, CA, ij, CB)
	m.StepsLeft = b - 1
	Fn1357(m, CA, CB, y)
	a = m.M
	b = m.StepsLeft
	CC = -64
	ij = ij - CC
	qj = qj + CC
	goto oR
oO:
	base.MemoryCopy(m, ql+CG, CF, ik)
	goto oP
c4:
	in = e + 52
	CH = 128 - im
	if uint32(CH) < uint32(i) {
		goto oS
	}
	cM = i
oT:
	if cM != 0 {
		goto oU
	}
oV:
	qo = cM + im
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qo
	if uint32(qo) < 65 {
		goto bc
	}
	CI = qo & -64
	m.StepsLeft = b - 1
	Fn1357(m, in, CI, l)
	a = m.M
	b = m.StepsLeft
	Tz = *(*int32)(unsafe.Add(a, uint32(l)+40))
	qp = Tz & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qp
	if qp == 0 {
		goto bc
	}
	base.MemoryCopy(m, in, in+CI, qp)
bc:
	cN = G + cM
	a0 = i - cM
	goto c5
oS:
	cM = CH
	goto oT
oU:
	base.MemoryCopy(m, in+im, G, cM)
	goto oV
U:
	qs = e + 52
	CP = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if ip != 0 {
		goto oW
	}
oX:
	qt = ip + CP
	if uint32(qt) < 64 {
		qu = qt
		goto bd
	}
	m.StepsLeft = b - 1
	Fn1357(m, qs, 64, l)
	a = m.M
	b = m.StepsLeft
	iq = qt + -64
	if iq == 0 {
		qu = iq
		goto bd
	}
	base.MemoryCopy(m, qs, e+116, iq)
	qu = iq
bd:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qu
	goto c8
oY:
	CO = io
	ip = a0 - (a0-1)&-64
	goto U
c6:
	if cN&3 == 0 {
		CM = a0 & -64
		m.StepsLeft = b - 1
		Fn1357(m, cN, CM, l)
		a = m.M
		b = m.StepsLeft
		CN = cN + CM
		qr = a0 & 63
		goto c7
	}
	CJ = e + 52
	io = cN
	qq = a0
oZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qq) < 65 {
		goto oY
	}
	CK = 64
	base.MemoryCopy(m, CJ, io, CK)
	m.StepsLeft = b - 1
	Fn1357(m, CJ, CK, l)
	a = m.M
	b = m.StepsLeft
	CL = -64
	io = io - CL
	qq = qq + CL
	goto oZ
oW:
	base.MemoryCopy(m, qs+CP, CO, ip)
	goto oX
c9:
	is = e + 52
	CQ = 128 - ir
	if uint32(CQ) < uint32(s) {
		goto o0
	}
	cO = s
o1:
	if cO != 0 {
		goto o2
	}
o3:
	qv = cO + ir
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qv
	if uint32(qv) < 65 {
		goto be
	}
	CR = qv & -64
	m.StepsLeft = b - 1
	Fn1357(m, is, CR, l)
	a = m.M
	b = m.StepsLeft
	TA = *(*int32)(unsafe.Add(a, uint32(l)+40))
	qw = TA & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qw
	if qw == 0 {
		goto be
	}
	base.MemoryCopy(m, is, is+CR, qw)
be:
	cP = P + cO
	a1 = s - cO
	goto da
o0:
	cO = CQ
	goto o1
o2:
	base.MemoryCopy(m, is+ir, P, cO)
	goto o3
V:
	qz = e + 52
	CY = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if iu != 0 {
		goto o4
	}
o5:
	qA = iu + CY
	if uint32(qA) < 64 {
		qB = qA
		goto bf
	}
	m.StepsLeft = b - 1
	Fn1357(m, qz, 64, l)
	a = m.M
	b = m.StepsLeft
	iv = qA + -64
	if iv == 0 {
		qB = iv
		goto bf
	}
	base.MemoryCopy(m, qz, e+116, iv)
	qB = iv
bf:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qB
	goto dd
o6:
	CX = it
	iu = a1 - (a1-1)&-64
	goto V
db:
	if cP&3 == 0 {
		CV = a1 & -64
		m.StepsLeft = b - 1
		Fn1357(m, cP, CV, l)
		a = m.M
		b = m.StepsLeft
		CW = cP + CV
		qy = a1 & 63
		goto dc
	}
	CS = e + 52
	it = cP
	qx = a1
o7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qx) < 65 {
		goto o6
	}
	CT = 64
	base.MemoryCopy(m, CS, it, CT)
	m.StepsLeft = b - 1
	Fn1357(m, CS, CT, l)
	a = m.M
	b = m.StepsLeft
	CU = -64
	it = it - CU
	qx = qx + CU
	goto o7
o4:
	base.MemoryCopy(m, qz+CY, CX, iu)
	goto o5
de:
	ix = e + 52
	CZ = 128 - iw
	if uint32(CZ) < uint32(i) {
		goto o8
	}
	cQ = i
o9:
	if cQ != 0 {
		goto pa
	}
pb:
	qC = cQ + iw
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qC
	if uint32(qC) < 65 {
		goto bg
	}
	C0 = qC & -64
	m.StepsLeft = b - 1
	Fn1357(m, ix, C0, l)
	a = m.M
	b = m.StepsLeft
	TB = *(*int32)(unsafe.Add(a, uint32(l)+40))
	qD = TB & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qD
	if qD == 0 {
		goto bg
	}
	base.MemoryCopy(m, ix, ix+C0, qD)
bg:
	cR = G + cQ
	a2 = i - cQ
	goto df
o8:
	cQ = CZ
	goto o9
pa:
	base.MemoryCopy(m, ix+iw, G, cQ)
	goto pb
W:
	qG = e + 52
	C7 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if iz != 0 {
		goto pc
	}
pd:
	qH = iz + C7
	if uint32(qH) < 64 {
		qI = qH
		goto bh
	}
	m.StepsLeft = b - 1
	Fn1357(m, qG, 64, l)
	a = m.M
	b = m.StepsLeft
	iA = qH + -64
	if iA == 0 {
		qI = iA
		goto bh
	}
	base.MemoryCopy(m, qG, e+116, iA)
	qI = iA
bh:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = qI
	goto di
pe:
	C6 = iy
	iz = a2 - (a2-1)&-64
	goto W
dg:
	if cR&3 == 0 {
		C4 = a2 & -64
		m.StepsLeft = b - 1
		Fn1357(m, cR, C4, l)
		a = m.M
		b = m.StepsLeft
		C5 = cR + C4
		qF = a2 & 63
		goto dh
	}
	C1 = e + 52
	iy = cR
	qE = a2
pf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qE) < 65 {
		goto pe
	}
	C2 = 64
	base.MemoryCopy(m, C1, iy, C2)
	m.StepsLeft = b - 1
	Fn1357(m, C1, C2, l)
	a = m.M
	b = m.StepsLeft
	C3 = -64
	iy = iy - C3
	qE = qE + C3
	goto pf
pc:
	base.MemoryCopy(m, qG+C7, C6, iz)
	goto pd
dj:
	Da = C9 + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = Da
	iC = Da
	goto dk
dl:
	iD = Db
	goto dm
dn:
	base.MemoryCopy(m, qJ+iB, int32(9199632), Dc)
	goto do
dq:
	Dk = *(*int32)(unsafe.Add(a, uint32(l+eB)))
	Dl = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eB))) = base.I32_rotr(Dk&Dl, int32(8)) | base.I32_rotr(Dk, int32(24))&Dl
	eB = eB + 4
	goto dp
ds:
	iE = 32
	ak = e + 180
	iF = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iF != 0 {
		goto pg
	}
	cT = g
	a3 = iE
ph:
	if 64 <= uint32(a3) {
		goto pi
	}
	Ds = cT
	qN = a3
pj:
	if qN != 0 {
		Dt = Ds
		iI = qN
		goto bi
	}
pk:
	bZ = bZ - 32
	goto dr
pg:
	iG = e + 224
	Dm = 128 - iF
	if uint32(Dm) < uint32(iE) {
		goto pl
	}
	cS = iE
pm:
	if cS != 0 {
		goto pn
	}
po:
	qK = cS + iF
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qK
	if uint32(qK) < 65 {
		goto bj
	}
	Dn = qK & -64
	m.StepsLeft = b - 1
	Fn1357(m, iG, Dn, ak)
	a = m.M
	b = m.StepsLeft
	TC = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	qL = TC & 63
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qL
	if qL == 0 {
		goto bj
	}
	base.MemoryCopy(m, iG, iG+Dn, qL)
bj:
	cT = g + cS
	a3 = iE - cS
	goto ph
pl:
	cS = Dm
	goto pm
pn:
	base.MemoryCopy(m, iG+iF, g, cS)
	goto po
bi:
	qO = e + 224
	Du = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iI != 0 {
		goto pp
	}
pq:
	qP = iI + Du
	if uint32(qP) < 64 {
		qQ = qP
		goto bk
	}
	m.StepsLeft = b - 1
	Fn1357(m, qO, 64, ak)
	a = m.M
	b = m.StepsLeft
	iJ = qP + -64
	if iJ == 0 {
		qQ = iJ
		goto bk
	}
	base.MemoryCopy(m, qO, e+288, iJ)
	qQ = iJ
bk:
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qQ
	goto pk
pr:
	Dt = iH
	iI = a3 - (a3-1)&-64
	goto bi
pi:
	if cT&3 == 0 {
		Dr = a3 & -64
		m.StepsLeft = b - 1
		Fn1357(m, cT, Dr, ak)
		a = m.M
		b = m.StepsLeft
		Ds = cT + Dr
		qN = a3 & 63
		goto pj
	}
	Do = e + 224
	iH = cT
	qM = a3
ps:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qM) < 65 {
		goto pr
	}
	Dp = 64
	base.MemoryCopy(m, Do, iH, Dp)
	m.StepsLeft = b - 1
	Fn1357(m, Do, Dp, ak)
	a = m.M
	b = m.StepsLeft
	Dq = -64
	iH = iH - Dq
	qM = qM + Dq
	goto ps
pp:
	base.MemoryCopy(m, qO+Du, Dt, iI)
	goto pq
dt:
	iL = e + 224
	Dv = 128 - iK
	if uint32(Dv) < uint32(bZ) {
		goto pt
	}
	cU = bZ
pu:
	if cU != 0 {
		goto pv
	}
pw:
	qR = cU + iK
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qR
	if uint32(qR) < 65 {
		goto bl
	}
	Dw = qR & -64
	m.StepsLeft = b - 1
	Fn1357(m, iL, Dw, al)
	a = m.M
	b = m.StepsLeft
	TD = *(*int32)(unsafe.Add(a, uint32(al)+40))
	qS = TD & 63
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qS
	if qS == 0 {
		goto bl
	}
	base.MemoryCopy(m, iL, iL+Dw, qS)
bl:
	cV = g + cU
	a4 = bZ - cU
	goto du
pt:
	cU = Dv
	goto pu
pv:
	base.MemoryCopy(m, iL+iK, g, cU)
	goto pw
X:
	qV = e + 224
	DD = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iN != 0 {
		goto px
	}
py:
	qW = iN + DD
	if uint32(qW) < 64 {
		qX = qW
		goto bm
	}
	m.StepsLeft = b - 1
	Fn1357(m, qV, 64, al)
	a = m.M
	b = m.StepsLeft
	iO = qW + -64
	if iO == 0 {
		qX = iO
		goto bm
	}
	base.MemoryCopy(m, qV, e+288, iO)
	qX = iO
bm:
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qX
	goto dx
pz:
	DC = iM
	iN = a4 - (a4-1)&-64
	goto X
dv:
	if cV&3 == 0 {
		DA = a4 & -64
		m.StepsLeft = b - 1
		Fn1357(m, cV, DA, al)
		a = m.M
		b = m.StepsLeft
		DB = cV + DA
		qU = a4 & 63
		goto dw
	}
	Dx = e + 224
	iM = cV
	qT = a4
pA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qT) < 65 {
		goto pz
	}
	Dy = 64
	base.MemoryCopy(m, Dx, iM, Dy)
	m.StepsLeft = b - 1
	Fn1357(m, Dx, Dy, al)
	a = m.M
	b = m.StepsLeft
	Dz = -64
	iM = iM - Dz
	qT = qT + Dz
	goto pA
px:
	base.MemoryCopy(m, qV+DD, DC, iN)
	goto py
dz:
	if iP&1 != 0 {
		goto pB
	}
	an = e + 180
	iW = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iW != 0 {
		goto pC
	}
	cZ = G
	a6 = i
pD:
	if 64 <= uint32(a6) {
		goto pE
	}
	DT = cZ
	q8 = a6
pF:
	if q8 != 0 {
		DU = DT
		iZ = q8
		goto bn
	}
bo:
	iP = int32(uint32(iP) >> 1)
	goto dy
pB:
	iQ = 32
	am = e + 180
	iR = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iR != 0 {
		goto pG
	}
	cX = g
	a5 = iQ
pH:
	if 64 <= uint32(a5) {
		goto pI
	}
	DK = cX
	q1 = a5
pJ:
	if q1 != 0 {
		DL = DK
		iU = q1
		goto bp
	}
pK:
	goto bo
pG:
	iS = e + 224
	DE = 128 - iR
	if uint32(DE) < uint32(iQ) {
		goto pL
	}
	cW = iQ
pM:
	if cW != 0 {
		goto pN
	}
pO:
	qY = cW + iR
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qY
	if uint32(qY) < 65 {
		goto bq
	}
	DF = qY & -64
	m.StepsLeft = b - 1
	Fn1357(m, iS, DF, am)
	a = m.M
	b = m.StepsLeft
	TE = *(*int32)(unsafe.Add(a, uint32(am)+40))
	qZ = TE & 63
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qZ
	if qZ == 0 {
		goto bq
	}
	base.MemoryCopy(m, iS, iS+DF, qZ)
bq:
	cX = g + cW
	a5 = iQ - cW
	goto pH
pL:
	cW = DE
	goto pM
pN:
	base.MemoryCopy(m, iS+iR, g, cW)
	goto pO
bp:
	q2 = e + 224
	DM = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iU != 0 {
		goto pP
	}
pQ:
	q3 = iU + DM
	if uint32(q3) < 64 {
		q4 = q3
		goto br
	}
	m.StepsLeft = b - 1
	Fn1357(m, q2, 64, am)
	a = m.M
	b = m.StepsLeft
	iV = q3 + -64
	if iV == 0 {
		q4 = iV
		goto br
	}
	base.MemoryCopy(m, q2, e+288, iV)
	q4 = iV
br:
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = q4
	goto pK
pR:
	DL = iT
	iU = a5 - (a5-1)&-64
	goto bp
pI:
	if cX&3 == 0 {
		DJ = a5 & -64
		m.StepsLeft = b - 1
		Fn1357(m, cX, DJ, am)
		a = m.M
		b = m.StepsLeft
		DK = cX + DJ
		q1 = a5 & 63
		goto pJ
	}
	DG = e + 224
	iT = cX
	q0 = a5
pS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q0) < 65 {
		goto pR
	}
	DH = 64
	base.MemoryCopy(m, DG, iT, DH)
	m.StepsLeft = b - 1
	Fn1357(m, DG, DH, am)
	a = m.M
	b = m.StepsLeft
	DI = -64
	iT = iT - DI
	q0 = q0 + DI
	goto pS
pP:
	base.MemoryCopy(m, q2+DM, DL, iU)
	goto pQ
pC:
	iX = e + 224
	DN = 128 - iW
	if uint32(DN) < uint32(i) {
		goto pT
	}
	cY = i
pU:
	if cY != 0 {
		goto pV
	}
pW:
	q5 = cY + iW
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = q5
	if uint32(q5) < 65 {
		goto bs
	}
	DO = q5 & -64
	m.StepsLeft = b - 1
	Fn1357(m, iX, DO, an)
	a = m.M
	b = m.StepsLeft
	TF = *(*int32)(unsafe.Add(a, uint32(an)+40))
	q6 = TF & 63
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = q6
	if q6 == 0 {
		goto bs
	}
	base.MemoryCopy(m, iX, iX+DO, q6)
bs:
	cZ = G + cY
	a6 = i - cY
	goto pD
pT:
	cY = DN
	goto pU
pV:
	base.MemoryCopy(m, iX+iW, G, cY)
	goto pW
bn:
	q9 = e + 224
	DV = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iZ != 0 {
		goto pX
	}
pY:
	ra = iZ + DV
	if uint32(ra) < 64 {
		rb = ra
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1357(m, q9, 64, an)
	a = m.M
	b = m.StepsLeft
	i0 = ra + -64
	if i0 == 0 {
		rb = i0
		goto bt
	}
	base.MemoryCopy(m, q9, e+288, i0)
	rb = i0
bt:
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = rb
	goto bo
pZ:
	DU = iY
	iZ = a6 - (a6-1)&-64
	goto bn
pE:
	if cZ&3 == 0 {
		DS = a6 & -64
		m.StepsLeft = b - 1
		Fn1357(m, cZ, DS, an)
		a = m.M
		b = m.StepsLeft
		DT = cZ + DS
		q8 = a6 & 63
		goto pF
	}
	DP = e + 224
	iY = cZ
	q7 = a6
p0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q7) < 65 {
		goto pZ
	}
	DQ = 64
	base.MemoryCopy(m, DP, iY, DQ)
	m.StepsLeft = b - 1
	Fn1357(m, DP, DQ, an)
	a = m.M
	b = m.StepsLeft
	DR = -64
	iY = iY - DR
	q7 = q7 + DR
	goto p0
pX:
	base.MemoryCopy(m, q9+DV, DU, iZ)
	goto pY
dA:
	DY = DX + 1
	*(*int32)(unsafe.Add(a, uint32(b0)+36)) = DY
	i2 = DY
	goto dB
dC:
	i3 = DZ
	goto dD
dE:
	base.MemoryCopy(m, rc+i1, int32(9199632), D0)
	goto dF
dH:
	D8 = *(*int32)(unsafe.Add(a, uint32(b0+eC)))
	D9 = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eC))) = base.I32_rotr(D8&D9, int32(8)) | base.I32_rotr(D8, int32(24))&D9
	eC = eC + 4
	goto dG
dJ:
	ao = e + 8
	i4 = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i4 != 0 {
		goto p1
	}
	c1 = G
	a7 = i
p2:
	if 64 <= uint32(a7) {
		goto p3
	}
	Eg = c1
	rh = a7
p4:
	if rh != 0 {
		Eh = Eg
		i7 = rh
		goto bu
	}
p5:
	rd = rd - 1
	goto dI
p1:
	i5 = e + 52
	Ea = 128 - i4
	if uint32(Ea) < uint32(i) {
		goto p6
	}
	c0 = i
p7:
	if c0 != 0 {
		goto p8
	}
p9:
	re = c0 + i4
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = re
	if uint32(re) < 65 {
		goto bv
	}
	Eb = re & -64
	m.StepsLeft = b - 1
	Fn1357(m, i5, Eb, ao)
	a = m.M
	b = m.StepsLeft
	TG = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	rf = TG & 63
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = rf
	if rf == 0 {
		goto bv
	}
	base.MemoryCopy(m, i5, i5+Eb, rf)
bv:
	c1 = G + c0
	a7 = i - c0
	goto p2
p6:
	c0 = Ea
	goto p7
p8:
	base.MemoryCopy(m, i5+i4, G, c0)
	goto p9
bu:
	ri = e + 52
	Ei = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i7 != 0 {
		goto qa
	}
qb:
	rj = i7 + Ei
	if uint32(rj) < 64 {
		rk = rj
		goto bw
	}
	m.StepsLeft = b - 1
	Fn1357(m, ri, 64, ao)
	a = m.M
	b = m.StepsLeft
	i8 = rj + -64
	if i8 == 0 {
		rk = i8
		goto bw
	}
	base.MemoryCopy(m, ri, e+116, i8)
	rk = i8
bw:
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = rk
	goto p5
qc:
	Eh = i6
	i7 = a7 - (a7-1)&-64
	goto bu
p3:
	if c1&3 == 0 {
		Ef = a7 & -64
		m.StepsLeft = b - 1
		Fn1357(m, c1, Ef, ao)
		a = m.M
		b = m.StepsLeft
		Eg = c1 + Ef
		rh = a7 & 63
		goto p4
	}
	Ec = e + 52
	i6 = c1
	rg = a7
qd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rg) < 65 {
		goto qc
	}
	Ed = 64
	base.MemoryCopy(m, Ec, i6, Ed)
	m.StepsLeft = b - 1
	Fn1357(m, Ec, Ed, ao)
	a = m.M
	b = m.StepsLeft
	Ee = -64
	i6 = i6 - Ee
	rg = rg + Ee
	goto qd
qa:
	base.MemoryCopy(m, ri+Ei, Eh, i7)
	goto qb
dK:
	El = Ek + 1
	*(*int32)(unsafe.Add(a, uint32(b2)+36)) = El
	ja = El
	goto dL
dM:
	jb = Em
	goto dN
dO:
	base.MemoryCopy(m, rl+i9, int32(9199632), En)
	goto dP
dR:
	Ev = *(*int32)(unsafe.Add(a, uint32(b2+eD)))
	Ew = 16711935
	*(*int32)(unsafe.Add(a, uint32(ay+eD))) = base.I32_rotr(Ev&Ew, int32(8)) | base.I32_rotr(Ev, int32(24))&Ew
	eD = eD + 4
	goto dQ
dS:
	m.StepsLeft = b - 1
	TH = Fn4609(m, i)
	a = m.M
	b = m.StepsLeft
	TI = m.ExcPending
	if TI != 0 {
		goto a
	}
	Ex = p7
	K = TH
	goto dT
dV:
	Y9 = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(b4)+24)) = Y9
	Za = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(b4)+16)) = Za
	Zb = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = Zb
	Zc = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = Zc
	Ey = 32
	b4 = b4 + Ey
	eE = eE - Ey
	goto dU
dW:
	base.MemoryCopy(m, b4, ay, eE)
	goto dX
dZ:
	ap = e + 8
	jc = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if jc != 0 {
		goto qe
	}
	c3 = P
	a8 = s
qf:
	if 64 <= uint32(a8) {
		goto qg
	}
	EG = c3
	rr = a8
qh:
	if rr != 0 {
		EH = EG
		jf = rr
		goto bx
	}
qi:
	rn = rn + 1
	goto dY
qe:
	jd = e + 52
	EA = 128 - jc
	if uint32(EA) < uint32(s) {
		goto qj
	}
	c2 = s
qk:
	if c2 != 0 {
		goto ql
	}
qm:
	ro = c2 + jc
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = ro
	if uint32(ro) < 65 {
		goto by
	}
	EB = ro & -64
	m.StepsLeft = b - 1
	Fn1357(m, jd, EB, ap)
	a = m.M
	b = m.StepsLeft
	TK = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	rp = TK & 63
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = rp
	if rp == 0 {
		goto by
	}
	base.MemoryCopy(m, jd, jd+EB, rp)
by:
	c3 = P + c2
	a8 = s - c2
	goto qf
qj:
	c2 = EA
	goto qk
ql:
	base.MemoryCopy(m, jd+jc, P, c2)
	goto qm
bx:
	rs = e + 52
	EI = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if jf != 0 {
		goto qn
	}
qo:
	rt = jf + EI
	if uint32(rt) < 64 {
		ru = rt
		goto bz
	}
	m.StepsLeft = b - 1
	Fn1357(m, rs, 64, ap)
	a = m.M
	b = m.StepsLeft
	jg = rt + -64
	if jg == 0 {
		ru = jg
		goto bz
	}
	base.MemoryCopy(m, rs, e+116, jg)
	ru = jg
bz:
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = ru
	goto qi
qp:
	EH = je
	jf = a8 - (a8-1)&-64
	goto bx
qg:
	if c3&3 == 0 {
		EF = a8 & -64
		m.StepsLeft = b - 1
		Fn1357(m, c3, EF, ap)
		a = m.M
		b = m.StepsLeft
		EG = c3 + EF
		rr = a8 & 63
		goto qh
	}
	EC = e + 52
	je = c3
	rq = a8
qq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rq) < 65 {
		goto qp
	}
	ED = 64
	base.MemoryCopy(m, EC, je, ED)
	m.StepsLeft = b - 1
	Fn1357(m, EC, ED, ap)
	a = m.M
	b = m.StepsLeft
	EE = -64
	je = je - EE
	rq = rq + EE
	goto qq
qn:
	base.MemoryCopy(m, rs+EI, EH, jf)
	goto qo
d0:
	EL = EK + 1
	*(*int32)(unsafe.Add(a, uint32(b5)+36)) = EL
	ji = EL
	goto d1
d2:
	jj = EM
	goto d3
d4:
	base.MemoryCopy(m, rv+jh, int32(9199632), EN)
	goto d5
d7:
	EV = *(*int32)(unsafe.Add(a, uint32(b5+eF)))
	EW = 16711935
	*(*int32)(unsafe.Add(a, uint32(ay+eF))) = base.I32_rotr(EV&EW, int32(8)) | base.I32_rotr(EV, int32(24))&EW
	eF = eF + 4
	goto d6
d8:
	base.MemoryCopy(m, c4, ay, s)
	goto d9
eb:
	TL = base.I32_div_u_s(a9, int32(7))
	EX = 3
	TM = base.I32_div_u_s(a9, EX)
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	EY = a9 & 1
	if EY != 0 {
		goto qr
	}
	jp = 32
	ar = e + 180
	jq = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jq != 0 {
		goto qs
	}
	c8 = g
	bb = jp
qt:
	if 64 <= uint32(bb) {
		goto qu
	}
	Fe = c8
	rG = bb
qv:
	if rG != 0 {
		Ff = Fe
		jt = rG
		goto bA
	}
bB:
	if a9 != TM*EX {
		goto qw
	}
qx:
	if TL*7 != a9 {
		goto qy
	}
qz:
	if EY != 0 {
		goto qA
	}
	av = e + 180
	jL = *(*int32)(unsafe.Add(a, uint32(av)+40))
	if jL != 0 {
		goto qB
	}
	dg = K
	bf = i
qC:
	if 64 <= uint32(bf) {
		goto qD
	}
	FO = dg
	r8 = bf
qE:
	if r8 != 0 {
		FP = FO
		jO = r8
		goto bC
	}
bD:
	b7 = e + 180
	FR = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(b7)+40))
	b8 = FR + jQ
	*(*int32)(unsafe.Add(a, uint32(b7)+32)) = b8
	FS = *(*int32)(unsafe.Add(a, uint32(b7)+36))
	if uint32(b8) < uint32(FR) {
		goto qF
	}
	jR = FS
qG:
	sc = e + 224
	FU = 56
	if uint32(jQ) < uint32(FU) {
		goto qH
	}
	jS = 120
qI:
	FV = jS - jQ
	if FV != 0 {
		goto qJ
	}
qK:
	FW = sc + jS
	FX = 5
	FY = 65280
	FZ = 11
	F0 = 16711680
	*(*int32)(unsafe.Add(a, uint32(FW)+4)) = int32(uint32(b8)>>21)&255 | (int32(uint32(b8)>>(uint(FX)%32))&FY | (b8<<(uint(FZ)%32)&F0 | b8<<27))
	F1 = jR << 3
	F2 = 24
	*(*int32)(unsafe.Add(a, uint32(FW))) = int32(uint32(jR)>>(uint(FX)%32))&FY | (jR<<(uint(FZ)%32)&F0 | (F1|int32(uint32(b8)>>29))<<(uint(F2)%32)) | int32(uint32(F1)>>(uint(F2)%32))
	m.StepsLeft = b - 1
	Fn1357(m, sc, jS+8, b7)
	a = m.M
	b = m.StepsLeft
	eG = 0
qL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eG != 32 {
		goto qM
	}
	a9 = a9 + 1
	goto ea
qr:
	aq = e + 180
	jk = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if jk != 0 {
		goto qN
	}
	c6 = K
	ba = i
qO:
	if 64 <= uint32(ba) {
		goto qP
	}
	E5 = c6
	rz = ba
qQ:
	if rz != 0 {
		E6 = E5
		jn = rz
		goto bE
	}
qR:
	goto bB
qN:
	jl = e + 224
	EZ = 128 - jk
	if uint32(EZ) < uint32(i) {
		goto qS
	}
	c5 = i
qT:
	if c5 != 0 {
		goto qU
	}
qV:
	rw = c5 + jk
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = rw
	if uint32(rw) < 65 {
		goto bF
	}
	E0 = rw & -64
	m.StepsLeft = b - 1
	Fn1357(m, jl, E0, aq)
	a = m.M
	b = m.StepsLeft
	TN = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	rx = TN & 63
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = rx
	if rx == 0 {
		goto bF
	}
	base.MemoryCopy(m, jl, jl+E0, rx)
bF:
	c6 = K + c5
	ba = i - c5
	goto qO
qS:
	c5 = EZ
	goto qT
qU:
	base.MemoryCopy(m, jl+jk, K, c5)
	goto qV
bE:
	rA = e + 224
	E7 = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if jn != 0 {
		goto qW
	}
qX:
	rB = jn + E7
	if uint32(rB) < 64 {
		rC = rB
		goto bG
	}
	m.StepsLeft = b - 1
	Fn1357(m, rA, 64, aq)
	a = m.M
	b = m.StepsLeft
	jo = rB + -64
	if jo == 0 {
		rC = jo
		goto bG
	}
	base.MemoryCopy(m, rA, e+288, jo)
	rC = jo
bG:
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = rC
	goto qR
qY:
	E6 = jm
	jn = ba - (ba-1)&-64
	goto bE
qP:
	if c6&3 == 0 {
		E4 = ba & -64
		m.StepsLeft = b - 1
		Fn1357(m, c6, E4, aq)
		a = m.M
		b = m.StepsLeft
		E5 = c6 + E4
		rz = ba & 63
		goto qQ
	}
	E1 = e + 224
	jm = c6
	ry = ba
qZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ry) < 65 {
		goto qY
	}
	E2 = 64
	base.MemoryCopy(m, E1, jm, E2)
	m.StepsLeft = b - 1
	Fn1357(m, E1, E2, aq)
	a = m.M
	b = m.StepsLeft
	E3 = -64
	jm = jm - E3
	ry = ry + E3
	goto qZ
qW:
	base.MemoryCopy(m, rA+E7, E6, jn)
	goto qX
qs:
	jr = e + 224
	E8 = 128 - jq
	if uint32(E8) < uint32(jp) {
		goto q0
	}
	c7 = jp
q1:
	if c7 != 0 {
		goto q2
	}
q3:
	rD = c7 + jq
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = rD
	if uint32(rD) < 65 {
		goto bH
	}
	E9 = rD & -64
	m.StepsLeft = b - 1
	Fn1357(m, jr, E9, ar)
	a = m.M
	b = m.StepsLeft
	TO = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	rE = TO & 63
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = rE
	if rE == 0 {
		goto bH
	}
	base.MemoryCopy(m, jr, jr+E9, rE)
bH:
	c8 = g + c7
	bb = jp - c7
	goto qt
q0:
	c7 = E8
	goto q1
q2:
	base.MemoryCopy(m, jr+jq, g, c7)
	goto q3
bA:
	rH = e + 224
	Fg = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jt != 0 {
		goto q4
	}
q5:
	rI = jt + Fg
	if uint32(rI) < 64 {
		rJ = rI
		goto bI
	}
	m.StepsLeft = b - 1
	Fn1357(m, rH, 64, ar)
	a = m.M
	b = m.StepsLeft
	ju = rI + -64
	if ju == 0 {
		rJ = ju
		goto bI
	}
	base.MemoryCopy(m, rH, e+288, ju)
	rJ = ju
bI:
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = rJ
	goto bB
q6:
	Ff = js
	jt = bb - (bb-1)&-64
	goto bA
qu:
	if c8&3 == 0 {
		Fd = bb & -64
		m.StepsLeft = b - 1
		Fn1357(m, c8, Fd, ar)
		a = m.M
		b = m.StepsLeft
		Fe = c8 + Fd
		rG = bb & 63
		goto qv
	}
	Fa = e + 224
	js = c8
	rF = bb
q7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rF) < 65 {
		goto q6
	}
	Fb = 64
	base.MemoryCopy(m, Fa, js, Fb)
	m.StepsLeft = b - 1
	Fn1357(m, Fa, Fb, ar)
	a = m.M
	b = m.StepsLeft
	Fc = -64
	js = js - Fc
	rF = rF + Fc
	goto q7
q4:
	base.MemoryCopy(m, rH+Fg, Ff, jt)
	goto q5
qw:
	as = e + 180
	jv = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jv != 0 {
		goto q8
	}
	da = c4
	bc = s
q9:
	if 64 <= uint32(bc) {
		goto ra
	}
	Fn = da
	rN = bc
rb:
	if rN != 0 {
		Fo = Fn
		jy = rN
		goto bJ
	}
rc:
	goto qx
q8:
	jw = e + 224
	Fh = 128 - jv
	if uint32(Fh) < uint32(s) {
		goto rd
	}
	c9 = s
re:
	if c9 != 0 {
		goto rf
	}
rg:
	rK = c9 + jv
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rK
	if uint32(rK) < 65 {
		goto bK
	}
	Fi = rK & -64
	m.StepsLeft = b - 1
	Fn1357(m, jw, Fi, as)
	a = m.M
	b = m.StepsLeft
	TP = *(*int32)(unsafe.Add(a, uint32(as)+40))
	rL = TP & 63
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rL
	if rL == 0 {
		goto bK
	}
	base.MemoryCopy(m, jw, jw+Fi, rL)
bK:
	da = c4 + c9
	bc = s - c9
	goto q9
rd:
	c9 = Fh
	goto re
rf:
	base.MemoryCopy(m, jw+jv, c4, c9)
	goto rg
bJ:
	rO = e + 224
	Fp = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jy != 0 {
		goto rh
	}
ri:
	rP = jy + Fp
	if uint32(rP) < 64 {
		rQ = rP
		goto bL
	}
	m.StepsLeft = b - 1
	Fn1357(m, rO, 64, as)
	a = m.M
	b = m.StepsLeft
	jz = rP + -64
	if jz == 0 {
		rQ = jz
		goto bL
	}
	base.MemoryCopy(m, rO, e+288, jz)
	rQ = jz
bL:
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rQ
	goto rc
rj:
	Fo = jx
	jy = bc - (bc-1)&-64
	goto bJ
ra:
	if da&3 == 0 {
		Fm = bc & -64
		m.StepsLeft = b - 1
		Fn1357(m, da, Fm, as)
		a = m.M
		b = m.StepsLeft
		Fn = da + Fm
		rN = bc & 63
		goto rb
	}
	Fj = e + 224
	jx = da
	rM = bc
rk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rM) < 65 {
		goto rj
	}
	Fk = 64
	base.MemoryCopy(m, Fj, jx, Fk)
	m.StepsLeft = b - 1
	Fn1357(m, Fj, Fk, as)
	a = m.M
	b = m.StepsLeft
	Fl = -64
	jx = jx - Fl
	rM = rM + Fl
	goto rk
rh:
	base.MemoryCopy(m, rO+Fp, Fo, jy)
	goto ri
qy:
	at = e + 180
	jA = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if jA != 0 {
		goto rl
	}
	dc = K
	bd = i
rm:
	if 64 <= uint32(bd) {
		goto rn
	}
	Fw = dc
	rU = bd
ro:
	if rU != 0 {
		Fx = Fw
		jD = rU
		goto bM
	}
rp:
	goto qz
rl:
	jB = e + 224
	Fq = 128 - jA
	if uint32(Fq) < uint32(i) {
		goto rq
	}
	db = i
rr:
	if db != 0 {
		goto rs
	}
rt:
	rR = db + jA
	*(*int32)(unsafe.Add(a, uint32(at)+40)) = rR
	if uint32(rR) < 65 {
		goto bN
	}
	Fr = rR & -64
	m.StepsLeft = b - 1
	Fn1357(m, jB, Fr, at)
	a = m.M
	b = m.StepsLeft
	TQ = *(*int32)(unsafe.Add(a, uint32(at)+40))
	rS = TQ & 63
	*(*int32)(unsafe.Add(a, uint32(at)+40)) = rS
	if rS == 0 {
		goto bN
	}
	base.MemoryCopy(m, jB, jB+Fr, rS)
bN:
	dc = K + db
	bd = i - db
	goto rm
rq:
	db = Fq
	goto rr
rs:
	base.MemoryCopy(m, jB+jA, K, db)
	goto rt
bM:
	rV = e + 224
	Fy = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if jD != 0 {
		goto ru
	}
rv:
	rW = jD + Fy
	if uint32(rW) < 64 {
		rX = rW
		goto bO
	}
	m.StepsLeft = b - 1
	Fn1357(m, rV, 64, at)
	a = m.M
	b = m.StepsLeft
	jE = rW + -64
	if jE == 0 {
		rX = jE
		goto bO
	}
	base.MemoryCopy(m, rV, e+288, jE)
	rX = jE
bO:
	*(*int32)(unsafe.Add(a, uint32(at)+40)) = rX
	goto rp
rw:
	Fx = jC
	jD = bd - (bd-1)&-64
	goto bM
rn:
	if dc&3 == 0 {
		Fv = bd & -64
		m.StepsLeft = b - 1
		Fn1357(m, dc, Fv, at)
		a = m.M
		b = m.StepsLeft
		Fw = dc + Fv
		rU = bd & 63
		goto ro
	}
	Fs = e + 224
	jC = dc
	rT = bd
rx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rT) < 65 {
		goto rw
	}
	Ft = 64
	base.MemoryCopy(m, Fs, jC, Ft)
	m.StepsLeft = b - 1
	Fn1357(m, Fs, Ft, at)
	a = m.M
	b = m.StepsLeft
	Fu = -64
	jC = jC - Fu
	rT = rT + Fu
	goto rx
ru:
	base.MemoryCopy(m, rV+Fy, Fx, jD)
	goto rv
qA:
	jF = 32
	au = e + 180
	jG = *(*int32)(unsafe.Add(a, uint32(au)+40))
	if jG != 0 {
		goto ry
	}
	de = g
	be = jF
rz:
	if 64 <= uint32(be) {
		goto rA
	}
	FF = de
	r1 = be
rB:
	if r1 != 0 {
		FG = FF
		jJ = r1
		goto bP
	}
rC:
	goto bD
ry:
	jH = e + 224
	Fz = 128 - jG
	if uint32(Fz) < uint32(jF) {
		goto rD
	}
	dd = jF
rE:
	if dd != 0 {
		goto rF
	}
rG:
	rY = dd + jG
	*(*int32)(unsafe.Add(a, uint32(au)+40)) = rY
	if uint32(rY) < 65 {
		goto bQ
	}
	FA = rY & -64
	m.StepsLeft = b - 1
	Fn1357(m, jH, FA, au)
	a = m.M
	b = m.StepsLeft
	TR = *(*int32)(unsafe.Add(a, uint32(au)+40))
	rZ = TR & 63
	*(*int32)(unsafe.Add(a, uint32(au)+40)) = rZ
	if rZ == 0 {
		goto bQ
	}
	base.MemoryCopy(m, jH, jH+FA, rZ)
bQ:
	de = g + dd
	be = jF - dd
	goto rz
rD:
	dd = Fz
	goto rE
rF:
	base.MemoryCopy(m, jH+jG, g, dd)
	goto rG
bP:
	r2 = e + 224
	FH = *(*int32)(unsafe.Add(a, uint32(au)+40))
	if jJ != 0 {
		goto rH
	}
rI:
	r3 = jJ + FH
	if uint32(r3) < 64 {
		r4 = r3
		goto bR
	}
	m.StepsLeft = b - 1
	Fn1357(m, r2, 64, au)
	a = m.M
	b = m.StepsLeft
	jK = r3 + -64
	if jK == 0 {
		r4 = jK
		goto bR
	}
	base.MemoryCopy(m, r2, e+288, jK)
	r4 = jK
bR:
	*(*int32)(unsafe.Add(a, uint32(au)+40)) = r4
	goto rC
rJ:
	FG = jI
	jJ = be - (be-1)&-64
	goto bP
rA:
	if de&3 == 0 {
		FE = be & -64
		m.StepsLeft = b - 1
		Fn1357(m, de, FE, au)
		a = m.M
		b = m.StepsLeft
		FF = de + FE
		r1 = be & 63
		goto rB
	}
	FB = e + 224
	jI = de
	r0 = be
rK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r0) < 65 {
		goto rJ
	}
	FC = 64
	base.MemoryCopy(m, FB, jI, FC)
	m.StepsLeft = b - 1
	Fn1357(m, FB, FC, au)
	a = m.M
	b = m.StepsLeft
	FD = -64
	jI = jI - FD
	r0 = r0 + FD
	goto rK
rH:
	base.MemoryCopy(m, r2+FH, FG, jJ)
	goto rI
qB:
	jM = e + 224
	FI = 128 - jL
	if uint32(FI) < uint32(i) {
		goto rL
	}
	df = i
rM:
	if df != 0 {
		goto rN
	}
rO:
	r5 = df + jL
	*(*int32)(unsafe.Add(a, uint32(av)+40)) = r5
	if uint32(r5) < 65 {
		goto bS
	}
	FJ = r5 & -64
	m.StepsLeft = b - 1
	Fn1357(m, jM, FJ, av)
	a = m.M
	b = m.StepsLeft
	TS = *(*int32)(unsafe.Add(a, uint32(av)+40))
	r6 = TS & 63
	*(*int32)(unsafe.Add(a, uint32(av)+40)) = r6
	if r6 == 0 {
		goto bS
	}
	base.MemoryCopy(m, jM, jM+FJ, r6)
bS:
	dg = K + df
	bf = i - df
	goto qC
rL:
	df = FI
	goto rM
rN:
	base.MemoryCopy(m, jM+jL, K, df)
	goto rO
bC:
	r9 = e + 224
	FQ = *(*int32)(unsafe.Add(a, uint32(av)+40))
	if jO != 0 {
		goto rP
	}
rQ:
	sa = jO + FQ
	if uint32(sa) < 64 {
		sb = sa
		goto bT
	}
	m.StepsLeft = b - 1
	Fn1357(m, r9, 64, av)
	a = m.M
	b = m.StepsLeft
	jP = sa + -64
	if jP == 0 {
		sb = jP
		goto bT
	}
	base.MemoryCopy(m, r9, e+288, jP)
	sb = jP
bT:
	*(*int32)(unsafe.Add(a, uint32(av)+40)) = sb
	goto bD
rR:
	FP = jN
	jO = bf - (bf-1)&-64
	goto bC
qD:
	if dg&3 == 0 {
		FN = bf & -64
		m.StepsLeft = b - 1
		Fn1357(m, dg, FN, av)
		a = m.M
		b = m.StepsLeft
		FO = dg + FN
		r8 = bf & 63
		goto qE
	}
	FK = e + 224
	jN = dg
	r7 = bf
rS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r7) < 65 {
		goto rR
	}
	FL = 64
	base.MemoryCopy(m, FK, jN, FL)
	m.StepsLeft = b - 1
	Fn1357(m, FK, FL, av)
	a = m.M
	b = m.StepsLeft
	FM = -64
	jN = jN - FM
	r7 = r7 + FM
	goto rS
rP:
	base.MemoryCopy(m, r9+FQ, FP, jO)
	goto rQ
qF:
	FT = FS + 1
	*(*int32)(unsafe.Add(a, uint32(b7)+36)) = FT
	jR = FT
	goto qG
qH:
	jS = FU
	goto qI
qJ:
	base.MemoryCopy(m, sc+jQ, int32(9199632), FV)
	goto qK
qM:
	F3 = *(*int32)(unsafe.Add(a, uint32(b7+eG)))
	F4 = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eG))) = base.I32_rotr(F3&F4, int32(8)) | base.I32_rotr(F3, int32(24))&F4
	eG = eG + 4
	goto qL
ec:
	F7 = F6
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = pR
	*(*int32)(unsafe.Add(a, uint32(e))) = 9199301
	F8 = 120
	m.StepsLeft = b - 1
	F9 = Fn399(m, se, F8, 8564932, e)
	a = m.M
	b = m.StepsLeft
	TU = m.ExcPending
	if TU != 0 {
		goto a
	}
	jT = F8 - F9
	Ga = se + F9
	goto ef
eg:
	sf = jT
	goto eh
ei:
	eH = sf
	goto ej
ek:
	Gd = Gc
	goto el
em:
	TW = 36
	*(*uint8)(unsafe.Add(a, uint32(sg))) = uint8(TW)
	Ge = 1
	Gf = sg + Ge
	Gg = sh - Ge
	goto en
ep:
	T0 = int32(*(*uint8)(unsafe.Add(a, uint32(si&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jU))) = uint8(T0)
	Gj = 1
	jU = jU + Gj
	si = int32(uint32(si) >> 6)
	jV = jV - Gj
	goto eo
er:
	T4 = int32(*(*uint8)(unsafe.Add(a, uint32(sj&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jW))) = uint8(T4)
	Gm = 1
	jW = jW + Gm
	jX = jX - Gm
	sj = int32(uint32(sj) >> 6)
	goto eq
et:
	sn = 1
	T8 = int32(*(*uint8)(unsafe.Add(a, uint32(sl&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jY))) = uint8(T8)
	jY = jY + sn
	sk = sk - sn
	jZ = jZ - sn
	sl = int32(uint32(sl) >> 6)
	goto es
ev:
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(so&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(Uc)
	Gp = 1
	j0 = j0 + Gp
	j1 = j1 - Gp
	so = int32(uint32(so) >> 6)
	goto eu
ex:
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(sp&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(Ug)
	Gs = 1
	j2 = j2 + Gs
	j3 = j3 - Gs
	sp = int32(uint32(sp) >> 6)
	goto ew
ez:
	st = 1
	Uk = int32(*(*uint8)(unsafe.Add(a, uint32(sr&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(Uk)
	j4 = j4 + st
	sq = sq - st
	j5 = j5 - st
	sr = int32(uint32(sr) >> 6)
	goto ey
eB:
	Uo = int32(*(*uint8)(unsafe.Add(a, uint32(su&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(j6))) = uint8(Uo)
	Gv = 1
	j6 = j6 + Gv
	j7 = j7 - Gv
	su = int32(uint32(su) >> 6)
	goto eA
eD:
	Us = int32(*(*uint8)(unsafe.Add(a, uint32(sv&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(j8))) = uint8(Us)
	Gy = 1
	j8 = j8 + Gy
	j9 = j9 - Gy
	sv = int32(uint32(sv) >> 6)
	goto eC
eF:
	sz = 1
	Uw = int32(*(*uint8)(unsafe.Add(a, uint32(sx&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(ka))) = uint8(Uw)
	ka = ka + sz
	sw = sw - sz
	kb = kb - sz
	sx = int32(uint32(sx) >> 6)
	goto eE
eH:
	UA = int32(*(*uint8)(unsafe.Add(a, uint32(sA&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(kc))) = uint8(UA)
	GB = 1
	kc = kc + GB
	kd = kd - GB
	sA = int32(uint32(sA) >> 6)
	goto eG
eJ:
	UC = int32(*(*uint8)(unsafe.Add(a, uint32(sB&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(ke))) = uint8(UC)
	GE = 1
	ke = ke + GE
	sB = int32(uint32(sB) >> 6)
	kf = kf - GE
	goto eI
eK:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
	sC = GF
	goto eL
eM:
	GI = GH + 1
	*(*int32)(unsafe.Add(a, uint32(bg)+36)) = GI
	kh = GI
	goto eN
eO:
	ki = GJ
	goto eP
eQ:
	base.MemoryCopy(m, sD+kg, int32(9199632), GK)
	goto eR
eT:
	GS = *(*int32)(unsafe.Add(a, uint32(bg+eI)))
	GT = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eI))) = base.I32_rotr(GS&GT, int32(8)) | base.I32_rotr(GS, int32(24))&GT
	eI = eI + 4
	goto eS
eU:
	base.MemoryFill(m, K, int32(0), i)
	goto eV
eW:
	base.MemoryFill(m, c4, int32(0), s)
	goto eX
eY:
	if i != 0 {
		goto rT
	}
rU:
	goto eZ
rT:
	base.MemoryFill(m, p5, int32(0), i)
	goto rU
e0:
	if s != 0 {
		goto rV
	}
rW:
	goto e1
rV:
	base.MemoryFill(m, p8, int32(0), s)
	goto rW
e2:
	m.StepsLeft = b - 1
	Fn4610(m, p6)
	a = m.M
	b = m.StepsLeft
	UE = m.ExcPending
	if UE != 0 {
		goto a
	}
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn4610(m, p9)
	a = m.M
	b = m.StepsLeft
	UF = m.ExcPending
	if UF != 0 {
		goto a
	}
	goto e5
e6:
	base.MemoryFill(m, I, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn4610(m, I)
	a = m.M
	b = m.StepsLeft
	UH = m.ExcPending
	if UH != 0 {
		goto a
	}
	A = p
	goto b
e7:
	di = 0
	goto fa
fb:
	base.MemoryCopy(m, G7, I, di)
	goto fc
cb:
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(z)+322)) = uint8(Ha)
	UX = int32(*(*uint8)(unsafe.Add(a, uint32(Ha)+uint32(_consts[53]))))
	UY = *(*int32)(unsafe.Add(a, uint32(UX&1<<2)+uint32(_consts[54])))
	Hb = UY
	goto cc
ce:
	sM = 1
	Hh = He - sM
	if Hh != 0 {
		sK = sK + sM
		sL = sL + sM
		He = Hh
		goto cd
	}
	Hi = 0
	goto cf
ch:
	sP = 1
	Hm = Hj - sP
	if Hm != 0 {
		sN = sN + sP
		sO = sO + sP
		Hj = Hm
		goto cg
	}
	Hn = 0
	goto ci
ck:
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = 0
	sT = 0
	kp = sT
	dk = Hq
	sU = sT
	sV = sT
	sW = sS
rX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kp == 4 {
		sX = kn << 2
		Hz = *(*int32)(unsafe.Add(a, uint32(dj+8)))
		*(*int32)(unsafe.Add(a, uint32(Hp+sX))) = Hz
		U3 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[55])))
		*(*int32)(unsafe.Add(a, uint32(km+sX))) = Hz ^ U3
		Hq = dk
		kn = kn + 1
		ko = sU ^ sV | ko
		sS = sW
		goto cj
	}
	Hr = 8
	Hs = sV << (uint(Hr) % 32)
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = Hs
	U1 = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	Ht = Hs | U1
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = Ht
	Hu = sU << (uint(Hr) % 32)
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = Hu
	Hv = int32(*(*int8)(unsafe.Add(a, uint32(dk))))
	Hw = Hu | Hv
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = Hw
	U2 = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if U2 != 0 {
		goto rY
	}
	Hx = Ho
rZ:
	if kp != 0 {
		goto r0
	}
	Hy = 0
r1:
	kp = kp + 1
	dk = Hx
	sU = Hw
	sV = Ht
	sW = Hy | sW
	goto rX
rY:
	Hx = dk + 1
	goto rZ
r0:
	Hy = Hv & 128
	goto r1
cm:
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = 0
	s1 = 0
	ks = s1
	dm = HC
	s2 = s1
	s3 = s1
	s4 = s0
r2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ks == 4 {
		s5 = kq << 2
		HL = *(*int32)(unsafe.Add(a, uint32(dl+8)))
		*(*int32)(unsafe.Add(a, uint32(HB+s5))) = HL
		U8 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[55])))
		*(*int32)(unsafe.Add(a, uint32(z+s5))) = HL ^ U8
		HC = dm
		kq = kq + 1
		kr = s2 ^ s3 | kr
		s0 = s4
		goto cl
	}
	HD = 8
	HE = s3 << (uint(HD) % 32)
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = HE
	U6 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	HF = HE | U6
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = HF
	HG = s2 << (uint(HD) % 32)
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = HG
	HH = int32(*(*int8)(unsafe.Add(a, uint32(dm))))
	HI = HG | HH
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = HI
	U7 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if U7 != 0 {
		goto r3
	}
	HJ = HA
r4:
	if ks != 0 {
		goto r5
	}
	HK = 0
r6:
	ks = ks + 1
	dm = HJ
	s2 = HI
	s3 = HF
	s4 = HK | s4
	goto r2
r3:
	HJ = dm + 1
	goto r4
r5:
	HK = HH & 128
	goto r6
Q:
	Vb = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(Vb)
	Vc = 12330
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(Vc)
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Vd != 42 {
		goto bU
	}
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Ve != 48 {
		goto bU
	}
	Vf = 49
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(Vf)
bU:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	HY = 0
	goto ct
t:
	*(*int32)(unsafe.Add(a, _consts[38])) = Hc
	goto Q
co:
	s8 = 1
	HR = HO - s8
	if HR != 0 {
		s6 = s6 + s8
		s7 = s7 + s8
		HO = HR
		goto cn
	}
	HS = 0
	goto cp
cr:
	tb = 1
	HW = HT - tb
	if HW != 0 {
		s9 = s9 + tb
		ta = ta + tb
		HT = HW
		goto cq
	}
	HX = 0
	goto cs
cu:
	if q&3 == 0 {
		dn = q
		goto p
	}
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Vg == 0 {
		goto r7
	}
	kt = q + 1
	if kt&3 == 0 {
		dn = kt
		goto p
	}
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(kt))))
	if Vh == 0 {
		eL = kt
		goto q
	}
	ku = q + 2
	if ku&3 == 0 {
		dn = ku
		goto p
	}
	Vi = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	if Vi == 0 {
		eL = ku
		goto q
	}
	HZ = 3
	kv = q + HZ
	if kv&HZ == 0 {
		dn = kv
		goto p
	}
	Vj = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	if Vj == 0 {
		eL = kv
		goto q
	}
	tc = q + 4
	if tc&3 != 0 {
		eL = tc
		goto q
	}
	dn = tc
p:
	H0 = dn - 5
	H1 = dn - 4
r8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H2 = 4
	H3 = H0 + H2
	td = H1 + H2
	H4 = *(*int32)(unsafe.Add(a, uint32(td)))
	H5 = -2139062144
	if (16843008-H4|H4)&H5 == H5 {
		H0 = H3
		H1 = td
		goto r8
	}
	H6 = H3
	te = td
r9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H7 = 1
	H8 = H6 + H7
	Vk = int32(*(*uint8)(unsafe.Add(a, uint32(te))))
	if Vk != 0 {
		H6 = H8
		te = te + H7
		goto r9
	}
	eL = H8
q:
	do = eL - q
sa:
	m.StepsLeft = b - 1
	eM = Fn4609(m, do&-8+24)
	a = m.M
	b = m.StepsLeft
	Vl = m.ExcPending
	if Vl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eM))) = 94489280513
	H9 = eM + 16
	if do != 0 {
		goto sb
	}
sc:
	Vm = 0
	*(*uint8)(unsafe.Add(a, uint32(do+H9))) = uint8(Vm)
	Ia = eM
	goto cv
r7:
	do = 0
	goto sa
sb:
	base.MemoryCopy(m, H9, q, do)
	goto sc
b1:
	Vo = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(Vo)
	Vp = m.G0
	B = Vp - 800
	m.G0 = B
	tf = B + 32
	kw = p
sd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kw == 8 {
		goto se
	}
	Ie = 0
	tg = Ie
	dp = Ie
sf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dp != 64 {
		goto sg
	}
	tf = tf - -64
	kw = kw + 1
	goto sd
se:
	th = B + 96
	ti = 11176960
	kx = p
sh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kx == 4 {
		goto si
	}
	tj = ti
	ky = 0
sj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ky == 64 {
		goto sk
	}
	Vr = int32(*(*uint8)(unsafe.Add(a, uint32(ky+(B+32+kx<<7)))))
	eN = 0
sl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN != 64 {
		goto sm
	}
	tj = tj - -64
	ky = ky + 1
	goto sj
sg:
	If = 16
	Ig = 1
	Vq = int32(*(*uint8)(unsafe.Add(a, uint32(kw<<6+9198400+dp&32+tg&If+int32(uint32(dp)>>(uint(Ig)%32))&15))))
	*(*uint8)(unsafe.Add(a, uint32(tf+dp))) = uint8(Vq)
	tg = tg + If
	dp = dp + Ig
	goto sf
sk:
	th = th + 128
	ti = ti + 4096
	kx = kx + 1
	goto sh
si:
	ca = 0
sn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca != 64 {
		goto so
	}
	dq = 0
sp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 56 {
		goto sq
	}
	VH = 255
	*(*uint8)(unsafe.Add(a, uint32(B+672+dq))) = uint8(VH)
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(B+VI+735))) = uint8(dq)
	dq = dq + 1
	goto sp
sm:
	Vs = int32(*(*uint8)(unsafe.Add(a, uint32(th+eN))))
	Vt = Vr<<4 | Vs
	*(*uint8)(unsafe.Add(a, uint32(tj+eN))) = uint8(Vt)
	eN = eN + 1
	goto sl
so:
	Ih = 255
	*(*uint8)(unsafe.Add(a, uint32(B+736+ca))) = uint8(Ih)
	Vu = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[57]))))
	Ii = 1
	Ij = Vu - Ii
	*(*uint8)(unsafe.Add(a, uint32(B+544+ca))) = uint8(Ij)
	*(*uint8)(unsafe.Add(a, uint32(B+608+Ij&Ih))) = uint8(ca)
	ca = ca + Ii
	goto sn
sr:
	eX = 0
ss:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eX != 32 {
		goto st
	}
	tB = B
	kH = 0
su:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kH != 4 {
		goto sv
	}
	m.G0 = B + 800
	goto b2
sq:
	eO = 0
sw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eO != 48 {
		VG = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[58]))))
		*(*uint8)(unsafe.Add(a, uint32(B+VG+671))) = uint8(eO)
		eO = eO + 1
		goto sw
	}
	eP = p
	tk = B + 544
	tl = B + 608
	tm = B + 736
	tn = B + 672
sx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eP == 8 {
		goto sr
	}
	kz = eP << 10
	eQ = 0
sy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eQ == 256 {
		goto sz
	}
	az = 0
	kB = eQ << 2
	Ik = kz + 11201536 + kB
	*(*int32)(unsafe.Add(a, uint32(Ik))) = az
	Il = kB + (kz + 11193344)
	*(*int32)(unsafe.Add(a, uint32(Il))) = az
	Im = kB + (kz + 11209728)
	*(*int32)(unsafe.Add(a, uint32(Im))) = az
	In = kB + (kz + 11217920)
	*(*int32)(unsafe.Add(a, uint32(In))) = az
	kC = az
	kD = az
	dr = az
	kE = az
	kF = az
sA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr != 8 {
		goto sB
	}
	eQ = eQ + 1
	goto sy
sC:
	ds = 0
sD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds != 128 {
		goto sE
	}
	tA = 8
	eP = eP + 1
	tk = tk + tA
	tl = tl + tA
	tm = tm + tA
	tn = tn + 7
	goto sx
sz:
	kA = eP << 9
	goto sC
sB:
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[59]))))
	if eQ&Vv == 0 {
		tq = kC
		tr = kD
		ts = kE
		tt = kF
		goto bV
	}
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(dr+tl))))
	Ip = Io << 2
	if uint32(Io) <= 31 {
		goto sF
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(Ip+9198272-128)))
	Ir = kC | Vx
	*(*int32)(unsafe.Add(a, uint32(Ik))) = Ir
	to = Ir
	tp = kE
sG:
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(dr+tk))))
	It = Is << 2
	if uint32(Is) <= 31 {
		goto sH
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(It+9198272-128)))
	Iv = kF | Vz
	*(*int32)(unsafe.Add(a, uint32(In))) = Iv
	tq = to
	tr = kD
	ts = tp
	tt = Iv
bV:
	kC = tq
	kD = tr
	dr = dr + 1
	kE = ts
	kF = tt
	goto sA
sF:
	Vw = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[60])))
	Iq = kE | Vw
	*(*int32)(unsafe.Add(a, uint32(Il))) = Iq
	to = kC
	tp = Iq
	goto sG
sH:
	Vy = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[60])))
	Iu = kD | Vy
	*(*int32)(unsafe.Add(a, uint32(Im))) = Iu
	tq = to
	tr = Iu
	ts = tp
	tt = kF
	goto bV
sI:
	ds = ds + 1
	goto sD
sE:
	eR = 0
	kG = ds << 2
	Iw = kA + 11230208 + kG
	*(*int32)(unsafe.Add(a, uint32(Iw))) = eR
	Ix = kG + (kA + 11226112)
	*(*int32)(unsafe.Add(a, uint32(Ix))) = eR
	tu = eR
	tv = eR
	eS = eR
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = eS + 1
	if eT != 8 {
		goto sJ
	}
	eU = 0
	ID = kG + (kA + 11238400)
	*(*int32)(unsafe.Add(a, uint32(ID))) = eU
	IE = kG + (kA + 11234304)
	*(*int32)(unsafe.Add(a, uint32(IE))) = eU
	tx = eU
	eV = eU
	ty = eU
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = eV + 1
	if eW == 8 {
		goto sI
	}
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[61]))))
	if ds&VD == 0 {
		eV = eW
		goto I
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(eW+tn-1))))
	if tz == 255 {
		eV = eW
		goto I
	}
	IF = tz << 2
	if uint32(tz) <= 23 {
		goto sK
	}
	VF = *(*int32)(unsafe.Add(a, uint32(IF+9198304-96)))
	IH = tx | VF
	*(*int32)(unsafe.Add(a, uint32(ID))) = IH
	II = IH
	IJ = ty
sL:
	tx = II
	eV = eW
	ty = IJ
	goto I
sJ:
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[61]))))
	if ds&VA == 0 {
		eS = eT
		goto H
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(eT+tm-1))))
	if tw == 255 {
		eS = eT
		goto H
	}
	Iy = tw << 2
	if uint32(tw) <= 27 {
		goto sM
	}
	VC = *(*int32)(unsafe.Add(a, uint32(Iy+9198288-112)))
	IA = tv | VC
	*(*int32)(unsafe.Add(a, uint32(Iw))) = IA
	IB = tu
	IC = IA
sN:
	tu = IB
	tv = IC
	eS = eT
	goto H
sM:
	VB = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[62])))
	Iz = tu | VB
	*(*int32)(unsafe.Add(a, uint32(Ix))) = Iz
	IB = Iz
	IC = tv
	goto sN
sK:
	VE = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[63])))
	IG = ty | VE
	*(*int32)(unsafe.Add(a, uint32(IE))) = IG
	II = tx
	IJ = IG
	goto sL
st:
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[64]))))
	IK = 1
	*(*uint8)(unsafe.Add(a, uint32(B+VJ-IK))) = uint8(eX)
	eX = eX + IK
	goto ss
sv:
	eY = 0
sO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eY == 256 {
		tB = tB + 8
		kH = kH + 1
		goto su
	}
	tC = 0
	IL = kH<<10 + 11242496 + eY<<2
	*(*int32)(unsafe.Add(a, uint32(IL))) = tC
	tD = tC
	eZ = tC
sP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eZ == 8 {
		eY = eY + 1
		goto sO
	}
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[59]))))
	if eY&VK != 0 {
		goto sQ
	}
	IN = tD
sR:
	tD = IN
	eZ = eZ + 1
	goto sP
sQ:
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(tB+eZ))))
	VM = *(*int32)(unsafe.Add(a, uint32(VL<<2)+uint32(_consts[60])))
	IM = tD | VM
	*(*int32)(unsafe.Add(a, uint32(IL))) = IM
	IN = IM
	goto sR
b3:
	*(*int64)(unsafe.Add(a, uint32(t)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	goto b4
b6:
	IO = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	IP = 1
	VP = IO << (uint(IP) % 32)
	*(*uint8)(unsafe.Add(a, uint32(kJ+o))) = uint8(VP)
	kI = kI + base.B2i32(IO != 0)
	kJ = kJ + IP
	goto b5
sS:
	tG = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(bj == tG)|base.B2i32(bj == 10)|base.B2i32(bj == 58) != 0 {
		N = tG
		goto J
	}
	if bj == 95 {
		goto sT
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if base.B2i32(dy == 0)|base.B2i32(dy == 10)|base.B2i32(dy == 58) != 0 {
		N = tG
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(t)+276)) = uint8(bj)
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(t)+277)) = uint8(XN)
	if 96 < uint32(dy) {
		goto sU
	}
	K5 = 11
sV:
	if base.I32_extend8_s(dy) <= 64 {
		goto sW
	}
	K6 = K5
sX:
	if 96 < uint32(bj) {
		goto sY
	}
	K7 = 11
sZ:
	if base.I32_extend8_s(bj) <= 64 {
		goto s0
	}
	K8 = K7
s1:
	k4 = (K6+dy)<<6&4032 | (K8+bj)&63
	dz = 25
	L = q + 410
s2:
	XO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if XO != k4 {
		goto s3
	}
s4:
	ub = 0
	Lb = dz >> 31
	XP = *(*int32)(unsafe.Add(a, _consts[65]))
	XQ = *(*int32)(unsafe.Add(a, _consts[66]))
	XR = *(*int32)(unsafe.Add(a, _consts[67]))
	XS = *(*int32)(unsafe.Add(a, _consts[68]))
	XT = *(*int32)(unsafe.Add(a, _consts[69]))
	XU = *(*int32)(unsafe.Add(a, _consts[70]))
	XV = *(*int32)(unsafe.Add(a, _consts[71]))
	XW = *(*int32)(unsafe.Add(a, _consts[72]))
	XX = *(*int32)(unsafe.Add(a, _consts[73]))
	XY = *(*int32)(unsafe.Add(a, _consts[74]))
	XZ = *(*int32)(unsafe.Add(a, _consts[75]))
	X0 = *(*int32)(unsafe.Add(a, _consts[76]))
	X1 = *(*int32)(unsafe.Add(a, _consts[77]))
	X2 = *(*int32)(unsafe.Add(a, _consts[78]))
	X3 = *(*int32)(unsafe.Add(a, _consts[79]))
	X4 = *(*int32)(unsafe.Add(a, _consts[80]))
	X5 = base.B2i32(ub < dz)
	if ub < dz {
		goto s5
	}
	Lc = 204
s6:
	if ub < dz {
		goto s7
	}
	Ld = 140
s8:
	X6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dA = XX | (XY | (XZ | (X0 | (X1 | (X2 | (X3 | X4))))))
	Le = t
	dB = XP | (XQ | (XR | (XS | (XT | (XU | (XV | XW))))))
	uc = dz ^ Lb - Lb
s9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uc != 0 {
		goto ta
	}
	Lq = 2
	bn = 1020
	Lr = dB << (uint(Lq) % 32) & bn
	Yh = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[81])))
	Ls = 6
	Lt = int32(uint32(dB)>>(uint(Ls)%32)) & bn
	Yi = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[82])))
	Lu = 14
	Lv = int32(uint32(dB)>>(uint(Lu)%32)) & bn
	Yj = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[83])))
	Lw = 22
	Lx = int32(uint32(dB)>>(uint(Lw)%32)) & bn
	Yk = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[84])))
	Ly = dA << (uint(Lq) % 32) & bn
	Yl = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[85])))
	Lz = int32(uint32(dA)>>(uint(Ls)%32)) & bn
	Ym = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[86])))
	LA = int32(uint32(dA)>>(uint(Lu)%32)) & bn
	Yn = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[87])))
	LB = int32(uint32(dA)>>(uint(Lw)%32)) & bn
	Yo = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = Yh | (Yi | (Yj | (Yk | (Yl | (Ym | (Yn | Yo))))))
	Yp = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[89])))
	Yq = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[90])))
	Yr = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[91])))
	Ys = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[92])))
	Yt = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[93])))
	Yu = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[94])))
	Yv = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[95])))
	Yw = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = Yp | (Yq | (Yr | (Ys | (Yt | (Yu | (Yv | Yw))))))
	Yx = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+11)) = uint8(Yx)
	dC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Yy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>26))+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(Yy)
	aA = 63
	Yz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>8)&aA)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+3)) = uint8(Yz)
	YA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>14)&aA)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(YA)
	YB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>20)&aA)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+1)) = uint8(YB)
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	LC = 2
	YC = int32(*(*uint8)(unsafe.Add(a, uint32(e3<<(uint(LC)%32)&60)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+10)) = uint8(YC)
	YD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e3)>>4)&aA)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+9)) = uint8(YD)
	YE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e3)>>10)&aA)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(YE)
	LD = 16
	LE = dC<<(uint(LD)%32) | int32(uint32(e3)>>(uint(LD)%32))
	YF = int32(*(*uint8)(unsafe.Add(a, uint32(LE&aA)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+7)) = uint8(YF)
	YG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e3)>>22)&aA)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+6)) = uint8(YG)
	YH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dC)>>(uint(LC)%32))&aA)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+4)) = uint8(YH)
	YI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(LE)>>12)&aA)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+5)) = uint8(YI)
	N = q + 408
J:
	m.G0 = o + 16
	if N == 0 {
		A = p
		goto b
	}
	YJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if YJ == 42 {
		goto tb
	}
tc:
	if N&3 == 0 {
		dD = N
		goto r
	}
	YL = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if YL == 0 {
		goto td
	}
	k6 = N + 1
	if k6&3 == 0 {
		dD = k6
		goto r
	}
	YM = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	if YM == 0 {
		e4 = k6
		goto s
	}
	k7 = N + 2
	if k7&3 == 0 {
		dD = k7
		goto r
	}
	YN = int32(*(*uint8)(unsafe.Add(a, uint32(k7))))
	if YN == 0 {
		e4 = k7
		goto s
	}
	LF = 3
	k8 = N + LF
	if k8&LF == 0 {
		dD = k8
		goto r
	}
	YO = int32(*(*uint8)(unsafe.Add(a, uint32(k8))))
	if YO == 0 {
		e4 = k8
		goto s
	}
	uj = N + 4
	if uj&3 != 0 {
		e4 = uj
		goto s
	}
	dD = uj
r:
	LG = dD - 5
	LH = dD - 4
te:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LI = 4
	LJ = LG + LI
	uk = LH + LI
	LK = *(*int32)(unsafe.Add(a, uint32(uk)))
	LL = -2139062144
	if (16843008-LK|LK)&LL == LL {
		LG = LJ
		LH = uk
		goto te
	}
	LM = LJ
	ul = uk
tf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LN = 1
	LO = LM + LN
	YP = int32(*(*uint8)(unsafe.Add(a, uint32(ul))))
	if YP != 0 {
		LM = LO
		ul = ul + LN
		goto tf
	}
	e4 = LO
s:
	dE = e4 - N
tg:
	m.StepsLeft = b - 1
	e5 = Fn4609(m, dE&-8+24)
	a = m.M
	b = m.StepsLeft
	YQ = m.ExcPending
	if YQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e5))) = 94489280513
	LP = e5 + 16
	if dE != 0 {
		goto th
	}
ti:
	YR = 0
	*(*uint8)(unsafe.Add(a, uint32(dE+LP))) = uint8(YR)
	A = e5
	goto b
N:
	goto sS
K:
	N = 0
	goto J
sT:
	tI = l1 + 1
	tJ = 0
	tK = p
	tH = tI
	kQ = tJ
	kR = tK
tj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kQ != 24 {
		goto tk
	}
	if kR == 0 {
		goto K
	}
	Jy = 0
	tN = l1 + 5
	tO = Jy
	tQ = Jy
	tM = tN
	kS = tO
	tP = tQ
tl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kS != 24 {
		goto tm
	}
	tS = kI
tn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wr = int32(*(*uint8)(unsafe.Add(a, uint32(tS))))
	if Wr != 0 {
		goto to
	}
	Xc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(t)+284)) = uint8(Xc)
	Zh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(t)+276)) = Zh
	Xd = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+285)) = uint8(Xd)
	k4 = tP
	dz = kR
	L = q + 417
	goto s2
tk:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(tH))))
	if 96 < uint32(tL) {
		goto tp
	}
	Ju = 11
tq:
	Jv = base.I32_extend8_s(tL)
	if Jv <= 64 {
		goto tr
	}
	Jw = Ju
ts:
	Jx = (Jw + tL) & 63
	Wp = int32(*(*uint8)(unsafe.Add(a, uint32(Jx)+uint32(_consts[97]))))
	if Wp != Jv {
		goto K
	}
	tI = tH + 1
	tJ = kQ + 6
	tK = int32(int64(Jx<<(uint(kQ)%32)) | int64(kR))
	tH = tI
	kQ = tJ
	kR = tK
	goto tj
tp:
	Ju = 5
	goto tq
tr:
	Jw = 18
	goto ts
tm:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(tM))))
	if 96 < uint32(tR) {
		goto tt
	}
	Jz = 11
tu:
	JA = base.I32_extend8_s(tR)
	if JA <= 64 {
		goto tv
	}
	JB = Jz
tw:
	JC = (JB + tR) & 63
	Wq = int32(*(*uint8)(unsafe.Add(a, uint32(JC)+uint32(_consts[97]))))
	if Wq != JA {
		goto K
	}
	tN = tM + 1
	tO = kS + 6
	tQ = int32(int64(JC<<(uint(kS)%32)) | int64(tP))
	tM = tN
	kS = tO
	tP = tQ
	goto tl
tt:
	Jz = 5
	goto tu
tv:
	JB = 18
	goto tw
bW:
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	Kt = 8
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	Kv = 16
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	Kx = 24
	t5 = Kr | (Ks<<(uint(Kt)%32) | Ku<<(uint(Kv)%32) | Kw<<(uint(Kx)%32))
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	t6 = Ky | (Kz<<(uint(Kt)%32) | KA<<(uint(Kv)%32) | KB<<(uint(Kx)%32))
	if t5|t6 == 0 {
		goto bX
	}
	Xe = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if t6 != Xe {
		goto bX
	}
	Xf = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if t5 == Xf {
		goto bY
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(t)+272)) = t5
	*(*int32)(unsafe.Add(a, uint32(t)+268)) = t6
	bl = 1
	bm = 508
	KC = Kr << (uint(bl) % 32) & bm
	Xg = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[1])))
	KD = Ks << (uint(bl) % 32) & bm
	Xh = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[2])))
	KE = Ku << (uint(bl) % 32) & bm
	Xi = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[3])))
	KF = Kw << (uint(bl) % 32) & bm
	Xj = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[4])))
	KG = Ky << (uint(bl) % 32) & bm
	Xk = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[5])))
	KH = Kz << (uint(bl) % 32) & bm
	Xl = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[6])))
	KI = KA << (uint(bl) % 32) & bm
	Xm = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[7])))
	KJ = KB << (uint(bl) % 32) & bm
	Xn = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[8])))
	KK = Xg | (Xh | (Xi | (Xj | (Xk | (Xl | (Xm | Xn))))))
	Xo = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[9])))
	Xp = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[10])))
	Xq = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[11])))
	Xr = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[12])))
	Xs = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[13])))
	Xt = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[14])))
	Xu = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[15])))
	Xv = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[16])))
	KL = Xo | (Xp | (Xq | (Xr | (Xs | (Xt | (Xu | Xv))))))
	kY = -16
	kZ = q + 208
	k0 = q + 396
	KM = 0
tx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kY == 0 {
		goto bY
	}
	KN = -64
	Xw = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+uint32(_consts[17]))))
	k1 = KM + Xw
	KO = 28 - k1
	k2 = int32(int64(int32(uint32(KL)>>(uint(KO)%32))) | int64(KL<<(uint(k1)%32)))
	KP = 12
	dx = 508
	KQ = int32(uint32(k2)>>(uint(KP)%32)) & dx
	Xx = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[18])))
	KR = 19
	KS = int32(uint32(k2)>>(uint(KR)%32)) & dx
	Xy = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[19])))
	KT = 5
	KU = int32(uint32(k2)>>(uint(KT)%32)) & dx
	Xz = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[20])))
	KV = 127
	KW = 2
	KX = k2 & KV << (uint(KW) % 32)
	XA = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[21])))
	k3 = int32(int64(KK<<(uint(k1)%32)) | int64(int32(uint32(KK)>>(uint(KO)%32))))
	KY = int32(uint32(k3)>>(uint(KR)%32)) & dx
	XB = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[22])))
	KZ = int32(uint32(k3)>>(uint(KP)%32)) & dx
	XC = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[23])))
	K0 = int32(uint32(k3)>>(uint(KT)%32)) & dx
	XD = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[24])))
	K1 = k3 & KV << (uint(KW) % 32)
	XE = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[25])))
	K2 = Xx | Xy | Xz | XA | XB | XC | XD | XE
	*(*int32)(unsafe.Add(a, uint32(kZ+KN))) = K2
	*(*int32)(unsafe.Add(a, uint32(k0+KN))) = K2
	XF = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[26])))
	XG = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[27])))
	XH = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[28])))
	XI = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[29])))
	XJ = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[30])))
	XK = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[31])))
	XL = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[32])))
	XM = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[33])))
	K3 = XF | (XG | (XH | (XI | (XJ | (XK | (XL | XM))))))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = K3
	*(*int32)(unsafe.Add(a, uint32(k0))) = K3
	K4 = 4
	kY = kY + 1
	kZ = kZ + K4
	k0 = k0 - K4
	KM = k1
	goto tx
to:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cb
	Ws = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Ws != cb {
		goto ty
	}
tz:
	JF = *(*int32)(unsafe.Add(a, uint32(o)))
	kT = 16711935
	tX = 8
	JG = 24
	kU = base.I32_rotr(JF&kT, tX) | base.I32_rotr(JF, JG)&kT
	JH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kV = base.I32_rotr(JH&kT, tX) | base.I32_rotr(JH, JG)&kT
	JI = 255
	JJ = 2
	JK = kV & JI << (uint(JJ) % 32)
	Wt = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[65])))
	JL = 6
	du = 1020
	JM = int32(uint32(kV)>>(uint(JL)%32)) & du
	Wu = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[66])))
	JN = 14
	JO = int32(uint32(kV)>>(uint(JN)%32)) & du
	Wv = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[67])))
	JP = 22
	JQ = int32(uint32(kV)>>(uint(JP)%32)) & du
	Ww = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[68])))
	JR = kU & JI << (uint(JJ) % 32)
	Wx = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[69])))
	JS = int32(uint32(kU)>>(uint(JL)%32)) & du
	Wy = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[70])))
	JT = int32(uint32(kU)>>(uint(JN)%32)) & du
	Wz = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[71])))
	JU = int32(uint32(kU)>>(uint(JP)%32)) & du
	WA = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[72])))
	WB = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[73])))
	WC = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[74])))
	WD = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[75])))
	WE = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[76])))
	WF = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[77])))
	WG = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[78])))
	WH = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[79])))
	WI = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[80])))
	WJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = WB | (WC | (WD | (WE | (WF | (WG | (WH | WI))))))
	JV = t
	dw = Wt | (Wu | (Wv | (Ww | (Wx | (Wy | (Wz | WA))))))
	tY = 1
tA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tY != 0 {
		goto tB
	}
	J7 = 2
	bk = 1020
	J8 = dw << (uint(J7) % 32) & bk
	WU = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[81])))
	J9 = 6
	Ka = int32(uint32(dw)>>(uint(J9)%32)) & bk
	WV = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[82])))
	Kb = 14
	Kc = int32(uint32(dw)>>(uint(Kb)%32)) & bk
	WW = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[83])))
	Kd = 22
	Ke = int32(uint32(dw)>>(uint(Kd)%32)) & bk
	WX = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[84])))
	Kf = dv << (uint(J7) % 32) & bk
	WY = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[85])))
	Kg = int32(uint32(dv)>>(uint(J9)%32)) & bk
	WZ = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[86])))
	Kh = int32(uint32(dv)>>(uint(Kb)%32)) & bk
	W0 = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[87])))
	Ki = int32(uint32(dv)>>(uint(Kd)%32)) & bk
	W1 = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = WU | (WV | (WW | (WX | (WY | (WZ | (W0 | W1))))))
	W2 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[89])))
	W3 = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[90])))
	W4 = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[91])))
	W5 = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[92])))
	W6 = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[93])))
	W7 = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[94])))
	W8 = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[95])))
	W9 = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(o+tX))) = W2 | (W3 | (W4 | (W5 | (W6 | (W7 | (W8 | W9))))))
	Kj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	kX = 16711935
	Kk = 8
	Kl = 24
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_rotr(Kj&kX, Kk) | base.I32_rotr(Kj, Kl)&kX
	Km = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = base.I32_rotr(Km&kX, Kk) | base.I32_rotr(Km, Kl)&kX
	e1 = cb
tC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kn = tS + e1
	if 7 < uint32(e1) {
		goto bW
	}
	Ko = int32(*(*uint8)(unsafe.Add(a, uint32(Kn))))
	if Ko == 0 {
		goto bW
	}
	Kp = e1 + o
	Xa = int32(*(*uint8)(unsafe.Add(a, uint32(Kp))))
	Kq = 1
	Xb = Xa ^ Ko<<(uint(Kq)%32)
	*(*uint8)(unsafe.Add(a, uint32(Kp))) = uint8(Xb)
	e1 = e1 + Kq
	goto tC
ty:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cb
	tT = 8388608
	tU = 24
	tV = 1
	tW = cb
tD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tU == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+4)) = tW
		goto tz
	}
	if cb&tV != 0 {
		goto tE
	}
	JD = 0
tF:
	JE = 1
	tT = int32(uint32(tT) >> (uint(JE) % 32))
	tU = tU - 1
	tV = tV << (uint(JE) % 32)
	tW = JD | tW
	goto tD
tE:
	JD = tT
	goto tF
tB:
	t0 = dv
	t1 = 0
	t3 = JV
	t4 = dw
	tZ = t0
	e0 = t1
	t2 = t3
	Q = t4
tG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e0 != 64 {
		JW = 4032
		JX = 16515072
		JY = 258048
		JZ = int32(uint32(Q)>>15)&63 | (int32(uint32(Q)>>13)&JW | (base.I32_rotl(Q, int32(23))&JX | int32(uint32(Q)>>11)&JY))
		WK = *(*int32)(unsafe.Add(a, uint32(e0+(q+144))))
		J0 = Q<<1&62 | (Q<<3&JW | (Q<<7&JX | (Q<<5&JY | int32(uint32(Q)>>31))))
		J1 = (JZ ^ J0) & WJ
		J2 = JZ ^ WK ^ J1
		J3 = 4095
		WL = int32(*(*uint8)(unsafe.Add(a, uint32(J2&J3)+uint32(_consts[98]))))
		kW = 2
		WM = *(*int32)(unsafe.Add(a, uint32(WL<<(uint(kW)%32))+uint32(_consts[99])))
		J4 = 12
		WN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J2)>>(uint(J4)%32)))+uint32(_consts[100]))))
		WO = *(*int32)(unsafe.Add(a, uint32(WN<<(uint(kW)%32))+uint32(_consts[101])))
		WP = *(*int32)(unsafe.Add(a, uint32(e0+(q+208))))
		J5 = J0 ^ WP ^ J1
		WQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J5)>>(uint(J4)%32)))+uint32(_consts[102]))))
		WR = *(*int32)(unsafe.Add(a, uint32(WQ<<(uint(kW)%32))+uint32(_consts[103])))
		WS = int32(*(*uint8)(unsafe.Add(a, uint32(J5&J3)+uint32(_consts[104]))))
		WT = *(*int32)(unsafe.Add(a, uint32(WS<<(uint(kW)%32))+uint32(_consts[105])))
		J6 = tZ ^ (WM | WO | WR | WT)
		t0 = Q
		t1 = e0 + 4
		t3 = J6
		t4 = J6
		tZ = t0
		e0 = t1
		t2 = t3
		Q = t4
		goto tG
	}
	dv = t2
	JV = t2
	dw = tZ
	tY = tY - 1
	goto tA
tH:
	tS = Kn
	goto tn
bY:
	goto tH
sU:
	K5 = 5
	goto sV
sW:
	K6 = 18
	goto sX
sY:
	K7 = 5
	goto sZ
s0:
	K8 = 18
	goto s1
s3:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k4
	t7 = 8388608
	t8 = 24
	t9 = 1
	ua = 0
tI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+4)) = ua
		goto s4
	}
	if k4&t9 != 0 {
		goto tJ
	}
	K9 = 0
tK:
	La = 1
	t7 = int32(uint32(t7) >> (uint(La) % 32))
	t8 = t8 - 1
	t9 = t9 << (uint(La) % 32)
	ua = K9 | ua
	goto tI
tJ:
	K9 = t7
	goto tK
s5:
	Lc = 76
	goto s6
s7:
	Ld = 12
	goto s8
ta:
	ue = dA
	uf = 0
	uh = Le
	ui = dB
	ud = ue
	e2 = uf
	ug = uh
	R = ui
tL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e2 != 64 {
		Lf = 4032
		Lg = 16515072
		Lh = 258048
		Li = int32(uint32(R)>>15)&63 | (int32(uint32(R)>>13)&Lf | (base.I32_rotl(R, int32(23))&Lg | int32(uint32(R)>>11)&Lh))
		X7 = *(*int32)(unsafe.Add(a, uint32(e2+(t+Ld))))
		Lj = R<<1&62 | (R<<3&Lf | (R<<7&Lg | (R<<5&Lh | int32(uint32(R)>>31))))
		Lk = (Li ^ Lj) & X6
		Ll = Li ^ X7 ^ Lk
		Lm = 4095
		X8 = int32(*(*uint8)(unsafe.Add(a, uint32(Ll&Lm)+uint32(_consts[98]))))
		k5 = 2
		X9 = *(*int32)(unsafe.Add(a, uint32(X8<<(uint(k5)%32))+uint32(_consts[99])))
		Ln = 12
		Ya = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ll)>>(uint(Ln)%32)))+uint32(_consts[100]))))
		Yb = *(*int32)(unsafe.Add(a, uint32(Ya<<(uint(k5)%32))+uint32(_consts[101])))
		Yc = *(*int32)(unsafe.Add(a, uint32(e2+(t+Lc))))
		Lo = Lj ^ Yc ^ Lk
		Yd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Lo)>>(uint(Ln)%32)))+uint32(_consts[102]))))
		Ye = *(*int32)(unsafe.Add(a, uint32(Yd<<(uint(k5)%32))+uint32(_consts[103])))
		Yf = int32(*(*uint8)(unsafe.Add(a, uint32(Lo&Lm)+uint32(_consts[104]))))
		Yg = *(*int32)(unsafe.Add(a, uint32(Yf<<(uint(k5)%32))+uint32(_consts[105])))
		Lp = ud ^ (X9 | Yb | Ye | Yg)
		ue = R
		uf = e2 + 4
		uh = Lp
		ui = Lp
		ud = ue
		e2 = uf
		ug = uh
		R = ui
		goto tL
	}
	dA = ug
	Le = ug
	dB = ud
	uc = uc - 1
	goto s9
tb:
	YK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if YK == 48 {
		A = p
		goto b
	}
	goto tc
td:
	dE = 0
	goto tg
th:
	base.MemoryCopy(m, LP, N, dE)
	goto ti
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jX, d, jY, cF, jZ, j0, H, ac, es, et, u, eu, ad, j1, ev, ew int32
	var j2, j3, ex, j4, j5, cG, j6, j7, bA, a3, aC, j8, ey, ez, j9, bB int32
	var eA, eB, eC, eD, A, aD, eE, eF, ae, ka, kb, eG, kc, kd, cH, ke int32
	var kf, eH, bC, aE, af, eI, kg, kh, eJ, eK, c, R, aF, cI, bD, cJ int32
	var bE, cK, eL, eM, cL, eN, a4, aG, eO, eP, eQ, eR, ki, kj, a5, kk int32
	var a6, cM, bF, cN, eS, kl, bG, ag, eT, Q, cO, cP, cQ, eU, eV, eW int32
	var eX, eY, cR, cS, a7, eZ, cT, e0, bH, J, q, e1, f, cU, cV, e2 int32
	var g, e3, km, cW, kn, ko, cX, a8, a9, e4, bI, e5, kp, aH, kq, kr int32
	var aI, ks, kt, ku, kv, bJ, kw, e6, e7, ba, kx, ky, kz, kA, bb, kB int32
	var kC, kD, kE, kF, kG, kH, cY, aJ, kI, kJ, kK, e8, kL, kM, e9, kN int32
	var fa, kO, fb, cZ, kP, kQ, kR, c0, c1, c2, fc, fd, fe, c3, ff, c4 int32
	var kS, kT, fg, fh, aK, fi, v, fj, ah, kU, fk, fl, kV, kW, fm, kX int32
	var kY, c5, kZ, k0, bK, bc, j, B, fn, k1, fo, fp, k2, bd, k3, k4 int32
	var k5, k6, fq, k7, k8, k9, la, lb, aL, s, lc, ld, bL, ai, le, be int32
	var bM, lf, lg, fr, fs, lh, li, ft, fu, w, fv, aj, lj, fw, fx, lk int32
	var ll, fy, lm, ln, c6, lo, lp, bN, bf, ak, lq, lr, ls, c7, bg, aM int32
	var fz, al, c8, lt, c9, lu, lv, da, db, dc, lw, fA, fB, fC, lx, ly int32
	var lz, lA, lB, lC, lD, lE, lF, dd, fD, fE, lG, fF, de, lH, lI, lJ int32
	var df, bO, lK, dg, lL, fG, fH, lM, lN, lO, lP, fI, dh, fJ, di, lQ int32
	var dj, lR, lS, fK, fL, lT, fM, fN, lU, lV, lW, lX, dk, lY, fO, x int32
	var fP, am, lZ, fQ, fR, l5, l6, fS, l7, l8, dl, l9, ma, bP, bh, k int32
	var C, fT, mb, fU, fV, mc, bi, md, me, mf, mg, fW, mh, mi, fX, mj int32
	var fY, mk, dm, X, fZ, ml, f0, mm, mn, mo, dn, f1, mp, f2, mq, f3 int32
	var mr, ms, f4, f5, y, f6, an, mt, f7, f8, mu, mv, f9, mw, mx, do int32
	var my, mz, bQ, bj, l, D, ga, mA, gb, gc, mB, bk, mC, mD, mE, mF int32
	var gd, mG, mH, bR, mI, r, N, ao, mJ, ge, mK, gf, mL, gg, mM, mN int32
	var mO, gh, mP, gi, mQ, mR, mS, mT, gj, mU, mV, gk, gl, mW, gm, mX int32
	var gn, gp, dp, mY, mZ, gq, dq, m0, e, dr, bS, gr, ds, m1, m2, bT int32
	var dt, gs, m3, m4, gt, gu, du, m5, gv, m6, m7, i, o, F, Y, bU int32
	var gw, z, gx, ap, m8, gy, gz, m9, na, gA, nb, nc, dv, nd, ne, bV int32
	var bl, n, E, gB, nf, gC, gD, ng, nh, dw, ni, nj, gE, dx, gF, nk int32
	var gG, nl, nm, nn, gH, no, bW, gI, gJ, dy, gK, np, gL, nq, nr, ns int32
	var nt, nu, nv, gM, nw, bX, gN, gO, dz, gP, nx, gQ, ny, nz, nA, dA int32
	var dB, aN, gR, nB, nC, nD, nE, gS, nF, dC, nG, gT, dD, gU, nH, gV int32
	var nI, nJ, nK, gW, nL, gX, dE, dF, S, bm, aO, nM, gY, nN, nO, gZ int32
	var g0, nP, g1, nQ, g2, nR, nS, g3, g4, nT, dG, bY, nU, nV, g5, aP int32
	var nW, nX, dH, nY, dI, nZ, g6, dJ, g7, n0, g8, n1, n2, n3, g9, n4 int32
	var ha, n5, n6, n7, n8, n9, hb, dK, dL, T, bn, aQ, oa, hc, ob, oc int32
	var hd, he, od, hf, oe, hg, of, og, hh, hi, oh, dM, bZ, oi, oj, hj int32
	var aR, ok, hk, ol, dN, om, hl, dO, hm, on, hn, oo, op, oq, or, os int32
	var ot, ho, dP, ou, hp, dQ, hq, ov, hr, ow, ox, oy, oz, oA, oB, bo int32
	var aS, bp, hs, oC, oD, oE, oF, ht, hu, oG, oH, oI, oJ, oK, hv, hw int32
	var b0, hx, b1, hy, b2, hz, b3, hA, dR, bq, hB, oL, hC, oM, oN, oO int32
	var oP, oQ, aq, hD, oR, oS, b4, dS, hE, hF, br, b5, hG, dT, oT, oU int32
	var oV, oW, hH, oX, b6, dU, hI, hJ, bs, b7, hK, dV, oY, oZ, o0, o1 int32
	var hL, o2, U, V, o3, hM, b8, dW, hN, hO, hP, b9, aT, hQ, o4, o5 int32
	var hR, hS, hT, o6, o7, ca, dX, o8, o9, ar, hU, hV, cb, hW, dY, K int32
	var cc, aU, pa, pb, pc, hX, hY, dZ, hZ, pd, pe, h0, d0, pf, pg, ph int32
	var h1, pi, pj, cd, pk, pl, ce, cf, pm, pn, h2, h3, h4, h5, po, h6 int32
	var pp, pq, aV, h7, pr, Z, ps, h8, h9, as, ia, pt, aW, pu, d1, ib int32
	var pv, pw, ic, px, py, pz, pA, W, t, O, aX, id, ie, ig, pB, pC int32
	var d2, pD, ih, ii, cg, ch, ij, ik, pE, il, d3, im, pF, in, pG, io int32
	var pH, pI, ip, pJ, pK, d4, d5, iq, ir, is, d6, it, iu, pL, pM, ci int32
	var iv, iw, pN, pO, ix, aa, pP, pQ, iy, pR, cj, d7, iz, pS, iA, pT int32
	var iB, aY, pU, pV, ck, pW, pX, d8, iC, aZ, iD, pY, iE, d9, iF, pZ int32
	var p0, ea, iG, p1, p2, iH, p3, p4, p5, cl, eb, iI, p6, p7, iJ, ec int32
	var cm, p8, p9, iK, qa, iL, qb, qc, iM, qd, ed, qe, qf, qg, qh, qi int32
	var qj, bt, ee, iN, qk, iO, ql, iP, a0, qm, qn, qo, iQ, qp, qq, cn int32
	var qr, qs, co, cp, qt, qu, iR, iS, qv, qw, qx, iT, cq, at, qy, iU int32
	var iV, cr, qz, cs, a1, qA, qB, iW, iX, qC, iY, iZ, i0, qD, i1, i2 int32
	var i3, i4, qE, ab, i5, ct, G, p, cu, i6, au, i7, qF, i8, qG, qH int32
	var qI, qJ, ef, qK, i9, ja, av, aw, cv, cw, cx, jb, qL, qM, qN, qO int32
	var jc, qP, jd, qQ, je, jf, I, P, ax, L, cy, jg, qR, bu, eg, qS int32
	var jh, qT, qU, eh, cz, ji, ei, qV, jj, qW, ej, jk, qX, ay, az, aA int32
	var aB, jl, jm, jn, qY, jo, ek, jp, jq, qZ, q0, bv, q1, q2, jr, q3 int32
	var bw, el, q4, js, q5, q6, jt, q7, ju, q8, q9, jv, ra, rb, jw, rc int32
	var jx, rd, re, rf, rg, jy, rh, cA, jz, ri, jA, jB, rj, rk, jC, rl int32
	var rm, jD, rn, ro, jE, rp, rq, rr, rs, jF, rt, ru, jG, rv, cB, jH int32
	var rw, rx, ry, rz, rA, rB, rC, rD, rE, jI, rF, rG, cC, rH, rI, cD int32
	var cE, rJ, rK, jJ, jK, em, rL, bx, rM, rN, jL, rO, rP, rQ, by, rR int32
	var rS, jM, rT, jN, rU, rV, jO, rW, jP, rX, rY, rZ, r0, jQ, en, jR int32
	var r1, h, bz int32
	var eo, a2, ep, r2, jS, jT, eq, r3, jU, er, jV, jW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j1, kU, lj, lZ, mt, mK, m8, nm, nr, nz, nJ, n2, op, ox, oI, oR
	_, _, _ = pe, pD, qK
	jX = m.G0
	d = jX - 192
	m.G0 = d
	if l0 == 0 {
		goto bA
	}
	c = l0
	R = l2
	aF = l3
bB:
	*(*int32)(unsafe.Add(a, _consts[106])) = c
	cI = R + aF
	bD = R
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = bD + 4
	if uint32(cI) < uint32(cJ) {
		cL = bD
		goto bD
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	cK = 16843009
	eL = (bE ^ 151587081 - cK | (bE ^ 168430090 - cK | (bE ^ 218959117 - cK))) & (bE ^ -1) & -2139062144
	if eL == 0 {
		bD = cJ
		goto bC
	}
	eM = 16843009
	cL = cJ + int32(uint32((eL-1)&eM*eM)>>24) - 5
bD:
	eN = 1
	a4 = cL - R
	aG = cL
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cI) <= uint32(aG) {
		goto bF
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if int32(1)<<(uint(eO)%32)&9728 != 0 {
		goto bG
	}
	eP = 0
bH:
	if eP == 0 {
		goto bI
	}
	eR = 0
	m.StepsLeft = b - 1
	ki = Fn1836(m, aG, 19)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if ki != 0 {
		bG = aF
		ag = eR
		goto au
	}
	m.StepsLeft = b - 1
	a5 = Fn1607(m, aF+1)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if a5 == 0 {
		bG = aF
		ag = eR
		goto au
	}
	if a4 != 0 {
		goto bJ
	}
bK:
	a6 = a4 + a5
	cM = aG
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = cM + 1
	if uint32(bF) < uint32(cI) {
		goto bL
	}
	kl = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(kl)
	bG = a6 - a5
	ag = a5
au:
	if R == ag {
		Q = R
		cO = bG
		cP = ag
		cQ = eN
		goto aw
	}
	eT = 0
	if ag == eT {
		goto ax
	}
	Q = ag
	cO = bG
	cP = ag
	cQ = eT
aw:
	if l4 != 0 {
		goto bM
	}
	eU = 1
bN:
	eV = 40
	eW = l1 + eV
	eX = 32
	eY = l1 + eX
	cR = c + eV
	cS = c + eX
	a7 = c + 76
	eZ = 68
	cT = l1 + eZ
	e0 = 12
	bH = l1 + e0
	J = c + e0
	q = c + eZ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	e1 = 1
	f = Q + cO
	cU = d + 164
	cV = d + 160
	e2 = eU
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = e2
	e3 = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch g - 1 {
	case 0:
		goto bP
	case 1:
		goto bQ
	case 2:
		goto bR
	case 3:
		goto bS
	case 4:
		goto bT
	case 5:
		goto bU
	case 6:
		goto bV
	case 7:
		goto bW
	case 8:
		goto bX
	case 9:
		goto bY
	case 10, 11:
		goto bZ
	case 12:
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
	case 18:
		goto b6
	case 19:
		goto b7
	case 20:
		goto b8
	default:
	}
ay:
	h = 1
c:
	if cQ != 0 {
		bz = h
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = cP
	bz = h
y:
	m.G0 = d + 192
	m.StepsLeft = b
	return bz
ax:
	bz = 2
	goto y
bA:
	jY = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	cF = Fn1623(m, jY)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if cF == 0 {
		goto ax
	}
	j0 = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(cF)+84)) = j0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	H = l2 + l3
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = H
	ac = l2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(H) <= uint32(ac) {
		goto R
	}
	es = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if 32 < es {
		goto R
	}
	if es < 0 {
		goto b9
	}
	ey = ac + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ey
	ac = ey
	goto az
a:
	m.StepsLeft = b
	return 0
R:
	if l2 != ac {
		goto ca
	}
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+160))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(bB) <= uint32(eA) {
		goto cb
	}
	eB = d + 160
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = 1
	A = eC - eD
	aD = eD
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = A + 1
	if uint32(eE) <= uint32(eA) {
		goto cd
	}
	eF = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ae = eF & 255
	if 0 <= eF {
		aE = A
		af = ae
		goto o
	}
	if ae&224 == 192 {
		goto ce
	}
	if ae&240 == 224 {
		goto cf
	}
	if ae&248 == 240 {
		goto cg
	}
	eH = 1
	if base.B2i32(3 < aD) == 0 {
		A = A - eH
		aD = aD + eH
		goto cc
	}
	aE = eC - 4
	af = 2097151
o:
	*(*int32)(unsafe.Add(a, uint32(eB))) = aE
	if base.B2i32(af == 2097151)|base.B2i32(uint32(af) < 33) != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = bB
cb:
	if bB != H {
		goto ch
	}
	eJ = H
ci:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = cF
	R = eK
	aF = eJ - eK
	goto bB
cj:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ac
	goto R
b9:
	et = d + 32
	u = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	ad = eu & 255
	if 0 <= eu {
		goto ck
	}
	if ad&224 == 192 {
		goto cl
	}
	if ad&240 == 224 {
		goto cm
	}
	if ad&248 == 240 {
		goto cn
	}
	bA = u + 1
S:
	a3 = bA
	aC = 2097151
z:
	*(*int32)(unsafe.Add(a, uint32(et))) = a3
	if base.B2i32(32 <= uint32(aC))&base.B2i32(aC != 2097151) != 0 {
		goto cj
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ac = j8
	goto az
ck:
	j1 = base.B2i32(H-u <= 0)
	if H-u <= 0 {
		goto co
	}
	ev = u + 1
cp:
	if H-u <= 0 {
		goto cq
	}
	ew = ad
cr:
	a3 = ev
	aC = ew
	goto z
co:
	ev = H
	goto cp
cq:
	ew = 2097151
	goto cr
cl:
	if H-u < 2 {
		bA = H
		goto S
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	a3 = u + 2
	aC = ad<<6&1984 | j2&127
	goto z
cm:
	if H-u < 3 {
		bA = H
		goto S
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ex = 127
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	a3 = u + 3
	aC = j3&ex | (ad<<12&61440 | j4&ex<<6)
	goto z
cn:
	if H-u < 4 {
		bA = H
		goto S
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	cG = 127
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	a3 = u + 4
	aC = j5&cG | (ad<<18&1835008 | j6&cG<<12 | j7&cG<<6)
	goto z
ca:
	m.StepsLeft = b - 1
	ez = Fn1836(m, l2, 19)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	if ez != 0 {
		bz = ez
		goto y
	}
	goto aA
A:
	aE = bC
	af = 2097151
	goto o
cd:
	bC = A + 1
	goto A
ce:
	if aD < 2 {
		bC = A
		goto A
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	aE = A
	af = ae<<6&1984 | ka&127
	goto o
cf:
	if aD < 3 {
		bC = A
		goto A
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	eG = 127
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	aE = A
	af = kb&eG | (ae<<12&61440 | kc&eG<<6)
	goto o
cg:
	if aD < 4 {
		bC = A
		goto A
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	cH = 127
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	aE = A
	af = kd&cH | (ae<<18&1835008 | ke&cH<<12 | kf&cH<<6)
	goto o
ch:
	m.StepsLeft = b - 1
	eI = Fn1836(m, bB, 19)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if eI != 0 {
		bz = eI
		goto y
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d)+160))
	eJ = kh
	goto ci
bF:
	Q = R
	cO = aF
	cP = R
	cQ = eN
	goto aw
bG:
	eP = base.B2i32(uint32(eO) <= 13)
	goto bH
bI:
	eQ = 1
	a4 = a4 + eQ
	aG = aG + eQ
	goto bE
bJ:
	base.MemoryCopy(m, a5, R, a4)
	goto bK
bL:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if int32(1)<<(uint(cN)%32)&9728 != 0 {
		goto cs
	}
	eS = 0
ct:
	if eS != 0 {
		cM = bF
		goto av
	}
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cN)
	a6 = a6 + 1
	cM = bF
	goto av
cs:
	eS = base.B2i32(uint32(cN) <= 13)
	goto ct
bM:
	eU = l4
	goto bN
cu:
	h = 12
	goto c
h:
	goto cu
aB:
	if l4 == 0 {
		g = 3
		goto b
	}
	goto h
f:
	h = 2
	goto c
d:
	h = 0
	goto c
bR:
	if l1 == 0 {
		goto cv
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if rQ == 1 {
		goto cw
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r0 == 7 {
		goto cx
	}
	jQ = 6
cy:
	g = jQ
	goto b
bS:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f-bx < 2 {
		goto T
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if rM != 47 {
		goto T
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+1)))
	if rN != 47 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bx + 2
	g = 9
	goto b
bT:
	jK = 18
	em = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(em) {
		g = jK
		goto b
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if rL != 47 {
		g = jK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = em + 1
	g = 10
	goto b
bU:
	rg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jy = Fn1853(m, l1, c, rg)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if jy != 0 {
		h = jy
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f-cA <= 0 {
		goto U
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if jz == 47 {
		goto cz
	}
	if jz != 92 {
		goto U
	}
	ri = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ri == 1 {
		goto U
	}
	jA = cA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jA
	m.StepsLeft = b - 1
	jB = Fn1836(m, jA, 22)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	if jB == 0 {
		g = 7
		goto b
	}
	h = jB
	goto c
bV:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f-bw <= 0 {
		goto V
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q4 != 1 {
		goto cA
	}
	if el != 47 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bw + 1
	g = 10
	goto b
bW:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f-bv < 2 {
		goto W
	}
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if q1 != 47 {
		goto W
	}
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	if q2 != 47 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bv + 2
	g = 9
	goto b
bX:
	jo = 10
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(ek) {
		g = jo
		goto b
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if base.B2i32(jp != 92)&base.B2i32(jp != 47) != 0 {
		g = jo
		goto b
	}
	m.StepsLeft = b - 1
	jq = Fn1836(m, ek, 20)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if jq != 0 {
		h = jq
		goto c
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q0 + 1
	g = 9
	goto b
bY:
	je = 0
	jf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = je
	P = jf
	ax = je
	L = jf
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(P) {
		goto p
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cy != 92 {
		goto cC
	}
	qX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qX != 1 {
		goto p
	}
	ay = I
	az = P
	aA = ax
	aB = L
j:
	jl = az + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jl
	I = ay
	P = jl
	ax = aA
	L = aB
	goto cB
X:
	m.StepsLeft = b - 1
	jd = Fn1836(m, ab, 24)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	if jd != 0 {
		h = jd
		goto c
	}
	goto h
bZ:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i5 = 0
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(l4 == i5)|base.B2i32(ct != 7) == i5 {
		goto cD
	}
	G = base.B2i32(ct == 1)
	p = ab
	cu = e3
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(p) {
		goto Y
	}
	i6 = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch au - 88 {
	case 0:
		goto aC
	case 1, 2:
		goto aD
	case 3:
		cv = G
		cw = p
		cx = i6
		goto Z
	case 4:
		goto cF
	case 5:
		goto cG
	default:
	}
	switch au - 35 {
	case 0:
		goto Y
	case 1:
		goto aD
	case 2:
		goto cH
	default:
	}
	if au == 58 {
		goto cI
	}
	if au == 120 {
		goto aC
	}
	if base.B2i32(au == 47)|base.B2i32(au == 63) != 0 {
		goto Y
	}
aD:
	if base.I32_extend8_s(au) < 0 {
		goto cJ
	}
	i7 = G
cK:
	av = i7
	aw = p
k:
	cv = av
	cw = aw
	cx = cu
Z:
	jb = cw + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jb
	G = cv
	p = jb
	cu = cx
	goto cE
l:
	if l4 == 0 {
		g = 17
		goto b
	}
	goto d
b0:
	iT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cq = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = iT + cq
	qy = base.B2i32(uint32(f) <= uint32(at))
	if uint32(f) <= uint32(at) {
		goto cM
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if 9 < uint32((iU-48)&255) {
		cr = iU
		goto aE
	}
	iV = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at + iV
	cq = cq + iV
	goto cL
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iH = Fn1850(m, 10110096, c, p2)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	if iH != 0 {
		h = iH
		goto c
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn1844(m, J, p4)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(cl) {
		ec = 0
		goto aF
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if eb != 47 {
		goto cN
	}
	iJ = cl
cO:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iJ + 1
	g = 15
	goto b
b2:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(ci) {
		goto aG
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if iv != 47 {
		goto cP
	}
	ix = ci
cQ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ix + 1
	g = 16
	goto b
b3:
	pA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = W
	O = base.B2i32(pA == 1)
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(t) {
		goto B
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch aX - 35 {
	case 0:
		goto B
	case 1:
		goto aH
	case 2:
		goto cR
	default:
	}
	switch aX - 88 {
	case 0:
		goto aI
	case 1, 2, 3:
		goto aH
	case 4:
		goto B
	default:
	}
	if aX == 120 {
		goto aI
	}
	if base.B2i32(aX == 47)|base.B2i32(aX == 63) != 0 {
		goto B
	}
aH:
	id = t + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = id
	if base.I32_extend8_s(aX) < 0 {
		goto cS
	}
	ie = O
cT:
	t = id
	O = ie
	goto aa
b4:
	h9 = 0
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ia = base.B2i32(uint32(f) <= uint32(as))
	if ia == h9 {
		goto cU
	}
	aW = h9
cV:
	pu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pu != 1 {
		goto cW
	}
	if l4 != 0 {
		goto aJ
	}
	if aW != 35 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as + 1
	g = 21
	goto b
b5:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = bR
	mI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r = bR
	N = mI
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(r) {
		goto aK
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[109]))))
	if mJ == 0 {
		Z = N
		goto i
	}
	if ao != 37 {
		goto cZ
	}
	mK = base.B2i32(f-r < 3)
	if f-r < 3 {
		goto aL
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+uint32(_consts[110]))))
	if mL == 255 {
		goto aL
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+uint32(_consts[110]))))
	if mM != 255 {
		goto c0
	}
aL:
	m.StepsLeft = b - 1
	mN = Fn1836(m, r, 19)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if mN != 0 {
		goto f
	}
	if f-r < 3 {
		goto c1
	}
	gh = r + 2
c2:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = gh
	Z = N
i:
	ps = *(*int32)(unsafe.Add(a, uint32(d)+32))
	h8 = ps + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h8
	r = h8
	N = Z
	goto cY
b6:
	mk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(mk)
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = dm
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(X) {
		goto c3
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(dn != 63)&base.B2i32(dn != 35) == 0 {
		goto c4
	}
	f5 = d + 12
	y = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	an = f6 & 255
	if 0 <= f6 {
		goto c5
	}
	if an&224 == 192 {
		goto c6
	}
	if an&240 == 224 {
		goto c7
	}
	if an&248 == 240 {
		goto c8
	}
	bQ = y + 1
ac:
	bj = bQ
	l = 2097151
C:
	*(*int32)(unsafe.Add(a, uint32(f5))) = bj
	if uint32(l-160) <= 2096991 {
		goto c9
	}
	ga = 255
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l&ga)+uint32(_consts[111]))))
	gb = base.B2i32(mA != ga)
da:
	gc = gb
db:
	mB = base.B2i32(l != 37)
	if mB&base.B2i32(gc == 0) != 0 {
		goto ad
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != 37 {
		X = bk
		goto ab
	}
	if f-bk < 2 {
		goto ad
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+uint32(_consts[110]))))
	if mD == 255 {
		goto ad
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(mE)+uint32(_consts[110]))))
	if mF != 255 {
		X = bk
		goto ab
	}
ad:
	m.StepsLeft = b - 1
	gd = Fn1836(m, X, 19)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if gd != 0 {
		h = gd
		goto c
	}
	mH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = mH
	goto ab
b7:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = aL
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) < uint32(f) {
		goto dc
	}
dd:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ld == 1 {
		goto de
	}
	bL = 8
df:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 32
	le = *(*int32)(unsafe.Add(a, _consts[112]))
	if le == 27 {
		goto dg
	}
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(cU)+16)) = eo
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = eo
	*(*int64)(unsafe.Add(a, uint32(cU))) = eo
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 10105320
	be = aL
	bM = s - aL
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(be) < uint32(s) {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = be
	m.StepsLeft = b - 1
	fs = Fn1837(m, q, ai, bM+1)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if fs != 0 {
		h = fs
		goto c
	}
	li = 37
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(li)
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = aL
	ft = aL
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ft) < uint32(s) {
		goto dk
	}
	lF = *(*int32)(unsafe.Add(a, _consts[112]))
	if lF != 8 {
		goto af
	}
	dd = d + 24
	fD = 0
	fE = d + 160
	lG = *(*int32)(unsafe.Add(a, uint32(fE)+24))
	if lG == fD {
		df = fD
		goto aM
	}
	fF = 3
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(cV) < uint32(de+fF) {
		goto dl
	}
	lH = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	*(*uint8)(unsafe.Add(a, uint32(de)+2)) = uint8(lH)
	lI = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(de))) = uint16(lI)
	lJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = lJ + 3
	*(*int32)(unsafe.Add(a, uint32(fE)+24)) = 0
	df = fF
aM:
	if df&255 == 0 {
		goto af
	}
dm:
	bO = d + 32
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(bO) < uint32(lK) {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 32
aN:
	lY = *(*int32)(unsafe.Add(a, uint32(d)+188))
	ft = lY
	goto dj
b8:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = fh
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aK) < uint32(f) {
		goto dp
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	la = Fn1840(m, fh, aK, a7, k9, 2)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	h = la
	goto c
aO:
	a8 = cX + 1
	a9 = cX + (e1 - Q)
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	e4 = base.B2i32(uint32(f) <= uint32(a8))
	if e4 == 0 {
		goto dr
	}
ds:
	if l4 == 0 {
		goto dt
	}
	if base.B2i32(e4 == 0)|base.B2i32(l4 != 1) != 0 {
		goto h
	}
du:
	aH = 0
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 96 {
		goto dw
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[115])))
	if a9 == kq {
		goto dx
	}
dy:
	aH = aH + 16
	goto dv
bP:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(cW) {
		goto aB
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	ko = *(*int32)(unsafe.Add(a, uint32(kn<<2)+uint32(_consts[116])))
	if ko == 255 {
		goto aB
	}
	cX = cW
	goto aO
bQ:
	km = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = km
	goto aO
dz:
	fg = 1
	a8 = a8 + fg
	a9 = a9 + fg
	goto dq
dr:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	e5 = 2
	kp = *(*int32)(unsafe.Add(a, uint32(bI<<(uint(e5)%32))+uint32(_consts[117])))
	if base.B2i32(kp != 255)|base.B2i32(uint32(bI-45) < uint32(e5))|base.B2i32(bI == 43) != 0 {
		goto dz
	}
	if bI == 58 {
		goto du
	}
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	g = 3
	goto b
dA:
	if l4 == 0 {
		goto dB
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = 1
	ba = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if base.B2i32(e6 != e7) != base.B2i32(ba != e7) {
		goto d
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if kx != 0 {
		goto aP
	}
	ky = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ky != 0 {
		goto aP
	}
	if ba != 7 {
		goto aQ
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if kz != 0 {
		goto d
	}
aQ:
	if e6 != 7 {
		bb = ba
		goto aR
	}
	kA = *(*int32)(unsafe.Add(a, uint32(J)))
	if kA == 5 {
		goto d
	}
	bb = ba
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	kB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	kD = Fn1837(m, c, kB, kC-Q)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if kD != 0 {
		goto f
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1832(m, c, kF, Q, kG-Q)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	if l4 != 0 {
		goto dC
	}
	if bb != 1 {
		goto dD
	}
	if uint32(f) <= uint32(aJ) {
		goto aS
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if kS != 47 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cY + 2
	g = 5
	goto b
aT:
	goto dA
dw:
	bJ = 10110000
	goto aT
dx:
	kr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[118])))
	aI = 0
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI != a9 {
		goto dF
	}
dG:
	if uint32(a9) <= uint32(aI) {
		bJ = aH + 10110016
		goto aT
	}
	goto dy
dF:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(aI+kr))))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+uint32(_consts[119]))))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(Q+aI))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[119]))))
	if kt == kv {
		aI = aI + 1
		goto dE
	}
	goto dG
dB:
	kw = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bb = kw
	goto aR
aP:
	if ba == 7 {
		goto d
	}
	goto aQ
dC:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if kI != 1 {
		goto d
	}
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ)+8)))
	if kJ != kK {
		goto d
	}
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(e8)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(e8)
	goto d
dD:
	if bb == 7 {
		goto dH
	}
	if l1 == 0 {
		goto ah
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fa != kO {
		goto ah
	}
	fb = 4
	if fa != 1 {
		g = fb
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cZ != kP {
		goto ah
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)))
	kR = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = 0
	if cZ == c0 {
		c4 = c0
		goto aU
	}
	c1 = kQ
	c2 = kR
	fc = cZ
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if fd == fe {
		goto dJ
	}
	c4 = fd - fe
aU:
	if c4 == 0 {
		g = fb
		goto b
	}
ah:
	g = 8
	goto b
dH:
	if f-aJ < 2 {
		goto aV
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if kL != 47 {
		goto aV
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+2)))
	if kM == 47 {
		g = 14
		goto b
	}
aV:
	m.StepsLeft = b - 1
	e9 = Fn1836(m, aJ, 20)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	if e9 == 0 {
		g = 14
		goto b
	}
	h = e9
	goto c
dJ:
	c3 = 1
	ff = fc - c3
	if ff != 0 {
		c1 = c1 + c3
		c2 = c2 + c3
		fc = ff
		goto dI
	}
	c4 = c0
	goto aU
aS:
	m.StepsLeft = b - 1
	Fn1838(m, c)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	g = 19
	goto b
dp:
	fi = d + 12
	v = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	ah = fj & 255
	if 0 <= fj {
		goto dK
	}
	if ah&224 == 192 {
		goto dL
	}
	if ah&240 == 224 {
		goto dM
	}
	if ah&248 == 240 {
		goto dN
	}
	bK = v + 1
ai:
	bc = bK
	j = 2097151
D:
	*(*int32)(unsafe.Add(a, uint32(fi))) = bc
	if uint32(j-160) <= 2096991 {
		goto dO
	}
	fn = 255
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(j&fn)+uint32(_consts[111]))))
	fo = base.B2i32(k1 != fn)
dP:
	fp = fo
dQ:
	k2 = base.B2i32(j != 37)
	if k2&base.B2i32(fp == 0) != 0 {
		goto aj
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 37 {
		aK = bd
		goto ag
	}
	if f-bd < 2 {
		goto aj
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+uint32(_consts[110]))))
	if k4 == 255 {
		goto aj
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(k5)+uint32(_consts[110]))))
	if k6 != 255 {
		aK = bd
		goto ag
	}
aj:
	m.StepsLeft = b - 1
	fq = Fn1836(m, aK, 19)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if fq != 0 {
		h = fq
		goto c
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = k8
	goto ag
dK:
	kU = base.B2i32(f-v <= 0)
	if f-v <= 0 {
		goto dR
	}
	fk = v + 1
dS:
	if f-v <= 0 {
		goto dT
	}
	fl = ah
dU:
	bc = fk
	j = fl
	goto D
dR:
	fk = f
	goto dS
dT:
	fl = 2097151
	goto dU
dL:
	if f-v < 2 {
		bK = f
		goto ai
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bc = v + 2
	j = ah<<6&1984 | kV&127
	goto D
dM:
	if f-v < 3 {
		bK = f
		goto ai
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	fm = 127
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bc = v + 3
	j = kW&fm | (ah<<12&61440 | kX&fm<<6)
	goto D
dN:
	if f-v < 4 {
		bK = f
		goto ai
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	c5 = 127
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bc = v + 4
	j = kY&c5 | (ah<<18&1835008 | kZ&c5<<12 | k0&c5<<6)
	goto D
dO:
	B = 2
	if base.B2i32(j&2095104 == 55296)|base.B2i32(1114111 < uint32(j))|(base.B2i32(uint32(j-64976) < 32)|base.B2i32(uint32(j-65534) < uint32(B)))|(base.B2i32(uint32(j-131070) < uint32(B))|base.B2i32(uint32(j-196606) < uint32(B))|(base.B2i32(uint32(j-262142) < uint32(B))|base.B2i32(uint32(j-327678) < uint32(B))))|(base.B2i32(uint32(j-393214) < uint32(B))|base.B2i32(uint32(j-458750) < uint32(B))|(base.B2i32(uint32(j-524286) < uint32(B))|base.B2i32(uint32(j-589822) < uint32(B)))|(base.B2i32(uint32(j-655358) < uint32(B))|base.B2i32(uint32(j-720894) < uint32(B))|(base.B2i32(uint32(j-786430) < uint32(B))|base.B2i32(uint32(j-851966) < uint32(B)))))|(base.B2i32(uint32(j-917502) < uint32(B))|base.B2i32(uint32(j-983038) < uint32(B))|(base.B2i32(uint32(j-1048574) < uint32(B))|base.B2i32(uint32(j-1114110) < uint32(B)))) != 0 {
		fo = 0
		goto dP
	}
	fp = 1
	goto dQ
af:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(fY) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fY + 1
	g = 21
	goto b
dg:
	m.StepsLeft = b - 1
	fX = Fn1840(m, aL, s, q, ai, bL)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if fX != 0 {
		h = fX
		goto c
	}
	goto af
aW:
	fO = d + 12
	x = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	am = fP & 255
	if 0 <= fP {
		goto dV
	}
	if am&224 == 192 {
		goto dW
	}
	if am&240 == 224 {
		goto dX
	}
	if am&248 == 240 {
		goto dY
	}
	bP = x + 1
ak:
	bh = bP
	k = 2097151
E:
	*(*int32)(unsafe.Add(a, uint32(fO))) = bh
	if uint32(k-160) <= 2096991 {
		goto dZ
	}
	fT = 255
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(k&fT)+uint32(_consts[111]))))
	fU = base.B2i32(mb != fT)
d0:
	fV = fU
d1:
	mc = base.B2i32(k != 37)
	if mc&base.B2i32(fV == 0) != 0 {
		goto al
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 37 {
		s = bi
		goto ae
	}
	if f-bi < 2 {
		goto al
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md)+uint32(_consts[110]))))
	if me == 255 {
		goto al
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf)+uint32(_consts[110]))))
	if mg != 255 {
		s = bi
		goto ae
	}
al:
	m.StepsLeft = b - 1
	fW = Fn1836(m, s, 19)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if fW != 0 {
		h = fW
		goto c
	}
	mi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = mi
	goto ae
dc:
	if l4 != 0 {
		goto aW
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if lc != 35 {
		goto aW
	}
	goto dd
de:
	bL = 4
	goto df
di:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(lf)+uint32(_consts[120]))))
	if bL&lg != 0 {
		goto d2
	}
	fr = bM
d3:
	be = be + 1
	bM = fr
	goto dh
d2:
	fr = bM + 2
	goto d3
dk:
	fu = d + 188
	w = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	aj = fv & 255
	if 0 <= fv {
		goto d4
	}
	if aj&224 == 192 {
		goto d5
	}
	if aj&240 == 224 {
		goto d6
	}
	if aj&248 == 240 {
		goto d7
	}
	bN = w + 1
am:
	bf = bN
	ak = 2097151
F:
	*(*int32)(unsafe.Add(a, uint32(fu))) = bf
	if 1114111 < uint32(ak) {
		goto aN
	}
	lq = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	lr = m.T0[lq].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+160, d+24, cV, ak)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if 0 <= lr {
		goto dm
	}
	c7 = 2
	a2 = base.I64_extend_i32_u(ak)
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aM = cV - bg
	if base.B2i32(a2 == 0) == 0 {
		goto d8
	}
	if aM != 0 {
		goto d9
	}
	fC = 0
ea:
	m.StepsLeft = b - 1
	lx = Fn1831(m, q, ai, 8553336, 6)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx == 0 {
		h = c7
		goto c
	}
	lz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	lA = Fn1831(m, q, ai, lz, fC)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA == 0 {
		h = c7
		goto c
	}
	lC = 16947
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(lC)
	m.StepsLeft = b - 1
	lD = Fn1831(m, q, ai, d+29, 3)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if lD == 0 {
		h = c7
		goto c
	}
	goto aN
d4:
	lj = base.B2i32(s-w <= 0)
	if s-w <= 0 {
		goto eb
	}
	fw = w + 1
ec:
	if s-w <= 0 {
		goto ed
	}
	fx = aj
ee:
	bf = fw
	ak = fx
	goto F
eb:
	fw = s
	goto ec
ed:
	fx = 2097151
	goto ee
d5:
	if s-w < 2 {
		bN = s
		goto am
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bf = w + 2
	ak = aj<<6&1984 | lk&127
	goto F
d6:
	if s-w < 3 {
		bN = s
		goto am
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	fy = 127
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bf = w + 3
	ak = ll&fy | (aj<<12&61440 | lm&fy<<6)
	goto F
d7:
	if s-w < 4 {
		bN = s
		goto am
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	c6 = 127
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	bf = w + 4
	ak = ln&c6 | (aj<<18&1835008 | lo&c6<<12 | lp&c6<<6)
	goto F
aX:
	fC = fB
	goto ea
aY:
	if a2 < 0 {
		goto ef
	}
eg:
	lv = 0
	*(*uint8)(unsafe.Add(a, uint32(bg+c9))) = uint8(lv)
	if uint32(aM) < uint32(al) {
		goto eh
	}
	da = al
ei:
	er = jU
	db = fz - da
	dc = bg + da - 1
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db == 0 {
		fB = c9
		goto aX
	}
	jV = 10
	jW = base.I64_div_u_s(er, jV)
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(er-jW*jV))+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(lw)
	fA = 1
	er = jW
	db = db + fA
	dc = dc - fA
	goto ej
d9:
	lt = 48
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(lt)
	fB = 1
	goto aX
ek:
	jS = a2 >> 63
	jT = a2 ^ jS - jS
	if uint32(al) <= uint32(aM) {
		goto el
	}
	eq = jT
	c8 = aM
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == c8 {
		goto en
	}
	r3 = base.I64_div_u_s(eq, int64(10))
	eq = r3
	c8 = c8 + 1
	goto em
d8:
	fz = base.I32_wrap_i64(int64(uint64(a2) >> 63))
	ep = a2
	al = fz
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep == 0 {
		goto ek
	}
	r2 = base.I64_div_s(ep, int64(10))
	ep = r2
	al = al + 1
	goto eo
el:
	jU = jT
	c9 = al
	goto aY
en:
	jU = eq
	c9 = aM
	goto aY
ef:
	lu = 45
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(lu)
	goto eg
eh:
	da = aM
	goto ei
dl:
	df = 254
	goto aM
aZ:
	bO = bO + 1
	goto dn
do:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[120]))))
	if bL&lL != 0 {
		goto ep
	}
	fI = 0
	dh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 4294967293 < uint32(dh) {
		dk = fI
		goto a0
	}
	fJ = dh + 2
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	lQ = *(*int32)(unsafe.Add(a, uint32(di-4)))
	if uint32(lQ) < uint32(fJ) {
		goto eq
	}
	fK = di
	fL = dh
er:
	*(*uint8)(unsafe.Add(a, uint32(fL+fK))) = uint8(dg)
	lT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fM = 1
	fN = lT + fM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = fN
	lU = *(*int32)(unsafe.Add(a, uint32(q)))
	lV = 0
	*(*uint8)(unsafe.Add(a, uint32(lU+fN))) = uint8(lV)
	lW = *(*int32)(unsafe.Add(a, uint32(q)))
	lX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dk = lW + lX - fM
a0:
	if dk == 0 {
		goto f
	}
	goto aZ
ep:
	fG = 2
	fH = *(*int32)(unsafe.Add(a, uint32(dg<<(uint(fG)%32))+uint32(_consts[123])))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(lM)
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(lN)
	m.StepsLeft = b - 1
	lO = Fn1831(m, q, ai, d+29, 3)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO == 0 {
		h = fG
		goto c
	}
	goto aZ
eq:
	m.StepsLeft = b - 1
	dj = Fn1624(m, ai, di, fJ)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if dj == 0 {
		dk = fI
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	lS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fK = dj
	fL = lS
	goto er
dV:
	lZ = base.B2i32(f-x <= 0)
	if f-x <= 0 {
		goto es
	}
	fQ = x + 1
et:
	if f-x <= 0 {
		goto eu
	}
	fR = am
ev:
	bh = fQ
	k = fR
	goto E
es:
	fQ = f
	goto et
eu:
	fR = 2097151
	goto ev
dW:
	if f-x < 2 {
		bP = f
		goto ak
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bh = x + 2
	k = am<<6&1984 | l5&127
	goto E
dX:
	if f-x < 3 {
		bP = f
		goto ak
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	fS = 127
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bh = x + 3
	k = l6&fS | (am<<12&61440 | l7&fS<<6)
	goto E
dY:
	if f-x < 4 {
		bP = f
		goto ak
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	dl = 127
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	bh = x + 4
	k = l8&dl | (am<<18&1835008 | l9&dl<<12 | ma&dl<<6)
	goto E
dZ:
	C = 2
	if base.B2i32(k&2095104 == 55296)|base.B2i32(1114111 < uint32(k))|(base.B2i32(uint32(k-64976) < 32)|base.B2i32(uint32(k-65534) < uint32(C)))|(base.B2i32(uint32(k-131070) < uint32(C))|base.B2i32(uint32(k-196606) < uint32(C))|(base.B2i32(uint32(k-262142) < uint32(C))|base.B2i32(uint32(k-327678) < uint32(C))))|(base.B2i32(uint32(k-393214) < uint32(C))|base.B2i32(uint32(k-458750) < uint32(C))|(base.B2i32(uint32(k-524286) < uint32(C))|base.B2i32(uint32(k-589822) < uint32(C)))|(base.B2i32(uint32(k-655358) < uint32(C))|base.B2i32(uint32(k-720894) < uint32(C))|(base.B2i32(uint32(k-786430) < uint32(C))|base.B2i32(uint32(k-851966) < uint32(C)))))|(base.B2i32(uint32(k-917502) < uint32(C))|base.B2i32(uint32(k-983038) < uint32(C))|(base.B2i32(uint32(k-1048574) < uint32(C))|base.B2i32(uint32(k-1114110) < uint32(C)))) != 0 {
		fU = 0
		goto d0
	}
	fV = 1
	goto d1
c3:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	fZ = d + 16
	ml = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	f0 = Fn1840(m, dm, X, fZ, ml, 1)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if f0 != 0 {
		h = f0
		goto c
	}
	m.StepsLeft = b - 1
	mn = Fn1841(m, c, fZ)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	h = mn
	goto c
c4:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	f1 = d + 16
	mp = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	f2 = Fn1840(m, dm, X, f1, mp, 1)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if f2 != 0 {
		h = f2
		goto c
	}
	m.StepsLeft = b - 1
	f3 = Fn1841(m, c, f1)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if f3 != 0 {
		h = f3
		goto c
	}
	ms = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ms + 1
	if dn == 35 {
		goto ew
	}
	f4 = 20
ex:
	g = f4
	goto b
ew:
	f4 = 21
	goto ex
c5:
	mt = base.B2i32(f-y <= 0)
	if f-y <= 0 {
		goto ey
	}
	f7 = y + 1
ez:
	if f-y <= 0 {
		goto eA
	}
	f8 = an
eB:
	bj = f7
	l = f8
	goto C
ey:
	f7 = f
	goto ez
eA:
	f8 = 2097151
	goto eB
c6:
	if f-y < 2 {
		bQ = f
		goto ac
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bj = y + 2
	l = an<<6&1984 | mu&127
	goto C
c7:
	if f-y < 3 {
		bQ = f
		goto ac
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	f9 = 127
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bj = y + 3
	l = mv&f9 | (an<<12&61440 | mw&f9<<6)
	goto C
c8:
	if f-y < 4 {
		bQ = f
		goto ac
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	do = 127
	my = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	bj = y + 4
	l = mx&do | (an<<18&1835008 | my&do<<12 | mz&do<<6)
	goto C
c9:
	D = 2
	if base.B2i32(l&2095104 == 55296)|base.B2i32(1114111 < uint32(l))|(base.B2i32(uint32(l-64976) < 32)|base.B2i32(uint32(l-65534) < uint32(D)))|(base.B2i32(uint32(l-131070) < uint32(D))|base.B2i32(uint32(l-196606) < uint32(D))|(base.B2i32(uint32(l-262142) < uint32(D))|base.B2i32(uint32(l-327678) < uint32(D))))|(base.B2i32(uint32(l-393214) < uint32(D))|base.B2i32(uint32(l-458750) < uint32(D))|(base.B2i32(uint32(l-524286) < uint32(D))|base.B2i32(uint32(l-589822) < uint32(D)))|(base.B2i32(uint32(l-655358) < uint32(D))|base.B2i32(uint32(l-720894) < uint32(D))|(base.B2i32(uint32(l-786430) < uint32(D))|base.B2i32(uint32(l-851966) < uint32(D)))))|(base.B2i32(uint32(l-917502) < uint32(D))|base.B2i32(uint32(l-983038) < uint32(D))|(base.B2i32(uint32(l-1048574) < uint32(D))|base.B2i32(uint32(l-1114110) < uint32(D)))) != 0 {
		gb = 0
		goto da
	}
	gc = 1
	goto db
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	hV = d + 160
	cb = 0
	hW = d + 32
	dY = *(*int32)(unsafe.Add(a, uint32(hW)))
	K = dY
	cc = 3
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(K) {
		goto G
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aU != 92 {
		goto eD
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pa != 1 {
		goto G
	}
eE:
	if base.B2i32(l4 == cb)&(base.B2i32(aU == 63)|base.B2i32(aU == 35)) != 0 {
		goto G
	}
	if aU != 46 {
		goto eF
	}
	hX = K
eG:
	hY = 1
	K = hX + hY
	cc = cc - hY
	goto eC
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	if ar == 0 {
		goto f
	}
	if uint32(f) <= uint32(ar) {
		goto d
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if hU != 35 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar + 1
	g = 21
	goto b
aK:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+160))
	m.StepsLeft = b - 1
	o8 = Fn1842(m, c, dX, r-dX)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	if o8 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N + (base.B2i32(N == 0) | base.B2i32(dX != r))
	ar = r
	goto a2
an:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r + 2
	Z = N
	goto i
eI:
	if base.B2i32(l4 == 0)&(base.B2i32(ao == 63)|base.B2i32(ao == 35)) != 0 {
		goto aK
	}
	if ao != 46 {
		goto eJ
	}
	mW = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if r == mW {
		goto a3
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(r-1))))
	if gm == 47 {
		goto a3
	}
	if gm != 92 {
		Z = N
		goto i
	}
	mX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mX == 1 {
		Z = N
		goto i
	}
a3:
	goto a1
cZ:
	if ao != 47 {
		goto eI
	}
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = r + ge
	Z = N + ge
	goto i
c0:
	if base.B2i32(gf != 50)|base.B2i32(gg|32 != 101) != 0 {
		goto an
	}
	mP = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if r == mP {
		goto a4
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(r-1))))
	if gi == 47 {
		goto a4
	}
	if gi != 92 {
		goto an
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mQ == 1 {
		goto an
	}
a4:
	goto a1
c1:
	gh = f - e1
	goto c2
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	gn = *(*int32)(unsafe.Add(a, uint32(d)+188))
	gp = gn - 1
	dp = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if uint32(dp) < uint32(gp) {
		goto eK
	}
eL:
	gq = 0
	dq = base.B2i32(l4 == gq)
	m0 = m.G0
	e = m0 - 1040
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+1024)) = gn
	dr = e + 1024
	bS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bS == gq {
		goto eM
	}
	if uint32(dr) < uint32(e+bS+2) {
		goto eN
	}
	bT = e
	dt = bS
	gs = dr
eO:
	if dt != 0 {
		goto eP
	}
eQ:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	gt = bT
	gu = gs
	du = bT + m4
eR:
	m5 = 47
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(m5)
	gv = du + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = gv
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = gv
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+1036)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	i = gt
	o = m7
	F = gu
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(f) {
		goto eS
	}
	oz = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	oA = *(*int32)(unsafe.Add(a, uint32(e)+1036))
	oB = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	bo = oA
	aS = oz
	bp = oB
eT:
	if uint32(aS) <= uint32(bp) {
		goto eU
	}
	hs = 0
eV:
	if hs == 0 {
		goto eW
	}
	hu = bo
eX:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hu
	m.StepsLeft = b - 1
	oG = Fn1849(m, c, i, aS-i)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	if oG != 0 {
		aq = i
		goto m
	}
	if i != e {
		goto eY
	}
eZ:
	oK = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	ca = oK
ap:
	m.G0 = e + 1040
	ar = ca
	goto a2
eJ:
	if ao != 92 {
		goto a5
	}
	mR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mR == 1 {
		goto a5
	}
	m.StepsLeft = b - 1
	mS = Fn1836(m, r, 22)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if mS != 0 {
		goto f
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+160))
	m.StepsLeft = b - 1
	mU = Fn1842(m, c, gj, r-gj)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if mU != 0 {
		goto f
	}
	gk = 1
	gl = r + gk
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = gl
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = gl
	Z = N + gk
	goto i
eK:
	m.StepsLeft = b - 1
	mY = Fn1842(m, c, dp, gp-dp)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY != 0 {
		goto f
	}
	goto eL
e:
	ca = 0
	goto ap
eM:
	gt = e
	gu = dr
	du = e
	goto eR
eN:
	gr = bS + 1024
	m.StepsLeft = b - 1
	ds = Fn1607(m, gr)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if ds == 0 {
		goto e
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bT = ds
	dt = m2
	gs = ds + gr
	goto eO
eP:
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, bT, m3, dt)
	goto eQ
a6:
	b9 = o
	aT = hO
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	if uint32(b9) < uint32(hQ) {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = aT
	i = hN
	o = hQ
	F = hP
	goto ao
a7:
	dW = b8 + gE
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = dW
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = dW + (nj - i)
	hN = b8
	hO = dW
	hP = b8 + dx
	goto a6
g:
	o3 = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	hM = o3 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1024)) = hM
	i = U
	o = hM
	F = V
	goto ao
a8:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+1036))
	if dV != 0 {
		goto q
	}
	oY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oY != 7 {
		goto q
	}
	switch bs - b7 - 2 {
	case 0:
		goto a9
	case 1:
		goto e2
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = bs
	hL = 1
	*(*int32)(unsafe.Add(a, uint32(e)+1036)) = dV + hL
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	if uint32(f) <= uint32(o2+hL) {
		goto e3
	}
e4:
	U = hJ
	V = hK
	goto g
ba:
	dU = b6 + gJ
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = dU
	hI = dU + (gI - i)
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = hI
	hJ = b6
	bs = dU
	b7 = hI
	hK = b6 + dy
	goto a8
bb:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+1036))
	if dT != 0 {
		goto r
	}
	oT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oT != 7 {
		goto r
	}
	switch br - b5 - 2 {
	case 0:
		goto bc
	case 1:
		goto e5
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = br
	hH = 1
	*(*int32)(unsafe.Add(a, uint32(e)+1036)) = dT + hH
	oX = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	if uint32(f) <= uint32(oX+hH) {
		goto e6
	}
e7:
	U = hF
	V = hG
	goto g
bd:
	dS = b4 + gO
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = dS
	hE = dS + (gN - i)
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = hE
	hF = b4
	br = dS
	b5 = hE
	hG = b4 + dz
	goto bb
m:
	hD = 0
	if aq == e {
		ca = hD
		goto ap
	}
	m.StepsLeft = b - 1
	oR = Fn1610(m, aq)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	ca = hD
	goto ap
be:
	oL = 37
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(oL)
	hC = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[123])))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	*(*uint8)(unsafe.Add(a, uint32(bq)+1)) = uint8(oM)
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = bq + 3
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bq)+2)) = uint8(oN)
	oO = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	m.StepsLeft = b - 1
	oP = Fn1836(m, oO, 19)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	if oP == 0 {
		U = dR
		V = hB
		goto g
	}
	aq = dR
	goto m
bf:
	hA = b3 + gT
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = hA + (nG - i)
	dR = b3
	bq = hA
	hB = b3 + dD
	goto be
bg:
	hz = b2 + g6
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = hz
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = hz + (nZ - i)
	U = b2
	V = dJ + b2
	goto g
bh:
	hy = b1 + hl
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = hy
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = hy + (om - i)
	U = b1
	V = dO + b1
	goto g
bi:
	hx = b0 + hp
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = hx
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = hx + (ou - i)
	U = b0
	V = dQ + b0
	goto g
bj:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1024)) = hw
	o = hw
	goto ao
eS:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bU = base.I32_extend8_s(Y)
	if bU < 0 {
		goto e8
	}
	if Y != 92 {
		goto e9
	}
	nt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nt == 1 {
		goto bk
	}
	m.StepsLeft = b - 1
	nu = Fn1836(m, o, 22)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu != 0 {
		aq = i
		goto m
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	nw = 47
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(nw)
	bX = gM + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = bX
	gN = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	if uint32(bX) < uint32(F) {
		goto fa
	}
	gO = bX - i
	dz = gO << 1
	if i == e {
		goto fb
	}
	m.StepsLeft = b - 1
	gQ = Fn1608(m, i, dz)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if gQ != 0 {
		b4 = gQ
		goto bd
	}
	m.StepsLeft = b - 1
	nz = Fn1610(m, i)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto e
e8:
	gw = e + 1024
	z = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	ap = gx & 255
	if 0 <= gx {
		goto fc
	}
	if ap&224 == 192 {
		goto fd
	}
	if ap&240 == 224 {
		goto fe
	}
	if ap&248 == 240 {
		goto ff
	}
	bV = z + 1
aq:
	bl = bV
	n = 2097151
H:
	*(*int32)(unsafe.Add(a, uint32(gw))) = bl
	if uint32(n-160) <= 2096991 {
		goto fg
	}
	gB = 255
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(n&gB)+uint32(_consts[111]))))
	gC = base.B2i32(nf != gB)
fh:
	gD = gC
fi:
	if gD == 0 {
		goto fj
	}
fk:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	ni = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	if uint32(dw+(ni-o)*3+1) < uint32(F) {
		goto fl
	}
	nj = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	gE = dw - i
	dx = gE << 1
	if i == e {
		goto fm
	}
	m.StepsLeft = b - 1
	gG = Fn1608(m, i, dx)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if gG != 0 {
		b8 = gG
		goto a7
	}
	m.StepsLeft = b - 1
	nm = Fn1610(m, i)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto e
fc:
	m8 = base.B2i32(f-z <= 0)
	if f-z <= 0 {
		goto fn
	}
	gy = z + 1
fo:
	if f-z <= 0 {
		goto fp
	}
	gz = ap
fq:
	bl = gy
	n = gz
	goto H
fn:
	gy = f
	goto fo
fp:
	gz = 2097151
	goto fq
fd:
	if f-z < 2 {
		bV = f
		goto aq
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	bl = z + 2
	n = ap<<6&1984 | m9&127
	goto H
fe:
	if f-z < 3 {
		bV = f
		goto aq
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	gA = 127
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	bl = z + 3
	n = na&gA | (ap<<12&61440 | nb&gA<<6)
	goto H
ff:
	if f-z < 4 {
		bV = f
		goto aq
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	dv = 127
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	bl = z + 4
	n = nc&dv | (ap<<18&1835008 | nd&dv<<12 | ne&dv<<6)
	goto H
fg:
	E = 2
	if base.B2i32(n&2095104 == 55296)|base.B2i32(1114111 < uint32(n))|(base.B2i32(uint32(n-64976) < 32)|base.B2i32(uint32(n-65534) < uint32(E)))|(base.B2i32(uint32(n-131070) < uint32(E))|base.B2i32(uint32(n-196606) < uint32(E))|(base.B2i32(uint32(n-262142) < uint32(E))|base.B2i32(uint32(n-327678) < uint32(E))))|(base.B2i32(uint32(n-393214) < uint32(E))|base.B2i32(uint32(n-458750) < uint32(E))|(base.B2i32(uint32(n-524286) < uint32(E))|base.B2i32(uint32(n-589822) < uint32(E)))|(base.B2i32(uint32(n-655358) < uint32(E))|base.B2i32(uint32(n-720894) < uint32(E))|(base.B2i32(uint32(n-786430) < uint32(E))|base.B2i32(uint32(n-851966) < uint32(E)))))|(base.B2i32(uint32(n-917502) < uint32(E))|base.B2i32(uint32(n-983038) < uint32(E))|(base.B2i32(uint32(n-1048574) < uint32(E))|base.B2i32(uint32(n-1114110) < uint32(E)))) != 0 {
		gC = 0
		goto fh
	}
	gD = 1
	goto fi
fj:
	m.StepsLeft = b - 1
	ng = Fn1836(m, o, 19)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if ng != 0 {
		aq = i
		goto m
	}
	goto fk
fl:
	hN = i
	hO = dw
	hP = F
	goto a6
fm:
	m.StepsLeft = b - 1
	gF = Fn1607(m, dx)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	if gF == 0 {
		goto e
	}
	b8 = gF
	goto a7
bk:
	dA = 0
	if base.B2i32(dq == dA)|base.B2i32(base.B2i32(bU == 63)|base.B2i32(bU == 35) == dA) == dA {
		goto fr
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[120]))))
	if nF&16 != 0 {
		goto fs
	}
	if Y != 37 {
		goto ft
	}
	if f-o < 3 {
		goto bl
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[110]))))
	if n4 == 255 {
		goto bl
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[110]))))
	if n5 != 255 {
		goto fu
	}
bl:
	m.StepsLeft = b - 1
	n6 = Fn1836(m, o, 19)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if n6 == 0 {
		goto I
	}
	aq = i
	goto m
e9:
	if Y != 47 {
		goto bk
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	no = 47
	*(*uint8)(unsafe.Add(a, uint32(gH))) = uint8(no)
	bW = gH + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = bW
	gI = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	if uint32(bW) < uint32(F) {
		goto fv
	}
	gJ = bW - i
	dy = gJ << 1
	if i == e {
		goto fw
	}
	m.StepsLeft = b - 1
	gL = Fn1608(m, i, dy)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if gL != 0 {
		b6 = gL
		goto ba
	}
	m.StepsLeft = b - 1
	nr = Fn1610(m, i)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	goto e
fv:
	hJ = i
	bs = bW
	b7 = gI
	hK = F
	goto a8
fw:
	m.StepsLeft = b - 1
	gK = Fn1607(m, dy)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if gK == 0 {
		goto e
	}
	b6 = gK
	goto ba
fa:
	hF = i
	br = bX
	b5 = gN
	hG = F
	goto bb
fb:
	m.StepsLeft = b - 1
	gP = Fn1607(m, dz)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if gP == 0 {
		goto e
	}
	b4 = gP
	goto bd
fr:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	gR = *(*int32)(unsafe.Add(a, uint32(e)+1036))
	if gR != 0 {
		goto s
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nB != 7 {
		goto s
	}
	switch aN - dB - 2 {
	case 0:
		goto bm
	case 1:
		goto fx
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+1032)) = aN
	gS = gR + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1036)) = gS
	bo = gS
	aS = aN
	bp = aN
	goto eT
bm:
	m.StepsLeft = b - 1
	nD = Fn1843(m, dB, aN)
	a = m.M
	b = m.StepsLeft
	if nD == 0 {
		goto s
	}
	nE = 58
	*(*uint8)(unsafe.Add(a, uint32(dB)+1)) = uint8(nE)
	goto s
fx:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(aN-1))))
	if nC != 47 {
		goto s
	}
	goto bm
fs:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	if uint32(dC+4) < uint32(F) {
		dR = i
		bq = dC
		hB = F
		goto be
	}
	nG = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	gT = dC - i
	dD = gT << 1
	if i == e {
		goto fy
	}
	m.StepsLeft = b - 1
	gV = Fn1608(m, i, dD)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	if gV != 0 {
		b3 = gV
		goto bf
	}
	m.StepsLeft = b - 1
	nJ = Fn1610(m, i)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	goto e
fy:
	m.StepsLeft = b - 1
	gU = Fn1607(m, dD)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if gU == 0 {
		goto e
	}
	b3 = gU
	goto bf
fz:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[111]))))
	if or == 255 {
		goto fA
	}
fB:
	ho = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(bU)
	dP = ho + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = dP
	if uint32(dP) < uint32(F) {
		U = i
		V = F
		goto g
	}
	ou = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	hp = dP - i
	dQ = hp << 1
	if i == e {
		goto fC
	}
	m.StepsLeft = b - 1
	hr = Fn1608(m, i, dQ)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	if hr != 0 {
		b0 = hr
		goto bi
	}
	m.StepsLeft = b - 1
	ox = Fn1610(m, i)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	goto e
ft:
	if Y != 46 {
		goto fz
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	nL = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	if gW == nL {
		goto fD
	}
	dH = gW
fE:
	nY = 46
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(nY)
	dI = dH + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = dI
	if uint32(dI) < uint32(F) {
		U = i
		V = F
		goto g
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	g6 = dI - i
	dJ = g6 << 1
	if i == e {
		goto fF
	}
	m.StepsLeft = b - 1
	g8 = Fn1608(m, i, dJ)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	if g8 != 0 {
		b2 = g8
		goto bg
	}
	m.StepsLeft = b - 1
	n2 = Fn1610(m, i)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	goto e
fD:
	gX = e + 1028
	dE = e + 1032
	dF = e + 1036
	S = o
	bm = 3
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(S) {
		goto J
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aO != 92 {
		goto fH
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nM != 1 {
		goto J
	}
fI:
	if base.B2i32(aO == 63)|base.B2i32(aO == 35) != 0 {
		goto fJ
	}
	gY = 0
fK:
	if gY != 0 {
		goto J
	}
	if aO != 46 {
		goto fL
	}
	gZ = S
fM:
	g0 = 1
	S = gZ + g0
	bm = bm - g0
	goto fG
fN:
	nW = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	if aP != nW {
		hv = aP
		goto bj
	}
	nX = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	dH = nX
	goto fE
t:
	goto fN
fO:
	if uint32(0-bm) < 4294967294 {
		aP = o
		goto t
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nP != 7 {
		goto bn
	}
	g1 = 1
	nQ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if nQ != g1 {
		goto bn
	}
	g2 = 1
	nR = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.StepsLeft = b - 1
	nS = Fn1848(m, i+g2, nR-g2)
	a = m.M
	b = m.StepsLeft
	if nS != 0 {
		goto K
	}
	if bm == 1 {
		g4 = g1
		goto bo
	}
K:
	aP = S
	goto t
J:
	goto fO
fH:
	if aO != 47 {
		goto fI
	}
	goto J
fJ:
	gY = dq
	goto fK
fL:
	if base.B2i32(aO != 37)|base.B2i32(uint32(f) < uint32(S+3)) != 0 {
		aP = o
		goto t
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if nN != 50 {
		aP = o
		goto t
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if nO|32 != 101 {
		aP = o
		goto t
	}
	gZ = S + 2
	goto fM
bo:
	*(*int32)(unsafe.Add(a, uint32(dF))) = g4 - 1
	nT = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = nT
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = dG - 1
	if uint32(bY) <= uint32(i) {
		goto fQ
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dG-2))))
	if nU != 47 {
		dG = bY
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = bY
	g5 = bY
fR:
	*(*int32)(unsafe.Add(a, uint32(dE))) = g5
	goto K
bn:
	if bm != 1 {
		goto K
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if g3 == 0 {
		goto K
	}
	g4 = g3
	goto bo
fQ:
	nV = *(*int32)(unsafe.Add(a, uint32(gX)))
	g5 = nV
	goto fR
fF:
	m.StepsLeft = b - 1
	g7 = Fn1607(m, dJ)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if g7 == 0 {
		goto e
	}
	b2 = g7
	goto bg
I:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	ol = 37
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(ol)
	dN = hk + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1028)) = dN
	if uint32(dN) < uint32(F) {
		U = i
		V = F
		goto g
	}
	om = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	hl = dN - i
	dO = hl << 1
	if i == e {
		goto fS
	}
	m.StepsLeft = b - 1
	hn = Fn1608(m, i, dO)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if hn != 0 {
		b1 = hn
		goto bh
	}
	m.StepsLeft = b - 1
	op = Fn1610(m, i)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	goto e
fu:
	if base.B2i32(g9 != 50)|base.B2i32(ha|32 != 101) != 0 {
		goto I
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(e)+1032))
	n9 = *(*int32)(unsafe.Add(a, uint32(e)+1028))
	if n8 != n9 {
		goto I
	}
	hb = e + 1028
	dK = e + 1032
	dL = e + 1036
	T = o
	bn = 3
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(T) {
		goto L
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aQ != 92 {
		goto fU
	}
	oa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oa != 1 {
		goto L
	}
fV:
	if base.B2i32(aQ == 63)|base.B2i32(aQ == 35) != 0 {
		goto fW
	}
	hc = 0
fX:
	if hc != 0 {
		goto L
	}
	if aQ != 46 {
		goto fY
	}
	hd = T
fZ:
	he = 1
	T = hd + he
	bn = bn - he
	goto fT
f0:
	ok = *(*int32)(unsafe.Add(a, uint32(e)+1024))
	if aR != ok {
		hv = aR
		goto bj
	}
	goto I
u:
	goto f0
f1:
	if uint32(0-bn) < 4294967294 {
		aR = o
		goto u
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if od != 7 {
		goto bp
	}
	hf = 1
	oe = *(*int32)(unsafe.Add(a, uint32(dL)))
	if oe != hf {
		goto bp
	}
	hg = 1
	of = *(*int32)(unsafe.Add(a, uint32(dK)))
	m.StepsLeft = b - 1
	og = Fn1848(m, i+hg, of-hg)
	a = m.M
	b = m.StepsLeft
	if og != 0 {
		goto M
	}
	if bn == 1 {
		hi = hf
		goto bq
	}
M:
	aR = T
	goto u
L:
	goto f1
fU:
	if aQ != 47 {
		goto fV
	}
	goto L
fW:
	hc = dq
	goto fX
fY:
	if base.B2i32(aQ != 37)|base.B2i32(uint32(f) < uint32(T+3)) != 0 {
		aR = o
		goto u
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if ob != 50 {
		aR = o
		goto u
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if oc|32 != 101 {
		aR = o
		goto u
	}
	hd = T + 2
	goto fZ
bq:
	*(*int32)(unsafe.Add(a, uint32(dL))) = hi - 1
	oh = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = oh
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = dM - 1
	if uint32(bZ) <= uint32(i) {
		goto f3
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(dM-2))))
	if oi != 47 {
		dM = bZ
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = bZ
	hj = bZ
f4:
	*(*int32)(unsafe.Add(a, uint32(dK))) = hj
	goto M
bp:
	if bn != 1 {
		goto M
	}
	hh = *(*int32)(unsafe.Add(a, uint32(dL)))
	if hh == 0 {
		goto M
	}
	hi = hh
	goto bq
f3:
	oj = *(*int32)(unsafe.Add(a, uint32(hb)))
	hj = oj
	goto f4
fS:
	m.StepsLeft = b - 1
	hm = Fn1607(m, dO)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if hm == 0 {
		goto e
	}
	b1 = hm
	goto bh
fA:
	m.StepsLeft = b - 1
	os = Fn1836(m, o, 19)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os != 0 {
		aq = i
		goto m
	}
	goto fB
fC:
	m.StepsLeft = b - 1
	hq = Fn1607(m, dQ)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if hq == 0 {
		goto e
	}
	b0 = hq
	goto bi
eU:
	hs = bo
	goto eV
eW:
	if bo != 0 {
		goto v
	}
	oC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oC != 7 {
		goto v
	}
	switch aS - bp - 2 {
	case 0:
		goto br
	case 1:
		goto f5
	default:
	}
v:
	ht = bo + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1036)) = ht
	hu = ht
	goto eX
br:
	m.StepsLeft = b - 1
	oE = Fn1843(m, bp, aS)
	a = m.M
	b = m.StepsLeft
	if oE == 0 {
		goto v
	}
	oF = 58
	*(*uint8)(unsafe.Add(a, uint32(bp)+1)) = uint8(oF)
	goto v
f5:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(aS-1))))
	if oD != 47 {
		goto v
	}
	goto br
eY:
	m.StepsLeft = b - 1
	oI = Fn1610(m, i)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	goto eZ
bc:
	m.StepsLeft = b - 1
	oV = Fn1843(m, b5, br)
	a = m.M
	b = m.StepsLeft
	if oV == 0 {
		goto r
	}
	oW = 58
	*(*uint8)(unsafe.Add(a, uint32(b5)+1)) = uint8(oW)
	goto r
e5:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(br-1))))
	if oU != 47 {
		goto r
	}
	goto bc
e6:
	*(*int32)(unsafe.Add(a, uint32(e)+1036)) = dT + 2
	goto e7
a9:
	m.StepsLeft = b - 1
	o0 = Fn1843(m, b7, bs)
	a = m.M
	b = m.StepsLeft
	if o0 == 0 {
		goto q
	}
	o1 = 58
	*(*uint8)(unsafe.Add(a, uint32(b7)+1)) = uint8(o1)
	goto q
e2:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(bs-1))))
	if oZ != 47 {
		goto q
	}
	goto a9
e3:
	*(*int32)(unsafe.Add(a, uint32(e)+1036)) = dV + 2
	goto e4
e1:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	o5 = 37
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(o5)
	hR = 1
	hS = 2
	hT = *(*int32)(unsafe.Add(a, uint32(o4<<(uint(hS)%32))+uint32(_consts[123])))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	*(*uint8)(unsafe.Add(a, uint32(aT+hR))) = uint8(o6)
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(hT)+1)))
	*(*uint8)(unsafe.Add(a, uint32(aT+hS))) = uint8(o7)
	b9 = b9 + hR
	aT = aT + 3
	goto e0
eH:
	if hU != 63 {
		g = 18
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar + 1
	g = 20
	goto b
bs:
	if h7 != 0 {
		goto f
	}
	pr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Z = pr
	goto i
ar:
	h7 = 0
	goto bs
n:
	h7 = aV
	goto bs
f6:
	if uint32(0-cc) < 4294967294 {
		goto ar
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(hV)))
	if uint32(dZ) < uint32(dY) {
		goto f7
	}
f8:
	pe = base.B2i32(uint32(K) < uint32(f))
	if uint32(K) < uint32(f) {
		goto f9
	}
	h0 = f - 1
ga:
	*(*int32)(unsafe.Add(a, uint32(hW))) = h0
	if uint32(K) < uint32(f) {
		goto gb
	}
	d0 = f
gc:
	*(*int32)(unsafe.Add(a, uint32(hV))) = d0
	*(*int32)(unsafe.Add(a, uint32(d+188))) = d0
	if cc == 1 {
		goto gd
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h3 == 0 {
		goto ar
	}
	h4 = 0
	h5 = h3 - 1
	po = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h6 = h5 + po
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	if pp != 47 {
		aV = h4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h5
	pq = 0
	*(*uint8)(unsafe.Add(a, uint32(h6))) = uint8(pq)
	aV = h4
	goto n
G:
	goto f6
eD:
	if aU != 47 {
		goto eE
	}
	goto G
eF:
	if base.B2i32(aU != 37)|base.B2i32(uint32(f) < uint32(K+3)) != 0 {
		aV = cb
		goto n
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if pb != 50 {
		aV = cb
		goto n
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if pc|32 != 101 {
		aV = cb
		goto n
	}
	hX = K + 2
	goto eG
f7:
	m.StepsLeft = b - 1
	hZ = Fn1842(m, c, dZ, dZ^-1+dY)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	if hZ != 0 {
		aV = hZ
		goto n
	}
	goto f8
f9:
	h0 = K
	goto ga
gb:
	d0 = K + 1
	goto gc
gd:
	pf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pf != 7 {
		goto N
	}
	pg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if pg != 1 {
		goto N
	}
	ph = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(ph) < 3 {
		goto N
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+1)))
	if 25 < uint32((pi&223-65)&255) {
		goto N
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+2)))
	if pj == 58 {
		goto bt
	}
N:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cd == 0 {
		goto bt
	}
	pk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = pk - 1
	pl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ce = cd + pl
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ce) <= uint32(cd) {
		h2 = ce
		goto gf
	}
	cf = ce - 1
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if pm != 47 {
		ce = cf
		goto ge
	}
	pn = 0
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(pn)
	h2 = cf
gf:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h2 - cd
bt:
	goto ar
cU:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	aW = pt
	goto cV
cW:
	d1 = 18
	if aW == 47 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = as + 1
		g = d1
		goto b
	}
	if aW != 92 {
		g = d1
		goto b
	}
	m.StepsLeft = b - 1
	ib = Fn1836(m, as, 22)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	if ib != 0 {
		h = ib
		goto c
	}
	pw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = pw + 1
	g = d1
	goto b
aJ:
	if ia == 0 {
		goto gg
	}
	if l4 == 0 {
		goto d
	}
	px = *(*int32)(unsafe.Add(a, uint32(J)))
	if px != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	py = Fn1842(m, c, 8581403, 0)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	h = py
	goto c
cX:
	if aW != 63 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as + 1
	g = 20
	goto b
gg:
	ic = 18
	if aW != 47 {
		g = ic
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as + 1
	g = ic
	goto b
gh:
	if l4|base.B2i32(t-W != 2) != 0 {
		goto bu
	}
	ik = 0
	if uint32(t-W) < 2 {
		d3 = ik
		goto bv
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 25 < uint32((pE&223-65)&255) {
		d3 = ik
		goto bv
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	d3 = base.B2i32(il == 58) | base.B2i32(il == 124)
bv:
	if d3 == 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	im = Fn1836(m, W, 28)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	if im != 0 {
		h = im
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	g = 18
	goto b
B:
	goto gh
aI:
	if uint32(f) < uint32(t+4) {
		cg = t
		ch = O
		goto as
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if pB|32 != 110 {
		cg = t
		ch = O
		goto as
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if pC != 45 {
		cg = t
		ch = O
		goto as
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	pD = base.B2i32(d2 == 45)
	if d2 == 45 {
		goto gi
	}
	ih = O
gj:
	if d2 == 45 {
		goto gk
	}
	ii = t
gl:
	cg = ii
	ch = ih
as:
	ij = cg + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ij
	t = ij
	O = ch
	goto aa
cR:
	ig = t + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ig
	t = ig
	O = O | 2
	goto aa
cS:
	ie = O | 4
	goto cT
gi:
	ih = O | 4
	goto gj
gk:
	ii = t + 3
	goto gl
bu:
	in = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if W == t {
		goto gm
	}
	m.StepsLeft = b - 1
	io = Fn1845(m, W, t, J, in, O)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	if io != 0 {
		h = io
		goto c
	}
	pI = *(*int32)(unsafe.Add(a, uint32(J)))
	ip = 1
	if uint32(ip) < uint32(pI-ip) {
		goto l
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if pJ != 9 {
		goto l
	}
	pK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d4 = 8398714
	d5 = pK
	iq = 9
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if ir == is {
		goto gp
	}
	iu = ir - is
gq:
	if iu != 0 {
		goto l
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn1844(m, J, pL)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto l
gm:
	m.StepsLeft = b - 1
	Fn1844(m, J, in)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	goto l
gp:
	d6 = 1
	it = iq - d6
	if it != 0 {
		d4 = d4 + d6
		d5 = d5 + d6
		iq = it
		goto gn
	}
	iu = 0
	goto gq
aG:
	aa = 18
	if l1 == 0 {
		g = aa
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if pP != 7 {
		g = aa
		goto b
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iy = Fn1846(m, bH, J, pQ)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	if iy != 0 {
		h = iy
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d7 = 0
	iz = f - cj
	if uint32(iz) < 2 {
		aY = d7
		goto w
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if 25 < uint32((pS&223-65)&255) {
		aY = d7
		goto w
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+1)))
	if base.B2i32(iA != 124)&base.B2i32(iA != 58) != 0 {
		aY = d7
		goto w
	}
	if iz == 2 {
		aY = 1
		goto w
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+2)))
	iB = pT - 35
	if 57 < uint32(iB&255) {
		aY = 0
		goto w
	}
	aY = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(iB)) % 64)))
w:
	if aY&1 != 0 {
		g = aa
		goto b
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if pU != 0 {
		g = aa
		goto b
	}
	pV = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if pV == 0 {
		g = aa
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	pX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	d8 = 0
	iC = base.B2i32(pW != 47)
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = d8
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == pX {
		g = aa
		goto b
	}
	iD = aZ + ck
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	if pY != 47 {
		goto gt
	}
	if iC == 0 {
		goto gu
	}
	d9 = d8 + ck
	iF = 0
	if uint32(iD-d9) < 2 {
		ea = iF
		goto bw
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if 25 < uint32((pZ&223-65)&255) {
		ea = iF
		goto bw
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+1)))
	ea = base.B2i32(p0 == 58)
bw:
	if ea == 0 {
		g = aa
		goto b
	}
	m.StepsLeft = b - 1
	iG = Fn1849(m, c, ck, aZ)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	if iG == 0 {
		g = aa
		goto b
	}
	h = iG
	goto c
cP:
	if iv != 92 {
		goto aG
	}
	m.StepsLeft = b - 1
	iw = Fn1836(m, ci, 22)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if iw != 0 {
		h = iw
		goto c
	}
	pO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ix = pO
	goto cQ
gt:
	aZ = aZ + 1
	goto gs
gu:
	iE = 1
	d8 = aZ + iE
	iC = iE
	goto gr
aF:
	cm = 18
	if l1 == 0 {
		g = cm
		goto b
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p8 != 7 {
		g = cm
		goto b
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iK = Fn1846(m, bH, J, p9)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	if iK != 0 {
		h = iK
		goto c
	}
	m.StepsLeft = b - 1
	iL = Fn1851(m, l1, c)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	if iL != 0 {
		h = iL
		goto c
	}
	qc = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iM = Fn1850(m, cT, q, qc)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	if iM != 0 {
		h = iM
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ec != 35 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ed + 1
	qg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn1829(m, a7, qg)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	g = 21
	goto b
cN:
	if eb != 92 {
		ec = eb
		goto aF
	}
	m.StepsLeft = b - 1
	iI = Fn1836(m, cl, 22)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	if iI != 0 {
		h = iI
		goto c
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iJ = p7
	goto cO
gw:
	if uint32(f) <= uint32(ed) {
		goto d
	}
	qi = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn1829(m, q, qi)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ee = 0
	iN = f - bt
	if uint32(iN) < 2 {
		a0 = ee
		goto x
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if 25 < uint32((qk&223-65)&255) {
		a0 = ee
		goto x
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	if base.B2i32(iO != 124)&base.B2i32(iO != 58) != 0 {
		a0 = ee
		goto x
	}
	if iN == 2 {
		a0 = 1
		goto x
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2)))
	iP = ql - 35
	if 57 < uint32(iP&255) {
		a0 = 0
		goto x
	}
	a0 = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(iP)) % 64)))
x:
	if a0&1 == 0 {
		goto gx
	}
	m.StepsLeft = b - 1
	iS = Fn1836(m, bt, 27)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	if iS != 0 {
		h = iS
		goto c
	}
	m.StepsLeft = b - 1
	Fn1838(m, c)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	qx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(qx)
	g = cm
	goto b
gv:
	if ec != 63 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ed + 1
	qe = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn1829(m, q, qe)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	g = 20
	goto b
gx:
	qm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qm != 7 {
		goto O
	}
	qn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if qn != 1 {
		goto O
	}
	qo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(qo) < 3 {
		goto O
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+1)))
	if 25 < uint32((qp&223-65)&255) {
		goto O
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+2)))
	if qq == 58 {
		goto bx
	}
O:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cn == 0 {
		goto bx
	}
	qr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = qr - 1
	qs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	co = cn + qs
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(co) <= uint32(cn) {
		iR = co
		goto gz
	}
	cp = co - 1
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if qt != 47 {
		co = cp
		goto gy
	}
	qu = 0
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(qu)
	iR = cp
gz:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = iR - cn
bx:
	g = cm
	goto b
gA:
	if base.B2i32(cr == 35)|qy|(base.B2i32(cr&239 == 47)|l4) == 0 {
		goto gB
	}
gC:
	if cq != 0 {
		goto gD
	}
	if l4 == 0 {
		g = 17
		goto b
	}
	goto ay
aE:
	goto gA
cM:
	cr = 0
	goto aE
gE:
	m.StepsLeft = b - 1
	i4 = Fn1836(m, at, 26)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	if i4 != 0 {
		h = i4
		goto c
	}
	goto h
gB:
	qz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(cr == 92)&base.B2i32(qz != 1) == 0 {
		goto gE
	}
	goto gC
gF:
	iY = 1
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iZ != iY {
		goto gG
	}
	i2 = iY
	i3 = a1
gH:
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(i2)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(i3)
	goto l
gD:
	cs = iT
	a1 = 0
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(at) <= uint32(cs) {
		goto gF
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(qA)+uint32(_consts[124]))))
	iW = qB + a1*10
	if uint32(iW) < 65536 {
		cs = cs + 1
		a1 = iW
		goto gI
	}
	m.StepsLeft = b - 1
	iX = Fn1836(m, at, 25)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if iX != 0 {
		h = iX
		goto c
	}
	goto h
gG:
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(iZ<<4)+uint32(_consts[125]))))
	qD = base.B2i32(i0 != a1&65535)
	if i0 != a1&65535 {
		goto gJ
	}
	i1 = 0
gK:
	i2 = qD
	i3 = i1
	goto gH
gJ:
	i1 = a1
	goto gK
cD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab - 1
	g = 16
	goto b
P:
	qO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jc = Fn1845(m, ab, p, J, qO, G)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	if jc != 0 {
		h = jc
		goto c
	}
	if l4 == 0 {
		g = 17
		e3 = cu
		goto b
	}
	goto d
gL:
	if p != ab {
		goto P
	}
	if ct != 1 {
		goto X
	}
	if l4 == 0 {
		goto P
	}
	qL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if qL != 0 {
		goto d
	}
	qM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if qM != 0 {
		goto d
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if qN == 1 {
		goto d
	}
	goto P
Y:
	goto gL
aC:
	if uint32(f) < uint32(p+4) {
		av = G
		aw = p
		goto k
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if qI|32 != 110 {
		av = G
		aw = p
		goto k
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if qJ != 45 {
		av = G
		aw = p
		goto k
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	qK = base.B2i32(ef == 45)
	if ef == 45 {
		goto gM
	}
	i9 = G
gN:
	if ef == 45 {
		goto gO
	}
	ja = p
gP:
	av = i9
	aw = ja
	goto k
cH:
	av = G | 2
	aw = p
	goto k
cG:
	cv = G
	cw = p
	cx = 0
	goto Z
cI:
	if cu&1 != 0 {
		cv = G
		cw = p
		cx = i6
		goto Z
	}
	if p == ab {
		goto X
	}
	if l4 == 12 {
		goto ay
	}
	qF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	i8 = Fn1845(m, ab, p, J, qF, G)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	if i8 != 0 {
		h = i8
		goto c
	}
	qH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = qH + 1
	e2 = 13
	goto bO
cF:
	if ct == 1 {
		av = G
		aw = p
		goto k
	}
	if p != ab {
		goto P
	}
	goto X
cJ:
	i7 = G | 4
	goto cK
gM:
	i9 = G | 4
	goto gN
gO:
	ja = p + 3
	goto gP
gQ:
	if ax&1 != 0 {
		goto gR
	}
	jm = L
gS:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jm
	g = 11
	goto b
p:
	goto gQ
cC:
	switch cy - 58 {
	case 0:
		goto gT
	case 1, 2, 3, 4:
		ay = I
		az = P
		aA = ax
		aB = L
		goto j
	case 5:
		goto p
	case 6:
		goto gU
	default:
	}
	if cy == 35 {
		goto p
	}
	if cy != 47 {
		ay = I
		az = P
		aA = ax
		aB = L
		goto j
	}
	goto p
gT:
	if I != 0 {
		goto gV
	}
	jk = P + 1
gW:
	ay = jk
	az = P
	aA = ax
	aB = L
	goto j
gU:
	m.StepsLeft = b - 1
	jg = Fn1836(m, P, 23)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	if jg != 0 {
		h = jg
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == bu {
		goto gX
	}
	if base.B2i32(I != 0)&ax != 0 {
		cz = bu
		goto by
	}
	if I != 0 {
		goto gY
	}
	eg = bu
gZ:
	if uint32(L) < uint32(eg) {
		goto g0
	}
	eh = bu
g1:
	if I != 0 {
		cz = eh
		goto by
	}
	ji = 0
	ei = eh
g2:
	ay = ji
	az = ei
	aA = 1
	aB = ei
	goto j
gX:
	ay = I
	az = bu
	aA = 1
	aB = L
	goto j
g3:
	qV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jj = Fn1840(m, I, cz, cR, qV, 32)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	if jj != 0 {
		h = jj
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = ej
	az = ej
	aA = 1
	aB = ej
	goto j
by:
	if uint32(I) < uint32(cz) {
		goto g3
	}
	ji = I
	ei = cz
	goto g2
gY:
	eg = I - 1
	goto gZ
g0:
	qS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jh = Fn1840(m, L, eg, cS, qS, 32)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	if jh != 0 {
		h = jh
		goto c
	}
	qU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eh = qU
	goto g1
gV:
	jk = I
	goto gW
g4:
	m.StepsLeft = b - 1
	jn = Fn1836(m, P, 23)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if jn != 0 {
		h = jn
		goto c
	}
	goto h
gR:
	if base.B2i32(P == L)|base.B2i32(P-1 == L) != 0 {
		goto g4
	}
	jm = L + 1
	goto gS
W:
	m.StepsLeft = b - 1
	jr = Fn1836(m, bv, 20)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	if jr == 0 {
		g = 9
		goto b
	}
	h = jr
	goto c
V:
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	ju = Fn1850(m, eY, cS, q7)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	if ju != 0 {
		h = ju
		goto c
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jv = Fn1850(m, eW, cR, q9)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	if jv != 0 {
		h = jv
		goto c
	}
	rb = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jw = Fn1846(m, bH, J, rb)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	if jw != 0 {
		h = jw
		goto c
	}
	jx = 18
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if rd != 1 {
		g = jx
		goto b
	}
	re = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	rf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(rf)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(re)
	g = jx
	goto b
cA:
	if el != 47 {
		goto g5
	}
	jt = bw
g6:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jt + 1
	g = 9
	goto b
g5:
	if el != 92 {
		goto V
	}
	m.StepsLeft = b - 1
	js = Fn1836(m, bw, 22)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if js != 0 {
		h = js
		goto c
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jt = q6
	goto g6
U:
	rk = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jC = Fn1850(m, eY, cS, rk)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	if jC != 0 {
		h = jC
		goto c
	}
	rm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jD = Fn1850(m, eW, cR, rm)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	if jD != 0 {
		h = jD
		goto c
	}
	ro = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jE = Fn1846(m, bH, J, ro)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	if jE != 0 {
		h = jE
		goto c
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if rq == 1 {
		goto g7
	}
g8:
	m.StepsLeft = b - 1
	jF = Fn1851(m, l1, c)
	a = m.M
	b = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	if jF != 0 {
		h = jF
		goto c
	}
	ru = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jG = Fn1850(m, cT, q, ru)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	if jG != 0 {
		h = jG
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == cB {
		goto d
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if jH != 35 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cB + 1
	ry = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn1829(m, a7, ry)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	g = 21
	goto b
cz:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cA + 1
	g = 7
	goto b
g7:
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	rs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(rs)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(rr)
	goto g8
ha:
	rA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn1829(m, q, rA)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	rC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if rC != 7 {
		goto Q
	}
	rD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if rD != 1 {
		goto Q
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(rE) < 3 {
		goto Q
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+1)))
	if 25 < uint32((rF&223-65)&255) {
		goto Q
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+2)))
	if rG == 58 {
		goto bz
	}
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cC == 0 {
		goto bz
	}
	rH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = rH - 1
	rI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cD = cC + rI
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cD) <= uint32(cC) {
		jJ = cD
		goto hc
	}
	cE = cD - 1
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if rJ != 47 {
		cD = cE
		goto hb
	}
	rK = 0
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(rK)
	jJ = cE
hc:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jJ - cC
bz:
	g = 18
	goto b
g9:
	if jH != 63 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cB + 1
	rw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn1829(m, q, rw)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	g = 20
	goto b
T:
	m.StepsLeft = b - 1
	jL = Fn1836(m, bx, 20)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	if jL == 0 {
		g = 6
		goto b
	}
	h = jL
	goto c
at:
	m.StepsLeft = b - 1
	jR = Fn1836(m, en, 21)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	if jR != 0 {
		h = jR
		goto c
	}
	goto h
cv:
	rP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	en = rP
	goto at
cw:
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(by) {
		en = by
		goto at
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if rR != 35 {
		en = by
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = by + 1
	rS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jM = Fn1853(m, l1, c, rS)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	if jM != 0 {
		h = jM
		goto c
	}
	m.StepsLeft = b - 1
	jN = Fn1851(m, l1, c)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if jN != 0 {
		h = jN
		goto c
	}
	rV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jO = Fn1850(m, cT, q, rV)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	if jO != 0 {
		h = jO
		goto c
	}
	jP = 21
	rX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if rX == 0 {
		g = jP
		goto b
	}
	rY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn1829(m, a7, rY)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	g = jP
	goto b
cx:
	jQ = 14
	goto cy
}
func Fn1966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, uf, c, ug, aX, et, iP, uh, aY, iQ, iR, iS, ui, iT, cl, eu int32
	var ev, iU, uj, ew, uk, iV, iW, iX, ul, ex, iY, um, un, cm, uo, cn int32
	var up, iZ, co, uq, ey, ak, i0, i1, i2, i3, ez, i4, i5, i6, eA, i7 int32
	var i8, ur, aZ, i9, d, us, eB, ja, jb, jc, eC, eD, eE, eF, ut, uu int32
	var jd, je, eG, jf, uv, jg, jh, ji, jj, eH, eI, eJ, eK, uw, ux, jk int32
	var jl, eL, uy, jm, jn, uz, uA, jo, uB, uC, uD, cp, uE, al, uF, uG int32
	var uH, uI, jp, uJ, uK, uL, jq, uM, jr, uN, eM, js, jt, uO, uP, ju int32
	var uQ, uR, uS, eN, uT, uU, a0, jv, uV, uW, jw, uX, cq, uY, E, uZ int32
	var jx, jy, u0, u1, jz, u2, u3, u4, cr, u5, K, u6, u7, eO, u8, jA int32
	var u9, va, jB, jC, vb, x, a1, a2, jD, jE, vc, jF, jG, jH, vd, jI int32
	var ve, vf, jJ, vg, jK, vh, eP, eQ, eR, eS, F, cs, ct, cu, vi, jL int32
	var jM, vj, vk, jN, vl, vm, vn, a3, jO, jP, jQ, jR, jS, vo, vp, vq int32
	var jT, vr, jU, L, eT, jV, k, a4, vs, jW, jX, N, vt, vu, vv, jY int32
	var vw, cv, vx, vy, jZ, vz, j0, vA, j1, vB, vC, vD, j2, j3, j4, vE int32
	var vF, j5, vG, vH, vI, j6, cw, vJ, vK, j7, j8, vL, j9, ka, vM, vN int32
	var kb, eU, kc, eV, vO, eW, vP, kd, vQ, cx, ke, kf, kg, a5, a6, vR int32
	var cy, vS, cz, vT, cA, vU, eX, am, kh, ki, kj, kk, eY, kl, km, kn int32
	var eZ, ko, kp, vV, a7, cB, cC, vW, vX, kq, vY, kr, ks, kt, cD, vZ int32
	var v0, v1, ku, v2, e0, v3, kv, cE, e1, kw, kx, v4, cF, ky, a8, v5 int32
	var v6, kz, v7, kA, kB, kC, kD, e2, v8, v9, kE, wa, e3, kF, kG, wb int32
	var kH, kI, wc, wd, kJ, we, wf, wg, a9, wh, e4, wi, wj, wk, cG, e5 int32
	var wl, wm, wn, wo, kK, wp, wq, wr, e6, kL, e7, ws, e8, wt, kM, wu int32
	var e9, kN, kO, wv, kP, ww, wx, kQ, wy, kR, wz, wA, wB, kS, kT, W int32
	var ba, wC, wD, kU, wE, wF, wG, kV, kW, wH, wI, wJ, wK, wL, wM, wN int32
	var an, kX, wO, bb, kY, cH, wP, kZ, k0, k1, k2, fa, k3, k4, k5, fb int32
	var k6, k7, wQ, cI, k8, y, q, bc, k9, wR, wS, wT, wU, wV, wW, wX int32
	var wY, O, la, ao, wZ, lb, fc, w0, lc, fd, w1, ld, fe, w2, le, ff int32
	var w3, lf, fg, w4, lg, lh, w5, fh, li, w6, lj, lk, cJ, w7, fi, w8 int32
	var w9, ap, bd, xa, xb, xc, xd, xe, aq, xf, ll, xg, xh, xi, xj, fj int32
	var lm, xk, xl, xm, ln, lo, lp, lq, fk, lr, ls, lt, fl, lu, lv, xn int32
	var lw, lx, xo, f, ly, lz, lA, lB, xp, xq, r, lC, xr, xs, be, xt int32
	var lD, lE, xu, xv, lF, xw, xx, xy, bf, xz, xA, xB, xC, z, lG, lH int32
	var xD, xE, lI, xF, xG, xH, cK, xI, cL, ar, fm, fn, lJ, lK, lL, fo int32
	var lM, lN, xJ, fp, lO, fq, xK, fr, xL, lP, xM, fs, lQ, lR, lS, lT int32
	var cM, xN, xO, xP, lU, xQ, X, ft, lV, fu, xR, fv, xS, lW, xT, lX int32
	var lY, lZ, fw, Y, cN, xU, cO, xV, cP, xW, l8, cQ, xX, fx, as, l9 int32
	var ma, mb, mc, fy, md, me, mf, fz, mg, mh, xY, bg, cR, cS, xZ, x0 int32
	var mi, x1, mj, mk, Z, x2, bh, x3, cT, x4, cU, x5, cV, x6, fA, at int32
	var ml, mm, mn, mo, fB, mp, mq, mr, fC, ms, mt, x7, bi, cW, cX, x8 int32
	var x9, mu, ya, mv, mw, cY, yb, yc, yd, mx, ye, cZ, fD, yf, au, yg int32
	var yh, yi, my, yj, mz, bj, bk, yk, c0, yl, c1, ym, c2, yn, fE, av int32
	var mA, mB, mC, mD, fF, mE, mF, mG, fG, mH, mI, yo, bl, c3, c4, yp int32
	var yq, mJ, yr, mK, mL, c5, mM, mN, mO, mP, ys, yt, mQ, yu, yv, yw int32
	var bm, bn, mR, fH, yx, fI, yy, mS, yz, mT, mU, mV, mW, yA, yB, yC int32
	var yD, yE, yF, fJ, mX, fK, yG, fL, yH, mY, yI, mZ, m0, m1, yJ, yK int32
	var fM, m2, fN, yL, fO, yM, m3, yN, fP, m4, m5, fQ, m6, yO, m7, m8 int32
	var yP, yQ, m9, yR, yS, yT, bo, na, yU, fR, yV, yW, yX, c6, fS, P int32
	var yY, nb, c7, nc, fT, yZ, fU, y0, nd, y1, c8, ne, nf, ng, nh, fV int32
	var y2, y3, ni, y4, nj, nk, y5, nl, nm, fW, y6, nn, c9, y7, bp, y8 int32
	var y9, no, za, np, zb, zc, zd, j, nq, nr, fX, A, ze, zf, aw, bq int32
	var zg, ns, zh, nt, zi, ax, br, zj, nu, zk, fY, s, e, bs, zl, zm int32
	var Q, zn, fZ, da, db, f0, zo, nv, R, zp, f1, dc, dd, f2, zq, nw int32
	var nx, ay, ny, zr, zs, f3, nz, az, nA, zt, zu, nB, f4, nC, aA, nD int32
	var zv, zw, nE, f5, nF, aB, nG, zx, zy, nH, f6, nI, aC, nJ, zz, zA int32
	var nK, f7, nL, aD, nM, zB, zC, nN, f8, nO, aE, nP, zD, zE, nQ, S int32
	var aF, zF, nR, bt, de, nS, nT, df, f9, ga, nU, B, gb, nV, nW, nX int32
	var nY, zG, zH, dg, zI, dh, zJ, nZ, di, zK, gc, aG, n0, n1, n2, n3 int32
	var gd, n4, n5, n6, ge, n7, n8, zL, bu, n9, oa, gf, gg, ob, zM, zN int32
	var zO, t, C, G, zP, zQ, oc, zR, od, aa, ab, zS, oe, of, zT, zU int32
	var og, dj, gh, oh, gi, zV, gj, zW, oi, zX, gk, oj, ok, ol, om, bv int32
	var zY, zZ, z0, on, z1, oo, gl, op, z2, z3, oq, dk, gm, or, gn, z4 int32
	var gp, z5, os, z6, gq, ot, ou, ov, ow, ox, oy, gr, u, H, z7, z8 int32
	var z9, bw, Aa, Ab, ac, Ac, oz, oA, oB, oC, Ad, Ae, Af, gs, gt, bx int32
	var Ag, by, Ah, gu, oD, gv, oE, gw, Ai, oF, Aj, Ak, dl, oG, dm, oH int32
	var gx, gy, bz, Al, oI, Am, oJ, oK, oL, oM, gz, An, Ao, oN, Ap, oO int32
	var oP, Aq, Ar, As, bA, At, Au, oQ, Av, p, n, Aw, gA, oR, gB, Ax int32
	var gC, Ay, oS, Az, oT, dn, oU, oV, AA, AB, oW, I, AC, do, AD, dp int32
	var AE, oX, dq, AF, gD, aH, oY, oZ, o0, o1, gE, o2, o3, o4, gF, o5 int32
	var o6, AG, bB, dr, bC, AH, AI, o7, AJ, o8, o9, pa, gG, AK, AL, pb int32
	var AM, pc, pd, AN, AO, gH, pe, gI, AP, gJ, AQ, pf, AR, ds, pg, ph int32
	var pi, AS, AT, pj, bD, bE, AU, dt, AV, du, AW, dv, AX, gK, aI, pk int32
	var pl, pm, pn, gL, po, pp, pq, gM, pr, ps, AY, bF, dw, dx, AZ, A0 int32
	var pt, A1, pu, pv, bG, dy, dz, A2, A3, A4, pw, A5, gN, A6, px, dA int32
	var gO, py, pz, A7, dB, pA, gP, A8, A9, pB, Ba, pC, pD, pE, pF, bH int32
	var pG, gQ, Bb, Bc, pH, Bd, pI, pJ, Be, Bf, gR, pK, gS, Bg, gT, Bh int32
	var pL, Bi, gU, pM, pN, gV, Bj, pO, pP, Bk, Bl, pQ, Bm, Bn, Bo, dC int32
	var Bp, Bq, Br, v, Bs, dD, Bt, dE, Bu, pR, dF, Bv, gW, aJ, pS, pT int32
	var pU, pV, gX, pW, pX, pY, gY, pZ, p0, Bw, bI, gZ, p1, dG, Bx, aK int32
	var By, Bz, g0, p2, g1, BA, g2, BB, p3, BC, p4, p5, p6, BD, p7, BE int32
	var BF, p8, g3, p9, qa, BG, BH, qb, BI, BJ, BK, bJ, BL, BM, BN, g4 int32
	var qc, g5, BO, g6, BP, qd, BQ, qe, qf, bK, qg, qh, BR, BS, dH, g7 int32
	var qi, qj, BT, dI, qk, bL, BU, BV, ql, BW, qm, qn, qo, qp, g8, BX int32
	var BY, qq, BZ, qr, qs, B0, qt, B1, dJ, qu, B2, dK, B3, dL, B4, qv int32
	var dM, B5, g9, aL, qw, qx, qy, qz, ha, qA, qB, qC, hb, qD, qE, B6 int32
	var bM, bN, qF, hc, B7, hd, B8, qG, B9, dN, qH, qI, qJ, he, Ca, Cb int32
	var qK, Cc, qL, qM, Cd, Ce, Cf, hf, qN, qO, qP, Cg, Ch, qQ, Ci, Cj int32
	var Ck, aM, Cl, Cm, Cn, qR, dO, qS, hg, Co, hh, Cp, qT, Cq, qU, qV int32
	var bO, qW, qX, Cr, Cs, dP, hi, qY, qZ, Ct, dQ, q0, bP, Cu, Cv, q1 int32
	var Cw, q2, q3, q4, q5, hj, Cx, Cy, q6, Cz, q7, q8, CA, q9, bQ, ra int32
	var hk, CB, hl, CC, rb, CD, rc, rd, hm, re, CE, CF, dR, rf, hn, CG int32
	var ho, CH, rg, CI, rh, dS, ri, CJ, rj, rk, hp, dT, CK, CL, rl, CM int32
	var rm, rn, ro, hq, rp, hr, CN, hs, CO, rq, CP, rr, rs, rt, CQ, dU int32
	var ru, CR, CS, CT, CU, CV, D, CW, CX, rv, CY, CZ, ht, C0, hu, dV int32
	var hv, rw, rx, ry, C1, rz, rA, rB, rC, rD, hw, rE, rF, rG, rH, C2 int32
	var rI, hx, rJ, dW, rK, rL, C3, C4, rM, C5, C6, C7, hy, C8, C9, hz int32
	var hA, Da, Db, rN, Dc, Dd, rO, rP, rQ, hB, bR, hC, bS, hD, rR, De int32
	var Df, hE, rS, rT, rU, hF, hG, Dg, Dh, Di, Dj, hH, hI, dX, hJ, rV int32
	var rW, rX, Dk, rY, rZ, r0, r1, r2, hK, r3, r4, r5, r6, Dl, r7, hL int32
	var r8, bT, r9, dY, Dm, sa, hM, Dn, Do, sb, Dp, Dq, sc, Dr, hN, bU int32
	var hO, dZ, sd, Ds, hP, Dt, se, hQ, Du, Dv, Dw, Dx, T, bV, Dy, sf int32
	var Dz, DA, DB, DC, sg, bW, ad, DD, DE, DF, sh, l, DG, hR, DH, DI int32
	var DJ, DK, si, sj, DL, DM, DN, DO, DP, DQ, DR, U, d0, sk, DS, DT int32
	var DU, DV, sl, DW, ae, d1, bX, sm, d2, DX, bY, bZ, DY, sn, DZ, D0 int32
	var so, sp, D1, d3, D2, D3, D4, sq, D5, h, sr, D6, d4, D7, d5, D8 int32
	var ss, d6, D9, hS, aN, st, su, sv, sw, hT, sx, sy, sz, hU, sA, sB int32
	var Ea, b0, sC, sD, sE, hV, b1, hW, b2, hX, sF, Eb, Ec, hY, sG, sH int32
	var sI, hZ, h0, Ed, Ee, Ef, sJ, sK, h1, b3, h2, b4, h3, sL, Eg, Eh int32
	var h4, sM, sN, sO, h5, h6, Ei, Ej, Ek, sP, sQ, h7, b5, h8, b6, h9 int32
	var sR, El, Em, ia, sS, sT, sU, ib, ic, En, Eo, Ep, sV, sW, id, b7 int32
	var ie, b8, ig, sX, Eq, Er, ih, sY, sZ, s0, ii, ij, Es, Et, Eu, Ev int32
	var Ew, af, d7, Ex, s1, Ey, Ez, EA, s2, EB, b9, EC, ED, EE, ik, s3 int32
	var ca, EF, EG, EH, EI, EJ, EK, EL, EM, il, EN, EO, EP, s4, EQ, ER int32
	var ES, ET, EU, s5, EV, aO, aP, aQ, EW, EX, EY, s6, EZ, E0, E1, E2 int32
	var E3, s7, J, E4, d8, E5, d9, E6, s8, ea, E7, im, aR, s9, ta, tb int32
	var tc, in, td, te, tf, io, tg, th, E8, cb, ti, w, E9, cc, Fa, tj int32
	var tk, ip, cd, iq, ce, ir, tl, Fb, Fc, is, tm, tn, to, it, iu, Fd int32
	var Fe, Ff, tp, tq, iv, cf, iw, cg, ix, tr, Fg, Fh, iy, ts, tt, tu int32
	var iz, iA, Fi, Fj, Fk, iB, tv, Fl, Fm, Fn, tw, tx, Fo, eb, ty, Fp int32
	var Fq, iC, tz, Fr, Fs, Ft, tA, tB, Fu, ec, tC, Fv, Fw, iD, tD, Fx int32
	var Fy, Fz, tE, tF, FA, ed, tG, FB, FC, FD, tH, tI, FE, FF, ch, FG int32
	var FH, ag, g, ah, aS, aT, ci, FI, FJ, tJ, FK, FL, tK, FM, FN, iE int32
	var FO, tL, FP, tM, tN, FQ, tO, tP, FR, FS, ee, FT, FU, FV, FW, cj int32
	var iF, tQ, tR, tS, iG, ef, tT, tU, iH, eg, tV, tW, tX, iI, eh, tY int32
	var V, ai, ck, aj, FX, ei, iJ, ej, iK, tZ, iL, t0, t1, iM, ek, el int32
	var em, aU, aV, aW, en, t2, eo, t3, iN, t4, t5, t6, ep, eq, FY, FZ int32
	var t7, F0, t8, t9, er, F1, F2, iO, ua, F3, F4, F5, o int32
	var F6, ub, uc, F7, ud, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh int64
	var Gi, Gj, es, Gk, Gl, ue float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vu, wq, wA, wM, zU, z3, CR, DB, DI, DN, DP, DS, D3, EH, EJ, EL
	_, _, _, _, _ = EQ, ET, EZ, FU, FZ
	i = 0
	uf = m.G0
	c = uf - 1488
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1308)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+1312)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+1280)) = 0
	if l5 <= i {
		goto bN
	}
	aX = 0
	if l4 == aX {
		aY = aX
		goto T
	}
	m.StepsLeft = b - 1
	et = Fn2419(m, l4, 8446967, 8415514)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		aY = aX
		goto T
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(et)+8)))
	if iP == 1 {
		aY = aX
		goto T
	}
	if iP != 6 {
		cl = aX
		goto bO
	}
	uh = *(*int32)(unsafe.Add(a, uint32(et)))
	aY = uh
T:
	if aY == 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	iR = Fn4428(m, 11247028, aY)
	a = m.M
	b = m.StepsLeft
	if iR == 0 {
		goto aq
	}
	iS = iR
bQ:
	ui = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = ui
bR:
	cl = iT
bO:
	if cl == 0 {
		goto bS
	}
	if l1&3 == 0 {
		ak = l1
		goto l
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if un == 0 {
		goto bT
	}
	cm = l1 + 1
	if cm&3 == 0 {
		ak = cm
		goto l
	}
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if uo == 0 {
		aZ = cm
		goto m
	}
	cn = l1 + 2
	if cn&3 == 0 {
		ak = cn
		goto l
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if up == 0 {
		aZ = cn
		goto m
	}
	iZ = 3
	co = l1 + iZ
	if co&iZ == 0 {
		ak = co
		goto l
	}
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if uq == 0 {
		aZ = co
		goto m
	}
	ey = l1 + 4
	if ey&3 != 0 {
		aZ = ey
		goto m
	}
	ak = ey
l:
	i0 = ak - 5
	i1 = ak - 4
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = 4
	i3 = i0 + i2
	ez = i1 + i2
	i4 = *(*int32)(unsafe.Add(a, uint32(ez)))
	i5 = -2139062144
	if (16843008-i4|i4)&i5 == i5 {
		i0 = i3
		i1 = ez
		goto bU
	}
	i6 = i3
	eA = ez
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = 1
	i8 = i6 + i7
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if ur != 0 {
		i6 = i8
		eA = eA + i7
		goto bV
	}
	aZ = i8
m:
	i9 = aZ - l1
bW:
	m.StepsLeft = b - 1
	d = Fn1901(m, cl, l1, i9)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	if d == 0 {
		o = i
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	ja = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	if ja == 4 {
		goto bX
	}
	jg = eB
	jh = ja
bY:
	if jh == 5 {
		goto bZ
	}
b0:
	if l4 == 0 {
		goto U
	}
	uy = *(*int32)(unsafe.Add(a, uint32(l0)))
	jm = *(*int32)(unsafe.Add(a, uint32(uy)+20))
	jn = 8389101
	uz = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	uA = Fn6144(m, jm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jo = Fn4426(m, uz, jm, uA)
	a = m.M
	b = m.StepsLeft
	if jo == 0 {
		goto b1
	}
	uB = *(*int32)(unsafe.Add(a, uint32(jo)))
	m.StepsLeft = b - 1
	uC = Fn6144(m, jn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uD = Fn4426(m, uB, jn, uC)
	a = m.M
	b = m.StepsLeft
	cp = uD
b2:
	if cp == 0 {
		goto U
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+8)))
	if uE != 6 {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(cp)))
	uF = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if uF != 0 {
		goto b3
	}
U:
	m.StepsLeft = b - 1
	Fn1902(m, d)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uH = Fn2415(m, l1, l2, 8, 0, l4)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	o = uH
b:
	m.G0 = c + 1488
	m.StepsLeft = b
	return o
bN:
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8471163, 0)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug == 0 {
		o = i
		goto b
	}
a:
	m.StepsLeft = b
	return 0
b4:
	if lz == 0 {
		goto ar
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l7)))
	FO = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = tL
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = FO
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = iE
	if tL&65280 == 0 {
		goto ar
	}
	FP = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = FP + 1
ar:
	if k == 0 {
		goto V
	}
	tM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if tM == 0 {
		goto V
	}
	tN = 0
	*(*int32)(unsafe.Add(a, uint32(tM)+16)) = tN
	FQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	tO = *(*int32)(unsafe.Add(a, uint32(c)+1452))
	*(*int32)(unsafe.Add(a, uint32(FQ)+20)) = tO
	tP = *(*int32)(unsafe.Add(a, uint32(l4)))
	FR = *(*int32)(unsafe.Add(a, uint32(tP)+12))
	*(*int32)(unsafe.Add(a, uint32(tP)+12)) = FR | 1
	FS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if FS == tN {
		goto V
	}
	ee = 0
	m.StepsLeft = b - 1
	Fn2384(m, l4, 7, ee, ee, ee, ee, tO)
	a = m.M
	b = m.StepsLeft
	FT = m.ExcPending
	if FT != 0 {
		goto a
	}
V:
	if l3&32 != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = 0
	FW = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = FW | aS
	cj = g + 58
	iF = 15
	if (cj^l2)&3 != 0 {
		goto b7
	}
	tQ = 0
	if base.B2i32(l2&3 == tQ)|0 == tQ {
		goto b8
	}
	V = l2
	ai = iF
	ck = 1
	aj = cj
n:
	if ck == 0 {
		ep = V
		eq = aj
		goto W
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(FX == 0)|base.B2i32(uint32(ai) < 4) != 0 {
		ek = V
		el = ai
		em = aj
		goto as
	}
	ei = V
	iJ = ai
	ej = aj
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ei)))
	tZ = -2139062144
	if (16843008-iK|iK)&tZ != tZ {
		aU = ei
		aV = iJ
		aW = ej
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = iK
	iL = 4
	t0 = ej + iL
	t1 = ei + iL
	iM = iJ - iL
	if 3 < uint32(iM) {
		ei = t1
		iJ = iM
		ej = t0
		goto b9
	}
	ek = t1
	el = iM
	em = t0
as:
	if el == 0 {
		ep = ek
		eq = em
		goto W
	}
	aU = ek
	aV = el
	aW = em
g:
	en = aU
	t2 = aV
	eo = aW
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	*(*uint8)(unsafe.Add(a, uint32(eo))) = uint8(t3)
	if t3 == 0 {
		ep = en
		eq = eo
		goto W
	}
	iN = 1
	t4 = eo + iN
	t5 = en + iN
	t6 = t2 - iN
	if t6 != 0 {
		en = t5
		t2 = t6
		eo = t4
		goto ca
	}
	ep = t5
	eq = t4
W:
	FY = 0
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(FY)
	m.StepsLeft = b - 1
	FZ = Fn6144(m, ep)
	a = m.M
	b = m.StepsLeft
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	if t7 != 0 {
		goto cb
	}
at:
	t8 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	t9 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if base.B2i32(k == 0)|base.B2i32(t8 <= t9) != 0 {
		o = g
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(l4)))
	if er == 0 {
		o = g
		goto b
	}
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(er)+12)))
	if F1&1 == 0 {
		o = g
		goto b
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(er)+16))
	*(*int32)(unsafe.Add(a, uint32(er)+16)) = F2 + (t8 - t9)
	iO = 0
	ua = *(*int32)(unsafe.Add(a, uint32(l4)))
	F3 = *(*int32)(unsafe.Add(a, uint32(ua)+16))
	F4 = *(*int32)(unsafe.Add(a, uint32(ua)+20))
	m.StepsLeft = b - 1
	Fn2384(m, l4, 7, iO, iO, iO, F3, F4)
	a = m.M
	b = m.StepsLeft
	F5 = m.ExcPending
	if F5 != 0 {
		goto a
	}
	o = g
	goto b
au:
	o = 0
	goto b
aq:
	iT = 0
	goto bR
bP:
	m.StepsLeft = b - 1
	iQ = Fn4426(m, 11247028, 8463123, 9)
	a = m.M
	b = m.StepsLeft
	if iQ != 0 {
		iS = iQ
		goto bQ
	}
	goto aq
bS:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[126]))
	if ev == eu {
		ex = eu
		goto av
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	if uj == 1 {
		iX = iU
		goto aw
	}
	m.StepsLeft = b - 1
	ew = Fn4095(m, ev)
	a = m.M
	b = m.StepsLeft
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	switch uk - 1 {
	case 0:
		iX = ew
		goto aw
	case 1:
		goto cc
	default:
		ex = eu
	}
av:
	iY = ex
cd:
	*(*int32)(unsafe.Add(a, uint32(c))) = iY
	m.StepsLeft = b - 1
	Fn4555(m, 8451344, c)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	goto au
aw:
	ul = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	ex = ul + 16
	goto av
cc:
	iV = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	if iV != 0 {
		goto ce
	}
	iW = 8456567
cf:
	iY = iW
	goto cd
ce:
	iW = iV + 16
	goto cf
bT:
	i9 = 0
	goto bW
o:
	j2 = 0
	if a4&(eT&base.B2i32(N != j2)) == j2 {
		f = N
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1448)) = 0
	if k != 0 {
		goto cg
	}
ch:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+1472)) = cw
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+4)))
	if vJ&64 != 0 {
		goto ci
	}
	vK = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = vK + 1
	j7 = 262
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+1480)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(N)+92))
	if j8 != 0 {
		goto ck
	}
	j9 = 0
cl:
	ka = c + 1472
	m.StepsLeft = b - 1
	Fn2420(m, j9, 8463083, 8486734, ka)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, ka)
	a = m.M
	b = m.StepsLeft
	vN = m.ExcPending
	if vN != 0 {
		goto a
	}
	kb = 1
cm:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	if eU == 0 {
		goto cn
	}
	kc = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	eV = kc + 8
	vO = *(*int32)(unsafe.Add(a, uint32(c)+1452))
	if uint32(eV) < uint32(vO) {
		cx = eV
		ke = eU
		kf = kc
		goto co
	}
	eW = eV
cp:
	m.StepsLeft = b - 1
	Fn4634(m, c+1448, eW)
	a = m.M
	b = m.StepsLeft
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	vQ = *(*int32)(unsafe.Add(a, uint32(kd)+12))
	cx = eW
	ke = kd
	kf = vQ
co:
	*(*int64)(unsafe.Add(a, uint32(ke+kf)+16)) = 2329560872202948419
	kg = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	*(*int32)(unsafe.Add(a, uint32(kg)+12)) = cx
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = a5 + 16
	if a6&3 == 0 {
		am = a6
		goto p
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if vR == 0 {
		goto cq
	}
	cy = a5 + 17
	if cy&3 == 0 {
		am = cy
		goto p
	}
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if vS == 0 {
		a7 = cy
		goto q
	}
	cz = a5 + 18
	if cz&3 == 0 {
		am = cz
		goto p
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if vT == 0 {
		a7 = cz
		goto q
	}
	cA = a5 + 19
	if cA&3 == 0 {
		am = cA
		goto p
	}
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if vU == 0 {
		a7 = cA
		goto q
	}
	eX = a5 + 20
	if eX&3 != 0 {
		a7 = eX
		goto q
	}
	am = eX
p:
	kh = am - 5
	ki = am - 4
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = 4
	kk = kh + kj
	eY = ki + kj
	kl = *(*int32)(unsafe.Add(a, uint32(eY)))
	km = -2139062144
	if (16843008-kl|kl)&km == km {
		kh = kk
		ki = eY
		goto cr
	}
	kn = kk
	eZ = eY
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = 1
	kp = kn + ko
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if vV != 0 {
		kn = kp
		eZ = eZ + ko
		goto cs
	}
	a7 = kp
q:
	cB = a7 - a6
ct:
	cC = cB + cx
	vW = *(*int32)(unsafe.Add(a, uint32(c)+1452))
	if uint32(vW) <= uint32(cC) {
		goto cu
	}
	kr = cx
	ks = kg
cv:
	if cB != 0 {
		goto cw
	}
cx:
	kt = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	*(*int32)(unsafe.Add(a, uint32(kt)+12)) = cC
	cD = cC + 1
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+1452))
	if uint32(vZ) <= uint32(cD) {
		goto cy
	}
	ku = kt
cz:
	v2 = 58
	*(*uint8)(unsafe.Add(a, uint32(ku+cD+15))) = uint8(v2)
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = cD
	v3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+287)) = uint8(kv)
	cE = v3
	e1 = kv
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = 10
	kx = base.I32_div_u_s(cE, kw)
	v4 = cE - kx*kw | 48
	*(*uint8)(unsafe.Add(a, uint32(c+e1+286))) = uint8(v4)
	cF = e1 - 1
	if 9 < uint32(cE) {
		cE = kx
		e1 = cF
		goto cA
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	a8 = ky - cF
	v5 = *(*int32)(unsafe.Add(a, uint32(c)+1452))
	if uint32(v5) <= uint32(a8) {
		goto cB
	}
	kA = ky
	kB = e0
cC:
	kC = 0 - cF
	if kC != 0 {
		goto cD
	}
cE:
	kD = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	*(*int32)(unsafe.Add(a, uint32(kD)+12)) = a8
	e2 = a8 + 11
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+1452))
	if uint32(v8) <= uint32(e2) {
		goto cF
	}
	e3 = kD
	kF = a8
cG:
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = e2
	kG = e3 + kF
	wb = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(kG)+23)) = wb
	F7 = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(kG)+16)) = F7
	if k == 0 {
		goto e
	}
	kH = 8446967
	kI = 8444153
	wc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	wd = Fn6144(m, kH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kJ = Fn4426(m, wc, kH, wd)
	a = m.M
	b = m.StepsLeft
	if kJ == 0 {
		goto cH
	}
	we = *(*int32)(unsafe.Add(a, uint32(kJ)))
	m.StepsLeft = b - 1
	wf = Fn6144(m, kI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wg = Fn4426(m, we, kI, wf)
	a = m.M
	b = m.StepsLeft
	a9 = wg
cI:
	if a9 == 0 {
		goto e
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	switch wh - 6 {
	case 0:
		goto cJ
	case 1:
		goto cK
	default:
	}
e:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	if e6 == 0 {
		goto cL
	}
	kL = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = kL + 2
	ws = *(*int32)(unsafe.Add(a, uint32(c)+1452))
	if uint32(e7) < uint32(ws) {
		e9 = e7
		kN = e6
		kO = kL
		goto cM
	}
	e8 = e7
cN:
	m.StepsLeft = b - 1
	Fn4634(m, c+1448, e8)
	a = m.M
	b = m.StepsLeft
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	wu = *(*int32)(unsafe.Add(a, uint32(kM)+12))
	e9 = e8
	kN = kM
	kO = wu
cM:
	wv = 2573
	*(*uint16)(unsafe.Add(a, uint32(kN+kO)+16)) = uint16(wv)
	kP = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	*(*int32)(unsafe.Add(a, uint32(kP)+12)) = e9
	m.StepsLeft = b - 1
	ww = Fn2389(m, N, kP+16, e9)
	a = m.M
	b = m.StepsLeft
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	wy = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	if ww == wy {
		goto cO
	}
	kR = 0
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8389062, kR)
	a = m.M
	b = m.StepsLeft
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	wA = Fn2379(m, N, 3)
	a = m.M
	b = m.StepsLeft
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	if kS != 0 {
		W = kR
		ba = kS
		goto ax
	}
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1452)) = kT
	an = kT
Y:
	if kb == 0 {
		f = an
		goto X
	}
	kX = *(*int32)(unsafe.Add(a, uint32(an)+92))
	if kX != 0 {
		goto cP
	}
	bb = 0
cQ:
	kY = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	cH = 8463083
	wP = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if wP == 0 {
		goto cR
	}
	kZ = 8463079
	k0 = 8463080
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = 4
	k2 = kZ + k1
	fa = k0 + k1
	k3 = *(*int32)(unsafe.Add(a, uint32(fa)))
	k4 = -2139062144
	if (16843008-k3|k3)&k4 == k4 {
		kZ = k2
		k0 = fa
		goto cS
	}
	k5 = k2
	fb = fa
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = 1
	k7 = k5 + k6
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if wQ != 0 {
		k5 = k7
		fb = fb + k6
		goto cT
	}
	cI = k7 - cH
cU:
	k8 = 0
	y = 5381
	q = k8
	bc = k8
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = cI + bc
	if 8 <= uint32(k9) {
		goto cW
	}
	ao = cH - bc
	switch k9 - 1 {
	case 0:
		goto cX
	case 1:
		lf = y
		fg = ao
		goto ay
	case 2:
		goto cY
	case 3:
		ld = y
		fe = ao
		goto az
	case 4:
		goto cZ
	case 5:
		lb = y
		fc = ao
		goto aA
	case 6:
		goto c0
	default:
		fh = y
	}
c1:
	li = *(*int32)(unsafe.Add(a, uint32(kY)+16))
	w6 = *(*int32)(unsafe.Add(a, uint32(kY)+12))
	lj = li + (w6|fh)<<2
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if lk == -1 {
		goto c3
	}
	cJ = lk + li
	w7 = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	if w7 != fh|-2147483648 {
		goto Z
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if fi == 0 {
		goto Z
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	if w8 != cI {
		goto Z
	}
	m.StepsLeft = b - 1
	w9 = Fn6131(m, fi+16, cH, cI)
	a = m.M
	b = m.StepsLeft
	if w9 == 0 {
		ap = cJ
		goto aB
	}
Z:
	lj = cJ + 12
	goto c2
c4:
	m.StepsLeft = b - 1
	Fn4610(m, L)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	goto o
h:
	m.StepsLeft = b - 1
	Fn1902(m, d)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	o = i
	goto b
c5:
	m.StepsLeft = b - 1
	Fn4610(m, F)
	a = m.M
	b = m.StepsLeft
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	goto h
aC:
	*(*int64)(unsafe.Add(a, uint32(c)+1296)) = uc
	vs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jW = 0
	jX = c + 1288
	m.StepsLeft = b - 1
	N = Fn528(m, L+16, vs, l3, 2, jW, jX, l4, c+1308, jW)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	if N != 0 {
		goto c6
	}
c7:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+1308))
	if jY != 0 {
		goto c8
	}
c9:
	j0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if j0&64 != 0 {
		goto o
	}
	vA = *(*int32)(unsafe.Add(a, uint32(L)))
	j1 = vA - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = j1
	if j1 != 0 {
		goto o
	}
	if j0&128 == 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	Fn6156(m, L)
	a = m.M
	b = m.StepsLeft
	goto o
da:
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if vo == 5 {
		goto db
	}
	m.StepsLeft = b - 1
	Gj = Fn4360(m, a3)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	es = Gj
dc:
	if base.F64_gt(es, float64(1.844674407370955e+13)) != 0 {
		goto dd
	}
	ub = base.I64_trunc_sat_f64_s(es)
	*(*int64)(unsafe.Add(a, uint32(c)+1288)) = ub
	L = F
	eT = cs
	jV = ct
	k = 1
	a4 = cu
	uc = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(es, base.F64_convert_i64_s(ub)), float64(1e+06))))
	goto aC
aD:
	F6 = int64(*(*int32)(unsafe.Add(a, _consts[130])))
	*(*int64)(unsafe.Add(a, uint32(c)+1288)) = F6
	L = jO
	eT = jP
	jV = jQ
	k = jS
	a4 = jR
	uc = 0
	goto aC
aa:
	vi = *(*int32)(unsafe.Add(a, uint32(l0)))
	jL = *(*int32)(unsafe.Add(a, uint32(vi)+20))
	jM = 8398421
	vj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	vk = Fn6144(m, jL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jN = Fn4426(m, vj, jL, vk)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		goto de
	}
	vl = *(*int32)(unsafe.Add(a, uint32(jN)))
	m.StepsLeft = b - 1
	vm = Fn6144(m, jM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vn = Fn4426(m, vl, jM, vm)
	a = m.M
	b = m.StepsLeft
	a3 = vn
df:
	if a3 != 0 {
		goto da
	}
	jO = F
	jP = cs
	jQ = ct
	jR = cu
	jS = 1
	goto aD
aE:
	if l4 != 0 {
		F = eP
		cs = eQ
		ct = eR
		cu = eS
		goto aa
	}
	jO = eP
	jP = eQ
	jQ = eR
	jR = eS
	jS = 0
	goto aD
i:
	jD = 10
	m.StepsLeft = b - 1
	jE = Fn6136(m, l1, jD)
	a = m.M
	b = m.StepsLeft
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	if vc == jD {
		goto dg
	}
	jF = 0
dh:
	if jF != 0 {
		goto aF
	}
	jG = 13
	m.StepsLeft = b - 1
	jH = Fn6136(m, l1, jG)
	a = m.M
	b = m.StepsLeft
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	if vd == jG {
		goto di
	}
	jI = 0
dj:
	if jI != 0 {
		goto aF
	}
	eP = x
	eQ = a1
	eR = 1
	eS = a2
	goto aE
aG:
	m.StepsLeft = b - 1
	uL = Fn6139(m, l2, 8558093)
	a = m.M
	b = m.StepsLeft
	jq = uL + l2
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	if uM != 0 {
		goto dk
	}
	jr = 0
dl:
	if jr != 0 {
		goto dm
	}
	eM = 0
	if l4 == eM {
		a0 = eM
		goto aH
	}
	js = 8446967
	jt = 8467918
	uO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	uP = Fn6144(m, js)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ju = Fn4426(m, uO, js, uP)
	a = m.M
	b = m.StepsLeft
	if ju == 0 {
		goto dn
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(ju)))
	m.StepsLeft = b - 1
	uR = Fn6144(m, jt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uS = Fn4426(m, uQ, jt, uR)
	a = m.M
	b = m.StepsLeft
	eN = uS
do:
	if eN == 0 {
		a0 = eM
		goto aH
	}
	m.StepsLeft = b - 1
	uT = Fn4375(m, eN)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	a0 = uT
aH:
	jv = *(*int32)(unsafe.Add(a, uint32(d)))
	uV = *(*int32)(unsafe.Add(a, uint32(jv)+12))
	if uint32(uV) < 5 {
		cq = i
		goto ab
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+20)))
	if uW != 115 {
		cq = i
		goto ab
	}
	jw = 1
	uX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uX != 0 {
		cq = jw
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 443
	E = jw
aI:
	if l4 == 0 {
		goto r
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	jx = *(*int32)(unsafe.Add(a, uint32(uZ)+20))
	jy = 8389101
	u0 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	u1 = Fn6144(m, jx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jz = Fn4426(m, u0, jx, u1)
	a = m.M
	b = m.StepsLeft
	if jz == 0 {
		goto dp
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(jz)))
	m.StepsLeft = b - 1
	u3 = Fn6144(m, jy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u4 = Fn4426(m, u2, jy, u3)
	a = m.M
	b = m.StepsLeft
	cr = u4
dq:
	if cr == 0 {
		goto r
	}
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+8)))
	if u5 != 6 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(cr)))
	u6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if u6 == 0 {
		goto r
	}
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if u7&64 == 0 {
		goto dr
	}
	jA = 1
	if a0 == 0 {
		F = K
		cs = jA
		ct = i
		cu = E
		goto aa
	}
	x = K
	a1 = jA
	a2 = E
	goto i
bX:
	jb = eB + 16
	jc = 8446967
	if jb == jc {
		goto ds
	}
	eC = jb
	eD = jc
	eE = 4
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eE == 0 {
		goto du
	}
	eF = 1
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(uu)+uint32(_consts[131]))))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(ut)+uint32(_consts[131]))))
	if jd == je {
		eC = eC + eF
		eD = eD + eF
		eE = eE - eF
		goto dt
	}
	eG = jd - je
aJ:
	if eG == 0 {
		goto aG
	}
	jf = *(*int32)(unsafe.Add(a, uint32(d)))
	uv = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	jg = jf
	jh = uv
	goto bY
ds:
	eG = 0
	goto aJ
du:
	eG = 0
	goto aJ
bZ:
	ji = jg + 16
	jj = 8418514
	if ji == jj {
		goto dv
	}
	eH = ji
	eI = jj
	eJ = 5
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ == 0 {
		goto dx
	}
	eK = 1
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(ux)+uint32(_consts[131]))))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(uw)+uint32(_consts[131]))))
	if jk == jl {
		eH = eH + eK
		eI = eI + eK
		eJ = eJ - eK
		goto dw
	}
	eL = jk - jl
aK:
	if eL == 0 {
		goto aG
	}
	goto b0
dv:
	eL = 0
	goto aK
dx:
	eL = 0
	goto aK
b3:
	jp = 1
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if uJ&64 != 0 {
		x = al
		a1 = jp
		a2 = i
		goto i
	}
	uK = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = uK + 1
	x = al
	a1 = jp
	a2 = i
	goto i
b1:
	cp = 0
	goto b2
dk:
	jr = jq
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8419271, 0)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	goto h
dn:
	eN = 0
	goto do
ab:
	uY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uY != 0 {
		E = cq
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 80
	E = cq
	goto aI
r:
	u9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	va = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = va
	if E != 0 {
		goto dy
	}
	jB = 8447624
dz:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = jB
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = u9 + 16
	m.StepsLeft = b - 1
	jC = Fn4528(m, 0, 8512696, c+240)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	if a0 == 0 {
		eP = jC
		eQ = i
		eR = i
		eS = E
		goto aE
	}
	x = jC
	a1 = i
	a2 = E
	goto i
dp:
	cr = 0
	goto dq
dr:
	eO = 1
	u8 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u8 + eO
	if a0 != 0 {
		x = K
		a1 = eO
		a2 = E
		goto i
	}
	F = K
	cs = eO
	ct = i
	cu = E
	goto aa
dy:
	jB = 8463083
	goto dz
aF:
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8417225, 0)
	a = m.M
	b = m.StepsLeft
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1902(m, d)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if jJ&64 != 0 {
		o = i
		goto b
	}
	vg = *(*int32)(unsafe.Add(a, uint32(x)))
	jK = vg - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = jK
	if jK != 0 {
		o = i
		goto b
	}
	if jJ&128 != 0 {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	o = i
	goto b
dg:
	jF = jE
	goto dh
di:
	jI = jH
	goto dj
dA:
	m.StepsLeft = b - 1
	Fn6156(m, x)
	a = m.M
	b = m.StepsLeft
	o = i
	goto b
de:
	a3 = 0
	goto df
db:
	Gi = *(*float64)(unsafe.Add(a, uint32(a3)))
	es = Gi
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8397346, c+224)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if jT&64 != 0 {
		goto h
	}
	vr = *(*int32)(unsafe.Add(a, uint32(F)))
	jU = vr - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = jU
	if jU != 0 {
		goto h
	}
	if jT&128 == 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	Fn6156(m, F)
	a = m.M
	b = m.StepsLeft
	goto h
c6:
	m.StepsLeft = b - 1
	vu = Fn2388(m, N, 4, 0, jX)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = jY + 16
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8435481, c+208)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+1308))
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+4)))
	if vx&64 != 0 {
		goto aL
	}
	vy = *(*int32)(unsafe.Add(a, uint32(cv)))
	jZ = vy - 1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jZ
	if jZ != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn4610(m, cv)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+1308)) = 0
	goto c9
X:
	ly = 1
	lz = l6 & ly
	ud = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1456)) = ud
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1464)) = lA
	*(*int64)(unsafe.Add(a, uint32(c)+1448)) = ud
	*(*uint8)(unsafe.Add(a, uint32(c)+1457)) = uint8(ly)
	if f == lA {
		goto dB
	}
	if l3&32 != 0 {
		goto dC
	}
	r = i
dD:
	lC = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = lC & -13
	m.StepsLeft = b - 1
	Fn2416(m, f, l4)
	a = m.M
	b = m.StepsLeft
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	if k == 0 {
		X = l5
		goto f
	}
	xs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if xs != 0 {
		goto dE
	}
dF:
	if lz == 0 {
		z = l5
		goto ac
	}
	lD = 8446967
	lE = 8414851
	xu = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	xv = Fn6144(m, lD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lF = Fn4426(m, xu, lD, xv)
	a = m.M
	b = m.StepsLeft
	if lF == 0 {
		goto dG
	}
	xw = *(*int32)(unsafe.Add(a, uint32(lF)))
	m.StepsLeft = b - 1
	xx = Fn6144(m, lE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xy = Fn4426(m, xw, lE, xx)
	a = m.M
	b = m.StepsLeft
	bf = xy
dH:
	if bf == 0 {
		z = l5
		goto ac
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if xz == 4 {
		goto dI
	}
	m.StepsLeft = b - 1
	xB = Fn4350(m, bf, 0)
	a = m.M
	b = m.StepsLeft
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	z = xB
ac:
	lG = 8446967
	lH = 8496501
	xD = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	xE = Fn6144(m, lG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lI = Fn4426(m, xD, lG, xE)
	a = m.M
	b = m.StepsLeft
	if lI == 0 {
		goto dJ
	}
	xF = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.StepsLeft = b - 1
	xG = Fn6144(m, lH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xH = Fn4426(m, xF, lH, xG)
	a = m.M
	b = m.StepsLeft
	cK = xH
dK:
	if cK == 0 {
		X = z
		goto f
	}
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+8)))
	if xI != 6 {
		X = z
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ar = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if ar == 0 {
		X = z
		goto f
	}
	if l6&6 != 2 {
		goto ad
	}
	switch ar - 3 {
	case 0:
		goto dL
	case 1:
		goto dM
	default:
		X = z
	}
f:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if ft == 0 {
		goto dN
	}
	lV = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	fu = lV + 4
	xR = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(fu) < uint32(xR) {
		lX = fu
		lY = ft
		lZ = lV
		goto dO
	}
	fv = fu
dP:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, fv)
	a = m.M
	b = m.StepsLeft
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	xT = *(*int32)(unsafe.Add(a, uint32(lW)+12))
	lX = fv
	lY = lW
	lZ = xT
dO:
	*(*int32)(unsafe.Add(a, uint32(lY+lZ)+16)) = 542393671
	fw = X
	Y = lX
dQ:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = Y
	if jV != 0 {
		goto dR
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Z == 0 {
		goto aM
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if x2 == 0 {
		goto aM
	}
	bh = Z + 16
	if bh&3 == 0 {
		at = bh
		goto s
	}
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if x3 == 0 {
		goto dS
	}
	cT = Z + 17
	if cT&3 == 0 {
		at = cT
		goto s
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if x4 == 0 {
		bi = cT
		goto t
	}
	cU = Z + 18
	if cU&3 == 0 {
		at = cU
		goto s
	}
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if x5 == 0 {
		bi = cU
		goto t
	}
	cV = Z + 19
	if cV&3 == 0 {
		at = cV
		goto s
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if x6 == 0 {
		bi = cV
		goto t
	}
	fA = Z + 20
	if fA&3 != 0 {
		bi = fA
		goto t
	}
	at = fA
s:
	ml = at - 5
	mm = at - 4
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = 4
	mo = ml + mn
	fB = mm + mn
	mp = *(*int32)(unsafe.Add(a, uint32(fB)))
	mq = -2139062144
	if (16843008-mp|mp)&mq == mq {
		ml = mo
		mm = fB
		goto dT
	}
	mr = mo
	fC = fB
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = 1
	mt = mr + ms
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if x7 != 0 {
		mr = mt
		fC = fC + ms
		goto dU
	}
	bi = mt
t:
	cW = bi - bh
dV:
	cX = Y + cW
	x8 = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(x8) <= uint32(cX) {
		goto dW
	}
	mv = Y
	mw = cN
dX:
	if cW == 0 {
		cZ = cX
		goto aN
	}
	base.MemoryCopy(m, mv+mw+16, bh, cW)
	cZ = cX
aN:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = cZ
	yf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if yf == 0 {
		mN = fD
		goto dY
	}
	au = cZ + 1
	yg = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(yg) <= uint32(au) {
		goto dZ
	}
	my = fD
d0:
	yj = 63
	*(*uint8)(unsafe.Add(a, uint32(my+au+15))) = uint8(yj)
	mz = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(mz)+12)) = au
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bk = bj + 16
	if bk&3 == 0 {
		av = bk
		goto u
	}
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if yk == 0 {
		goto d1
	}
	c0 = bj + 17
	if c0&3 == 0 {
		av = c0
		goto u
	}
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if yl == 0 {
		bl = c0
		goto v
	}
	c1 = bj + 18
	if c1&3 == 0 {
		av = c1
		goto u
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if ym == 0 {
		bl = c1
		goto v
	}
	c2 = bj + 19
	if c2&3 == 0 {
		av = c2
		goto u
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if yn == 0 {
		bl = c2
		goto v
	}
	fE = bj + 20
	if fE&3 != 0 {
		bl = fE
		goto v
	}
	av = fE
u:
	mA = av - 5
	mB = av - 4
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = 4
	mD = mA + mC
	fF = mB + mC
	mE = *(*int32)(unsafe.Add(a, uint32(fF)))
	mF = -2139062144
	if (16843008-mE|mE)&mF == mF {
		mA = mD
		mB = fF
		goto d2
	}
	mG = mD
	fG = fF
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = 1
	mI = mG + mH
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if yo != 0 {
		mG = mI
		fG = fG + mH
		goto d3
	}
	bl = mI
v:
	c3 = bl - bk
d4:
	c4 = c3 + au
	yp = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(yp) <= uint32(c4) {
		goto d5
	}
	mK = au
	mL = mz
d6:
	if c3 == 0 {
		c5 = c4
		goto ae
	}
	base.MemoryCopy(m, mK+mL+16, bk, c3)
	c5 = c4
ae:
	mM = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(mM)+12)) = c5
	mN = mM
dY:
	if k == 0 {
		fM = mN
		goto aO
	}
	mO = 8446967
	mP = 8455347
	ys = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yt = Fn6144(m, mO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mQ = Fn4426(m, ys, mO, yt)
	a = m.M
	b = m.StepsLeft
	if mQ == 0 {
		goto d7
	}
	yu = *(*int32)(unsafe.Add(a, uint32(mQ)))
	m.StepsLeft = b - 1
	yv = Fn6144(m, mP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yw = Fn4426(m, yu, mP, yv)
	a = m.M
	b = m.StepsLeft
	bm = yw
d8:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if bm != 0 {
		goto d9
	}
	if bn != 0 {
		fM = bn
		goto aO
	}
	fO = 11
ea:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, fO)
	a = m.M
	b = m.StepsLeft
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	yN = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	fP = m3
	m4 = fO
	m5 = yN
eb:
	*(*int32)(unsafe.Add(a, uint32(fP)+12)) = m4
	fQ = 0
	m6 = fP + m5
	yO = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(m6)+23)) = yO
	F8 = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(m6)+16)) = F8
	if k == fQ {
		aa = fQ
		ab = fQ
		goto af
	}
ec:
	m7 = 8446967
	m8 = 8444153
	yP = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yQ = Fn6144(m, m7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	m9 = Fn4426(m, yP, m7, yQ)
	a = m.M
	b = m.StepsLeft
	if m9 == 0 {
		goto ed
	}
	yR = *(*int32)(unsafe.Add(a, uint32(m9)))
	m.StepsLeft = b - 1
	yS = Fn6144(m, m8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yT = Fn4426(m, yR, m8, yS)
	a = m.M
	b = m.StepsLeft
	bo = yT
ee:
	if bo == 0 {
		goto ag
	}
	na = 0
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	switch yU - 6 {
	case 0:
		goto ef
	case 1:
		goto eg
	default:
		aa = na
		ab = na
	}
af:
	zS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if zS == 0 {
		p = aa
		n = ab
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	of = oe + 16
	zT = *(*int32)(unsafe.Add(a, uint32(oe)+12))
	m.StepsLeft = b - 1
	zU = Fn195(m, of, of, zT)
	a = m.M
	b = m.StepsLeft
	og = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(og)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if gh != 0 {
		goto eh
	}
	gj = dj
ei:
	m.StepsLeft = b - 1
	Fn4634(m, c+256, gj)
	a = m.M
	b = m.StepsLeft
	zW = m.ExcPending
	if zW != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c)+256))
	zX = *(*int32)(unsafe.Add(a, uint32(oi)+12))
	gk = gj
	oj = oi
	ok = zX
ej:
	if dj != 0 {
		goto ek
	}
el:
	om = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(om)+12)) = gk
	bv = gk + 1
	zY = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if uint32(zY) <= uint32(bv) {
		goto em
	}
	on = om
en:
	z1 = 58
	*(*uint8)(unsafe.Add(a, uint32(bv+on+15))) = uint8(z1)
	oo = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(oo)+12)) = bv
	gl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gl != 0 {
		goto eo
	}
	ox = bv
	oy = oo
ep:
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(ox+oy)+16)) = uint8(gr)
	u = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if u == gr {
		bx = gr
		goto aP
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+12))
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if uint32(z7) <= uint32(H) {
		goto eq
	}
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if z8&64 != 0 {
		goto aQ
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if z9 != 1 {
		goto aQ
	}
	m.StepsLeft = b - 1
	bw = Fn4611(m, u, H&-8+24)
	a = m.M
	b = m.StepsLeft
	Aa = m.ExcPending
	if Aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = H
	Ab = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = Ab & -513
	gs = bw
	gt = H
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gt
	bx = gs
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	Ag = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	m.StepsLeft = b - 1
	by = Fn426(m, bx+16, Ag)
	a = m.M
	b = m.StepsLeft
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if gu == 0 {
		goto er
	}
	oD = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	gv = oD + 21
	oE = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(gv) < uint32(oE) {
		dl = gu
		oG = oD
		dm = gv
		oH = oE
		goto es
	}
	gw = gv
et:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, gw)
	a = m.M
	b = m.StepsLeft
	Ai = m.ExcPending
	if Ai != 0 {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Aj = *(*int32)(unsafe.Add(a, uint32(oF)+12))
	Ak = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	dl = oF
	oG = Aj
	dm = gw
	oH = Ak
es:
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = dm
	gx = dl + oG
	F9 = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(gx)+29)) = F9
	Ga = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(gx)+24)) = Ga
	Gb = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(gx)+16)) = Gb
	gy = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = gy + dm
	if uint32(oH) <= uint32(bz) {
		goto eu
	}
	oJ = dl
	oK = dm
ev:
	if gy != 0 {
		goto ew
	}
ex:
	oM = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(oM)+12)) = bz
	gz = bz + 2
	An = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(An) <= uint32(gz) {
		goto ey
	}
	oO = oM
	oP = bz
ez:
	Aq = 2573
	*(*uint16)(unsafe.Add(a, uint32(oO+oP)+16)) = uint16(Aq)
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(Ar)+12)) = gz
	if k == 0 {
		goto aS
	}
	As = *(*int32)(unsafe.Add(a, uint32(l4)))
	if As == 0 {
		goto aS
	}
	bA = 0
	m.StepsLeft = b - 1
	Fn2384(m, l4, 3, bA, bA, bA, bA, bA)
	a = m.M
	b = m.StepsLeft
	At = m.ExcPending
	if At != 0 {
		goto a
	}
aS:
	m.StepsLeft = b - 1
	Fn4610(m, bx)
	a = m.M
	b = m.StepsLeft
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if oQ&64 != 0 {
		p = aa
		n = ab
		goto w
	}
	if oQ&128 != 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	Fn4610(m, by)
	a = m.M
	b = m.StepsLeft
	Av = m.ExcPending
	if Av != 0 {
		goto a
	}
	p = aa
	n = ab
w:
	if p&8 != 0 {
		goto aT
	}
	Aw = *(*int32)(unsafe.Add(a, _consts[137]))
	if Aw == 0 {
		goto aT
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if gA == 0 {
		goto eB
	}
	oR = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	gB = oR + 6
	Ax = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(gB) < uint32(Ax) {
		oT = gA
		dn = gB
		oU = oR
		goto eC
	}
	gC = gB
eD:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, gC)
	a = m.M
	b = m.StepsLeft
	Ay = m.ExcPending
	if Ay != 0 {
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Az = *(*int32)(unsafe.Add(a, uint32(oS)+12))
	oT = oS
	dn = gC
	oU = Az
eC:
	oV = oT + oU
	AA = int32(*(*uint16)(unsafe.Add(a, _consts[138])))
	*(*uint16)(unsafe.Add(a, uint32(oV)+20)) = uint16(AA)
	AB = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(oV)+16)) = AB
	oW = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(oW)+12)) = dn
	I = *(*int32)(unsafe.Add(a, _consts[137]))
	if I&3 == 0 {
		aH = I
		goto x
	}
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if AC == 0 {
		goto eE
	}
	do = I + 1
	if do&3 == 0 {
		aH = do
		goto x
	}
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if AD == 0 {
		bB = do
		goto y
	}
	dp = I + 2
	if dp&3 == 0 {
		aH = dp
		goto x
	}
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if AE == 0 {
		bB = dp
		goto y
	}
	oX = 3
	dq = I + oX
	if dq&oX == 0 {
		aH = dq
		goto x
	}
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if AF == 0 {
		bB = dq
		goto y
	}
	gD = I + 4
	if gD&3 != 0 {
		bB = gD
		goto y
	}
	aH = gD
x:
	oY = aH - 5
	oZ = aH - 4
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = 4
	o1 = oY + o0
	gE = oZ + o0
	o2 = *(*int32)(unsafe.Add(a, uint32(gE)))
	o3 = -2139062144
	if (16843008-o2|o2)&o3 == o3 {
		oY = o1
		oZ = gE
		goto eF
	}
	o4 = o1
	gF = gE
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = 1
	o6 = o4 + o5
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if AG != 0 {
		o4 = o6
		gF = gF + o5
		goto eG
	}
	bB = o6
y:
	dr = bB - I
eH:
	bC = dr + dn
	AH = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(AH) <= uint32(bC) {
		goto eI
	}
	o8 = dn
	o9 = oW
eJ:
	if dr != 0 {
		goto eK
	}
eL:
	pa = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(pa)+12)) = bC
	gG = bC + 2
	AK = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(AK) <= uint32(gG) {
		goto eM
	}
	pc = pa
	pd = bC
eN:
	AN = 2573
	*(*uint16)(unsafe.Add(a, uint32(pd+pc)+16)) = uint16(AN)
	AO = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(AO)+12)) = gG
aT:
	if p&2 == 0 {
		goto eO
	}
eP:
	if p&64 == 0 {
		goto eQ
	}
eR:
	if k == 0 {
		goto ah
	}
	pO = 8446967
	pP = 8405030
	Bk = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	Bl = Fn6144(m, pO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pQ = Fn4426(m, Bk, pO, Bl)
	a = m.M
	b = m.StepsLeft
	if pQ == 0 {
		goto eS
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(pQ)))
	m.StepsLeft = b - 1
	Bn = Fn6144(m, pP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bo = Fn4426(m, Bm, pP, Bn)
	a = m.M
	b = m.StepsLeft
	dC = Bo
eT:
	if dC == 0 {
		goto ah
	}
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+8)))
	if Bp != 6 {
		goto ah
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(dC)))
	v = Bq + 16
eU:
	if base.B2i32(v == 0)|p&1 != 0 {
		goto aU
	}
	if v&3 == 0 {
		aJ = v
		goto z
	}
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if Bs == 0 {
		goto eV
	}
	dD = v + 1
	if dD&3 == 0 {
		aJ = dD
		goto z
	}
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if Bt == 0 {
		bI = dD
		goto A
	}
	dE = v + 2
	if dE&3 == 0 {
		aJ = dE
		goto z
	}
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if Bu == 0 {
		bI = dE
		goto A
	}
	pR = 3
	dF = v + pR
	if dF&pR == 0 {
		aJ = dF
		goto z
	}
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if Bv == 0 {
		bI = dF
		goto A
	}
	gW = v + 4
	if gW&3 != 0 {
		bI = gW
		goto A
	}
	aJ = gW
z:
	pS = aJ - 5
	pT = aJ - 4
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pU = 4
	pV = pS + pU
	gX = pT + pU
	pW = *(*int32)(unsafe.Add(a, uint32(gX)))
	pX = -2139062144
	if (16843008-pW|pW)&pX == pX {
		pS = pV
		pT = gX
		goto eW
	}
	pY = pV
	gY = gX
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pZ = 1
	p0 = pY + pZ
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if Bw != 0 {
		pY = p0
		gY = gY + pZ
		goto eX
	}
	bI = p0
A:
	gZ = bI - v
eY:
	p1 = gZ + 17
	if uint32(p1) < 18 {
		goto aU
	}
	m.StepsLeft = b - 1
	dG = Fn4609(m, gZ+18)
	a = m.M
	b = m.StepsLeft
	Bx = m.ExcPending
	if Bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = v
	m.StepsLeft = b - 1
	aK = Fn397(m, dG, p1, 8581110, c+176)
	a = m.M
	b = m.StepsLeft
	By = m.ExcPending
	if By != 0 {
		goto a
	}
	if aK != 0 {
		goto eZ
	}
	p7 = 0
	m.StepsLeft = b - 1
	Fn5906(m, p7, 2, 8443701, p7)
	a = m.M
	b = m.StepsLeft
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
e0:
	m.StepsLeft = b - 1
	Fn4610(m, dG)
	a = m.M
	b = m.StepsLeft
	BF = m.ExcPending
	if BF != 0 {
		goto a
	}
aU:
	p8 = l6 & 5
	if n != 0 {
		goto e1
	}
	hf = p
e2:
	qN = 0
	if base.B2i32(p8 == qN)|base.B2i32(k == qN) != 0 {
		goto B
	}
	qO = 8446967
	qP = 8403301
	Cg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	Ch = Fn6144(m, qO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qQ = Fn4426(m, Cg, qO, Ch)
	a = m.M
	b = m.StepsLeft
	if qQ == 0 {
		goto e3
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(qQ)))
	m.StepsLeft = b - 1
	Cj = Fn6144(m, qP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ck = Fn4426(m, Ci, qP, Cj)
	a = m.M
	b = m.StepsLeft
	aM = Ck
e4:
	if aM == 0 {
		goto B
	}
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if Cl != 6 {
		goto B
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(aM)))
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+12))
	if Cn == 0 {
		goto B
	}
	qR = 16
	dO = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if hf&qR == 0 {
		goto e5
	}
	bQ = dO
e6:
	if hf&32 == 0 {
		goto e7
	}
	dR = bQ
e8:
	if dR == 0 {
		goto e9
	}
	rf = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	hn = rf + 2
	CG = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(hn) < uint32(CG) {
		rh = rf
		dS = hn
		ri = dR
		goto fa
	}
	ho = hn
fb:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, ho)
	a = m.M
	b = m.StepsLeft
	CH = m.ExcPending
	if CH != 0 {
		goto a
	}
	rg = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	CI = *(*int32)(unsafe.Add(a, uint32(rg)+12))
	rh = CI
	dS = ho
	ri = rg
fa:
	CJ = 2573
	*(*uint16)(unsafe.Add(a, uint32(rh+ri)+16)) = uint16(CJ)
	rj = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(rj)+12)) = dS
	rk = *(*int32)(unsafe.Add(a, uint32(aM)))
	hp = *(*int32)(unsafe.Add(a, uint32(rk)+12))
	dT = hp + dS
	CK = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(CK) <= uint32(dT) {
		goto fc
	}
	rm = dS
	rn = rj
fd:
	if hp == 0 {
		dU = dT
		goto aV
	}
	ro = 16
	base.MemoryCopy(m, rm+rn+ro, rk+ro, hp)
	dU = dT
aV:
	ru = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(ru)+12)) = dU
	m.StepsLeft = b - 1
	CR = Fn2389(m, f, ru+16, dU)
	a = m.M
	b = m.StepsLeft
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if CT == 0 {
		goto fe
	}
ff:
	D = lC & 12
	m.StepsLeft = b - 1
	CW = Fn2387(m, f)
	a = m.M
	b = m.StepsLeft
	CX = m.ExcPending
	if CX != 0 {
		goto a
	}
	if CW != 0 {
		goto aW
	}
	rv = c + 1312
	m.StepsLeft = b - 1
	CY = Fn2394(m, f, rv, 127, c+252)
	a = m.M
	b = m.StepsLeft
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	if CY == 0 {
		goto aW
	}
	ht = 0
	C0 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if 10 <= uint32(C0) {
		goto fg
	}
	dW = ht
fh:
	if k == 0 {
		hz = ht
		goto aX
	}
	rK = 8446967
	rL = 8416549
	C3 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	C4 = Fn6144(m, rK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rM = Fn4426(m, C3, rK, C4)
	a = m.M
	b = m.StepsLeft
	if rM == 0 {
		goto fi
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(rM)))
	m.StepsLeft = b - 1
	C6 = Fn6144(m, rL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C7 = Fn4426(m, C5, rL, C6)
	a = m.M
	b = m.StepsLeft
	hy = C7
fj:
	if hy == 0 {
		hz = ht
		goto aX
	}
	m.StepsLeft = b - 1
	C8 = Fn4375(m, hy)
	a = m.M
	b = m.StepsLeft
	C9 = m.ExcPending
	if C9 != 0 {
		goto a
	}
	hz = C8
aX:
	hA = int32(uint32(l3&512)>>9) | hz
	if base.B2i32(dW == 101)|base.B2i32(99 < uint32(dW-100)) == 0 {
		goto ai
	}
	bT = dW
fk:
	r9 = 200
	if uint32(bT-r9) < uint32(r9) {
		goto fl
	}
	dY = 403
	if bT == dY {
		goto fm
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(c)+252))
	sa = Dm
	hM = bT
fn:
	if sa == 0 {
		goto fo
	}
fp:
	if k == 0 {
		goto aY
	}
	Do = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Do == 0 {
		goto aY
	}
	sb = 0
	m.StepsLeft = b - 1
	Fn2384(m, l4, 9, 2, c+1312, hM, sb, sb)
	a = m.M
	b = m.StepsLeft
	Dp = m.ExcPending
	if Dp != 0 {
		goto a
	}
aY:
	hN = hM
aZ:
	bU = hN
	hO = hA
a0:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if dZ == 0 {
		goto a1
	}
	sd = c + 1312 + dZ
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(sd-1))))
	if Ds != 10 {
		goto a1
	}
	hP = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = hP
	if hP == 0 {
		goto fq
	}
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(sd-2))))
	if Dt != 13 {
		T = hP
		goto aj
	}
	se = dZ - 2
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = se
	T = se
aj:
	m.StepsLeft = b - 1
	bV = Fn4609(m, T&-8+24)
	a = m.M
	b = m.StepsLeft
	Dy = m.ExcPending
	if Dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bV))) = 94489280513
	sf = bV + 16
	if T != 0 {
		goto fr
	}
fs:
	Dz = 0
	*(*uint8)(unsafe.Add(a, uint32(T+sf))) = uint8(Dz)
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bV
	DA = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	DB = Fn4465(m, DA, c+256)
	a = m.M
	b = m.StepsLeft
	DC = m.ExcPending
	if DC != 0 {
		goto a
	}
	sg = 0
	bW = sg
	ad = sg
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	DD = Fn2387(m, f)
	a = m.M
	b = m.StepsLeft
	DE = m.ExcPending
	if DE != 0 {
		goto a
	}
	if DD != 0 {
		U = bW
		d0 = ad
		goto ak
	}
	if bW != 0 {
		goto ft
	}
fu:
	sh = 0
	m.StepsLeft = b - 1
	l = Fn2394(m, f, sh, sh, c+256)
	a = m.M
	b = m.StepsLeft
	DG = m.ExcPending
	if DG != 0 {
		goto a
	}
	if l == 0 {
		U = l
		d0 = ad
		goto ak
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch hR - 10 {
	case 0:
		goto a3
	default:
	case 3:
		goto fv
	}
	if ad == 0 {
		goto fw
	}
	si = 0
fx:
	m.StepsLeft = b - 1
	sj = Fn1970(m, l0, f, l4, l3, ad, l, c+256, bU, l7, c+1448)
	a = m.M
	b = m.StepsLeft
	DL = m.ExcPending
	if DL != 0 {
		goto a
	}
	if sj != 0 {
		bW = l
		ad = sj
		goto a2
	}
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	if DM&1 == 0 {
		goto fy
	}
	m.StepsLeft = b - 1
	DN = Fn2379(m, f, 3)
	a = m.M
	b = m.StepsLeft
	DO = m.ExcPending
	if DO != 0 {
		goto a
	}
	aO = l
	aP = D
	aQ = r
j:
	ag = aO
	g = 0
	ah = d
	aS = aP
	aT = aQ
k:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if ci != 0 {
		goto fz
	}
fA:
	*(*int32)(unsafe.Add(a, uint32(c)+1284)) = 0
	if ag != 0 {
		goto fB
	}
fC:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+1460))
	if tK != 0 {
		goto fD
	}
fE:
	if ah != 0 {
		goto fF
	}
fG:
	if g != 0 {
		goto b4
	}
	goto au
cg:
	j3 = 8463083
	j4 = 8486734
	vE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	vF = Fn6144(m, j3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j5 = Fn4426(m, vE, j3, vF)
	a = m.M
	b = m.StepsLeft
	if j5 == 0 {
		goto fH
	}
	vG = *(*int32)(unsafe.Add(a, uint32(j5)))
	m.StepsLeft = b - 1
	vH = Fn6144(m, j4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vI = Fn4426(m, vG, j4, vH)
	a = m.M
	b = m.StepsLeft
	j6 = vI
fI:
	if j6 != 0 {
		kb = i
		goto cm
	}
	goto ch
fH:
	j6 = 0
	goto fI
ci:
	j7 = 6
	goto cj
ck:
	vL = *(*int32)(unsafe.Add(a, uint32(j8)+16))
	j9 = vL
	goto cl
cn:
	eW = 8
	goto cp
cq:
	cB = 0
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn4634(m, c+1448, cC)
	a = m.M
	b = m.StepsLeft
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	vY = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	kr = vY
	ks = kq
	goto cv
cw:
	base.MemoryCopy(m, kr+ks+16, a6, cB)
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4634(m, c+1448, cD)
	a = m.M
	b = m.StepsLeft
	v0 = m.ExcPending
	if v0 != 0 {
		goto a
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	ku = v1
	goto cz
cB:
	m.StepsLeft = b - 1
	Fn4634(m, c+1448, a8)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	v7 = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	kA = v7
	kB = kz
	goto cC
cD:
	base.MemoryCopy(m, kA+kB+16, c+cF+287, kC)
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn4634(m, c+1448, e2)
	a = m.M
	b = m.StepsLeft
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	wa = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	e3 = kE
	kF = wa
	goto cG
cH:
	a9 = 0
	goto cI
cJ:
	kK = *(*int32)(unsafe.Add(a, uint32(a9)))
	wp = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	if wp == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	wq = Fn1967(m, kK+16, c+1448)
	a = m.M
	b = m.StepsLeft
	wr = m.ExcPending
	if wr != 0 {
		goto a
	}
	goto e
cK:
	e4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	wi = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	wj = *(*int32)(unsafe.Add(a, uint32(e4)+16))
	wk = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	cG = wj
	e5 = wk
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e5 == 0 {
		goto e
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(cG+8))))
	if wl == 6 {
		goto fK
	}
fL:
	cG = cG + (wi<<1&8 ^ 24)
	e5 = e5 - 1
	goto fJ
fK:
	wm = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.StepsLeft = b - 1
	wn = Fn1967(m, wm+16, c+1448)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	if wn == 0 {
		goto e
	}
	goto fL
cL:
	e8 = 2
	goto cN
ax:
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if wC&64 != 0 {
		goto a4
	}
	wD = *(*int32)(unsafe.Add(a, uint32(ba)))
	kU = wD - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kU
	if kU != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn4610(m, ba)
	a = m.M
	b = m.StepsLeft
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(c)+1448)) = 0
	if W == 0 {
		goto fM
	}
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	wF = Fn2394(m, W, c+256, 1023, 0)
	a = m.M
	b = m.StepsLeft
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	if wF == 0 {
		goto a6
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	switch kV - 10 {
	case 0, 3:
		goto a6
	case 1, 2:
		goto a5
	default:
	}
	if kV != 0 {
		goto a5
	}
a6:
	kW = 0
	m.StepsLeft = b - 1
	wH = Fn529(m, W, 57, kW)
	a = m.M
	b = m.StepsLeft
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	if wH < 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	wJ = Fn530(m, W, 1)
	a = m.M
	b = m.StepsLeft
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	if wJ < 0 {
		goto a7
	}
	an = W
	goto Y
cO:
	W = N
	ba = kQ
	goto ax
fM:
	an = 0
	goto Y
a7:
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8389062, 0)
	a = m.M
	b = m.StepsLeft
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	wM = Fn2379(m, W, 3)
	a = m.M
	b = m.StepsLeft
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	an = kW
	goto Y
cP:
	wO = *(*int32)(unsafe.Add(a, uint32(kX)+16))
	bb = wO
	goto cQ
cR:
	cI = 0
	goto cU
fN:
	if ap != 0 {
		goto fO
	}
fP:
	f = an
	goto X
cW:
	wR = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[140]))))
	wS = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[141]))))
	wT = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[142]))))
	wU = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[143]))))
	wV = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[144]))))
	wW = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[145]))))
	wX = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[146]))))
	wY = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))))
	O = 33
	la = 8
	y = wR + (wS+(wT+(wU+(wV+(wW+(wX+(wY+y*O)*O)*O)*O)*O)*O)*O)*O
	q = q + la
	bc = bc - la
	goto cV
a8:
	w5 = int32(*(*int8)(unsafe.Add(a, uint32(lh))))
	fh = w5 + lg*33
	goto c1
ay:
	w4 = int32(*(*int8)(unsafe.Add(a, uint32(fg))))
	lg = w4 + lf*33
	lh = fg + 1
	goto a8
a9:
	w3 = int32(*(*int8)(unsafe.Add(a, uint32(ff))))
	lf = w3 + le*33
	fg = ff + 1
	goto ay
az:
	w2 = int32(*(*int8)(unsafe.Add(a, uint32(fe))))
	le = w2 + ld*33
	ff = fe + 1
	goto a9
ba:
	w1 = int32(*(*int8)(unsafe.Add(a, uint32(fd))))
	ld = w1 + lc*33
	fe = fd + 1
	goto az
aA:
	w0 = int32(*(*int8)(unsafe.Add(a, uint32(fc))))
	lc = w0 + lb*33
	fd = fc + 1
	goto ba
c0:
	wZ = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))))
	lb = wZ + y*33
	fc = cH - bc + 1
	goto aA
cX:
	lg = y
	lh = ao
	goto a8
cY:
	le = y
	ff = ao
	goto a9
cZ:
	lc = y
	fd = ao
	goto ba
aB:
	goto fN
c3:
	ap = 0
	goto aB
fO:
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	xa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(xa) < 2 {
		goto bb
	}
	m.StepsLeft = b - 1
	xb = Fn4449(m, bd)
	a = m.M
	b = m.StepsLeft
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = xb
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if xd&64 != 0 {
		goto bb
	}
	xe = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = xe - 1
bb:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	xf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(xf) < 2 {
		goto fQ
	}
	m.StepsLeft = b - 1
	ll = Fn4449(m, aq)
	a = m.M
	b = m.StepsLeft
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(ap))) = ll
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if xh&64 != 0 {
		fj = ll
		goto bc
	}
	xi = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = xi - 1
	xj = *(*int32)(unsafe.Add(a, uint32(ap)))
	fj = xj
bc:
	lm = 8486734
	xk = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if xk == 0 {
		goto fR
	}
	xl = 8486735
	xm = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if xm == 0 {
		lw = xl
		goto fS
	}
	ln = 8486731
	lo = 8486732
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = 4
	lq = ln + lp
	fk = lo + lp
	lr = *(*int32)(unsafe.Add(a, uint32(fk)))
	ls = -2139062144
	if (16843008-lr|lr)&ls == ls {
		ln = lq
		lo = fk
		goto fT
	}
	lt = lq
	fl = fk
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = 1
	lv = lt + lu
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if xn != 0 {
		lt = lv
		fl = fl + lu
		goto fU
	}
	lw = lv
fS:
	lx = lw - lm
fV:
	m.StepsLeft = b - 1
	Fn4474(m, fj, lm, lx)
	a = m.M
	b = m.StepsLeft
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	goto fP
fQ:
	fj = aq
	goto bc
fR:
	lx = 0
	goto fV
bd:
	m.StepsLeft = b - 1
	Fn1902(m, d)
	a = m.M
	b = m.StepsLeft
	E3 = m.ExcPending
	if E3 != 0 {
		goto a
	}
	s7 = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if J&3 == s7 {
		aR = J
		goto C
	}
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if E4 == 0 {
		goto fW
	}
	d8 = J + 1
	if d8&3 == 0 {
		aR = d8
		goto C
	}
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if E5 == 0 {
		cb = d8
		goto D
	}
	d9 = J + 2
	if d9&3 == 0 {
		aR = d9
		goto C
	}
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if E6 == 0 {
		cb = d9
		goto D
	}
	s8 = 3
	ea = J + s8
	if ea&s8 == 0 {
		aR = ea
		goto C
	}
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if E7 == 0 {
		cb = ea
		goto D
	}
	im = J + 4
	if im&3 != 0 {
		cb = im
		goto D
	}
	aR = im
C:
	s9 = aR - 5
	ta = aR - 4
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = 4
	tc = s9 + tb
	in = ta + tb
	td = *(*int32)(unsafe.Add(a, uint32(in)))
	te = -2139062144
	if (16843008-td|td)&te == te {
		s9 = tc
		ta = in
		goto fX
	}
	tf = tc
	io = in
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tg = 1
	th = tf + tg
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(io))))
	if E8 != 0 {
		tf = th
		io = io + tg
		goto fY
	}
	cb = th
D:
	ti = cb - J
fZ:
	m.StepsLeft = b - 1
	w = Fn1901(m, cl, J, ti)
	a = m.M
	b = m.StepsLeft
	E9 = m.ExcPending
	if E9 != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if w == 0 {
		goto f0
	}
	tj = 8556274
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if tk != 0 {
		goto f1
	}
	to = tj
f2:
	it = to
	iu = 0
be:
	m.StepsLeft = b - 1
	Fd = Fn6049(m, iu)
	a = m.M
	b = m.StepsLeft
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	m.StepsLeft = b - 1
	Ff = Fn6049(m, Fe)
	a = m.M
	b = m.StepsLeft
	if Fd-Ff == 0 {
		goto f3
	}
f4:
	iB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if iB == 0 {
		goto bf
	}
	tv = iB + 16
	Fl = *(*int32)(unsafe.Add(a, uint32(iB)+12))
	m.StepsLeft = b - 1
	Fm = Fn195(m, tv, tv, Fl)
	a = m.M
	b = m.StepsLeft
	Fn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(Fn)+12)) = Fm
	tw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tx = tw + 16
	Fo = *(*int32)(unsafe.Add(a, uint32(tw)+12))
	eb = tx
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(tx+Fo) <= uint32(eb) {
		goto bf
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if base.B2i32(ty == 127)|base.B2i32(uint32(ty) < 32) == 0 {
		eb = eb + 1
		goto f5
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Fp
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8435284, c+80)
	a = m.M
	b = m.StepsLeft
	Fq = m.ExcPending
	if Fq != 0 {
		goto a
	}
	ch = 0
E:
	FG = *(*int32)(unsafe.Add(a, uint32(c)+256))
	m.StepsLeft = b - 1
	Fn4610(m, FG)
	a = m.M
	b = m.StepsLeft
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	ag = U
	g = ch
	ah = w
	aS = D
	aT = r
	goto k
bg:
	E1 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4610(m, E1)
	a = m.M
	b = m.StepsLeft
	E2 = m.ExcPending
	if E2 != 0 {
		goto a
	}
	goto bd
bh:
	EW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	EX = *(*int32)(unsafe.Add(a, uint32(d)))
	EY = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = EY
	s6 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = EX + s6
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = EW + s6
	m.StepsLeft = b - 1
	EZ = Fn4526(m, c+256, 8426775, c+96)
	a = m.M
	b = m.StepsLeft
	E0 = m.ExcPending
	if E0 != 0 {
		goto a
	}
	goto bg
dB:
	lB = 0
	aO = lB
	aP = lB
	aQ = i
	goto j
dC:
	m.StepsLeft = b - 1
	xp = Fn2388(m, f, 5, 1, 0)
	a = m.M
	b = m.StepsLeft
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	r = xp
	goto dD
dE:
	be = 0
	m.StepsLeft = b - 1
	Fn2384(m, l4, 2, be, be, be, be, be)
	a = m.M
	b = m.StepsLeft
	xt = m.ExcPending
	if xt != 0 {
		goto a
	}
	goto dF
dG:
	bf = 0
	goto dH
dI:
	xA = *(*int32)(unsafe.Add(a, uint32(bf)))
	z = xA
	goto ac
dJ:
	cK = 0
	goto dK
ad:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if fp != 0 {
		goto f6
	}
	fr = ar
f7:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, fr)
	a = m.M
	b = m.StepsLeft
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	xM = *(*int32)(unsafe.Add(a, uint32(lP)+12))
	fs = fr
	lQ = lP
	lR = xM
f8:
	if ar != 0 {
		goto f9
	}
ga:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(lT)+12)) = fs
	cM = fs + 1
	xN = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(xN) <= uint32(cM) {
		goto gb
	}
	lU = lT
gc:
	xQ = 32
	*(*uint8)(unsafe.Add(a, uint32(cM+lU+15))) = uint8(xQ)
	fw = z
	Y = cM
	goto dQ
dM:
	xJ = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	if xJ != 1145128264 {
		X = z
		goto f
	}
	goto ad
dL:
	fm = cL + 16
	fn = 8521747
	lJ = 3
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if lK == lL {
		goto ge
	}
	lN = lK - lL
gf:
	if lN == 0 {
		goto ad
	}
	X = z
	goto f
ge:
	fo = 1
	lM = lJ - fo
	if lM != 0 {
		fm = fm + fo
		fn = fn + fo
		lJ = lM
		goto gd
	}
	lN = 0
	goto gf
f6:
	lO = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	fq = lO + ar
	xK = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(fq) < uint32(xK) {
		fs = fq
		lQ = fp
		lR = lO
		goto f8
	}
	fr = fq
	goto f7
f9:
	lS = 16
	base.MemoryCopy(m, lQ+lR+lS, cL+lS, ar)
	goto ga
gb:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, cM)
	a = m.M
	b = m.StepsLeft
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	xP = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	lU = xP
	goto gc
dN:
	fv = 4
	goto dP
dR:
	if l1&3 == 0 {
		as = l1
		goto F
	}
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if xU == 0 {
		goto gg
	}
	cO = l1 + 1
	if cO&3 == 0 {
		as = cO
		goto F
	}
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if xV == 0 {
		bg = cO
		goto G
	}
	cP = l1 + 2
	if cP&3 == 0 {
		as = cP
		goto F
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if xW == 0 {
		bg = cP
		goto G
	}
	l8 = 3
	cQ = l1 + l8
	if cQ&l8 == 0 {
		as = cQ
		goto F
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if xX == 0 {
		bg = cQ
		goto G
	}
	fx = l1 + 4
	if fx&3 != 0 {
		bg = fx
		goto G
	}
	as = fx
F:
	l9 = as - 5
	ma = as - 4
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = 4
	mc = l9 + mb
	fy = ma + mb
	md = *(*int32)(unsafe.Add(a, uint32(fy)))
	me = -2139062144
	if (16843008-md|md)&me == me {
		l9 = mc
		ma = fy
		goto gh
	}
	mf = mc
	fz = fy
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = 1
	mh = mf + mg
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if xY != 0 {
		mf = mh
		fz = fz + mg
		goto gi
	}
	bg = mh
G:
	cR = bg - l1
gj:
	cS = Y + cR
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(xZ) <= uint32(cS) {
		goto gk
	}
	mj = Y
	mk = cN
gl:
	if cR == 0 {
		c5 = cS
		goto ae
	}
	base.MemoryCopy(m, mj+mk+16, l1, cR)
	c5 = cS
	goto ae
gg:
	cR = 0
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, cS)
	a = m.M
	b = m.StepsLeft
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	x1 = *(*int32)(unsafe.Add(a, uint32(mi)+12))
	mj = x1
	mk = mi
	goto gl
aM:
	cY = Y + 1
	yb = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(yb) <= uint32(cY) {
		goto gm
	}
	mx = cN
gn:
	ye = 47
	*(*uint8)(unsafe.Add(a, uint32(mx+cY+15))) = uint8(ye)
	cZ = cY
	goto aN
dS:
	cW = 0
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, cX)
	a = m.M
	b = m.StepsLeft
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	ya = *(*int32)(unsafe.Add(a, uint32(mu)+12))
	mv = ya
	mw = mu
	goto dX
gm:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, cY)
	a = m.M
	b = m.StepsLeft
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	yd = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	mx = yd
	goto gn
dZ:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, au)
	a = m.M
	b = m.StepsLeft
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	yi = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	my = yi
	goto d0
d1:
	c3 = 0
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, c4)
	a = m.M
	b = m.StepsLeft
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	yr = *(*int32)(unsafe.Add(a, uint32(mJ)+12))
	mK = yr
	mL = mJ
	goto d6
aO:
	m2 = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	fN = m2 + 11
	yL = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(fN) < uint32(yL) {
		fP = fM
		m4 = fN
		m5 = m2
		goto eb
	}
	fO = fN
	goto ea
d7:
	bm = 0
	goto d8
d9:
	if bn == 0 {
		goto gp
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	fH = mR + 6
	yx = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(fH) < uint32(yx) {
		mT = bn
		mU = fH
		mV = mR
		goto gq
	}
	fI = fH
gr:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, fI)
	a = m.M
	b = m.StepsLeft
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
	mS = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	yz = *(*int32)(unsafe.Add(a, uint32(mS)+12))
	mT = mS
	mU = fI
	mV = yz
gq:
	mW = mT + mV
	yA = int32(*(*uint16)(unsafe.Add(a, _consts[149])))
	*(*uint16)(unsafe.Add(a, uint32(mW)+20)) = uint16(yA)
	yB = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(mW)+16)) = yB
	yC = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(yC)+12)) = mU
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if yD == 5 {
		goto gs
	}
	m.StepsLeft = b - 1
	Gl = Fn4360(m, bm)
	a = m.M
	b = m.StepsLeft
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	ue = Gl
gt:
	*(*float64)(unsafe.Add(a, uint32(c)+192)) = ue
	m.StepsLeft = b - 1
	Fn4637(m, c+1280, 8530532, c+192)
	a = m.M
	b = m.StepsLeft
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if fJ == 0 {
		goto gu
	}
	mX = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	fK = mX + 2
	yG = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(fK) < uint32(yG) {
		mZ = fJ
		m0 = fK
		m1 = mX
		goto gv
	}
	fL = fK
gw:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, fL)
	a = m.M
	b = m.StepsLeft
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	yI = *(*int32)(unsafe.Add(a, uint32(mY)+12))
	mZ = mY
	m0 = fL
	m1 = yI
gv:
	yJ = 2573
	*(*uint16)(unsafe.Add(a, uint32(mZ+m1)+16)) = uint16(yJ)
	yK = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(yK)+12)) = m0
	goto ec
gp:
	fI = 6
	goto gr
gs:
	Gk = *(*float64)(unsafe.Add(a, uint32(bm)))
	ue = Gk
	goto gt
gu:
	fL = 2
	goto gw
ag:
	od = 0
	aa = od
	ab = od
	goto af
ed:
	bo = 0
	goto ee
d:
	if j == 0 {
		goto ag
	}
	nq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if nq == 0 {
		goto gx
	}
	fX = j + 16
	m.StepsLeft = b - 1
	A = Fn4620(m, fX, nq)
	a = m.M
	b = m.StepsLeft
	ze = m.ExcPending
	if ze != 0 {
		goto a
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if zf&64 != 0 {
		goto gy
	}
	nt = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(nt) <= 1 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = nt - 1
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	br = Fn4609(m, ax&-8+24)
	a = m.M
	b = m.StepsLeft
	zj = m.ExcPending
	if zj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = 94489280513
	nu = br + 16
	if ax != 0 {
		goto gA
	}
gB:
	zk = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+nu))) = uint8(zk)
	fY = ax
	s = br
bi:
	e = s + 16
	bs = e
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bs) < uint32(e+fY) {
		goto gD
	}
	if l6&5 == 0 {
		goto gE
	}
gF:
	nx = e
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn6152(m, nx, 8550249)
	a = m.M
	b = m.StepsLeft
	ny = 0
	if base.B2i32(ay == ny)|base.B2i32(e == ay) != 0 {
		goto gH
	}
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(ay-1))))
	if zr != 10 {
		goto bj
	}
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(ay-2))))
	if zs != 13 {
		goto bj
	}
	f3 = 1
gI:
	nz = e
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	az = Fn6152(m, nz, 8550243)
	a = m.M
	b = m.StepsLeft
	nA = 0
	if base.B2i32(az == nA)|base.B2i32(e == az) != 0 {
		goto gK
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	if zt != 10 {
		goto bk
	}
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(az-2))))
	if zu != 13 {
		goto bk
	}
	nB = 1
gL:
	if nB != 0 {
		goto gM
	}
	f4 = f3
gN:
	nC = e
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aA = Fn6152(m, nC, 8550325)
	a = m.M
	b = m.StepsLeft
	nD = 0
	if base.B2i32(aA == nD)|base.B2i32(e == aA) != 0 {
		goto gP
	}
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(aA-1))))
	if zv != 10 {
		goto bl
	}
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(aA-2))))
	if zw != 13 {
		goto bl
	}
	nE = 1
gQ:
	if nE != 0 {
		goto gR
	}
	f5 = f4
gS:
	nF = e
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aB = Fn6152(m, nF, 8550279)
	a = m.M
	b = m.StepsLeft
	nG = 0
	if base.B2i32(aB == nG)|base.B2i32(e == aB) != 0 {
		goto gU
	}
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(aB-1))))
	if zx != 10 {
		goto bm
	}
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(aB-2))))
	if zy != 13 {
		goto bm
	}
	nH = 1
gV:
	if nH != 0 {
		goto gW
	}
	f6 = f5
gX:
	nI = e
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aC = Fn6152(m, nI, 8550331)
	a = m.M
	b = m.StepsLeft
	nJ = 0
	if base.B2i32(aC == nJ)|base.B2i32(e == aC) != 0 {
		goto gZ
	}
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(aC-1))))
	if zz != 10 {
		goto bn
	}
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(aC-2))))
	if zA != 13 {
		goto bn
	}
	nK = 1
g0:
	if nK != 0 {
		goto g1
	}
	f7 = f6
g2:
	nL = e
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aD = Fn6152(m, nL, 8550382)
	a = m.M
	b = m.StepsLeft
	nM = 0
	if base.B2i32(aD == nM)|base.B2i32(e == aD) != 0 {
		goto g4
	}
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(aD-1))))
	if zB != 10 {
		goto bo
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(aD-2))))
	if zC != 13 {
		goto bo
	}
	nN = 1
g5:
	if nN != 0 {
		goto g6
	}
	f8 = f7
g7:
	nO = e
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aE = Fn6152(m, nO, 8550261)
	a = m.M
	b = m.StepsLeft
	nP = 0
	if base.B2i32(aE == nP)|base.B2i32(e == aE) != 0 {
		goto g9
	}
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(aE-1))))
	if zD != 10 {
		goto bp
	}
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(aE-2))))
	if zE != 13 {
		goto bp
	}
	nQ = 1
ha:
	if nQ != 0 {
		goto hb
	}
	S = f8
hc:
	if eT&a4 == 0 {
		t = s
		C = S
		G = A
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn6152(m, e, 8550273)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		t = s
		C = S
		G = A
		goto c
	}
	if aF != e {
		goto hd
	}
he:
	nR = aF - s + A
	bt = aF
	de = nR - 16
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bt) <= uint32(e) {
		goto bq
	}
	nS = bt - 1
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(nS))))
	if base.B2i32(nT != 32)&base.B2i32(nT != 9) != 0 {
		goto bq
	}
	bt = nS
	de = de - 1
	goto hf
ef:
	np = *(*int32)(unsafe.Add(a, uint32(bo)))
	zb = *(*int32)(unsafe.Add(a, uint32(np)+12))
	if zb == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	zc = Fn1161(m, np, 3)
	a = m.M
	b = m.StepsLeft
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	j = zc
	goto d
eg:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(bo)))
	yV = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	yW = *(*int32)(unsafe.Add(a, uint32(fR)+16))
	yX = *(*int32)(unsafe.Add(a, uint32(fR)+20))
	c6 = yW
	fS = yX
	P = 0
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fS != 0 {
		goto hh
	}
	if P == 0 {
		goto hi
	}
	fW = 0
	y6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*uint8)(unsafe.Add(a, uint32(P+y6)+16)) = uint8(fW)
	nn = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if nn == fW {
		j = fW
		goto d
	}
	m.StepsLeft = b - 1
	c9 = Fn1161(m, nn, 3)
	a = m.M
	b = m.StepsLeft
	y7 = m.ExcPending
	if y7 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if bp == 0 {
		j = c9
		goto d
	}
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	if y8&64 != 0 {
		j = c9
		goto d
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	no = y9 - 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = no
	if no != 0 {
		j = c9
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, bp)
	a = m.M
	b = m.StepsLeft
	za = m.ExcPending
	if za != 0 {
		goto a
	}
	j = c9
	goto d
hh:
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(c6+8))))
	if yY == 6 {
		goto hj
	}
	nm = P
hk:
	c6 = c6 + (yV<<1&8 ^ 24)
	fS = fS - 1
	P = nm
	goto hg
hj:
	nb = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(nb)+12))
	if P != 0 {
		goto hl
	}
	fU = c7
hm:
	m.StepsLeft = b - 1
	Fn4634(m, c+256, fU)
	a = m.M
	b = m.StepsLeft
	y0 = m.ExcPending
	if y0 != 0 {
		goto a
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+256))
	y1 = *(*int32)(unsafe.Add(a, uint32(nd)+12))
	c8 = fU
	ne = nd
	nf = y1
hn:
	if c7 != 0 {
		goto ho
	}
hp:
	nh = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(nh)+12)) = c8
	fV = c8 + 2
	y2 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if uint32(y2) <= uint32(fV) {
		goto hq
	}
	nj = nh
	nk = c8
hr:
	y5 = 2573
	*(*uint16)(unsafe.Add(a, uint32(nk+nj)+16)) = uint16(y5)
	nl = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(nl)+12)) = fV
	nm = nl
	goto hk
hl:
	nc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fT = nc + c7
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if uint32(fT) < uint32(yZ) {
		c8 = fT
		ne = P
		nf = nc
		goto hn
	}
	fU = fT
	goto hm
ho:
	ng = 16
	base.MemoryCopy(m, ne+nf+ng, nb+ng, c7)
	goto hp
hq:
	m.StepsLeft = b - 1
	Fn4634(m, c+256, fV)
	a = m.M
	b = m.StepsLeft
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c)+256))
	y4 = *(*int32)(unsafe.Add(a, uint32(ni)+12))
	nj = ni
	nk = y4
	goto hr
hi:
	j = 0
	goto d
c:
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if zP&64 != 0 {
		goto br
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(t)))
	oc = zQ - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = oc
	if oc != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn4610(m, t)
	a = m.M
	b = m.StepsLeft
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
br:
	if C&4 != 0 {
		p = C
		n = G
		goto w
	}
	aa = C
	ab = G
	goto af
gx:
	nr = 0
	t = j
	C = nr
	G = nr
	goto c
gy:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	bq = Fn4609(m, aw&-8+24)
	a = m.M
	b = m.StepsLeft
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bq))) = 94489280513
	ns = bq + 16
	if aw != 0 {
		goto hs
	}
ht:
	zh = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+ns))) = uint8(zh)
	fY = aw
	s = bq
	goto bi
hs:
	base.MemoryCopy(m, ns, fX, aw)
	goto ht
gz:
	zi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fY = zi
	s = j
	goto bi
gA:
	base.MemoryCopy(m, nu, fX, ax)
	goto gB
gD:
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(zl)+uint32(_consts[131]))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(zm)
	bs = bs + 1
	goto gC
gE:
	m.StepsLeft = b - 1
	Q = Fn6152(m, e, 8550331)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto H
	}
	if e != Q {
		goto hu
	}
hv:
	fZ = A + (Q - e)
	m.StepsLeft = b - 1
	da = Fn6135(m, Q, 10)
	a = m.M
	b = m.StepsLeft
	if da != 0 {
		goto hw
	}
	nv = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(nv)
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(nv)
H:
	m.StepsLeft = b - 1
	R = Fn6152(m, e, 8550382)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto I
	}
	if e != R {
		goto hx
	}
hy:
	f1 = A + (R - e)
	m.StepsLeft = b - 1
	dc = Fn6135(m, R, 10)
	a = m.M
	b = m.StepsLeft
	if dc != 0 {
		goto hz
	}
	nw = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(nw)
	*(*uint8)(unsafe.Add(a, uint32(f1))) = uint8(nw)
I:
	goto gF
hu:
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(Q-1))))
	if zn != 10 {
		goto H
	}
	goto hv
hw:
	m.StepsLeft = b - 1
	db = Fn6144(m, da)
	a = m.M
	b = m.StepsLeft
	f0 = 0
	zo = base.B2i32(db == f0)
	if zo == f0 {
		goto hA
	}
hB:
	if db == f0 {
		goto H
	}
	base.MemoryCopy(m, fZ, fZ+(da-Q)+1, db)
	goto H
hA:
	base.MemoryCopy(m, Q, da+1, db)
	goto hB
hx:
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(R-1))))
	if zp != 10 {
		goto I
	}
	goto hy
hz:
	m.StepsLeft = b - 1
	dd = Fn6144(m, dc)
	a = m.M
	b = m.StepsLeft
	f2 = 0
	zq = base.B2i32(dd == f2)
	if zq == f2 {
		goto hC
	}
hD:
	if dd == f2 {
		goto I
	}
	base.MemoryCopy(m, f1, f1+(dc-R)+1, dd)
	goto I
hC:
	base.MemoryCopy(m, R, dc+1, dd)
	goto hD
bj:
	nx = ay + 1
	goto gG
gH:
	f3 = base.B2i32(ay != ny)
	goto gI
bk:
	nz = az + 1
	goto gJ
gK:
	nB = base.B2i32(az != nA)
	goto gL
gM:
	f4 = f3 | 2
	goto gN
bl:
	nC = aA + 1
	goto gO
gP:
	nE = base.B2i32(aA != nD)
	goto gQ
gR:
	f5 = f4 | 8
	goto gS
bm:
	nF = aB + 1
	goto gT
gU:
	nH = base.B2i32(aB != nG)
	goto gV
gW:
	f6 = f5 | 4
	goto gX
bn:
	nI = aC + 1
	goto gY
gZ:
	nK = base.B2i32(aC != nJ)
	goto g0
g1:
	f7 = f6 | 16
	goto g2
bo:
	nL = aD + 1
	goto g3
g4:
	nN = base.B2i32(aD != nM)
	goto g5
g6:
	f8 = f7 | 32
	goto g7
bp:
	nO = aE + 1
	goto g8
g9:
	nQ = base.B2i32(aE != nP)
	goto ha
hb:
	S = f8 | 64
	goto hc
hd:
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(aF-1))))
	if zF != 10 {
		t = s
		C = S
		G = A
		goto c
	}
	goto he
hE:
	df = aF + 20
	f9 = nR + 4
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	switch ga - 10 {
	case 0, 3:
		goto bs
	case 1, 2:
		goto hG
	default:
	}
	if ga == 0 {
		goto bs
	}
hG:
	nU = 1
	df = df + nU
	f9 = f9 + nU
	goto hF
bq:
	goto hE
hH:
	B = df
	gb = f9
	nV = ga
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nW = nV & 255
	switch nW - 10 {
	case 0, 3:
		goto hJ
	case 1, 2:
		goto hK
	default:
	}
	if nW == 0 {
		goto hL
	}
hK:
	if B&3 == 0 {
		aG = B
		goto J
	}
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if zH == 0 {
		goto hM
	}
	dg = B + 1
	if dg&3 == 0 {
		aG = dg
		goto J
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if zI == 0 {
		bu = dg
		goto K
	}
	dh = B + 2
	if dh&3 == 0 {
		aG = dh
		goto J
	}
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if zJ == 0 {
		bu = dh
		goto K
	}
	nZ = 3
	di = B + nZ
	if di&nZ == 0 {
		aG = di
		goto J
	}
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if zK == 0 {
		bu = di
		goto K
	}
	gc = B + 4
	if gc&3 != 0 {
		bu = gc
		goto K
	}
	aG = gc
J:
	n0 = aG - 5
	n1 = aG - 4
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = 4
	n3 = n0 + n2
	gd = n1 + n2
	n4 = *(*int32)(unsafe.Add(a, uint32(gd)))
	n5 = -2139062144
	if (16843008-n4|n4)&n5 == n5 {
		n0 = n3
		n1 = gd
		goto hN
	}
	n6 = n3
	ge = gd
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = 1
	n8 = n6 + n7
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if zL != 0 {
		n6 = n8
		ge = ge + n7
		goto hO
	}
	bu = n8
K:
	n9 = bu - B
hP:
	oa = n9 + 1
	if oa == 0 {
		t = s
		C = S
		G = A
		goto c
	}
	base.MemoryCopy(m, de, gb, oa)
	t = s
	C = S
	G = A
	goto c
bs:
	goto hH
hL:
	if bt != e {
		goto hQ
	}
	m.StepsLeft = b - 1
	Fn4610(m, A)
	a = m.M
	b = m.StepsLeft
	zO = m.ExcPending
	if zO != 0 {
		goto a
	}
	t = s
	C = S
	G = 0
	goto c
hJ:
	nX = 1
	nY = B + nX
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(nY))))
	B = nY
	gb = gb + nX
	nV = zG
	goto hI
hM:
	n9 = 0
	goto hP
hQ:
	gf = bt
	gg = de
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gf) <= uint32(e) {
		goto hS
	}
	ob = gf - 1
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(ob))))
	switch zM - 10 {
	case 0, 3:
		goto hT
	default:
	}
hS:
	zN = 0
	*(*uint8)(unsafe.Add(a, uint32(gg))) = uint8(zN)
	t = s
	C = S
	G = A
	goto c
hT:
	gf = ob
	gg = gg - 1
	goto hR
eh:
	oh = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	gi = oh + dj
	zV = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if uint32(gi) < uint32(zV) {
		gk = gi
		oj = gh
		ok = oh
		goto ej
	}
	gj = gi
	goto ei
ek:
	ol = 16
	base.MemoryCopy(m, oj+ok+ol, og+ol, dj)
	goto el
em:
	m.StepsLeft = b - 1
	Fn4634(m, c+256, bv)
	a = m.M
	b = m.StepsLeft
	zZ = m.ExcPending
	if zZ != 0 {
		goto a
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	on = z0
	goto en
eo:
	op = gl + 16
	z2 = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	m.StepsLeft = b - 1
	z3 = Fn195(m, op, op, z2)
	a = m.M
	b = m.StepsLeft
	oq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(oq)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if gm != 0 {
		goto hU
	}
	gp = dk
hV:
	m.StepsLeft = b - 1
	Fn4634(m, c+256, gp)
	a = m.M
	b = m.StepsLeft
	z5 = m.ExcPending
	if z5 != 0 {
		goto a
	}
	os = *(*int32)(unsafe.Add(a, uint32(c)+256))
	z6 = *(*int32)(unsafe.Add(a, uint32(os)+12))
	gq = gp
	ot = os
	ou = z6
hW:
	if dk != 0 {
		goto hX
	}
hY:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(ow)+12)) = gq
	ox = gq
	oy = ow
	goto ep
hU:
	or = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	gn = or + dk
	z4 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if uint32(gn) < uint32(z4) {
		gq = gn
		ot = gm
		ou = or
		goto hW
	}
	gp = gn
	goto hV
hX:
	ov = 16
	base.MemoryCopy(m, ot+ou+ov, oq+ov, dk)
	goto hY
eq:
	bx = u
	goto aP
aQ:
	m.StepsLeft = b - 1
	ac = Fn4609(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	Ac = m.ExcPending
	if Ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = 94489280513
	oz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(H) < uint32(oz) {
		goto hZ
	}
	oA = oz
h0:
	oB = oA + 1
	if oB != 0 {
		goto h1
	}
h2:
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if Ad&64 != 0 {
		gs = ac
		gt = H
		goto aR
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Ae - 1
	Af = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gs = ac
	gt = Af
	goto aR
hZ:
	oA = H
	goto h0
h1:
	oC = 16
	base.MemoryCopy(m, ac+oC, u+oC, oB)
	goto h2
er:
	gw = 21
	goto et
eu:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, bz)
	a = m.M
	b = m.StepsLeft
	Al = m.ExcPending
	if Al != 0 {
		goto a
	}
	oI = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Am = *(*int32)(unsafe.Add(a, uint32(oI)+12))
	oJ = oI
	oK = Am
	goto ev
ew:
	oL = 16
	base.MemoryCopy(m, oJ+oK+oL, by+oL, gy)
	goto ex
ey:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, gz)
	a = m.M
	b = m.StepsLeft
	Ao = m.ExcPending
	if Ao != 0 {
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Ap = *(*int32)(unsafe.Add(a, uint32(oN)+12))
	oO = oN
	oP = Ap
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn6156(m, by)
	a = m.M
	b = m.StepsLeft
	p = aa
	n = ab
	goto w
eB:
	gC = 6
	goto eD
eE:
	dr = 0
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, bC)
	a = m.M
	b = m.StepsLeft
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	AJ = *(*int32)(unsafe.Add(a, uint32(o7)+12))
	o8 = AJ
	o9 = o7
	goto eJ
eK:
	base.MemoryCopy(m, o8+o9+16, I, dr)
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, gG)
	a = m.M
	b = m.StepsLeft
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	AM = *(*int32)(unsafe.Add(a, uint32(pb)+12))
	pc = pb
	pd = AM
	goto eN
eO:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if gH == 0 {
		goto h3
	}
	pe = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	gI = pe + 6
	AP = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(gI) < uint32(AP) {
		ds = gI
		pg = gH
		ph = pe
		goto h4
	}
	gJ = gI
h5:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, gJ)
	a = m.M
	b = m.StepsLeft
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	pf = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	AR = *(*int32)(unsafe.Add(a, uint32(pf)+12))
	ds = gJ
	pg = pf
	ph = AR
h4:
	pi = pg + ph
	AS = int32(*(*uint16)(unsafe.Add(a, _consts[151])))
	*(*uint16)(unsafe.Add(a, uint32(pi)+20)) = uint16(AS)
	AT = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(pi)+16)) = AT
	pj = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(pj)+12)) = ds
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = bD + 16
	if bE&3 == 0 {
		aI = bE
		goto L
	}
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if AU == 0 {
		goto h6
	}
	dt = bD + 17
	if dt&3 == 0 {
		aI = dt
		goto L
	}
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if AV == 0 {
		bF = dt
		goto M
	}
	du = bD + 18
	if du&3 == 0 {
		aI = du
		goto L
	}
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if AW == 0 {
		bF = du
		goto M
	}
	dv = bD + 19
	if dv&3 == 0 {
		aI = dv
		goto L
	}
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if AX == 0 {
		bF = dv
		goto M
	}
	gK = bD + 20
	if gK&3 != 0 {
		bF = gK
		goto M
	}
	aI = gK
L:
	pk = aI - 5
	pl = aI - 4
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = 4
	pn = pk + pm
	gL = pl + pm
	po = *(*int32)(unsafe.Add(a, uint32(gL)))
	pp = -2139062144
	if (16843008-po|po)&pp == pp {
		pk = pn
		pl = gL
		goto h7
	}
	pq = pn
	gM = gL
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = 1
	ps = pq + pr
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if AY != 0 {
		pq = ps
		gM = gM + pr
		goto h8
	}
	bF = ps
M:
	dw = bF - bE
h9:
	dx = dw + ds
	AZ = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(AZ) <= uint32(dx) {
		goto ia
	}
	pu = ds
	pv = pj
ib:
	if dw != 0 {
		goto ic
	}
id:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a4 != 0 {
		goto ie
	}
	if base.B2i32(dy == 0)|base.B2i32(dy == 80) != 0 {
		bH = bG
		goto al
	}
ig:
	dz = dx + 1
	A2 = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(A2) <= uint32(dz) {
		goto ih
	}
	pw = bG
ii:
	A5 = 58
	*(*uint8)(unsafe.Add(a, uint32(pw+dz+15))) = uint8(A5)
	gN = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(gN)+12)) = dz
	A6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	px = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+287)) = uint8(px)
	dA = A6
	gO = px
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = 10
	pz = base.I32_div_u_s(dA, py)
	A7 = dA - pz*py | 48
	*(*uint8)(unsafe.Add(a, uint32(gO+c+286))) = uint8(A7)
	dB = gO - 1
	if 9 < uint32(dA) {
		dA = pz
		gO = dB
		goto ij
	}
	pA = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	gP = pA - dB
	A8 = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(A8) <= uint32(gP) {
		goto ik
	}
	pC = pA
	pD = gN
il:
	pE = 0 - dB
	if pE != 0 {
		goto im
	}
in:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(pF)+12)) = gP
	bH = pF
al:
	pG = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	gQ = pG + 2
	Bb = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(Bb) <= uint32(gQ) {
		goto io
	}
	pI = bH
	pJ = pG
ip:
	Be = 2573
	*(*uint16)(unsafe.Add(a, uint32(pI+pJ)+16)) = uint16(Be)
	Bf = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(Bf)+12)) = gQ
	goto eP
h3:
	gJ = 6
	goto h5
h6:
	dw = 0
	goto h9
ia:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, dx)
	a = m.M
	b = m.StepsLeft
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	A1 = *(*int32)(unsafe.Add(a, uint32(pt)+12))
	pu = A1
	pv = pt
	goto ib
ic:
	base.MemoryCopy(m, pu+pv+16, bE, dw)
	goto id
ie:
	if dy == 0 {
		bH = bG
		goto al
	}
	if dy != 443 {
		goto ig
	}
	bH = bG
	goto al
ih:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, dz)
	a = m.M
	b = m.StepsLeft
	A3 = m.ExcPending
	if A3 != 0 {
		goto a
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	pw = A4
	goto ii
ik:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, gP)
	a = m.M
	b = m.StepsLeft
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Ba = *(*int32)(unsafe.Add(a, uint32(pB)+12))
	pC = Ba
	pD = pB
	goto il
im:
	base.MemoryCopy(m, pC+pD+16, dB+c+287, pE)
	goto in
io:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, gQ)
	a = m.M
	b = m.StepsLeft
	Bc = m.ExcPending
	if Bc != 0 {
		goto a
	}
	pH = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Bd = *(*int32)(unsafe.Add(a, uint32(pH)+12))
	pI = pH
	pJ = Bd
	goto ip
eQ:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if gR == 0 {
		goto iq
	}
	pK = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	gS = pK + 19
	Bg = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(gS) < uint32(Bg) {
		gU = gR
		pM = gS
		pN = pK
		goto ir
	}
	gT = gS
is:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, gT)
	a = m.M
	b = m.StepsLeft
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Bi = *(*int32)(unsafe.Add(a, uint32(pL)+12))
	gU = pL
	pM = gT
	pN = Bi
ir:
	*(*int32)(unsafe.Add(a, uint32(gU)+12)) = pM
	gV = gU + pN
	Bj = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(gV)+31)) = Bj
	Gc = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(gV)+24)) = Gc
	Gd = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(gV)+16)) = Gd
	goto eR
iq:
	gT = 19
	goto is
ah:
	Br = *(*int32)(unsafe.Add(a, _consts[156]))
	v = Br
	goto eU
eS:
	dC = 0
	goto eT
eV:
	gZ = 0
	goto eY
eZ:
	Bz = 0
	*(*uint8)(unsafe.Add(a, uint32(aK+dG))) = uint8(Bz)
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if g0 != 0 {
		goto it
	}
	g2 = aK
iu:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, g2)
	a = m.M
	b = m.StepsLeft
	BB = m.ExcPending
	if BB != 0 {
		goto a
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	BC = *(*int32)(unsafe.Add(a, uint32(p3)+12))
	p4 = g2
	p5 = p3
	p6 = BC
iv:
	if aK != 0 {
		goto iw
	}
ix:
	BD = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(BD)+12)) = p4
	goto e0
it:
	p2 = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	g1 = p2 + aK
	BA = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(g1) < uint32(BA) {
		p4 = g1
		p5 = g0
		p6 = p2
		goto iv
	}
	g2 = g1
	goto iu
iw:
	base.MemoryCopy(m, p5+p6+16, dG, aK)
	goto ix
e1:
	g3 = 0
	if k&(base.B2i32(p&16 == g3)&base.B2i32(p8 != g3)) == g3 {
		goto N
	}
	p9 = 8446967
	qa = 8403301
	BG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	BH = Fn6144(m, p9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qb = Fn4426(m, BG, p9, BH)
	a = m.M
	b = m.StepsLeft
	if qb == 0 {
		goto iy
	}
	BI = *(*int32)(unsafe.Add(a, uint32(qb)))
	m.StepsLeft = b - 1
	BJ = Fn6144(m, qa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	BK = Fn4426(m, BI, qa, BJ)
	a = m.M
	b = m.StepsLeft
	bJ = BK
iz:
	if bJ == 0 {
		goto N
	}
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if BL != 6 {
		goto N
	}
	BM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	BN = *(*int32)(unsafe.Add(a, uint32(BM)+12))
	if BN == 0 {
		goto N
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if g4 == 0 {
		goto iA
	}
	qc = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	g5 = qc + 16
	BO = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(g5) < uint32(BO) {
		qe = qc
		qf = g5
		bK = g4
		goto iB
	}
	g6 = g5
iC:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, g6)
	a = m.M
	b = m.StepsLeft
	BP = m.ExcPending
	if BP != 0 {
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	BQ = *(*int32)(unsafe.Add(a, uint32(qd)+12))
	qe = BQ
	qf = g6
	bK = qd
iB:
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = qf
	qg = 0
	qh = qe + bK
	Ge = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(qh)+24)) = Ge
	Gf = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(qh)+16)) = Gf
	BR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+287)) = uint8(qg)
	dH = BS
	g7 = qg
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qi = 10
	qj = base.I32_div_u_s(dH, qi)
	BT = dH - qj*qi | 48
	*(*uint8)(unsafe.Add(a, uint32(g7+c+286))) = uint8(BT)
	dI = g7 - 1
	if 9 < uint32(dH) {
		dH = qj
		g7 = dI
		goto iD
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = qk - dI
	BU = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(BU) <= uint32(bL) {
		goto iE
	}
	qm = qk
	qn = bK
iF:
	qo = 0 - dI
	if qo != 0 {
		goto iG
	}
iH:
	qp = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(qp)+12)) = bL
	g8 = bL + 2
	BX = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(BX) <= uint32(g8) {
		goto iI
	}
	qr = qp
	qs = bL
iJ:
	B0 = 2573
	*(*uint16)(unsafe.Add(a, uint32(qr+qs)+16)) = uint16(B0)
	qt = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(qt)+12)) = g8
	dJ = qt
	qu = p | 16
iK:
	if n&3 == 0 {
		aL = n
		goto O
	}
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B2 == 0 {
		goto iL
	}
	dK = n + 1
	if dK&3 == 0 {
		aL = dK
		goto O
	}
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if B3 == 0 {
		bM = dK
		goto P
	}
	dL = n + 2
	if dL&3 == 0 {
		aL = dL
		goto O
	}
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if B4 == 0 {
		bM = dL
		goto P
	}
	qv = 3
	dM = n + qv
	if dM&qv == 0 {
		aL = dM
		goto O
	}
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if B5 == 0 {
		bM = dM
		goto P
	}
	g9 = n + 4
	if g9&3 != 0 {
		bM = g9
		goto P
	}
	aL = g9
O:
	qw = aL - 5
	qx = aL - 4
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = 4
	qz = qw + qy
	ha = qx + qy
	qA = *(*int32)(unsafe.Add(a, uint32(ha)))
	qB = -2139062144
	if (16843008-qA|qA)&qB == qB {
		qw = qz
		qx = ha
		goto iM
	}
	qC = qz
	hb = ha
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = 1
	qE = qC + qD
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	if B6 != 0 {
		qC = qE
		hb = hb + qD
		goto iN
	}
	bM = qE
P:
	bN = bM - n
iO:
	if dJ != 0 {
		goto iP
	}
	hd = bN
iQ:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, hd)
	a = m.M
	b = m.StepsLeft
	B8 = m.ExcPending
	if B8 != 0 {
		goto a
	}
	qG = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	B9 = *(*int32)(unsafe.Add(a, uint32(qG)+12))
	dN = hd
	qH = qG
	qI = B9
iR:
	if bN != 0 {
		goto iS
	}
iT:
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(qJ)+12)) = dN
	he = dN + 2
	Ca = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(Ca) <= uint32(he) {
		goto iU
	}
	qL = qJ
	qM = dN
iV:
	Cd = 2573
	*(*uint16)(unsafe.Add(a, uint32(qM+qL)+16)) = uint16(Cd)
	Ce = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(Ce)+12)) = he
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	Cf = m.ExcPending
	if Cf != 0 {
		goto a
	}
	hf = qu
	goto e2
N:
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	dJ = B1
	qu = p
	goto iK
iy:
	bJ = 0
	goto iz
iA:
	g6 = 16
	goto iC
iE:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, bL)
	a = m.M
	b = m.StepsLeft
	BV = m.ExcPending
	if BV != 0 {
		goto a
	}
	ql = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	BW = *(*int32)(unsafe.Add(a, uint32(ql)+12))
	qm = BW
	qn = ql
	goto iF
iG:
	base.MemoryCopy(m, qm+qn+16, dI+c+287, qo)
	goto iH
iI:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, g8)
	a = m.M
	b = m.StepsLeft
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	BZ = *(*int32)(unsafe.Add(a, uint32(qq)+12))
	qr = qq
	qs = BZ
	goto iJ
iL:
	bN = 0
	goto iO
iP:
	qF = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	hc = qF + bN
	B7 = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(hc) < uint32(B7) {
		dN = hc
		qH = dJ
		qI = qF
		goto iR
	}
	hd = hc
	goto iQ
iS:
	base.MemoryCopy(m, qH+qI+16, n, bN)
	goto iT
iU:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, he)
	a = m.M
	b = m.StepsLeft
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	qK = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Cc = *(*int32)(unsafe.Add(a, uint32(qK)+12))
	qL = qK
	qM = Cc
	goto iV
B:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	if hq == 0 {
		goto iW
	}
	rp = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	hr = rp + 2
	CN = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(hr) < uint32(CN) {
		rr = hr
		rs = rp
		rt = hq
		goto iX
	}
	hs = hr
iY:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, hs)
	a = m.M
	b = m.StepsLeft
	CO = m.ExcPending
	if CO != 0 {
		goto a
	}
	rq = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	CP = *(*int32)(unsafe.Add(a, uint32(rq)+12))
	rr = hs
	rs = CP
	rt = rq
iX:
	CQ = 2573
	*(*uint16)(unsafe.Add(a, uint32(rs+rt)+16)) = uint16(CQ)
	dU = rr
	goto aV
e3:
	aM = 0
	goto e4
e5:
	if dO != 0 {
		goto iZ
	}
	hh = qR
i0:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, hh)
	a = m.M
	b = m.StepsLeft
	Cp = m.ExcPending
	if Cp != 0 {
		goto a
	}
	qT = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Cq = *(*int32)(unsafe.Add(a, uint32(qT)+12))
	qU = hh
	qV = Cq
	bO = qT
i1:
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = qU
	qW = 0
	qX = qV + bO
	Gg = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(qX)+24)) = Gg
	Gh = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(qX)+16)) = Gh
	Cr = *(*int32)(unsafe.Add(a, uint32(aM)))
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+287)) = uint8(qW)
	dP = Cs
	hi = qW
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qY = 10
	qZ = base.I32_div_u_s(dP, qY)
	Ct = dP - qZ*qY | 48
	*(*uint8)(unsafe.Add(a, uint32(hi+c+286))) = uint8(Ct)
	dQ = hi - 1
	if 9 < uint32(dP) {
		dP = qZ
		hi = dQ
		goto i2
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = q0 - dQ
	Cu = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(Cu) <= uint32(bP) {
		goto i3
	}
	q2 = q0
	q3 = bO
i4:
	q4 = 0 - dQ
	if q4 != 0 {
		goto i5
	}
i6:
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(q5)+12)) = bP
	hj = bP + 2
	Cx = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(Cx) <= uint32(hj) {
		goto i7
	}
	q7 = q5
	q8 = bP
i8:
	CA = 2573
	*(*uint16)(unsafe.Add(a, uint32(q7+q8)+16)) = uint16(CA)
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	*(*int32)(unsafe.Add(a, uint32(q9)+12)) = hj
	bQ = q9
	goto e6
iZ:
	qS = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	hg = qS + 16
	Co = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(hg) < uint32(Co) {
		qU = hg
		qV = qS
		bO = dO
		goto i1
	}
	hh = hg
	goto i0
i3:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, bP)
	a = m.M
	b = m.StepsLeft
	Cv = m.ExcPending
	if Cv != 0 {
		goto a
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Cw = *(*int32)(unsafe.Add(a, uint32(q1)+12))
	q2 = Cw
	q3 = q1
	goto i4
i5:
	base.MemoryCopy(m, q2+q3+16, dQ+c+287, q4)
	goto i6
i7:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, hj)
	a = m.M
	b = m.StepsLeft
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	Cz = *(*int32)(unsafe.Add(a, uint32(q6)+12))
	q7 = q6
	q8 = Cz
	goto i8
e7:
	if bQ == 0 {
		goto i9
	}
	ra = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	hk = ra + 49
	CB = *(*int32)(unsafe.Add(a, uint32(c)+1284))
	if uint32(hk) < uint32(CB) {
		rc = hk
		rd = ra
		hm = bQ
		goto ja
	}
	hl = hk
jb:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, hl)
	a = m.M
	b = m.StepsLeft
	CC = m.ExcPending
	if CC != 0 {
		goto a
	}
	rb = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	CD = *(*int32)(unsafe.Add(a, uint32(rb)+12))
	rc = hl
	rd = CD
	hm = rb
ja:
	base.MemoryCopy(m, rd+hm+16, int32(8581147), int32(49))
	*(*int32)(unsafe.Add(a, uint32(hm)+12)) = rc
	re = 0
	m.StepsLeft = b - 1
	Fn5906(m, re, 8, 8508287, re)
	a = m.M
	b = m.StepsLeft
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	CF = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	dR = CF
	goto e8
i9:
	hl = 49
	goto jb
e9:
	ho = 2
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn4634(m, c+1280, dT)
	a = m.M
	b = m.StepsLeft
	CL = m.ExcPending
	if CL != 0 {
		goto a
	}
	rl = *(*int32)(unsafe.Add(a, uint32(c)+1280))
	CM = *(*int32)(unsafe.Add(a, uint32(rl)+12))
	rm = CM
	rn = rl
	goto fd
iW:
	hs = 2
	goto iY
fe:
	m.StepsLeft = b - 1
	CU = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	CV = m.ExcPending
	if CV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l7))) = CU
	goto ff
aW:
	m.StepsLeft = b - 1
	ET = Fn2379(m, f, 3)
	a = m.M
	b = m.StepsLeft
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	s5 = 0
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8568813, s5)
	a = m.M
	b = m.StepsLeft
	EV = m.ExcPending
	if EV != 0 {
		goto a
	}
	aO = s5
	aP = D
	aQ = r
	goto j
fg:
	hu = rv | 9
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = hu + 1
	hv = int32(*(*int8)(unsafe.Add(a, uint32(hu))))
	rw = hv & 255
	if base.B2i32(rw == 32)|base.B2i32(4294967290 < uint32(hv-14)) != 0 {
		hu = dV
		goto jc
	}
	rx = 1
	switch rw - 43 {
	case 0:
		ry = rx
		goto bt
	default:
	case 2:
		goto jd
	}
	rz = dV - 1
	rA = hv
	rB = rx
je:
	rC = 0
	rD = rA - 48
	if uint32(rD) <= 9 {
		goto jf
	}
	hx = rC
jg:
	if rB != 0 {
		goto jh
	}
	rJ = hx
ji:
	dW = rJ
	goto fh
bt:
	C1 = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	rz = dV
	rA = C1
	rB = ry
	goto je
jd:
	ry = 0
	goto bt
jf:
	hw = rz + 1
	rE = rD
	rF = rC
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rG = 10
	rH = rF*rG - rE
	C2 = int32(*(*int8)(unsafe.Add(a, uint32(hw))))
	rI = C2 - 48
	if uint32(rI) < uint32(rG) {
		hw = hw + 1
		rE = rI
		rF = rH
		goto jj
	}
	hx = rH
	goto jg
jh:
	rJ = 0 - hx
	goto ji
fi:
	hy = 0
	goto fj
fm:
	if k == 0 {
		hN = dY
		goto aZ
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Dq == 0 {
		bU = dY
		hO = hA
		goto a0
	}
	sc = 0
	m.StepsLeft = b - 1
	Fn2384(m, l4, 10, 2, c+1312, 403, sc, sc)
	a = m.M
	b = m.StepsLeft
	Dr = m.ExcPending
	if Dr != 0 {
		goto a
	}
	hN = dY
	goto aZ
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Da = Fn2387(m, f)
	a = m.M
	b = m.StepsLeft
	Db = m.ExcPending
	if Db != 0 {
		goto a
	}
	if Da != 0 {
		goto bu
	}
	rN = c + 1312
	m.StepsLeft = b - 1
	Dc = Fn2394(m, f, rN, 127, c+252)
	a = m.M
	b = m.StepsLeft
	Dd = m.ExcPending
	if Dd != 0 {
		goto a
	}
	if Dc == 0 {
		goto bu
	}
	rO = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if uint32(rO) < 6 {
		goto ai
	}
	rP = 8554395
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(rN))))
	if rQ != 0 {
		goto jk
	}
	rU = rP
jl:
	hF = rU
	hG = 0
bv:
	m.StepsLeft = b - 1
	Dg = Fn6049(m, hG)
	a = m.M
	b = m.StepsLeft
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	m.StepsLeft = b - 1
	Di = Fn6049(m, Dh)
	a = m.M
	b = m.StepsLeft
	if Dg-Di != 0 {
		goto ai
	}
	hH = rO
jm:
	if uint32(hH) < 10 {
		sa = hH
		hM = 0
		goto fn
	}
	hI = c + 1312 | 9
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = hI + 1
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(hI))))
	rV = hJ & 255
	if base.B2i32(rV == 32)|base.B2i32(4294967290 < uint32(hJ-14)) != 0 {
		hI = dX
		goto jn
	}
	rW = 1
	switch rV - 43 {
	case 0:
		rX = rW
		goto bw
	default:
	case 2:
		goto jo
	}
	rY = dX - 1
	rZ = hJ
	r0 = rW
jp:
	r1 = 0
	r2 = rZ - 48
	if uint32(r2) <= 9 {
		goto jq
	}
	hL = r1
jr:
	if r0 != 0 {
		goto js
	}
	r8 = hL
jt:
	bT = r8
	goto fk
ju:
	Dj = *(*int32)(unsafe.Add(a, uint32(c)+252))
	hH = Dj
	goto jm
bu:
	goto ju
jk:
	hB = c + 1313
	bR = rP
	hC = 5
	bS = rQ
jv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	rR = 0
	if base.B2i32(hD == rR)|base.B2i32(hC == rR) != 0 {
		hF = bR
		hG = bS
		goto bv
	}
	if bS != hD {
		goto jw
	}
jx:
	hE = 1
	rS = bR + hE
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if rT != 0 {
		hB = hB + hE
		bR = rS
		hC = hC - hE
		bS = rT
		goto jv
	}
	rU = rS
	goto jl
jw:
	m.StepsLeft = b - 1
	De = Fn6049(m, bS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Df = Fn6049(m, hD)
	a = m.M
	b = m.StepsLeft
	if De != Df {
		hF = bR
		hG = bS
		goto bv
	}
	goto jx
bw:
	Dk = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	rY = dX
	rZ = Dk
	r0 = rX
	goto jp
jo:
	rX = 0
	goto bw
jq:
	hK = rY + 1
	r3 = r2
	r4 = r1
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = 10
	r6 = r4*r5 - r3
	Dl = int32(*(*int8)(unsafe.Add(a, uint32(hK))))
	r7 = Dl - 48
	if uint32(r7) < uint32(r5) {
		hK = hK + 1
		r3 = r7
		r4 = r6
		goto jy
	}
	hL = r6
	goto jr
js:
	r8 = 0 - hL
	goto jt
fl:
	bU = bT
	hO = 1
	goto a0
fo:
	Dn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1312)) = uint8(Dn)
	goto fp
a1:
	hQ = 0
	m.StepsLeft = b - 1
	Du = Fn2394(m, f, hQ, hQ, hQ)
	a = m.M
	b = m.StepsLeft
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, Du)
	a = m.M
	b = m.StepsLeft
	Dw = m.ExcPending
	if Dw != 0 {
		goto a
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(c)+252))
	T = Dx
	goto aj
fq:
	T = 0
	goto aj
fr:
	base.MemoryCopy(m, sf, c+1312, T)
	goto fs
bx:
	if hA&base.B2i32(fw < 2) != 0 {
		ag = U
		g = f
		ah = d
		aS = D
		aT = r
		goto k
	}
	so = 0
	sp = *(*int32)(unsafe.Add(a, uint32(c)+1460))
	if base.B2i32(k == so)|base.B2i32(sp == so) != 0 {
		goto by
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if D1 == 0 {
		goto by
	}
	d3 = 0
	m.StepsLeft = b - 1
	Fn2384(m, l4, 6, d3, sp, d3, d3, d3)
	a = m.M
	b = m.StepsLeft
	D2 = m.ExcPending
	if D2 != 0 {
		goto a
	}
by:
	m.StepsLeft = b - 1
	D3 = Fn2379(m, f, 3)
	a = m.M
	b = m.StepsLeft
	D4 = m.ExcPending
	if D4 != 0 {
		goto a
	}
	sq = *(*int32)(unsafe.Add(a, uint32(c)+1448))
	if sq != 0 {
		goto jz
	}
jA:
	h = *(*int32)(unsafe.Add(a, uint32(c)+1460))
	if h != 0 {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 1312
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8435260, c+16)
	a = m.M
	b = m.StepsLeft
	ES = m.ExcPending
	if ES != 0 {
		goto a
	}
	aO = U
	aP = D
	aQ = r
	goto j
jC:
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1457)))
	if D0 != 1 {
		ag = U
		g = f
		ah = d
		aS = D
		aT = r
		goto k
	}
	goto bx
bz:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+256))
	m.StepsLeft = b - 1
	bZ = Fn4609(m, bY&-8+24)
	a = m.M
	b = m.StepsLeft
	DY = m.ExcPending
	if DY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bZ))) = 94489280513
	sn = bZ + 16
	if bY != 0 {
		goto jD
	}
jE:
	DZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bY+sn))) = uint8(DZ)
	bW = l
	ad = bZ
	goto a2
jF:
	sl = c + 256
	DW = *(*int32)(unsafe.Add(a, uint32(sl)))
	ae = DW + l - 1
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if uint32(ae) < uint32(l) {
		goto jH
	}
	switch d1 - 9 {
	case 0:
		goto am
	case 1, 4:
		goto jI
	case 2, 3:
		goto jJ
	default:
	}
	if d1 == 32 {
		goto am
	}
jJ:
	d2 = ae + 1
bA:
	DX = 0
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(DX)
	*(*int32)(unsafe.Add(a, uint32(sl))) = d2 - l
	goto bz
ak:
	if d0 != 0 {
		goto jK
	}
jL:
	if hO&1 == 0 {
		goto jC
	}
	DU = *(*int32)(unsafe.Add(a, uint32(c)+1460))
	if DU == 0 {
		ag = U
		g = f
		ah = d
		aS = D
		aT = r
		goto k
	}
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1457)))
	if DV&1 != 0 {
		goto bx
	}
	ag = U
	g = f
	ah = d
	aS = D
	aT = r
	goto k
ft:
	m.StepsLeft = b - 1
	Fn4610(m, bW)
	a = m.M
	b = m.StepsLeft
	DF = m.ExcPending
	if DF != 0 {
		goto a
	}
	goto fu
bB:
	U = l
	d0 = 0
	goto ak
fy:
	if si == 0 {
		goto bz
	}
	goto bB
fw:
	if base.B2i32(hR != 32)&base.B2i32(hR != 9) != 0 {
		goto jF
	}
	m.StepsLeft = b - 1
	DP = Fn2379(m, f, 3)
	a = m.M
	b = m.StepsLeft
	DQ = m.ExcPending
	if DQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8568865, 0)
	a = m.M
	b = m.StepsLeft
	DR = m.ExcPending
	if DR != 0 {
		goto a
	}
	aO = l
	aP = D
	aQ = r
	goto j
a3:
	if ad == 0 {
		goto bB
	}
	si = 1
	goto fx
fv:
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if DH == 10 {
		goto a3
	}
	m.StepsLeft = b - 1
	DI = Fn2379(m, f, 3)
	a = m.M
	b = m.StepsLeft
	DJ = m.ExcPending
	if DJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8568925, 0)
	a = m.M
	b = m.StepsLeft
	DK = m.ExcPending
	if DK != 0 {
		goto a
	}
	aO = l
	aP = D
	aQ = r
	goto j
jK:
	sk = 0
	m.StepsLeft = b - 1
	DS = Fn1970(m, l0, f, l4, l3, d0, sk, sk, bU, l7, c+1448)
	a = m.M
	b = m.StepsLeft
	DT = m.ExcPending
	if DT != 0 {
		goto a
	}
	goto jL
am:
	bX = ae - 1
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bX) < uint32(l) {
		goto bC
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if base.B2i32(sm != 32)&base.B2i32(sm != 9) != 0 {
		goto bC
	}
	bX = bX - 1
	goto jM
jH:
	if base.B2i32(d1 == 9)|base.B2i32(d1 == 32) != 0 {
		goto am
	}
	d2 = ae + 1
	goto bA
jI:
	ae = ae - 1
	goto jG
jN:
	d2 = bX + 1
	goto bA
bC:
	goto jN
jD:
	base.MemoryCopy(m, sn, l, bY)
	goto jE
jz:
	m.StepsLeft = b - 1
	Fn539(m, sq)
	a = m.M
	b = m.StepsLeft
	D5 = m.ExcPending
	if D5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1448)) = 0
	goto jA
jB:
	sr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = sr
	if h&3 == sr {
		aN = h
		goto Q
	}
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D6 == 0 {
		goto jO
	}
	d4 = h + 1
	if d4&3 == 0 {
		aN = d4
		goto Q
	}
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if D7 == 0 {
		b0 = d4
		goto R
	}
	d5 = h + 2
	if d5&3 == 0 {
		aN = d5
		goto Q
	}
	D8 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if D8 == 0 {
		b0 = d5
		goto R
	}
	ss = 3
	d6 = h + ss
	if d6&ss == 0 {
		aN = d6
		goto Q
	}
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if D9 == 0 {
		b0 = d6
		goto R
	}
	hS = h + 4
	if hS&3 != 0 {
		b0 = hS
		goto R
	}
	aN = hS
Q:
	st = aN - 5
	su = aN - 4
jP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sv = 4
	sw = st + sv
	hT = su + sv
	sx = *(*int32)(unsafe.Add(a, uint32(hT)))
	sy = -2139062144
	if (16843008-sx|sx)&sy == sy {
		st = sw
		su = hT
		goto jP
	}
	sz = sw
	hU = hT
jQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = 1
	sB = sz + sA
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	if Ea != 0 {
		sz = sB
		hU = hU + sA
		goto jQ
	}
	b0 = sB
R:
	sC = b0 - h
jR:
	if 8 <= uint32(sC) {
		goto jS
	}
jT:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 0
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Ev != 47 {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1460)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = h
an:
	il = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a4 != 0 {
		goto jV
	}
	if il == 80 {
		goto bh
	}
jW:
	EN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	EO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = il
	EP = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = EP
	s4 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = EO + s4
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = EN + s4
	m.StepsLeft = b - 1
	EQ = Fn4526(m, c+256, 8426956, c+112)
	a = m.M
	b = m.StepsLeft
	ER = m.ExcPending
	if ER != 0 {
		goto a
	}
	goto bg
S:
	*(*int32)(unsafe.Add(a, uint32(c)+1460)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = h
	goto bd
jO:
	sC = 0
	goto jR
jS:
	sD = 8556274
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if sE != 0 {
		goto jX
	}
	sI = sD
jY:
	hZ = sI
	h0 = 0
bD:
	m.StepsLeft = b - 1
	Ed = Fn6049(m, h0)
	a = m.M
	b = m.StepsLeft
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	m.StepsLeft = b - 1
	Ef = Fn6049(m, Ee)
	a = m.M
	b = m.StepsLeft
	if Ed-Ef == 0 {
		goto S
	}
	sJ = 8556141
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if sK != 0 {
		goto jZ
	}
	sO = sJ
j0:
	h5 = sO
	h6 = 0
bE:
	m.StepsLeft = b - 1
	Ei = Fn6049(m, h6)
	a = m.M
	b = m.StepsLeft
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	m.StepsLeft = b - 1
	Ek = Fn6049(m, Ej)
	a = m.M
	b = m.StepsLeft
	if Ei-Ek == 0 {
		goto S
	}
	sP = 8556282
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if sQ != 0 {
		goto j1
	}
	sU = sP
j2:
	ib = sU
	ic = 0
bF:
	m.StepsLeft = b - 1
	En = Fn6049(m, ic)
	a = m.M
	b = m.StepsLeft
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	m.StepsLeft = b - 1
	Ep = Fn6049(m, Eo)
	a = m.M
	b = m.StepsLeft
	if En-Ep == 0 {
		goto S
	}
	sV = 8556150
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if sW != 0 {
		goto j3
	}
	s0 = sV
j4:
	ii = s0
	ij = 0
bG:
	m.StepsLeft = b - 1
	Es = Fn6049(m, ij)
	a = m.M
	b = m.StepsLeft
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	m.StepsLeft = b - 1
	Eu = Fn6049(m, Et)
	a = m.M
	b = m.StepsLeft
	if Es-Eu == 0 {
		goto S
	}
	goto jT
jX:
	hV = h + 1
	b1 = sD
	hW = 6
	b2 = sE
j5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	sF = 0
	if base.B2i32(hX == sF)|base.B2i32(hW == sF) != 0 {
		hZ = b1
		h0 = b2
		goto bD
	}
	if b2 != hX {
		goto j6
	}
j7:
	hY = 1
	sG = b1 + hY
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	if sH != 0 {
		hV = hV + hY
		b1 = sG
		hW = hW - hY
		b2 = sH
		goto j5
	}
	sI = sG
	goto jY
j6:
	m.StepsLeft = b - 1
	Eb = Fn6049(m, b2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ec = Fn6049(m, hX)
	a = m.M
	b = m.StepsLeft
	if Eb != Ec {
		hZ = b1
		h0 = b2
		goto bD
	}
	goto j7
jZ:
	h1 = h + 1
	b3 = sJ
	h2 = 7
	b4 = sK
j8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	sL = 0
	if base.B2i32(h3 == sL)|base.B2i32(h2 == sL) != 0 {
		h5 = b3
		h6 = b4
		goto bE
	}
	if b4 != h3 {
		goto j9
	}
ka:
	h4 = 1
	sM = b3 + h4
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if sN != 0 {
		h1 = h1 + h4
		b3 = sM
		h2 = h2 - h4
		b4 = sN
		goto j8
	}
	sO = sM
	goto j0
j9:
	m.StepsLeft = b - 1
	Eg = Fn6049(m, b4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Eh = Fn6049(m, h3)
	a = m.M
	b = m.StepsLeft
	if Eg != Eh {
		h5 = b3
		h6 = b4
		goto bE
	}
	goto ka
j1:
	h7 = h + 1
	b5 = sP
	h8 = 5
	b6 = sQ
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	sR = 0
	if base.B2i32(h9 == sR)|base.B2i32(h8 == sR) != 0 {
		ib = b5
		ic = b6
		goto bF
	}
	if b6 != h9 {
		goto kc
	}
kd:
	ia = 1
	sS = b5 + ia
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	if sT != 0 {
		h7 = h7 + ia
		b5 = sS
		h8 = h8 - ia
		b6 = sT
		goto kb
	}
	sU = sS
	goto j2
kc:
	m.StepsLeft = b - 1
	El = Fn6049(m, b6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Em = Fn6049(m, h9)
	a = m.M
	b = m.StepsLeft
	if El != Em {
		ib = b5
		ic = b6
		goto bF
	}
	goto kd
j3:
	id = h + 1
	b7 = sV
	ie = 6
	b8 = sW
ke:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	sX = 0
	if base.B2i32(ig == sX)|base.B2i32(ie == sX) != 0 {
		ii = b7
		ij = b8
		goto bG
	}
	if b8 != ig {
		goto kf
	}
kg:
	ih = 1
	sY = b7 + ih
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	if sZ != 0 {
		id = id + ih
		b7 = sY
		ie = ie - ih
		b8 = sZ
		goto ke
	}
	s0 = sY
	goto j4
kf:
	m.StepsLeft = b - 1
	Eq = Fn6049(m, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Er = Fn6049(m, ig)
	a = m.M
	b = m.StepsLeft
	if Eq != Er {
		ii = b7
		ij = b8
		goto bG
	}
	goto kg
jU:
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if Ew == 0 {
		goto bH
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if af == 0 {
		goto bH
	}
	d7 = af + 16
	m.StepsLeft = b - 1
	Ex = Fn6144(m, d7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s1 = Fn6132(m, d7, 47, Ex+1)
	a = m.M
	b = m.StepsLeft
	if s1 != 0 {
		ik = s1
		goto bI
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if Ey == 0 {
		goto kh
	}
	EE = 47
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(EE)
	ik = d7
bI:
	s3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ik)+1)) = uint8(s3)
	ca = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ca == s3 {
		goto ao
	}
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+16)))
	if EF != 47 {
		goto ao
	}
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+17)))
	if EG != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ca + 16
	m.StepsLeft = b - 1
	EH = Fn4526(m, c+252, 8426928, c+160)
	a = m.M
	b = m.StepsLeft
	EI = m.ExcPending
	if EI != 0 {
		goto a
	}
	goto an
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h
	m.StepsLeft = b - 1
	EL = Fn4526(m, c+252, 8427418, c+128)
	a = m.M
	b = m.StepsLeft
	EM = m.ExcPending
	if EM != 0 {
		goto a
	}
	goto an
kh:
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if Ez&64 != 0 {
		goto bJ
	}
	EA = *(*int32)(unsafe.Add(a, uint32(af)))
	s2 = EA - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = s2
	if s2 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn4610(m, af)
	a = m.M
	b = m.StepsLeft
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
bJ:
	m.StepsLeft = b - 1
	b9 = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	EC = m.ExcPending
	if EC != 0 {
		goto a
	}
	ED = 47
	*(*uint16)(unsafe.Add(a, uint32(b9)+16)) = uint16(ED)
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b9))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b9
	ik = b9 + 16
	goto bI
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ca + 16
	m.StepsLeft = b - 1
	EJ = Fn4526(m, c+252, 8427406, c+144)
	a = m.M
	b = m.StepsLeft
	EK = m.ExcPending
	if EK != 0 {
		goto a
	}
	goto an
jV:
	if il != 443 {
		goto jW
	}
	goto bh
fW:
	ti = 0
	goto fZ
f0:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cc
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8435284, c+32)
	a = m.M
	b = m.StepsLeft
	Fa = m.ExcPending
	if Fa != 0 {
		goto a
	}
	ch = s7
	goto E
ap:
	FD = *(*int32)(unsafe.Add(a, uint32(c)+256))
	tH = 2
	if uint32(bU-307) < uint32(tH) {
		goto ki
	}
	tI = tH
kj:
	m.StepsLeft = b - 1
	FE = Fn1966(m, l0, FD, l2, l3, l4, fw-1, tI, l7)
	a = m.M
	b = m.StepsLeft
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	ch = FE
	goto E
f1:
	ip = cc + 1
	cd = tj
	iq = 6
	ce = tk
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	tl = 0
	if base.B2i32(ir == tl)|base.B2i32(iq == tl) != 0 {
		it = cd
		iu = ce
		goto be
	}
	if ce != ir {
		goto kl
	}
km:
	is = 1
	tm = cd + is
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if tn != 0 {
		ip = ip + is
		cd = tm
		iq = iq - is
		ce = tn
		goto kk
	}
	to = tm
	goto f2
kl:
	m.StepsLeft = b - 1
	Fb = Fn6049(m, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fc = Fn6049(m, ir)
	a = m.M
	b = m.StepsLeft
	if Fb != Fc {
		it = cd
		iu = ce
		goto be
	}
	goto km
f3:
	tp = 8556141
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if tq != 0 {
		goto kn
	}
	tu = tp
ko:
	iz = tu
	iA = 0
bK:
	m.StepsLeft = b - 1
	Fi = Fn6049(m, iA)
	a = m.M
	b = m.StepsLeft
	Fj = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	m.StepsLeft = b - 1
	Fk = Fn6049(m, Fj)
	a = m.M
	b = m.StepsLeft
	if Fi-Fk == 0 {
		goto ap
	}
	goto f4
kn:
	iv = cc + 1
	cf = tp
	iw = 7
	cg = tq
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	tr = 0
	if base.B2i32(ix == tr)|base.B2i32(iw == tr) != 0 {
		iz = cf
		iA = cg
		goto bK
	}
	if cg != ix {
		goto kq
	}
kr:
	iy = 1
	ts = cf + iy
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	if tt != 0 {
		iv = iv + iy
		cf = ts
		iw = iw - iy
		cg = tt
		goto kp
	}
	tu = ts
	goto ko
kq:
	m.StepsLeft = b - 1
	Fg = Fn6049(m, cg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fh = Fn6049(m, ix)
	a = m.M
	b = m.StepsLeft
	if Fg != Fh {
		iz = cf
		iA = cg
		goto bK
	}
	goto kr
bf:
	iC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if iC == 0 {
		goto bL
	}
	tz = iC + 16
	Fr = *(*int32)(unsafe.Add(a, uint32(iC)+12))
	m.StepsLeft = b - 1
	Fs = Fn195(m, tz, tz, Fr)
	a = m.M
	b = m.StepsLeft
	Ft = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(Ft)+12)) = Fs
	tA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	tB = tA + 16
	Fu = *(*int32)(unsafe.Add(a, uint32(tA)+12))
	ec = tB
ks:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(tB+Fu) <= uint32(ec) {
		goto bL
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if base.B2i32(tC == 127)|base.B2i32(uint32(tC) < 32) == 0 {
		ec = ec + 1
		goto ks
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Fv
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8435284, c - -64)
	a = m.M
	b = m.StepsLeft
	Fw = m.ExcPending
	if Fw != 0 {
		goto a
	}
	ch = 0
	goto E
bL:
	iD = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if iD == 0 {
		goto ap
	}
	tD = iD + 16
	Fx = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	m.StepsLeft = b - 1
	Fy = Fn195(m, tD, tD, Fx)
	a = m.M
	b = m.StepsLeft
	Fz = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(Fz)+12)) = Fy
	tE = *(*int32)(unsafe.Add(a, uint32(w)+20))
	tF = tE + 16
	FA = *(*int32)(unsafe.Add(a, uint32(tE)+12))
	ed = tF
kt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(tF+FA) <= uint32(ed) {
		goto ap
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if base.B2i32(tG == 127)|base.B2i32(uint32(tG) < 32) == 0 {
		ed = ed + 1
		goto kt
	}
	FB = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = FB
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8435284, c+48)
	a = m.M
	b = m.StepsLeft
	FC = m.ExcPending
	if FC != 0 {
		goto a
	}
	ch = 0
	goto E
ki:
	tI = 6
	goto kj
fz:
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+4)))
	if FI&64 != 0 {
		goto bM
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	tJ = FJ - 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = tJ
	if tJ != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn4610(m, ci)
	a = m.M
	b = m.StepsLeft
	FK = m.ExcPending
	if FK != 0 {
		goto a
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = 0
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn4610(m, ag)
	a = m.M
	b = m.StepsLeft
	FL = m.ExcPending
	if FL != 0 {
		goto a
	}
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn4610(m, tK)
	a = m.M
	b = m.StepsLeft
	FM = m.ExcPending
	if FM != 0 {
		goto a
	}
	goto fE
fF:
	m.StepsLeft = b - 1
	Fn1902(m, ah)
	a = m.M
	b = m.StepsLeft
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
	goto fG
b5:
	m.StepsLeft = b - 1
	FU = Fn2388(m, g, 5, aT, 0)
	a = m.M
	b = m.StepsLeft
	FV = m.ExcPending
	if FV != 0 {
		goto a
	}
	goto b6
b7:
	ek = l2
	el = iF
	em = cj
	goto as
b8:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(tR)
	if tR == 0 {
		goto ku
	}
	tS = 14
	iG = g + 59
	ef = l2 + 1
	if base.B2i32(ef&3 == 0)|0 != 0 {
		V = ef
		ai = tS
		ck = 1
		aj = iG
		goto n
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(tT)
	if tT == 0 {
		aU = ef
		aV = tS
		aW = iG
		goto g
	}
	tU = 13
	iH = g + 60
	eg = l2 + 2
	if base.B2i32(eg&3 == 0)|0 != 0 {
		V = eg
		ai = tU
		ck = 1
		aj = iH
		goto n
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	*(*uint8)(unsafe.Add(a, uint32(iH))) = uint8(tV)
	if tV == 0 {
		aU = eg
		aV = tU
		aW = iH
		goto g
	}
	tW = 12
	tX = 3
	iI = g + 61
	eh = l2 + tX
	if base.B2i32(eh&tX == 0)|0 != 0 {
		V = eh
		ai = tW
		ck = 1
		aj = iI
		goto n
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	*(*uint8)(unsafe.Add(a, uint32(iI))) = uint8(tY)
	if tY == 0 {
		aU = eh
		aV = tW
		aW = iI
		goto g
	}
	V = l2 + 4
	ai = 11
	ck = 1
	aj = g + 62
	goto n
ku:
	aU = l2
	aV = iF
	aW = cj
	goto g
cb:
	m.StepsLeft = b - 1
	Fn542(m, g+8, t7)
	a = m.M
	b = m.StepsLeft
	F0 = m.ExcPending
	if F0 != 0 {
		goto a
	}
	goto at
	goto at
}
func Fn2152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, hL, w, cr, U, hM, cs, hN, hO, hP, ct, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, cu int32
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, cv, in, io, ip int32
	var iq, cw, ir, is, cx, it, iu, iv, iw, cy, ix, cz, iy, cA, iz, cB int32
	var iA, cC, cD, iB, cE, iC, iD, iE, iF, iG, iH, cF, iI, iJ, iK, iL int32
	var iM, iN, cG, iO, iP, iQ, iR, cH, iS, iT, iU, iV, iW, iX, cI, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, cJ, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, cK, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int32
	var cL, jJ, jK, cM, jL, jM, cN, jN, jO, cO, jP, jQ, cP, jR, jS, cQ int32
	var jT, jU, jV, jW, cR, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, cS, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, cT, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, cU, k9, la, lb, lc, ld, le, lf, lg, cV, lh, li, lj, lk, ll int32
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, cW, lz, lA int32
	var lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, cX, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, l6, l7 int32
	var l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn int32
	var mo, mp, mq, cY, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, mE, cZ, mF, mG, mH, mI, c0, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, c1, mX, mY, mZ, m0, m1, m2, m3, m4, c2 int32
	var m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA int32
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ int32
	var nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6 int32
	var n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om int32
	var on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC int32
	var oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS int32
	var oT, oU, oV, oW, oX, oY, c3, aZ, a0, c4, x, g, ar, c5, oZ, o0 int32
	var o1, o2, o3, o4, o5, o6, J, c6, V, o7, c7, a1, o8, c8, a2, o9 int32
	var c9, a3, pa, da, a4, pb, db, a5, pc, dc, dd, pd, a6, de, pe, df int32
	var dg, aF, pf, a7, pg, ph, dh, di, pi, pj, dj, pk, pl, pm, dk, a8 int32
	var a9, dl, y, h, as, dm, pn, po, pp, pq, pr, ps, pt, pu, K, dn int32
	var W, pv, do, ba, pw, dp, bb, px, dq, bc, py, dr, bd, pz, ds, be int32
	var pA, dt, du, pB, bf, dv, pC, dw, dx, aG, pD, bg, pE, pF, dy, dz int32
	var pG, pH, dA, pI, dB, X, pJ, dC, dD, pK, dE, pL, at, pM, bh, pN int32
	var pO, dF, bi, bj, z, i, au, dG, pP, pQ, pR, pS, pT, pU, pV, pW int32
	var L, dH, Y, pX, dI, bk, pY, dJ, bl, pZ, dK, bm, p0, dL, bn, p1 int32
	var dM, bo, p2, dN, dO, p3, bp, dP, p4, dQ, dR, aH, p5, bq, p6, p7 int32
	var dS, dT, p8, p9, qa, dU, br, qb, dV, dW, qc, dX, qd, dY, bs, bt int32
	var dZ, A, j, av, d0, qe, qf, qg, qh, qi, qj, qk, ql, N, d1, Z int32
	var qm, d2, bu, qn, d3, bv, qo, d4, bw, qp, d5, bx, qq, d6, by, qr int32
	var d7, d8, qs, bz, d9, qt, ea, eb, aI, qu, bA, qv, qw, ec, ed, qx int32
	var qy, ee, qz, ef, aa, qA, eg, eh, qB, ei, qC, G, qD, bB, qE, qF int32
	var ej, bC, bD, B, k, aw, ek, qG, qH, qI, qJ, qK, qL, qM, qN, O int32
	var el, ab, qO, em, bE, qP, en, bF, qQ, eo, bG, qR, ep, bH, qS, eq int32
	var bI, qT, er, es, qU, bJ, et, qV, eu, ev, aJ, qW, bK, qX, qY, ew int32
	var ex, qZ, q0, ey, q1, ez, ac, q2, bL, eA, q3, eB, q4, q5, q6, eC int32
	var q7, eD, bM, bN, eE, C, l, ax, eF, q8, q9, ra, rb, rc, rd, re int32
	var rf, P, eG, ad, rg, eH, bO, rh, eI, bP, ri, eJ, bQ, rj, eK, bR int32
	var rk, eL, bS, rl, eM, eN, rm, bT, eO, rn, eP, eQ, aK, ro, bU, rp int32
	var rq, eR, eS, rr, rs, eT, rt, ru, rv, eU, bV, bW, eV, D, n, ay int32
	var eW, rw, rx, ry, rz, rA, rB, rC, rD, Q, eX, ae, rE, eY, bX, rF int32
	var eZ, bY, rG, e0, bZ, rH, e1, b0, rI, e2, b1, rJ, e3, e4, rK, b2 int32
	var e5, rL, e6, e7, aL, rM, b3, rN, rO, e8, e9, rP, rQ, fa, rR, rS int32
	var rT, fb, b4, b5, fc, E, o, az, fd, rU, rV, rW, rX, rY, rZ, r0 int32
	var r1, R, fe, af, r2, ff, b6, r3, fg, b7, r4, fh, b8, r5, fi, b9 int32
	var r6, fj, ca, r7, fk, fl, r8, cb, fm, r9, fn, fo, aM, sa, cc, sb int32
	var sc, fp, fq, sd, se, fr, sf, fs, ag, sg, ft, fu, sh, fv, si, S int32
	var sj, cd, fw, sk, sl, sm, ah, sn, fx, fy, so, fz, sp, d, sq, ce int32
	var fA, sr, ss, st, ai, su, aN, fB, sv, fC, sw, sx, sy, fD, sz, sA int32
	var sB, fE, aj, sC, aO, fF, sD, fG, sE, sF, sG, fH, sH, sI, sJ, fI int32
	var ak, sK, aP, fJ, sL, fK, sM, sN, sO, fL, sP, sQ, sR, fM, al, sS int32
	var cf, fN, sT, fO, sU, sV, sW, fP, sX, fQ, sY, sZ, s0, fR, cg, s1 int32
	var s2, am, s3, ch, s4, s5, s6, fS, s7, fT, s8, s9, ta, tb, fU, tc int32
	var td, te, fV, tf, tg, H, th, ti, tj, tk, tl, tm, tn, to, tp, tq int32
	var tr, ts, tt, tu, tv, fW, tw, tx, ty, tz, fX, tA, tB, tC, tD, tE int32
	var tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU int32
	var tV, tW, tX, tY, tZ, fY, t0, t1, t2, t3, fZ, t4, t5, t6, t7, f0 int32
	var t8, t9, ua, ub, uc, ud, f1, ue, uf, ug, uh, ui, uj, uk, ul, um int32
	var un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC int32
	var uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS int32
	var uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, f2, u6, u7 int32
	var u8, u9, f3, va, vb, vc, vd, f4, ve, vf, vg, vh, vi, vj, vk, vl int32
	var f5, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, f6, vw, vx, vy, vz int32
	var vA, vB, f7, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, f8, vM, f9 int32
	var vN, vO, vP, vQ, ga, an, vR, gb, gc, vS, gd, vT, f, vU, ci, ge int32
	var vV, vW, vX, ao, vY, cj, gf, vZ, gg, v0, v1, v2, gh, v3, gi, gj int32
	var aQ, v4, v5, v6, gk, aR, gl, gm, v7, I, v8, v9, aA, wa, aS, wb int32
	var aT, wc, gn, aU, wd, ck, ap, gp, gq, gr, gs, cl, gt, gu, gv, cm int32
	var gw, gx, we, aB, gy, wf, aC, wg, wh, wi, wj, wk, gz, gA, wl, c int32
	var gB, wm, wn, wo, gC, aV, wp, wq, p, wr, gD, ws, wt, wu, gE, wv int32
	var gF, ww, wx, q, wy, gG, wz, wA, wB, wC, gH, wD, gI, wE, r, wF int32
	var gJ, wG, wH, wI, wJ, gK, wK, gL, wL, gM, wM, wN, wO, gN, aD, wP int32
	var s, wQ, gO, wR, wS, wT, wU, gP, wV, gQ, wW, F, wX, gR, wY, wZ int32
	var gS, w0, gT, w1, t, w2, gU, w3, w4, w5, w6, gV, w7, gW, w8, u int32
	var w9, gX, xa, xb, xc, gY, xd, gZ, xe, g0, xf, xg, xh, xi, g1, xj int32
	var xk, xl, g2, xm, xn, g3, xo, xp, xq, xr, g4, xs, xt, xu, xv, g5 int32
	var xw, xx, xy, xz, xA, xB, xC, xD, aE, g6, xE, xF, xG, xH, xI, g7 int32
	var g8, g9, ha, cn, hb, hc, hd, co, he, hf, xJ, cp, hg, xK, xL, xM int32
	var xN, xO, hh, xP, xQ, e, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0 int32
	var x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye, yf, hi int32
	var yg, yh, yi, yj, hj, yk, yl, ym, aW, yn, hk, yo, yp, yq, yr, v int32
	var ys, hl, yt, yu, yv, yw, hm, yx, hn, yy, ho, cq, yz, yA, aX, hp int32
	var T, hq, hr, hs, yB, ht, yC, yD, yE, yF, yG, yH, hu, yI, yJ, hv int32
	var yK, yL, yM, yN, hw, yO, yP, hx, yQ, yR, hy, yS, yT, yU, yV, yW int32
	var yX, yY, yZ, y0, y1, hz, y2, y3, y4, y5, y6, y7, y8, y9, hA, za int32
	var zb, zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, hB, zm, zn, zo, zp int32
	var zq, zr, aq int32
	var zs, zt, zu, zv, zw, zx, zy, zz, zA, hC, hD, hE, hF, hG, hH, zB int64
	var hI, hJ, hK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hO, hQ, hS, hU, hW, hY, h0, h2, h4, h6, h8, ia, ic, ie, ih, ij
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = il, in, ip, ir, it, iv, iC, iE, iG, iI, iK, iM, iO, iQ, iS, iU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iW, iY, i0, i2, i4, i6, i8, ja, jc, je, jz, jB, jD, jF, jH, jJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jL, jN, jP, jR, jT, jV, jX, jZ, j1, j3, j5, j7, j9, kb, kd, kf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kh, kj, kl, kn, kp, kr, kt, kv, kx, kz, kB, kD, kF, kH, kJ, kL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kN, kP, kR, kT, kV, kX, kZ, k1, k3, k5, k7, k9, lb, ld, lf, lh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lj, ll, ln, lp, lr, lt, lv, lx, lz, lB, lD, lF, lH, lJ, lL, lN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lP, lR, lT, lV, lX, lZ, l3, l5, l7, l9, mb, md, mf, mh, mj, ml
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mn, mp, mr, mt, mv, mx, mz, mB, mD, mF, mH, mJ, mL, mN, mP, mR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mT, mV, mX, mZ, m1, m3, m5, m7, m9, nb, nd, nf, nh, nj, nl, nn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = np, nr, nt, nv, nx, nz, nB, nD, nF, nH, nJ, nL, nN, nP, nR, nT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nV, nX, nZ, n1, n3, n5, n7, n9, ob, od, of, oh, oj, ol, on, op
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = or, ot, ov, ox, oz, oB, oD, oF, oH, oJ, oL, oN, oP, oR, oT, oV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oX, pl, ru, rS, s5, s9, tu, tw, ty, tA, tC, tE, tG, tI, tK, tM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tO, tQ, tS, tU, tW, tY, t0, t2, t4, t6, t8, ua, uc, ue, ug, ui
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uk, um, uo, uq, us, uu, uw, uy, uA, uC, uE, uG, uI, uK, uM, uO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uQ, uS, uU, uW, uY, u0, u2, u4, u6, u8, va, vc, ve, vg, vi, vk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vm, vo, vq, vs, vu, vw, vy, vA, vC, vE, vG, vI, vK, wt, wB, wI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wT, wY, w5, xb, xk, xm, xo, xq, xs, xu, xx, xz, xB, xU, xW, xY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x0, x2, x4, x6, x8, ya, yc, ye, yg, yi, yq, yv, yC, yE, yG, yI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yK, yM, yO, yQ, yS, yU, yW, yY, y0, y2, y4, y6, y8, za, zc, ze
	_, _, _ = zg, zi, zk
	aY = 0
	hL = m.G0
	w = hL - 336
	m.G0 = w
	base.MemoryFill(m, int32(11247344), aY, int32(1064))
	cr = 1
	*(*int32)(unsafe.Add(a, _consts[159])) = cr
	U = -1
	*(*int32)(unsafe.Add(a, _consts[160])) = U
	m.StepsLeft = b - 1
	Fn4429(m, 11248212, aY, aY, cr)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	cs = 0
	m.StepsLeft = b - 1
	Fn4429(m, 11248348, cs, cs, 1)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[161])) = -1
	m.StepsLeft = b - 1
	hO = Fn168(m, 8531071, 14, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	ct = 1
	m.StepsLeft = b - 1
	hQ = Fn168(m, 8525788, 9, ct, ct, l1)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hS = Fn168(m, 8531714, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hU = Fn168(m, 8528048, 15, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hW = Fn168(m, 8532936, 19, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hY = Fn168(m, 8522132, 21, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h0 = Fn168(m, 8522154, 14, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h2 = Fn168(m, 8522803, 9, 256, 1, l1)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h4 = Fn168(m, 8533590, 8, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h6 = Fn168(m, 8533580, 9, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h8 = Fn168(m, 8525478, 12, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	cu = 1
	m.StepsLeft = b - 1
	ia = Fn168(m, 8533789, 12, cu, cu, l1)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ic = Fn168(m, 8529848, 11, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ie = Fn168(m, 8529915, 18, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ih = Fn168(m, 8528502, 12, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ij = Fn168(m, 8531279, 14, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	il = Fn168(m, 8524726, 10, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	cv = 1
	m.StepsLeft = b - 1
	in = Fn168(m, 8525126, 10, cv, cv, l1)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ip = Fn168(m, 8528586, 12, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	cw = 1
	m.StepsLeft = b - 1
	ir = Fn168(m, 8530888, 15, cw, cw, l1)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	cx = 1
	m.StepsLeft = b - 1
	it = Fn168(m, 8529255, 21, cx, cx, l1)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iv = Fn168(m, 8519685, 20, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cy = Fn168(m, 8530827, 13, 1, 5, l1)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cz = Fn168(m, 8528885, 15, 2, 5, l1)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cA = Fn168(m, 8528208, 11, 3, 5, l1)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cB = Fn168(m, 8530028, 14, 4, 5, l1)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	cC = 5
	m.StepsLeft = b - 1
	cD = Fn168(m, 8526980, 16, cC, cC, l1)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	cE = 1
	m.StepsLeft = b - 1
	iC = Fn168(m, 8532980, 18, cE, cE, l1)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iE = Fn168(m, 8528618, 17, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iG = Fn168(m, 8520219, 18, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	cF = 1
	m.StepsLeft = b - 1
	iI = Fn168(m, 8525094, 8, cF, cF, l1)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iK = Fn168(m, 8524618, 10, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iM = Fn168(m, 8527564, 10, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	cG = 7
	m.StepsLeft = b - 1
	iO = Fn168(m, 8528129, cG, cG, 1, l1)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iQ = Fn168(m, 8528599, 18, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	cH = 1
	m.StepsLeft = b - 1
	iS = Fn168(m, 8520025, 15, cH, cH, l1)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iU = Fn168(m, 8533265, 17, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iW = Fn168(m, 8531699, 14, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	cI = 1
	m.StepsLeft = b - 1
	iY = Fn168(m, 8520334, 12, cI, cI, l1)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i0 = Fn168(m, 8520591, 12, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i2 = Fn168(m, 8525081, 12, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i4 = Fn168(m, 8522414, 12, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i6 = Fn168(m, 8529352, 12, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i8 = Fn168(m, 8519464, 13, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ja = Fn168(m, 8520871, 16, 7, 1, l1)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	cJ = 1
	m.StepsLeft = b - 1
	jc = Fn168(m, 8551321, 17, cJ, cJ, l1)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	je = Fn168(m, 8551903, 17, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8530681, 3, float64(2.718281828459045), l1)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8532652, 7, float64(1.4426950408889634), l1)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8532663, 8, float64(0.4342944819032518), l1)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8553736, 5, float64(0.6931471805599453), l1)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8555044, 6, float64(2.302585092994046), l1)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8529021, 4, float64(3.141592653589793), l1)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8553669, 6, float64(1.5707963267948966), l1)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8552674, 6, float64(0.7853981633974483), l1)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8529033, 6, float64(0.3183098861837907), l1)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8529026, 6, float64(0.6366197723675814), l1)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8529040, 8, float64(1.772453850905516), l1)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8529049, 10, float64(1.1283791670955126), l1)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8529060, 6, float64(1.1447298858494002), l1)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8525325, 7, float64(0.5772156649015329), l1)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8553714, 7, float64(1.4142135623730951), l1)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8553704, 9, float64(0.7071067811865476), l1)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8553195, 7, float64(1.7320508075688772), l1)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8530353, 3, math.Float64frombits(uint64(0x7ff0000000000000)), l1)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn173(m, 8527406, 3, math.Float64frombits(uint64(0x7ff8000000000000)), l1)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	cK = 1
	m.StepsLeft = b - 1
	jz = Fn168(m, 8525587, 17, cK, cK, l1)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jB = Fn168(m, 8526793, 19, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jD = Fn168(m, 8527298, 19, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jF = Fn168(m, 8533413, 18, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jH = Fn168(m, 8529330, 17, 123, 1, l1)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	cL = 1
	m.StepsLeft = b - 1
	jJ = Fn168(m, 8523033, 13, cL, cL, l1)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	cM = 1
	m.StepsLeft = b - 1
	jL = Fn168(m, 8523019, 13, cM, cM, l1)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	cN = 1
	m.StepsLeft = b - 1
	jN = Fn168(m, 8552354, 9, cN, cN, l1)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	cO = 1
	m.StepsLeft = b - 1
	jP = Fn168(m, 8529478, 14, cO, cO, l1)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	cP = 1
	m.StepsLeft = b - 1
	jR = Fn168(m, 8551978, 12, cP, cP, l1)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	cQ = 1
	m.StepsLeft = b - 1
	jT = Fn168(m, 8553958, 12, cQ, cQ, l1)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jV = Fn168(m, 8522493, 17, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	cR = 1
	m.StepsLeft = b - 1
	jX = Fn168(m, 8522932, 13, cR, cR, l1)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jZ = Fn168(m, 8522020, 10, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j1 = Fn168(m, 8522813, 10, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j3 = Fn168(m, 8522824, 12, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j5 = Fn168(m, 8531387, 10, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j7 = Fn168(m, 8530948, 14, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j9 = Fn168(m, 8532965, 14, 128, 1, l1)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kb = Fn168(m, 8554383, 11, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kd = Fn168(m, 8554190, 8, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kf = Fn168(m, 8527904, 9, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kh = Fn168(m, 8552322, 9, 48, 1, l1)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	cS = 1
	m.StepsLeft = b - 1
	kj = Fn168(m, 8530407, 13, cS, cS, l1)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kl = Fn168(m, 8530200, 14, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kn = Fn168(m, 8529834, 13, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kp = Fn168(m, 8530251, 13, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kr = Fn168(m, 8532708, 13, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kt = Fn168(m, 8525680, 13, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kv = Fn168(m, 8529133, 17, 7, 1, l1)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kx = Fn168(m, 8527514, 17, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kz = Fn168(m, 8533605, 13, 9, 1, l1)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kB = Fn168(m, 8553722, 13, 10, 1, l1)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kD = Fn168(m, 8519826, 13, 11, 1, l1)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kF = Fn168(m, 8553765, 13, 12, 1, l1)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kH = Fn168(m, 8530453, 13, 14, 1, l1)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kJ = Fn168(m, 8525694, 14, 15, 1, l1)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kL = Fn168(m, 8555109, 18, 9, 1, l1)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kN = Fn168(m, 8527575, 13, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kP = Fn168(m, 8526723, 13, 17, 1, l1)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kR = Fn168(m, 8526372, 14, 18, 1, l1)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kT = Fn168(m, 8530392, 14, 19, 1, l1)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kV = Fn168(m, 8530430, 14, 20, 1, l1)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kX = Fn168(m, 8526775, 17, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kZ = Fn168(m, 8520703, 15, 21, 1, l1)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	cT = 1
	m.StepsLeft = b - 1
	k1 = Fn168(m, 8528531, 12, cT, cT, l1)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k3 = Fn168(m, 8522336, 12, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k5 = Fn168(m, 8527072, 18, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k7 = Fn168(m, 8522897, 12, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	cU = 16
	m.StepsLeft = b - 1
	k9 = Fn168(m, 8520830, cU, cU, 1, l1)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lb = Fn168(m, 8522917, 14, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ld = Fn168(m, 8531232, 12, 64, 1, l1)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lf = Fn168(m, 8528120, 8, -1, 1, l1)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	cV = 1
	m.StepsLeft = b - 1
	lh = Fn168(m, 8525605, 13, cV, cV, l1)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lj = Fn168(m, 8528515, 15, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ll = Fn168(m, 8529067, 12, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ln = Fn168(m, 8522881, 15, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lp = Fn168(m, 8523101, 12, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lr = Fn168(m, 8532235, 16, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lt = Fn168(m, 8534104, 10, 64, 1, l1)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lv = Fn168(m, 8528086, 11, -1, 1, l1)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lx = Fn168(m, 8529733, 9, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	cW = 1
	m.StepsLeft = b - 1
	lz = Fn168(m, 8520638, 9, cW, cW, l1)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lB = Fn168(m, 8521494, 8, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lD = Fn168(m, 8523893, 7, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lF = Fn168(m, 8530058, 11, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lH = Fn168(m, 8532366, 10, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lJ = Fn168(m, 8526488, 8, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lL = Fn168(m, 8529723, 9, 7, 1, l1)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lN = Fn168(m, 8526872, 8, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	cX = 8
	m.StepsLeft = b - 1
	lP = Fn168(m, 8525117, cX, cX, 1, l1)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lR = Fn168(m, 8528199, 8, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lT = Fn168(m, 8526936, 10, 24, 1, l1)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lV = Fn168(m, 8529219, 8, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lX = Fn168(m, 8529823, 10, 40, 1, l1)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lZ = Fn168(m, 8523932, 7, 48, 1, l1)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l3 = Fn168(m, 8522115, 8, 56, 1, l1)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l5 = Fn168(m, 8526344, 8, 64, 1, l1)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l7 = Fn168(m, 8526927, 8, 72, 1, l1)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l9 = Fn168(m, 8520086, 12, 80, 1, l1)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mb = Fn168(m, 8554709, 10, 128, 1, l1)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	md = Fn168(m, 8554199, 10, 136, 1, l1)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mf = Fn168(m, 8553742, 10, 144, 1, l1)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mh = Fn168(m, 8553203, 10, 152, 1, l1)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mj = Fn168(m, 8552681, 10, 160, 1, l1)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ml = Fn168(m, 8552332, 10, 168, 1, l1)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mn = Fn168(m, 8551866, 10, 176, 1, l1)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mp = Fn168(m, 8551507, 10, 184, 1, l1)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	cY = 1
	m.StepsLeft = b - 1
	mr = Fn168(m, 8532928, 7, cY, cY, l1)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mt = Fn168(m, 8522547, 8, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mv = Fn168(m, 8519772, 10, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mx = Fn168(m, 8519783, 10, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mz = Fn168(m, 8521509, 10, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mB = Fn168(m, 8524401, 10, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mD = Fn168(m, 8521570, 12, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	cZ = 1
	m.StepsLeft = b - 1
	mF = Fn168(m, 8521541, 13, cZ, cZ, l1)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mH = Fn168(m, 8529317, 12, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	c0 = 1
	m.StepsLeft = b - 1
	mJ = Fn168(m, 8531810, 16, c0, c0, l1)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mL = Fn168(m, 8531891, 17, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mN = Fn168(m, 8527232, 18, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mP = Fn168(m, 8531925, 17, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mR = Fn168(m, 8528116, 12, 15, 1, l1)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mT = Fn168(m, 8519941, 8, 127, 1, l1)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mV = Fn168(m, 8531498, 8, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	c1 = 1
	m.StepsLeft = b - 1
	mX = Fn168(m, 8533870, 10, c1, c1, l1)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mZ = Fn168(m, 8531691, 7, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m1 = Fn168(m, 8531122, 10, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m3 = Fn168(m, 8519478, 11, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	c2 = 6
	m.StepsLeft = b - 1
	m5 = Fn168(m, 8528156, c2, c2, 1, l1)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m7 = Fn168(m, 8522981, 11, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m9 = Fn168(m, 8554146, 7, 131072, 1, l1)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nb = Fn168(m, 8553653, 7, 131073, 1, l1)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nd = Fn168(m, 8553151, 7, 131074, 1, l1)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nf = Fn168(m, 8552658, 7, 131075, 1, l1)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nh = Fn168(m, 8552306, 7, 131076, 1, l1)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nj = Fn168(m, 8551834, 7, 131077, 1, l1)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nl = Fn168(m, 8551491, 7, 131078, 1, l1)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nn = Fn168(m, 8554148, 5, 131079, 1, l1)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	np = Fn168(m, 8553655, 5, 131080, 1, l1)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nr = Fn168(m, 8553153, 5, 131081, 1, l1)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nt = Fn168(m, 8552660, 5, 131082, 1, l1)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nv = Fn168(m, 8552308, 5, 131083, 1, l1)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nx = Fn168(m, 8551836, 5, 131084, 1, l1)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nz = Fn168(m, 8551493, 5, 131085, 1, l1)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nB = Fn168(m, 8554154, 7, 131086, 1, l1)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nD = Fn168(m, 8553661, 7, 131087, 1, l1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nF = Fn168(m, 8553159, 7, 131088, 1, l1)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nH = Fn168(m, 8552666, 7, 131089, 1, l1)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nJ = Fn168(m, 8552314, 7, 131090, 1, l1)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nL = Fn168(m, 8551842, 7, 131091, 1, l1)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nN = Fn168(m, 8551499, 7, 131092, 1, l1)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nP = Fn168(m, 8551225, 7, 131093, 1, l1)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nR = Fn168(m, 8550486, 7, 131094, 1, l1)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nT = Fn168(m, 8555035, 8, 131095, 1, l1)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nV = Fn168(m, 8554305, 8, 131096, 1, l1)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nX = Fn168(m, 8553942, 8, 131097, 1, l1)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nZ = Fn168(m, 8554156, 5, 131098, 1, l1)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n1 = Fn168(m, 8553663, 5, 131099, 1, l1)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n3 = Fn168(m, 8553161, 5, 131100, 1, l1)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n5 = Fn168(m, 8552668, 5, 131101, 1, l1)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n7 = Fn168(m, 8552316, 5, 131102, 1, l1)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n9 = Fn168(m, 8551844, 5, 131103, 1, l1)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ob = Fn168(m, 8551501, 5, 131104, 1, l1)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	od = Fn168(m, 8551227, 5, 131105, 1, l1)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	of = Fn168(m, 8550488, 5, 131106, 1, l1)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oh = Fn168(m, 8555037, 6, 131107, 1, l1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oj = Fn168(m, 8554307, 6, 131108, 1, l1)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ol = Fn168(m, 8553944, 6, 131109, 1, l1)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	on = Fn168(m, 8523827, 6, 131110, 1, l1)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	op = Fn168(m, 8523820, 6, 131111, 1, l1)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	or = Fn168(m, 8521344, 7, 131112, 1, l1)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ot = Fn168(m, 8521428, 5, 131113, 1, l1)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ov = Fn168(m, 8521356, 5, 131114, 1, l1)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ox = Fn168(m, 8527476, 10, 131115, 1, l1)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oz = Fn168(m, 8534100, 3, 131116, 1, l1)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oB = Fn168(m, 8521340, 11, 131120, 1, l1)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oD = Fn168(m, 8521424, 9, 131118, 1, l1)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oF = Fn168(m, 8521352, 9, 131121, 1, l1)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oH = Fn168(m, 8522325, 10, 131119, 1, l1)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oJ = Fn168(m, 8523834, 8, 262159, 1, l1)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oL = Fn168(m, 8525512, 9, 65536, 1, l1)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oN = Fn168(m, 8526304, 7, 65537, 1, l1)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oP = Fn168(m, 8523917, 7, 327680, 1, l1)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oR = Fn168(m, 8523925, 6, 327681, 1, l1)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oT = Fn168(m, 8523843, 6, 327682, 1, l1)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oV = Fn168(m, 8523850, 5, 327683, 1, l1)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oX = Fn168(m, 8521697, 7, 14, 1, l1)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[162]))
	aZ = 8401801
	a0 = 5
	c4 = 0
	x = 5381
	g = c4
	ar = c4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = a0 + ar
	if 8 <= uint32(c5) {
		goto aE
	}
	V = aZ - ar
	switch c5 - 1 {
	case 0:
		goto aF
	case 1:
		db = x
		a5 = V
		goto w
	case 2:
		goto aG
	case 3:
		c9 = x
		a3 = V
		goto x
	case 4:
		goto aH
	case 5:
		c7 = x
		a1 = V
		goto y
	case 6:
		goto aI
	default:
		a6 = x
	}
aJ:
	de = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	df = de + (pe|a6)<<2
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	if dg == -1 {
		goto aL
	}
	aF = dg + de
	pf = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if pf != a6|-2147483648 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if a7 == 0 {
		goto f
	}
	pg = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if pg != a0 {
		goto f
	}
	m.StepsLeft = b - 1
	ph = Fn6131(m, a7+16, aZ, a0)
	a = m.M
	b = m.StepsLeft
	if ph == 0 {
		dh = aF
		goto z
	}
f:
	df = aF + 12
	goto aK
a:
	m.StepsLeft = b
	return 0
aM:
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	pi = *(*int32)(unsafe.Add(a, _consts[163]))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+304))
	dj = 0
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	m.StepsLeft = b - 1
	pl = Fn157(m, di+32, pj, dj, base.B2i32(pk != 2), 1, dj)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, _consts[162]))
	a8 = 8485762
	a9 = 8
	dl = 0
	y = 5381
	h = dl
	as = dl
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = a9 + as
	if 8 <= uint32(dm) {
		goto aO
	}
	W = a8 - as
	switch dm - 1 {
	case 0:
		goto aP
	case 1:
		ds = y
		be = W
		goto A
	case 2:
		goto aQ
	case 3:
		dq = y
		bc = W
		goto B
	case 4:
		goto aR
	case 5:
		do = y
		ba = W
		goto C
	case 6:
		goto aS
	default:
		bf = y
	}
aT:
	dv = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	pC = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dw = dv + (pC|bf)<<2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == -1 {
		goto aV
	}
	aG = dx + dv
	pD = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if pD != bf|-2147483648 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if bg == 0 {
		goto g
	}
	pE = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if pE != a9 {
		goto g
	}
	m.StepsLeft = b - 1
	pF = Fn6131(m, bg+16, a8, a9)
	a = m.M
	b = m.StepsLeft
	if pF == 0 {
		dy = aG
		goto D
	}
g:
	dw = aG + 12
	goto aU
aE:
	oZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[164]))))
	o0 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[165]))))
	o1 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[166]))))
	o2 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[167]))))
	o3 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[168]))))
	o4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[169]))))
	o5 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[170]))))
	o6 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[171]))))
	J = 33
	c6 = 8
	x = oZ + (o0+(o1+(o2+(o3+(o4+(o5+(o6+x*J)*J)*J)*J)*J)*J)*J)*J
	g = g + c6
	ar = ar - c6
	goto aD
E:
	pd = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	a6 = pd + dc*33
	goto aJ
w:
	pc = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	dc = pc + db*33
	dd = a5 + 1
	goto E
F:
	pb = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	db = pb + da*33
	a5 = a4 + 1
	goto w
x:
	pa = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	da = pa + c9*33
	a4 = a3 + 1
	goto F
G:
	o9 = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	c9 = o9 + c8*33
	a3 = a2 + 1
	goto x
y:
	o8 = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	c8 = o8 + c7*33
	a2 = a1 + 1
	goto G
aI:
	o7 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[171]))))
	c7 = o7 + x*33
	a1 = aZ - ar + 1
	goto y
aF:
	dc = x
	dd = V
	goto E
aG:
	da = x
	a4 = V
	goto F
aH:
	c8 = x
	a2 = V
	goto G
z:
	goto aM
aL:
	dh = 0
	goto z
aW:
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	pG = *(*int32)(unsafe.Add(a, _consts[163]))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+312))
	dA = 2
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	dB = 0
	m.StepsLeft = b - 1
	X = Fn157(m, dz+32, pH, dA, base.B2i32(pI != dA), dB, dB)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, _consts[163]))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+336))
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = dD
	pK = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if pK&64 != 0 {
		goto aX
	}
	dE = 262
aY:
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = dE
	pL = *(*int32)(unsafe.Add(a, uint32(dC)+316))
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = pL
	m.StepsLeft = b - 1
	at = Fn4614(m, 152)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 562640715776
	*(*int64)(unsafe.Add(a, uint32(at))) = 644245094401
	base.MemoryCopy(m, at+16, int32(8510695), int32(131))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+147)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = at
	pN = *(*int32)(unsafe.Add(a, _consts[163]))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+108))
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = pO
	dF = *(*int32)(unsafe.Add(a, _consts[162]))
	bi = 8418858
	bj = 14
	z = 5381
	i = bh
	au = bh
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = bj + au
	if 8 <= uint32(dG) {
		goto a0
	}
	Y = bi - au
	switch dG - 1 {
	case 0:
		goto a1
	case 1:
		dM = z
		bo = Y
		goto H
	case 2:
		goto a2
	case 3:
		dK = z
		bm = Y
		goto I
	case 4:
		goto a3
	case 5:
		dI = z
		bk = Y
		goto J
	case 6:
		goto a4
	default:
		bp = z
	}
a5:
	dP = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	p4 = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dQ = dP + (p4|bp)<<2
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR == -1 {
		goto a7
	}
	aH = dR + dP
	p5 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if p5 != bp|-2147483648 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if bq == 0 {
		goto h
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if p6 != bj {
		goto h
	}
	m.StepsLeft = b - 1
	p7 = Fn6131(m, bq+16, bi, bj)
	a = m.M
	b = m.StepsLeft
	if p7 == 0 {
		dS = aH
		goto K
	}
h:
	dQ = aH + 12
	goto a6
aO:
	pn = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[172]))))
	po = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[173]))))
	pp = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[174]))))
	pq = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[175]))))
	pr = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[176]))))
	ps = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[177]))))
	pt = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[178]))))
	pu = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[179]))))
	K = 33
	dn = 8
	y = pn + (po+(pp+(pq+(pr+(ps+(pt+(pu+y*K)*K)*K)*K)*K)*K)*K)*K
	h = h + dn
	as = as - dn
	goto aN
L:
	pB = int32(*(*int8)(unsafe.Add(a, uint32(du))))
	bf = pB + dt*33
	goto aT
A:
	pA = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	dt = pA + ds*33
	du = be + 1
	goto L
M:
	pz = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	ds = pz + dr*33
	be = bd + 1
	goto A
B:
	py = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	dr = py + dq*33
	bd = bc + 1
	goto M
N:
	px = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	dq = px + dp*33
	bc = bb + 1
	goto B
C:
	pw = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	dp = pw + do*33
	bb = ba + 1
	goto N
aS:
	pv = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[179]))))
	do = pv + y*33
	ba = a8 - as + 1
	goto C
aP:
	dt = y
	du = W
	goto L
aQ:
	dr = y
	bd = W
	goto M
aR:
	dp = y
	bb = W
	goto N
D:
	goto aW
aV:
	dy = 0
	goto D
aX:
	dE = 6
	goto aY
a8:
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	p8 = *(*int32)(unsafe.Add(a, _consts[163]))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+312))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	dU = 0
	m.StepsLeft = b - 1
	br = Fn157(m, dT+32, p9, 1, base.B2i32(qa != 2), dU, dU)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, _consts[163]))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+340))
	*(*int32)(unsafe.Add(a, uint32(br)+40)) = dW
	qc = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if qc&64 != 0 {
		goto a9
	}
	dX = 262
ba:
	*(*int32)(unsafe.Add(a, uint32(br)+48)) = dX
	qd = *(*int32)(unsafe.Add(a, uint32(dV)+316))
	*(*int32)(unsafe.Add(a, uint32(br)+32)) = qd
	dY = *(*int32)(unsafe.Add(a, _consts[162]))
	bs = 8492125
	bt = 11
	dZ = 0
	A = 5381
	j = dZ
	av = dZ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = bt + av
	if 8 <= uint32(d0) {
		goto bc
	}
	Z = bs - av
	switch d0 - 1 {
	case 0:
		goto bd
	case 1:
		d6 = A
		by = Z
		goto O
	case 2:
		goto be
	case 3:
		d4 = A
		bw = Z
		goto P
	case 4:
		goto bf
	case 5:
		d2 = A
		bu = Z
		goto Q
	case 6:
		goto bg
	default:
		bz = A
	}
bh:
	d9 = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	qt = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	ea = d9 + (qt|bz)<<2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if eb == -1 {
		goto bj
	}
	aI = eb + d9
	qu = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if qu != bz|-2147483648 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if bA == 0 {
		goto i
	}
	qv = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if qv != bt {
		goto i
	}
	m.StepsLeft = b - 1
	qw = Fn6131(m, bA+16, bs, bt)
	a = m.M
	b = m.StepsLeft
	if qw == 0 {
		ec = aI
		goto R
	}
i:
	ea = aI + 12
	goto bi
a0:
	pP = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[180]))))
	pQ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[181]))))
	pR = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[182]))))
	pS = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[183]))))
	pT = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[184]))))
	pU = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[185]))))
	pV = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[186]))))
	pW = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[187]))))
	L = 33
	dH = 8
	z = pP + (pQ+(pR+(pS+(pT+(pU+(pV+(pW+z*L)*L)*L)*L)*L)*L)*L)*L
	i = i + dH
	au = au - dH
	goto aZ
S:
	p3 = int32(*(*int8)(unsafe.Add(a, uint32(dO))))
	bp = p3 + dN*33
	goto a5
H:
	p2 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	dN = p2 + dM*33
	dO = bo + 1
	goto S
T:
	p1 = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	dM = p1 + dL*33
	bo = bn + 1
	goto H
I:
	p0 = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	dL = p0 + dK*33
	bn = bm + 1
	goto T
U:
	pZ = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	dK = pZ + dJ*33
	bm = bl + 1
	goto I
J:
	pY = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	dJ = pY + dI*33
	bl = bk + 1
	goto U
a4:
	pX = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[187]))))
	dI = pX + z*33
	bk = bi - au + 1
	goto J
a1:
	dN = z
	dO = Y
	goto S
a2:
	dL = z
	bn = Y
	goto T
a3:
	dJ = z
	bl = Y
	goto U
K:
	goto a8
a7:
	dS = 0
	goto K
a9:
	dX = 6
	goto ba
bk:
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	qx = *(*int32)(unsafe.Add(a, _consts[163]))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+312))
	ee = 2
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	ef = 0
	m.StepsLeft = b - 1
	aa = Fn157(m, ed+32, qy, ee, base.B2i32(qz != ee), ef, ef)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[163]))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+336))
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = eh
	qB = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if qB&64 != 0 {
		goto bl
	}
	ei = 262
bm:
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = ei
	qC = *(*int32)(unsafe.Add(a, uint32(eg)+316))
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = qC
	m.StepsLeft = b - 1
	G = Fn4614(m, 80)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 240518168576
	*(*int64)(unsafe.Add(a, uint32(G))) = 644245094401
	base.MemoryCopy(m, G+16, int32(8421613), int32(56))
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+72)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = G
	qE = *(*int32)(unsafe.Add(a, _consts[163]))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+108))
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = qF
	ej = *(*int32)(unsafe.Add(a, _consts[162]))
	bC = 8492385
	bD = 11
	B = 5381
	k = bB
	aw = bB
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = bD + aw
	if 8 <= uint32(ek) {
		goto bo
	}
	ab = bC - aw
	switch ek - 1 {
	case 0:
		goto bp
	case 1:
		eq = B
		bI = ab
		goto V
	case 2:
		goto bq
	case 3:
		eo = B
		bG = ab
		goto W
	case 4:
		goto br
	case 5:
		em = B
		bE = ab
		goto X
	case 6:
		goto bs
	default:
		bJ = B
	}
bt:
	et = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	qV = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	eu = et + (qV|bJ)<<2
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev == -1 {
		goto bv
	}
	aJ = ev + et
	qW = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if qW != bJ|-2147483648 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bK == 0 {
		goto j
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if qX != bD {
		goto j
	}
	m.StepsLeft = b - 1
	qY = Fn6131(m, bK+16, bC, bD)
	a = m.M
	b = m.StepsLeft
	if qY == 0 {
		ew = aJ
		goto Y
	}
j:
	eu = aJ + 12
	goto bu
bc:
	qe = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[188]))))
	qf = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[189]))))
	qg = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[190]))))
	qh = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[191]))))
	qi = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[192]))))
	qj = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[193]))))
	qk = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[194]))))
	ql = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[195]))))
	N = 33
	d1 = 8
	A = qe + (qf+(qg+(qh+(qi+(qj+(qk+(ql+A*N)*N)*N)*N)*N)*N)*N)*N
	j = j + d1
	av = av - d1
	goto bb
Z:
	qs = int32(*(*int8)(unsafe.Add(a, uint32(d8))))
	bz = qs + d7*33
	goto bh
O:
	qr = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	d7 = qr + d6*33
	d8 = by + 1
	goto Z
aa:
	qq = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	d6 = qq + d5*33
	by = bx + 1
	goto O
P:
	qp = int32(*(*int8)(unsafe.Add(a, uint32(bw))))
	d5 = qp + d4*33
	bx = bw + 1
	goto aa
ab:
	qo = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	d4 = qo + d3*33
	bw = bv + 1
	goto P
Q:
	qn = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	d3 = qn + d2*33
	bv = bu + 1
	goto ab
bg:
	qm = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[195]))))
	d2 = qm + A*33
	bu = bs - av + 1
	goto Q
bd:
	d7 = A
	d8 = Z
	goto Z
be:
	d5 = A
	bx = Z
	goto aa
bf:
	d3 = A
	bv = Z
	goto ab
R:
	goto bk
bj:
	ec = 0
	goto R
bl:
	ei = 6
	goto bm
bw:
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	qZ = *(*int32)(unsafe.Add(a, _consts[163]))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+312))
	ey = 2
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	ez = 0
	m.StepsLeft = b - 1
	ac = Fn157(m, ex+32, q0, ey, base.B2i32(q1 != ey), ez, ez)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[163]))
	eA = *(*int32)(unsafe.Add(a, uint32(bL)+336))
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = eA
	q3 = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if q3&64 != 0 {
		goto bx
	}
	eB = 262
by:
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = eB
	q4 = *(*int32)(unsafe.Add(a, uint32(bL)+316))
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = q4
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = G
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if q5&64 != 0 {
		goto bz
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = q6 + 1
	eC = 262
bA:
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = eC
	q7 = *(*int32)(unsafe.Add(a, uint32(bL)+108))
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = q7
	eD = *(*int32)(unsafe.Add(a, _consts[162]))
	bM = 8469996
	bN = 13
	eE = 0
	C = 5381
	l = eE
	ax = eE
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = bN + ax
	if 8 <= uint32(eF) {
		goto bC
	}
	ad = bM - ax
	switch eF - 1 {
	case 0:
		goto bD
	case 1:
		eL = C
		bS = ad
		goto ac
	case 2:
		goto bE
	case 3:
		eJ = C
		bQ = ad
		goto ad
	case 4:
		goto bF
	case 5:
		eH = C
		bO = ad
		goto ae
	case 6:
		goto bG
	default:
		bT = C
	}
bH:
	eO = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	rn = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	eP = eO + (rn|bT)<<2
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if eQ == -1 {
		goto bJ
	}
	aK = eQ + eO
	ro = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if ro != bT|-2147483648 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if bU == 0 {
		goto k
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if rp != bN {
		goto k
	}
	m.StepsLeft = b - 1
	rq = Fn6131(m, bU+16, bM, bN)
	a = m.M
	b = m.StepsLeft
	if rq == 0 {
		eR = aK
		goto af
	}
k:
	eP = aK + 12
	goto bI
bo:
	qG = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[196]))))
	qH = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[197]))))
	qI = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[198]))))
	qJ = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[199]))))
	qK = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[200]))))
	qL = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[201]))))
	qM = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[202]))))
	qN = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[203]))))
	O = 33
	el = 8
	B = qG + (qH+(qI+(qJ+(qK+(qL+(qM+(qN+B*O)*O)*O)*O)*O)*O)*O)*O
	k = k + el
	aw = aw - el
	goto bn
ag:
	qU = int32(*(*int8)(unsafe.Add(a, uint32(es))))
	bJ = qU + er*33
	goto bt
V:
	qT = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	er = qT + eq*33
	es = bI + 1
	goto ag
ah:
	qS = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	eq = qS + ep*33
	bI = bH + 1
	goto V
W:
	qR = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	ep = qR + eo*33
	bH = bG + 1
	goto ah
ai:
	qQ = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	eo = qQ + en*33
	bG = bF + 1
	goto W
X:
	qP = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	en = qP + em*33
	bF = bE + 1
	goto ai
bs:
	qO = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[203]))))
	em = qO + B*33
	bE = bC - aw + 1
	goto X
bp:
	er = B
	es = ab
	goto ag
bq:
	ep = B
	bH = ab
	goto ah
br:
	en = B
	bF = ab
	goto ai
Y:
	goto bw
bv:
	ew = 0
	goto Y
bx:
	eB = 6
	goto by
bz:
	eC = 6
	goto bA
bK:
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	rr = *(*int32)(unsafe.Add(a, _consts[163]))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+304))
	eT = 0
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	m.StepsLeft = b - 1
	ru = Fn157(m, eS+32, rs, eT, base.B2i32(rt != 2), 1, eT)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, _consts[162]))
	bV = 8392334
	bW = 15
	eV = 0
	D = 5381
	n = eV
	ay = eV
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = bW + ay
	if 8 <= uint32(eW) {
		goto bM
	}
	ae = bV - ay
	switch eW - 1 {
	case 0:
		goto bN
	case 1:
		e2 = D
		b1 = ae
		goto aj
	case 2:
		goto bO
	case 3:
		e0 = D
		bZ = ae
		goto ak
	case 4:
		goto bP
	case 5:
		eY = D
		bX = ae
		goto al
	case 6:
		goto bQ
	default:
		b2 = D
	}
bR:
	e5 = *(*int32)(unsafe.Add(a, uint32(eU)+16))
	rL = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	e6 = e5 + (rL|b2)<<2
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if e7 == -1 {
		goto bT
	}
	aL = e7 + e5
	rM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if rM != b2|-2147483648 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if b3 == 0 {
		goto l
	}
	rN = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if rN != bW {
		goto l
	}
	m.StepsLeft = b - 1
	rO = Fn6131(m, b3+16, bV, bW)
	a = m.M
	b = m.StepsLeft
	if rO == 0 {
		e8 = aL
		goto am
	}
l:
	e6 = aL + 12
	goto bS
bC:
	q8 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[204]))))
	q9 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[205]))))
	ra = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[206]))))
	rb = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[207]))))
	rc = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[208]))))
	rd = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[209]))))
	re = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[210]))))
	rf = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[211]))))
	P = 33
	eG = 8
	C = q8 + (q9+(ra+(rb+(rc+(rd+(re+(rf+C*P)*P)*P)*P)*P)*P)*P)*P
	l = l + eG
	ax = ax - eG
	goto bB
an:
	rm = int32(*(*int8)(unsafe.Add(a, uint32(eN))))
	bT = rm + eM*33
	goto bH
ac:
	rl = int32(*(*int8)(unsafe.Add(a, uint32(bS))))
	eM = rl + eL*33
	eN = bS + 1
	goto an
ao:
	rk = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	eL = rk + eK*33
	bS = bR + 1
	goto ac
ad:
	rj = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	eK = rj + eJ*33
	bR = bQ + 1
	goto ao
ap:
	ri = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	eJ = ri + eI*33
	bQ = bP + 1
	goto ad
ae:
	rh = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	eI = rh + eH*33
	bP = bO + 1
	goto ap
bG:
	rg = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[211]))))
	eH = rg + C*33
	bO = bM - ax + 1
	goto ae
bD:
	eM = C
	eN = ad
	goto an
bE:
	eK = C
	bR = ad
	goto ao
bF:
	eI = C
	bP = ad
	goto ap
af:
	goto bK
bJ:
	eR = 0
	goto af
bU:
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	rP = *(*int32)(unsafe.Add(a, _consts[163]))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+304))
	fa = 0
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	m.StepsLeft = b - 1
	rS = Fn157(m, e9+32, rQ, fa, base.B2i32(rR != 2), 1, fa)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, _consts[162]))
	b4 = 8398355
	b5 = 18
	fc = 0
	E = 5381
	o = fc
	az = fc
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = b5 + az
	if 8 <= uint32(fd) {
		goto bW
	}
	af = b4 - az
	switch fd - 1 {
	case 0:
		goto bX
	case 1:
		fj = E
		ca = af
		goto aq
	case 2:
		goto bY
	case 3:
		fh = E
		b8 = af
		goto ar
	case 4:
		goto bZ
	case 5:
		ff = E
		b6 = af
		goto as
	case 6:
		goto b0
	default:
		cb = E
	}
b1:
	fm = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	r9 = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	fn = fm + (r9|cb)<<2
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if fo == -1 {
		goto b3
	}
	aM = fo + fm
	sa = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if sa != cb|-2147483648 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if cc == 0 {
		goto m
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	if sb != b5 {
		goto m
	}
	m.StepsLeft = b - 1
	sc = Fn6131(m, cc+16, b4, b5)
	a = m.M
	b = m.StepsLeft
	if sc == 0 {
		fp = aM
		goto at
	}
m:
	fn = aM + 12
	goto b2
bM:
	rw = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[212]))))
	rx = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[213]))))
	ry = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[214]))))
	rz = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[215]))))
	rA = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[216]))))
	rB = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[217]))))
	rC = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[218]))))
	rD = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[219]))))
	Q = 33
	eX = 8
	D = rw + (rx+(ry+(rz+(rA+(rB+(rC+(rD+D*Q)*Q)*Q)*Q)*Q)*Q)*Q)*Q
	n = n + eX
	ay = ay - eX
	goto bL
au:
	rK = int32(*(*int8)(unsafe.Add(a, uint32(e4))))
	b2 = rK + e3*33
	goto bR
aj:
	rJ = int32(*(*int8)(unsafe.Add(a, uint32(b1))))
	e3 = rJ + e2*33
	e4 = b1 + 1
	goto au
av:
	rI = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	e2 = rI + e1*33
	b1 = b0 + 1
	goto aj
ak:
	rH = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	e1 = rH + e0*33
	b0 = bZ + 1
	goto av
aw:
	rG = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	e0 = rG + eZ*33
	bZ = bY + 1
	goto ak
al:
	rF = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	eZ = rF + eY*33
	bY = bX + 1
	goto aw
bQ:
	rE = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[219]))))
	eY = rE + D*33
	bX = bV - ay + 1
	goto al
bN:
	e3 = D
	e4 = ae
	goto au
bO:
	e1 = D
	b0 = ae
	goto av
bP:
	eZ = D
	bY = ae
	goto aw
am:
	goto bU
bT:
	e8 = 0
	goto am
b4:
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	sd = *(*int32)(unsafe.Add(a, _consts[163]))
	se = *(*int32)(unsafe.Add(a, uint32(sd)+312))
	fr = 2
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	fs = 0
	m.StepsLeft = b - 1
	ag = Fn157(m, fq+32, se, fr, base.B2i32(sf != fr), fs, fs)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, _consts[163]))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+348))
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = fu
	sh = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if sh&64 != 0 {
		goto b5
	}
	fv = 262
b6:
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = fv
	si = *(*int32)(unsafe.Add(a, uint32(ft)+316))
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = si
	m.StepsLeft = b - 1
	S = Fn4614(m, 56)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(S))) = 644245094401
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+48)) = uint8(cd)
	zs = *(*int64)(unsafe.Add(a, _consts[220]))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = zs
	zt = *(*int64)(unsafe.Add(a, _consts[221]))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = zt
	zu = *(*int64)(unsafe.Add(a, _consts[222]))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = zu
	zv = *(*int64)(unsafe.Add(a, _consts[223]))
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = zv
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = 262
	fw = *(*int32)(unsafe.Add(a, _consts[163]))
	sk = *(*int32)(unsafe.Add(a, uint32(fw)+108))
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(fw)+312))
	sm = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	m.StepsLeft = b - 1
	ah = Fn157(m, cy+24, sl, 2, base.B2i32(sm&-256 != 2147483392), cd, cd)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, _consts[163]))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+340))
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = fy
	so = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if so&64 != 0 {
		goto b7
	}
	fz = 262
b8:
	*(*int32)(unsafe.Add(a, uint32(ah)+48)) = fz
	sp = *(*int32)(unsafe.Add(a, uint32(fx)+316))
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = sp
	m.StepsLeft = b - 1
	d = Fn4614(m, 56)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 141733920768
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	base.MemoryCopy(m, d+16, int32(8504326), int32(33))
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(ah)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = d
	fA = *(*int32)(unsafe.Add(a, _consts[163]))
	sr = *(*int32)(unsafe.Add(a, uint32(fA)+108))
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(fA)+312))
	st = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	m.StepsLeft = b - 1
	ai = Fn157(m, cz+24, ss, 2, base.B2i32(st&-256 != 2147483392), ce, ce)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[163]))
	fB = *(*int32)(unsafe.Add(a, uint32(aN)+340))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = fB
	sv = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	if sv&64 != 0 {
		goto b9
	}
	fC = 262
ca:
	*(*int32)(unsafe.Add(a, uint32(ai)+48)) = fC
	sw = *(*int32)(unsafe.Add(a, uint32(aN)+316))
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = sw
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = d
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sx&64 != 0 {
		goto cb
	}
	sy = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = sy + 1
	fD = 262
cc:
	*(*int32)(unsafe.Add(a, uint32(ai)+72)) = fD
	sz = *(*int32)(unsafe.Add(a, uint32(aN)+108))
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = sz
	sA = *(*int32)(unsafe.Add(a, uint32(aN)+312))
	sB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	fE = 0
	m.StepsLeft = b - 1
	aj = Fn157(m, cA+24, sA, 2, base.B2i32(sB&-256 != 2147483392), fE, fE)
	a = m.M
	b = m.StepsLeft
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[163]))
	fF = *(*int32)(unsafe.Add(a, uint32(aO)+340))
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = fF
	sD = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if sD&64 != 0 {
		goto cd
	}
	fG = 262
ce:
	*(*int32)(unsafe.Add(a, uint32(aj)+48)) = fG
	sE = *(*int32)(unsafe.Add(a, uint32(aO)+316))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = sE
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = d
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sF&64 != 0 {
		goto cf
	}
	sG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = sG + 1
	fH = 262
cg:
	*(*int32)(unsafe.Add(a, uint32(aj)+72)) = fH
	sH = *(*int32)(unsafe.Add(a, uint32(aO)+108))
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(aO)+312))
	sJ = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	fI = 0
	m.StepsLeft = b - 1
	ak = Fn157(m, cB+24, sI, 2, base.B2i32(sJ&-256 != 2147483392), fI, fI)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[163]))
	fJ = *(*int32)(unsafe.Add(a, uint32(aP)+340))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = fJ
	sL = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if sL&64 != 0 {
		goto ch
	}
	fK = 262
ci:
	*(*int32)(unsafe.Add(a, uint32(ak)+48)) = fK
	sM = *(*int32)(unsafe.Add(a, uint32(aP)+316))
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = sM
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = d
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sN&64 != 0 {
		goto cj
	}
	sO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = sO + 1
	fL = 262
ck:
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = fL
	sP = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = sP
	sQ = *(*int32)(unsafe.Add(a, uint32(aP)+312))
	sR = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	fM = 0
	m.StepsLeft = b - 1
	al = Fn157(m, cD+24, sQ, 2, base.B2i32(sR&-256 != 2147483392), fM, fM)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, _consts[163]))
	fN = *(*int32)(unsafe.Add(a, uint32(cf)+340))
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = fN
	sT = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if sT&64 != 0 {
		goto cl
	}
	fO = 262
cm:
	*(*int32)(unsafe.Add(a, uint32(al)+48)) = fO
	sU = *(*int32)(unsafe.Add(a, uint32(cf)+316))
	*(*int32)(unsafe.Add(a, uint32(al)+32)) = sU
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = d
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sV&64 != 0 {
		goto cn
	}
	sW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = sW + 1
	fP = 262
co:
	*(*int32)(unsafe.Add(a, uint32(al)+72)) = fP
	sX = *(*int32)(unsafe.Add(a, uint32(cf)+108))
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = sX
	fQ = w + 8
	base.MemoryFill(m, fQ, int32(0), int32(328))
	sY = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	sZ = m.T0[sY].(func(*base.Module, int32, int32, int32) int32)(m, 8416189, 22, 1)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(w)+324)) = fR
	*(*int32)(unsafe.Add(a, uint32(w)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = sZ
	m.StepsLeft = b - 1
	cg = Fn2884(m, fQ, fR, 32800)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	s2 = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	am = m.T0[s2].(func(*base.Module, int32, int32, int32) int32)(m, 8424487, 22, 1)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	ch = 0
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	m.StepsLeft = b - 1
	s5 = Fn157(m, cg+300, am, ch, base.B2i32(s4 != 2), ch, ch)
	a = m.M
	b = m.StepsLeft
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if fS&64 != 0 {
		goto n
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(am)))
	fT = s7 - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = fT
	if fT != 0 {
		goto n
	}
	if fS&128 != 0 {
		goto cp
	}
	m.StepsLeft = b - 1
	Fn4610(m, am)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
n:
	s9 = 11165572
	*(*int32)(unsafe.Add(a, _consts[225])) = cg
	base.MemoryCopy(m, int32(11165468), int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[226])) = 294
	*(*int32)(unsafe.Add(a, _consts[227])) = 295
	*(*int32)(unsafe.Add(a, _consts[228])) = 296
	*(*int32)(unsafe.Add(a, _consts[229])) = 297
	*(*int32)(unsafe.Add(a, _consts[230])) = 298
	*(*int32)(unsafe.Add(a, _consts[231])) = 299
	ta = *(*int32)(unsafe.Add(a, _consts[225]))
	*(*int32)(unsafe.Add(a, uint32(ta)+248)) = 300
	tb = *(*int32)(unsafe.Add(a, _consts[232]))
	fU = w + 8
	base.MemoryFill(m, fU, int32(0), int32(328))
	tc = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	td = m.T0[tc].(func(*base.Module, int32, int32, int32) int32)(m, 8439328, 14, 1)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(w)+324)) = fV
	*(*int32)(unsafe.Add(a, uint32(w)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = td
	m.StepsLeft = b - 1
	tf = Fn2884(m, fU, tb, fV)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[233])) = tf
	m.StepsLeft = b - 1
	H = Fn301(m, 8492684, 0)
	a = m.M
	b = m.StepsLeft
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn302(m, H, 8448592, 0)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn302(m, H, 8448562, 0)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn302(m, H, 8459744, 0)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn302(m, H, 8509184, 0)
	a = m.M
	b = m.StepsLeft
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn302(m, H, 8448566, 0)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn302(m, H, 8448596, 0)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn302(m, H, 8389850, 0)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn302(m, H, 8389833, 0)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[234])) = H
	m.StepsLeft = b - 1
	Fn119(m, 9196288, l1, l0)
	a = m.M
	b = m.StepsLeft
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tr = Fn4142(m, 1416, 0, 8397524, l1)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[235])) = tr
	base.MemoryFill(m, int32(11249176), int32(0), int32(48))
	*(*int32)(unsafe.Add(a, _consts[236])) = 8192
	m.StepsLeft = b - 1
	Fn119(m, 10146848, l1, l0)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tu = Fn168(m, 8521587, 8, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	fW = 1
	m.StepsLeft = b - 1
	tw = Fn168(m, 8523811, 8, fW, fW, l1)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ty = Fn168(m, 8532806, 8, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	fX = 1
	m.StepsLeft = b - 1
	tA = Fn168(m, 8529445, 7, fX, fX, l1)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tC = Fn168(m, 8519889, 7, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tE = Fn168(m, 8526849, 7, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tG = Fn168(m, 8534004, 7, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tI = Fn168(m, 8521808, 21, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tK = Fn168(m, 8533237, 27, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tM = Fn168(m, 8521434, 25, 10, 1, l1)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tO = Fn168(m, 8522662, 26, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tQ = Fn168(m, 8522635, 26, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tS = Fn168(m, 8533075, 24, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tU = Fn168(m, 8522372, 22, 7, 1, l1)
	a = m.M
	b = m.StepsLeft
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tW = Fn168(m, 8531365, 21, 9, 1, l1)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tY = Fn168(m, 8533026, 23, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	fY = 1
	m.StepsLeft = b - 1
	t0 = Fn168(m, 8530805, 21, fY, fY, l1)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t2 = Fn168(m, 8526460, 27, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	fZ = 1
	m.StepsLeft = b - 1
	t4 = Fn168(m, 8526881, 27, fZ, fZ, l1)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t6 = Fn168(m, 8523866, 26, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	f0 = 1
	m.StepsLeft = b - 1
	t8 = Fn168(m, 8533438, 18, f0, f0, l1)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ua = Fn168(m, 8531026, 19, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uc = Fn168(m, 8528098, 17, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	f1 = 1
	m.StepsLeft = b - 1
	ue = Fn168(m, 8520769, 24, f1, f1, l1)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ug = Fn168(m, 8521852, 27, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ui = Fn168(m, 8521830, 21, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uk = Fn168(m, 8520888, 31, 127, 1, l1)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	um = Fn168(m, 8521057, 33, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uo = Fn168(m, 8520952, 33, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uq = Fn168(m, 8521022, 34, 57, 1, l1)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	us = Fn168(m, 8520920, 31, 121, 1, l1)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uu = Fn168(m, 8521163, 35, 9, 1, l1)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uw = Fn168(m, 8521127, 35, 17, 1, l1)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uy = Fn168(m, 8521091, 35, 33, 1, l1)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uA = Fn168(m, 8520986, 35, 65, 1, l1)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uC = Fn168(m, 8524737, 31, 126, 1, l1)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uE = Fn168(m, 8524906, 33, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uG = Fn168(m, 8524801, 33, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uI = Fn168(m, 8524871, 34, 120, 1, l1)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uK = Fn168(m, 8524769, 31, 120, 1, l1)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uM = Fn168(m, 8525012, 35, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uO = Fn168(m, 8524976, 35, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uQ = Fn168(m, 8524940, 35, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uS = Fn168(m, 8524835, 35, 64, 1, l1)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uU = Fn168(m, 8553094, 25, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uW = Fn168(m, 8554672, 27, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uY = Fn168(m, 8554162, 27, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u0 = Fn168(m, 8553676, 27, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u2 = Fn168(m, 8553167, 27, 64, 1, l1)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u4 = Fn168(m, 8532722, 14, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	f2 = 1
	m.StepsLeft = b - 1
	u6 = Fn168(m, 8523717, 14, f2, f2, l1)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u8 = Fn168(m, 8523782, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	f3 = 1
	m.StepsLeft = b - 1
	va = Fn168(m, 8521705, 14, f3, f3, l1)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vc = Fn168(m, 8551850, 15, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	f4 = 1
	m.StepsLeft = b - 1
	ve = Fn168(m, 8519846, 14, f4, f4, l1)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vg = Fn168(m, 8525770, 17, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vi = Fn168(m, 8526353, 18, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vk = Fn168(m, 8526325, 18, 17, 1, l1)
	a = m.M
	b = m.StepsLeft
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	f5 = 1
	m.StepsLeft = b - 1
	vm = Fn168(m, 8525660, 19, f5, f5, l1)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vo = Fn168(m, 8520041, 18, 255, 1, l1)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vq = Fn168(m, 8527629, 18, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vs = Fn168(m, 8527589, 17, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vu = Fn168(m, 8528829, 11, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	f6 = 1
	m.StepsLeft = b - 1
	vw = Fn168(m, 8533993, 10, f6, f6, l1)
	a = m.M
	b = m.StepsLeft
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vy = Fn168(m, 8532764, 18, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vA = Fn168(m, 8527339, 20, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	f7 = 1
	m.StepsLeft = b - 1
	vC = Fn168(m, 8529423, 21, f7, f7, l1)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vE = Fn168(m, 8522859, 21, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vG = Fn168(m, 8522837, 21, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vI = Fn168(m, 8532815, 11, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vK = Fn168(m, 8520155, 23, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f8 = Fn168(m, 8520145, 9, 0, 5, l1)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f9 = Fn168(m, 8519501, 11, 0, 5, l1)
	a = m.M
	b = m.StepsLeft
	vN = m.ExcPending
	if vN != 0 {
		goto a
	}
	vO = *(*int32)(unsafe.Add(a, _consts[163]))
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+312))
	vQ = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	ga = 0
	m.StepsLeft = b - 1
	an = Fn157(m, f8+24, vP, 2, base.B2i32(vQ&-256 != 2147483392), ga, ga)
	a = m.M
	b = m.StepsLeft
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, _consts[163]))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+332))
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = gc
	vS = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	if vS&64 != 0 {
		goto cq
	}
	gd = 262
cr:
	*(*int32)(unsafe.Add(a, uint32(an)+48)) = gd
	vT = *(*int32)(unsafe.Add(a, uint32(gb)+316))
	*(*int32)(unsafe.Add(a, uint32(an)+32)) = vT
	m.StepsLeft = b - 1
	f = Fn4614(m, 48)
	a = m.M
	b = m.StepsLeft
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 124554051584
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+45)) = uint8(ci)
	zw = *(*int64)(unsafe.Add(a, _consts[237]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = zw
	zx = *(*int64)(unsafe.Add(a, _consts[238]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = zx
	zy = *(*int64)(unsafe.Add(a, _consts[239]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = zy
	zz = *(*int64)(unsafe.Add(a, _consts[240]))
	*(*int64)(unsafe.Add(a, uint32(f)+37)) = zz
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(an)+72)) = 262
	ge = *(*int32)(unsafe.Add(a, _consts[163]))
	vV = *(*int32)(unsafe.Add(a, uint32(ge)+108))
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(ge)+312))
	vX = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	m.StepsLeft = b - 1
	ao = Fn157(m, f9+24, vW, 2, base.B2i32(vX&-256 != 2147483392), ci, ci)
	a = m.M
	b = m.StepsLeft
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, _consts[163]))
	gf = *(*int32)(unsafe.Add(a, uint32(cj)+332))
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = gf
	vZ = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	if vZ&64 != 0 {
		goto cs
	}
	gg = 262
ct:
	*(*int32)(unsafe.Add(a, uint32(ao)+48)) = gg
	v0 = *(*int32)(unsafe.Add(a, uint32(cj)+316))
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = v0
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = f
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if v1&64 != 0 {
		goto cu
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v2 + 1
	gh = 262
cv:
	*(*int32)(unsafe.Add(a, uint32(ao)+72)) = gh
	v3 = *(*int32)(unsafe.Add(a, uint32(cj)+108))
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = v3
	gi = 0
	m.StepsLeft = b - 1
	gj = Fn127(m, 8447838, 8, gi)
	a = m.M
	b = m.StepsLeft
	if gj != 0 {
		goto cw
	}
	aQ = gi
cx:
	if aQ == 0 {
		goto ax
	}
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if v4 == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	v5 = Fn1306(m, aQ, 11172828, 1)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	if v5 == -1 {
		gk = -1
		goto cy
	}
ax:
	gk = 0
cy:
	if gk != 0 {
		aq = U
		goto c
	}
	aR = -56
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = 0
	gm = aR + 8
	if gm == gl {
		gA = gl
		goto cA
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[241])))
	I = *(*int32)(unsafe.Add(a, uint32(v7)+8))
	v8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[242])))
	v9 = m.G0
	aA = v9 - 16
	m.G0 = aA
	if I&3 == 0 {
		ap = I
		goto d
	}
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if wa == 0 {
		goto cB
	}
	aS = I + 1
	if aS&3 == 0 {
		ap = aS
		goto d
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if wb == 0 {
		aB = aS
		goto e
	}
	aT = I + 2
	if aT&3 == 0 {
		ap = aT
		goto d
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if wc == 0 {
		aB = aT
		goto e
	}
	gn = 3
	aU = I + gn
	if aU&gn == 0 {
		ap = aU
		goto d
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if wd == 0 {
		aB = aU
		goto e
	}
	ck = I + 4
	if ck&3 != 0 {
		aB = ck
		goto e
	}
	ap = ck
d:
	gp = ap - 5
	gq = ap - 4
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = 4
	gs = gp + gr
	cl = gq + gr
	gt = *(*int32)(unsafe.Add(a, uint32(cl)))
	gu = -2139062144
	if (16843008-gt|gt)&gu == gu {
		gp = gs
		gq = cl
		goto cC
	}
	gv = gs
	cm = cl
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = 1
	gx = gv + gw
	we = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if we != 0 {
		gv = gx
		cm = cm + gw
		goto cD
	}
	aB = gx
e:
	gy = aB - I
cE:
	wf = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	aC = m.T0[wf].(func(*base.Module, int32, int32, int32) int32)(m, I, gy, 1)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(aA))) = v8
	m.StepsLeft = b - 1
	wh = Fn4452(m, 11164924, aC, aA)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if wj&64 != 0 {
		goto ay
	}
	wk = *(*int32)(unsafe.Add(a, uint32(aC)))
	gz = wk - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gz
	if gz != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn6156(m, aC)
	a = m.M
	b = m.StepsLeft
ay:
	m.G0 = aA + 16
	if wh != 0 {
		aR = gm
		goto cz
	}
	gA = -1
cA:
	if gA != 0 {
		aq = U
		goto c
	}
	wl = m.G0
	c = wl - 480
	m.G0 = c
	gB = c + 152
	base.MemoryFill(m, gB, int32(0), int32(328))
	wm = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	wn = m.T0[wm].(func(*base.Module, int32, int32, int32) int32)(m, 8441069, 15, 1)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = 9198032
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = wn
	gC = 0
	m.StepsLeft = b - 1
	aV = Fn2884(m, gB, gC, gC)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 6
	wq = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = wq
	m.StepsLeft = b - 1
	p = Fn4614(m, 32)
	a = m.M
	b = m.StepsLeft
	wr = m.ExcPending
	if wr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+26)) = uint8(gD)
	ws = int32(*(*uint16)(unsafe.Add(a, _consts[244])))
	*(*uint16)(unsafe.Add(a, uint32(p)+24)) = uint16(ws)
	zA = *(*int64)(unsafe.Add(a, _consts[245]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = zA
	hC = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hC
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hC
	m.StepsLeft = b - 1
	wt = Fn2894(m, aV, p, c+136, 1, gD, c+48)
	a = m.M
	b = m.StepsLeft
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if gE&64 != 0 {
		goto o
	}
	wv = *(*int32)(unsafe.Add(a, uint32(p)))
	gF = wv - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = gF
	if gF != 0 {
		goto o
	}
	if gE&128 != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	Fn4610(m, p)
	a = m.M
	b = m.StepsLeft
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 6
	wx = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = wx
	m.StepsLeft = b - 1
	q = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(q))) = 644245094401
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+22)) = uint8(gG)
	wz = int32(*(*uint16)(unsafe.Add(a, _consts[246])))
	*(*uint16)(unsafe.Add(a, uint32(q)+20)) = uint16(wz)
	wA = *(*int32)(unsafe.Add(a, _consts[247]))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = wA
	hD = 4389456576512
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = hD
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hD
	m.StepsLeft = b - 1
	wB = Fn2894(m, aV, q, c+112, 1, gG, c+40)
	a = m.M
	b = m.StepsLeft
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if gH&64 != 0 {
		goto p
	}
	wD = *(*int32)(unsafe.Add(a, uint32(q)))
	gI = wD - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = gI
	if gI != 0 {
		goto p
	}
	if gH&128 != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn4610(m, q)
	a = m.M
	b = m.StepsLeft
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	m.StepsLeft = b - 1
	r = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(r))) = 644245094401
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+22)) = uint8(gJ)
	wG = int32(*(*uint16)(unsafe.Add(a, _consts[248])))
	*(*uint16)(unsafe.Add(a, uint32(r)+20)) = uint16(wG)
	wH = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = wH
	hE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = hE
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hE
	m.StepsLeft = b - 1
	wI = Fn2894(m, aV, r, c+88, 1, gJ, c+32)
	a = m.M
	b = m.StepsLeft
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if gK&64 != 0 {
		goto q
	}
	wK = *(*int32)(unsafe.Add(a, uint32(r)))
	gL = wK - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gL
	if gL != 0 {
		goto q
	}
	if gK&128 != 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	Fn4610(m, r)
	a = m.M
	b = m.StepsLeft
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, _consts[250])) = aV
	gM = c + 152
	base.MemoryFill(m, gM, int32(0), int32(328))
	wM = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	wN = m.T0[wM].(func(*base.Module, int32, int32, int32) int32)(m, 8407611, 12, 1)
	a = m.M
	b = m.StepsLeft
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = gN
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = wN
	m.StepsLeft = b - 1
	aD = Fn2884(m, gM, gN, 32)
	a = m.M
	b = m.StepsLeft
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 1
	m.StepsLeft = b - 1
	s = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(s))) = 644245094401
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+22)) = uint8(gO)
	wR = int32(*(*uint16)(unsafe.Add(a, _consts[251])))
	*(*uint16)(unsafe.Add(a, uint32(s)+20)) = uint16(wR)
	wS = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = wS
	hF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = hF
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hF
	m.StepsLeft = b - 1
	wT = Fn2894(m, aD, s, c+136, 1, gO, c+24)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if gP&64 != 0 {
		goto r
	}
	wV = *(*int32)(unsafe.Add(a, uint32(s)))
	gQ = wV - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gQ
	if gQ != 0 {
		goto r
	}
	if gP&128 != 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	Fn4610(m, s)
	a = m.M
	b = m.StepsLeft
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	m.StepsLeft = b - 1
	F = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+20)) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1635017060
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(F))) = 644245094401
	hG = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = hG
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hG
	m.StepsLeft = b - 1
	wY = Fn2894(m, aD, F, c+112, 1, gR, c+16)
	a = m.M
	b = m.StepsLeft
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if gS&64 != 0 {
		goto s
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(F)))
	gT = w0 - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = gT
	if gT != 0 {
		goto s
	}
	if gS&128 != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	Fn4610(m, F)
	a = m.M
	b = m.StepsLeft
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	m.StepsLeft = b - 1
	t = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(t))) = 644245094401
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+23)) = uint8(gU)
	w3 = *(*int32)(unsafe.Add(a, _consts[253]))
	*(*int32)(unsafe.Add(a, uint32(t)+19)) = w3
	w4 = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = w4
	hH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = hH
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hH
	m.StepsLeft = b - 1
	w5 = Fn2894(m, aD, t, c+88, 1, gU, c+8)
	a = m.M
	b = m.StepsLeft
	w6 = m.ExcPending
	if w6 != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if gV&64 != 0 {
		goto t
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(t)))
	gW = w7 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = gW
	if gW != 0 {
		goto t
	}
	if gV&128 != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	Fn4610(m, t)
	a = m.M
	b = m.StepsLeft
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	u = Fn4614(m, 32)
	a = m.M
	b = m.StepsLeft
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(u))) = 644245094401
	gX = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+26)) = uint8(gX)
	xa = int32(*(*uint16)(unsafe.Add(a, _consts[255])))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(xa)
	zB = *(*int64)(unsafe.Add(a, _consts[256]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = zB
	hI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hI
	*(*int64)(unsafe.Add(a, uint32(c))) = hI
	m.StepsLeft = b - 1
	xb = Fn2894(m, aD, u, c - -64, 1, gX, c)
	a = m.M
	b = m.StepsLeft
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if gY&64 != 0 {
		goto u
	}
	xd = *(*int32)(unsafe.Add(a, uint32(u)))
	gZ = xd - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = gZ
	if gZ != 0 {
		goto u
	}
	if gY&128 != 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	Fn4610(m, u)
	a = m.M
	b = m.StepsLeft
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, _consts[257])) = aD
	g0 = 0
	m.StepsLeft = b - 1
	xf = Fn4142(m, g0, g0, 8493056, l1)
	a = m.M
	b = m.StepsLeft
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[258])) = xf
	m.StepsLeft = b - 1
	xh = Fn4142(m, 449, 0, 8407593, l1)
	a = m.M
	b = m.StepsLeft
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[259])) = xh
	g1 = -1
	xj = *(*int32)(unsafe.Add(a, _consts[258]))
	if xj != g1 {
		goto cM
	}
	g5 = g1
cN:
	m.G0 = c + 480
	if g5 != 0 {
		aq = U
		goto c
	}
	m.StepsLeft = b - 1
	Fn4429(m, 11246732, 4, 80, 1)
	a = m.M
	b = m.StepsLeft
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xx = Fn170(m, 8521470, 16, 8394553, 1, l1)
	a = m.M
	b = m.StepsLeft
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xz = Fn170(m, 8520673, 15, 8394553, 1, l1)
	a = m.M
	b = m.StepsLeft
	xA = m.ExcPending
	if xA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xB = Fn168(m, 8520347, 28, 12, 1, l1)
	a = m.M
	b = m.StepsLeft
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	xD = m.G0
	aE = xD - 16
	m.G0 = aE
	g6 = 8394553
	xE = int32(*(*uint8)(unsafe.Add(a, _consts[260])))
	if xE == 0 {
		goto cO
	}
	xF = 8394554
	xG = int32(*(*uint8)(unsafe.Add(a, _consts[261])))
	if xG == 0 {
		cp = xF
		goto az
	}
	xH = 8394555
	xI = int32(*(*uint8)(unsafe.Add(a, _consts[262])))
	if xI == 0 {
		cp = xH
		goto az
	}
	g7 = 8394551
	g8 = 8394552
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = 4
	ha = g7 + g9
	cn = g8 + g9
	hb = *(*int32)(unsafe.Add(a, uint32(cn)))
	hc = -2139062144
	if (16843008-hb|hb)&hc == hc {
		g7 = ha
		g8 = cn
		goto cP
	}
	hd = ha
	co = cn
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = 1
	hf = hd + he
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if xJ != 0 {
		hd = hf
		co = co + he
		goto cQ
	}
	cp = hf
az:
	hg = cp - g6
cR:
	xK = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	xL = m.T0[xK].(func(*base.Module, int32, int32, int32) int32)(m, g6, hg, 1)
	a = m.M
	b = m.StepsLeft
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(aE))) = 9205040
	m.StepsLeft = b - 1
	xN = Fn4452(m, 11246732, xL, aE)
	a = m.M
	b = m.StepsLeft
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	m.G0 = aE + 16
	if xN != 0 {
		goto cS
	}
	hh = -1
cT:
	if hh != 0 {
		aq = U
		goto c
	}
	m.StepsLeft = b - 1
	Fn4429(m, 11246776, 4, 0, 1)
	a = m.M
	b = m.StepsLeft
	xP = m.ExcPending
	if xP != 0 {
		goto a
	}
	xQ = m.G0
	e = xQ - 400
	m.G0 = e
	xR = 58
	*(*uint16)(unsafe.Add(a, _consts[263])) = uint16(xR)
	xS = 11246824
	xT = 47
	*(*uint16)(unsafe.Add(a, _consts[264])) = uint16(xT)
	m.StepsLeft = b - 1
	xU = Fn170(m, 8524079, 19, xS, 1, l1)
	a = m.M
	b = m.StepsLeft
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xW = Fn170(m, 8524114, 14, 11246826, 1, l1)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xY = Fn168(m, 8532386, 10, 128, 1, l1)
	a = m.M
	b = m.StepsLeft
	xZ = m.ExcPending
	if xZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x0 = Fn168(m, 8523901, 8, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x2 = Fn168(m, 8528763, 9, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x4 = Fn168(m, 8528860, 12, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x6 = Fn168(m, 8531526, 13, 4096, 1, l1)
	a = m.M
	b = m.StepsLeft
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x8 = Fn168(m, 8520579, 11, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ya = Fn168(m, 8524596, 12, 1073741824, 1, l1)
	a = m.M
	b = m.StepsLeft
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	yc = Fn168(m, 8522754, 20, 1073746108, 1, l1)
	a = m.M
	b = m.StepsLeft
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ye = Fn168(m, 8530150, 22, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	yf = m.ExcPending
	if yf != 0 {
		goto a
	}
	hi = 1
	m.StepsLeft = b - 1
	yg = Fn168(m, 8530126, 23, hi, hi, l1)
	a = m.M
	b = m.StepsLeft
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	yi = Fn168(m, 8531540, 17, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	hj = e + 72
	base.MemoryFill(m, hj, int32(0), int32(328))
	yk = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	yl = m.T0[yk].(func(*base.Module, int32, int32, int32) int32)(m, 8390953, 9, 1)
	a = m.M
	b = m.StepsLeft
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = 9205392
	*(*int32)(unsafe.Add(a, uint32(e)+308)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = yl
	m.StepsLeft = b - 1
	aW = Fn2884(m, hj, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	hJ = 274877906944
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = hJ
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = hk
	yo = *(*int32)(unsafe.Add(a, _consts[163]))
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+152))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hJ
	m.StepsLeft = b - 1
	yq = Fn2894(m, aW, yp, e+56, 129, hk, e+16)
	a = m.M
	b = m.StepsLeft
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	m.StepsLeft = b - 1
	v = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(v))) = 644245094401
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+22)) = uint8(hl)
	yt = int32(*(*uint16)(unsafe.Add(a, _consts[265])))
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(yt)
	yu = *(*int32)(unsafe.Add(a, _consts[266]))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = yu
	hK = 4389456576512
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hK
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hK
	m.StepsLeft = b - 1
	yv = Fn2894(m, aW, v, e+32, 129, hl, e+8)
	a = m.M
	b = m.StepsLeft
	yw = m.ExcPending
	if yw != 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if hm&64 != 0 {
		goto v
	}
	yx = *(*int32)(unsafe.Add(a, uint32(v)))
	hn = yx - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = hn
	if hn != 0 {
		goto v
	}
	if hm&128 != 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn4610(m, v)
	a = m.M
	b = m.StepsLeft
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, _consts[267])) = aW
	ho = 11246832
	*(*int32)(unsafe.Add(a, uint32(aW)+236)) = ho
	base.MemoryCopy(m, ho, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[268])) = 79
	*(*int32)(unsafe.Add(a, _consts[269])) = 479
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[270])) = cq
	m.G0 = e + 400
	*(*int64)(unsafe.Add(a, _consts[271])) = 0
	*(*int32)(unsafe.Add(a, _consts[272])) = cq
	*(*int32)(unsafe.Add(a, _consts[273])) = cq
	m.StepsLeft = b - 1
	Fn119(m, 9193360, l1, l0)
	a = m.M
	b = m.StepsLeft
	yz = m.ExcPending
	if yz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn119(m, 10146464, l1, l0)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	aX = int32(*(*int16)(unsafe.Add(a, _consts[274])))
	if aX != 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	T = -1
b:
	if T == -1 {
		goto cW
	}
	hq = T
cX:
	*(*int32)(unsafe.Add(a, _consts[275])) = hq
	hr = 0
	m.StepsLeft = b - 1
	hs = Fn4142(m, 485, hr, 8390963, hr)
	a = m.M
	b = m.StepsLeft
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[276])) = hs
	if hs != -1 {
		goto cY
	}
	hB = -1
cZ:
	if hB != 0 {
		aq = U
		goto c
	}
	m.StepsLeft = b - 1
	Fn2403(m, 8447549, 9205888)
	a = m.M
	b = m.StepsLeft
	zm = m.ExcPending
	if zm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2403(m, 8488336, 11157616)
	a = m.M
	b = m.StepsLeft
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2403(m, 8515707, 9206052)
	a = m.M
	b = m.StepsLeft
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2403(m, 8516785, 8643400)
	a = m.M
	b = m.StepsLeft
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2403(m, 8446967, 10114220)
	a = m.M
	b = m.StepsLeft
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2403(m, 8446972, 10114276)
	a = m.M
	b = m.StepsLeft
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	aq = 0
c:
	m.G0 = w + 336
	m.StepsLeft = b
	return aq
bW:
	rU = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[277]))))
	rV = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[278]))))
	rW = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[279]))))
	rX = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[280]))))
	rY = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[281]))))
	rZ = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[282]))))
	r0 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[283]))))
	r1 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[284]))))
	R = 33
	fe = 8
	E = rU + (rV+(rW+(rX+(rY+(rZ+(r0+(r1+E*R)*R)*R)*R)*R)*R)*R)*R
	o = o + fe
	az = az - fe
	goto bV
aA:
	r8 = int32(*(*int8)(unsafe.Add(a, uint32(fl))))
	cb = r8 + fk*33
	goto b1
aq:
	r7 = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	fk = r7 + fj*33
	fl = ca + 1
	goto aA
aB:
	r6 = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	fj = r6 + fi*33
	ca = b9 + 1
	goto aq
ar:
	r5 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	fi = r5 + fh*33
	b9 = b8 + 1
	goto aB
aC:
	r4 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	fh = r4 + fg*33
	b8 = b7 + 1
	goto ar
as:
	r3 = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	fg = r3 + ff*33
	b7 = b6 + 1
	goto aC
b0:
	r2 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[284]))))
	ff = r2 + E*33
	b6 = b4 - az + 1
	goto as
bX:
	fk = E
	fl = af
	goto aA
bY:
	fi = E
	b9 = af
	goto aB
bZ:
	fg = E
	b7 = af
	goto aC
at:
	goto b4
b3:
	fp = 0
	goto at
b5:
	fv = 6
	goto b6
b7:
	fz = 6
	goto b8
b9:
	fC = 6
	goto ca
cb:
	fD = 6
	goto cc
cd:
	fG = 6
	goto ce
cf:
	fH = 6
	goto cg
ch:
	fK = 6
	goto ci
cj:
	fL = 6
	goto ck
cl:
	fO = 6
	goto cm
cn:
	fP = 6
	goto co
cp:
	m.StepsLeft = b - 1
	Fn6156(m, am)
	a = m.M
	b = m.StepsLeft
	goto n
cq:
	gd = 6
	goto cr
cs:
	gg = 6
	goto ct
cu:
	gh = 6
	goto cv
cw:
	aQ = gj + 16
	goto cx
cB:
	gy = 0
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn6156(m, p)
	a = m.M
	b = m.StepsLeft
	goto o
cG:
	m.StepsLeft = b - 1
	Fn6156(m, q)
	a = m.M
	b = m.StepsLeft
	goto p
cH:
	m.StepsLeft = b - 1
	Fn6156(m, r)
	a = m.M
	b = m.StepsLeft
	goto q
cI:
	m.StepsLeft = b - 1
	Fn6156(m, s)
	a = m.M
	b = m.StepsLeft
	goto r
cJ:
	m.StepsLeft = b - 1
	Fn6156(m, F)
	a = m.M
	b = m.StepsLeft
	goto s
cK:
	m.StepsLeft = b - 1
	Fn6156(m, t)
	a = m.M
	b = m.StepsLeft
	goto t
cL:
	m.StepsLeft = b - 1
	Fn6156(m, u)
	a = m.M
	b = m.StepsLeft
	goto u
cM:
	m.StepsLeft = b - 1
	xk = Fn168(m, 8526909, 12, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	g2 = 1
	m.StepsLeft = b - 1
	xm = Fn168(m, 8531660, 12, g2, g2, l1)
	a = m.M
	b = m.StepsLeft
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	g3 = 0
	m.StepsLeft = b - 1
	xo = Fn168(m, 8528487, 14, g3, 1, l1)
	a = m.M
	b = m.StepsLeft
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xq = Fn168(m, 8528636, 16, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	g4 = 1
	m.StepsLeft = b - 1
	xs = Fn168(m, 8533734, 19, g4, g4, l1)
	a = m.M
	b = m.StepsLeft
	xt = m.ExcPending
	if xt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xu = Fn168(m, 8531210, 21, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	g5 = g3
	goto cN
cO:
	hg = 0
	goto cR
cS:
	hh = 0
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn6156(m, v)
	a = m.M
	b = m.StepsLeft
	goto v
cV:
	if -2 < aX {
		goto c0
	}
	switch aX&255 - 1 {
	case 0:
		hp = 200809
		goto c1
	case 1:
		goto c2
	default:
	case 3:
		goto c3
	case 5, 6:
		goto c4
	case 9:
		goto c5
	case 10:
		goto c6
	}
c0:
	hp = aX
c1:
	T = hp
	goto b
c5:
	T = 0
	goto b
c4:
	T = 1
	goto b
c6:
	T = 2147483647
	goto b
c3:
	T = 65536
	goto b
c2:
	T = 131072
	goto b
cW:
	hq = 4096
	goto cX
cY:
	ht = 1
	m.StepsLeft = b - 1
	yC = Fn168(m, 8529365, 15, ht, ht, l1)
	a = m.M
	b = m.StepsLeft
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	yE = Fn168(m, 8527735, 17, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	yG = Fn168(m, 8522472, 20, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	hu = 16
	m.StepsLeft = b - 1
	yI = Fn168(m, 8528812, hu, hu, 1, l1)
	a = m.M
	b = m.StepsLeft
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	hv = 1
	m.StepsLeft = b - 1
	yK = Fn168(m, 8528791, 20, hv, hv, l1)
	a = m.M
	b = m.StepsLeft
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	yM = Fn168(m, 8521724, 21, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	yN = m.ExcPending
	if yN != 0 {
		goto a
	}
	hw = 1
	m.StepsLeft = b - 1
	yO = Fn168(m, 8530904, 22, hw, hw, l1)
	a = m.M
	b = m.StepsLeft
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	hx = 1
	m.StepsLeft = b - 1
	yQ = Fn168(m, 8527721, 13, hx, hx, l1)
	a = m.M
	b = m.StepsLeft
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
	hy = 1
	m.StepsLeft = b - 1
	yS = Fn168(m, 8530103, 22, hy, hy, l1)
	a = m.M
	b = m.StepsLeft
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	yU = Fn168(m, 8520238, 26, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	yV = m.ExcPending
	if yV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	yW = Fn168(m, 8525376, 25, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	yX = m.ExcPending
	if yX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	yY = Fn168(m, 8525349, 26, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	yZ = m.ExcPending
	if yZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y0 = Fn168(m, 8531574, 18, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	hz = 1
	m.StepsLeft = b - 1
	y2 = Fn168(m, 8531622, 18, hz, hz, l1)
	a = m.M
	b = m.StepsLeft
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y4 = Fn168(m, 8528029, 18, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	y5 = m.ExcPending
	if y5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y6 = Fn168(m, 8527607, 21, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	y7 = m.ExcPending
	if y7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y8 = Fn168(m, 8521880, 22, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	y9 = m.ExcPending
	if y9 != 0 {
		goto a
	}
	hA = 1
	m.StepsLeft = b - 1
	za = Fn168(m, 8529493, 17, hA, hA, l1)
	a = m.M
	b = m.StepsLeft
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zc = Fn168(m, 8525137, 17, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ze = Fn168(m, 8531764, 22, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	zf = m.ExcPending
	if zf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zg = Fn168(m, 8525619, 17, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zi = Fn168(m, 8531787, 22, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	zj = m.ExcPending
	if zj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zk = Fn168(m, 8522395, 18, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	zl = m.ExcPending
	if zl != 0 {
		goto a
	}
	hB = 0
	goto cZ
}
func Fn4123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, d, h, i, j, k int32
	_ = f
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = 0
	m.StepsLeft = a - 1
	f = Fn4525(m, b+24, l1, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if l0&512 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8435481, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = d
	m.StepsLeft = a - 1
	Fn4551(m, 0, 8435481, b+16)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn4610(m, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return
}
func Fn4833(m *base.Module, l0 int32) {
	C := m.StepsLeft
	a := m.M
	var cw, dJ, bh, cx, dK, dL, e0, dM, bf, dN, dO, bi, l, f, d, b int32
	var bj, n, o, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, e1, dP, bG, D, p, j, h int32
	var bH, E, F, bI, bJ, bK, bL, bM, bN, dQ, bO, q, g, e, c, bP int32
	var r, s, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, e2, dR, cc, G, t, k, i, cd int32
	var H, I, ce, cf, cg, ch, ci, cj int32
	var e3, bg, cy, dS, dT, dU, dV, dW, dX, ad, e4, e5, u, e6, v, e7 int64
	var ae, e8, e9, w, fa, x, fb, J, dY, dZ, fc, fd, fe, ff, fg, fh int64
	var fi, fj, af, fk, fl, fm, fn, ag, fo, fp, fq, fr, d0, fs, ft, fu int64
	var fv, fw, fx, fy, fz, ah, fA, fB, fC, fD, ai, fE, fF, fG, fH, d1 int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, aj, fQ, fR, fS, fT, ak, fU, fV int64
	var fW, fX, d2, d3, cz, d4, K, ck, d5, cA, d6, cl, d7, cB, cC, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, al, f6, f7, f8, f9, cD, am, ga, gb int64
	var gc, gd, L, cm, ge, gf, gg, gh, gi, gj, gk, gl, an, gm, gn, gp int64
	var gq, cE, ao, gr, gs, gt, gu, cF, gv, gw, gx, gy, gz, gA, gB, gC int64
	var ap, gD, gE, gF, gG, cG, aq, gH, gI, gJ, gK, cH, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, ar, gT, gU, gV, gW, d8, cI, as, gX, gY, gZ, g0 int64
	var d9, cJ, ea, eb, cK, ec, ed, cL, cM, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, at, g9, ha, hb, hc, cN, au, hd, he, hf, hg, Y, cn, hh, hi int64
	var hj, hk, hl, hm, hn, ho, av, hp, hq, hr, hs, cO, aw, ht, hu, hv int64
	var hw, cP, hx, hy, hz, hA, hB, hC, hD, hE, ax, hF, hG, hH, hI, cQ int64
	var ay, hJ, hK, hL, hM, cR, hN, hO, hP, hQ, hR, hS, hT, hU, az, hV int64
	var hW, hX, hY, ee, aA, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, cS, cT, ef, eg, cU, eh, ei, ej, ek, el, em, en, eo, cV, ep int64
	var co, eq, er, cW, es, et, eu, cX, cY, aB, ib, ic, N, id, O, ie int64
	var cZ, aC, ig, ih, P, ii, Q, ij, Z, cp, ik, il, im, in, io, ip int64
	var iq, ir, aD, is, it, iu, iv, c0, aE, iw, ix, iy, iz, c1, iA, iB int64
	var iC, iD, iE, iF, iG, iH, aF, iI, iJ, iK, iL, c2, aG, iM, iN, iO int64
	var iP, c3, iQ, iR, iS, iT, iU, iV, iW, iX, aH, iY, iZ, i0, i1, ev int64
	var aI, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, aa, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, aJ, jo, jp, y, jq, z, jr, aK, js, jt, A, ju, B, jv int64
	var R, jw, jx, jy, jz, jA, jB, jC, jD, aL, jE, jF, jG, jH, aM, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, aN, jU, jV, jW, jX int64
	var aO, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, aP, ka, kb int64
	var kc, kd, aQ, ke, kf, kg, kh, ew, ex, de, ey, S, cq, ez, df, eA int64
	var cr, eB, dg, dh, ki, kj, kk, kl, km, kn, ko, kp, aR, kq, kr, ks int64
	var kt, di, aS, ku, kv, kw, kx, T, cs, ky, kz, kA, kB, kC, kD, kE int64
	var kF, aT, kG, kH, kI, kJ, dj, aU, kK, kL, kM, kN, dk, kO, kP, kQ int64
	var kR, kS, kT, kU, kV, aV, kW, kX, kY, kZ, dl, aW, k0, k1, k2, k3 int64
	var dm, k4, k5, k6, k7, k8, k9, la, lb, aX, lc, ld, le, lf, eC, dn int64
	var aY, lg, lh, li, lj, eD, do, eE, eF, dp, eG, eH, dq, dr, lk, ll int64
	var lm, ln, lo, lp, lq, lr, aZ, ls, lt, lu, lv, ds, a0, lw, lx, ly int64
	var lz, ab, ct, lA, lB, lC, lD, lE, lF, lG, lH, a1, lI, lJ, lK, lL int64
	var dt, a2, lM, lN, lO, lP, du, lQ, lR, lS, lT, lU, lV, lW, lX, a3 int64
	var lY, lZ, l1, l2, dv, a4, l3, l4, l5, l6, dw, l7, l8, l9, ma, mb int64
	var mc, md, me, a5, mf, mg, mh, mi, eI, a6, mj, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ms, mt, mu, dx, dy, eJ, eK, dz, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, dA, eT, cu, eU, eV, dB, eW, eX, eY, dC, dD, a7, mv int64
	var mw, U, mx, V, my, dE, a8, mz, mA, W, mB, X, mC, ac, cv, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, a9, mL, mM, mN, mO, dF, ba, mP, mQ int64
	var mR, mS, dG, mT, mU, mV, mW, mX, mY, mZ, m0, bb, m1, m2, m3, m4 int64
	var dH, bc, m5, m6, m7, m8, dI, m9, na, nb, nc, nd, ne, nf, ng, bd int64
	var nh, ni, nj, nk, eZ, be, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw int64
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cw + dJ
	bh = l0 + 32
	*(*uint8)(unsafe.Add(a, uint32(cw+bh))) = uint8(dJ)
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bg = e3 + base.I64_extend_i32_u(cw)<<3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dK = cx & 7
	if dK != 0 {
		dL = 8 - dK
		if dL != 0 {
			base.MemoryFill(m, cx+bh, int32(0), dL)
		} else {
		}
		e0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		dM = e0&-8 + 8
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dM
		bf = dM
	} else {
		bf = cx
	}
	dN = bf + bh
	if 57 <= uint32(bf) {
		dO = 64 - bf
		if dO != 0 {
			base.MemoryFill(m, dN, int32(0), dO)
		} else {
		}
		cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
		dS = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		dT = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		dU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		dV = *(*int64)(unsafe.Add(a, uint32(l0)))
		dW = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		dX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		ad = dW ^ dX
		bi = base.I32_wrap_i64(ad)
		l = 13
		f = 2040
		e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[285])))
		d = 255
		b = 3
		e5 = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[286])))
		u = 32
		e6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		v = 48
		e7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		ae = dU ^ (dV - (e4 ^ e5 ^ e6 ^ e7))
		bj = base.I32_wrap_i64(ae)
		n = 21
		e8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[287])))
		o = 5
		e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[288])))
		w = 40
		fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		x = 56
		fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		J = 5
		dY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		dZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		fc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		fd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		fe = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[287])))
		ff = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[288])))
		fg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		fh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[285])))
		fj = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[286])))
		af = dY ^ ((dZ+(fc^(fd^(fe^ff))))*J - (fg ^ (fh ^ (fi ^ fj))))
		bk = base.I32_wrap_i64(af)
		fk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[285])))
		fl = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[286])))
		fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		fn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		ag = dT ^ ((e8^e9^fa^fb+ad)*J - (fk ^ fl ^ fm ^ fn))
		bl = base.I32_wrap_i64(ag)
		fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[287])))
		fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[288])))
		fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		d0 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		fs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		ft = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[287])))
		fv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[288])))
		fw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		fx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[285])))
		fz = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[286])))
		ah = d0 ^ ((fs^(ft^(fu^fv))+ae)*J - (fw ^ (fx ^ (fy ^ fz))))
		bm = base.I32_wrap_i64(ah)
		fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[285])))
		fB = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[286])))
		fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		fD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		ai = dS ^ ((fo^fp^fq^fr+af)*J - (fA ^ fB ^ fC ^ fD))
		bn = base.I32_wrap_i64(ai)
		fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[287])))
		fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[288])))
		fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		d1 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		fI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		fJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		fK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[287])))
		fL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[288])))
		fM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		fN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[285])))
		fP = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[286])))
		aj = d1 ^ ((fI^(fJ^(fK^fL))+ag)*J - (fM ^ (fN ^ (fO ^ fP))))
		bo = base.I32_wrap_i64(aj)
		fQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[285])))
		fR = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[286])))
		fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		ak = cy ^ ((fE^fF^fG^fH+ah)*J - (fQ ^ fR ^ fS ^ fT))
		bp = base.I32_wrap_i64(ak)
		fU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[287])))
		fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[288])))
		fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		d2 = -6510615555426900571
		d3 = dW - (cy ^ d2)
		cz = dU ^ d3
		d4 = dY + cz
		K = -1
		ck = 19
		d5 = dT - (d4 ^ (cz^K)<<(uint(ck)%64))
		cA = d0 ^ d5
		d6 = dS + cA
		cl = 23
		d7 = d1 - (d6 ^ int64(uint64(cA^K)>>(uint(cl)%64)))
		cB = cy ^ d7
		cC = cB + d3
		fY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		fZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		f0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[287])))
		f1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[288])))
		f2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		f3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[285])))
		f5 = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[286])))
		al = cC ^ ((fY^(fZ^(f0^f1))+ai)*J - (f2 ^ (f3 ^ (f4 ^ f5))))
		bq = base.I32_wrap_i64(al)
		f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[285])))
		f7 = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[286])))
		f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		cD = cz - (cC ^ (cB^K)<<(uint(ck)%64))
		am = (fU^fV^fW^fX+aj)*J - (f6 ^ f7 ^ f8 ^ f9) ^ cD
		br = base.I32_wrap_i64(am)
		ga = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[287])))
		gb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[288])))
		gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		L = 7
		cm = cD ^ d4
		ge = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		gf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		gg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[287])))
		gh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[288])))
		gi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		gj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[285])))
		gl = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[286])))
		an = cm ^ ((ge^(gf^(gg^gh))+ak)*L - (gi ^ (gj ^ (gk ^ gl))))
		bs = base.I32_wrap_i64(an)
		gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[285])))
		gn = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[286])))
		gp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		cE = cm + d5
		ao = (ga^gb^gc^gd+al)*L - (gm ^ gn ^ gp ^ gq) ^ cE
		bt = base.I32_wrap_i64(ao)
		gr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[287])))
		gs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[288])))
		gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		cF = cA - (cE ^ int64(uint64(cm^K)>>(uint(cl)%64)))
		gv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		gw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		gx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[287])))
		gy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[288])))
		gz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		gA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[285])))
		gC = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[286])))
		ap = cF ^ ((gv^(gw^(gx^gy))+am)*L - (gz ^ (gA ^ (gB ^ gC))))
		bu = base.I32_wrap_i64(ap)
		gD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[285])))
		gE = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[286])))
		gF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		gG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		cG = cF ^ d6
		aq = (gr^gs^gt^gu+an)*L - (gD ^ gE ^ gF ^ gG) ^ cG
		bv = base.I32_wrap_i64(aq)
		gH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[287])))
		gI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[288])))
		gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		cH = cG + d7
		gL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		gM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		gN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[287])))
		gO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[288])))
		gP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		gQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[285])))
		gS = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[286])))
		ar = cH ^ ((gL^(gM^(gN^gO))+ao)*L - (gP ^ (gQ ^ (gR ^ gS))))
		bw = base.I32_wrap_i64(ar)
		gT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[285])))
		gU = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[286])))
		gV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		gW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		d8 = 81985529216486895
		cI = cB - (cH ^ d8)
		as = (gH^gI^gJ^gK+ap)*L - (gT ^ gU ^ gV ^ gW) ^ cI
		bx = base.I32_wrap_i64(as)
		gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[287])))
		gY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[288])))
		gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		d9 = cC - (cI ^ d2)
		cJ = d9 ^ cD
		ea = cm + cJ
		eb = cE - (ea ^ (cJ^K)<<(uint(ck)%64))
		cK = cF ^ eb
		ec = cG + cK
		ed = cH - (ec ^ int64(uint64(cK^K)>>(uint(cl)%64)))
		cL = cI ^ ed
		cM = cL + d9
		g1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		g2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		g3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[287])))
		g4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[288])))
		g5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		g6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[285])))
		g8 = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[286])))
		at = cM ^ ((g1^(g2^(g3^g4))+aq)*L - (g5 ^ (g6 ^ (g7 ^ g8))))
		by = base.I32_wrap_i64(at)
		g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[285])))
		ha = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[286])))
		hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		cN = cJ - (cM ^ (cL^K)<<(uint(ck)%64))
		au = (gX^gY^gZ^g0+ar)*L - (g9 ^ ha ^ hb ^ hc) ^ cN
		bz = base.I32_wrap_i64(au)
		hd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[287])))
		he = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[288])))
		hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		Y = 9
		cn = cN ^ ea
		hh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		hi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		hj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[287])))
		hk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[288])))
		hl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		hm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[285])))
		ho = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[286])))
		av = cn ^ ((hh^(hi^(hj^hk))+as)*Y - (hl ^ (hm ^ (hn ^ ho))))
		bA = base.I32_wrap_i64(av)
		hp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[285])))
		hq = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[286])))
		hr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		hs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		cO = eb + cn
		aw = (hd^he^hf^hg+at)*Y - (hp ^ hq ^ hr ^ hs) ^ cO
		bB = base.I32_wrap_i64(aw)
		ht = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[287])))
		hu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[288])))
		hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		cP = cK - (cO ^ int64(uint64(cn^K)>>(uint(cl)%64)))
		hx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		hy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		hz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[287])))
		hA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[288])))
		hB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		hC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[285])))
		hE = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[286])))
		ax = cP ^ ((hx^(hy^(hz^hA))+au)*Y - (hB ^ (hC ^ (hD ^ hE))))
		bC = base.I32_wrap_i64(ax)
		hF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[285])))
		hG = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[286])))
		hH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		hI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		cQ = cP ^ ec
		ay = (ht^hu^hv^hw+av)*Y - (hF ^ hG ^ hH ^ hI) ^ cQ
		bD = base.I32_wrap_i64(ay)
		hJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[287])))
		hK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[288])))
		hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		cR = cQ + ed
		hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		hP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[287])))
		hQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[288])))
		hR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		hS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[285])))
		hU = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[286])))
		az = cR ^ ((hN^(hO^(hP^hQ))+aw)*Y - (hR ^ (hS ^ (hT ^ hU))))
		bE = base.I32_wrap_i64(az)
		hV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(l)%32))&f)+uint32(_consts[285])))
		hW = *(*int64)(unsafe.Add(a, uint32(bE&d<<(uint(b)%32))+uint32(_consts[286])))
		hX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		hY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		ee = cL - (cR ^ d8)
		aA = (hJ^hK^hL^hM+ax)*Y - (hV ^ hW ^ hX ^ hY) ^ ee
		bF = base.I32_wrap_i64(aA)
		hZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(n)%32))&f)+uint32(_consts[287])))
		h0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(o)%32))&f)+uint32(_consts[288])))
		h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		h3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[286])))
		h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[285])))
		h5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(n)%32))&f)+uint32(_consts[287])))
		h6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(o)%32))&f)+uint32(_consts[288])))
		h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[288])))
		h8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[287])))
		h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(l)%32))&f)+uint32(_consts[285])))
		ia = *(*int64)(unsafe.Add(a, uint32(bF&d<<(uint(b)%32))+uint32(_consts[286])))
		e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		cS = aA
		cT = ee
		ef = cQ
		eg = cN
		cU = (h3^(h4^(h5^h6))+ay)*Y - (h7 ^ (h8 ^ (h9 ^ ia)))
		eh = cM
		ei = cO
		ej = cn
		ek = cP
		el = cR
		em = hZ ^ h0 ^ h1 ^ h2 + az
		dP = e1 & 1
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			en = em * 9
			if dP&1 != 0 {
				eo = eh - (cT ^ -6510615555426900571)
				cV = eo ^ eg
				ep = ej + cV
				co = -1
				eq = 19
				er = ei - (ep ^ (cV^co)<<(uint(eq)%64))
				cW = er ^ ek
				es = cW + ef
				et = 23
				eu = el - (es ^ int64(uint64(cW^co)>>(uint(et)%64)))
				cX = cT ^ eu
				cY = cX + eo
				aB = cU ^ cY
				bG = base.I32_wrap_i64(aB)
				D = 13
				p = 2040
				ib = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[285])))
				j = 255
				h = 3
				ic = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[286])))
				N = 32
				id = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[287])))
				O = 48
				ie = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[288])))
				cZ = cV - (cY ^ (cX^co)<<(uint(eq)%64))
				aC = en - (ib ^ ic ^ id ^ ie) ^ cZ
				bH = base.I32_wrap_i64(aC)
				E = 21
				ig = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[287])))
				F = 5
				ih = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[288])))
				P = 40
				ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[285])))
				Q = 56
				ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[286])))
				Z = 9
				cp = cZ ^ ep
				ik = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[286])))
				il = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[285])))
				im = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[287])))
				in = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[288])))
				io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[288])))
				ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[287])))
				iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[285])))
				ir = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[286])))
				aD = cp ^ ((ik^(il^(im^in))+cS)*Z - (io ^ (ip ^ (iq ^ ir))))
				bI = base.I32_wrap_i64(aD)
				is = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[285])))
				it = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[286])))
				iu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[287])))
				iv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[288])))
				c0 = cp + er
				aE = (ig^ih^ii^ij+aB)*Z - (is ^ it ^ iu ^ iv) ^ c0
				bJ = base.I32_wrap_i64(aE)
				iw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[287])))
				ix = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[288])))
				iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[285])))
				iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[286])))
				c1 = cW - (c0 ^ int64(uint64(cp^co)>>(uint(et)%64)))
				iA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[286])))
				iB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[285])))
				iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[287])))
				iD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[288])))
				iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[288])))
				iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[287])))
				iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[285])))
				iH = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[286])))
				aF = c1 ^ ((iA^(iB^(iC^iD))+aC)*Z - (iE ^ (iF ^ (iG ^ iH))))
				bK = base.I32_wrap_i64(aF)
				iI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[285])))
				iJ = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[286])))
				iK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[287])))
				iL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[288])))
				c2 = es ^ c1
				aG = (iw^ix^iy^iz+aD)*Z - (iI ^ iJ ^ iK ^ iL) ^ c2
				bL = base.I32_wrap_i64(aG)
				iM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[287])))
				iN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[288])))
				iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[285])))
				iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[286])))
				c3 = c2 + eu
				iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[286])))
				iR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[285])))
				iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[287])))
				iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[288])))
				iU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[288])))
				iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[287])))
				iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[285])))
				iX = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[286])))
				aH = c3 ^ ((iQ^(iR^(iS^iT))+aE)*Z - (iU ^ (iV ^ (iW ^ iX))))
				bM = base.I32_wrap_i64(aH)
				iY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(D)%32))&p)+uint32(_consts[285])))
				iZ = *(*int64)(unsafe.Add(a, uint32(bM&j<<(uint(h)%32))+uint32(_consts[286])))
				i0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[287])))
				i1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[288])))
				ev = cX - (c3 ^ 81985529216486895)
				aI = (iM^iN^iO^iP+aF)*Z - (iY ^ iZ ^ i0 ^ i1) ^ ev
				bN = base.I32_wrap_i64(aI)
				i2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(E)%32))&p)+uint32(_consts[287])))
				i3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(F)%32))&p)+uint32(_consts[288])))
				i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[285])))
				i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[286])))
				i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[286])))
				i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[285])))
				i8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(E)%32))&p)+uint32(_consts[287])))
				i9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(F)%32))&p)+uint32(_consts[288])))
				ja = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[288])))
				jb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[287])))
				jc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(D)%32))&p)+uint32(_consts[285])))
				jd = *(*int64)(unsafe.Add(a, uint32(bN&j<<(uint(h)%32))+uint32(_consts[286])))
				cS = aI
				cT = ev
				ef = c2
				eg = cZ
				cU = (i6^(i7^(i8^i9))+aG)*Z - (ja ^ (jb ^ (jc ^ jd)))
				eh = cY
				ei = c0
				ej = cp
				ek = c1
				el = c3
				em = i2 ^ i3 ^ i4 ^ i5 + aH
				dP = 0
				continue
			}
			break
			break
		}
		base.MemoryFill(m, bh, int32(0), int32(56))
		aa = 0
		c4 = aa
		c5 = aa
		c6 = aa
		c7 = aa
		c8 = aa
		c9 = aa
		da = en ^ dV
		db = cU + dX
		dc = cS - dZ
		dd = aa
	} else {
		dQ = 56 - bf
		if dQ != 0 {
			base.MemoryFill(m, dN, int32(0), dQ)
		} else {
		}
		je = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		jf = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		jg = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		jh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		ji = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		jj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		jk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		jl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		jm = *(*int64)(unsafe.Add(a, uint32(l0)))
		jn = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		c4 = ji
		c5 = jf
		c6 = je
		c7 = jg
		c8 = jh
		c9 = jj
		da = jm
		db = jk
		dc = jl
		dd = jn
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = bg
	aJ = c9 ^ db
	bO = base.I32_wrap_i64(aJ)
	q = 13
	g = 2040
	jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[285])))
	e = 255
	c = 3
	jp = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[286])))
	y = 32
	jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	z = 48
	jr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	aK = da - (jo ^ jp ^ jq ^ jr) ^ c4
	bP = base.I32_wrap_i64(aK)
	r = 21
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[287])))
	s = 5
	jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[288])))
	A = 40
	ju = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	B = 56
	jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	R = 5
	jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	jx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[287])))
	jz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[288])))
	jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[285])))
	jD = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[286])))
	aL = (jw^(jx^(jy^jz))+dc)*R - (jA ^ (jB ^ (jC ^ jD))) ^ c8
	bQ = base.I32_wrap_i64(aL)
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[285])))
	jF = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[286])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	aM = (js^jt^ju^jv+aJ)*R - (jE ^ jF ^ jG ^ jH) ^ c7
	bR = base.I32_wrap_i64(aM)
	jI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[287])))
	jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[288])))
	jK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	jN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[287])))
	jP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[288])))
	jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	jS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[285])))
	jT = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[286])))
	aN = (jM^(jN^(jO^jP))+aK)*R - (jQ ^ (jR ^ (jS ^ jT))) ^ c5
	bS = base.I32_wrap_i64(aN)
	jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[285])))
	jV = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[286])))
	jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	jX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	aO = (jI^jJ^jK^jL+aL)*R - (jU ^ jV ^ jW ^ jX) ^ c6
	bT = base.I32_wrap_i64(aO)
	jY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[287])))
	jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[288])))
	j0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	j3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[287])))
	j5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[288])))
	j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	j8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[285])))
	j9 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[286])))
	aP = (j2^(j3^(j4^j5))+aM)*R - (j6 ^ (j7 ^ (j8 ^ j9))) ^ dd
	bU = base.I32_wrap_i64(aP)
	ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[285])))
	kb = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[286])))
	kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	kd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	aQ = (jY^jZ^j0^j1+aN)*R - (ka ^ kb ^ kc ^ kd) ^ bg
	bV = base.I32_wrap_i64(aQ)
	ke = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[287])))
	kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[288])))
	kg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	ew = -6510615555426900571
	ex = c9 - (bg ^ ew)
	de = c4 ^ ex
	ey = c8 + de
	S = -1
	cq = 19
	ez = c7 - (ey ^ (de^S)<<(uint(cq)%64))
	df = c5 ^ ez
	eA = c6 + df
	cr = 23
	eB = dd - (eA ^ int64(uint64(df^S)>>(uint(cr)%64)))
	dg = bg ^ eB
	dh = dg + ex
	ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	kj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[287])))
	kl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[288])))
	km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	ko = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[285])))
	kp = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[286])))
	aR = dh ^ ((ki^(kj^(kk^kl))+aO)*R - (km ^ (kn ^ (ko ^ kp))))
	bW = base.I32_wrap_i64(aR)
	kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[285])))
	kr = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[286])))
	ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	kt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	di = de - (dh ^ (dg^S)<<(uint(cq)%64))
	aS = (ke^kf^kg^kh+aP)*R - (kq ^ kr ^ ks ^ kt) ^ di
	bX = base.I32_wrap_i64(aS)
	ku = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[287])))
	kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[288])))
	kw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	T = 7
	cs = di ^ ey
	ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	kz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[287])))
	kB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[288])))
	kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	kE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[285])))
	kF = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[286])))
	aT = cs ^ ((ky^(kz^(kA^kB))+aQ)*T - (kC ^ (kD ^ (kE ^ kF))))
	bY = base.I32_wrap_i64(aT)
	kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[285])))
	kH = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[286])))
	kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	kJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	dj = cs + ez
	aU = (ku^kv^kw^kx+aR)*T - (kG ^ kH ^ kI ^ kJ) ^ dj
	bZ = base.I32_wrap_i64(aU)
	kK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[287])))
	kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[288])))
	kM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	dk = df - (dj ^ int64(uint64(cs^S)>>(uint(cr)%64)))
	kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	kP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[287])))
	kR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[288])))
	kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	kU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[285])))
	kV = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[286])))
	aV = dk ^ ((kO^(kP^(kQ^kR))+aS)*T - (kS ^ (kT ^ (kU ^ kV))))
	b0 = base.I32_wrap_i64(aV)
	kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[285])))
	kX = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[286])))
	kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	kZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	dl = dk ^ eA
	aW = (kK^kL^kM^kN+aT)*T - (kW ^ kX ^ kY ^ kZ) ^ dl
	b1 = base.I32_wrap_i64(aW)
	k0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[287])))
	k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[288])))
	k2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	dm = dl + eB
	k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	k5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[287])))
	k7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[288])))
	k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	la = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[285])))
	lb = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[286])))
	aX = dm ^ ((k4^(k5^(k6^k7))+aU)*T - (k8 ^ (k9 ^ (la ^ lb))))
	b2 = base.I32_wrap_i64(aX)
	lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[285])))
	ld = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[286])))
	le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	lf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	eC = 81985529216486895
	dn = dg - (dm ^ eC)
	aY = (k0^k1^k2^k3+aV)*T - (lc ^ ld ^ le ^ lf) ^ dn
	b3 = base.I32_wrap_i64(aY)
	lg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[287])))
	lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[288])))
	li = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	eD = dh - (dn ^ ew)
	do = eD ^ di
	eE = cs + do
	eF = dj - (eE ^ (do^S)<<(uint(cq)%64))
	dp = dk ^ eF
	eG = dl + dp
	eH = dm - (eG ^ int64(uint64(dp^S)>>(uint(cr)%64)))
	dq = dn ^ eH
	dr = dq + eD
	lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	ll = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[287])))
	ln = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[288])))
	lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	lq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[285])))
	lr = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[286])))
	aZ = dr ^ ((lk^(ll^(lm^ln))+aW)*T - (lo ^ (lp ^ (lq ^ lr))))
	b4 = base.I32_wrap_i64(aZ)
	ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[285])))
	lt = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[286])))
	lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	lv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	ds = do - (dr ^ (dq^S)<<(uint(cq)%64))
	a0 = (lg^lh^li^lj+aX)*T - (ls ^ lt ^ lu ^ lv) ^ ds
	b5 = base.I32_wrap_i64(a0)
	lw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[287])))
	lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[288])))
	ly = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	ab = 9
	ct = ds ^ eE
	lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	lB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[287])))
	lD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[288])))
	lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	lG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[285])))
	lH = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[286])))
	a1 = ct ^ ((lA^(lB^(lC^lD))+aY)*ab - (lE ^ (lF ^ (lG ^ lH))))
	b6 = base.I32_wrap_i64(a1)
	lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[285])))
	lJ = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[286])))
	lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	lL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	dt = eF + ct
	a2 = (lw^lx^ly^lz+aZ)*ab - (lI ^ lJ ^ lK ^ lL) ^ dt
	b7 = base.I32_wrap_i64(a2)
	lM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[287])))
	lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[288])))
	lO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	du = dp - (dt ^ int64(uint64(ct^S)>>(uint(cr)%64)))
	lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	lR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[287])))
	lT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[288])))
	lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	lW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[285])))
	lX = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[286])))
	a3 = du ^ ((lQ^(lR^(lS^lT))+a0)*ab - (lU ^ (lV ^ (lW ^ lX))))
	b8 = base.I32_wrap_i64(a3)
	lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[285])))
	lZ = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[286])))
	l1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	l2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	dv = du ^ eG
	a4 = (lM^lN^lO^lP+a1)*ab - (lY ^ lZ ^ l1 ^ l2) ^ dv
	b9 = base.I32_wrap_i64(a4)
	l3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[287])))
	l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[288])))
	l5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	l6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	dw = dv + eH
	l7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	l9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[287])))
	ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[288])))
	mb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	md = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[285])))
	me = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[286])))
	a5 = dw ^ ((l7^(l8^(l9^ma))+a2)*ab - (mb ^ (mc ^ (md ^ me))))
	ca = base.I32_wrap_i64(a5)
	mf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[285])))
	mg = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[286])))
	mh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	eI = dq - (dw ^ eC)
	a6 = (l3^l4^l5^l6+a3)*ab - (mf ^ mg ^ mh ^ mi) ^ eI
	cb = base.I32_wrap_i64(a6)
	mj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(r)%32))&g)+uint32(_consts[287])))
	mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(s)%32))&g)+uint32(_consts[288])))
	ml = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	mm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	mn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[286])))
	mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[285])))
	mp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[287])))
	mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[288])))
	mr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[288])))
	ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[287])))
	mt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(q)%32))&g)+uint32(_consts[285])))
	mu = *(*int64)(unsafe.Add(a, uint32(cb&e<<(uint(c)%32))+uint32(_consts[286])))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dx = a6
	dy = eI
	eJ = dv
	eK = ds
	dz = (mn^(mo^(mp^mq))+a4)*ab - (mr ^ (ms ^ (mt ^ mu)))
	eL = dr
	eM = dt
	eN = ct
	eO = du
	eP = dw
	eQ = mj ^ mk ^ ml ^ mm + a5
	dR = e2 & 1
	for {
		C--
		if C < 0 {
			C = base.StepsOut(m, C)
		}
		eR = eQ * 9
		if dR&1 != 0 {
			eS = eL - (dy ^ -6510615555426900571)
			dA = eS ^ eK
			eT = eN + dA
			cu = -1
			eU = 19
			eV = eM - (eT ^ (dA^cu)<<(uint(eU)%64))
			dB = eV ^ eO
			eW = dB + eJ
			eX = 23
			eY = eP - (eW ^ int64(uint64(dB^cu)>>(uint(eX)%64)))
			dC = dy ^ eY
			dD = dC + eS
			a7 = dz ^ dD
			cc = base.I32_wrap_i64(a7)
			G = 13
			t = 2040
			mv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[285])))
			k = 255
			i = 3
			mw = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[286])))
			U = 32
			mx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[287])))
			V = 48
			my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[288])))
			dE = dA - (dD ^ (dC^cu)<<(uint(eU)%64))
			a8 = eR - (mv ^ mw ^ mx ^ my) ^ dE
			cd = base.I32_wrap_i64(a8)
			H = 21
			mz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[287])))
			I = 5
			mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[288])))
			W = 40
			mB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[285])))
			X = 56
			mC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[286])))
			ac = 9
			cv = dE ^ eT
			mD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[286])))
			mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[285])))
			mF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[287])))
			mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[288])))
			mH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[288])))
			mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[287])))
			mJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[285])))
			mK = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[286])))
			a9 = cv ^ ((mD^(mE^(mF^mG))+dx)*ac - (mH ^ (mI ^ (mJ ^ mK))))
			ce = base.I32_wrap_i64(a9)
			mL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[285])))
			mM = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[286])))
			mN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[287])))
			mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[288])))
			dF = cv + eV
			ba = (mz^mA^mB^mC+a7)*ac - (mL ^ mM ^ mN ^ mO) ^ dF
			cf = base.I32_wrap_i64(ba)
			mP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[287])))
			mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[288])))
			mR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[285])))
			mS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[286])))
			dG = dB - (dF ^ int64(uint64(cv^cu)>>(uint(eX)%64)))
			mT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[286])))
			mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[285])))
			mV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[287])))
			mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[288])))
			mX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[288])))
			mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[287])))
			mZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[285])))
			m0 = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[286])))
			bb = dG ^ ((mT^(mU^(mV^mW))+a8)*ac - (mX ^ (mY ^ (mZ ^ m0))))
			cg = base.I32_wrap_i64(bb)
			m1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[285])))
			m2 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[286])))
			m3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[287])))
			m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[288])))
			dH = eW ^ dG
			bc = (mP^mQ^mR^mS+a9)*ac - (m1 ^ m2 ^ m3 ^ m4) ^ dH
			ch = base.I32_wrap_i64(bc)
			m5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[287])))
			m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[288])))
			m7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[285])))
			m8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[286])))
			dI = dH + eY
			m9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[286])))
			na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[285])))
			nb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[287])))
			nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[288])))
			nd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[288])))
			ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[287])))
			nf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[285])))
			ng = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[286])))
			bd = dI ^ ((m9^(na^(nb^nc))+ba)*ac - (nd ^ (ne ^ (nf ^ ng))))
			ci = base.I32_wrap_i64(bd)
			nh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[285])))
			ni = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[286])))
			nj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[287])))
			nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[288])))
			eZ = dC - (dI ^ 81985529216486895)
			be = (m5^m6^m7^m8+bb)*ac - (nh ^ ni ^ nj ^ nk) ^ eZ
			cj = base.I32_wrap_i64(be)
			nl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(H)%32))&t)+uint32(_consts[287])))
			nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(I)%32))&t)+uint32(_consts[288])))
			nn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[285])))
			no = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[286])))
			np = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[286])))
			nq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[285])))
			nr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[287])))
			ns = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[288])))
			nt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[288])))
			nu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[287])))
			nv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(G)%32))&t)+uint32(_consts[285])))
			nw = *(*int64)(unsafe.Add(a, uint32(cj&k<<(uint(i)%32))+uint32(_consts[286])))
			dx = be
			dy = eZ
			eJ = dH
			eK = dE
			dz = (np^(nq^(nr^ns))+bc)*ac - (nt ^ (nu ^ (nv ^ nw)))
			eL = dD
			eM = dF
			eN = cv
			eO = dG
			eP = dI
			eQ = nl ^ nm ^ nn ^ no + bd
			dR = 0
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dz + db
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx - dc
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR ^ da
	m.StepsLeft = C
	return
}
func Fn4992(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dI, g0, W, dJ, dK, b, C, aL, n, L, z, A, am, v, N, cq int32
	var dL, dM, an, X, cr, cs, g1, dN, ct, cu, dO, dP, s, D, E, Y int32
	var Z, g2, dQ, g3, cv, d, cw, aM, i, dR, g4, aN, ao, g5, g6, g7 int32
	var g8, cx, aO, g9, ha, hb, cy, aP, hc, aQ, hd, cz, cA, cB, dS, dT int32
	var cC, cD, cE, dU, ap, aR, dV, aS, cF, dW, aa, cG, dX, he, aT, hf int32
	var cH, hg, cI, hh, hi, hj, aU, hk, cJ, hl, aV, dY, hm, dZ, d0, d1 int32
	var d2, cK, cL, aW, cM, cN, aq, cO, cP, d3, d4, hn, ho, ar, aX, d5 int32
	var hp, as, hq, ab, cQ, F, B, G, cR, cS, d6, aY, d7, hr, d8, aZ int32
	var hs, d9, ea, ac, cT, ht, eb, ec, ed, ee, ef, cU, a0, cV, cW, eg int32
	var eh, cX, ei, ej, ek, el, em, en, hu, eo, ep, hv, hw, hx, at, au int32
	var hy, eq, hz, cY, q, er, e, o, es, hA, hB, hC, ad, hD, t, cZ int32
	var a1, hE, av, hF, et, c0, eu, hG, c1, hH, ev, p, w, c2, hI, a2 int32
	var hJ, ew, hK, a3, hL, a4, ex, hM, a5, O, a6, ae, a7, a8, ey, hN int32
	var ez, hO, a9, aw, eA, hP, c3, eB, H, eC, eD, ax, ba, bb, bc, bd int32
	var be, bf, eE, hQ, eF, hR, hS, hT, c4, bg, bh, eG, hU, bi, I, eH int32
	var eI, eJ, eK, eL, eM, eN, bj, c5, g, eO, ay, eP, hV, eQ, bk, hW int32
	var hX, hY, x, P, bl, af, bm, bn, hZ, h0, eR, bo, h1, h2, eS, eT int32
	var eU, h3, eV, bp, h4, h5, eW, eX, h6, eY, h7, eZ, bq, ag, br, bs int32
	var bt, bu, c6, h8, e0, bv, h9, ia, e1, c7, ib, e2, e3, e4, ic, e5 int32
	var id, e6, ie, ig, ih, c8, bw, bx, e7, e8, ii, c9, da, by, db, dc int32
	var dd, az, e9, fa, de, ij, fb, bz, ik, il, fc, bA, fd, fe, im, ff int32
	var df, dg, in, fg, io, fh, ip, fi, iq, fj, bB, ir, is, it, Q, R int32
	var fk, fl, iu, dh, ah, iv, f, r, fm, fn, fo, bC, iw, ix, u, di int32
	var bD, iy, dj, iz, dk, iA, bE, iB, y, S, bF, bG, iC, bH, fp, iD int32
	var ai, bI, bJ, iE, iF, fq, bK, iG, iH, fr, fs, ft, iI, fu, bL, iJ int32
	var iK, fv, fw, iL, fx, iM, fy, bM, aA, fz, iN, dl, fA, bN, aj, bO int32
	var bP, bQ, bR, dm, iO, fB, bS, iP, iQ, fC, dn, iR, fD, fE, fF, iS int32
	var fG, iT, fH, iU, iV, iW, do, bT, bU, fI, fJ, iX, dp, dq, bV, dr int32
	var ds, dt, aB, fK, fL, du, iY, fM, bW, iZ, i0, fN, bX, fO, fP, i1 int32
	var fQ, dv, dw, i2, fR, i3, fS, i4, fT, bY, J, i5, i6, fU, bZ, i7 int32
	var i8, i9, fV, dx, ja, fW, jb, fX, jc, fY, jd, fZ, b0, je, jf, jg int32
	var T, U, f0, f1, jh, dy, ak, ji, V, b1, jj, k, jk, jl, jm, jn int32
	var jo, f2, jp, f3, jq, jr, K, f4, js, aC, b2, b3, jt, f5, aD, aE int32
	var aF, aG, aH, aI, aJ, dz, dA, dB, dC, ju, h, b4, l, j, b5, b6 int32
	var f6, f7, dD, f8, b7, al, f9, ga, gb, gc, jv, gd, jw, ge, gf, gg int32
	var gh, jx, jy, jz, jA, gi, jB, jC, jD, gj, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, jM, gk, jN, jO, jP, jQ, jR, gl, gm, gn, gp, jS, jT, jU int32
	var jV, gq, jW, jX, gr, jY, jZ, j0, j1, j2, j3, j4, j5, gs, j6, j7 int32
	var j8, j9, ka, gt, gu, kb, dE, gv, gw, gx, kc, dF, kd, gy, ke, gz int32
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, kf, b8, b9, ca int32
	var cb, cc, aK, cd, ce, gM, kg, kh, gN, ki, gO, gP, gQ, gR, gS, gT int32
	var cf, cg, ch, ci, cj, ck, cl, dG, cm, cn, gU, co, gV, gW, kj, gX int32
	var kk, dH, cp, kl, km, kn int32
	var gY, gZ, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int64
	var kC float64
	_, _, _, _, _, _ = jE, jH, jY, j1, j4, j7
	dI = 0
	gY = 0
	g0 = m.G0
	W = g0 - 3440
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W)+3432)) = gY
	*(*int64)(unsafe.Add(a, uint32(W)+3424)) = gY
	dJ = W + 16
	dK = W + 3216
	b = l0
	C = -2
	aL = dJ
	n = W
	L = dK
	z = dI
	A = dK
	am = 200
	v = l0 + 32
	N = dI
	cq = dJ
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(z)
	if uint32(A+am-1) <= uint32(L) {
		goto bg
	}
	s = aL
	D = L
	E = A
	Y = am
	Z = cq
bh:
	if z == 16 {
		gO = C
		gP = s
		gQ = n
		gR = D
		gS = E
		gT = N
		goto ak
	}
	gZ = int64(1) << (uint(base.I64_extend_i32_u(z)) % 64)
	if gZ&771450936318 != 0 {
		aD = b
		aE = C
		aF = s
		aG = n
		aH = D
		aI = z
		aJ = E
		dz = Y
		dA = v
		dB = N
		dC = Z
		goto N
	}
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[289]))))
	if C != -2 {
		K = C
		goto O
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g3 = *(*int32)(unsafe.Add(a, uint32(b)))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = g3
	cw = dQ
	aM = dQ
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if cv <= 1 {
		goto bi
	}
	if cv != 2 {
		eK = d
		goto am
	}
	eL = d
bj:
	eM = eL
	eN = 1
bk:
	bj = eM
	c5 = eN
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if c5 == 0 {
		goto bl
	}
	f = bj
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(r) <= 223 {
		goto bm
	}
	if uint32(r) <= 239 {
		goto bn
	}
	if r == 240 {
		goto bo
	}
	if uint32(r) < 244 {
		goto bp
	}
	if r != 244 {
		goto ao
	}
	bD = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	iy = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -112 <= iy {
		J = bD
		goto k
	}
	bH = bD
ap:
	fp = f + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	iD = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -64 <= iD {
		bY = bH
		goto P
	}
	bM = bH
	aA = fp
Q:
	fz = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fz
	iN = int32(*(*int8)(unsafe.Add(a, uint32(aA)+1)))
	if -64 <= iN {
		bY = bM
		goto P
	}
	dl = fz
aq:
	fA = dl + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	f = fA
	goto E
ar:
	if cn != -2 {
		goto bq
	}
br:
	dH = gU - dG<<4
	cp = gV - dG
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cm != cp {
		goto bt
	}
	if co+3216 != cm {
		goto bu
	}
bv:
	m.G0 = co + 3440
	m.StepsLeft = c
	return gW
F:
	dG = cf
	cm = ck
	cn = cg
	gU = ch
	co = ci
	gV = cj
	gW = cl
	goto ar
ak:
	cf = 0
	cg = gO
	ch = gP
	ci = gQ
	cj = gR
	ck = gS
	cl = gT
	goto F
G:
	cd = b9
	ce = cb
	gM = cc
bw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ce == aK {
		goto bx
	}
	kg = int32(*(*int8)(unsafe.Add(a, uint32(gM)+uint32(_consts[290]))))
	m.StepsLeft = c - 1
	Fn4997(m, kg, cd)
	a = m.M
	c = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto e
	}
	gN = ce - 1
	ki = int32(*(*int8)(unsafe.Add(a, uint32(gN))))
	cd = cd - 16
	ce = gN
	gM = ki
	goto bw
n:
	gL = b5 - al
	kf = int32(*(*int8)(unsafe.Add(a, uint32(gL))))
	b8 = b4
	b9 = l - al<<4
	ca = j
	cb = gL
	cc = kf
	aK = b6
	goto G
as:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = gK
	goto n
by:
	gK = 1
	goto as
at:
	goto by
au:
	b = gz
	C = gA
	aL = gJ
	n = gB
	L = gC + 1
	z = gD
	A = gE
	am = gF
	v = gG
	N = gH
	cq = gI
	goto bf
f:
	dE = l - al<<4
	kA = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(dE)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(dE)+16)) = kB
	gv = b5 - al
	gw = int32(*(*int8)(unsafe.Add(a, uint32(gv))))
	gx = int32(*(*int8)(unsafe.Add(a, uint32(b7)+uint32(_consts[291]))))
	kc = int32(*(*int8)(unsafe.Add(a, uint32(gx)+uint32(_consts[292]))))
	dF = gw + kc
	if 26 < uint32(dF) {
		goto av
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[293]))))
	if kd != gw&255 {
		goto av
	}
	gy = dF + 10377184
bz:
	ke = int32(*(*int8)(unsafe.Add(a, uint32(gy))))
	gz = h
	gA = b4
	gB = j
	gC = gv
	gD = ke
	gE = b6
	gF = f6
	gG = f7
	gH = dD
	gI = f8
	gJ = dE + 16
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(j))) = 10170688
	goto f
bA:
	dG = 0
	cm = X
	cn = C
	gU = dP
	co = n
	gV = dO
	gW = 1
	goto ar
ax:
	gt = 2
	gu = 0
	kb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if kb != 0 {
		cf = gu
		cg = C
		ch = aL
		ci = n
		cj = L
		ck = A
		cl = gt
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 4
	cf = gu
	cg = C
	ch = aL
	ci = n
	cj = L
	ck = A
	cl = gt
	goto F
bg:
	if 9999 < am {
		goto ax
	}
	dL = 10000
	dM = am << 1
	if dL <= dM {
		goto bB
	}
	an = dM
bC:
	m.StepsLeft = c - 1
	X = Fn6155(m, an*17+15)
	a = m.M
	c = m.StepsLeft
	if X == 0 {
		goto ax
	}
	cr = L - A
	cs = cr + 1
	if cs != 0 {
		goto bD
	}
bE:
	g1 = base.I32_div_s(an+15, int32(16))
	dN = 4
	ct = X + g1<<(uint(dN)%32)
	cu = cs << (uint(dN) % 32)
	if cu != 0 {
		goto bF
	}
bG:
	if n+3216 != A {
		goto bH
	}
bI:
	dO = X + cr
	dP = ct + cu - 16
	if an-1 <= cr {
		goto bA
	}
	s = dP
	D = dO
	E = X
	Y = an
	Z = ct
	goto bh
bB:
	an = dL
	goto bC
bD:
	base.MemoryCopy(m, X, A, cs)
	goto bE
bF:
	base.MemoryCopy(m, ct, cq, cu)
	goto bG
bH:
	m.StepsLeft = c - 1
	Fn6156(m, A)
	a = m.M
	c = m.StepsLeft
	goto bI
bJ:
	ka = *(*int32)(unsafe.Add(a, uint32(aD)+60))
	if ka != 0 {
		b8 = aE
		b9 = aF
		ca = aG
		cb = aH
		cc = aI
		aK = aJ
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+60)) = 4
	b8 = aE
	b9 = aF
	ca = aG
	cb = aH
	cc = aI
	aK = aJ
	goto G
ay:
	al = int32(*(*int8)(unsafe.Add(a, uint32(b7)+uint32(_consts[294]))))
	f9 = s + (1-al)<<4
	ks = *(*int64)(unsafe.Add(a, uint32(f9)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(f9)))
	*(*int64)(unsafe.Add(a, uint32(j))) = kt
	ga = 2
	switch b7 - ga {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	default:
		goto f
	case 4, 12:
		gK = ga
		goto as
	case 5:
		goto bN
	case 7:
		goto bO
	case 8:
		goto bP
	case 9:
		goto bQ
	case 10:
		goto bR
	case 13:
		goto bS
	case 15:
		goto bT
	case 16:
		goto bU
	}
N:
	if gZ&328041767937 != 0 {
		goto bJ
	}
	ju = int32(*(*int8)(unsafe.Add(a, uint32(aI)+uint32(_consts[295]))))
	h = aD
	b4 = aE
	l = aF
	j = aG
	b5 = aH
	b6 = aJ
	f6 = dz
	f7 = dA
	dD = dB
	f8 = dC
	b7 = ju
	goto ay
O:
	if K <= 0 {
		goto bV
	}
	if K == 256 {
		goto bW
	}
	if 266 < uint32(K) {
		aC = K
		b2 = 2
		goto az
	}
	js = int32(*(*int8)(unsafe.Add(a, uint32(K)+uint32(_consts[296]))))
	aC = K
	b2 = js
az:
	b3 = g2 + b2
	if 26 < uint32(b3) {
		aD = b
		aE = aC
		aF = s
		aG = n
		aH = D
		aI = z
		aJ = E
		dz = Y
		dA = v
		dB = N
		dC = Z
		goto N
	}
	jt = int32(*(*int8)(unsafe.Add(a, uint32(b3)+uint32(_consts[293]))))
	if b2 != jt {
		aD = b
		aE = aC
		aF = s
		aG = n
		aH = D
		aI = z
		aJ = E
		dz = Y
		dA = v
		dB = N
		dC = Z
		goto N
	}
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(b3)+uint32(_consts[297]))))
	if b3 != 20 {
		goto bX
	}
	h = b
	b4 = aC
	l = s
	j = n
	b5 = D
	b6 = E
	f6 = Y
	f7 = v
	dD = N
	f8 = Z
	b7 = 0 - f5
	goto ay
d:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if jk != 2961 {
		goto H
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if jl != 2962 {
		goto H
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if jm != 2963 {
		goto H
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if jn != 2964 {
		goto H
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if jo == 0 {
		goto aA
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(v)))
	jp = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = jp - 1
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	if f3 != 0 {
		goto aA
	}
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = c - 1
	Fn4610(m, jq)
	a = m.M
	c = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto e
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(n)+3432)) = 0
	K = k
	goto O
A:
	m.StepsLeft = c - 1
	kC = Fn92(m, d, 0)
	a = m.M
	c = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = kC
	k = 262
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 4
	k = 266
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 5
	k = 266
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = b1 + 1
	k = 266
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 4
	k = 266
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto o
c:
	V = e + 1
	goto p
am:
	eM = eK
	eN = 0
	goto bk
aB:
	e = er
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(o) <= 223 {
		goto bY
	}
	if uint32(o) <= 239 {
		goto bZ
	}
	if o == 240 {
		goto b0
	}
	if uint32(o) < 244 {
		goto b1
	}
	if o != 244 {
		goto aC
	}
	a1 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	hE = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -112 <= hE {
		I = a1
		goto l
	}
	a4 = a1
aD:
	ex = e + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	hM = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -64 <= hM {
		bi = a4
		goto R
	}
	a9 = a4
	aw = ex
S:
	eA = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	hP = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	if -64 <= hP {
		bi = a9
		goto R
	}
	c3 = eA
aE:
	eB = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	e = eB
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = cY
	goto i
B:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ht = base.B2i32(cT == 45)
	if cT == 45 {
		goto b2
	}
	eb = 0
b3:
	ec = eb - d + ac
	if uint32(ec) < 10 {
		goto aF
	}
	if ec != 10 {
		goto aG
	}
	ed = d + ht
	ee = 8551303
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if ef == 0 {
		goto b4
	}
	cU = ed + 1
	a0 = ee
	cV = 9
	cW = ef
b5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = 0
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if base.B2i32(cV == eg)|(base.B2i32(cW != eh)|base.B2i32(eh == eg)) != 0 {
		ek = a0
		el = cW
		goto b6
	}
	cX = 1
	ei = a0 + cX
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if ej != 0 {
		cU = cU + cX
		a0 = ei
		cV = cV - cX
		cW = ej
		goto b5
	}
	ek = ei
	el = 0
b6:
	em = ek
	en = el
b7:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	eo = en - hu
	if eo < 0 {
		goto aF
	}
	ep = 0
	if base.B2i32(eo == ep)&base.B2i32(cT == 45) == ep {
		goto aG
	}
aF:
	m.StepsLeft = c - 1
	hv = Fn6128(m, d, 0, 10)
	a = m.M
	c = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hv
	k = 261
	goto d
aH:
	if d9 != 0 {
		goto g
	}
	ac = ea
	goto B
U:
	d6 = G + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if uint32(aY) <= 44 {
		goto b8
	}
	if aY == 45 {
		goto aI
	}
	if 10 <= uint32((aY-48)&255) {
		goto V
	}
	d8 = d6
b9:
	aZ = d8 + 1
ca:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if uint32((hs-48)&255) < 10 {
		aZ = aZ + 1
		goto ca
	}
	goto A
cb:
	if cQ&223 != 69 {
		goto A
	}
	G = ab
	cR = 0
	cS = 3
	goto U
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	d9 = F
	ea = B
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if 9 < uint32((hq-48)&255) {
		F = 0
		B = as
		goto m
	}
	ab = as + 2
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 68 < uint32(cQ) {
		goto cb
	}
	if uint32((cQ-48)&255) < 10 {
		ab = ab + 1
		goto cc
	}
	goto A
cd:
	d5 = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	hp = int32(*(*int8)(unsafe.Add(a, uint32(ar)+1)))
	if hp < -64 {
		q = d5
		goto h
	}
	cY = aX
	goto T
ce:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(i) <= 93 {
		goto cf
	}
	if uint32(i) <= 125 {
		goto cg
	}
	if uint32(i) <= 236 {
		goto ch
	}
	if uint32(i) <= 240 {
		goto ci
	}
	if uint32(i) < 244 {
		goto cj
	}
	if i == 244 {
		goto ck
	}
cl:
	cY = d + 1
	goto T
bi:
	if cv != 1 {
		goto ce
	}
	er = d
	goto aB
J:
	goto cd
aK:
	cL = d
	cM = d0
	aq = d2
	cP = d1
	cK = cL
	aW = cM
	cN = aq
	cO = cP
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cN == 0 {
		goto cm
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(cO&255)+uint32(_consts[298]))))
	if ho&64 == 0 {
		d = aW
		cw = aW
		aM = cO
		goto al
	}
	cL = aW
	aq = 0
	cK = cL
	cN = aq
	goto aL
cn:
	d0 = cz
	d1 = cA
	d2 = 1
	goto aK
aM:
	d0 = cw
	d1 = aM
	d2 = 0
	goto aK
aN:
	k = dZ
	goto d
co:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	dZ = 44
	goto aN
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	k = 259
	goto d
W:
	dY = d + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = dY
	hm = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= hm {
		cY = aV
		goto T
	}
	ar = dY
	aX = aV
	goto J
cq:
	cJ = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((hl+112)&255) {
		goto i
	}
	aV = cJ
	goto W
aO:
	aU = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	hk = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= hk {
		goto i
	}
	ar = aU
	aX = aU
	goto J
cr:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if hi != 117 {
		F = cy
		B = aP
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if hj == 101 {
		goto cp
	}
	F = cy
	B = aP
	goto m
ck:
	cI = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	hh = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if hh < -112 {
		aV = cI
		goto W
	}
	goto i
cj:
	cH = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	hg = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= hg {
		goto i
	}
	aV = cH
	goto W
cs:
	aT = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	hf = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= hf {
		goto i
	}
	ar = aT
	aX = aT
	goto J
ct:
	dX = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	he = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if he < -64 {
		q = dX
		goto h
	}
	goto i
cu:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	k = 125
	goto d
cv:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	k = 123
	goto d
cw:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	k = 93
	goto d
cx:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	k = 91
	goto d
cy:
	if aR&223 != 69 {
		ac = aS
		goto B
	}
	G = aS
	cR = 1
	cS = 0
	goto U
aP:
	dW = 1
	aa = cF + dW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	if uint32(cG) <= 68 {
		goto cz
	}
	if cG&223 != 69 {
		ac = aa
		goto B
	}
	G = aa
	cR = dW
	cS = 0
	goto U
aQ:
	ap = dU + 1
cA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	dV = ap + 1
	if 245 < uint32((aR-58)&255) {
		ap = dV
		goto cA
	}
	aS = dV - 1
	if 68 < uint32(aR) {
		goto cy
	}
	if aR != 46 {
		ac = aS
		goto B
	}
	as = aS
	goto aJ
cB:
	cD = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(cE) < 48 {
		goto g
	}
	if cE == 48 {
		cF = cD
		goto aP
	}
	if 57 < uint32(cE) {
		goto g
	}
	dU = cD
	goto aQ
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	cC = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	er = cC
	goto aB
aR:
	dT = cB + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	d = dT
	cw = cB
	aM = dS
	goto al
cD:
	cz = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cz
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cA != 10 {
		goto cn
	}
	cB = cz
	dS = cA
	goto aR
cf:
	if uint32(i) <= 34 {
		goto cE
	}
	if uint32(i) <= 48 {
		goto cF
	}
	if uint32(i) <= 90 {
		goto cG
	}
	switch i - 91 {
	case 0:
		goto cx
	default:
		q = d
		goto h
	case 2:
		goto cw
	}
cE:
	if uint32(i) <= 12 {
		goto cH
	}
	if uint32(i) <= 31 {
		goto cI
	}
	switch i - 32 {
	case 0:
		goto aM
	default:
		q = d
		goto h
	case 2:
		goto cC
	}
cH:
	if uint32(i) <= 8 {
		goto cJ
	}
	if i == 9 {
		goto aM
	}
	if 11 <= uint32(i) {
		b1 = d
		goto I
	}
	cB = d
	dS = aM
	goto aR
cJ:
	if i != 0 {
		b1 = d
		goto I
	}
	dR = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(g4) < uint32(dR) {
		dZ = 265
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 3
	k = 266
	goto d
cI:
	if i == 13 {
		goto cD
	}
	b1 = d
	goto I
cF:
	if uint32(i) <= 44 {
		goto cK
	}
	switch i - 45 {
	case 0:
		goto cB
	default:
		q = d
		goto h
	case 3:
		cF = d
		goto aP
	}
cK:
	if i == 44 {
		goto co
	}
	q = d
	goto h
cG:
	if uint32(i) < 58 {
		dU = d
		goto aQ
	}
	if i != 58 {
		q = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	k = 58
	goto d
cg:
	if uint32(i) <= 115 {
		goto cL
	}
	if uint32(i) <= 122 {
		goto cM
	}
	switch i - 123 {
	case 0:
		goto cv
	default:
		q = d
		goto h
	case 2:
		goto cu
	}
cL:
	if uint32(i) <= 102 {
		goto cN
	}
	if i != 110 {
		q = d
		goto h
	}
	cx = 1
	aO = d + cx
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g9 != 117 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ha != 108 {
		F = cx
		B = aO
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if hb != 108 {
		F = cx
		B = aO
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	k = 258
	goto d
cN:
	if i != 102 {
		q = d
		goto h
	}
	aN = 1
	ao = d + aN
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g5 != 97 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if g6 != 108 {
		F = aN
		B = ao
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if g7 != 115 {
		F = aN
		B = ao
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if g8 != 101 {
		F = aN
		B = ao
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5
	k = 260
	goto d
cM:
	if i != 116 {
		q = d
		goto h
	}
	cy = 1
	aP = d + cy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hc == 114 {
		goto cr
	}
	goto g
ch:
	if uint32(i) <= 193 {
		goto cO
	}
	if uint32(i) < 224 {
		goto ct
	}
	if i != 224 {
		goto aO
	}
	aQ = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hd&224 != 160 {
		goto i
	}
	ar = aQ
	aX = aQ
	goto J
cO:
	if 0 <= base.I32_extend8_s(i) {
		q = d
		goto h
	}
	goto cl
ci:
	switch i - 237 {
	case 0:
		goto cs
	default:
		goto aO
	case 3:
		goto cq
	}
cz:
	if cG == 46 {
		as = aa
		goto aJ
	}
	ac = aa
	goto B
cm:
	d3 = 1
	d4 = cK + d3
	*(*int32)(unsafe.Add(a, uint32(b))) = d4
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+1)))
	cM = d4
	aq = d3
	cP = hn
	aW = cM
	cN = aq
	cO = cP
	goto aL
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if cR == 0 {
		goto A
	}
	d9 = cS
	ea = G
	goto aH
aI:
	d7 = G + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if 246 <= uint32((hr-58)&255) {
		d8 = d7
		goto b9
	}
	goto V
b8:
	if aY != 43 {
		goto V
	}
	goto aI
aG:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if hx&2 != 0 {
		goto cP
	}
	goto A
b2:
	eb = -1
	goto b3
b4:
	em = ee
	en = 0
	goto b7
e:
	m.StepsLeft = c
	return 0
cP:
	at = ac - d
	m.StepsLeft = c - 1
	au = Fn4609(m, at&-8+24)
	a = m.M
	c = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = 94489280513
	eq = au + 16
	if at != 0 {
		goto cQ
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(at+eq))) = uint8(hz)
	k = 263
	goto d
cQ:
	base.MemoryCopy(m, eq, d, at)
	goto cR
l:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eH&3145728 != 0 {
		goto cS
	}
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	I = bi
	goto l
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	k = 266
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 6
	goto aS
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 11
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if uint32(bh) <= 64 {
		goto cT
	}
	if uint32(bh) < 71 {
		goto aT
	}
	if uint32((bh-103)&255) < 250 {
		goto j
	}
aT:
	eG = e + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = eG
	hU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hU + 8
	e = eG
	goto q
cU:
	if uint32(bg) < 71 {
		goto X
	}
	if uint32((bg-103)&255) < 250 {
		goto j
	}
	goto X
cV:
	if uint32(bf) < 71 {
		goto j
	}
	if 6 <= uint32((bf-97)&255) {
		V = ax
		goto p
	}
	goto j
Y:
	eF = e + 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(b))) = eF
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if hR != 92 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if hS != 117 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 8
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if hT&223 != 68 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 9
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if base.B2i32(uint32(c4) < 67)|base.B2i32(uint32((c4-103)&255) < 252)&base.B2i32(71 <= uint32(c4)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 10
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if 64 < uint32(bg) {
		goto cU
	}
	if uint32((bg-58)&255) < 246 {
		goto j
	}
	goto X
cW:
	if uint32(be) < 71 {
		goto Y
	}
	if 6 <= uint32((be-97)&255) {
		goto c
	}
	goto Y
Z:
	eE = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = eE
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hQ + 3
	e = eE
	goto q
cX:
	if uint32(bc) < 71 {
		goto Z
	}
	if 6 <= uint32((bc-97)&255) {
		goto c
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bf) {
		goto cV
	}
	if 10 <= uint32((bf-48)&255) {
		V = ax
		goto p
	}
	goto j
cY:
	if uint32(ba) < 71 {
		goto aa
	}
	if 6 <= uint32((ba-97)&255) {
		V = ax
		goto p
	}
	goto aa
aU:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(bd) <= 64 {
		goto cZ
	}
	if uint32(bd) < 71 {
		goto aV
	}
	if 6 <= uint32((bd-97)&255) {
		goto c
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(be) {
		goto cW
	}
	if 10 <= uint32((be-48)&255) {
		goto c
	}
	goto Y
c0:
	if uint32((H-58)&255) < 7 {
		goto c
	}
	goto aU
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(bb) <= 64 {
		goto c1
	}
	if uint32(bb) < 71 {
		goto aW
	}
	if 6 <= uint32((bb-97)&255) {
		goto c
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bc) {
		goto cX
	}
	if 10 <= uint32((bc-48)&255) {
		goto c
	}
	goto Z
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(H) <= 66 {
		goto c2
	}
	if uint32(H) <= 96 {
		goto c3
	}
	if uint32(H) < 99 {
		goto aU
	}
	eD = e + 1
	if 103 <= uint32(H) {
		V = eD
		goto p
	}
	ax = eD
c4:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(ba) {
		goto cY
	}
	if 10 <= uint32((ba-48)&255) {
		V = ax
		goto p
	}
	goto aa
c5:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(O) <= 57 {
		goto c6
	}
	if 70 < uint32(O) {
		goto c7
	}
	if uint32(O) < 65 {
		goto c
	}
	goto r
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(a5) <= 64 {
		goto c8
	}
	if uint32(a5) < 71 {
		goto r
	}
	if 6 <= uint32((a5-97)&255) {
		goto c
	}
	goto r
c9:
	if w == 48 {
		goto c5
	}
	goto K
b0:
	a3 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 48 <= uint32((hL+112)&255) {
		I = a3
		goto l
	}
	a4 = a3
	goto aD
da:
	if cZ&-32 != -96 {
		I = t
		goto l
	}
	a9 = t
	aw = t
	goto S
db:
	if uint32(w) <= 99 {
		goto dc
	}
	if w == 100 {
		goto aX
	}
	if 103 <= uint32(w) {
		goto c
	}
	goto K
dd:
	if uint32(w) < 65 {
		goto c
	}
	if w != 68 {
		goto K
	}
	goto aX
s:
	ew = e + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	hK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hK + 1
	e = ew
	goto q
de:
	if p != 98 {
		goto o
	}
	goto s
b1:
	a2 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= hJ {
		I = a2
		goto l
	}
	a4 = a2
	goto aD
df:
	if -96 <= cZ {
		I = t
		goto l
	}
	a9 = t
	aw = t
	goto S
dg:
	c2 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	hI = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= hI {
		I = c2
		goto l
	}
	c3 = c2
	goto aE
aC:
	bi = e + 1
	goto R
dh:
	if 194 <= uint32(o) {
		goto dg
	}
	goto aC
di:
	ev = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(b))) = ev
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32(p) <= 101 {
		goto dj
	}
	if uint32(p) <= 113 {
		goto dk
	}
	if uint32(p) <= 115 {
		goto dl
	}
	if p == 116 {
		goto s
	}
	if 118 <= uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 68 < uint32(w) {
		goto db
	}
	if 57 < uint32(w) {
		goto dd
	}
	if 48 <= uint32(w) {
		goto c9
	}
	goto c
dm:
	m.StepsLeft = c - 1
	av = Fn4609(m, ad&-8+24)
	a = m.M
	c = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ad
	et = 0
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(av))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	c0 = av + 16
	*(*uint8)(unsafe.Add(a, uint32(c0+ad))) = uint8(et)
	eu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eu|hG != 0 {
		goto dn
	}
	if ad != 0 {
		goto do
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	k = 263
	goto d
bY:
	if uint32(o) <= 91 {
		goto dq
	}
	if o == 92 {
		goto di
	}
	if base.I32_extend8_s(o) < 0 {
		goto dh
	}
dr:
	c3 = e
	goto aE
dq:
	if uint32(o) < 32 {
		b1 = e
		goto I
	}
	if o != 34 {
		goto dr
	}
	es = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	hA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = hA + (hB + hC ^ -1 + es)
	if ad != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	hD = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hD
	k = 264
	goto d
bZ:
	t = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if o == 224 {
		goto da
	}
	if o == 237 {
		goto df
	}
	if -64 <= cZ {
		I = t
		goto l
	}
	a9 = t
	aw = t
	goto S
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	if eu == 0 {
		eK = c1
		goto am
	}
	eL = c1
	goto bj
do:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, c0, hH, ad)
	goto dp
dj:
	if uint32(p) <= 47 {
		goto ds
	}
	if 92 < uint32(p) {
		goto de
	}
	if p != 92 {
		goto o
	}
	goto s
ds:
	if p == 34 {
		goto s
	}
	if p != 47 {
		goto o
	}
	goto s
dk:
	if p&119 != 102 {
		goto o
	}
	goto s
dl:
	if p != 114 {
		goto o
	}
	goto s
dc:
	if 230 <= uint32((w-97)&255) {
		goto c
	}
	goto K
c8:
	if 10 <= uint32((a5-48)&255) {
		goto c
	}
	goto r
ab:
	ez = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = ez
	hO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hO + 4
	e = ez
	goto q
dt:
	if uint32(a7) < 71 {
		goto ab
	}
	if 6 <= uint32((a7-97)&255) {
		goto c
	}
	goto ab
du:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if uint32(a8) <= 64 {
		goto dv
	}
	if uint32(a8) < 71 {
		goto aY
	}
	if 6 <= uint32((a8-97)&255) {
		goto c
	}
aY:
	ey = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	hN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hN + 5
	e = ey
	goto q
c7:
	if 6 <= uint32((O-97)&255) {
		goto c
	}
	goto r
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(a7) {
		goto dt
	}
	if 10 <= uint32((a7-48)&255) {
		goto c
	}
	goto ab
dw:
	if uint32(a6) < 71 {
		goto x
	}
	if 6 <= uint32((a6-97)&255) {
		goto c
	}
	goto x
dx:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(ae) <= 64 {
		goto dy
	}
	if uint32(ae) < 71 {
		goto x
	}
	if 6 <= uint32((ae-97)&255) {
		goto c
	}
	goto x
c6:
	if uint32(O) < 48 {
		goto c
	}
	if O == 48 {
		goto dx
	}
	if 56 <= uint32(O) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(a6) {
		goto dw
	}
	if 10 <= uint32((a6-48)&255) {
		goto c
	}
	goto x
dy:
	if uint32(ae) < 48 {
		goto c
	}
	if uint32(ae) < 56 {
		goto du
	}
	if 58 <= uint32(ae) {
		goto c
	}
	goto x
dv:
	if 10 <= uint32((a8-48)&255) {
		goto c
	}
	goto aY
c2:
	if 55 < uint32(H) {
		goto c0
	}
	if uint32(H) < 48 {
		goto c
	}
	goto r
c3:
	eC = e + 1
	if 71 <= uint32(H) {
		V = eC
		goto p
	}
	ax = eC
	goto c4
c1:
	if 10 <= uint32((bb-48)&255) {
		goto c
	}
	goto aW
cZ:
	if 10 <= uint32((bd-48)&255) {
		goto c
	}
	goto aV
cT:
	if uint32((bh-58)&255) < 246 {
		goto j
	}
	goto aT
cS:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eH&2097152 != 0 {
		goto dz
	}
	eJ = -1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI + eJ
	e = I
	goto q
dz:
	if 2147483646 <= eI {
		goto i
	}
	eJ = 2
	goto dA
bl:
	g = bj
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ay = g + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if eO != 92 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if hY == 117 {
		goto dC
	}
dD:
	iq = *(*int32)(unsafe.Add(a, uint32(b)))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = iq + (0 + fj ^ -1)
	if bB != 0 {
		goto dE
	}
dF:
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	switch Q - 110 {
	case 0:
		goto dG
	case 1, 2, 3, 5:
		goto g
	case 4:
		goto dH
	case 6:
		goto dI
	default:
	}
	switch Q - 98 {
	case 0:
		R = 8
		goto t
	case 1, 2, 3:
		goto g
	case 4:
		goto dJ
	default:
	}
	if base.B2i32(Q == 34)|base.B2i32(Q == 47) != 0 {
		goto dK
	}
	if Q == 92 {
		R = Q
		goto t
	}
	goto g
dL:
	bj = ah
	c5 = 1
	goto an
dB:
	if eO != 34 {
		g = ay
		goto aZ
	}
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eP
	hV = *(*int32)(unsafe.Add(a, uint32(b)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = hV + (eP + eQ ^ -1)
	if bk != 0 {
		goto dM
	}
dN:
	k = 263
	goto d
dM:
	if bk != 0 {
		goto dO
	}
dP:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hX + bk
	goto dN
dO:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, hW, eQ, bk)
	goto dP
C:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if iv == 0 {
		g = ah
		goto aZ
	}
	goto dL
dC:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(x) <= 68 {
		goto dQ
	}
	if uint32(x) <= 99 {
		goto dR
	}
	if x == 100 {
		goto a0
	}
	if uint32(x) < 103 {
		goto L
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	goto dD
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if ie != 92 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if ig != 117 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 8
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ih&223 != 68 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 9
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if base.B2i32(uint32(c8) < 67)|base.B2i32(uint32((c8-103)&255) < 252)&base.B2i32(71 <= uint32(c8)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if uint32(bw) <= 64 {
		goto dS
	}
	if uint32(bw) < 71 {
		goto a1
	}
	if uint32((bw-103)&255) < 250 {
		goto b
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if uint32(bx) <= 64 {
		goto dT
	}
	if uint32(bx) < 71 {
		goto a2
	}
	if uint32((bx-103)&255) < 250 {
		goto b
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 12
	m.StepsLeft = c - 1
	e7 = Fn4991(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	e8 = 0
	ii = *(*int32)(unsafe.Add(a, uint32(b)))
	da = ii - 7
	db = e8
	dd = e8
	c9 = da
	by = db
	dc = dd
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if by != 16 {
		goto dV
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = ij + (11 + fb ^ -1)
	if bz != 0 {
		goto dW
	}
dX:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fc + bA
	fd = dc<<10&1047552 | e7&1023
	fe = fd + 65536
	im = int32(uint32(fe)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(fc))) = uint8(im)
	ff = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ff + bA
	df = 63
	dg = 128
	in = int32(uint32(fe)>>12)&df | dg
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(in)
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fg + bA
	io = int32(uint32(fd)>>6)&df | dg
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(io)
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh + bA
	ip = e7&df | dg
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(ip)
	fi = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fi
	ah = fi
	goto C
dY:
	if uint32(bu) < 71 {
		goto ac
	}
	if 6 <= uint32((bu-97)&255) {
		goto b
	}
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	c6 = Fn4991(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = h8 + (5 + e0 ^ -1)
	if bv != 0 {
		goto dZ
	}
d0:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e1 + c7
	ib = int32(uint32(c6)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(ib)
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e2 + c7
	e3 = 63
	e4 = 128
	ic = int32(uint32(c6)>>6)&e3 | e4
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(ic)
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e5 + c7
	id = c6&e3 | e4
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(id)
	e6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e6
	ah = e6
	goto C
d1:
	if uint32(bt) < 71 {
		goto ad
	}
	if 6 <= uint32((bt-97)&255) {
		goto b
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bu) {
		goto dY
	}
	if 10 <= uint32((bu-48)&255) {
		goto b
	}
	goto ac
d2:
	if uint32(br) < 71 {
		goto ae
	}
	if 6 <= uint32((br-97)&255) {
		goto b
	}
	goto ae
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uint32(bs) <= 64 {
		goto d3
	}
	if uint32(bs) < 71 {
		goto a3
	}
	if 6 <= uint32((bs-97)&255) {
		goto b
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bt) {
		goto d1
	}
	if 10 <= uint32((bt-48)&255) {
		goto b
	}
	goto ad
a0:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32(ag) <= 64 {
		goto d4
	}
	if uint32(ag) < 67 {
		goto a4
	}
	if 2 <= uint32((ag-97)&255) {
		goto b
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 64 < uint32(br) {
		goto d2
	}
	if 10 <= uint32((br-48)&255) {
		goto b
	}
	goto ae
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32(bq) <= 64 {
		goto d5
	}
	if uint32(bq) < 71 {
		goto u
	}
	if 6 <= uint32((bq-97)&255) {
		goto b
	}
	goto u
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	eU = Fn4991(m, b, 3, 1)
	a = m.M
	c = m.StepsLeft
	h3 = *(*int32)(unsafe.Add(a, uint32(b)))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = h3 + (5 + eV ^ -1)
	if bp != 0 {
		goto d6
	}
d7:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eW + eX
	h6 = int32(uint32(eU)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(h6)
	eY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eY + eX
	h7 = eU&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(h7)
	eZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eZ
	ah = eZ
	goto C
d8:
	if uint32(bm) < 71 {
		goto af
	}
	if 6 <= uint32((bm-97)&255) {
		goto b
	}
	goto af
d9:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if uint32(bn) <= 64 {
		goto ea
	}
	if uint32(bn) < 71 {
		goto a5
	}
	if 6 <= uint32((bn-97)&255) {
		goto b
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	hZ = Fn4991(m, b, 2, 1)
	a = m.M
	c = m.StepsLeft
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = h0 + (5 + eR ^ -1)
	if bo != 0 {
		goto eb
	}
ec:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eS + 1
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(hZ)
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eT
	ah = eT
	goto C
ed:
	if 6 <= uint32((P-97)&255) {
		goto b
	}
	goto u
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bm) {
		goto d8
	}
	if 10 <= uint32((bm-48)&255) {
		goto b
	}
	goto af
ee:
	if uint32(bl) < 71 {
		goto y
	}
	if 6 <= uint32((bl-97)&255) {
		goto b
	}
	goto y
ef:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uint32(af) <= 64 {
		goto eg
	}
	if uint32(af) < 71 {
		goto y
	}
	if 6 <= uint32((af-97)&255) {
		goto b
	}
	goto y
eh:
	if 70 < uint32(P) {
		goto ed
	}
	if uint32(P) < 65 {
		goto b
	}
	goto u
dQ:
	if uint32(x) <= 57 {
		goto ei
	}
	if uint32(x) < 65 {
		goto b
	}
	if x != 68 {
		goto L
	}
	goto a0
ei:
	if uint32(x) < 48 {
		goto b
	}
	if x != 48 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 57 < uint32(P) {
		goto eh
	}
	if uint32(P) < 48 {
		goto b
	}
	if P == 48 {
		goto ef
	}
	if 56 <= uint32(P) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 64 < uint32(bl) {
		goto ee
	}
	if 10 <= uint32((bl-48)&255) {
		goto b
	}
	goto y
dR:
	if 230 <= uint32((x-97)&255) {
		goto b
	}
	goto L
eg:
	if uint32(af) < 48 {
		goto b
	}
	if uint32(af) < 56 {
		goto d9
	}
	if 58 <= uint32(af) {
		goto b
	}
	goto y
ea:
	if 10 <= uint32((bn-48)&255) {
		goto b
	}
	goto a5
eb:
	if bo != 0 {
		goto ej
	}
ek:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2 + bo
	goto ec
ej:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h1, eR, bo)
	goto ek
d6:
	if bp != 0 {
		goto el
	}
em:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h5 + bp
	goto d7
el:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h4, eV, bp)
	goto em
d5:
	if 10 <= uint32((bq-48)&255) {
		goto b
	}
	goto u
d4:
	if uint32(ag) < 48 {
		goto b
	}
	if uint32(ag) < 56 {
		goto u
	}
	if 58 <= uint32(ag) {
		goto b
	}
	goto a4
d3:
	if 10 <= uint32((bs-48)&255) {
		goto b
	}
	goto a3
dZ:
	if bv != 0 {
		goto en
	}
eo:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ia + bv
	goto d0
en:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h9, e0, bv)
	goto eo
dS:
	if uint32((bw-58)&255) < 246 {
		goto b
	}
	goto a1
dT:
	if uint32((bx-58)&255) < 246 {
		goto b
	}
	goto a2
dV:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	e9 = az - 48
	if uint32(e9&255) <= 9 {
		de = e9
		goto a6
	}
	if uint32((az-65)&255) <= 5 {
		goto ep
	}
	if 6 <= uint32((az-97)&255) {
		goto eq
	}
	fa = az - 87
er:
	de = fa
a6:
	da = c9 - 1
	db = by + 4
	dd = int32(int64(de<<(uint(by)%32)) | int64(dc))
	c9 = da
	by = db
	dc = dd
	goto dU
ep:
	de = az - 55
	goto a6
eq:
	fa = -1
	goto er
dW:
	if bz != 0 {
		goto es
	}
et:
	il = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = il + bz
	goto dX
es:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ik, fb, bz)
	goto et
dE:
	if bB != 0 {
		goto eu
	}
ev:
	is = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = is + bB
	goto dF
eu:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ir, fj, bB)
	goto ev
t:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fk + fl
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(R)
	iu = *(*int32)(unsafe.Add(a, uint32(b)))
	dh = iu + fl
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dh
	*(*int32)(unsafe.Add(a, uint32(b))) = dh
	ah = dh
	goto C
dK:
	R = Q
	goto t
dJ:
	R = 12
	goto t
dI:
	R = 9
	goto t
dH:
	R = 13
	goto t
dG:
	R = 10
	goto t
ew:
	bj = ak
	c5 = 0
	goto an
D:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ji != 0 {
		f = ak
		goto E
	}
	goto ew
a7:
	jd = *(*int32)(unsafe.Add(a, uint32(b)))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b0 = jd + (0 + fZ ^ -1)
	if b0 != 0 {
		goto ex
	}
ey:
	jg = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(jg))))
	switch T - 110 {
	case 0:
		goto ez
	case 1, 2, 3, 5:
		goto g
	case 4:
		goto eA
	case 6:
		goto eB
	default:
	}
	switch T - 98 {
	case 0:
		U = 8
		goto v
	case 1, 2, 3:
		goto g
	case 4:
		goto eC
	default:
	}
	if base.B2i32(T == 34)|base.B2i32(T == 47) != 0 {
		goto eD
	}
	if T == 92 {
		U = T
		goto v
	}
	goto g
k:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i5 == 0 {
		f = J
		goto E
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bZ = i6 + (0 + fU ^ -1)
	if bZ != 0 {
		goto eE
	}
eF:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if i9&32 != 0 {
		goto eG
	}
eH:
	fY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fY
	f = fY
	goto E
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	J = bY
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	goto a7
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if iU != 92 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 7
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if iV != 117 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 8
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if iW&223 != 68 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if base.B2i32(uint32(do) < 67)|base.B2i32(uint32((do-103)&255) < 252)&base.B2i32(71 <= uint32(do)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 10
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if uint32(bT) <= 64 {
		goto eI
	}
	if uint32(bT) < 71 {
		goto a8
	}
	if uint32((bT-103)&255) < 250 {
		goto a
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 11
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if uint32(bU) <= 64 {
		goto eJ
	}
	if uint32(bU) < 71 {
		goto a9
	}
	if uint32((bU-103)&255) < 250 {
		goto a
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 12
	m.StepsLeft = c - 1
	fI = Fn4991(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	fJ = 0
	iX = *(*int32)(unsafe.Add(a, uint32(b)))
	dq = iX - 7
	dr = fJ
	dt = fJ
	dp = dq
	bV = dr
	ds = dt
eK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bV != 16 {
		goto eL
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bW = iY + (11 + fM ^ -1)
	if bW != 0 {
		goto eM
	}
eN:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fN + bX
	fO = ds<<10&1047552 | fI&1023
	fP = fO + 65536
	i1 = int32(uint32(fP)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(i1)
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fQ + bX
	dv = 63
	dw = 128
	i2 = int32(uint32(fP)>>12)&dv | dw
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(i2)
	fR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fR + bX
	i3 = int32(uint32(fO)>>6)&dv | dw
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(i3)
	fS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fS + bX
	i4 = fI&dv | dw
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(i4)
	fT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fT
	ak = fT
	goto D
eO:
	if uint32(bR) < 71 {
		goto ag
	}
	if 6 <= uint32((bR-97)&255) {
		goto a
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	dm = Fn4991(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	iO = *(*int32)(unsafe.Add(a, uint32(b)))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bS = iO + (5 + fB ^ -1)
	if bS != 0 {
		goto eP
	}
eQ:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fC + dn
	iR = int32(uint32(dm)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(iR)
	fD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fD + dn
	fE = 63
	fF = 128
	iS = int32(uint32(dm)>>6)&fE | fF
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(iS)
	fG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fG + dn
	iT = dm&fE | fF
	*(*uint8)(unsafe.Add(a, uint32(fG))) = uint8(iT)
	fH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fH
	ak = fH
	goto D
eR:
	if uint32(bQ) < 71 {
		goto ah
	}
	if 6 <= uint32((bQ-97)&255) {
		goto a
	}
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bR) {
		goto eO
	}
	if 10 <= uint32((bR-48)&255) {
		goto a
	}
	goto ag
eS:
	if uint32(bO) < 71 {
		goto ai
	}
	if 6 <= uint32((bO-97)&255) {
		goto a
	}
	goto ai
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(bP) <= 64 {
		goto eT
	}
	if uint32(bP) < 71 {
		goto ba
	}
	if 6 <= uint32((bP-97)&255) {
		goto a
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bQ) {
		goto eR
	}
	if 10 <= uint32((bQ-48)&255) {
		goto a
	}
	goto ah
bb:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32(aj) <= 64 {
		goto eU
	}
	if uint32(aj) < 67 {
		goto bc
	}
	if 2 <= uint32((aj-97)&255) {
		goto a
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(bO) {
		goto eS
	}
	if 10 <= uint32((bO-48)&255) {
		goto a
	}
	goto ai
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32(bN) <= 64 {
		goto eV
	}
	if uint32(bN) < 71 {
		goto w
	}
	if 6 <= uint32((bN-97)&255) {
		goto a
	}
	goto w
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	ft = Fn4991(m, b, 3, 1)
	a = m.M
	c = m.StepsLeft
	iI = *(*int32)(unsafe.Add(a, uint32(b)))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bL = iI + (5 + fu ^ -1)
	if bL != 0 {
		goto eW
	}
eX:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv + fw
	iL = int32(uint32(ft)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(iL)
	fx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fx + fw
	iM = ft&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(fx))) = uint8(iM)
	fy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fy
	ak = fy
	goto D
eY:
	if uint32(bI) < 71 {
		goto aj
	}
	if 6 <= uint32((bI-97)&255) {
		goto a
	}
	goto aj
eZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if uint32(bJ) <= 64 {
		goto e0
	}
	if uint32(bJ) < 71 {
		goto bd
	}
	if 6 <= uint32((bJ-97)&255) {
		goto a
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	iE = Fn4991(m, b, 2, 1)
	a = m.M
	c = m.StepsLeft
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bK = iF + (5 + fq ^ -1)
	if bK != 0 {
		goto e1
	}
e2:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fr + 1
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(iE)
	fs = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fs
	ak = fs
	goto D
e3:
	if 6 <= uint32((S-97)&255) {
		goto a
	}
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bI) {
		goto eY
	}
	if 10 <= uint32((bI-48)&255) {
		goto a
	}
	goto aj
e4:
	if uint32(bF) < 71 {
		goto z
	}
	if 6 <= uint32((bF-97)&255) {
		goto a
	}
	goto z
e5:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(ai) <= 64 {
		goto e6
	}
	if uint32(ai) < 71 {
		goto z
	}
	if 6 <= uint32((ai-97)&255) {
		goto a
	}
	goto z
e7:
	if 70 < uint32(S) {
		goto e3
	}
	if uint32(S) < 65 {
		goto a
	}
	goto w
bo:
	bG = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 48 <= uint32((iC+112)&255) {
		J = bG
		goto k
	}
	bH = bG
	goto ap
e8:
	if di&-32 != -96 {
		J = u
		goto k
	}
	bM = u
	aA = u
	goto Q
e9:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32(y) <= 68 {
		goto fa
	}
	if uint32(y) <= 99 {
		goto fb
	}
	if y == 100 {
		goto bb
	}
	if uint32(y) < 103 {
		goto M
	}
	goto a
bp:
	bE = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	iB = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= iB {
		J = bE
		goto k
	}
	bH = bE
	goto ap
fc:
	if -96 <= di {
		J = u
		goto k
	}
	bM = u
	aA = u
	goto Q
fd:
	dk = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	iA = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= iA {
		J = dk
		goto k
	}
	dl = dk
	goto aq
ao:
	bY = f + 1
	goto P
fe:
	if 194 <= uint32(r) {
		goto fd
	}
	goto ao
ff:
	dj = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if iz == 117 {
		goto e9
	}
	goto a7
bm:
	if uint32(r) <= 91 {
		goto fg
	}
	if r == 92 {
		goto ff
	}
	if base.I32_extend8_s(r) < 0 {
		goto fe
	}
fh:
	dl = f
	goto aq
fg:
	if r != 34 {
		goto fh
	}
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	fn = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bC = fn + (fm + fo ^ -1)
	if bC != 0 {
		goto fi
	}
fj:
	k = 263
	goto d
fi:
	if bC != 0 {
		goto fk
	}
fl:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ix + bC
	goto fj
fk:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iw, fo, bC)
	goto fl
bn:
	u = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	di = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if r == 224 {
		goto e8
	}
	if r == 237 {
		goto fc
	}
	if -64 <= di {
		J = u
		goto k
	}
	bM = u
	aA = u
	goto Q
fa:
	if uint32(y) <= 57 {
		goto fm
	}
	if uint32(y) < 65 {
		goto a
	}
	if y != 68 {
		goto M
	}
	goto bb
fm:
	if uint32(y) < 48 {
		goto a
	}
	if y != 48 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 57 < uint32(S) {
		goto e7
	}
	if uint32(S) < 48 {
		goto a
	}
	if S == 48 {
		goto e5
	}
	if 56 <= uint32(S) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(bF) {
		goto e4
	}
	if 10 <= uint32((bF-48)&255) {
		goto a
	}
	goto z
fb:
	if 230 <= uint32((y-97)&255) {
		goto a
	}
	goto M
e6:
	if uint32(ai) < 48 {
		goto a
	}
	if uint32(ai) < 56 {
		goto eZ
	}
	if 58 <= uint32(ai) {
		goto a
	}
	goto z
e0:
	if 10 <= uint32((bJ-48)&255) {
		goto a
	}
	goto bd
e1:
	if bK != 0 {
		goto fn
	}
fo:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iH + bK
	goto e2
fn:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iG, fq, bK)
	goto fo
eW:
	if bL != 0 {
		goto fp
	}
fq:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iK + bL
	goto eX
fp:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iJ, fu, bL)
	goto fq
eV:
	if 10 <= uint32((bN-48)&255) {
		goto a
	}
	goto w
eU:
	if uint32(aj) < 48 {
		goto a
	}
	if uint32(aj) < 56 {
		goto w
	}
	if 58 <= uint32(aj) {
		goto a
	}
	goto bc
eT:
	if 10 <= uint32((bP-48)&255) {
		goto a
	}
	goto ba
eP:
	if bS != 0 {
		goto fr
	}
fs:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iQ + bS
	goto eQ
fr:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iP, fB, bS)
	goto fs
eI:
	if uint32((bT-58)&255) < 246 {
		goto a
	}
	goto a8
eJ:
	if uint32((bU-58)&255) < 246 {
		goto a
	}
	goto a9
eL:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	fK = aB - 48
	if uint32(fK&255) <= 9 {
		du = fK
		goto be
	}
	if uint32((aB-65)&255) <= 5 {
		goto ft
	}
	if 6 <= uint32((aB-97)&255) {
		goto fu
	}
	fL = aB - 87
fv:
	du = fL
be:
	dq = dp - 1
	dr = bV + 4
	dt = int32(int64(du<<(uint(bV)%32)) | int64(ds))
	dp = dq
	bV = dr
	ds = dt
	goto eK
ft:
	du = aB - 55
	goto be
fu:
	fL = -1
	goto fv
eM:
	if bW != 0 {
		goto fw
	}
fx:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i0 + bW
	goto eN
fw:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iZ, fM, bW)
	goto fx
eE:
	if bZ != 0 {
		goto fy
	}
fz:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i8 + bZ
	goto eF
fy:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, i7, fU, bZ)
	goto fz
eG:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fV + dx
	ja = 239
	*(*uint8)(unsafe.Add(a, uint32(fV))) = uint8(ja)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fW + dx
	jb = 191
	*(*uint8)(unsafe.Add(a, uint32(fW))) = uint8(jb)
	fX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fX + dx
	jc = 189
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(jc)
	goto eH
ex:
	if b0 != 0 {
		goto fA
	}
fB:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jf + b0
	goto ey
fA:
	je = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, je, fZ, b0)
	goto fB
v:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f0 + f1
	*(*uint8)(unsafe.Add(a, uint32(f0))) = uint8(U)
	jh = *(*int32)(unsafe.Add(a, uint32(b)))
	dy = jh + f1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dy
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	ak = dy
	goto D
eD:
	U = T
	goto v
eC:
	U = 12
	goto v
eB:
	U = 9
	goto v
eA:
	U = 13
	goto v
ez:
	U = 10
	goto v
H:
	ko = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+3432)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(n)+3424)) = kp
	K = k
	goto O
bV:
	f4 = 0
	aC = f4
	b2 = f4
	goto az
bW:
	b8 = 257
	b9 = s
	ca = n
	cb = D
	cc = z
	aK = E
	goto G
bX:
	kq = *(*int64)(unsafe.Add(a, uint32(n)+3432))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(n)+3424))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kr
	gz = b
	gA = -2
	gB = n
	gC = D
	gD = f5
	gE = E
	gF = Y
	gG = v
	gH = N
	gI = Z
	gJ = s + 16
	goto au
bU:
	gs = l - 32
	j6 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	m.StepsLeft = c - 1
	j7 = m.T0[j6].(func(*base.Module, int32, int32, int32) int32)(m, h, gs, l)
	a = m.M
	c = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto e
	}
	kz = *(*int64)(unsafe.Add(a, uint32(gs)))
	j9 = *(*int32)(unsafe.Add(a, uint32(l-24)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j9
	*(*int64)(unsafe.Add(a, uint32(j))) = kz
	goto f
bT:
	j0 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	m.StepsLeft = c - 1
	j1 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto e
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	m.StepsLeft = c - 1
	j4 = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, h, j, l)
	a = m.M
	c = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto e
	}
	goto f
bS:
	gr = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if gr == 2966 {
		goto aw
	}
	m.StepsLeft = c - 1
	jY = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto e
	}
	goto f
bR:
	ky = *(*int64)(unsafe.Add(a, uint32(l-16)))
	jU = *(*int32)(unsafe.Add(a, uint32(l-8)))
	jV = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = jV - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jU
	*(*int64)(unsafe.Add(a, uint32(j))) = ky
	gq = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if gq == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jW = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto e
	}
	if jW != -1 {
		goto f
	}
	goto n
bQ:
	gl = *(*int32)(unsafe.Add(a, uint32(h)+80))
	gm = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if gl <= gm {
		goto fC
	}
	gn = 0
fD:
	if gn != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = gm + 1
	gp = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if gp == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jS = m.T0[gp].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto e
	}
	if jS == -1 {
		goto n
	}
	goto f
bP:
	gk = l + -64
	jN = *(*int32)(unsafe.Add(a, uint32(l-32)))
	jO = *(*int32)(unsafe.Add(a, uint32(h)+104))
	m.StepsLeft = c - 1
	jP = m.T0[jO].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, gk, jN, l)
	a = m.M
	c = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto e
	}
	if jP == -1 {
		goto n
	}
	jR = *(*int32)(unsafe.Add(a, uint32(gk)))
	kx = *(*int64)(unsafe.Add(a, uint32(l-60)))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = kx
	*(*int32)(unsafe.Add(a, uint32(j))) = jR
	goto f
bO:
	jG = *(*int32)(unsafe.Add(a, uint32(h)+100))
	m.StepsLeft = c - 1
	jH = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto e
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l-32)))
	jK = *(*int32)(unsafe.Add(a, uint32(h)+104))
	m.StepsLeft = c - 1
	jL = m.T0[jK].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, jJ, l)
	a = m.M
	c = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto e
	}
	if jL == -1 {
		goto n
	}
	goto f
bN:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	gj = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if jD&1&base.B2i32(gj == 2965) != 0 {
		goto aw
	}
	m.StepsLeft = c - 1
	jE = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto e
	}
	goto f
bM:
	kw = *(*int64)(unsafe.Add(a, uint32(l-16)))
	jz = *(*int32)(unsafe.Add(a, uint32(l-8)))
	jA = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = jA - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jz
	*(*int64)(unsafe.Add(a, uint32(j))) = kw
	gi = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if gi == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jB = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto e
	}
	if jB == -1 {
		goto n
	}
	goto f
bL:
	ge = *(*int32)(unsafe.Add(a, uint32(h)+80))
	gf = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if ge <= gf {
		goto fE
	}
	gg = 0
fF:
	if gg != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = gf + 1
	gh = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if gh == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jx = m.T0[gh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto e
	}
	if jx == -1 {
		goto n
	}
	goto f
bK:
	gb = l - 16
	ku = *(*int64)(unsafe.Add(a, uint32(gb)))
	gc = l - 8
	jv = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jv
	*(*int64)(unsafe.Add(a, uint32(j))) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+72))
	jw = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = jw
	*(*int64)(unsafe.Add(a, uint32(gd))) = kv
	cf = al
	cg = b4
	ch = l
	ci = j
	cj = b5
	ck = b6
	cl = dD
	goto F
fE:
	gg = ge
	goto fF
fC:
	gn = gl
	goto fD
av:
	gy = gx + 10377322
	goto bz
bx:
	gO = b8
	gP = cd
	gQ = ca
	gR = ce
	gS = aK
	gT = 1
	goto ak
bq:
	if uint32(cn) <= 266 {
		goto fG
	}
	gX = 2
fH:
	m.StepsLeft = c - 1
	Fn4997(m, gX, co+3424)
	a = m.M
	c = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto e
	}
	goto br
fG:
	kj = int32(*(*int8)(unsafe.Add(a, uint32(cn)+uint32(_consts[296]))))
	gX = kj
	goto fH
bt:
	kl = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	km = int32(*(*int8)(unsafe.Add(a, uint32(kl)+uint32(_consts[290]))))
	m.StepsLeft = c - 1
	Fn4997(m, km, dH)
	a = m.M
	c = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto e
	}
	dH = dH - 16
	cp = cp - 1
	goto bs
bu:
	m.StepsLeft = c - 1
	Fn6156(m, cm)
	a = m.M
	c = m.StepsLeft
	goto bv
}
