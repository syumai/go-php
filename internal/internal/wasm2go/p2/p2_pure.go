package p2

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p1"
	"unsafe"
)

func Fn501(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ev, aeP, vA, aeQ, S, g, d, f, dn, do, T, U, hE, n, dp, dq int32
	var dr, ds, dz, s, o, b, hF, bX, a6, cm, A7, aeR, lV, A8, aeS, aeT int32
	var gM, vB, A9, dK, kh, hG, Ba, aeU, aeV, aeW, aeX, Bb, aeY, aeZ, Bc, qp int32
	var ae0, ae1, Bd, ae2, ae3, Be, Bf, ae4, ae5, Bg, Bh, Bi, ae6, Bj, ae7, Bk int32
	var Bl, ae8, qq, lW, Bm, qr, vC, i3, ae9, afa, Bn, Bo, afb, afc, vD, ew int32
	var hH, hI, lX, afd, afe, Bp, ki, Bq, vE, vF, hJ, fN, eZ, vG, vH, Br int32
	var ex, aff, lY, qs, afg, afh, Bs, vI, Bt, Bu, qt, afi, vJ, vK, vL, Bv int32
	var Bw, Bx, By, Bz, vM, qu, afj, afk, afl, afm, afn, qv, afo, afp, BA, afq int32
	var afr, afs, aft, vN, BB, qw, vO, BC, BD, lZ, l2, afu, BE, BF, BG, afv int32
	var afw, BH, afx, afy, BI, afz, afA, l3, qx, afB, afC, BJ, vP, i4, afD, vQ int32
	var afE, qy, afF, afG, BK, BL, l4, vR, BM, afH, afI, vS, qz, afJ, BN, BO int32
	var afK, BP, BQ, vT, afL, afM, afN, afO, BR, vU, afP, ey, hK, BS, afQ, l5 int32
	var BT, BU, l6, afR, l7, BV, BW, l8, afS, l9, BX, BY, BZ, ma, afT, B0 int32
	var hL, fO, fP, afU, qA, vV, afV, B1, B2, B3, vW, vX, qB, kj, kk, qC int32
	var B4, afW, B5, vY, eg, afX, afY, B6, B7, vZ, kl, v0, v1, qD, v2, afZ int32
	var af0, B8, B9, Ca, Cb, qE, qF, af1, af2, af3, Cc, af4, Cd, Ce, Cf, hM int32
	var Cg, Ch, v3, af5, af6, mb, mc, af7, Ci, Cj, af8, af9, aga, agb, agc, agd int32
	var age, md, agf, Ck, Cl, agg, Cm, agh, agi, me, qG, agj, agk, Cn, v4, agl int32
	var agm, Co, qH, Cp, Cq, Cr, agn, ago, agp, agq, agr, km, c7, ez, e0, kn int32
	var Cs, Ct, Cu, Cv, Cw, qI, mf, Cx, qJ, v5, i5, Cy, Cz, ags, agt, CA int32
	var CB, CC, CD, CE, CF, v6, CG, CH, qK, v7, agu, hN, CI, v8, v9, qL int32
	var CJ, wa, agv, agw, wb, ko, CK, agx, wc, qM, CL, wd, agy, we, kp, CM int32
	var wf, qN, CN, wg, agz, wh, kq, CO, kr, qO, hO, qP, wi, qQ, wj, wk int32
	var wl, qR, CP, qS, qT, agA, agB, agC, agD, agE, agF, wm, i6, mg, agG, CQ int32
	var CR, agH, ks, i7, agI, agJ, mh, agK, CS, CT, agL, CU, CV, qU, agM, qV int32
	var wn, agN, agO, CW, agP, agQ, CX, CY, agR, agS, CZ, C0, C1, mi, C2, C3 int32
	var fQ, mj, C4, qW, agT, C5, C6, agU, C7, agV, agW, C8, agX, C9, agY, agZ int32
	var ag0, Da, qX, hP, Db, i8, Dc, wo, Dd, mk, ag1, gN, De, ag2, Df, ml int32
	var ag3, ag4, ag5, ag6, Dg, ag7, ag8, Dh, ag9, Di, aha, Dj, Dk, Dl, ahb, Dm int32
	var mm, Dn, Do, ahc, ahd, Dp, Dq, ahe, ahf, qY, Dr, c2, eh, qZ, ahg, ahh int32
	var Ds, kt, Dt, wp, wq, hQ, q0, e1, wr, ws, Du, mn, ahi, mo, q1, ahj int32
	var ahk, Dv, wt, Dw, Dx, q2, ahl, wu, wv, ww, Dy, Dz, DA, DB, DC, wx int32
	var q3, ahm, ahn, aho, ahp, ahq, mp, ahr, ahs, DD, DE, aht, DF, DG, ahu, DH int32
	var wy, ahv, DI, q4, wz, mq, DJ, mr, i9, ahw, DK, wA, DL, wB, ahx, ahy int32
	var DM, ahz, ahA, DN, ahB, ahC, ahD, ahE, ahF, ahG, ahH, ahI, ms, q5, ahJ, ahK int32
	var DO, wC, q6, DP, DQ, DR, mt, hR, DS, ja, DT, wD, DU, mu, ahL, gO int32
	var DV, ahM, DW, mv, ahN, ahO, DX, ahP, ahQ, DY, ahR, ahS, DZ, ahT, D0, ahU int32
	var D1, D2, D3, ahV, D4, mw, D5, D6, gP, D7, D8, ahW, ahX, D9, Ea, ahY int32
	var Eb, Ec, Ed, wE, wF, Ee, Ef, e2, gs, wG, ahZ, Eg, wH, wI, Eh, ah0 int32
	var ah1, Ei, q7, mx, hS, Ej, Ek, El, jb, Em, wJ, En, my, ah2, gQ, Eo int32
	var ah3, Ep, mz, ah4, ah5, Eq, ah6, ah7, Er, ah8, ah9, Es, aia, Et, Eu, Ev int32
	var aib, Ew, mA, Ex, Ey, Ez, aic, EA, jc, aid, gR, aie, aif, EB, EC, aig int32
	var ED, EE, EF, q8, wK, EG, EH, ku, q9, kv, wL, EI, wM, aih, aii, aij int32
	var EJ, wN, EK, e3, aik, mB, EL, ail, aim, EM, ain, aio, EN, EO, ra, wO int32
	var aip, aiq, EP, air, ais, EQ, ER, ait, ES, rb, aiu, rc, kw, ET, rd, mC int32
	var re, aiv, mD, aiw, aix, EU, aiy, aiz, aiA, rf, wP, jd, rg, aiB, aiC, wQ int32
	var EV, aiD, aiE, aiF, aiG, aiH, aiI, wR, wS, kx, aiJ, mE, rh, aiK, aiL, EW int32
	var wT, mF, aiM, EX, EY, aiN, EZ, aiO, aiP, E0, wU, E1, mG, wV, wW, E2 int32
	var aiQ, E3, E4, E5, ri, E6, gS, E7, E8, E9, Fa, Fb, Fc, Fd, rj, mH int32
	var Fe, aiR, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, rk, mI, Fq int32
	var aiS, Fr, Fs, Ft, Fu, Fv, Fw, Fx, rl, mJ, Fy, aiT, Fz, FA, FB, FC int32
	var FD, FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, rm, mK, FO, aiU, FP int32
	var FQ, FR, FS, FT, FU, FV, FW, FX, FY, FZ, F0, F1, F2, F3, F4, F5 int32
	var F6, F7, F8, F9, Ga, Gb, Gc, rn, mL, Gd, aiV, Ge, Gf, Gg, Gh, Gi int32
	var Gj, Gk, Gl, Gm, ro, mM, Gn, aiW, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv int32
	var Gw, Gx, Gy, Gz, GA, rp, mN, GB, aiX, GC, GD, GE, GF, GG, GH, GI int32
	var GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, rq, mO, GV, aiY int32
	var GW, GX, GY, GZ, G1, G2, G3, G4, G5, G6, G7, G8, G9, Ha, Hb, Hc int32
	var Hd, rr, mP, He, aiZ, Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, Hn, Ho, Hp int32
	var rs, mQ, Hq, ai0, Hr, Hs, Ht, Hu, Hv, Hw, Hx, mR, gT, gt, ai1, Hy int32
	var Hz, wX, wY, wZ, E, t, k, u, F, rt, aB, e4, G, H, I, je int32
	var J, K, L, N, O, P, Q, R, w0, mS, HA, gU, w1, ru, HB, cn int32
	var ky, w2, mT, bA, mU, dL, bz, fR, c8, eA, mV, hT, jf, rv, a7, bb int32
	var mW, mX, HC, w3, gV, rw, fS, jg, HD, c3, bY, dM, eB, aM, w4, gW int32
	var jh, dA, ei, cW, dN, mY, gu, gX, gv, mZ, ji, gw, gY, hU, gZ, by int32
	var e5, jj, m0, HE, HF, eC, HG, HH, w5, HI, HJ, HK, HL, g0, g1, HM int32
	var HN, gx, dg, m1, kz, ai2, kA, rx, kB, ry, hV, rz, ej, g2, HO, HP int32
	var HQ, rA, HR, HS, HT, gy, rB, m2, jk, rC, rD, jl, jm, hW, jn, hX int32
	var jo, c4, fT, HU, ai3, rE, HV, HW, g3, HX, ai4, HY, HZ, H0, H1, H2 int32
	var H3, H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, Id, Ie, If, Ig, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, rF, rG, kC, rH, rI, Ih, Ii, rJ, rK, rL, rM, Ij, rN, rO, rP int32
	var rQ, rR, rS, rT, rU, w6, rV, ai5, kD, Ik, ai6, jp, rW, kE, hY, e6 int32
	var e7, e8, hZ, h0, h1, h2, h3, eD, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ai7, ai8, ai9, jq, jr, js, jt, ju, b2, b3, b0, b4, b5, co, ct, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aja, jv, rX, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, Il, Im, In, rY, m3, Io, ajb, Ip, Iq, Ir, Is, It, Iu, Iv, rZ int32
	var m4, Iw, ajc, Ix, Iy, Iz, r0, ajd, m5, IA, aje, IB, IC, ID, fU, IE int32
	var IF, IG, IH, II, IJ, IK, IL, IM, r1, m6, IN, ajf, IO, IP, IQ, IR int32
	var IS, IT, IU, kF, gz, ic, IV, IW, IX, IY, IZ, r2, m7, I0, ajg, I1 int32
	var I2, I3, I4, I5, I6, I7, r3, m8, I8, ajh, I9, r4, m9, Ja, aji, Jb int32
	var Jc, Jd, Je, Jf, Jg, Jh, r5, na, Ji, ajj, Jj, Jk, Jl, Jm, Jn, r6 int32
	var nb, Jo, ajk, id, Jp, ajl, Jq, nc, ajm, ajn, Jr, ajo, ajp, Js, ajq, ajr int32
	var Jt, ajs, ajt, Ju, Jv, w7, r7, Jw, Jx, Jy, Jz, aju, JA, ajv, JB, JC int32
	var ajw, JD, JE, nd, JF, fV, fW, jw, ie, ne, JG, JH, JI, JJ, g4, JK int32
	var JL, JM, JN, JO, r8, nf, JP, ajx, JQ, r9, ng, JR, ajy, JS, g5, JT int32
	var JU, JV, JW, JX, sa, nh, JY, ajz, JZ, fX, J0, J1, J2, sb, ni, J3 int32
	var ajA, nj, J4, ajB, J5, ig, J6, J7, J8, J9, Ka, Kb, Kc, sc, nk, Kd int32
	var ajC, Ke, Kf, Kg, Kh, Ki, Kj, Kk, sd, nl, Kl, ajD, Km, ih, Kn, g6 int32
	var Ko, g7, Kp, Kq, Kr, Ks, Kt, Ku, Kv, se, g8, w8, ajE, Kw, sf, nm int32
	var Kx, ajF, Ky, Kz, KA, KB, KC, KD, KE, KF, KG, KH, KI, sg, g9, w9 int32
	var ajG, KJ, KK, KL, KM, KN, sh, ha, xa, ajH, si, ajI, ajJ, ajK, ajL, KO int32
	var sj, ajM, ajN, ajO, ajP, KP, sk, ajQ, ajR, ajS, ajT, KQ, KR, ii, KS, KT int32
	var KU, KV, KW, KX, KY, KZ, K0, K1, K2, K3, K4, xb, nn, K5, ajU, K6 int32
	var sl, no, K7, ajV, sm, kG, K8, K9, La, np, Lb, eE, nq, ij, Lc, dB int32
	var Ld, Le, Lf, Lg, Lh, Li, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, sn int32
	var nr, Ls, ajW, Lt, Lu, Lv, Lw, Lx, so, ns, Ly, ajX, Lz, eF, LA, LB int32
	var LC, LD, LE, LF, LG, kH, gA, ik, LH, LI, LJ, LK, LL, LM, LN, LO int32
	var LP, LQ, LR, sp, nt, LS, ajY, LT, LU, LV, LW, LX, LY, LZ, sq, nu int32
	var L0, ajZ, L2, Ma, Mb, il, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, sr int32
	var nv, Ml, aj0, Mm, Mn, Mo, Mp, Mq, Mr, Ms, ss, nw, Mt, aj1, nx, Mu int32
	var aj2, Mv, im, Mw, Mx, My, Mz, MA, MB, MC, st, ny, MD, aj3, ME, MF int32
	var MG, su, nz, MH, aj4, MI, dC, nA, MJ, aj5, MK, ML, MM, MN, MO, MP int32
	var MQ, MR, MS, MT, MU, sv, nB, MV, aj6, MW, in, eG, e9, MX, MY, MZ int32
	var M0, M1, sw, nC, M2, aj7, M3, M4, M5, M6, M7, io, eH, fa, M8, sx int32
	var nD, M9, aj8, Na, hb, Nb, Nc, Nd, sy, nE, Ne, aj9, Nf, hc, Ng, ip int32
	var Nh, hd, Ni, sz, nF, Nj, aka, Nk, Nl, Nm, iq, eI, fb, Nn, No, Np int32
	var Nq, Nr, sA, nG, Ns, akb, Nt, Nu, xc, fc, Nv, Nw, Nx, sB, nH, Ny int32
	var akc, Nz, NA, NB, NC, ND, NE, NF, sC, nI, NG, akd, NH, NI, NJ, NK int32
	var NL, NM, NN, NO, NP, NQ, NR, NS, sD, nJ, NT, ake, NU, NV, NW, ir int32
	var eJ, fd, NX, sE, nK, NY, akf, NZ, N0, N1, N2, N3, N4, N5, N6, N7 int32
	var sF, nL, N8, akg, N9, Oa, Ob, Oc, Od, Oe, Of, sG, nM, Og, akh, Oh int32
	var sH, nN, Oi, aki, Oj, Ok, Ol, Om, On, sI, nO, Oo, akj, Op, xd, xe int32
	var ai, C, j, D, aU, sJ, is, nP, ak, d9, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, ea, a3, a4, da, nQ, dh, Oq, nR, nS, it, akk, Or, sK, akl int32
	var Os, akm, Ot, akn, Ou, Ov, ako, Ow, bw, dt, am, Ox, cv, fY, br, di int32
	var jx, sL, Oy, sM, nT, Oz, OA, jy, iu, jz, OB, jA, OC, kI, jB, iv int32
	var jC, OD, akp, aA, aD, aE, aF, kJ, nU, OE, OF, xf, iw, ix, OG, iy int32
	var OH, az, l, eb, bs, c5, aJ, db, jD, kK, OI, nV, sN, OJ, akq, OK int32
	var OL, iz, OM, ON, sO, nW, kL, sP, xg, kM, OO, iA, sQ, OP, xh, iB int32
	var kN, sR, xi, cw, ek, aN, c9, nX, OQ, nY, fZ, nZ, xj, dD, he, OR int32
	var OS, OT, fe, hf, xk, jE, OU, OV, dE, hg, xl, OW, OX, ff, hh, xm int32
	var OY, OZ, dF, hi, xn, O0, O1, fg, hj, xo, O2, O3, du, hk, xp, O4 int32
	var O5, hl, xq, O6, O7, kO, sS, xr, kP, sT, xs, kQ, sU, xt, kR, sV int32
	var xu, jF, sW, xv, sX, xw, kS, sY, xx, jG, sZ, xy, s0, xz, O8, s1 int32
	var n0, kT, O9, s2, xA, Pa, Pb, s3, d7, d8, dG, hm, Pc, Pd, Pe, Pf int32
	var fh, hn, xB, Pg, Ph, dc, ho, xC, Pi, Pj, el, hp, xD, Pk, Pl, hq int32
	var xE, Pm, Pn, n1, eK, fi, hr, xF, Po, Pp, n2, Pq, xG, dd, de, df int32
	var n3, n4, iC, Pr, Ps, fj, jH, iD, jI, Pt, Pu, iE, jJ, Pv, Pw, iF int32
	var jK, Px, Py, iG, jL, Pz, PA, gB, jM, PB, PC, jN, PD, PE, PF, iH int32
	var jO, PG, PH, gC, jP, PI, PJ, jQ, PK, PL, kU, jR, iI, jS, PM, PN int32
	var s4, PO, PP, PQ, s5, PR, xH, xI, xJ, bt, bu, bv, aK, aH, aI, xK int32
	var jT, s6, PS, PT, s7, s8, xL, s9, akr, kV, PU, PV, jU, ta, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, f0, aks, PW, jV, akt, PX, aku, PY, akv, PZ, akw, P0, akx, P1 int32
	var aky, P2, P3, akz, P4, P5, P6, akA, hs, ht, aP, aQ, aR, aS, aT, aO int32
	var P7, ec, P8, iJ, n5, P9, akB, Qa, Qb, Qc, Qd, Qe, Qf, Qg, tb, n6 int32
	var Qh, akC, Qi, Qj, Qk, Ql, Qm, Qn, Qo, tc, n7, Qp, akD, Qq, td, n8 int32
	var Qr, akE, Qs, f1, Qt, eL, Qu, Qv, Qw, Qx, Qy, Qz, QA, QB, QC, te int32
	var n9, QD, akF, QE, QF, QG, tf, oa, QH, akG, QI, hu, QJ, QK, QL, tg int32
	var ob, QM, akH, QN, QO, QP, th, oc, QQ, akI, QR, QS, QT, hv, QU, QV int32
	var QW, QX, QY, QZ, Q0, ti, od, Q1, akJ, Q2, tj, oe, Q3, akK, Q4, tk int32
	var of, Q5, akL, Q6, ed, akM, Q7, Q8, Q9, Ra, Rb, tl, og, Rc, akN, Rd int32
	var Re, akO, Rf, dj, Rg, tm, oh, Rh, akP, oi, Ri, akQ, Rj, Rk, Rl, Rm int32
	var Rn, tn, oj, Ro, akR, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, Rz int32
	var to, ok, RA, akS, e, au, av, dk, dl, RB, RC, RD, xM, xN, xO, xP int32
	var akT, akU, RE, akV, akW, RF, ax, aw, ay, akX, RG, tp, tq, RH, ol, RI int32
	var f2, iK, RJ, tr, RK, akY, RL, akZ, RM, RN, ak0, ak1, RO, RP, ak2, RQ int32
	var RR, RS, ts, ak3, ak4, ak5, RT, xQ, xR, ak6, RU, RV, xS, xT, RW, ak7 int32
	var RX, xU, tt, om, xV, ak8, RY, RZ, R0, R1, tu, cX, cY, cZ, jW, tv int32
	var xW, f3, xX, R2, xY, R3, jX, hw, R4, kW, kX, R5, R6, ak9, R7, xZ int32
	var kY, kZ, R8, R9, ala, tw, Sa, alb, x0, x1, alc, x2, Sb, Sc, Sd, f4 int32
	var ald, ale, alf, alg, Se, Sf, Sg, alh, tx, Sh, x3, on, oo, Si, Sj, Sk int32
	var Sl, Sm, Sn, So, x4, ali, alj, Sp, x5, x6, x7, alk, x8, Sq, Sr, x9 int32
	var Ss, all, alm, aln, alo, alp, ya, St, Su, yb, Sv, yc, yd, ye, yf, jY int32
	var yg, ty, yh, yi, Sw, Sx, tz, yj, yk, yl, Sy, Sz, SA, SB, SC, ym int32
	var tA, alq, alr, als, alt, SD, alu, alv, ci, alw, alx, aly, alz, alA, alB, alC int32
	var alD, alE, alF, alG, alH, alI, alJ, alK, alL, alM, alN, alO, alP, alQ, alR, alS int32
	var yn, alT, alU, alV, alW, alX, op, oq, SE, yo, alY, alZ, SF, al0, SG, al1 int32
	var al2, al3, al4, al5, yp, SH, al6, al7, al8, al9, ama, SI, amb, amc, amd, SJ int32
	var SK, SL, tB, SM, SN, ame, SO, k0, eM, SP, yq, yr, amf, ys, k1, SQ int32
	var SR, yt, yu, amg, amh, yv, k2, SS, ami, ST, yw, yx, amj, yy, k3, SU int32
	var SV, SW, SX, yz, yA, iL, jZ, tC, amk, SY, aml, SZ, yB, yC, amm, amn int32
	var tD, S0, S1, tE, yD, amo, S2, S3, tF, j0, tG, k4, tH, S4, amp, S5 int32
	var S6, S7, S8, S9, yE, Ta, yF, tI, f5, j1, tJ, amq, yG, Tb, tK, amr int32
	var Tc, tL, tM, yH, tN, tO, tP, Td, tQ, Te, yI, or, Tf, Tg, yJ, ams int32
	var hx, yK, Th, yL, tR, Ti, Tj, amt, Tk, Tl, Tm, Tn, To, Tp, Tq, Tr int32
	var Ts, amu, Tt, Tu, amv, amw, amx, amy, amz, em, cR, aL, Tv, yM, eN, yN int32
	var tS, Tw, tT, amA, Tx, k5, amB, Ty, amC, Tz, amD, TA, amE, TB, tU, yO int32
	var TC, tV, TD, TE, os, amF, TF, amG, TG, amH, tW, yP, TH, tX, TI, TJ int32
	var k6, amI, TK, amJ, TL, amK, TM, amL, TN, tY, yQ, TO, tZ, TP, TQ, j2 int32
	var amM, TR, amN, TS, amO, TT, amP, TU, amQ, TV, t0, yR, TW, t1, TX, TY int32
	var ot, amR, TZ, amS, T1, amT, T2, t2, yS, T3, t3, T4, amU, amV, amW, amX int32
	var T5, j3, amY, T6, amZ, T7, am0, T8, am1, T9, am2, Ua, t4, yT, Ub, t5 int32
	var Uc, Ud, hy, am3, Ue, am4, Uf, Ug, Uh, am5, Ui, am6, Uj, am7, Uk, t6 int32
	var yU, Ul, t7, Um, am8, am9, Un, ou, t8, yV, ana, Uo, k7, anb, Up, anc int32
	var Uq, and, Ur, ane, Us, t9, yW, Ut, ua, Uu, Uv, j4, anf, Uw, ang, Ux int32
	var anh, Uy, ani, Uz, anj, UA, ub, yX, UB, uc, UC, ank, anl, UD, k8, UE int32
	var k9, anm, UF, ann, UG, ano, UH, anp, UI, ud, yY, UJ, ue, UK, anq, anr int32
	var UL, iM, ans, UM, ant, UN, UO, UP, anu, UQ, anv, UR, uf, yZ, US, ug int32
	var UT, anw, anx, UU, ov, uh, y0, anz, w, x, y, z, A, B, UV, UW int32
	var y1, anA, y2, iN, anB, ow, UX, j5, la, anC, UY, ui, anD, UZ, anE, anF int32
	var U0, anG, U1, anH, anI, anJ, U2, lb, ox, U3, lc, gD, U4, y3, y4, anK int32
	var anL, y5, oy, anM, anN, anO, anP, anQ, U5, anR, U6, uj, U7, U8, U9, Va int32
	var Vb, Vc, anS, anT, anU, anV, oz, ld, anW, Vd, Ve, anX, Vf, anY, uk, anZ int32
	var an0, Vg, an1, an2, Vh, j6, f6, Vi, Vj, bd, be, aG, a5, bf, fk, j7 int32
	var bx, dm, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, y6, Vk, Vl int32
	var oA, Vm, oB, an3, an4, ul, Vn, gE, cu, f7, dv, fl, Vo, an5, oC, j8 int32
	var oD, oE, bV, bZ, um, y7, an6, Vp, y8, aC, gF, f8, j9, fm, eO, bW int32
	var eP, an7, ka, le, un, kb, y9, an8, f9, en, dw, ee, gG, za, an9, kc int32
	var zb, aoa, gH, kd, ke, zc, lf, zd, aob, Vq, uo, up, kf, kg, ze, aoc int32
	var fn, fo, zf, aod, uq, oF, Vr, aoe, ur, zg, zh, zi, zj, oG, Vs, aof int32
	var us, ut, eQ, eo, lg, Vt, aog, zk, Vu, fp, fq, fr, Vv, Vw, Vx, uu int32
	var zl, Vy, Vz, lh, VA, aoh, li, zm, aoi, VB, fs, ft, eR, fu, fv, eS int32
	var eT, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, zn, aoj, V int32
	var r, p, q, W, v, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var cp, gI, c6, cq, cr, VC, dx, VD, VE, VF, cs, VG, VH, VI, VJ, VK int32
	var VL, VM, VN, aok, aol, zo, a8, a9, ba, bB, bc, aom, aon, aoo, aop, aoq int32
	var aor, aos, aot, VO, VP, VQ, VR, VS, lj, lk, VT, aou, aov, fI, iO, fJ int32
	var iP, dy, iQ, ga, VU, aow, oH, VV, VW, oI, aox, oJ, VX, VY, oK, aoy int32
	var oL, VZ, V0, V1, oM, aoz, V2, iR, gb, gc, aoA, uv, zp, aoB, V3, V4 int32
	var V5, zq, zr, uw, ll, lm, ux, V6, aoC, V7, V8, uy, aoD, V9, zs, oN int32
	var zt, aoE, Wa, aoF, aoG, aoH, aoI, oO, ln, iS, lo, oP, oQ, oR, oS, lp int32
	var oT, oU, oV, oW, oX, oY, oZ, o0, aoJ, zu, o1, aoK, aoL, Wb, aoM, aoN int32
	var zv, Wc, iT, o2, aoO, aoP, zw, zx, Wd, aoQ, aoR, aoS, aoT, aoU, aoV, zy int32
	var zz, lq, aoW, o3, uz, aoX, aoY, We, zA, o4, aoZ, Wf, Wg, ao0, gd, o5 int32
	var hz, o6, Wh, lr, ls, o7, o8, Wi, ao1, o9, Wj, Wk, pa, ao2, pb, Wl int32
	var Wm, pc, ao3, pd, Wn, Wo, pe, ao4, Wp, iU, ge, gf, ao5, uA, zB, ao6 int32
	var Wq, Wr, Ws, zC, zD, uB, lt, lu, uC, Wt, ao7, Wu, uD, pf, pg, Wv int32
	var zE, zF, zG, zH, Ww, Wx, Wy, Wz, WA, WB, WC, WD, WE, WF, WG, WH int32
	var WI, WJ, WK, WL, WM, WN, WO, WP, WQ, WR, WS, WT, WU, WV, WW, WX int32
	var WY, WZ, W0, W1, W2, W3, W4, W5, W6, W7, zI, W8, ph, pi, pj, pk int32
	var pl, ao8, zJ, ao9, W9, zK, pm, zL, apa, Xa, apb, lv, apc, apd, ape, apf int32
	var Xb, Xc, Xd, Xe, zM, zN, zO, zP, Xf, apg, Xg, Xh, Xi, aph, Xj, Xk int32
	var Xl, Xm, Xn, pn, po, pp, pq, pr, api, Xo, Xp, Xq, Xr, Xs, lw, lx int32
	var ly, lz, Xt, Xu, Xv, Xw, Xx, Xy, Xz, XA, XB, XC, XD, XE, XF, XG int32
	var XH, XI, XJ, XK, XL, XM, XN, XO, XP, XQ, XR, XS, XT, XU, XV, XW int32
	var XX, XY, XZ, X0, X1, X2, lA, lB, lC, lD, X3, X4, X5, X6, X7, X8 int32
	var X9, Ya, Yb, Yc, Yd, Ye, Yf, Yg, Yh, Yi, Yj, Yk, Yl, Ym, Yn, Yo int32
	var Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, Yy, Yz, YA, zQ, YB, YC, YD int32
	var YE, YF, YG, YH, YI, YJ, YK, YL, YM, YN, YO, YP, YQ, YR, YS, YT int32
	var zR, YU, YV, YW, YX, YY, YZ, Y0, Y1, Y2, Y3, Y4, Y5, Y6, Y7, Y8 int32
	var Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo int32
	var Zp, Zq, Zr, Zs, Zt, Zu, Zv, Zw, Zx, Zy, Zz, ZA, ZB, ZC, ZD, ZE int32
	var ZF, ZG, ZH, ZI, ZJ, ZK, ZL, ZM, ZN, ps, pt, pu, pv, ZO, apj, lE int32
	var lF, lG, lH, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, ZX, ZY, ZZ, Z0, Z1 int32
	var Z2, Z3, Z4, Z5, Z6, Z7, Z8, Z9, aaa, aab, aac, aad, aae, aaf, aag, aah int32
	var aai, aaj, aak, aal, aam, aan, aao, pw, px, py, pz, aap, aaq, aar, aas, zS int32
	var aat, lI, lJ, lK, lL, aau, dH, dI, dJ, aav, aaw, aax, aay, aaz, aaA, aaB int32
	var aaC, aaD, aaE, zT, aaF, aaG, aaH, aaI, aaJ, aaK, aaL, aaM, aaN, aaO, aaP, aaQ int32
	var aaR, aaS, aaT, aaU, aaV, aaW, aaX, aaY, aaZ, aa0, aa1, aa2, aa3, aa4, aa5, aa6 int32
	var aa7, aa8, aa9, aba, abb, abc, abd, abe, abf, abg, abh, abi, abj, abk, abl, abm int32
	var abn, abo, pA, pB, pC, pD, abp, abq, abr, abs, zU, abt, abu, abv, abw, zV int32
	var abx, pE, pF, pG, pH, aby, abz, abA, abB, abC, abD, abE, abF, abG, abH, abI int32
	var abJ, abK, abL, abM, abN, abO, abP, abQ, abR, abS, abT, abU, abV, abW, abX, apk int32
	var abY, abZ, ab0, zW, ab1, apl, ab2, ab3, ab4, zX, ab5, ab6, ab7, ab8, ab9, aca int32
	var pI, pJ, pK, pL, pM, pN, fK, fL, fM, eU, uE, acb, acc, apm, pO, uF int32
	var apn, apo, acd, zY, ace, zZ, z0, z1, acf, acg, ach, aci, acj, ack, acl, acm int32
	var acn, aco, acp, acq, acr, acs, act, acu, acv, acw, acx, c0, acy, acz, acA, acB int32
	var acC, acD, acE, acF, acG, acH, app, uG, uH, uI, uJ, ep, iV, ef, iW, hA int32
	var iX, acI, acJ, apq, apr, aps, apt, apu, pP, pQ, apv, acK, acL, apw, apx, apy int32
	var apz, acM, apA, lM, apB, apC, pR, apD, acN, acO, apE, acP, acQ, acR, acS, acT int32
	var ao, ap, aq, ar, as, at, z2, z3, z4, acU, z5, acV, acW, acX, acY, acZ int32
	var z6, ac0, uK, ac1, apF, apG, apH, apI, ac2, gg, pS, eV, pT, eW, ac3, gh int32
	var z7, ac4, apJ, pU, ac5, ac6, pV, apK, pW, ac7, ac8, pX, apL, pY, ac9, ada int32
	var adb, pZ, apM, adc, iY, gi, gj, apN, uL, z8, apO, add, ade, adf, z9, Aa int32
	var uM, lN, lO, uN, adg, apP, adh, p0, Ab, apQ, adi, Ac, p1, Ad, apR, adj int32
	var apS, gJ, adk, lP, apT, apU, apV, apW, apX, apY, adl, apZ, adm, ap0, ap1, ap2 int32
	var ap3, ap4, ap5, adn, ado, Ae, Af, Ag, Ah, adp, ap6, adq, ap7, adr, ads, adt int32
	var ap8, iZ, uO, hB, uP, Ai, adu, adv, eq, uQ, adw, gk, adx, ap9, p2, ady int32
	var adz, p3, aqa, p4, adA, adB, p5, aqb, p6, adC, adD, adE, p7, aqc, adF, i0 int32
	var gl, gm, aqd, uR, Aj, aqe, adG, adH, adI, Ak, Al, uS, lQ, lR, uT, adJ int32
	var aqf, adK, uU, Am, aqg, adL, An, p8, Ao, aqh, adM, aqi, aqj, uV, gK, aqk int32
	var adN, aql, aqm, Ap, adO, Aq, lS, adP, Ar, adQ, adR, aqn, aqo, aqp, adS, adT int32
	var adU, aqq, i1, uW, hC, uX, As, adV, adW, er, uY, adX, gn, adY, aqr, p9 int32
	var adZ, ad0, qa, aqs, qb, ad1, ad2, qc, aqt, qd, ad3, ad4, ad5, qe, aqu, ad6 int32
	var i2, gp, gq, aqv, uZ, At, aqw, ad7, ad8, ad9, Au, Av, u0, lT, lU, u1 int32
	var aea, aqx, aeb, u2, Aw, aqy, aec, Ax, qf, Ay, aqz, aed, aqA, aqB, Az, hD int32
	var aqC, aqD, aqE, aee, aef, aeg, aqF, aqG, AA, aeh, AB, aei, aej, aek, ael, aqH int32
	var eX, eY, es, et, eu, aem, aqI, aqJ, aqK, aqL, qg, qh, qi, qj, aen, aqM int32
	var aeo, AC, aep, qk, AD, AE, aeq, aqN, u3, ql, qm, qn, u4, u5, u6, u7 int32
	var u8, u9, va, vb, vc, vd, ve, vf, vg, aer, vh, vi, vj, AF, vk, AG int32
	var vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, aes, aqO, aqP, aqQ int32
	var aqR, aet, vx, aeu, aev, gr, gL, AH, aqS, aew, aex, aqT, aqU, aey, aez, AI int32
	var aeA, c1, cS, cT, cU, cV, aeB, aeC, aeD, AJ, aeE, aqV, aqW, cj, ck, b1 int32
	var cl, aqX, al, an, aj, aeF, aqY, aqZ, aq0, aq1, AK, aeG, aq2, qo, vy, aq3 int32
	var aq4, aeH, AL, aeI, aq5, aq6, h, i, AM, AN, AO, AP, AQ, AR, AS, AT int32
	var AU, AV, AW, AX, AY, AZ, A0, A1, aq7, aeJ, aeK, aeL int32
	var aq8, aq9, ara, arb, arc, ard, are int64
	var arf, arg, A2, A3, aeM, A4, A5, aeN, arh, aeO, A6, vz float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aeU, aeV, aeW, aeY, afl, afr, afM, agp, aho, aiv, aiG, ale, als, alA, alU, al8
	_, _, _, _, _, _, _, _ = amd, amW, anH, anO, anT, aoT, aps, apW
	ev = 0
	aeP = m.G0
	vA = aeP - 192
	m.G0 = vA
	aeQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ev
	S = l0
	g = l1
	d = vA
	f = aeQ
	dn = vA + 100
	do = ev
	T = ev
	U = ev
	hE = ev
	n = ev
	dp = ev
	dq = ev
	dr = ev
	ds = ev
	dz = ev
	s = ev
	o = ev
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	hF = *(*int32)(unsafe.Add(a, _consts[3]))
	if 4 < hF {
		goto ik
	}
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	a6 = bX + 32
	if 1 < hF {
		goto il
	}
	if hF == 1 {
		goto im
	}
	cm = 0
	if uint32(a6) <= uint32(b+16) {
		h = d
		i = cm
		goto b
	}
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aeR = int32(*(*uint8)(unsafe.Add(a, uint32(A7)+uint32(_consts[5]))))
	if aeR&32 == 0 {
		goto in
	}
	lV = b + 1
io:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = lV
	A8 = lV + 1
	if uint32(a6) <= uint32(A8) {
		h = d
		i = cm
		goto b
	}
	aeS = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	aeT = int32(*(*uint8)(unsafe.Add(a, uint32(aeS)+uint32(_consts[5]))))
	if aeT&32 != 0 {
		lV = A8
		goto io
	}
	AK = lV + 0
ip:
	aeG = AK - b
	*(*int32)(unsafe.Add(a, _consts[6])) = aeG
	aq2 = *(*int32)(unsafe.Add(a, _consts[0]))
	qo = b
	vy = aq2
iq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(AK) <= uint32(qo) {
		goto ir
	}
	aq3 = int32(*(*uint8)(unsafe.Add(a, uint32(qo))))
	switch aq3 + -10 {
	case 0:
		goto by
	default:
		AL = vy
	case 3:
		goto is
	}
cw:
	qo = qo + 1
	vy = AL
	goto iq
bz:
	aq7 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = AM
	g = AN
	d = AO
	f = aq7
	dn = AP
	do = AQ
	T = AR
	U = AS
	hE = AT
	n = AU
	dp = AV
	dq = AW
	dr = AX
	ds = AY
	dz = AZ
	s = A0
	o = A1
	goto aC
b:
	m.G0 = h + 192
	m.StepsLeft = c
	return i
f:
	aeF = *(*int32)(unsafe.Add(a, _consts[7]))
	if aeF == 0 {
		h = al
		i = aj
		goto b
	}
	aqY = *(*int32)(unsafe.Add(a, _consts[2]))
	aqZ = *(*int32)(unsafe.Add(a, _consts[6]))
	aq0 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	m.T0[aeF].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, aj, an, aqY, aqZ, aq0)
	a = m.M
	c = m.StepsLeft
	aq1 = m.ExcPending
	if aq1 != 0 {
		goto c
	}
	h = al
	i = aj
	goto b
cx:
	al = d
	an = f
	aj = 411
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[6])) = cl - b1
	aqX = int32(*(*int8)(unsafe.Add(a, uint32(b1))))
	al = cj
	an = ck
	aj = aqX
	goto f
it:
	cj = d
	ck = f
	b1 = b
	cl = b + 1
	goto r
ai:
	*(*int32)(unsafe.Add(a, _consts[3])) = 3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + aeu
	*(*int32)(unsafe.Add(a, _consts[9])) = gr - vx
	al = d
	an = f
	aj = 34
	goto f
cy:
	m.StepsLeft = c - 1
	aqV = Fn419(m, aeB, AJ)
	a = m.M
	c = m.StepsLeft
	aqW = m.ExcPending
	if aqW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aeC))) = aqV
	al = aeD
	an = AJ
	aj = aeE
	goto f
u:
	if cS == 0 {
		al = cT
		an = cU
		aj = cV
		goto f
	}
	aeB = c1
	aeC = cS
	aeD = cT
	AJ = cU
	aeE = cV
	goto cy
cz:
	vx = aet + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = vx
	aeu = vx - b
	*(*int32)(unsafe.Add(a, _consts[6])) = aeu
	aev = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	gr = vx
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bX) <= uint32(gr) {
		goto ai
	}
	gL = gr + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gL
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	switch AH + -34 {
	case 0:
		goto iu
	case 1:
		gr = gL
		goto aj
	case 2:
		goto iv
	default:
	}
	if AH == 92 {
		goto iw
	}
	if AH != 123 {
		gr = gL
		goto aj
	}
	aqS = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if aqS != 36 {
		gr = gL
		goto aj
	}
	goto ai
bA:
	aes = *(*int32)(unsafe.Add(a, _consts[7]))
	if aes == 0 {
		AM = vh
		AN = vi
		AO = vj
		AP = vk
		AQ = vl
		AR = vm
		AS = vn
		AT = vo
		AU = vp
		AV = vq
		AW = vr
		AX = vs
		AY = vt
		AZ = vu
		A0 = vv
		A1 = vw
		goto bz
	}
	aqO = *(*int32)(unsafe.Add(a, _consts[2]))
	aqP = *(*int32)(unsafe.Add(a, _consts[6]))
	aqQ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	m.T0[aes].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, AG, AF, aqO, aqP, aqQ)
	a = m.M
	c = m.StepsLeft
	aqR = m.ExcPending
	if aqR != 0 {
		goto c
	}
	AM = vh
	AN = vi
	AO = vj
	AP = vk
	AQ = vl
	AR = vm
	AS = vn
	AT = vo
	AU = vp
	AV = vq
	AW = vr
	AX = vs
	AY = vt
	AZ = vu
	A0 = vv
	A1 = vw
	goto bz
a3:
	aer = 392
	if ql == 0 {
		al = qm
		an = qn
		aj = aer
		goto f
	}
	vh = u3
	vi = ql
	vj = qm
	AF = qn
	vk = u4
	AG = aer
	vl = u5
	vm = u6
	vn = u7
	vo = u8
	vp = u9
	vq = va
	vr = vb
	vs = vc
	vt = vd
	vu = ve
	vv = vf
	vw = vg
	goto bA
cA:
	aep = AC - b
	*(*int32)(unsafe.Add(a, _consts[6])) = aep
	qk = AC
	AD = aep
ix:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bX) <= uint32(qk) {
		goto cB
	}
	AE = qk + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = AE
	aeq = int32(*(*uint8)(unsafe.Add(a, uint32(qk))))
	if aeq == 63 {
		goto iy
	}
	switch aeq + -10 {
	case 0, 3:
		goto cC
	default:
	}
iz:
	qk = AE
	AD = AD + 1
	goto ix
iA:
	aen = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aen
	aqM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aqM != 61 {
		cj = d
		ck = f
		b1 = b
		cl = aen
		goto r
	}
	aeo = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = aeo
	*(*int32)(unsafe.Add(a, _consts[1])) = b + aeo
	al = d
	an = f
	aj = 361
	goto f
aD:
	*(*int32)(unsafe.Add(a, _consts[6])) = qj - qi
	al = qg
	an = qh
	aj = 410
	goto f
C:
	aem = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[6])) = eu - aem
	aqI = int32(*(*int8)(unsafe.Add(a, uint32(aem))))
	m.StepsLeft = c - 1
	Fn506(m, aqI)
	a = m.M
	c = m.StepsLeft
	aqJ = m.ExcPending
	if aqJ != 0 {
		goto c
	}
	aqK = *(*int32)(unsafe.Add(a, _consts[2]))
	aqL = int32(*(*int8)(unsafe.Add(a, uint32(aqK))))
	al = es
	an = et
	aj = aqL
	goto f
E:
	al = eX
	an = eY
	aj = 412
	goto f
cD:
	adV = *(*int32)(unsafe.Add(a, _consts[2]))
	adW = As - adV
	*(*int32)(unsafe.Add(a, _consts[6])) = adW
	er = adW + -2
	uY = adV + 2
iB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if er != 0 {
		goto iC
	}
	gn = As
iD:
	*(*int32)(unsafe.Add(a, uint32(hC)+56)) = er
	adY = 0
	if gn&3 == adY {
		goto cE
	}
	if er == 0 {
		goto cE
	}
	aqr = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	if aqr != 95 {
		goto iE
	}
	lT = gn
	lU = er
aE:
	u1 = lT
	aea = lU
iF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aqx = int32(*(*uint8)(unsafe.Add(a, uint32(u1))))
	if aqx != 95 {
		goto iG
	}
	u2 = u1
iH:
	if u2 == 0 {
		Az = er
		hD = gn
		goto cF
	}
	m.StepsLeft = c - 1
	Aw = Fn5426(m, gn, er)
	a = m.M
	c = m.StepsLeft
	aqy = m.ExcPending
	if aqy != 0 {
		goto c
	}
	aec = hC + 56
	Ax = Aw
	qf = Aw
iI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(Ax))))
	if Ay == 95 {
		goto iJ
	}
	if Ay == 0 {
		goto iK
	}
	*(*uint8)(unsafe.Add(a, uint32(qf))) = uint8(Ay)
	aed = qf + 1
iL:
	Ax = Ax + 1
	qf = aed
	goto iI
cG:
	adu = *(*int32)(unsafe.Add(a, _consts[2]))
	adv = Ai - adu
	*(*int32)(unsafe.Add(a, _consts[6])) = adv
	eq = adv + -2
	uQ = adu + 2
iM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if eq != 0 {
		goto iN
	}
	gk = Ai
iO:
	*(*int32)(unsafe.Add(a, uint32(hB)+56)) = eq
	adx = 0
	if gk&3 == adx {
		goto cH
	}
	if eq == 0 {
		goto cH
	}
	ap9 = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	if ap9 != 95 {
		goto iP
	}
	lQ = gk
	lR = eq
aF:
	uT = lQ
	adJ = lR
iQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aqf = int32(*(*uint8)(unsafe.Add(a, uint32(uT))))
	if aqf != 95 {
		goto iR
	}
	uU = uT
iS:
	if uU == 0 {
		uV = eq
		gK = gk
		goto cI
	}
	m.StepsLeft = c - 1
	Am = Fn5426(m, gk, eq)
	a = m.M
	c = m.StepsLeft
	aqg = m.ExcPending
	if aqg != 0 {
		goto c
	}
	adL = hB + 56
	An = Am
	p8 = Am
iT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(An))))
	if Ao == 95 {
		goto iU
	}
	if Ao == 0 {
		goto iV
	}
	*(*uint8)(unsafe.Add(a, uint32(p8))) = uint8(Ao)
	adM = p8 + 1
iW:
	An = An + 1
	p8 = adM
	goto iT
cJ:
	gh = ac3 - eW
	*(*int32)(unsafe.Add(a, _consts[6])) = gh
	*(*int32)(unsafe.Add(a, uint32(eV)+56)) = gh
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	ac4 = 0
	if eW&3 == ac4 {
		goto cK
	}
	if gh == 0 {
		goto cK
	}
	apJ = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if apJ != 95 {
		goto iX
	}
	lN = eW
	lO = gh
aG:
	uN = lN
	adg = lO
iY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apP = int32(*(*uint8)(unsafe.Add(a, uint32(uN))))
	if apP != 95 {
		goto iZ
	}
	p0 = uN
i0:
	if p0 == 0 {
		gJ = eW
		goto cL
	}
	m.StepsLeft = c - 1
	Ab = Fn5426(m, eW, gh)
	a = m.M
	c = m.StepsLeft
	apQ = m.ExcPending
	if apQ != 0 {
		goto c
	}
	adi = eV + 56
	Ac = Ab
	p1 = Ab
i1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(Ac))))
	if Ad == 95 {
		goto i2
	}
	if Ad == 0 {
		goto i3
	}
	*(*uint8)(unsafe.Add(a, uint32(p1))) = uint8(Ad)
	adj = p1 + 1
i4:
	Ac = Ac + 1
	p1 = adj
	goto i1
i5:
	ac2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if dx == 2 {
		cj = cq
		ck = cr
		b1 = ac2
		cl = cs
		goto r
	}
	gg = gI
	pS = c6
	eV = cq
	pT = cr
	eW = ac2
	ac3 = cs
	goto cJ
cM:
	ac1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if ac1 == 0 {
		h = z6
		i = uK
		goto b
	}
	apF = *(*int32)(unsafe.Add(a, _consts[2]))
	apG = *(*int32)(unsafe.Add(a, _consts[6]))
	apH = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	m.T0[ac1].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, uK, ac0, apF, apG, apH)
	a = m.M
	c = m.StepsLeft
	apI = m.ExcPending
	if apI != 0 {
		goto c
	}
	h = z6
	i = uK
	goto b
cN:
	*(*int32)(unsafe.Add(a, uint32(acV))) = acY
	z6 = acW
	ac0 = acX
	uK = acZ
	goto cM
cO:
	if z2 == 0 {
		z6 = z3
		ac0 = z4
		uK = z5
		goto cM
	}
	acV = z2
	acW = z3
	acX = z4
	acY = acU
	acZ = z5
	goto cN
g:
	*(*int32)(unsafe.Add(a, _consts[6])) = as
	z2 = ao
	z3 = ap
	z4 = aq
	acU = ar
	z5 = at
	goto cO
cP:
	acT = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = acP
	ap = acQ
	aq = acR
	ar = acT
	as = acS - acT
	at = 310
	goto g
ak:
	acI = *(*int32)(unsafe.Add(a, _consts[10]))
	if acI == 0 {
		goto i6
	}
	acJ = 0
	*(*int32)(unsafe.Add(a, uint32(ef)+56)) = acJ
	*(*int32)(unsafe.Add(a, uint32(ef)+40)) = acJ
	apq = *(*int32)(unsafe.Add(a, _consts[2]))
	apr = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = c - 1
	aps = m.T0[acI].(func(*base.Module, int32, int32, int32, int32) int32)(m, ef+40, ef+56, apq+hA, apr-hA)
	a = m.M
	c = m.StepsLeft
	apt = m.ExcPending
	if apt != 0 {
		goto c
	}
	apu = *(*int32)(unsafe.Add(a, uint32(ef)+40))
	pP = *(*int32)(unsafe.Add(a, uint32(ef)+56))
	m.StepsLeft = c - 1
	pQ = Fn5415(m, pP&-8+24)
	a = m.M
	c = m.StepsLeft
	apv = m.ExcPending
	if apv != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pQ)+12)) = pP
	acK = 0
	*(*int32)(unsafe.Add(a, uint32(pQ)+8)) = acK
	*(*int64)(unsafe.Add(a, uint32(pQ))) = 94489280513
	acL = pQ + 16
	if pP == acK {
		goto i7
	}
	base.MemoryCopy(m, acL, apu, pP)
i7:
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(ep))) = pQ
	apw = 0
	*(*uint8)(unsafe.Add(a, uint32(acL+pP))) = uint8(apw)
	apx = *(*int32)(unsafe.Add(a, uint32(ef)+40))
	m.StepsLeft = c - 1
	Fn5416(m, apx)
	a = m.M
	c = m.StepsLeft
	apy = m.ExcPending
	if apy != 0 {
		goto c
	}
	c1 = ep
	cS = iV
	cT = ef
	cU = iW
	cV = iX
	goto u
a4:
	ep = uG
	iV = uH
	ef = uI
	iW = uJ
	hA = 0
	iX = 262
	goto ak
cQ:
	app = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[6])) = acH - app
	uG = acD
	uH = acE
	uI = acF
	uJ = acG
	goto a4
cR:
	acC = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = acy
	ap = acz
	aq = acA
	ar = acC
	as = acB - acC
	at = 341
	goto g
v:
	h = c0
	i = 0
	goto b
cS:
	acx = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = act
	ap = acu
	aq = acv
	ar = acx
	as = acw - acx
	at = 301
	goto g
cT:
	acs = 393
	if zZ != 0 {
		vh = ace
		vi = zZ
		vj = z0
		AF = z1
		vk = acf
		AG = acs
		vl = acg
		vm = ach
		vn = aci
		vo = acj
		vp = ack
		vq = acl
		vr = acm
		vs = acn
		vt = aco
		vu = acp
		vv = acq
		vw = acr
		goto bA
	}
	al = z0
	an = z1
	aj = acs
	goto f
G:
	uE = *(*int32)(unsafe.Add(a, _consts[2]))
	acb = -1
	acc = uE ^ acb + eU
	*(*int32)(unsafe.Add(a, _consts[6])) = acc
	*(*int32)(unsafe.Add(a, _consts[1])) = acc + uE
	apm = *(*int32)(unsafe.Add(a, _consts[0]))
	pO = uE
	uF = apm
i8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(pO) < uint32(eU+acb) {
		goto i9
	}
	z2 = fK
	z3 = fL
	z4 = fM
	acU = uE
	z5 = 282
	goto cO
aH:
	*(*int32)(unsafe.Add(a, _consts[6])) = pN - pM
	ep = pI
	iV = pJ
	ef = pK
	iW = pL
	hA = 10
	iX = 264
	goto ak
cU:
	aca = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = ab6
	ap = ab7
	aq = ab8
	ar = aca
	as = ab9 - aca
	at = 350
	goto g
cV:
	ao = ab2
	ap = ab3
	aq = ab4
	ar = zX
	as = ab5 - zX
	at = 325
	goto g
ja:
	apl = *(*int32)(unsafe.Add(a, _consts[2]))
	ab2 = a8
	ab3 = a9
	ab4 = ba
	zX = apl
	ab5 = bc
	goto cV
cW:
	ao = abY
	ap = abZ
	aq = ab0
	ar = zW
	as = ab1 - zW
	at = 342
	goto g
jb:
	apk = *(*int32)(unsafe.Add(a, _consts[2]))
	abY = a8
	abZ = a9
	ab0 = ba
	zW = apk
	ab1 = bc
	goto cW
cX:
	abX = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = abT
	ap = abU
	aq = abV
	ar = abX
	as = abW - abX
	at = 298
	goto g
cY:
	abS = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = abO
	ap = abP
	aq = abQ
	ar = abS
	as = abR - abS
	at = 308
	goto g
cZ:
	abN = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = abJ
	ap = abK
	aq = abL
	ar = abN
	as = abM - abN
	at = 345
	goto g
c0:
	abI = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = abE
	ap = abF
	aq = abG
	ar = abI
	as = abH - abI
	at = 322
	goto g
c1:
	abD = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = abz
	ap = abA
	aq = abB
	ar = abD
	as = abC - abD
	at = 348
	goto g
aI:
	aby = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = pE
	ap = pF
	aq = pG
	ar = aby
	as = pH - aby
	at = 275
	goto g
c2:
	ao = abu
	ap = abv
	aq = abw
	ar = zV
	as = abx - zV
	at = 276
	goto g
c3:
	ao = abq
	ap = abr
	aq = abs
	ar = zU
	as = abt - zU
	at = 324
	goto g
aJ:
	abp = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = pA
	ap = pB
	aq = pC
	ar = abp
	as = pD - abp
	at = 272
	goto g
c4:
	abo = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = abk
	ap = abl
	aq = abm
	ar = abo
	as = abn - abo
	at = 273
	goto g
c5:
	abj = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = abf
	ap = abg
	aq = abh
	ar = abj
	as = abi - abj
	at = 297
	goto g
c6:
	abe = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aba
	ap = abb
	aq = abc
	ar = abe
	as = abd - abe
	at = 316
	goto g
c7:
	aa9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aa5
	ap = aa6
	aq = aa7
	ar = aa9
	as = aa8 - aa9
	at = 340
	goto g
c8:
	aa4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aa0
	ap = aa1
	aq = aa2
	ar = aa4
	as = aa3 - aa4
	at = 305
	goto g
c9:
	aaZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aaV
	ap = aaW
	aq = aaX
	ar = aaZ
	as = aaY - aaZ
	at = 299
	goto g
da:
	aaU = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aaQ
	ap = aaR
	aq = aaS
	ar = aaU
	as = aaT - aaU
	at = 302
	goto g
db:
	aaP = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aaL
	ap = aaM
	aq = aaN
	ar = aaP
	as = aaO - aaP
	at = 321
	goto g
dc:
	aaK = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aaG
	ap = aaH
	aq = aaI
	ar = aaK
	as = aaJ - aaK
	at = 313
	goto g
dd:
	ao = aaC
	ap = aaD
	aq = aaE
	ar = zT
	as = aaF - zT
	at = 326
	goto g
de:
	aaB = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aax
	ap = aay
	aq = aaz
	ar = aaB
	as = aaA - aaB
	at = 320
	goto g
z:
	aav = 4
	aaw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aaw + aav
	ao = dH
	ap = dI
	aq = dJ
	ar = aaw
	as = aav
	at = 339
	goto g
al:
	aau = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = lI
	ap = lJ
	aq = lK
	ar = aau
	as = lL - aau
	at = 296
	goto g
df:
	ao = aaq
	ap = aar
	aq = aas
	ar = zS
	as = aat - zS
	at = 288
	goto g
aK:
	aap = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = pw
	ap = px
	aq = py
	ar = aap
	as = pz - aap
	at = 281
	goto g
dg:
	aao = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aak
	ap = aal
	aq = aam
	ar = aao
	as = aan - aao
	at = 332
	goto g
dh:
	aaj = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aaf
	ap = aag
	aq = aah
	ar = aaj
	as = aai - aaj
	at = 337
	goto g
di:
	aae = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = aaa
	ap = aab
	aq = aac
	ar = aae
	as = aad - aae
	at = 317
	goto g
dj:
	Z9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Z5
	ap = Z6
	aq = Z7
	ar = Z9
	as = Z8 - Z9
	at = 280
	goto g
dk:
	Z4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Z0
	ap = Z1
	aq = Z2
	ar = Z4
	as = Z3 - Z4
	at = 306
	goto g
dl:
	ZZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = ZV
	ap = ZW
	aq = ZX
	ar = ZZ
	as = ZY - ZZ
	at = 333
	goto g
dm:
	ZU = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = ZQ
	ap = ZR
	aq = ZS
	ar = ZU
	as = ZT - ZU
	at = 319
	goto g
am:
	ZP = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = lE
	ap = lF
	aq = lG
	ar = ZP
	as = lH - ZP
	at = 323
	goto g
aL:
	ZO = 4
	*(*int32)(unsafe.Add(a, _consts[6])) = ZO
	apj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = apj + ZO
	uG = ps
	uH = pt
	uI = pu
	uJ = pv
	goto a4
dn:
	ZN = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = ZJ
	ap = ZK
	aq = ZL
	ar = ZN
	as = ZM - ZN
	at = 294
	goto g
do:
	ZI = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = ZE
	ap = ZF
	aq = ZG
	ar = ZI
	as = ZH - ZI
	at = 303
	goto g
dp:
	ZD = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Zz
	ap = ZA
	aq = ZB
	ar = ZD
	as = ZC - ZD
	at = 290
	goto g
dq:
	Zy = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Zu
	ap = Zv
	aq = Zw
	ar = Zy
	as = Zx - Zy
	at = 300
	goto g
dr:
	Zt = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Zp
	ap = Zq
	aq = Zr
	ar = Zt
	as = Zs - Zt
	at = 334
	goto g
ds:
	Zo = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Zk
	ap = Zl
	aq = Zm
	ar = Zo
	as = Zn - Zo
	at = 312
	goto g
dt:
	Zj = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Zf
	ap = Zg
	aq = Zh
	ar = Zj
	as = Zi - Zj
	at = 285
	goto g
du:
	Ze = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Za
	ap = Zb
	aq = Zc
	ar = Ze
	as = Zd - Ze
	at = 336
	goto g
dv:
	Y9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Y5
	ap = Y6
	aq = Y7
	ar = Y9
	as = Y8 - Y9
	at = 315
	goto g
dw:
	Y4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Y0
	ap = Y1
	aq = Y2
	ar = Y4
	as = Y3 - Y4
	at = 307
	goto g
dx:
	YZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = YV
	ap = YW
	aq = YX
	ar = YZ
	as = YY - YZ
	at = 344
	goto g
dy:
	ao = YR
	ap = YS
	aq = YT
	ar = zR
	as = YU - zR
	at = 353
	goto g
dz:
	YQ = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = YM
	ap = YN
	aq = YO
	ar = YQ
	as = YP - YQ
	at = 351
	goto g
dA:
	YL = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = YH
	ap = YI
	aq = YJ
	ar = YL
	as = YK - YL
	at = 346
	goto g
dB:
	YG = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = YC
	ap = YD
	aq = YE
	ar = YG
	as = YF - YG
	at = 335
	goto g
dC:
	ao = Yy
	ap = Yz
	aq = YA
	ar = zQ
	as = YB - zQ
	at = 352
	goto g
dD:
	Yx = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Yt
	ap = Yu
	aq = Yv
	ar = Yx
	as = Yw - Yx
	at = 349
	goto g
dE:
	Ys = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Yo
	ap = Yp
	aq = Yq
	ar = Ys
	as = Yr - Ys
	at = 343
	goto g
dF:
	Yn = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Yj
	ap = Yk
	aq = Yl
	ar = Yn
	as = Ym - Yn
	at = 283
	goto g
dG:
	Yi = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Ye
	ap = Yf
	aq = Yg
	ar = Yi
	as = Yh - Yi
	at = 309
	goto g
dH:
	Yd = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = X9
	ap = Ya
	aq = Yb
	ar = Yd
	as = Yc - Yd
	at = 286
	goto g
dI:
	X8 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = X4
	ap = X5
	aq = X6
	ar = X8
	as = X7 - X8
	at = 274
	goto g
an:
	X3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = lA
	ap = lB
	aq = lC
	ar = X3
	as = lD - X3
	at = 289
	goto g
dJ:
	X2 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = XY
	ap = XZ
	aq = X0
	ar = X2
	as = X1 - X2
	at = 291
	goto g
dK:
	XX = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = XT
	ap = XU
	aq = XV
	ar = XX
	as = XW - XX
	at = 304
	goto g
dL:
	XS = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = XO
	ap = XP
	aq = XQ
	ar = XS
	as = XR - XS
	at = 347
	goto g
dM:
	XN = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = XJ
	ap = XK
	aq = XL
	ar = XN
	as = XM - XN
	at = 278
	goto g
dN:
	XI = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = XE
	ap = XF
	aq = XG
	ar = XI
	as = XH - XI
	at = 318
	goto g
dO:
	XD = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Xz
	ap = XA
	aq = XB
	ar = XD
	as = XC - XD
	at = 314
	goto g
dP:
	Xy = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Xu
	ap = Xv
	aq = Xw
	ar = Xy
	as = Xx - Xy
	at = 284
	goto g
ao:
	Xt = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = lw
	ap = lx
	aq = ly
	ar = Xt
	as = lz - Xt
	at = 295
	goto g
dQ:
	Xs = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Xo
	ap = Xp
	aq = Xq
	ar = Xs
	as = Xr - Xs
	at = 286
	goto g
aM:
	api = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[6])) = pr - api
	ep = pn
	iV = po
	ef = pp
	iW = pq
	hA = 0
	iX = 265
	goto ak
dR:
	Xn = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Xj
	ap = Xk
	aq = Xl
	ar = Xn
	as = Xm - Xn
	at = 279
	goto g
jc:
	*(*int32)(unsafe.Add(a, uint32(hz)+56)) = pf
	if uD == 0 {
		lv = pg
		goto dS
	}
	m.StepsLeft = c - 1
	zJ = Fn5426(m, pg, pf)
	a = m.M
	c = m.StepsLeft
	ao9 = m.ExcPending
	if ao9 != 0 {
		goto c
	}
	W9 = hz + 56
	zK = zJ
	pm = zJ
jd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(zK))))
	if zL == 95 {
		goto je
	}
	if zL == 0 {
		goto jf
	}
	*(*uint8)(unsafe.Add(a, uint32(pm))) = uint8(zL)
	Xa = pm + 1
jg:
	zK = zK + 1
	pm = Xa
	goto jd
jh:
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(gd))) = 0
	c1 = gd
	cS = o5
	cT = hz
	cU = o6
	cV = 260
	goto u
aN:
	ao8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[6])) = pl - ao8
	ep = ph
	iV = pi
	ef = pj
	iW = pk
	hA = 1
	iX = 263
	goto ak
dT:
	ao = W5
	ap = W6
	aq = W7
	ar = zI
	as = W8 - zI
	at = 293
	goto g
dU:
	W4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = W0
	ap = W1
	aq = W2
	ar = W4
	as = W3 - W4
	at = 331
	goto g
dV:
	WZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = WV
	ap = WW
	aq = WX
	ar = WZ
	as = WY - WZ
	at = 330
	goto g
dW:
	WU = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = WQ
	ap = WR
	aq = WS
	ar = WU
	as = WT - WU
	at = 277
	goto g
dX:
	WP = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = WL
	ap = WM
	aq = WN
	ar = WP
	as = WO - WP
	at = 338
	goto g
dY:
	WK = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = WG
	ap = WH
	aq = WI
	ar = WK
	as = WJ - WK
	at = 287
	goto g
dZ:
	WF = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = WB
	ap = WC
	aq = WD
	ar = WF
	as = WE - WF
	at = 311
	goto g
d0:
	WA = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Ww
	ap = Wx
	aq = Wy
	ar = WA
	as = Wz - WA
	at = 292
	goto g
bB:
	*(*int32)(unsafe.Add(a, _consts[6])) = zH - zG
	al = zE
	an = zF
	aj = 377
	goto f
d1:
	lr = *(*int32)(unsafe.Add(a, _consts[2]))
	ls = Wh - lr
	*(*int32)(unsafe.Add(a, _consts[6])) = ls
	o7 = lr + 2
	o8 = ls + -2
	Wi = 0
	if o7&3 == Wi {
		goto d2
	}
	if o8 == 0 {
		goto d2
	}
	ao1 = int32(*(*uint8)(unsafe.Add(a, uint32(o7))))
	if ao1 != 95 {
		goto ji
	}
	lt = o7
	lu = o8
aO:
	uC = lt
	Wt = lu
jj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao7 = int32(*(*uint8)(unsafe.Add(a, uint32(uC))))
	if ao7 != 95 {
		goto jk
	}
	uD = uC
jl:
	pf = o8
	pg = o7
jm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if pf == 0 {
		goto jh
	}
	Wv = int32(*(*uint8)(unsafe.Add(a, uint32(pg))))
	if Wv == 95 {
		goto jn
	}
	if Wv != 48 {
		goto jc
	}
jn:
	pf = pf + -1
	pg = pg + 1
	goto jm
a5:
	aoJ = *(*int32)(unsafe.Add(a, _consts[2]))
	zu = lp - aoJ
	*(*int32)(unsafe.Add(a, _consts[6])) = zu
	if uint32(zu) < 3 {
		zv = lp
		goto d3
	}
	o1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if o1 == 0 {
		zv = lp
		goto d3
	}
	aoK = int32(*(*uint8)(unsafe.Add(a, uint32(o1)+4)))
	if aoK&64 != 0 {
		goto d4
	}
	aoL = *(*int32)(unsafe.Add(a, uint32(o1)))
	Wb = aoL + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = Wb
	if Wb != 0 {
		goto d4
	}
	m.StepsLeft = c - 1
	Fn5416(m, o1)
	a = m.M
	c = m.StepsLeft
	aoM = m.ExcPending
	if aoM != 0 {
		goto c
	}
d4:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	aoN = *(*int32)(unsafe.Add(a, _consts[1]))
	zv = aoN
d3:
	Wc = *(*int32)(unsafe.Add(a, _consts[4]))
	iT = zv
d5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(Wc) <= uint32(iT) {
		zw = iT
		zx = iT
		goto jo
	}
	o2 = iT + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = o2
	aoO = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	if aoO != 42 {
		iT = o2
		goto d5
	}
	aoP = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	if aoP != 47 {
		iT = o2
		goto d5
	}
	zw = iT + 1
	zx = o2
jo:
	if uint32(Wc) <= uint32(zw) {
		goto jp
	}
	Wd = zw + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Wd
	zy = Wd
jq:
	zz = *(*int32)(unsafe.Add(a, _consts[2]))
	lq = zy - zz
	*(*int32)(unsafe.Add(a, _consts[6])) = lq
	aoW = *(*int32)(unsafe.Add(a, _consts[0]))
	o3 = zz
	uz = aoW
jr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(zy) <= uint32(o3) {
		goto js
	}
	aoX = int32(*(*uint8)(unsafe.Add(a, uint32(o3))))
	switch aoX + -10 {
	case 0:
		goto d6
	default:
		zA = uz
	case 3:
		goto jt
	}
d7:
	o3 = o3 + 1
	uz = zA
	goto jr
S:
	ga = iQ - dy
	*(*int32)(unsafe.Add(a, _consts[6])) = ga
	*(*int32)(unsafe.Add(a, uint32(fJ)+40)) = ga
	VU = 0
	if dy&3 == VU {
		goto d8
	}
	if ga == 0 {
		goto d8
	}
	aow = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if aow != 95 {
		goto ju
	}
	ll = dy
	lm = ga
aP:
	ux = ll
	V6 = lm
jv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aoC = int32(*(*uint8)(unsafe.Add(a, uint32(ux))))
	if aoC != 95 {
		goto jw
	}
	V8 = ux
jx:
	if V8 == 0 {
		goto jy
	}
	m.StepsLeft = c - 1
	uy = Fn5426(m, dy, ga)
	a = m.M
	c = m.StepsLeft
	aoD = m.ExcPending
	if aoD != 0 {
		goto c
	}
	V9 = fJ + 40
	zs = uy
	oN = uy
jz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(zs))))
	if zt == 95 {
		goto jA
	}
	if zt == 0 {
		goto jB
	}
	*(*uint8)(unsafe.Add(a, uint32(oN))) = uint8(zt)
	Wa = oN + 1
jC:
	zs = zs + 1
	oN = Wa
	goto jz
jD:
	aov = *(*int32)(unsafe.Add(a, _consts[2]))
	fI = gI
	iO = c6
	fJ = cq
	iP = cr
	dy = aov
	iQ = cs
	goto S
ap:
	VT = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = VT
	aou = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aou + VT
	al = lj
	an = lk
	aj = 409
	goto f
d9:
	VS = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = VO
	ap = VP
	aq = VQ
	ar = VS
	as = VR - VS
	at = 354
	goto g
ea:
	if 72 < uint32(bB) {
		goto jE
	}
	if 60 < uint32(bB) {
		goto jF
	}
	if 54 < uint32(bB) {
		goto jG
	}
	if 51 < uint32(bB) {
		goto jH
	}
	switch bB + -49 {
	case 0:
		goto jI
	default:
		pw = a8
		px = a9
		py = ba
		pz = bc
		goto aK
	case 2:
		goto jJ
	}
jK:
	if 36 < uint32(v) {
		goto jL
	}
	if 30 < uint32(v) {
		goto jM
	}
	if 27 < uint32(v) {
		goto jN
	}
	switch v + -25 {
	case 0:
		XJ = r
		XK = p
		XL = q
		XM = cp
		goto dM
	default:
		lj = p
		lk = q
		goto ap
	case 2:
		XT = r
		XU = p
		XV = q
		XW = cp
		goto dK
	}
eb:
	if 12 < uint32(dx) {
		goto jO
	}
	if 6 < uint32(dx) {
		goto jP
	}
	if 3 < uint32(dx) {
		goto jQ
	}
	if 1 < uint32(dx) {
		goto i5
	}
	if dx == 0 {
		goto jR
	}
	es = cq
	et = cr
	eu = cs
	goto C
e:
	cp = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cp
	if 48 < uint32(v) {
		zo = V
		a8 = r
		a9 = p
		ba = q
		bB = v
		bc = cp
		goto ea
	}
	if 24 < uint32(v) {
		goto jK
	}
	gI = V
	c6 = r
	cq = p
	cr = q
	VC = W
	dx = v
	VD = X
	VE = Y
	VF = Z
	cs = cp
	VG = aa
	VH = ab
	VI = ac
	VJ = ad
	VK = ae
	VL = af
	VM = ag
	VN = ah
	goto eb
jS:
	j6 = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = j6
	*(*int32)(unsafe.Add(a, _consts[1])) = j6
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 34 < uint32(f6) {
		goto jT
	}
	if 12 < uint32(f6) {
		goto jU
	}
	if uint32((f6+-9)&255) < 2 {
		goto aQ
	}
	qg = d
	qh = f
	qi = b
	qj = j6
	goto aD
T:
	c1 = S
	cS = g
	cT = d
	cU = f
	cV = 268
	goto u
ec:
	y1 = UW + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = y1
	*(*int32)(unsafe.Add(a, _consts[6])) = y1 - b
	anA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y2 = base.B2i32(anA != 39)
	iN = y1
bC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bX) <= uint32(iN) {
		goto jV
	}
	anB = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	ow = iN + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ow
	if anB != 39 {
		goto jW
	}
	UX = ow - b
	*(*int32)(unsafe.Add(a, _consts[6])) = UX
	j5 = UX - y2 + -2
	if uint32(j5) < 2 {
		goto jX
	}
	m.StepsLeft = c - 1
	la = Fn5415(m, j5&-8+24)
	a = m.M
	c = m.StepsLeft
	anC = m.ExcPending
	if anC != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(la)+12)) = j5
	UY = 0
	*(*int32)(unsafe.Add(a, uint32(la)+8)) = UY
	*(*int64)(unsafe.Add(a, uint32(la))) = 94489280513
	ui = la + 16
	if j5 == UY {
		goto jY
	}
	base.MemoryCopy(m, ui, b+y2+1, j5)
jY:
	anD = 0
	*(*uint8)(unsafe.Add(a, uint32(ui+j5))) = uint8(anD)
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(S))) = la
	UZ = *(*int32)(unsafe.Add(a, uint32(la)+12))
	anE = *(*int32)(unsafe.Add(a, _consts[0]))
	U2 = UZ
	lb = ui
	ox = anE
jZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U3 = int32(*(*uint8)(unsafe.Add(a, uint32(lb))))
	switch U3 + -10 {
	case 0:
		goto ed
	case 1, 2:
		uj = ox
		goto a6
	case 3:
		goto j0
	default:
	}
	if U3 != 92 {
		uj = ox
		goto a6
	}
	lc = lb
	gD = lb
j1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ui+UZ) <= uint32(lc) {
		goto j2
	}
	U4 = int32(*(*uint8)(unsafe.Add(a, uint32(lc))))
	if U4 != 92 {
		goto j3
	}
	y3 = lc + 1
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(lc)+1)))
	if y4 == 92 {
		goto j4
	}
	if y4 != 39 {
		goto j5
	}
j4:
	*(*uint8)(unsafe.Add(a, uint32(gD))) = uint8(y4)
	y5 = gD + 1
	oy = y3
ee:
	anM = int32(*(*uint8)(unsafe.Add(a, uint32(oy))))
	switch anM + -10 {
	case 0:
		goto ef
	default:
	case 3:
		goto j6
	}
eg:
	lc = oy + 1
	gD = y5
	goto j1
j7:
	UW = b
	goto ec
d:
	UV = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[1])) = UV
	gI = S
	c6 = g
	cq = d
	cr = f
	VC = dn
	dx = w
	VD = do
	VE = x
	VF = y
	cs = UV
	VG = z
	VH = dp
	VI = dq
	VJ = dr
	VK = ds
	VL = dz
	VM = A
	VN = B
	goto eb
j8:
	em = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = em
	*(*int32)(unsafe.Add(a, _consts[1])) = em
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 83 < uint32(cR) {
		goto j9
	}
	if 68 < uint32(cR) {
		goto ka
	}
	if 32 < uint32(cR) {
		goto kb
	}
	if cR == 9 {
		goto H
	}
	if cR == 32 {
		goto H
	}
	es = d
	et = f
	eu = em
	goto C
kc:
	Tu = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = Tu
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tu
	amv = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c - 1
	amw = Fn508(m, amv)
	a = m.M
	c = m.StepsLeft
	amx = m.ExcPending
	if amx != 0 {
		goto c
	}
	if g == 0 {
		goto kd
	}
	if amw != 0 {
		eX = d
		eY = f
		goto E
	}
kd:
	amy = *(*int32)(unsafe.Add(a, _consts[2]))
	amz = int32(*(*int8)(unsafe.Add(a, uint32(amy))))
	al = d
	an = f
	aj = amz
	goto f
ke:
	Tq = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Tq
	Tr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Tr == 42 {
		goto kf
	}
	if Tr != 61 {
		cj = d
		ck = f
		b1 = b
		cl = Tq
		goto r
	}
	Ts = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Ts
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ts
	al = d
	an = f
	aj = 358
	goto f
kg:
	Tm = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Tm
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Tn == 43 {
		goto kh
	}
	if Tn != 61 {
		cj = d
		ck = f
		b1 = b
		cl = Tm
		goto r
	}
	To = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = To
	*(*int32)(unsafe.Add(a, _consts[1])) = b + To
	al = d
	an = f
	aj = 356
	goto f
ki:
	Tl = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Tl
	cj = d
	ck = f
	b1 = b
	cl = Tl
	goto r
kj:
	yL = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yL
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 60 < uint32(tR) {
		goto kk
	}
	if tR != 45 {
		cj = d
		ck = f
		b1 = b
		cl = yL
		goto r
	}
	Ti = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Ti
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ti
	al = d
	an = f
	aj = 380
	goto f
eh:
	Td = yH + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Td
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(yH)+1)))
	if 44 < uint32(tQ) {
		goto kl
	}
	if tQ != 43 {
		w = tL
		x = tM
		y = U
		z = tN
		A = tO
		B = tP
		goto d
	}
km:
	Te = 0
kn:
	yI = Te
	or = Td
	Tf = tL
	Tg = tN
ei:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch yI {
	case 0:
		goto ko
	default:
	}
	hx = or + 1
kp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = hx
	*(*int32)(unsafe.Add(a, _consts[1])) = hx
	if uint32(a6) <= uint32(hx+1) {
		h = d
		i = cm
		goto b
	}
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	if uint32(yK) < 48 {
		fI = S
		iO = g
		fJ = d
		iP = f
		dy = b
		iQ = hx
		goto S
	}
	Th = hx + 1
	if uint32(yK) < 58 {
		hx = Th
		goto kp
	}
	if yK == 95 {
		goto kq
	}
	fI = S
	iO = g
	fJ = d
	iP = f
	dy = b
	iQ = hx + 0
	goto S
ej:
	yF = S7
	tI = S8
	f5 = S9
	j1 = Ta
ek:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch yF {
	case 0:
		goto kr
	default:
	}
	yG = j1 & 255
	if 69 < uint32(yG) {
		goto ks
	}
	if uint32(yG) < 48 {
		fI = S
		iO = g
		fJ = d
		iP = f
		dy = b
		iQ = f5
		goto S
	}
	Tb = j1 & 255
	if 58 <= uint32(Tb) {
		goto kt
	}
	Tc = f5
ku:
	yF = 0
	tI = Tc
	goto ek
kv:
	k4 = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = k4
	*(*int32)(unsafe.Add(a, _consts[1])) = k4
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 47 < uint32(tH) {
		goto kw
	}
	if tH != 46 {
		cj = d
		ck = f
		b1 = b
		cl = k4
		goto r
	}
	S4 = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S4
	amp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if amp != 46 {
		w = S4
		x = k4
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	S5 = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = S5
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S5
	al = d
	an = f
	aj = 404
	goto f
kx:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 46 < uint32(tE) {
		goto ky
	}
	if tE == 42 {
		goto kz
	}
	cj = d
	ck = f
	b1 = b
	cl = b + 1
	goto r
el:
	yz = SV
	yA = b
	iL = SW
	jZ = SX
em:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch yz {
	case 0:
		goto kA
	default:
	}
	SY = jZ & 255
	aml = int32(*(*uint8)(unsafe.Add(a, uint32(SY)+uint32(_consts[5]))))
	if aml&64 == 0 {
		goto kB
	}
	S1 = iL
kC:
	yz = 0
	yA = S1
	goto em
kD:
	k0 = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = k0
	*(*int32)(unsafe.Add(a, _consts[1])) = k0
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 88 < uint32(eM) {
		goto kE
	}
	if 78 < uint32(eM) {
		goto kF
	}
	if eM == 66 {
		goto en
	}
bD:
	SV = 1
	SW = k0
	SX = eM
	goto el
kG:
	SN = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = SN
	ame = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ame != 58 {
		cj = d
		ck = f
		b1 = b
		cl = SN
		goto r
	}
	SO = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = SO
	*(*int32)(unsafe.Add(a, _consts[1])) = b + SO
	al = d
	an = f
	aj = 402
	goto f
eo:
	jW = tu + 1
	tv = tu + 3
	xW = tu + 2
kH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jW
	if uint32(a6) <= uint32(jW+2) {
		h = d
		i = cm
		goto b
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(jW))))
	if 39 < uint32(f3) {
		goto kI
	}
	if 32 < uint32(f3) {
		goto kJ
	}
	if f3 == 32 {
		goto kK
	}
	if f3 != 9 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
kK:
	xX = 1
	jW = jW + xX
	tv = tv + xX
	xW = xW + xX
	goto kH
kL:
	R1 = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = R1
	*(*int32)(unsafe.Add(a, _consts[1])) = b + R1
	al = d
	an = f
	aj = 376
	goto f
kM:
	R0 = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = R0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + R0
	al = d
	an = f
	aj = 365
	goto f
ep:
	*(*int32)(unsafe.Add(a, _consts[6])) = RZ - b
	al = d
	an = f
	aj = 371
	goto f
kN:
	xU = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xU
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(tt) < 60 {
		cj = d
		ck = f
		b1 = b
		cl = xU
		goto r
	}
	if tt == 60 {
		goto kO
	}
	if uint32(tt) < 62 {
		goto kP
	}
	if tt == 62 {
		goto kQ
	}
	cj = d
	ck = f
	b1 = b
	cl = b + 1
	goto r
kR:
	xS = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xS
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(xT) < 61 {
		cj = d
		ck = f
		b1 = b
		cl = xS
		goto r
	}
	if xT == 61 {
		goto kS
	}
	if 63 <= uint32(xT) {
		cj = d
		ck = f
		b1 = b
		cl = xS
		goto r
	}
	RW = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = RW
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RW
	al = d
	an = f
	aj = 391
	goto f
kT:
	xQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xQ
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(xR) < 61 {
		cj = d
		ck = f
		b1 = b
		cl = xQ
		goto r
	}
	if xR == 61 {
		goto kU
	}
	if 63 <= uint32(xR) {
		cj = d
		ck = f
		b1 = b
		cl = xQ
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	ak6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ak6 == 61 {
		goto kV
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	al = d
	an = f
	aj = 378
	goto f
kW:
	RJ = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = RJ
	*(*int32)(unsafe.Add(a, _consts[1])) = RJ
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 61 < uint32(tr) {
		goto kX
	}
	if tr != 45 {
		goto it
	}
	RK = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RK
	akY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akY != 62 {
		w = RK
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	RL = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = RL
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RL
	m.StepsLeft = c - 1
	Fn505(m, 1)
	a = m.M
	c = m.StepsLeft
	akZ = m.ExcPending
	if akZ != 0 {
		goto c
	}
	al = d
	an = f
	aj = 390
	goto f
i:
	akX = *(*int32)(unsafe.Add(a, _consts[4]))
	RG = akX + 32
	tp = ax
	tq = ay
kY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	RH = tq + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RH
	if uint32(RG) <= uint32(tq+2) {
		h = d
		i = cm
		goto b
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(RH))))
	if 95 < uint32(ol) {
		goto kZ
	}
	if uint32(ol) < 65 {
		V = S
		r = g
		p = d
		q = f
		W = dn
		v = tp
		X = do
		Y = T
		Z = aw
		aa = n
		ab = dp
		ac = dq
		ad = dr
		ae = ds
		af = dz
		ag = s
		ah = o
		goto e
	}
	if uint32(ol) < 91 {
		goto bE
	}
	if ol != 95 {
		V = S
		r = g
		p = d
		q = f
		W = dn
		v = tp
		X = do
		Y = T
		Z = aw
		aa = n
		ab = dp
		ac = dq
		ad = dr
		ae = ds
		af = dz
		ag = s
		ah = o
		goto e
	}
bE:
	f2 = tq + 2
k0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = f2
	*(*int32)(unsafe.Add(a, _consts[1])) = f2
	if uint32(RG) <= uint32(f2+1) {
		h = d
		i = cm
		goto b
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	if 92 < uint32(iK) {
		goto k1
	}
	if 64 < uint32(iK) {
		goto k2
	}
	if uint32((iK+-48)&255) < 10 {
		goto a7
	}
	pn = S
	po = g
	pp = d
	pq = f
	pr = f2
	goto aM
eq:
	xM = RB
	xN = RC
	xO = RD
er:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch xN {
	case 0:
		goto k3
	default:
	}
	RE = xO & 255
	akV = int32(*(*int8)(unsafe.Add(a, uint32(RE)+uint32(_consts[5]))))
	if -1 < akV {
		goto k4
	}
	akW = *(*int32)(unsafe.Add(a, _consts[1]))
	xM = akW
	xN = 0
	goto er
y:
	RB = dk
	RC = 0
	RD = dl
	goto eq
h:
	dk = av
	dl = au
	goto y
a:
	RB = b
	RC = 1
	RD = e
	goto eq
k5:
	Rf = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Rf
	*(*int32)(unsafe.Add(a, _consts[1])) = Rf
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 83 < uint32(dj) {
		goto k6
	}
	if 77 < uint32(dj) {
		goto k7
	}
	if dj != 66 {
		e = dj
		goto a
	}
k8:
	Rp = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Rp
	*(*int32)(unsafe.Add(a, _consts[1])) = Rp
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Rq&223 != 83 {
		e = Rq
		goto a
	}
	Rr = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Rr
	*(*int32)(unsafe.Add(a, _consts[1])) = Rr
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Rs&223 != 84 {
		e = Rs
		goto a
	}
	Rt = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Rt
	*(*int32)(unsafe.Add(a, _consts[1])) = Rt
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ru&223 != 82 {
		e = Ru
		goto a
	}
	Rv = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Rv
	*(*int32)(unsafe.Add(a, _consts[1])) = Rv
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Rw&223 != 65 {
		e = Rw
		goto a
	}
	Rx = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Rx
	*(*int32)(unsafe.Add(a, _consts[1])) = Rx
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Ry&223 != 67 {
		e = Ry
		goto a
	}
	Rz = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Rz
	*(*int32)(unsafe.Add(a, _consts[1])) = Rz
	to = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if to&223 != 84 {
		e = to
		goto a
	}
	ok = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = ok
	*(*int32)(unsafe.Add(a, _consts[1])) = ok
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	akS = int32(*(*int8)(unsafe.Add(a, uint32(RA)+uint32(_consts[5]))))
	if akS < 0 {
		au = to
		av = ok
		goto h
	}
	if RA != 92 {
		abE = g
		abF = d
		abG = f
		abH = ok
		goto c0
	}
	ax = 68
	aw = to
	ay = ok
	goto i
k9:
	Q6 = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Q6
	*(*int32)(unsafe.Add(a, _consts[1])) = Q6
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 59 < uint32(ed) {
		goto la
	}
	if 34 < uint32(ed) {
		goto lb
	}
	if ed != 34 {
		e = ed
		goto a
	}
	aet = b + 1
	goto cz
lc:
	Qs = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Qs
	*(*int32)(unsafe.Add(a, _consts[1])) = Qs
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 79 < uint32(f1) {
		goto ld
	}
	if 75 < uint32(f1) {
		goto le
	}
	if f1 == 65 {
		goto es
	}
	e = f1
	goto a
lf:
	P7 = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = P7
	*(*int32)(unsafe.Add(a, _consts[1])) = P7
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 79 < uint32(ec) {
		goto lg
	}
	if 72 < uint32(ec) {
		goto lh
	}
	if ec == 69 {
		goto et
	}
	e = ec
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = aO
	zo = aP
	a8 = aQ
	a9 = aR
	ba = aS
	bB = aT
	bc = aO
	goto ea
li:
	Na = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Na
	*(*int32)(unsafe.Add(a, _consts[1])) = Na
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch hb + -76 {
	case 0:
		goto eu
	case 1:
		goto ev
	case 2:
		goto ew
	default:
	}
	switch hb + -108 {
	case 0:
		goto eu
	case 1:
		goto ev
	case 2:
		goto ew
	default:
	}
	switch hb + -86 {
	case 0:
		goto ex
	case 1:
		e = hb
		goto a
	case 2:
		goto ey
	default:
	}
	switch hb + -118 {
	case 0:
		goto ex
	case 1:
		e = hb
		goto a
	case 2:
		goto ey
	default:
	}
	if hb == 67 {
		goto lj
	}
	if hb != 99 {
		e = hb
		goto a
	}
lj:
	Nb = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Nb
	*(*int32)(unsafe.Add(a, _consts[1])) = Nb
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nc&223 != 72 {
		e = Nc
		goto a
	}
	Nd = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Nd
	*(*int32)(unsafe.Add(a, _consts[1])) = Nd
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if sy&223 != 79 {
		e = sy
		goto a
	}
	nE = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = nE
	*(*int32)(unsafe.Add(a, _consts[1])) = nE
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aj9 = int32(*(*int8)(unsafe.Add(a, uint32(Ne)+uint32(_consts[5]))))
	if aj9 < 0 {
		au = sy
		av = nE
		goto h
	}
	if Ne != 92 {
		XY = g
		XZ = d
		X0 = f
		X1 = nE
		goto dJ
	}
	ax = 28
	aw = sy
	ay = nE
	goto i
lk:
	MI = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = MI
	*(*int32)(unsafe.Add(a, _consts[1])) = MI
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 85 < uint32(dC) {
		goto ll
	}
	if 77 < uint32(dC) {
		goto lm
	}
	if dC != 73 {
		e = dC
		goto a
	}
ln:
	M3 = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = M3
	*(*int32)(unsafe.Add(a, _consts[1])) = M3
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if M4&223 != 78 {
		e = M4
		goto a
	}
	M5 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = M5
	*(*int32)(unsafe.Add(a, _consts[1])) = M5
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if M6&223 != 65 {
		e = M6
		goto a
	}
	M7 = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = M7
	*(*int32)(unsafe.Add(a, _consts[1])) = M7
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if io&223 != 76 {
		e = io
		goto a
	}
	eH = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = eH
	*(*int32)(unsafe.Add(a, _consts[1])) = eH
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if 92 < uint32(fa) {
		goto lo
	}
	if 75 < uint32(fa) {
		goto lp
	}
	if uint32(fa) < 48 {
		lE = g
		lF = d
		lG = f
		lH = eH
		goto am
	}
	if 249 <= uint32((fa+-65)&255) {
		lE = g
		lF = d
		lG = f
		lH = eH
		goto am
	}
	dk = eH
	dl = io
	goto y
lq:
	Mv = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Mv
	*(*int32)(unsafe.Add(a, _consts[1])) = Mv
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 79 < uint32(im) {
		goto lr
	}
	switch im + -76 {
	case 0:
		goto ez
	default:
		e = im
		goto a
	case 3:
		goto eA
	}
ls:
	Lc = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Lc
	*(*int32)(unsafe.Add(a, _consts[1])) = Lc
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 83 < uint32(dB) {
		goto lt
	}
	if 76 < uint32(dB) {
		goto lu
	}
	if dB != 70 {
		e = dB
		goto a
	}
lv:
	nx = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = nx
	*(*int32)(unsafe.Add(a, _consts[1])) = nx
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aj2 = int32(*(*int8)(unsafe.Add(a, uint32(Mu)+uint32(_consts[5]))))
	if aj2 < 0 {
		au = dB
		av = nx
		goto h
	}
	if Mu != 92 {
		WG = g
		WH = d
		WI = f
		WJ = nx
		goto dY
	}
	ax = 11
	aw = dB
	ay = nx
	goto i
lw:
	KR = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = KR
	*(*int32)(unsafe.Add(a, _consts[1])) = KR
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 69 < uint32(ii) {
		goto lx
	}
	switch ii + -65 {
	case 0:
		goto eB
	default:
		e = ii
		goto a
	case 4:
		goto eC
	}
ly:
	Km = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Km
	*(*int32)(unsafe.Add(a, _consts[1])) = Km
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 85 < uint32(ih) {
		goto lz
	}
	switch ih + -82 {
	case 0:
		goto eD
	default:
		e = ih
		goto a
	case 3:
		goto eE
	}
lA:
	J5 = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = J5
	*(*int32)(unsafe.Add(a, _consts[1])) = J5
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 87 < uint32(ig) {
		goto lB
	}
	switch ig + -84 {
	case 0:
		goto eF
	default:
		e = ig
		goto a
	case 3:
		goto eG
	}
lC:
	JS = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = JS
	*(*int32)(unsafe.Add(a, _consts[1])) = JS
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 82 < uint32(g5) {
		goto lD
	}
	if g5 == 72 {
		goto eH
	}
	if g5 == 82 {
		goto eI
	}
	e = g5
	goto a
lE:
	JJ = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = JJ
	*(*int32)(unsafe.Add(a, _consts[1])) = JJ
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 83 < uint32(g4) {
		goto lF
	}
	if g4 == 78 {
		goto eJ
	}
	if g4 == 83 {
		goto eK
	}
	e = g4
	goto a
lG:
	JI = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = JI
	es = d
	et = f
	eu = JI
	goto C
lH:
	JE = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = JE
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 95 < uint32(nd) {
		goto lI
	}
	if uint32(nd) < 65 {
		goto bF
	}
	if uint32(nd) < 91 {
		goto bG
	}
	if nd != 95 {
		goto bF
	}
bG:
	fV = JE
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fW = fV + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = fW
	*(*int32)(unsafe.Add(a, _consts[1])) = fW
	jw = fV + 2
	if uint32(a6) <= uint32(jw) {
		h = d
		i = cm
		goto b
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if 92 < uint32(ie) {
		goto lJ
	}
	if 64 < uint32(ie) {
		goto lK
	}
	if uint32((ie+-48)&255) < 10 {
		fV = fW
		goto U
	}
	ph = S
	pi = g
	pj = d
	pk = f
	pl = fW
	goto aN
lL:
	JC = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = JC
	ajw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ajw != 61 {
		cj = d
		ck = f
		b1 = b
		cl = JC
		goto r
	}
	JD = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = JD
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JD
	al = d
	an = f
	aj = 364
	goto f
lM:
	*(*int32)(unsafe.Add(a, _consts[3])) = 2
	JB = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = JB
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JB
	al = d
	an = f
	aj = 96
	goto f
lN:
	Jz = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = Jz
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jz
	m.StepsLeft = c - 1
	Fn505(m, 0)
	a = m.M
	c = m.StepsLeft
	aju = m.ExcPending
	if aju != 0 {
		goto c
	}
	JA = 123
	m.StepsLeft = c - 1
	Fn506(m, JA)
	a = m.M
	c = m.StepsLeft
	ajv = m.ExcPending
	if ajv != 0 {
		goto c
	}
	al = d
	an = f
	aj = JA
	goto f
lO:
	w7 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = w7
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 62 < uint32(r7) {
		goto lP
	}
	if uint32(r7) < 61 {
		cj = d
		ck = f
		b1 = b
		cl = w7
		goto r
	}
	Jw = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Jw
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jw
	if r7 == 62 {
		goto lQ
	}
	Jx = 363
lR:
	al = d
	an = f
	aj = Jx
	goto f
lS:
	Jq = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = Jq
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jq
	nc = *(*int32)(unsafe.Add(a, _consts[11]))
	if nc == 0 {
		goto lT
	}
	ajm = int32(*(*uint8)(unsafe.Add(a, uint32(nc)+4)))
	if ajm&64 != 0 {
		goto eL
	}
	ajn = *(*int32)(unsafe.Add(a, uint32(nc)))
	Jr = ajn + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = Jr
	if Jr != 0 {
		goto eL
	}
	m.StepsLeft = c - 1
	Fn5416(m, nc)
	a = m.M
	c = m.StepsLeft
	ajo = m.ExcPending
	if ajo != 0 {
		goto c
	}
eL:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
lT:
	ajp = *(*int32)(unsafe.Add(a, _consts[13]))
	if ajp != 0 {
		Js = 11164580
		m.StepsLeft = c - 1
		ajq = Fn93(m, Js)
		a = m.M
		c = m.StepsLeft
		ajr = *(*int32)(unsafe.Add(a, uint32(ajq)))
		*(*int32)(unsafe.Add(a, _consts[3])) = ajr
		m.StepsLeft = c - 1
		Fn94(m, Js)
		a = m.M
		c = m.StepsLeft
	}
	Jt = 125
	m.StepsLeft = c - 1
	ajs = Fn508(m, Jt)
	a = m.M
	c = m.StepsLeft
	ajt = m.ExcPending
	if ajt != 0 {
		goto c
	}
	if ajs != 0 {
		goto lU
	}
	Ju = Jt
lV:
	if g != 0 {
		goto lW
	}
	Jv = 125
lX:
	al = d
	an = f
	aj = Jv
	goto f
lY:
	Jp = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Jp
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jp
	m.StepsLeft = c - 1
	Fn506(m, 91)
	a = m.M
	c = m.StepsLeft
	ajl = m.ExcPending
	if ajl != 0 {
		goto c
	}
	al = d
	an = f
	aj = 355
	goto f
V:
	ep = S
	iV = g
	ef = d
	iW = f
	hA = id
	iX = 266
	goto ak
eM:
	id = 1
	goto V
lZ:
	Jj = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Jj
	*(*int32)(unsafe.Add(a, _consts[1])) = Jj
	Jk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Jk&223 != 73 {
		e = Jk
		goto a
	}
	Jl = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Jl
	*(*int32)(unsafe.Add(a, _consts[1])) = Jl
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Jm&223 != 83 {
		e = Jm
		goto a
	}
	Jn = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Jn
	*(*int32)(unsafe.Add(a, _consts[1])) = Jn
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if r6&223 != 84 {
		e = r6
		goto a
	}
	nb = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = nb
	*(*int32)(unsafe.Add(a, _consts[1])) = nb
	Jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ajk = int32(*(*int8)(unsafe.Add(a, uint32(Jo)+uint32(_consts[5]))))
	if ajk < 0 {
		au = r6
		av = nb
		goto h
	}
	if Jo != 92 {
		Yo = g
		Yp = d
		Yq = f
		Yr = nb
		goto dE
	}
	ax = 33
	aw = r6
	ay = nb
	goto i
l0:
	Jb = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Jb
	*(*int32)(unsafe.Add(a, _consts[1])) = Jb
	Jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Jc&223 != 65 {
		e = Jc
		goto a
	}
	Jd = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Jd
	*(*int32)(unsafe.Add(a, _consts[1])) = Jd
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Je&223 != 84 {
		e = Je
		goto a
	}
	Jf = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Jf
	*(*int32)(unsafe.Add(a, _consts[1])) = Jf
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Jg&223 != 67 {
		e = Jg
		goto a
	}
	Jh = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Jh
	*(*int32)(unsafe.Add(a, _consts[1])) = Jh
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r5&223 != 72 {
		e = r5
		goto a
	}
	na = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = na
	*(*int32)(unsafe.Add(a, _consts[1])) = na
	Ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajj = int32(*(*int8)(unsafe.Add(a, uint32(Ji)+uint32(_consts[5]))))
	if ajj < 0 {
		au = r5
		av = na
		goto h
	}
	if Ji != 92 {
		Z0 = g
		Z1 = d
		Z2 = f
		Z3 = na
		goto dk
	}
	ax = 44
	aw = r5
	ay = na
	goto i
l1:
	I9 = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = I9
	*(*int32)(unsafe.Add(a, _consts[1])) = I9
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if r4&223 != 82 {
		e = r4
		goto a
	}
	m9 = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = m9
	*(*int32)(unsafe.Add(a, _consts[1])) = m9
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aji = int32(*(*int8)(unsafe.Add(a, uint32(Ja)+uint32(_consts[5]))))
	if aji < 0 {
		au = r4
		av = m9
		goto h
	}
	if Ja != 92 {
		WQ = g
		WR = d
		WS = f
		WT = m9
		goto dW
	}
	ax = 12
	aw = r4
	ay = m9
	goto i
l2:
	IB = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = IB
	*(*int32)(unsafe.Add(a, _consts[1])) = IB
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if IC&223 != 69 {
		e = IC
		goto a
	}
	ID = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = ID
	*(*int32)(unsafe.Add(a, _consts[1])) = ID
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 84 < uint32(fU) {
		goto l3
	}
	if 80 < uint32(fU) {
		goto l4
	}
	if fU == 65 {
		goto eN
	}
	e = fU
	goto a
l5:
	Ix = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Ix
	*(*int32)(unsafe.Add(a, _consts[1])) = Ix
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Iy&223 != 65 {
		e = Iy
		goto a
	}
	Iz = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Iz
	*(*int32)(unsafe.Add(a, _consts[1])) = Iz
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if r0&223 != 82 {
		e = r0
		goto a
	}
	ajd = 24
	m5 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = m5
	*(*int32)(unsafe.Add(a, _consts[1])) = m5
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aje = int32(*(*int8)(unsafe.Add(a, uint32(IA)+uint32(_consts[5]))))
	if aje < 0 {
		au = r0
		av = m5
		goto h
	}
	if IA == 92 {
		ax = ajd
		aw = r0
		ay = m5
		goto i
	}
	W0 = g
	W1 = d
	W2 = f
	W3 = m5
	goto dU
l6:
	Ip = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Ip
	*(*int32)(unsafe.Add(a, _consts[1])) = Ip
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Iq&223 != 72 {
		e = Iq
		goto a
	}
	Ir = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Ir
	*(*int32)(unsafe.Add(a, _consts[1])) = Ir
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Is&223 != 73 {
		e = Is
		goto a
	}
	It = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = It
	*(*int32)(unsafe.Add(a, _consts[1])) = It
	Iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Iu&223 != 76 {
		e = Iu
		goto a
	}
	Iv = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Iv
	*(*int32)(unsafe.Add(a, _consts[1])) = Iv
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rZ&223 != 69 {
		e = rZ
		goto a
	}
	m4 = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = m4
	*(*int32)(unsafe.Add(a, _consts[1])) = m4
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajc = int32(*(*int8)(unsafe.Add(a, uint32(Iw)+uint32(_consts[5]))))
	if ajc < 0 {
		au = rZ
		av = m4
		goto h
	}
	if Iw != 92 {
		W5 = g
		W6 = d
		W7 = f
		zI = b
		W8 = m4
		goto dT
	}
	ax = 49
	aw = rZ
	ay = m4
	goto i
l7:
	Il = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Il
	*(*int32)(unsafe.Add(a, _consts[1])) = Il
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Im&223 != 79 {
		e = Im
		goto a
	}
	In = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = In
	*(*int32)(unsafe.Add(a, _consts[1])) = In
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if rY&223 != 82 {
		e = rY
		goto a
	}
	m3 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = m3
	*(*int32)(unsafe.Add(a, _consts[1])) = m3
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ajb = int32(*(*int8)(unsafe.Add(a, uint32(Io)+uint32(_consts[5]))))
	if ajb < 0 {
		au = rY
		av = m3
		goto h
	}
	if Io != 92 {
		XJ = g
		XK = d
		XL = f
		XM = m3
		goto dM
	}
	ax = 25
	aw = rY
	ay = m3
	goto i
l8:
	Hr = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = Hr
	*(*int32)(unsafe.Add(a, _consts[1])) = Hr
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Hs&223 != 73 {
		e = Hs
		goto a
	}
	Ht = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Ht
	*(*int32)(unsafe.Add(a, _consts[1])) = Ht
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Hu&223 != 69 {
		e = Hu
		goto a
	}
	Hv = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Hv
	*(*int32)(unsafe.Add(a, _consts[1])) = Hv
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Hw&223 != 76 {
		e = Hw
		goto a
	}
	Hx = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Hx
	*(*int32)(unsafe.Add(a, _consts[1])) = Hx
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if mR&223 != 68 {
		e = mR
		goto a
	}
	gT = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = gT
	*(*int32)(unsafe.Add(a, _consts[1])) = gT
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ai1 = int32(*(*int8)(unsafe.Add(a, uint32(gt)+uint32(_consts[5]))))
	if ai1 < 0 {
		au = mR
		av = gT
		goto h
	}
	if 32 < uint32(gt) {
		goto l9
	}
	if 12 < uint32(gt) {
		goto ma
	}
	if 2 <= uint32((gt+-9)&255) {
		pw = g
		px = d
		py = f
		pz = gT
		goto aK
	}
	wX = 50
eO:
	wY = 0
	wZ = wX
eP:
	E = S
	t = g
	k = d
	u = f
	F = dn
	rt = wY
	aB = bX
	e4 = wZ
	G = do
	H = T
	I = mR
	je = gT
	J = n
	K = dp
	L = dq
	N = dr
	O = ds
	P = dz
	Q = s
	R = o
bH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch rt {
	case 0:
		goto mb
	case 1:
		goto mc
	default:
	}
	ru = je + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ru
	if uint32(aB+32) <= uint32(je+2) {
		c0 = k
		goto v
	}
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(ru))))
	if HB != 42 {
		goto md
	}
	bC = E
	bD = t
	bE = k
	bF = u
	bG = F
	bH = aB
	bI = e4
	bJ = G
	bK = H
	bL = I
	bM = ru
	bN = J
	bO = K
	bP = L
	bQ = N
	bR = O
	bS = P
	bT = Q
	bU = R
p:
	rF = bC
	rG = bD
	kC = bE
	rH = bF
	rI = bG
	Ih = 0
	Ii = bH
	rJ = bI
	rK = bJ
	rL = bK
	rM = bL
	Ij = bM
	rN = bN
	rO = bO
	rP = bP
	rQ = bQ
	rR = bR
	rS = bS
	rT = bT
	rU = bU
me:
	w6 = Ih
	rV = Ij
eQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch w6 {
	case 0:
		goto mf
	default:
	}
	ai6 = *(*int32)(unsafe.Add(a, _consts[4]))
	jp = rV + 1
mg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jp
	if uint32(ai6+32) <= uint32(jp+1) {
		c0 = kC
		goto v
	}
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	if 42 < uint32(rW) {
		goto mh
	}
	if rW == 42 {
		jp = jp + 1
		goto mg
	}
	if rW == 0 {
		V = rF
		r = rG
		p = kC
		q = rH
		W = rI
		v = rJ
		X = rK
		Y = rL
		Z = rM
		aa = rN
		ab = rO
		ac = rP
		ad = rQ
		ae = rR
		af = rS
		ag = rT
		ah = rU
		goto e
	}
mi:
	w6 = 0
	rV = jp
	goto eQ
mj:
	E3 = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = E3
	*(*int32)(unsafe.Add(a, _consts[1])) = E3
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if E4 != 95 {
		e = E4
		goto a
	}
	E5 = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = E5
	*(*int32)(unsafe.Add(a, _consts[1])) = E5
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch ri + -67 {
	case 0:
		goto eR
	case 1:
		goto eS
	case 2, 4, 6, 7, 8, 12, 14, 15, 16:
		e = ri
		goto a
	case 3:
		goto eT
	case 5:
		goto eU
	case 9:
		goto eV
	case 10:
		goto eW
	case 11:
		goto eX
	case 13:
		goto eY
	case 17:
		goto eZ
	default:
	}
	switch ri + -99 {
	case 0:
		goto eR
	case 1:
		goto eS
	default:
		e = ri
		goto a
	case 3:
		goto eT
	case 5:
		goto eU
	case 9:
		goto eV
	case 10:
		goto eW
	case 11:
		goto eX
	case 13:
		goto eY
	case 17:
		goto eZ
	}
im:
	wN = 0
	EK = b + 4
	if uint32(a6) <= uint32(EK) {
		h = d
		i = wN
		goto b
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aik = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[14]))))
	if aik&64 == 0 {
		goto mk
	}
	mB = b + 1
ml:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = mB
	EL = mB + 1
	if uint32(a6) <= uint32(EL) {
		h = d
		i = wN
		goto b
	}
	ail = int32(*(*uint8)(unsafe.Add(a, uint32(mB))))
	aim = int32(*(*uint8)(unsafe.Add(a, uint32(ail)+uint32(_consts[14]))))
	if aim&64 != 0 {
		mB = EL
		goto ml
	}
	AK = mB + 0
	goto ip
aq:
	*(*int32)(unsafe.Add(a, _consts[6])) = gR - b
	if uint32(gR) <= uint32(bX) {
		goto mm
	}
	m.StepsLeft = c - 1
	aie = Fn502(m)
	a = m.M
	c = m.StepsLeft
	aif = m.ExcPending
	if aif != 0 {
		goto c
	}
	if aie != 0 {
		goto mn
	}
	EB = 0
mo:
	if g != 0 {
		goto mp
	}
	EC = 0
mq:
	al = d
	an = f
	aj = EC
	goto f
bI:
	*(*int32)(unsafe.Add(a, _consts[6])) = jb + 2
	id = 1
	goto V
M:
	*(*int32)(unsafe.Add(a, _consts[1])) = gQ + 1
	goto bI
ar:
	m.StepsLeft = c - 1
	Fn505(m, jc)
	a = m.M
	c = m.StepsLeft
	aid = m.ExcPending
	if aid != 0 {
		goto c
	}
	id = jc
	goto V
mr:
	if uint32(a6) <= uint32(gM) {
		c0 = d
		goto v
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 95 < uint32(q7) {
		goto ms
	}
	if q7 != 36 {
		goto e0
	}
	mx = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mx
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 95 < uint32(hS) {
		goto mt
	}
	if uint32(hS) < 65 {
		gR = mx
		goto aq
	}
	if uint32(hS) < 91 {
		goto bJ
	}
	if hS != 95 {
		gR = mx
		goto aq
	}
bJ:
	El = 0
	jb = El
mu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Em = b + jb
	wJ = Em + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = wJ
	*(*int32)(unsafe.Add(a, _consts[1])) = wJ
	if uint32(a6) <= uint32(Em+6) {
		h = d
		i = El
		goto b
	}
	En = jb + 1
	my = int32(*(*uint8)(unsafe.Add(a, uint32(wJ))))
	ah2 = int32(*(*int8)(unsafe.Add(a, uint32(my)+uint32(_consts[15]))))
	if ah2 < 0 {
		jb = En
		goto mu
	}
	gQ = b + En
	if 62 < uint32(my) {
		goto mv
	}
	if my != 45 {
		goto bI
	}
	Eo = gQ + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Eo
	ah3 = int32(*(*uint8)(unsafe.Add(a, uint32(Eo))))
	if ah3 != 62 {
		goto M
	}
	Ep = gQ + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ep
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(Ep))))
	if 95 < uint32(mz) {
		goto mw
	}
	if uint32(mz) < 65 {
		goto M
	}
	if uint32(mz) < 91 {
		goto bK
	}
	if mz != 95 {
		goto M
	}
bK:
	Eu = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = jb + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gQ + Eu
	jc = Eu
	goto ar
mx:
	if uint32(a6) <= uint32(gM) {
		c0 = d
		goto v
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 35 < uint32(q6) {
		goto my
	}
	DP = 34
	if q6 != DP {
		goto e1
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	DQ = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = DQ
	*(*int32)(unsafe.Add(a, _consts[1])) = b + DQ
	al = d
	an = f
	aj = DP
	goto f
mz:
	if uint32(a6) <= uint32(gM) {
		c0 = d
		goto v
	}
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	qX = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qX
	if Da == 36 {
		goto mA
	}
	if Da == 123 {
		goto mB
	}
aR:
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	if uint32(qX) <= uint32(bX) {
		goto mC
	}
	m.StepsLeft = c - 1
	ahc = Fn502(m)
	a = m.M
	c = m.StepsLeft
	ahd = m.ExcPending
	if ahd != 0 {
		goto c
	}
	if ahc != 0 {
		goto mD
	}
	Dp = 0
mE:
	if g != 0 {
		goto mF
	}
	Dq = 0
mG:
	al = d
	an = f
	aj = Dq
	goto f
mH:
	C1 = 0
	if uint32(dK) <= uint32(vB) {
		h = d
		i = C1
		goto b
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 95 < uint32(mi) {
		goto mI
	}
	if uint32(mi) < 65 {
		goto L
	}
	if uint32(mi) < 91 {
		goto bL
	}
	if mi != 95 {
		goto L
	}
bL:
	C3 = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = C3
	*(*int32)(unsafe.Add(a, _consts[1])) = C3
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 95 < uint32(fQ) {
		goto mJ
	}
	if 64 < uint32(fQ) {
		goto mK
	}
	if 10 <= uint32((fQ+-48)&255) {
		goto L
	}
aS:
	mj = 1
	C4 = fQ
mL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qW = C4 & 255
	agT = int32(*(*int8)(unsafe.Add(a, uint32(qW)+uint32(_consts[15]))))
	if -1 < agT {
		goto mM
	}
	C5 = b + mj
	C6 = C5 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = C6
	if uint32(dK) <= uint32(C5+2) {
		h = d
		i = C1
		goto b
	}
	agU = int32(*(*uint8)(unsafe.Add(a, uint32(C6))))
	mj = mj + 1
	C4 = agU
	goto mL
mN:
	km = 0
	if uint32(dK) <= uint32(vB) {
		h = d
		i = km
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 48 < uint32(c7) {
		goto mO
	}
	if 32 < uint32(c7) {
		goto mP
	}
	if 12 < uint32(c7) {
		goto mQ
	}
	if 2 <= uint32((c7+-9)&255) {
		goto bM
	}
aT:
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	CW = 11164580
	m.StepsLeft = c - 1
	agP = Fn93(m, CW)
	a = m.M
	c = m.StepsLeft
	agQ = *(*int32)(unsafe.Add(a, uint32(agP)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agQ
	m.StepsLeft = c - 1
	Fn94(m, CW)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1
	goto T
mR:
	if uint32(dK) <= uint32(vB) {
		c0 = d
		goto v
	}
	agl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if agl != 35 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	agm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if agm != 33 {
		goto e2
	}
	Co = 0
	qH = Co
mS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Cp = b + qH
	Cq = Cp + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Cq
	if uint32(dK) <= uint32(Cp+3) {
		h = d
		i = Co
		goto b
	}
	Cr = qH + 1
	agn = int32(*(*uint8)(unsafe.Add(a, uint32(Cq))))
	if agn != 10 {
		qH = Cr
		goto mS
	}
	ago = 8
	*(*int32)(unsafe.Add(a, _consts[3])) = ago
	*(*int32)(unsafe.Add(a, _consts[6])) = qH + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Cr + 2
	agp = 24
	agq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = agq + 1
	goto aC
mT:
	i4 = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(i4+32) <= uint32(b+7) {
		c0 = d
		goto v
	}
	afD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	vQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = vQ
	if afD != 60 {
		qy = vQ
		goto mU
	}
	afE = int32(*(*uint8)(unsafe.Add(a, uint32(vQ))))
	if afE == 63 {
		goto mV
	}
	qy = b + 1
mU:
	*(*int32)(unsafe.Add(a, _consts[6])) = qy - b
	if uint32(qy) <= uint32(i4) {
		vU = qy
		goto bN
	}
	m.StepsLeft = c - 1
	afF = Fn502(m)
	a = m.M
	c = m.StepsLeft
	afG = m.ExcPending
	if afG != 0 {
		goto c
	}
	if afF != 0 {
		goto mW
	}
	BK = 0
mX:
	if g != 0 {
		goto mY
	}
	BL = 0
mZ:
	al = d
	an = f
	aj = BL
	goto f
m0:
	if uint32(Ba) <= uint32(kh) {
		c0 = d
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = kh
	if uint32(kh) <= uint32(hG) {
		goto m1
	}
	m.StepsLeft = c - 1
	ae9 = Fn502(m)
	a = m.M
	c = m.StepsLeft
	afa = m.ExcPending
	if afa != 0 {
		goto c
	}
	if ae9 != 0 {
		goto m2
	}
	Bn = 0
m3:
	if g != 0 {
		goto m4
	}
	Bo = 0
m5:
	al = d
	an = f
	aj = Bo
	goto f
in:
	switch A7 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 127:
		goto m6
	case 32, 33:
		goto m7
	case 34:
		goto m8
	case 35:
		goto m9
	case 36:
		goto na
	case 37:
		goto iA
	case 38:
		goto jS
	case 39:
		goto j7
	case 40:
		goto j8
	case 41, 93:
		goto kc
	case 42:
		goto ke
	case 43:
		goto kg
	case 44, 59, 64, 126:
		goto ki
	case 45:
		goto kj
	case 46:
		goto kv
	case 47:
		goto kx
	case 48:
		goto kD
	case 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto nb
	case 58:
		goto kG
	case 60:
		goto kN
	case 61:
		goto kR
	case 62:
		goto kT
	case 63:
		goto kW
	case 65, 97:
		goto k5
	case 66, 98:
		goto k9
	case 67, 99:
		goto lc
	case 68, 100:
		goto lf
	case 69, 101:
		goto li
	case 70, 102:
		goto lk
	case 71, 103:
		goto lq
	default:
		dk = b
		dl = U
		goto y
	case 73, 105:
		goto ls
	case 76, 108:
		goto lZ
	case 77, 109:
		goto l0
	case 78, 110:
		goto lw
	case 79, 111:
		goto l1
	case 80, 112:
		goto ly
	case 82, 114:
		goto l2
	case 83, 115:
		goto lA
	case 84, 116:
		goto lC
	case 85, 117:
		goto lE
	case 86, 118:
		goto l5
	case 87, 119:
		goto l6
	case 88, 120:
		goto l7
	case 89, 121:
		goto l8
	case 91:
		goto lG
	case 92:
		goto lH
	case 94:
		goto lL
	case 95:
		goto mj
	case 96:
		goto lM
	case 123:
		goto lN
	case 124:
		goto lO
	case 125:
		goto lS
	}
ik:
	if 7 < uint32(hF) {
		goto nc
	}
	vB = b + 2
	A9 = *(*int32)(unsafe.Add(a, _consts[4]))
	dK = A9 + 32
	switch hF + -5 {
	case 0:
		goto mH
	default:
		goto mN
	case 2:
		goto mR
	}
il:
	gM = b + 2
	switch hF + -2 {
	case 0:
		goto mr
	default:
		goto mx
	case 2:
		goto mz
	}
nc:
	if hF == 8 {
		goto mT
	}
	kh = b + 1
	hG = *(*int32)(unsafe.Add(a, _consts[4]))
	Ba = hG + 32
	if 10 <= uint32(hF) {
		goto m0
	}
	if uint32(Ba) <= uint32(kh) {
		c0 = d
		goto v
	}
	aeU = 8
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	aeV = 20
	*(*int32)(unsafe.Add(a, _consts[1])) = kh
	aeW = 52
	aeX = *(*int32)(unsafe.Add(a, _consts[16]))
	Bb = -1
	*(*int32)(unsafe.Add(a, _consts[16])) = aeX + Bb
	aeY = 64
	aeZ = *(*int32)(unsafe.Add(a, _consts[17]))
	Bc = aeZ + -4
	*(*int32)(unsafe.Add(a, _consts[17])) = Bc
	qp = *(*int32)(unsafe.Add(a, uint32(Bc)))
	ae0 = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	ae1 = *(*int32)(unsafe.Add(a, uint32(qp)+8))
	Bd = ae0 + ae1
	*(*int32)(unsafe.Add(a, _consts[6])) = Bd
	*(*int32)(unsafe.Add(a, _consts[1])) = kh + Bd + Bb
	m.StepsLeft = c - 1
	Fn481(m, qp)
	a = m.M
	c = m.StepsLeft
	ae2 = m.ExcPending
	if ae2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5416(m, qp)
	a = m.M
	c = m.StepsLeft
	ae3 = m.ExcPending
	if ae3 == 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = 0
		al = d
		an = f
		aj = 399
		goto f
	}
c:
	m.StepsLeft = c
	return 0
nb:
	SV = 0
	SW = hE
	SX = s
	goto el
na:
	qq = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qq
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 95 < uint32(lW) {
		goto nd
	}
	if uint32(lW) < 65 {
		cj = d
		ck = f
		b1 = b
		cl = qq
		goto r
	}
	if uint32(lW) < 91 {
		goto bO
	}
	if lW != 95 {
		cj = d
		ck = f
		b1 = b
		cl = qq
		goto r
	}
bO:
	qr = 2
ne:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	vC = b + qr
	*(*int32)(unsafe.Add(a, _consts[1])) = vC
	if uint32(a6) <= uint32(vC+1) {
		h = d
		i = cm
		goto b
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(vC))))
	if 94 < uint32(i3) {
		goto nf
	}
	if 57 < uint32(i3) {
		goto ng
	}
	if 48 <= uint32(i3) {
		goto a8
	}
bP:
	*(*int32)(unsafe.Add(a, _consts[6])) = qr
	goto eM
m9:
	Bl = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Bl
	ae8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ae8 == 91 {
		goto lY
	}
	AC = Bl
	goto cA
m8:
	aet = b
	goto cz
m7:
	Bi = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Bi
	ae6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ae6 != 61 {
		cj = d
		ck = f
		b1 = b
		cl = Bi
		goto r
	}
	Bj = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Bj
	ae7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ae7 != 61 {
		RZ = Bj
		goto ep
	}
	Bk = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = Bk
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Bk
	al = d
	an = f
	aj = 373
	goto f
m6:
	Be = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = Be
	Bf = b + Be
	*(*int32)(unsafe.Add(a, _consts[1])) = Bf
	if uint32(Bf) <= uint32(bX) {
		goto cx
	}
	m.StepsLeft = c - 1
	ae4 = Fn502(m)
	a = m.M
	c = m.StepsLeft
	ae5 = m.ExcPending
	if ae5 != 0 {
		goto c
	}
	if ae4 != 0 {
		goto nh
	}
	Bg = 0
ni:
	if g != 0 {
		goto nj
	}
	Bh = 0
nk:
	al = d
	an = f
	aj = Bh
	goto f
nh:
	Bg = 412
	goto ni
nj:
	Bh = Bg
	goto nk
nd:
	Bm = lW + -96
	if 31 < uint32(Bm) {
		goto bO
	}
	if int32(1)<<(uint(Bm)%32)&-134217727 != 0 {
		cj = d
		ck = f
		b1 = b
		cl = qq
		goto r
	}
	goto bO
a8:
	qr = qr + 1
	goto ne
nf:
	if 96 < uint32(i3) {
		goto nl
	}
	if i3 != 95 {
		goto bP
	}
	goto a8
ng:
	if uint32((i3+-65)&255) < 26 {
		goto a8
	}
	goto bP
nl:
	if base.I32_extend8_s(i3) < 123 {
		goto a8
	}
	goto bP
m1:
	afb = *(*int32)(unsafe.Add(a, _consts[18]))
	afc = *(*int32)(unsafe.Add(a, _consts[16]))
	vD = *(*int32)(unsafe.Add(a, uint32(afb+afc<<2+-4)))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	ew = b
	hH = -1
	hI = 0
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ew) < uint32(hG) {
		goto nm
	}
	vN = b
	BB = ew
	qw = 0
	vO = hH
	BC = hI
nn:
	BD = BB - vN
	*(*int32)(unsafe.Add(a, _consts[6])) = BD
	lZ = BD - qw
	m.StepsLeft = c - 1
	l2 = Fn5415(m, lZ&-8+24)
	a = m.M
	c = m.StepsLeft
	afu = m.ExcPending
	if afu != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = lZ
	BE = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = BE
	*(*int64)(unsafe.Add(a, uint32(l2))) = 94489280513
	BF = l2 + 16
	if lZ == BE {
		goto no
	}
	base.MemoryCopy(m, BF, vN, lZ)
no:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(S))) = l2
	BG = 0
	*(*uint8)(unsafe.Add(a, uint32(BF+lZ))) = uint8(BG)
	if g == BG {
		goto bQ
	}
	afv = *(*int32)(unsafe.Add(a, _consts[19]))
	if afv != 0 {
		goto bQ
	}
	if vO == -1 {
		goto bQ
	}
	afw = *(*int32)(unsafe.Add(a, _consts[2]))
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(afw+-1))))
	m.StepsLeft = c - 1
	afx = Fn503(m, S, BC, base.B2i32(vO == 1), base.B2i32(BH == 10)|base.B2i32(BH == 13), base.B2i32(qw != 0))
	a = m.M
	c = m.StepsLeft
	afy = m.ExcPending
	if afy != 0 {
		goto c
	}
	if afx == 0 {
		eX = d
		eY = f
		goto E
	}
bQ:
	BI = *(*int32)(unsafe.Add(a, _consts[2]))
	afz = *(*int32)(unsafe.Add(a, _consts[6]))
	afA = *(*int32)(unsafe.Add(a, _consts[0]))
	l3 = BI
	qx = afA
np:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(BI+(afz-qw)) <= uint32(l3) {
		goto T
	}
	afB = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch afB + -10 {
	case 0:
		goto e3
	default:
		vP = qx
	case 3:
		goto nq
	}
e4:
	l3 = l3 + 1
	qx = vP
	goto np
m2:
	Bn = 412
	goto m3
m4:
	Bo = Bn
	goto m5
nr:
	if fN == 3 {
		goto ns
	}
	qv = ki + hJ
nt:
	afo = int32(*(*uint8)(unsafe.Add(a, uint32(qv-ex+-2))))
	if afo != 13 {
		goto nu
	}
	afp = int32(*(*uint8)(unsafe.Add(a, uint32(qv+(ex^-1)))))
	if afp == 10 {
		BA = 2
		goto nv
	}
nu:
	BA = 1
nv:
	afq = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(afq)
	afr = 20
	*(*int32)(unsafe.Add(a, _consts[1])) = qv + (0 - ex)
	*(*int32)(unsafe.Add(a, uint32(vD)+8)) = ex
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	afs = *(*int32)(unsafe.Add(a, _consts[2]))
	aft = *(*int32)(unsafe.Add(a, _consts[1]))
	vN = afs
	BB = aft
	qw = BA
	vO = fN
	BC = ex
	goto nn
nm:
	lX = ew + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = lX
	afd = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	switch afd + -10 {
	case 0:
		ki = lX
	default:
		ew = lX
		goto W
	case 3:
		goto nw
	}
e5:
	Bq = 0
	vE = hG - ki
	if uint32(hG) < uint32(vE) {
		goto nx
	}
	vF = vE
ny:
	hJ = Bq
	fN = 0
nz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eZ = ki + hJ
	if vF == hJ {
		ex = vF
		goto e6
	}
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if vG == 32 {
		goto nA
	}
	if vG != 9 {
		goto nB
	}
nA:
	vH = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eZ + vH
	if vG == 9 {
		goto nC
	}
	Br = vH
nD:
	hJ = hJ + vH
	fN = Br | fN
	goto nz
nw:
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	if afe != 10 {
		ki = lX
		goto e5
	}
	Bp = ew + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Bp
	ki = Bp
	goto e5
nx:
	vF = Bq
	goto ny
e6:
	if eZ != hG {
		goto nE
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = hG - b
	aff = *(*int32)(unsafe.Add(a, _consts[0]))
	lY = b
	qs = aff
nF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(hG) <= uint32(lY) {
		goto nG
	}
	afg = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	switch afg + -10 {
	case 0:
		goto e7
	default:
		vI = qs
	case 3:
		goto nH
	}
e8:
	lY = lY + 1
	qs = vI
	goto nF
nB:
	ex = hJ
	goto e6
nC:
	Br = 2
	goto nD
nE:
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if uint32((Bt&223+-65)&255) < 26 {
		goto e9
	}
	Bu = base.I32_extend8_s(Bt)
	if Bu == 95 {
		goto e9
	}
	if -1 < Bu {
		ew = eZ
		hH = fN
		hI = ex
		goto W
	}
e9:
	qt = *(*int32)(unsafe.Add(a, uint32(vD)+4))
	if vE-hJ <= qt {
		ew = eZ
		hH = fN
		hI = ex
		goto W
	}
	afi = *(*int32)(unsafe.Add(a, uint32(vD)))
	vJ = 0
	if qt == vJ {
		vM = vJ
		goto fa
	}
	vK = eZ
	vL = afi
	Bv = qt
nI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(vK))))
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(vL))))
	if Bw != Bx {
		goto nJ
	}
	By = 1
	Bz = Bv + -1
	if Bz != 0 {
		vK = vK + By
		vL = vL + By
		Bv = Bz
		goto nI
	}
	vM = vJ
fa:
	if vM != 0 {
		ew = eZ
		hH = fN
		hI = ex
		goto W
	}
	qu = int32(*(*int8)(unsafe.Add(a, uint32(ki+qt+hJ))))
	if uint32((qu+-48)&255) < 10 {
		ew = eZ
		hH = fN
		hI = ex
		goto W
	}
	if uint32((qu&-33+-65)&255) < 26 {
		ew = eZ
		hH = fN
		hI = ex
		goto W
	}
	if qu == 95 {
		ew = eZ
		hH = fN
		hI = ex
		goto W
	}
	if qu < 0 {
		ew = eZ
		hH = fN
		hI = ex
		goto W
	}
	goto nr
nG:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1
	goto T
e7:
	Bs = qs + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = Bs
	vI = Bs
	goto e8
nH:
	afh = int32(*(*uint8)(unsafe.Add(a, uint32(lY+1))))
	if afh == 10 {
		vI = qs
		goto e8
	}
	goto e7
nJ:
	vM = Bw - Bx
	goto fa
ns:
	afj = 0
	afk = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	afl = Fn3385(m, afk, 8499854, afj)
	a = m.M
	c = m.StepsLeft
	afm = m.ExcPending
	if afm != 0 {
		goto c
	}
	if g != 0 {
		eX = d
		eY = f
		goto E
	}
	afn = *(*int32)(unsafe.Add(a, _consts[1]))
	qv = afn
	goto nt
e3:
	BJ = qx + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = BJ
	vP = BJ
	goto e4
nq:
	afC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+1))))
	if afC == 10 {
		vP = qx
		goto e4
	}
	goto e3
bN:
	afP = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	ey = vU
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hK = i4 - ey
	BS = 0
	if ey&3 == BS {
		goto fb
	}
	if hK == 0 {
		goto fb
	}
	afQ = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if afQ != 60 {
		goto nK
	}
	kj = ey
	kk = hK
aU:
	qC = kj
	B4 = kk
nL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	afW = int32(*(*uint8)(unsafe.Add(a, uint32(qC))))
	if afW != 60 {
		goto nM
	}
	vY = qC
nN:
	if vY != 0 {
		goto nO
	}
	eg = i4
nP:
	*(*int32)(unsafe.Add(a, _consts[1])) = eg
	if uint32(i4) <= uint32(eg) {
		Cf = eg
		goto nQ
	}
	afX = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if afX != 63 {
		ey = eg
		goto a9
	}
	if afP&1 != 0 {
		goto bR
	}
	afY = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+1)))
	if afY == 61 {
		goto bR
	}
	B6 = 8447549
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(eg+1))))
	if B7 == 0 {
		Cb = B6
		goto nR
	}
	aeJ = 2
	vZ = eg + aeJ
	kl = B6
	v0 = aeJ
	v1 = B7
nS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qD = v1 & 255
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	if v2 == 0 {
		qE = kl
		qF = qD
		goto bS
	}
	if v0 == 0 {
		qE = kl
		qF = qD
		goto bS
	}
	if v1&255 == v2 {
		goto nT
	}
	m.StepsLeft = c - 1
	afZ = Fn7086(m, qD)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	af0 = Fn7086(m, v2)
	a = m.M
	c = m.StepsLeft
	if afZ != af0 {
		qE = kl
		qF = qD
		goto bS
	}
nT:
	B8 = 1
	B9 = kl + B8
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(vZ))))
	if Ca != 0 {
		vZ = vZ + B8
		kl = B9
		v0 = v0 + -1
		v1 = Ca
		goto nS
	}
	Cb = B9
nR:
	qE = Cb
	qF = 0
bS:
	m.StepsLeft = c - 1
	af1 = Fn7086(m, qF)
	a = m.M
	c = m.StepsLeft
	af2 = int32(*(*uint8)(unsafe.Add(a, uint32(qE))))
	m.StepsLeft = c - 1
	af3 = Fn7086(m, af2)
	a = m.M
	c = m.StepsLeft
	if af1-af3 != 0 {
		ey = eg
		goto a9
	}
	Cc = eg + 4
	if Cc == i4 {
		goto bR
	}
	af4 = int32(*(*uint8)(unsafe.Add(a, uint32(Cc))))
	Cd = af4 + -9
	if 23 < uint32(Cd) {
		ey = eg
		goto a9
	}
	if int32(1)<<(uint(Cd)%32)&8388627 == 0 {
		ey = eg
		goto a9
	}
bR:
	Ce = eg + -1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ce
	Cf = Ce
nQ:
	hM = Cf - b
	*(*int32)(unsafe.Add(a, _consts[6])) = hM
	Cg = *(*int32)(unsafe.Add(a, _consts[10]))
	if Cg == 0 {
		goto nU
	}
	Ch = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Ch
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Ch
	m.StepsLeft = c - 1
	v3 = m.T0[Cg].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+56, d+40, b, hM)
	a = m.M
	c = m.StepsLeft
	af5 = m.ExcPending
	if af5 != 0 {
		goto c
	}
	af6 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	mb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = c - 1
	mc = Fn5415(m, mb&-8+24)
	a = m.M
	c = m.StepsLeft
	af7 = m.ExcPending
	if af7 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(mc)+12)) = mb
	Ci = 0
	*(*int32)(unsafe.Add(a, uint32(mc)+8)) = Ci
	*(*int64)(unsafe.Add(a, uint32(mc))) = 94489280513
	Cj = mc + 16
	if mb == Ci {
		goto nV
	}
	base.MemoryCopy(m, Cj, af6, mb)
nV:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(S))) = mc
	af8 = 0
	*(*uint8)(unsafe.Add(a, uint32(Cj+mb))) = uint8(af8)
	af9 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = c - 1
	Fn5416(m, af9)
	a = m.M
	c = m.StepsLeft
	aga = m.ExcPending
	if aga != 0 {
		goto c
	}
	agb = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(agb) <= uint32(v3) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = v3
	agc = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = agc + v3
bT:
	Cm = *(*int32)(unsafe.Add(a, _consts[2]))
	agh = *(*int32)(unsafe.Add(a, _consts[6]))
	agi = *(*int32)(unsafe.Add(a, _consts[0]))
	me = Cm
	qG = agi
nW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(me) < uint32(Cm+agh) {
		goto nX
	}
	c1 = S
	cS = g
	cT = d
	cU = f
	cV = 267
	goto u
mV:
	l4 = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = l4
	*(*int32)(unsafe.Add(a, _consts[1])) = l4
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 79 < uint32(vR) {
		goto nY
	}
	if vR != 61 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	BM = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = BM
	*(*int32)(unsafe.Add(a, _consts[1])) = b + BM
	if g != 0 {
		acV = g
		acW = d
		acX = f
		acY = b
		acZ = 291
		goto cN
	}
	al = d
	an = f
	aj = 395
	goto f
mW:
	BK = 412
	goto mX
mY:
	BL = BK
	goto mZ
fc:
	BR = 394
	if g != 0 {
		vh = S
		vi = g
		vj = d
		AF = f
		vk = dn
		AG = BR
		vl = do
		vm = T
		vn = U
		vo = hE
		vp = n
		vq = dp
		vr = dq
		vs = dr
		vt = ds
		vu = dz
		vv = s
		vw = o
		goto bA
	}
	al = d
	an = f
	aj = BR
	goto f
ba:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	goto fc
bU:
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	afO = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if afO != 1 {
		vU = l4
		goto bN
	}
	goto ba
nY:
	if vR&223 != 80 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	afH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if afH&223 != 72 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	afI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if afI&223 != 80 {
		goto fd
	}
	vS = b + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = vS
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if 12 < uint32(qz) {
		goto nZ
	}
	if 2 <= uint32((qz+-9)&255) {
		goto fe
	}
n0:
	BP = 5
n1:
	BQ = b + BP + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = BQ
	vT = BQ
n2:
	*(*int32)(unsafe.Add(a, _consts[6])) = vT - b
	afL = int32(*(*uint8)(unsafe.Add(a, uint32(vT+-1))))
	switch afL + -10 {
	case 0, 3:
		goto n3
	default:
		goto ba
	}
fd:
	*(*int32)(unsafe.Add(a, _consts[1])) = l4
	goto bU
n4:
	BN = 6
	BO = b + BN
	*(*int32)(unsafe.Add(a, _consts[1])) = BO
	afK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if afK == 10 {
		BP = BN
		goto n1
	}
	vT = BO
	goto n2
fe:
	*(*int32)(unsafe.Add(a, _consts[6])) = 5
	if vS == i4 {
		goto ba
	}
	afJ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if afJ != 1 {
		vU = vS
		goto bN
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = l4
	goto fc
nZ:
	if qz == 13 {
		goto n4
	}
	if qz == 32 {
		goto n0
	}
	goto fe
n3:
	afM = 24
	afN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = afN + 1
	goto ba
bV:
	vY = 0
	goto nN
X:
	if hL == 0 {
		goto bV
	}
	afU = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if afU == 60 {
		vX = fO
		qB = fP
		goto ff
	}
	if uint32(fP) < 4 {
		vX = fO
		qB = fP
		goto ff
	}
	qA = fO
	vV = fP
n5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	afV = *(*int32)(unsafe.Add(a, uint32(qA)))
	B1 = afV ^ 1010580540
	B2 = -2139062144
	if (16843008-B1|B1)&B2 != B2 {
		kj = qA
		kk = vV
		goto aU
	}
	B3 = qA + 4
	vW = vV + -4
	if 3 < uint32(vW) {
		qA = B3
		vV = vW
		goto n5
	}
	vX = B3
	qB = vW
ff:
	if qB == 0 {
		goto bV
	}
	kj = vX
	kk = qB
	goto aU
fb:
	hL = base.B2i32(hK != BS)
	fO = ey
	fP = hK
	goto X
nK:
	l5 = hK + -1
	BT = 0
	BU = base.B2i32(l5 != BT)
	l6 = ey + 1
	if l6&3 == BT {
		hL = BU
		fO = l6
		fP = l5
		goto X
	}
	if l5 == 0 {
		hL = BU
		fO = l6
		fP = l5
		goto X
	}
	afR = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	if afR == 60 {
		kj = l6
		kk = l5
		goto aU
	}
	l7 = hK + -2
	BV = 0
	BW = base.B2i32(l7 != BV)
	l8 = ey + 2
	if l8&3 == BV {
		hL = BW
		fO = l8
		fP = l7
		goto X
	}
	if l7 == 0 {
		hL = BW
		fO = l8
		fP = l7
		goto X
	}
	afS = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	if afS == 60 {
		kj = l8
		kk = l7
		goto aU
	}
	l9 = hK + -3
	BX = 0
	BY = base.B2i32(l9 != BX)
	BZ = 3
	ma = ey + BZ
	if ma&BZ == BX {
		hL = BY
		fO = ma
		fP = l9
		goto X
	}
	if l9 == 0 {
		hL = BY
		fO = ma
		fP = l9
		goto X
	}
	afT = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	if afT == 60 {
		kj = ma
		kk = l9
		goto aU
	}
	B0 = hK + -4
	hL = base.B2i32(B0 != 0)
	fO = ey + 4
	fP = B0
	goto X
nM:
	B5 = B4 + -1
	if B5 != 0 {
		qC = qC + 1
		B4 = B5
		goto nL
	}
	goto bV
nO:
	eg = vY + 1
	goto nP
nU:
	if hM == 1 {
		agd = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		age = *(*int32)(unsafe.Add(a, uint32(agd<<2)+uint32(_consts[23])))
		*(*int32)(unsafe.Add(a, uint32(S)+8)) = 6
		*(*int32)(unsafe.Add(a, uint32(S))) = age
		goto bT
	}
	m.StepsLeft = c - 1
	md = Fn5415(m, hM&-8+24)
	a = m.M
	c = m.StepsLeft
	agf = m.ExcPending
	if agf != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(md)+12)) = hM
	Ck = 0
	*(*int32)(unsafe.Add(a, uint32(md)+8)) = Ck
	*(*int64)(unsafe.Add(a, uint32(md))) = 94489280513
	Cl = md + 16
	if hM == Ck {
		goto n6
	}
	base.MemoryCopy(m, Cl, b, hM)
n6:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(S))) = md
	agg = 0
	*(*uint8)(unsafe.Add(a, uint32(Cl+hM))) = uint8(agg)
	goto bT
nX:
	agj = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	switch agj + -10 {
	case 0:
		goto fg
	default:
		v4 = qG
	case 3:
		goto n7
	}
fh:
	me = me + 1
	qG = v4
	goto nW
fg:
	Cn = qG + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = Cn
	v4 = Cn
	goto fh
n7:
	agk = int32(*(*uint8)(unsafe.Add(a, uint32(me+1))))
	if agk == 10 {
		v4 = qG
		goto fh
	}
	goto fg
e2:
	agr = 8
	*(*int32)(unsafe.Add(a, _consts[3])) = agr
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	goto aC
bM:
	CX = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = CX
	CY = b + CX
	*(*int32)(unsafe.Add(a, _consts[1])) = CY
	if uint32(CY) <= uint32(A9) {
		goto cx
	}
	m.StepsLeft = c - 1
	agR = Fn502(m)
	a = m.M
	c = m.StepsLeft
	agS = m.ExcPending
	if agS != 0 {
		goto c
	}
	if agR != 0 {
		goto n8
	}
	CZ = 0
n9:
	if g != 0 {
		goto oa
	}
	C0 = 0
ob:
	al = d
	an = f
	aj = C0
	goto f
bb:
	qV = 1
oc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wn = b + qV
	*(*int32)(unsafe.Add(a, _consts[1])) = wn
	if uint32(dK) <= uint32(wn+1) {
		h = d
		i = km
		goto b
	}
	agN = int32(*(*uint8)(unsafe.Add(a, uint32(wn))))
	agO = int32(*(*uint8)(unsafe.Add(a, uint32(agN)+uint32(_consts[24]))))
	if agO&16 != 0 {
		qV = qV + 1
		goto oc
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = qV + 0
	uG = S
	uH = g
	uI = d
	uJ = f
	goto a4
bc:
	*(*int32)(unsafe.Add(a, _consts[6])) = qU - b
	agM = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	al = d
	an = f
	aj = agM
	goto f
bW:
	c1 = S
	cS = g
	cT = d
	cU = f
	cV = 271
	goto u
as:
	i7 = ks - b
	*(*int32)(unsafe.Add(a, _consts[6])) = i7
	if i7 != 1 {
		goto od
	}
	agI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	agJ = *(*int32)(unsafe.Add(a, uint32(agI<<2)+uint32(_consts[23])))
	CU = 6
	CV = agJ
oe:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = CU
	*(*int32)(unsafe.Add(a, uint32(S))) = CV
	goto bW
Y:
	qP = hO - b
	*(*int32)(unsafe.Add(a, _consts[6])) = qP
	if uint32(qP) < 10 {
		goto of
	}
	if qP != 10 {
		wm = b
		i6 = qP
		goto fi
	}
	wi = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if qQ == 0 {
		qS = wi
		qT = qQ
		goto bX
	}
	if qQ != wi&255 {
		qS = wi
		qT = qQ
		goto bX
	}
	wj = b + 1
	wk = 8642497
og:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(wk))))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(wj))))
	if qR == 0 {
		qS = wl
		qT = qR
		goto bX
	}
	CP = 1
	if qR == wl&255 {
		wj = wj + CP
		wk = wk + CP
		goto og
	}
	qS = wl
	qT = qR
bX:
	if -1 < qT-qS&255 {
		wm = b
		i6 = 10
		goto fi
	}
of:
	agA = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = agA
	m.StepsLeft = c - 1
	agB = Fn7204(m, b, d+56, 10)
	a = m.M
	c = m.StepsLeft
	agC = m.ExcPending
	if agC != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = agB
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 4
	agD = *(*int32)(unsafe.Add(a, _consts[26]))
	if agD != 68 {
		goto bW
	}
	agE = *(*int32)(unsafe.Add(a, _consts[6]))
	agF = *(*int32)(unsafe.Add(a, _consts[2]))
	wm = agF
	i6 = agE
fi:
	m.StepsLeft = c - 1
	mg = Fn5415(m, i6&-8+24)
	a = m.M
	c = m.StepsLeft
	agG = m.ExcPending
	if agG != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(mg)+12)) = i6
	CQ = 0
	*(*int32)(unsafe.Add(a, uint32(mg)+8)) = CQ
	*(*int64)(unsafe.Add(a, uint32(mg))) = 94489280513
	CR = mg + 16
	if i6 == CQ {
		goto oh
	}
	base.MemoryCopy(m, CR, wm, i6)
oh:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(S))) = mg
	agH = 0
	*(*uint8)(unsafe.Add(a, uint32(CR+i6))) = uint8(agH)
	goto bW
bd:
	*(*int32)(unsafe.Add(a, _consts[1])) = kr
	if qO != 0 {
		ks = kr
		goto as
	}
	hO = kr
	goto Y
fj:
	wf = 0
	qN = ez
	CN = wf
oi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wg = qN + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wg
	if uint32(dK) <= uint32(qN+2) {
		h = d
		i = wf
		goto b
	}
	agz = int32(*(*uint8)(unsafe.Add(a, uint32(wg))))
	if uint32((agz+-50)&255) < 254 {
		kr = qN
		qO = CN
		goto bd
	}
	wh = wg
oj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kq = wh + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = kq
	*(*int32)(unsafe.Add(a, _consts[1])) = kq
	if uint32(dK) <= uint32(wh+2) {
		h = d
		i = wf
		goto b
	}
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(kq))))
	if 253 < uint32((CO+-50)&255) {
		wh = kq
		goto oj
	}
	if CO&255 == 95 {
		qN = kq
		CN = 1
		goto oi
	}
	ks = kq
	goto as
ok:
	if e0 != 66 {
		hO = ez
		goto Y
	}
	goto fj
fk:
	wc = 0
	qM = ez
	CL = wc
ol:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wd = qM + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wd
	if uint32(dK) <= uint32(qM+2) {
		h = d
		i = wc
		goto b
	}
	agy = int32(*(*uint8)(unsafe.Add(a, uint32(wd))))
	if agy&248 != 48 {
		kr = qM
		qO = CL
		goto bd
	}
	we = wd
om:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kp = we + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = kp
	*(*int32)(unsafe.Add(a, _consts[1])) = kp
	if uint32(dK) <= uint32(we+2) {
		h = d
		i = wc
		goto b
	}
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(kp))))
	if CM&248 == 48 {
		we = kp
		goto om
	}
	if CM == 95 {
		qM = kp
		CL = 1
		goto ol
	}
	ks = kp
	goto as
fl:
	v9 = 0
	qL = ez
	CJ = v9
on:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wa = qL + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wa
	if uint32(dK) <= uint32(qL+2) {
		h = d
		i = v9
		goto b
	}
	agv = int32(*(*uint8)(unsafe.Add(a, uint32(wa))))
	agw = int32(*(*int8)(unsafe.Add(a, uint32(agv)+uint32(_consts[24]))))
	if -1 < agw {
		kr = qL
		qO = CJ
		goto bd
	}
	wb = wa
oo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ko = wb + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = ko
	*(*int32)(unsafe.Add(a, _consts[1])) = ko
	if uint32(dK) <= uint32(wb+2) {
		h = d
		i = v9
		goto b
	}
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	agx = int32(*(*int8)(unsafe.Add(a, uint32(CK)+uint32(_consts[24]))))
	if agx < 0 {
		wb = ko
		goto oo
	}
	if CK == 95 {
		qL = ko
		CJ = 1
		goto on
	}
	ks = ko
	goto as
op:
	if e0 == 79 {
		goto fk
	}
	if e0 != 88 {
		hO = ez
		goto Y
	}
	goto fl
fm:
	v6 = CC
	CG = CD
	CH = CE
	qK = CF
fn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch v6 {
	case 0:
		goto oq
	default:
	}
	hN = CG + 1
or:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = hN
	*(*int32)(unsafe.Add(a, _consts[1])) = hN
	CI = hN + 1
	if uint32(dK) <= uint32(CI) {
		h = d
		i = km
		goto b
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
	if uint32(v8) < 48 {
		ks = hN
		goto as
	}
	if uint32(v8) < 58 {
		hN = CI
		goto or
	}
	if v8 != 95 {
		ks = hN
		goto as
	}
	v6 = 0
	CH = 1
	qK = hN + 0
	goto fn
fo:
	CC = 0
	CD = dp
	CE = CA
	CF = CB
	goto fm
os:
	if 98 < uint32(e0) {
		goto ot
	}
	switch e0 + -95 {
	case 0:
		goto ou
	default:
		hO = ez
		goto Y
	case 3:
		goto fj
	}
ov:
	Cy = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = Cy
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Cy
	Cz = 11164580
	m.StepsLeft = c - 1
	ags = Fn93(m, Cz)
	a = m.M
	c = m.StepsLeft
	agt = *(*int32)(unsafe.Add(a, uint32(ags)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agt
	m.StepsLeft = c - 1
	Fn94(m, Cz)
	a = m.M
	c = m.StepsLeft
	al = d
	an = f
	aj = 93
	goto f
ow:
	CC = 1
	CD = ez
	CE = dq
	CF = dr
	goto fm
ox:
	qI = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qI
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 95 < uint32(mf) {
		goto oy
	}
	if uint32(mf) < 65 {
		qU = qI
		goto bc
	}
	if uint32(mf) < 91 {
		goto bY
	}
	if mf != 95 {
		qU = qI
		goto bc
	}
bY:
	qJ = 2
oz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v5 = b + qJ
	*(*int32)(unsafe.Add(a, _consts[1])) = v5
	if uint32(dK) <= uint32(v5+1) {
		h = d
		i = km
		goto b
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(v5))))
	if 94 < uint32(i5) {
		goto oA
	}
	if 57 < uint32(i5) {
		goto oB
	}
	if 48 <= uint32(i5) {
		goto be
	}
bZ:
	*(*int32)(unsafe.Add(a, _consts[6])) = qJ
	goto eM
at:
	Cw = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Cw
	qU = Cw
	goto bc
mO:
	if 93 < uint32(c7) {
		goto oC
	}
	if 90 < uint32(c7) {
		goto oD
	}
	if 57 < uint32(c7) {
		goto oE
	}
	kn = b + 1
oF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = kn
	*(*int32)(unsafe.Add(a, _consts[1])) = kn
	Cs = kn + 1
	if uint32(dK) <= uint32(Cs) {
		h = d
		i = km
		goto b
	}
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	if 245 < uint32((Ct+-58)&255) {
		kn = Cs
		goto oF
	}
	Cu = 0
	Cv = kn + Cu
	if Ct&255 != 95 {
		hO = Cv
		goto Y
	}
	CA = Cu
	CB = Cv
	goto fo
mP:
	if 36 < uint32(c7) {
		goto oG
	}
	if uint32(c7) < 35 {
		goto at
	}
	if c7 == 36 {
		goto ox
	}
	goto aT
mQ:
	if c7 == 13 {
		goto aT
	}
	if c7 == 32 {
		goto aT
	}
	goto bM
oG:
	if c7 == 39 {
		goto aT
	}
	if c7 != 48 {
		goto at
	}
	ez = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = ez
	*(*int32)(unsafe.Add(a, _consts[1])) = ez
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 88 < uint32(e0) {
		goto os
	}
	if 66 < uint32(e0) {
		goto op
	}
	if uint32(e0) < 48 {
		hO = ez
		goto Y
	}
	if 58 <= uint32(e0) {
		goto ok
	}
	goto ow
oE:
	if 65 <= uint32(c7) {
		goto bb
	}
	goto at
oC:
	if 96 < uint32(c7) {
		goto oH
	}
	if c7 == 95 {
		goto bb
	}
	goto at
oD:
	switch c7 + -91 {
	case 0:
		goto at
	default:
		goto aT
	case 2:
		goto ov
	}
oH:
	if uint32(c7) < 123 {
		goto bb
	}
	if uint32(c7) < 127 {
		goto at
	}
	if -1 < base.I32_extend8_s(c7) {
		goto bM
	}
	goto bb
oy:
	Cx = mf + -96
	if 31 < uint32(Cx) {
		goto bY
	}
	if int32(1)<<(uint(Cx)%32)&-134217727 != 0 {
		qU = qI
		goto bc
	}
	goto bY
be:
	qJ = qJ + 1
	goto oz
oA:
	if 96 < uint32(i5) {
		goto oI
	}
	if i5 != 95 {
		goto bZ
	}
	goto be
oB:
	if uint32((i5+-65)&255) < 26 {
		goto be
	}
	goto bZ
oI:
	if base.I32_extend8_s(i5) < 123 {
		goto be
	}
	goto bZ
ou:
	CA = 0
	CB = ez
	goto fo
ot:
	if 111 < uint32(e0) {
		goto oJ
	}
	if e0 != 111 {
		hO = ez
		goto Y
	}
	goto fk
oJ:
	if e0 == 120 {
		goto fl
	}
	hO = ez
	goto Y
oq:
	v7 = qK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = v7
	if uint32(dK) <= uint32(qK+2) {
		h = d
		i = km
		goto b
	}
	agu = int32(*(*uint8)(unsafe.Add(a, uint32(v7))))
	if 9 < uint32((agu+-48)&255) {
		kr = qK
		qO = CH
		goto bd
	}
	v6 = 1
	CG = v7
	goto fn
od:
	m.StepsLeft = c - 1
	mh = Fn5415(m, i7&-8+24)
	a = m.M
	c = m.StepsLeft
	agK = m.ExcPending
	if agK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(mh)+12)) = i7
	CS = 0
	*(*int32)(unsafe.Add(a, uint32(mh)+8)) = CS
	*(*int64)(unsafe.Add(a, uint32(mh))) = 94489280513
	CT = mh + 16
	if i7 == CS {
		goto oK
	}
	base.MemoryCopy(m, CT, b, i7)
oK:
	agL = 0
	*(*uint8)(unsafe.Add(a, uint32(CT+i7))) = uint8(agL)
	CU = 262
	CV = mh
	goto oe
n8:
	CZ = 412
	goto n9
oa:
	C0 = CZ
	goto ob
L:
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	C9 = 11164580
	m.StepsLeft = c - 1
	agY = Fn93(m, C9)
	a = m.M
	c = m.StepsLeft
	agZ = *(*int32)(unsafe.Add(a, uint32(agY)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agZ
	m.StepsLeft = c - 1
	Fn94(m, C9)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn505(m, 0)
	a = m.M
	c = m.StepsLeft
	ag0 = m.ExcPending
	if ag0 != 0 {
		goto c
	}
	goto aC
mI:
	C2 = mi + -96
	if 31 < uint32(C2) {
		goto bL
	}
	if int32(1)<<(uint(C2)%32)&-134217727 != 0 {
		goto L
	}
	goto bL
mJ:
	if 124 < uint32(fQ) {
		goto oL
	}
	if fQ == 96 {
		goto L
	}
	if 123 <= uint32(fQ) {
		goto L
	}
	goto aS
mK:
	if uint32(fQ) < 92 {
		goto aS
	}
	if fQ != 95 {
		goto L
	}
	goto aS
oL:
	if fQ == 125 {
		goto aS
	}
	if -1 < base.I32_extend8_s(fQ) {
		goto L
	}
	goto aS
mM:
	if uint32(qW) < 65 {
		goto L
	}
	if uint32(qW) < 92 {
		goto oM
	}
	if qW != 125 {
		goto L
	}
oM:
	*(*int32)(unsafe.Add(a, _consts[6])) = mj
	*(*int32)(unsafe.Add(a, _consts[1])) = b + mj
	C7 = 11164580
	m.StepsLeft = c - 1
	agV = Fn93(m, C7)
	a = m.M
	c = m.StepsLeft
	agW = *(*int32)(unsafe.Add(a, uint32(agV)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agW
	m.StepsLeft = c - 1
	Fn94(m, C7)
	a = m.M
	c = m.StepsLeft
	C8 = 0
	m.StepsLeft = c - 1
	Fn505(m, C8)
	a = m.M
	c = m.StepsLeft
	agX = m.ExcPending
	if agX != 0 {
		goto c
	}
	ep = S
	iV = g
	ef = d
	iW = f
	hA = C8
	iX = 270
	goto ak
b0:
	*(*int32)(unsafe.Add(a, _consts[6])) = i8 + 2
	id = 1
	goto V
N:
	*(*int32)(unsafe.Add(a, _consts[1])) = gN + 1
	goto b0
oN:
	Dl = gN + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Dl
	ahb = int32(*(*uint8)(unsafe.Add(a, uint32(Dl))))
	if ahb != 62 {
		goto N
	}
	Dm = gN + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Dm
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(Dm))))
	if 95 < uint32(mm) {
		goto oO
	}
	if uint32(mm) < 65 {
		goto N
	}
	if uint32(mm) < 91 {
		goto b1
	}
	if mm != 95 {
		goto N
	}
b1:
	Do = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = i8 + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gN + Do
	jc = Do
	goto ar
bf:
	Dk = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = i8 + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gN + Dk
	jc = Dk
	goto ar
oP:
	Dj = ml + -96
	if 31 < uint32(Dj) {
		goto bf
	}
	if int32(1)<<(uint(Dj)%32)&-134217727 != 0 {
		goto N
	}
	goto bf
oQ:
	Di = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = i8 + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gN + Di
	m.StepsLeft = c - 1
	Fn505(m, 6)
	a = m.M
	c = m.StepsLeft
	aha = m.ExcPending
	if aha != 0 {
		goto c
	}
	id = Di
	goto V
oR:
	Dh = gN + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Dh
	ag9 = int32(*(*uint8)(unsafe.Add(a, uint32(Dh))))
	if ag9 == 45 {
		goto oN
	}
	goto N
mB:
	ag5 = int32(*(*uint8)(unsafe.Add(a, uint32(qX))))
	if ag5 != 36 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gM
	m.StepsLeft = c - 1
	Fn505(m, 0)
	a = m.M
	c = m.StepsLeft
	ag6 = m.ExcPending
	if ag6 != 0 {
		goto c
	}
	Dg = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = Dg
	ag7 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ag7 + Dg
	m.StepsLeft = c - 1
	Fn506(m, 123)
	a = m.M
	c = m.StepsLeft
	ag8 = m.ExcPending
	if ag8 != 0 {
		goto c
	}
	al = d
	an = f
	aj = 401
	goto f
mA:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(qX))))
	if 95 < uint32(hP) {
		goto oS
	}
	if uint32(hP) < 65 {
		goto aR
	}
	if uint32(hP) < 91 {
		goto b2
	}
	if hP != 95 {
		goto aR
	}
b2:
	Db = 0
	i8 = Db
oT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Dc = b + i8
	wo = Dc + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = wo
	*(*int32)(unsafe.Add(a, _consts[1])) = wo
	if uint32(a6) <= uint32(Dc+6) {
		h = d
		i = Db
		goto b
	}
	Dd = i8 + 1
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(wo))))
	ag1 = int32(*(*int8)(unsafe.Add(a, uint32(mk)+uint32(_consts[15]))))
	if ag1 < 0 {
		i8 = Dd
		goto oT
	}
	gN = b + Dd
	if 62 < uint32(mk) {
		goto oU
	}
	if mk != 45 {
		goto b0
	}
	De = gN + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = De
	ag2 = int32(*(*uint8)(unsafe.Add(a, uint32(De))))
	if ag2 != 62 {
		goto N
	}
	Df = gN + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Df
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(Df))))
	if 95 < uint32(ml) {
		goto oP
	}
	if uint32(ml) < 65 {
		goto N
	}
	if uint32(ml) < 91 {
		goto bf
	}
	if ml != 95 {
		goto N
	}
	goto bf
oV:
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gM
	m.StepsLeft = c - 1
	Fn505(m, 5)
	a = m.M
	c = m.StepsLeft
	ag3 = m.ExcPending
	if ag3 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn506(m, 123)
	a = m.M
	c = m.StepsLeft
	ag4 = m.ExcPending
	if ag4 != 0 {
		goto c
	}
	al = d
	an = f
	aj = 400
	goto f
oS:
	if 122 < uint32(hP) {
		goto oW
	}
	if hP == 96 {
		goto aR
	}
	goto b2
oW:
	if hP == 123 {
		goto oV
	}
	if -1 < base.I32_extend8_s(hP) {
		goto aR
	}
	goto b2
oU:
	if mk == 63 {
		goto oR
	}
	if uint32((mk+-65)&255) < 27 {
		goto oQ
	}
	goto b0
oO:
	Dn = mm + -96
	if 31 < uint32(Dn) {
		goto b1
	}
	if int32(1)<<(uint(Dn)%32)&-134217727 != 0 {
		goto N
	}
	goto b1
mC:
	ahe = *(*int32)(unsafe.Add(a, _consts[18]))
	ahf = *(*int32)(unsafe.Add(a, _consts[16]))
	qY = *(*int32)(unsafe.Add(a, uint32(ahe+ahf<<2+-4)))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	Dr = 0
	c2 = b
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bX) <= uint32(c2) {
		q4 = b
		wz = c2
		mq = Dr
		goto fp
	}
	eh = c2 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eh
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	switch qZ + -10 {
	case 0:
		kt = eh
		goto b3
	case 1, 2:
		c2 = eh
		goto D
	case 3:
		goto oX
	default:
	}
	if qZ == 36 {
		goto oY
	}
	if qZ == 92 {
		goto oZ
	}
	if qZ != 123 {
		c2 = eh
		goto D
	}
	ahg = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if ahg != 36 {
		c2 = eh
		goto D
	}
bg:
	*(*int32)(unsafe.Add(a, _consts[1])) = c2
	q4 = b
	wz = c2
	mq = Dr
fp:
	DJ = wz - q4
	*(*int32)(unsafe.Add(a, _consts[6])) = DJ
	mr = DJ - mq
	m.StepsLeft = c - 1
	i9 = Fn5415(m, mr&-8+24)
	a = m.M
	c = m.StepsLeft
	ahw = m.ExcPending
	if ahw != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i9)+12)) = mr
	DK = 0
	*(*int32)(unsafe.Add(a, uint32(i9)+8)) = DK
	*(*int64)(unsafe.Add(a, uint32(i9))) = 94489280513
	wA = i9 + 16
	if mr == DK {
		goto o0
	}
	base.MemoryCopy(m, wA, q4, mr)
o0:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(S))) = i9
	DL = 0
	*(*uint8)(unsafe.Add(a, uint32(wA+mr))) = uint8(DL)
	wB = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == DL {
		goto b4
	}
	ahx = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ahx&1 != 0 {
		goto b4
	}
	ahy = *(*int32)(unsafe.Add(a, _consts[19]))
	if ahy != 0 {
		goto b4
	}
	DM = 412
	ahz = *(*int32)(unsafe.Add(a, uint32(qY)+8))
	ahA = int32(*(*uint8)(unsafe.Add(a, uint32(qY)+12)))
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(wB+-1))))
	m.StepsLeft = c - 1
	ahB = Fn503(m, S, ahz, ahA, base.B2i32(DN == 10)|base.B2i32(DN == 13), base.B2i32(mq != 0))
	a = m.M
	c = m.StepsLeft
	ahC = m.ExcPending
	if ahC != 0 {
		goto c
	}
	if ahB == 0 {
		al = d
		an = f
		aj = DM
		goto f
	}
	ahD = *(*int32)(unsafe.Add(a, uint32(i9)+12))
	m.StepsLeft = c - 1
	ahE = Fn507(m, S, wA, ahD, 0)
	a = m.M
	c = m.StepsLeft
	ahF = m.ExcPending
	if ahF != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5416(m, i9)
	a = m.M
	c = m.StepsLeft
	ahG = m.ExcPending
	if ahG != 0 {
		goto c
	}
	if ahE != 0 {
		al = d
		an = f
		aj = DM
		goto f
	}
	aeB = S
	aeC = g
	aeD = d
	AJ = f
	aeE = 268
	goto cy
mD:
	Dp = 412
	goto mE
mF:
	Dq = Dp
	goto mG
oZ:
	if uint32(bX) <= uint32(eh) {
		c2 = eh
		goto D
	}
	ahv = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	switch ahv + -10 {
	case 0, 3:
		c2 = eh
		goto D
	default:
	}
	DI = c2 + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = DI
	c2 = DI
	goto D
oY:
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	wy = base.I32_extend8_s(DH)
	if wy < 0 {
		goto bg
	}
	if uint32((DH&-33+-65)&255) < 26 {
		goto bg
	}
	if wy == 95 {
		goto bg
	}
	if wy&255 != 123 {
		c2 = eh
		goto D
	}
	goto bg
b3:
	Dt = 0
	wp = bX - kt
	if uint32(bX) < uint32(wp) {
		goto o1
	}
	wq = wp
o2:
	hQ = Dt
	q0 = 0
o3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e1 = kt + hQ
	if wq == hQ {
		mn = wq
		goto fq
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if wr == 32 {
		goto o4
	}
	if wr != 9 {
		goto o5
	}
o4:
	ws = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = e1 + ws
	if wr == 9 {
		goto o6
	}
	Du = ws
o7:
	hQ = hQ + ws
	q0 = Du | q0
	goto o3
oX:
	ahh = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if ahh != 10 {
		kt = eh
		goto b3
	}
	Ds = c2 + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ds
	kt = Ds
	goto b3
o1:
	wq = Dt
	goto o2
fq:
	if e1 != bX {
		goto o8
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = bX - b
	ahi = *(*int32)(unsafe.Add(a, _consts[0]))
	mo = b
	q1 = ahi
o9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bX) <= uint32(mo) {
		goto pa
	}
	ahj = int32(*(*uint8)(unsafe.Add(a, uint32(mo))))
	switch ahj + -10 {
	case 0:
		goto fr
	default:
		wt = q1
	case 3:
		goto pb
	}
fs:
	mo = mo + 1
	q1 = wt
	goto o9
o5:
	mn = hQ
	goto fq
o6:
	Du = 2
	goto o7
o8:
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if uint32((Dw&223+-65)&255) < 26 {
		goto ft
	}
	Dx = base.I32_extend8_s(Dw)
	if Dx == 95 {
		goto ft
	}
	if -1 < Dx {
		c2 = e1
		goto D
	}
ft:
	q2 = *(*int32)(unsafe.Add(a, uint32(qY)+4))
	if wp-hQ <= q2 {
		c2 = e1
		goto D
	}
	ahl = *(*int32)(unsafe.Add(a, uint32(qY)))
	wu = 0
	if q2 == wu {
		wx = wu
		goto fu
	}
	wv = e1
	ww = ahl
	Dy = q2
pc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(wv))))
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(ww))))
	if Dz != DA {
		goto pd
	}
	DB = 1
	DC = Dy + -1
	if DC != 0 {
		wv = wv + DB
		ww = ww + DB
		Dy = DC
		goto pc
	}
	wx = wu
fu:
	if wx != 0 {
		c2 = e1
		goto D
	}
	q3 = int32(*(*int8)(unsafe.Add(a, uint32(kt+q2+hQ))))
	if uint32((q3+-48)&255) < 10 {
		c2 = e1
		goto D
	}
	if uint32((q3&-33+-65)&255) < 26 {
		c2 = e1
		goto D
	}
	if q3 == 95 {
		c2 = e1
		goto D
	}
	if q3 < 0 {
		c2 = e1
		goto D
	}
	if q0 == 3 {
		goto pe
	}
	mp = kt + hQ
pf:
	ahr = int32(*(*uint8)(unsafe.Add(a, uint32(mp-mn+-2))))
	if ahr != 13 {
		goto pg
	}
	ahs = int32(*(*uint8)(unsafe.Add(a, uint32(mp+(mn^-1)))))
	if ahs == 10 {
		DD = 2
		goto ph
	}
pg:
	DD = 1
ph:
	DE = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(DE)
	aht = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if aht != DE {
		goto pi
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = mn
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(base.B2i32(q0 == 1))
	DG = mp
pj:
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	ahu = *(*int32)(unsafe.Add(a, _consts[2]))
	q4 = ahu
	wz = DG
	mq = DD
	goto fp
pa:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1
	goto T
fr:
	Dv = q1 + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = Dv
	wt = Dv
	goto fs
pb:
	ahk = int32(*(*uint8)(unsafe.Add(a, uint32(mo+1))))
	if ahk == 10 {
		wt = q1
		goto fs
	}
	goto fr
pd:
	wx = Dz - DA
	goto fu
pe:
	ahm = 0
	ahn = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	aho = Fn3385(m, ahn, 8499854, ahm)
	a = m.M
	c = m.StepsLeft
	ahp = m.ExcPending
	if ahp != 0 {
		goto c
	}
	if g != 0 {
		eX = d
		eY = f
		goto E
	}
	ahq = *(*int32)(unsafe.Add(a, _consts[1]))
	mp = ahq
	goto pf
pi:
	DF = mp + (0 - mn)
	*(*int32)(unsafe.Add(a, _consts[1])) = DF
	DG = DF
	goto pj
b4:
	ahH = *(*int32)(unsafe.Add(a, _consts[6]))
	ahI = *(*int32)(unsafe.Add(a, _consts[0]))
	ms = wB
	q5 = ahI
pk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(wB+(ahH-mq)) <= uint32(ms) {
		goto T
	}
	ahJ = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	switch ahJ + -10 {
	case 0:
		goto fv
	default:
		wC = q5
	case 3:
		goto pl
	}
fw:
	ms = ms + 1
	q5 = wC
	goto pk
fv:
	DO = q5 + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = DO
	wC = DO
	goto fw
pl:
	ahK = int32(*(*uint8)(unsafe.Add(a, uint32(ms+1))))
	if ahK == 10 {
		wC = q5
		goto fw
	}
	goto fv
au:
	*(*int32)(unsafe.Add(a, _consts[6])) = gP - b
	D7 = *(*int32)(unsafe.Add(a, _consts[9]))
	if D7 == 0 {
		goto pm
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	D8 = b + D7
	*(*int32)(unsafe.Add(a, _consts[1])) = D8
	wI = D8
fx:
	Eh = wI - b
	*(*int32)(unsafe.Add(a, _consts[6])) = Eh
	m.StepsLeft = c - 1
	ah0 = Fn507(m, S, b, Eh, 34)
	a = m.M
	c = m.StepsLeft
	ah1 = m.ExcPending
	if ah1 != 0 {
		goto c
	}
	if ah0 == 0 {
		goto T
	}
	if g != 0 {
		goto pn
	}
	Ei = 268
po:
	al = d
	an = f
	aj = Ei
	goto f
b5:
	*(*int32)(unsafe.Add(a, _consts[6])) = ja + 2
	id = 1
	goto V
O:
	*(*int32)(unsafe.Add(a, _consts[1])) = gO + 1
	goto b5
pp:
	D3 = gO + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = D3
	ahV = int32(*(*uint8)(unsafe.Add(a, uint32(D3))))
	if ahV != 62 {
		goto O
	}
	D4 = gO + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = D4
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(D4))))
	if 95 < uint32(mw) {
		goto pq
	}
	if uint32(mw) < 65 {
		goto O
	}
	if uint32(mw) < 91 {
		goto b6
	}
	if mw != 95 {
		goto O
	}
b6:
	D6 = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = ja + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gO + D6
	jc = D6
	goto ar
bh:
	D2 = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = ja + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gO + D2
	jc = D2
	goto ar
pr:
	D1 = mv + -96
	if 31 < uint32(D1) {
		goto bh
	}
	if int32(1)<<(uint(D1)%32)&-134217727 != 0 {
		goto O
	}
	goto bh
ps:
	D0 = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = ja + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gO + D0
	m.StepsLeft = c - 1
	Fn505(m, 6)
	a = m.M
	c = m.StepsLeft
	ahU = m.ExcPending
	if ahU != 0 {
		goto c
	}
	id = D0
	goto V
pt:
	DZ = gO + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = DZ
	ahT = int32(*(*uint8)(unsafe.Add(a, uint32(DZ))))
	if ahT == 45 {
		goto pp
	}
	goto O
pu:
	DX = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = DX
	ahP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ahP != 36 {
		gP = DX
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gM
	m.StepsLeft = c - 1
	Fn505(m, 0)
	a = m.M
	c = m.StepsLeft
	ahQ = m.ExcPending
	if ahQ != 0 {
		goto c
	}
	DY = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = DY
	ahR = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ahR + DY
	m.StepsLeft = c - 1
	Fn506(m, 123)
	a = m.M
	c = m.StepsLeft
	ahS = m.ExcPending
	if ahS != 0 {
		goto c
	}
	al = d
	an = f
	aj = 401
	goto f
pv:
	mt = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mt
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 95 < uint32(hR) {
		goto pw
	}
	if uint32(hR) < 65 {
		gP = mt
		goto au
	}
	if uint32(hR) < 91 {
		goto b7
	}
	if hR != 95 {
		gP = mt
		goto au
	}
b7:
	DS = 0
	ja = DS
px:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	DT = b + ja
	wD = DT + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = wD
	*(*int32)(unsafe.Add(a, _consts[1])) = wD
	if uint32(a6) <= uint32(DT+6) {
		h = d
		i = DS
		goto b
	}
	DU = ja + 1
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(wD))))
	ahL = int32(*(*int8)(unsafe.Add(a, uint32(mu)+uint32(_consts[15]))))
	if ahL < 0 {
		ja = DU
		goto px
	}
	gO = b + DU
	if 62 < uint32(mu) {
		goto py
	}
	if mu != 45 {
		goto b5
	}
	DV = gO + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = DV
	ahM = int32(*(*uint8)(unsafe.Add(a, uint32(DV))))
	if ahM != 62 {
		goto O
	}
	DW = gO + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = DW
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(DW))))
	if 95 < uint32(mv) {
		goto pr
	}
	if uint32(mv) < 65 {
		goto O
	}
	if uint32(mv) < 91 {
		goto bh
	}
	if mv != 95 {
		goto O
	}
	goto bh
e1:
	DR = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = DR
	gP = DR
	goto au
my:
	if q6 == 36 {
		goto pv
	}
	if q6 == 123 {
		goto pu
	}
	goto e1
pz:
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gM
	m.StepsLeft = c - 1
	Fn505(m, 5)
	a = m.M
	c = m.StepsLeft
	ahN = m.ExcPending
	if ahN != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn506(m, 123)
	a = m.M
	c = m.StepsLeft
	ahO = m.ExcPending
	if ahO != 0 {
		goto c
	}
	al = d
	an = f
	aj = 400
	goto f
pw:
	if 122 < uint32(hR) {
		goto pA
	}
	if hR == 96 {
		gP = mt
		goto au
	}
	goto b7
pA:
	if hR == 123 {
		goto pz
	}
	if -1 < base.I32_extend8_s(hR) {
		gP = mt
		goto au
	}
	goto b7
py:
	if mu == 63 {
		goto pt
	}
	if uint32((mu+-65)&255) < 27 {
		goto ps
	}
	goto b5
pq:
	D5 = mw + -96
	if 31 < uint32(D5) {
		goto b6
	}
	if int32(1)<<(uint(D5)%32)&-134217727 != 0 {
		goto O
	}
	goto b6
pm:
	if uint32(gP) <= uint32(bX) {
		goto pB
	}
	m.StepsLeft = c - 1
	ahW = Fn502(m)
	a = m.M
	c = m.StepsLeft
	ahX = m.ExcPending
	if ahX != 0 {
		goto c
	}
	if ahW != 0 {
		goto pC
	}
	D9 = 0
pD:
	if g != 0 {
		goto pE
	}
	Ea = 0
pF:
	al = d
	an = f
	aj = Ea
	goto f
pB:
	if uint32(bX) <= uint32(gP) {
		Eb = ds
		goto fy
	}
	ahY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ahY&255 != 92 {
		Eb = b
		goto fy
	}
	Ec = 0
	Ed = b
pG:
	wE = gP
	wF = Ec
	Ee = Ed
fz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch wF {
	case 0:
		goto pH
	default:
	}
	e2 = wE
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bX) <= uint32(e2) {
		wI = e2
		goto fx
	}
	gs = e2 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gs
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	switch wG + -34 {
	case 0:
		goto aW
	case 1:
		e2 = gs
		goto aV
	case 2:
		goto pI
	default:
	}
	if wG == 92 {
		goto pJ
	}
	if wG != 123 {
		e2 = gs
		goto aV
	}
	ahZ = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	if ahZ != 36 {
		e2 = gs
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, _consts[1])) = e2
	wI = e2
	goto fx
pC:
	D9 = 412
	goto pD
pE:
	Ea = D9
	goto pF
fy:
	Ec = 1
	Ed = Eb
	goto pG
pH:
	Ef = Ee + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ef
	wE = Ef
	wF = 1
	goto fz
pK:
	wE = gs
	wF = 0
	Ee = e2
	goto fz
pJ:
	if uint32(bX) <= uint32(gs) {
		e2 = gs
		goto aV
	}
	goto pK
pI:
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	wH = base.I32_extend8_s(Eg)
	if wH < 0 {
		goto aW
	}
	if uint32((Eg&-33+-65)&255) < 26 {
		goto aW
	}
	if wH == 95 {
		goto aW
	}
	if wH&255 != 123 {
		e2 = gs
		goto aV
	}
	goto aW
pn:
	Ei = 412
	goto po
pL:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	EA = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = EA
	*(*int32)(unsafe.Add(a, _consts[1])) = b + EA
	al = d
	an = f
	aj = Ej
	goto f
pM:
	Ez = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = jb + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gQ + Ez
	m.StepsLeft = c - 1
	Fn505(m, 6)
	a = m.M
	c = m.StepsLeft
	aic = m.ExcPending
	if aic != 0 {
		goto c
	}
	id = Ez
	goto V
pN:
	Ev = gQ + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ev
	aib = int32(*(*uint8)(unsafe.Add(a, uint32(Ev))))
	if aib != 62 {
		goto M
	}
	Ew = gQ + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Ew
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(Ew))))
	if 95 < uint32(mA) {
		goto pO
	}
	if uint32(mA) < 65 {
		goto M
	}
	if uint32(mA) < 91 {
		goto b8
	}
	if mA != 95 {
		goto M
	}
b8:
	Ey = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = jb + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gQ + Ey
	jc = Ey
	goto ar
mw:
	Et = mz + -96
	if 31 < uint32(Et) {
		goto bK
	}
	if int32(1)<<(uint(Et)%32)&-134217727 != 0 {
		goto M
	}
	goto bK
pP:
	Es = gQ + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Es
	aia = int32(*(*uint8)(unsafe.Add(a, uint32(Es))))
	if aia == 45 {
		goto pN
	}
	goto M
pQ:
	Eq = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Eq
	ah6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ah6 != 36 {
		gR = Eq
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gM
	m.StepsLeft = c - 1
	Fn505(m, 0)
	a = m.M
	c = m.StepsLeft
	ah7 = m.ExcPending
	if ah7 != 0 {
		goto c
	}
	Er = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = Er
	ah8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ah8 + Er
	m.StepsLeft = c - 1
	Fn506(m, 123)
	a = m.M
	c = m.StepsLeft
	ah9 = m.ExcPending
	if ah9 != 0 {
		goto c
	}
	al = d
	an = f
	aj = 401
	goto f
pR:
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gM
	m.StepsLeft = c - 1
	Fn505(m, 5)
	a = m.M
	c = m.StepsLeft
	ah4 = m.ExcPending
	if ah4 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn506(m, 123)
	a = m.M
	c = m.StepsLeft
	ah5 = m.ExcPending
	if ah5 != 0 {
		goto c
	}
	al = d
	an = f
	aj = 400
	goto f
mt:
	if 122 < uint32(hS) {
		goto pS
	}
	if hS == 96 {
		gR = mx
		goto aq
	}
	goto bJ
e0:
	Ek = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ek
	gR = Ek
	goto aq
ms:
	Ej = 96
	if q7 == Ej {
		goto pL
	}
	if q7 == 123 {
		goto pQ
	}
	goto e0
pS:
	if hS == 123 {
		goto pR
	}
	if -1 < base.I32_extend8_s(hS) {
		gR = mx
		goto aq
	}
	goto bJ
mv:
	if my == 63 {
		goto pP
	}
	if uint32((my+-65)&255) < 27 {
		goto pM
	}
	goto bI
pO:
	Ex = mA + -96
	if 31 < uint32(Ex) {
		goto b8
	}
	if int32(1)<<(uint(Ex)%32)&-134217727 != 0 {
		goto M
	}
	goto b8
mm:
	if uint32(bX) <= uint32(gR) {
		ED = do
		goto fA
	}
	aig = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aig&255 != 92 {
		ED = b
		goto fA
	}
	EE = 0
	EF = b
pT:
	q8 = gR
	wK = EE
	EG = EF
fB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch wK {
	case 0:
		goto pU
	default:
	}
	ku = q8
	q9 = q8 - b
pV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bX) <= uint32(ku) {
		goto fC
	}
	kv = ku + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = kv
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	switch wL + -92 {
	case 0:
		goto pW
	case 1, 2, 3:
		goto bi
	case 4:
		goto av
	default:
	}
	if wL == 36 {
		goto pX
	}
	if wL == 123 {
		goto pY
	}
bi:
	ku = kv
	q9 = q9 + 1
	goto pV
mn:
	EB = 412
	goto mo
mp:
	EC = EB
	goto mq
fA:
	EE = 1
	EF = ED
	goto pT
pU:
	EH = EG + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = EH
	q8 = EH
	wK = 1
	goto fB
pZ:
	q8 = kv
	wK = 0
	EG = ku
	goto fB
fC:
	*(*int32)(unsafe.Add(a, _consts[6])) = q9
	m.StepsLeft = c - 1
	aii = Fn507(m, S, b, q9, 96)
	a = m.M
	c = m.StepsLeft
	aij = m.ExcPending
	if aij != 0 {
		goto c
	}
	if aii == 0 {
		goto T
	}
	if g != 0 {
		goto p0
	}
	EJ = 268
p1:
	al = d
	an = f
	aj = EJ
	goto f
av:
	*(*int32)(unsafe.Add(a, _consts[1])) = ku
	goto fC
pY:
	aih = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	if aih != 36 {
		goto bi
	}
	goto av
pW:
	if uint32(kv) < uint32(bX) {
		goto pZ
	}
	goto bi
pX:
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	wM = base.I32_extend8_s(EI)
	if wM < 0 {
		goto av
	}
	if uint32((EI&-33+-65)&255) < 26 {
		goto av
	}
	if wM == 95 {
		goto av
	}
	if wM&255 != 123 {
		goto bi
	}
	goto av
p0:
	EJ = 412
	goto p1
mk:
	if 63 < uint32(e3) {
		goto p2
	}
	if 45 < uint32(e3) {
		goto p3
	}
	if e3 == 45 {
		goto p4
	}
	if e3 != 35 {
		goto P
	}
	E0 = b
p5:
	wU = E0 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wU
	E1 = wU - b
	*(*int32)(unsafe.Add(a, _consts[6])) = E1
	mG = wU
	wV = E1
p6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bX) <= uint32(mG) {
		goto fD
	}
	wW = mG + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wW
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	if E2 == 63 {
		goto p7
	}
	switch E2 + -10 {
	case 0, 3:
		goto fE
	default:
	}
p8:
	mG = wW
	wV = wV + 1
	goto p6
P:
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	EZ = 11164580
	m.StepsLeft = c - 1
	aiO = Fn93(m, EZ)
	a = m.M
	c = m.StepsLeft
	aiP = *(*int32)(unsafe.Add(a, uint32(aiO)))
	*(*int32)(unsafe.Add(a, _consts[3])) = aiP
	m.StepsLeft = c - 1
	Fn94(m, EZ)
	a = m.M
	c = m.StepsLeft
	goto aC
p9:
	rb = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = rb
	*(*int32)(unsafe.Add(a, _consts[1])) = rb
	aiu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aiu != 42 {
		goto qa
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 12 < uint32(rc) {
		goto qb
	}
	if uint32((rc+-9)&255) < 2 {
		goto b9
	}
qc:
	*(*int32)(unsafe.Add(a, _consts[1])) = rb
qa:
	mC = rb
fF:
	re = mC - b
	*(*int32)(unsafe.Add(a, _consts[6])) = re
	aiv = base.B2i32(uint32(re) < 3)
	if uint32(re) < 3 {
		rf = bX
		wP = mC
		goto fG
	}
	mD = *(*int32)(unsafe.Add(a, _consts[11]))
	if mD == 0 {
		rf = bX
		wP = mC
		goto fG
	}
	aiw = int32(*(*uint8)(unsafe.Add(a, uint32(mD)+4)))
	if aiw&64 != 0 {
		goto fH
	}
	aix = *(*int32)(unsafe.Add(a, uint32(mD)))
	EU = aix + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = EU
	if EU != 0 {
		goto fH
	}
	m.StepsLeft = c - 1
	Fn5416(m, mD)
	a = m.M
	c = m.StepsLeft
	aiy = m.ExcPending
	if aiy != 0 {
		goto c
	}
fH:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	aiz = *(*int32)(unsafe.Add(a, _consts[1]))
	aiA = *(*int32)(unsafe.Add(a, _consts[4]))
	rf = aiA
	wP = aiz
fG:
	jd = wP
fI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(rf) <= uint32(jd) {
		wQ = jd
		goto qd
	}
	rg = jd + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = rg
	aiB = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	if aiB != 42 {
		jd = rg
		goto fI
	}
	aiC = int32(*(*uint8)(unsafe.Add(a, uint32(rg))))
	if aiC != 47 {
		jd = rg
		goto fI
	}
	wQ = jd + 1
qd:
	if uint32(rf) <= uint32(wQ) {
		goto qe
	}
	EV = wQ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = EV
	wR = EV
qf:
	wS = *(*int32)(unsafe.Add(a, _consts[2]))
	kx = wR - wS
	*(*int32)(unsafe.Add(a, _consts[6])) = kx
	aiJ = *(*int32)(unsafe.Add(a, _consts[0]))
	mE = wS
	rh = aiJ
qg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(wR) <= uint32(mE) {
		goto qh
	}
	aiK = int32(*(*uint8)(unsafe.Add(a, uint32(mE))))
	switch aiK + -10 {
	case 0:
		goto fJ
	default:
		wT = rh
	case 3:
		goto qi
	}
fK:
	mE = mE + 1
	rh = wT
	goto qg
p4:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	ait = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ait != 62 {
		goto P
	}
	ES = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = ES
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ES
	al = d
	an = f
	aj = 389
	goto f
qj:
	EQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = EQ
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ER == 42 {
		goto p9
	}
	if ER == 47 {
		E0 = EQ
		goto p5
	}
	goto P
p2:
	if 95 < uint32(e3) {
		goto qk
	}
	if e3 == 64 {
		goto P
	}
	if uint32(e3) < 91 {
		goto bj
	}
	if e3 == 95 {
		goto bj
	}
	goto P
p3:
	if e3 == 47 {
		goto qj
	}
	if e3 != 63 {
		goto P
	}
	EM = b + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = EM
	*(*int32)(unsafe.Add(a, _consts[1])) = EM
	ain = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ain != 45 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	aio = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aio != 62 {
		goto P
	}
	EN = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = EN
	*(*int32)(unsafe.Add(a, _consts[1])) = b + EN
	al = d
	an = f
	aj = 390
	goto f
bj:
	ra = 1
ql:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wO = b + ra
	*(*int32)(unsafe.Add(a, _consts[1])) = wO
	if uint32(a6) <= uint32(wO+1) {
		h = d
		i = 0
		goto b
	}
	aip = int32(*(*uint8)(unsafe.Add(a, uint32(wO))))
	aiq = int32(*(*int8)(unsafe.Add(a, uint32(aip)+uint32(_consts[14]))))
	if aiq < 0 {
		ra = ra + 1
		goto ql
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = ra + 0
	EP = 11164580
	m.StepsLeft = c - 1
	air = Fn93(m, EP)
	a = m.M
	c = m.StepsLeft
	ais = *(*int32)(unsafe.Add(a, uint32(air)))
	*(*int32)(unsafe.Add(a, _consts[3])) = ais
	m.StepsLeft = c - 1
	Fn94(m, EP)
	a = m.M
	c = m.StepsLeft
	uG = S
	uH = g
	uI = d
	uJ = f
	goto a4
qk:
	EO = e3 + -96
	if 31 < uint32(EO) {
		goto bj
	}
	if int32(1)<<(uint(EO)%32)&-134217727 != 0 {
		goto P
	}
	goto bj
b9:
	kw = EK
qm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kw
	ET = kw + 1
	if uint32(a6) <= uint32(ET) {
		h = d
		i = wN
		goto b
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	if 12 < uint32(rd) {
		goto qn
	}
	if 1 < uint32((rd+-9)&255) {
		mC = kw
		goto fF
	}
fL:
	kw = ET
	goto qm
qb:
	if rc == 32 {
		goto b9
	}
	if rc != 13 {
		goto qc
	}
	goto b9
qn:
	if rd == 13 {
		goto fL
	}
	if rd != 32 {
		mC = kw
		goto fF
	}
	goto fL
qe:
	aiD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d))) = aiD
	aiE = 0
	aiF = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	aiG = Fn3405(m, aiF, aiE, 8513534, d)
	a = m.M
	c = m.StepsLeft
	aiH = m.ExcPending
	if aiH != 0 {
		goto c
	}
	if g != 0 {
		eX = d
		eY = f
		goto E
	}
	aiI = *(*int32)(unsafe.Add(a, _consts[1]))
	wR = aiI
	goto qf
qh:
	if uint32(re) < 3 {
		u3 = S
		ql = g
		qm = d
		qn = f
		u4 = dn
		u5 = do
		u6 = T
		u7 = U
		u8 = hE
		u9 = n
		va = dp
		vb = dq
		vc = dr
		vd = ds
		ve = dz
		vf = s
		vg = o
		goto a3
	}
	m.StepsLeft = c - 1
	mF = Fn5415(m, kx&-8+24)
	a = m.M
	c = m.StepsLeft
	aiM = m.ExcPending
	if aiM != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(mF)+12)) = kx
	EX = 0
	*(*int32)(unsafe.Add(a, uint32(mF)+8)) = EX
	*(*int64)(unsafe.Add(a, uint32(mF))) = 94489280513
	EY = mF + 16
	if kx == EX {
		goto qo
	}
	base.MemoryCopy(m, EY, wS, kx)
qo:
	*(*int32)(unsafe.Add(a, _consts[11])) = mF
	aiN = 0
	*(*uint8)(unsafe.Add(a, uint32(EY+kx))) = uint8(aiN)
	ace = S
	zZ = g
	z0 = d
	z1 = f
	acf = dn
	acg = do
	ach = T
	aci = U
	acj = hE
	ack = n
	acl = dp
	acm = dq
	acn = dr
	aco = ds
	acp = dz
	acq = s
	acr = o
	goto cT
fJ:
	EW = rh + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = EW
	wT = EW
	goto fK
qi:
	aiL = int32(*(*uint8)(unsafe.Add(a, uint32(mE+1))))
	if aiL == 10 {
		wT = rh
		goto fK
	}
	goto fJ
fD:
	*(*int32)(unsafe.Add(a, _consts[6])) = wV
	u3 = S
	ql = g
	qm = d
	qn = f
	u4 = dn
	u5 = do
	u6 = T
	u7 = U
	u8 = hE
	u9 = n
	va = dp
	vb = dq
	vc = dr
	vd = ds
	ve = dz
	vf = s
	vg = o
	goto a3
qp:
	*(*int32)(unsafe.Add(a, _consts[1])) = mG
	goto fD
fE:
	goto qp
p7:
	aiQ = int32(*(*uint8)(unsafe.Add(a, uint32(wW))))
	if aiQ == 62 {
		goto fE
	}
	goto p8
qq:
	ax = 82
	aw = rs
	ay = mQ
	goto i
qr:
	ax = 96
	aw = rn
	ay = mL
	goto i
qs:
	ax = 95
	aw = rq
	ay = mO
	goto i
qt:
	ax = 93
	aw = rr
	ay = mP
	goto i
qu:
	ax = 87
	aw = rp
	ay = mN
	goto i
qv:
	if Hq == 92 {
		goto qq
	}
	ab6 = g
	ab7 = d
	ab8 = f
	ab9 = mQ
	goto cU
qw:
	ax = 81
	aw = rk
	ay = mI
	goto i
qx:
	ax = 75
	aw = ro
	ay = mM
	goto i
qy:
	ax = 74
	aw = rj
	ay = mH
	goto i
eZ:
	Hf = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Hf
	*(*int32)(unsafe.Add(a, _consts[1])) = Hf
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Hg&223 != 82 {
		e = Hg
		goto a
	}
	Hh = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Hh
	*(*int32)(unsafe.Add(a, _consts[1])) = Hh
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Hi&223 != 65 {
		e = Hi
		goto a
	}
	Hj = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Hj
	*(*int32)(unsafe.Add(a, _consts[1])) = Hj
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Hk&223 != 73 {
		e = Hk
		goto a
	}
	Hl = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Hl
	*(*int32)(unsafe.Add(a, _consts[1])) = Hl
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Hm&223 != 84 {
		e = Hm
		goto a
	}
	Hn = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Hn
	*(*int32)(unsafe.Add(a, _consts[1])) = Hn
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Ho != 95 {
		e = Ho
		goto a
	}
	Hp = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = Hp
	*(*int32)(unsafe.Add(a, _consts[1])) = Hp
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rs != 95 {
		e = rs
		goto a
	}
	mQ = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = mQ
	*(*int32)(unsafe.Add(a, _consts[1])) = mQ
	Hq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ai0 = int32(*(*int8)(unsafe.Add(a, uint32(Hq)+uint32(_consts[5]))))
	if 0 <= ai0 {
		goto qv
	}
	au = rs
	av = mQ
	goto h
eY:
	GW = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = GW
	*(*int32)(unsafe.Add(a, _consts[1])) = GW
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if GX&223 != 82 {
		e = GX
		goto a
	}
	GY = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = GY
	*(*int32)(unsafe.Add(a, _consts[1])) = GY
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if GZ&223 != 79 {
		e = GZ
		goto a
	}
	G1 = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = G1
	*(*int32)(unsafe.Add(a, _consts[1])) = G1
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if G2&223 != 80 {
		e = G2
		goto a
	}
	G3 = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = G3
	*(*int32)(unsafe.Add(a, _consts[1])) = G3
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if G4&223 != 69 {
		e = G4
		goto a
	}
	G5 = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = G5
	*(*int32)(unsafe.Add(a, _consts[1])) = G5
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if G6&223 != 82 {
		e = G6
		goto a
	}
	G7 = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = G7
	*(*int32)(unsafe.Add(a, _consts[1])) = G7
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if G8&223 != 84 {
		e = G8
		goto a
	}
	G9 = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = G9
	*(*int32)(unsafe.Add(a, _consts[1])) = G9
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Ha&223 != 89 {
		e = Ha
		goto a
	}
	Hb = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = Hb
	*(*int32)(unsafe.Add(a, _consts[1])) = Hb
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Hc != 95 {
		e = Hc
		goto a
	}
	Hd = b + 11
	*(*int32)(unsafe.Add(a, _consts[12])) = Hd
	*(*int32)(unsafe.Add(a, _consts[1])) = Hd
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if rr != 95 {
		e = rr
		goto a
	}
	mP = b + 12
	*(*int32)(unsafe.Add(a, _consts[12])) = mP
	*(*int32)(unsafe.Add(a, _consts[1])) = mP
	He = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aiZ = int32(*(*int8)(unsafe.Add(a, uint32(He)+uint32(_consts[5]))))
	if aiZ < 0 {
		au = rr
		av = mP
		goto h
	}
	if He == 92 {
		goto qt
	}
	YR = g
	YS = d
	YT = f
	zR = b
	YU = mP
	goto dy
eX:
	GC = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = GC
	*(*int32)(unsafe.Add(a, _consts[1])) = GC
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if GD&223 != 65 {
		e = GD
		goto a
	}
	GE = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = GE
	*(*int32)(unsafe.Add(a, _consts[1])) = GE
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if GF&223 != 77 {
		e = GF
		goto a
	}
	GG = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = GG
	*(*int32)(unsafe.Add(a, _consts[1])) = GG
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if GH&223 != 69 {
		e = GH
		goto a
	}
	GI = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = GI
	*(*int32)(unsafe.Add(a, _consts[1])) = GI
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if GJ&223 != 83 {
		e = GJ
		goto a
	}
	GK = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = GK
	*(*int32)(unsafe.Add(a, _consts[1])) = GK
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if GL&223 != 80 {
		e = GL
		goto a
	}
	GM = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = GM
	*(*int32)(unsafe.Add(a, _consts[1])) = GM
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if GN&223 != 65 {
		e = GN
		goto a
	}
	GO = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = GO
	*(*int32)(unsafe.Add(a, _consts[1])) = GO
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if GP&223 != 67 {
		e = GP
		goto a
	}
	GQ = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = GQ
	*(*int32)(unsafe.Add(a, _consts[1])) = GQ
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if GR&223 != 69 {
		e = GR
		goto a
	}
	GS = b + 11
	*(*int32)(unsafe.Add(a, _consts[12])) = GS
	*(*int32)(unsafe.Add(a, _consts[1])) = GS
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if GT != 95 {
		e = GT
		goto a
	}
	GU = b + 12
	*(*int32)(unsafe.Add(a, _consts[12])) = GU
	*(*int32)(unsafe.Add(a, _consts[1])) = GU
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if rq != 95 {
		e = rq
		goto a
	}
	mO = b + 13
	*(*int32)(unsafe.Add(a, _consts[12])) = mO
	*(*int32)(unsafe.Add(a, _consts[1])) = mO
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aiY = int32(*(*int8)(unsafe.Add(a, uint32(GV)+uint32(_consts[5]))))
	if aiY < 0 {
		au = rq
		av = mO
		goto h
	}
	if GV == 92 {
		goto qs
	}
	VO = g
	VP = d
	VQ = f
	VR = mO
	goto d9
eW:
	Go = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Go
	*(*int32)(unsafe.Add(a, _consts[1])) = Go
	Gp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Gp&223 != 69 {
		e = Gp
		goto a
	}
	Gq = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Gq
	*(*int32)(unsafe.Add(a, _consts[1])) = Gq
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Gr&223 != 84 {
		e = Gr
		goto a
	}
	Gs = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Gs
	*(*int32)(unsafe.Add(a, _consts[1])) = Gs
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Gt&223 != 72 {
		e = Gt
		goto a
	}
	Gu = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Gu
	*(*int32)(unsafe.Add(a, _consts[1])) = Gu
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Gv&223 != 79 {
		e = Gv
		goto a
	}
	Gw = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Gw
	*(*int32)(unsafe.Add(a, _consts[1])) = Gw
	Gx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Gx&223 != 68 {
		e = Gx
		goto a
	}
	Gy = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = Gy
	*(*int32)(unsafe.Add(a, _consts[1])) = Gy
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Gz != 95 {
		e = Gz
		goto a
	}
	GA = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = GA
	*(*int32)(unsafe.Add(a, _consts[1])) = GA
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if rp != 95 {
		e = rp
		goto a
	}
	mN = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = mN
	*(*int32)(unsafe.Add(a, _consts[1])) = mN
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aiX = int32(*(*int8)(unsafe.Add(a, uint32(GB)+uint32(_consts[5]))))
	if aiX < 0 {
		au = rp
		av = mN
		goto h
	}
	if GB == 92 {
		goto qu
	}
	YM = g
	YN = d
	YO = f
	YP = mN
	goto dz
eV:
	Ge = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Ge
	*(*int32)(unsafe.Add(a, _consts[1])) = Ge
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Gf&223 != 73 {
		e = Gf
		goto a
	}
	Gg = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Gg
	*(*int32)(unsafe.Add(a, _consts[1])) = Gg
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Gh&223 != 78 {
		e = Gh
		goto a
	}
	Gi = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Gi
	*(*int32)(unsafe.Add(a, _consts[1])) = Gi
	Gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Gj&223 != 69 {
		e = Gj
		goto a
	}
	Gk = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Gk
	*(*int32)(unsafe.Add(a, _consts[1])) = Gk
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Gl != 95 {
		e = Gl
		goto a
	}
	Gm = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Gm
	*(*int32)(unsafe.Add(a, _consts[1])) = Gm
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ro != 95 {
		e = ro
		goto a
	}
	mM = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = mM
	*(*int32)(unsafe.Add(a, _consts[1])) = mM
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aiW = int32(*(*int8)(unsafe.Add(a, uint32(Gn)+uint32(_consts[5]))))
	if aiW < 0 {
		au = ro
		av = mM
		goto h
	}
	if Gn == 92 {
		goto qx
	}
	YH = g
	YI = d
	YJ = f
	YK = mM
	goto dA
eU:
	FQ = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = FQ
	*(*int32)(unsafe.Add(a, _consts[1])) = FQ
	FR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if FR&223 != 65 {
		e = FR
		goto a
	}
	FS = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = FS
	*(*int32)(unsafe.Add(a, _consts[1])) = FS
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if FT&223 != 76 {
		e = FT
		goto a
	}
	FU = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = FU
	*(*int32)(unsafe.Add(a, _consts[1])) = FU
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if FV&223 != 84 {
		e = FV
		goto a
	}
	FW = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = FW
	*(*int32)(unsafe.Add(a, _consts[1])) = FW
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if FX != 95 {
		e = FX
		goto a
	}
	FY = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = FY
	*(*int32)(unsafe.Add(a, _consts[1])) = FY
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if FZ&223 != 67 {
		e = FZ
		goto a
	}
	F0 = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = F0
	*(*int32)(unsafe.Add(a, _consts[1])) = F0
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F1&223 != 79 {
		e = F1
		goto a
	}
	F2 = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = F2
	*(*int32)(unsafe.Add(a, _consts[1])) = F2
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if F3&223 != 77 {
		e = F3
		goto a
	}
	F4 = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = F4
	*(*int32)(unsafe.Add(a, _consts[1])) = F4
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if F5&223 != 80 {
		e = F5
		goto a
	}
	F6 = b + 11
	*(*int32)(unsafe.Add(a, _consts[12])) = F6
	*(*int32)(unsafe.Add(a, _consts[1])) = F6
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if F7&223 != 73 {
		e = F7
		goto a
	}
	F8 = b + 12
	*(*int32)(unsafe.Add(a, _consts[12])) = F8
	*(*int32)(unsafe.Add(a, _consts[1])) = F8
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if F9&223 != 76 {
		e = F9
		goto a
	}
	Ga = b + 13
	*(*int32)(unsafe.Add(a, _consts[12])) = Ga
	*(*int32)(unsafe.Add(a, _consts[1])) = Ga
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if Gb&223 != 69 {
		e = Gb
		goto a
	}
	Gc = b + 14
	*(*int32)(unsafe.Add(a, _consts[12])) = Gc
	*(*int32)(unsafe.Add(a, _consts[1])) = Gc
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if rn&223 != 82 {
		e = rn
		goto a
	}
	mL = b + 15
	*(*int32)(unsafe.Add(a, _consts[12])) = mL
	*(*int32)(unsafe.Add(a, _consts[1])) = mL
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aiV = int32(*(*int8)(unsafe.Add(a, uint32(Gd)+uint32(_consts[5]))))
	if aiV < 0 {
		au = rn
		av = mL
		goto h
	}
	if Gd == 92 {
		goto qr
	}
	YC = g
	YD = d
	YE = f
	YF = mL
	goto dB
fM:
	Fz = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Fz
	*(*int32)(unsafe.Add(a, _consts[1])) = Fz
	FA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if FA&223 != 78 {
		e = FA
		goto a
	}
	FB = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = FB
	*(*int32)(unsafe.Add(a, _consts[1])) = FB
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if FC&223 != 67 {
		e = FC
		goto a
	}
	FD = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = FD
	*(*int32)(unsafe.Add(a, _consts[1])) = FD
	FE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if FE&223 != 84 {
		e = FE
		goto a
	}
	FF = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = FF
	*(*int32)(unsafe.Add(a, _consts[1])) = FF
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if FG&223 != 73 {
		e = FG
		goto a
	}
	FH = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = FH
	*(*int32)(unsafe.Add(a, _consts[1])) = FH
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if FI&223 != 79 {
		e = FI
		goto a
	}
	FJ = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = FJ
	*(*int32)(unsafe.Add(a, _consts[1])) = FJ
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if FK&223 != 78 {
		e = FK
		goto a
	}
	FL = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = FL
	*(*int32)(unsafe.Add(a, _consts[1])) = FL
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if FM != 95 {
		e = FM
		goto a
	}
	FN = b + 11
	*(*int32)(unsafe.Add(a, _consts[12])) = FN
	*(*int32)(unsafe.Add(a, _consts[1])) = FN
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if rm != 95 {
		e = rm
		goto a
	}
	mK = b + 12
	*(*int32)(unsafe.Add(a, _consts[12])) = mK
	*(*int32)(unsafe.Add(a, _consts[1])) = mK
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aiU = int32(*(*int8)(unsafe.Add(a, uint32(FO)+uint32(_consts[5]))))
	if aiU < 0 {
		au = rm
		av = mK
		goto h
	}
	FP = 92
	if FO == FP {
		ax = FP
		aw = rm
		ay = mK
		goto i
	}
	Yy = g
	Yz = d
	YA = f
	zQ = b
	YB = mK
	goto dC
qz:
	if gS != 117 {
		e = gS
		goto a
	}
	goto fM
eS:
	Fr = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Fr
	*(*int32)(unsafe.Add(a, _consts[1])) = Fr
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Fs&223 != 73 {
		e = Fs
		goto a
	}
	Ft = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Ft
	*(*int32)(unsafe.Add(a, _consts[1])) = Ft
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Fu&223 != 82 {
		e = Fu
		goto a
	}
	Fv = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Fv
	*(*int32)(unsafe.Add(a, _consts[1])) = Fv
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Fw != 95 {
		e = Fw
		goto a
	}
	Fx = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Fx
	*(*int32)(unsafe.Add(a, _consts[1])) = Fx
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if rl != 95 {
		e = rl
		goto a
	}
	mJ = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = mJ
	*(*int32)(unsafe.Add(a, _consts[1])) = mJ
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aiT = int32(*(*int8)(unsafe.Add(a, uint32(Fy)+uint32(_consts[5]))))
	if aiT < 0 {
		au = rl
		av = mJ
		goto h
	}
	if Fy != 92 {
		abz = g
		abA = d
		abB = f
		abC = mJ
		goto c1
	}
	ax = 67
	aw = rl
	ay = mJ
	goto i
eR:
	Ff = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Ff
	*(*int32)(unsafe.Add(a, _consts[1])) = Ff
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Fg&223 != 76 {
		e = Fg
		goto a
	}
	Fh = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Fh
	*(*int32)(unsafe.Add(a, _consts[1])) = Fh
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Fi&223 != 65 {
		e = Fi
		goto a
	}
	Fj = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Fj
	*(*int32)(unsafe.Add(a, _consts[1])) = Fj
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Fk&223 != 83 {
		e = Fk
		goto a
	}
	Fl = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Fl
	*(*int32)(unsafe.Add(a, _consts[1])) = Fl
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Fm&223 != 83 {
		e = Fm
		goto a
	}
	Fn = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Fn
	*(*int32)(unsafe.Add(a, _consts[1])) = Fn
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Fo != 95 {
		e = Fo
		goto a
	}
	Fp = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = Fp
	*(*int32)(unsafe.Add(a, _consts[1])) = Fp
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rk != 95 {
		e = rk
		goto a
	}
	mI = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = mI
	*(*int32)(unsafe.Add(a, _consts[1])) = mI
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aiS = int32(*(*int8)(unsafe.Add(a, uint32(Fq)+uint32(_consts[5]))))
	if aiS < 0 {
		au = rk
		av = mI
		goto h
	}
	if Fq == 92 {
		goto qw
	}
	Yt = g
	Yu = d
	Yv = f
	Yw = mI
	goto dD
eT:
	E6 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = E6
	*(*int32)(unsafe.Add(a, _consts[1])) = E6
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 85 < uint32(gS) {
		goto qA
	}
	if gS == 73 {
		goto fN
	}
	if gS == 85 {
		goto fM
	}
	e = gS
	goto a
fN:
	E7 = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = E7
	*(*int32)(unsafe.Add(a, _consts[1])) = E7
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E8&223 != 76 {
		e = E8
		goto a
	}
	E9 = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = E9
	*(*int32)(unsafe.Add(a, _consts[1])) = E9
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Fa&223 != 69 {
		e = Fa
		goto a
	}
	Fb = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Fb
	*(*int32)(unsafe.Add(a, _consts[1])) = Fb
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Fc != 95 {
		e = Fc
		goto a
	}
	Fd = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Fd
	*(*int32)(unsafe.Add(a, _consts[1])) = Fd
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if rj != 95 {
		e = rj
		goto a
	}
	mH = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = mH
	*(*int32)(unsafe.Add(a, _consts[1])) = mH
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aiR = int32(*(*int8)(unsafe.Add(a, uint32(Fe)+uint32(_consts[5]))))
	if aiR < 0 {
		au = rj
		av = mH
		goto h
	}
	if Fe == 92 {
		goto qy
	}
	XO = g
	XP = d
	XQ = f
	XR = mH
	goto dL
qA:
	if 105 < uint32(gS) {
		goto qz
	}
	if gS != 105 {
		e = gS
		goto a
	}
	goto fN
qB:
	wY = 2
	wZ = Hz
	goto eP
qC:
	wY = 1
	wZ = 50
	goto eP
l9:
	if 46 < uint32(gt) {
		goto qD
	}
	if gt != 35 {
		pw = g
		px = d
		py = f
		pz = gT
		goto aK
	}
	goto qC
ma:
	Hy = 50
	if gt == 13 {
		wX = Hy
		goto eO
	}
	if gt != 32 {
		pw = g
		px = d
		py = f
		pz = gT
		goto aK
	}
	wX = Hy
	goto eO
qD:
	Hz = 50
	if gt == 47 {
		goto qB
	}
	if gt == 92 {
		ax = Hz
		aw = mR
		ay = gT
		goto i
	}
	pw = g
	px = d
	py = f
	pz = gT
	goto aK
A:
	E = dO
	t = dP
	k = dQ
	u = dR
	F = dS
	rt = 0
	aB = dT
	e4 = dU
	G = dV
	H = dW
	I = dX
	je = dY
	J = dZ
	K = d0
	L = d1
	N = d2
	O = d3
	P = d4
	Q = d5
	R = d6
	goto bH
s:
	aja = *(*int32)(unsafe.Add(a, _consts[4]))
	jv = ct + 1
qE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jv
	if uint32(aja+32) <= uint32(jv+1) {
		c0 = b0
		goto v
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	if 10 < uint32(rX) {
		goto qF
	}
	if rX == 0 {
		V = b2
		r = b3
		p = b0
		q = b4
		W = b5
		v = b6
		X = b7
		Y = b8
		Z = b9
		aa = ca
		ab = cb
		ac = cc
		ad = cd
		ae = ce
		af = cf
		ag = cg
		ah = ch
		goto e
	}
	if rX == 10 {
		dO = b2
		dP = b3
		dQ = b0
		dR = b4
		dS = b5
		dT = co
		dU = b6
		dV = b7
		dW = b8
		dX = b9
		dY = jv
		dZ = ca
		d0 = cb
		d1 = cc
		d2 = cd
		d3 = ce
		d4 = cf
		d5 = cg
		d6 = ch
		goto A
	}
qG:
	jv = jv + 1
	goto qE
qH:
	if mV != 13 {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = c8
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
	dO = E
	dP = t
	dQ = k
	dR = u
	dS = F
	dT = aB
	dU = bz
	dV = G
	dW = H
	dX = I
	dY = c8
	dZ = J
	d0 = K
	d1 = L
	d2 = N
	d3 = O
	d4 = P
	d5 = Q
	d6 = R
	goto A
ae:
	fK = jr
	fL = js
	fM = jt
	eU = ju + 1
	goto G
fO:
	*(*int32)(unsafe.Add(a, _consts[1])) = eD + 1
	ai7 = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+1)))
	if ai7&223 != 82 {
		V = hY
		r = e6
		p = e7
		q = e8
		W = hZ
		v = h0
		X = h1
		Y = h2
		Z = h3
		aa = h4
		ab = h5
		ac = h6
		ad = h7
		ae = h8
		af = h9
		ag = ia
		ah = ib
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = eD + 2
	ai8 = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+2)))
	if ai8&223 != 79 {
		V = hY
		r = e6
		p = e7
		q = e8
		W = hZ
		v = h0
		X = h1
		Y = h2
		Z = h3
		aa = h4
		ab = h5
		ac = h6
		ad = h7
		ae = h8
		af = h9
		ag = ia
		ah = ib
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = eD + 3
	ai9 = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+3)))
	if ai9&223 != 77 {
		V = hY
		r = e6
		p = e7
		q = e8
		W = hZ
		v = h0
		X = h1
		Y = h2
		Z = h3
		aa = h4
		ab = h5
		ac = h6
		ad = h7
		ae = h8
		af = h9
		ag = ia
		ah = ib
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = eD + 4
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+4)))
	if 94 < uint32(jq) {
		goto qI
	}
	if 57 < uint32(jq) {
		goto qJ
	}
	if 48 <= uint32(jq) {
		V = hY
		r = e6
		p = e7
		q = e8
		W = hZ
		v = h0
		X = h1
		Y = h2
		Z = h3
		aa = h4
		ab = h5
		ac = h6
		ad = h7
		ae = h8
		af = h9
		ag = ia
		ah = ib
		goto e
	}
	jr = e6
	js = e7
	jt = e8
	ju = eD + 4
	goto ae
aw:
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = kE
	b6 = bz
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
qK:
	switch jf + -10 {
	case 0, 3:
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = bz
		dV = G
		dW = H
		dX = I
		dY = c8
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	default:
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = c8
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
qL:
	if g3&223 == 70 {
		hY = E
		e6 = t
		e7 = k
		e8 = u
		hZ = F
		h0 = 91
		h1 = G
		h2 = H
		h3 = I
		eD = c4
		h4 = J
		h5 = K
		h6 = L
		h7 = N
		h8 = O
		h9 = P
		ia = Q
		ib = R
		goto fO
	}
	fK = t
	fL = k
	fM = u
	eU = c4
	goto G
fP:
	E = HY
	t = HZ
	k = H0
	u = H1
	F = H2
	rt = 2
	aB = H3
	e4 = H4
	G = H5
	H = H6
	I = H7
	je = H8
	J = H9
	K = Ia
	L = Ib
	N = Ic
	O = Id
	P = Ie
	Q = If
	R = Ig
	goto bH
mc:
	cn = aB + 32
	ky = e4
	w2 = je
qM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mT = w2 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mT
	bA = 0
	if uint32(cn) <= uint32(w2+2) {
		h = k
		i = bA
		goto b
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(mT))))
	if 12 < uint32(mU) {
		goto qN
	}
	if mU == 10 {
		goto fQ
	}
	if mU == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = ky
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = mT
	b6 = ky
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
mb:
	w0 = *(*int32)(unsafe.Add(a, _consts[4]))
	mS = je + 6
qO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	HA = mS + -5
	*(*int32)(unsafe.Add(a, _consts[1])) = HA
	if uint32(w0+32) <= uint32(mS) {
		c0 = k
		goto v
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(HA))))
	if 34 < uint32(gU) {
		goto qP
	}
	if 12 < uint32(gU) {
		goto qQ
	}
	if 1 < uint32((gU+-9)&255) {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = e4
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
fR:
	mS = mS + 1
	goto qO
qP:
	w1 = mS + -5
	if 69 < uint32(gU) {
		goto qR
	}
	if gU == 47 {
		HY = E
		HZ = t
		H0 = k
		H1 = u
		H2 = F
		H3 = w0
		H4 = e4
		H5 = G
		H6 = H
		H7 = I
		H8 = w1
		H9 = J
		Ia = K
		Ib = L
		Ic = N
		Id = O
		Ie = P
		If = Q
		Ig = R
		goto fP
	}
	if gU != 35 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = e4
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	rt = 1
	aB = w0
	je = w1
	goto bH
qQ:
	if gU == 13 {
		goto fR
	}
	if gU != 32 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = e4
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	goto fR
qR:
	if gU&223 != 70 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = e4
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	hY = E
	e6 = t
	e7 = k
	e8 = u
	hZ = F
	h0 = e4
	h1 = G
	h2 = H
	h3 = I
	eD = w1
	h4 = J
	h5 = K
	h6 = L
	h7 = N
	h8 = O
	h9 = P
	ia = Q
	ib = R
	goto fO
md:
	if HB != 47 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = e4
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = ru
	b6 = e4
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
qS:
	if g3 != 47 {
		fK = t
		fL = k
		fM = u
		eU = c4
		goto G
	}
	ai4 = *(*int32)(unsafe.Add(a, _consts[4]))
	HY = E
	HZ = t
	H0 = k
	H1 = u
	H2 = F
	H3 = ai4
	H4 = 91
	H5 = G
	H6 = H
	H7 = I
	H8 = c4
	H9 = J
	Ia = K
	Ib = L
	Ic = N
	Id = O
	Ie = P
	If = Q
	Ig = R
	goto fP
fQ:
	dL = mT
	bz = ky
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fR = dL + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fR
	c8 = dL + 2
	if uint32(cn) <= uint32(c8) {
		h = k
		i = bA
		goto b
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if 32 < uint32(eA) {
		goto qT
	}
	if 10 < uint32(eA) {
		goto qU
	}
	if eA == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = bz
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	if uint32(eA) < 9 {
		kE = fR
		goto aw
	}
	if eA == 10 {
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = bz
		dV = G
		dW = H
		dX = I
		dY = fR
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	}
	dL = fR
	goto ax
qN:
	if mU == 13 {
		goto fQ
	}
	if mU == 91 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = ky
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = mT
	b6 = ky
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
qV:
	if 82 < uint32(jf) {
		goto qW
	}
	if jf != 82 {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = c8
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
qX:
	*(*int32)(unsafe.Add(a, _consts[1])) = hT
	hW = dL + 4
	if uint32(cn) <= uint32(hW) {
		h = k
		i = bA
		goto b
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	if 13 < uint32(jn) {
		goto qY
	}
	if 9 < uint32(jn) {
		goto qZ
	}
	if jn == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = bz
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = hT
	b6 = bz
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
qT:
	if 47 < uint32(eA) {
		goto q0
	}
	if eA == 35 {
		goto q1
	}
	if eA != 47 {
		kE = fR
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c8
	if uint32(cn) <= uint32(dL+3) {
		h = k
		i = bA
		goto b
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if 12 < uint32(mV) {
		goto q2
	}
	if mV == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = bz
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	if mV == 10 {
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = bz
		dV = G
		dW = H
		dX = I
		dY = c8
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = c8
	b6 = bz
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
qU:
	if eA == 32 {
		dL = fR
		goto ax
	}
	if eA == 13 {
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = bz
		dV = G
		dW = H
		dX = I
		dY = fR
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = fR
	b6 = bz
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
q2:
	if mV != 42 {
		goto qH
	}
	a7 = c8
	bb = bz
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mW = a7 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mW
	if uint32(cn) <= uint32(a7+2) {
		h = k
		i = bA
		goto b
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW))))
	if 12 < uint32(mX) {
		goto q3
	}
	if mX == 10 {
		goto fS
	}
	if mX == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = bb
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	a7 = mW
	goto m
q1:
	*(*int32)(unsafe.Add(a, _consts[1])) = c8
	if uint32(cn) <= uint32(dL+3) {
		h = k
		i = bA
		goto b
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if 10 < uint32(rv) {
		goto q4
	}
	if rv == 10 {
		dL = c8
		goto ax
	}
	if rv == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = bz
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = c8
	b6 = bz
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
q0:
	if 70 < uint32(eA) {
		goto q5
	}
	if eA != 70 {
		kE = fR
		goto aw
	}
q6:
	*(*int32)(unsafe.Add(a, _consts[1])) = c8
	hT = dL + 3
	if uint32(cn) <= uint32(hT) {
		h = k
		i = bA
		goto b
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if 13 < uint32(jf) {
		goto qV
	}
	if 9 < uint32(jf) {
		goto qK
	}
	if jf == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = bz
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = c8
	b6 = bz
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
q5:
	if eA != 102 {
		kE = fR
		goto aw
	}
	goto q6
q4:
	if rv != 13 {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = c8
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
	dL = c8
	goto ax
fT:
	w3 = HC
	gV = bb
	rw = mW
fU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch w3 {
	case 0:
		goto q7
	default:
	}
	fS = rw + 1
q8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fS
	if uint32(cn) <= uint32(fS+1) {
		h = k
		i = bA
		goto b
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if 13 < uint32(jg) {
		goto q9
	}
	if 9 < uint32(jg) {
		goto ra
	}
	if jg == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = gV
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	a7 = fS
	bb = gV
	goto m
rb:
	HC = 1
	goto fT
fS:
	HC = 0
	goto fT
q3:
	if mX == 13 {
		goto fS
	}
	if mX != 42 {
		a7 = mW
		goto m
	}
	goto rb
rc:
	if jg != 47 {
		a7 = fS
		bb = gV
		goto m
	}
	dL = fS
	bz = gV
	goto ax
rd:
	bC = E
	bD = t
	bE = k
	bF = u
	bG = F
	bH = aB
	bI = 91
	bJ = G
	bK = H
	bL = I
	bM = by
	bN = J
	bO = K
	bP = L
	bQ = N
	bR = O
	bS = P
	bT = Q
	bU = R
	goto p
fV:
	c3 = HD
	bY = gV
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dM = c3 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = dM
	if uint32(cn) <= uint32(c3+2) {
		h = k
		i = bA
		goto b
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if 35 < uint32(eB) {
		goto re
	}
	if 12 < uint32(eB) {
		goto rf
	}
	if eB == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = bY
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	if 2 <= uint32((eB+-9)&255) {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = bY
		bJ = G
		bK = H
		bL = I
		bM = dM
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	c3 = dM
	goto w
q7:
	HD = rw
	goto fV
q9:
	if 42 < uint32(jg) {
		goto rc
	}
	if jg != 42 {
		a7 = fS
		bb = gV
		goto m
	}
	fS = fS + 1
	goto q8
ra:
	switch jg + -10 {
	case 0, 3:
		HD = fS
		goto fV
	default:
		a7 = fS
		bb = gV
		goto m
	}
rg:
	goto rd
rh:
	w3 = 0
	gV = 91
	rw = by
	goto fU
ri:
	rF = E
	rG = t
	kC = k
	rH = u
	rI = F
	Ih = 1
	Ii = aB
	rJ = jl
	rK = G
	rL = H
	rM = I
	Ij = jm
	rN = J
	rO = K
	rP = L
	rQ = N
	rR = O
	rS = P
	rT = Q
	rU = R
	goto me
af:
	goto ri
fW:
	m2 = rB + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = m2
	jk = rB + 2
	if uint32(cn) <= uint32(jk) {
		h = k
		i = bA
		goto b
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(m2))))
	if 42 < uint32(rC) {
		goto rj
	}
	if rC == 42 {
		goto rk
	}
	if rC == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = gy
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	bC = E
	bD = t
	bE = k
	bF = u
	bG = F
	bH = aB
	bI = gy
	bJ = G
	bK = H
	bL = I
	bM = m2
	bN = J
	bO = K
	bP = L
	bQ = N
	bR = O
	bS = P
	bT = Q
	bU = R
	goto p
bk:
	m1 = gx + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = m1
	kz = gx + 2
	ai2 = *(*int32)(unsafe.Add(a, _consts[4]))
	kA = ai2 + 32
	if uint32(kA) <= uint32(kz) {
		h = k
		i = bA
		goto b
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(m1))))
	if 81 < uint32(rx) {
		goto rl
	}
	if rx == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = dg
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	if rx != 42 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = dg
		bJ = G
		bK = H
		bL = I
		bM = m1
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	jl = dg
	jm = m1
	goto af
rm:
	if eB != 102 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = bY
		bJ = G
		bK = H
		bL = I
		bM = dM
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	gx = dM
	dg = bY
	goto bk
rn:
	aM = bY
	w4 = dM
ro:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gW = w4 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gW
	if uint32(cn) <= uint32(w4+2) {
		h = k
		i = bA
		goto b
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	if 13 < uint32(jh) {
		goto rp
	}
	if 9 < uint32(jh) {
		goto rq
	}
	if jh == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = aM
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	a7 = gW
	bb = aM
	goto m
re:
	if 47 < uint32(eB) {
		goto rr
	}
	if eB == 47 {
		gy = bY
		rB = dM
		goto fW
	}
	if eB != 42 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = bY
		bJ = G
		bK = H
		bL = I
		bM = dM
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	jl = bY
	jm = dM
	goto af
rf:
	if 31 < uint32(eB) {
		goto rs
	}
	if eB != 13 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = bY
		bJ = G
		bK = H
		bL = I
		bM = dM
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	c3 = dM
	goto w
rs:
	switch eB + -32 {
	case 0:
		c3 = dM
		goto w
	default:
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = bY
		bJ = G
		bK = H
		bL = I
		bM = dM
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	case 3:
		goto rn
	}
rr:
	if 70 < uint32(eB) {
		goto rm
	}
	if eB != 70 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = bY
		bJ = G
		bK = H
		bL = I
		bM = dM
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	gx = dM
	dg = bY
	goto bk
fX:
	a7 = HN
	bb = aM
	goto m
rt:
	HM = 91
	if jj == 47 {
		dL = by
		bz = HM
		goto ax
	}
	a7 = by
	bb = HM
	goto m
Q:
	w3 = 1
	gV = g0
	rw = g1
	goto fU
ru:
	if 42 < uint32(jj) {
		goto rt
	}
	HL = 91
	if jj != 42 {
		a7 = by
		bb = HL
		goto m
	}
	g0 = HL
	g1 = by
	goto Q
rv:
	HK = 91
	switch jj + -10 {
	case 0, 3:
		c3 = by
		bY = HK
		goto w
	default:
		a7 = by
		bb = HK
		goto m
	}
rw:
	if 47 < uint32(eC) {
		goto rx
	}
	w5 = 91
	if eC == 47 {
		gy = w5
		rB = by
		goto fW
	}
	if eC != 42 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = w5
		bJ = G
		bK = H
		bL = I
		bM = by
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	jl = w5
	jm = by
	goto af
ry:
	dA = gW
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ei = dA + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ei
	cW = dA + 2
	if uint32(cn) <= uint32(cW) {
		h = k
		i = bA
		goto b
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if 34 < uint32(dN) {
		goto rz
	}
	if 10 < uint32(dN) {
		goto rA
	}
	if dN == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = aM
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	if uint32(dN) < 9 {
		a7 = ei
		bb = aM
		goto m
	}
	if dN == 10 {
		c3 = ei
		bY = aM
		goto w
	}
	dA = ei
	goto aX
rp:
	if 42 < uint32(jh) {
		goto rB
	}
	if jh != 42 {
		a7 = gW
		bb = aM
		goto m
	}
	g0 = aM
	g1 = gW
	goto Q
rq:
	switch jh + -10 {
	case 0, 3:
		goto ry
	default:
		a7 = gW
		bb = aM
		goto m
	}
rB:
	if jh == 91 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = aM
		bJ = G
		bK = H
		bL = I
		bM = gW
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	a7 = gW
	bb = aM
	goto m
rC:
	*(*int32)(unsafe.Add(a, _consts[1])) = gu
	gw = dA + 4
	if uint32(cn) <= uint32(gw) {
		h = k
		i = bA
		goto b
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if 41 < uint32(gY) {
		goto rD
	}
	if 10 < uint32(gY) {
		goto rE
	}
	if gY == 10 {
		c3 = gu
		bY = aM
		goto w
	}
	if gY == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = aM
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	a7 = gu
	bb = aM
	goto m
rz:
	if 47 < uint32(dN) {
		goto rF
	}
	if 41 < uint32(dN) {
		goto rG
	}
	if dN != 35 {
		a7 = ei
		bb = aM
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = cW
	if uint32(cn) <= uint32(dA+3) {
		h = k
		i = bA
		goto b
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if 12 < uint32(mY) {
		goto rH
	}
	if mY == 10 {
		dA = cW
		goto aX
	}
	if mY == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = aM
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	a7 = cW
	bb = aM
	goto m
rA:
	if 13 < uint32(dN) {
		goto rI
	}
	if dN != 13 {
		a7 = ei
		bb = aM
		goto m
	}
	c3 = ei
	bY = aM
	goto w
rI:
	if dN != 32 {
		a7 = ei
		bb = aM
		goto m
	}
	dA = ei
	goto aX
fY:
	goto rC
rJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = gv
	if uint32(cn) <= uint32(dA+4) {
		h = k
		i = bA
		goto b
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	if 13 < uint32(ji) {
		goto rK
	}
	if 9 < uint32(ji) {
		goto rL
	}
	if ji == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = aM
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	a7 = gv
	bb = aM
	goto m
rM:
	if 82 < uint32(gX) {
		goto rN
	}
	if gX == 82 {
		goto fY
	}
	if gX != 42 {
		a7 = cW
		bb = aM
		goto m
	}
	g0 = aM
	g1 = cW
	goto Q
rO:
	if gX != 13 {
		a7 = cW
		bb = aM
		goto m
	}
	c3 = cW
	bY = aM
	goto w
rP:
	*(*int32)(unsafe.Add(a, _consts[1])) = cW
	gv = dA + 3
	if uint32(cn) <= uint32(gv) {
		h = k
		i = bA
		goto b
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if 12 < uint32(mZ) {
		goto rQ
	}
	if mZ == 10 {
		c3 = cW
		bY = aM
		goto w
	}
	if mZ == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = aM
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	a7 = cW
	bb = aM
	goto m
rH:
	if mY == 13 {
		dA = cW
		goto aX
	}
	if mY != 42 {
		a7 = cW
		bb = aM
		goto m
	}
	g0 = aM
	g1 = cW
	goto Q
rF:
	if 70 < uint32(dN) {
		goto rR
	}
	if dN != 70 {
		a7 = ei
		bb = aM
		goto m
	}
rS:
	*(*int32)(unsafe.Add(a, _consts[1])) = cW
	gu = dA + 3
	if uint32(cn) <= uint32(gu) {
		h = k
		i = bA
		goto b
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if 41 < uint32(gX) {
		goto rM
	}
	if 10 < uint32(gX) {
		goto rO
	}
	if gX == 10 {
		c3 = cW
		bY = aM
		goto w
	}
	if gX == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = aM
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	a7 = cW
	bb = aM
	goto m
rG:
	if dN == 47 {
		goto rP
	}
	if dN != 42 {
		a7 = ei
		bb = aM
		goto m
	}
	g0 = aM
	g1 = ei
	goto Q
rR:
	if dN != 102 {
		a7 = ei
		bb = aM
		goto m
	}
	goto rS
rQ:
	if mZ == 42 {
		goto rJ
	}
	if mZ != 13 {
		a7 = cW
		bb = aM
		goto m
	}
	c3 = cW
	bY = aM
	goto w
rN:
	if gX == 114 {
		goto fY
	}
	HN = cW
	goto fX
rK:
	if 42 < uint32(ji) {
		goto rT
	}
	if ji != 42 {
		a7 = gv
		bb = aM
		goto m
	}
	g0 = aM
	g1 = gv
	goto Q
rL:
	switch ji + -10 {
	case 0, 3:
		c3 = gv
		bY = aM
		goto w
	default:
		a7 = gv
		bb = aM
		goto m
	}
rT:
	if ji != 47 {
		a7 = gv
		bb = aM
		goto m
	}
	dA = gv
	goto aX
rD:
	if 79 < uint32(gY) {
		goto rU
	}
	if gY == 79 {
		goto fZ
	}
	if gY != 42 {
		a7 = gu
		bb = aM
		goto m
	}
	g0 = aM
	g1 = gu
	goto Q
rE:
	if gY != 13 {
		a7 = gu
		bb = aM
		goto m
	}
	c3 = gu
	bY = aM
	goto w
fZ:
	*(*int32)(unsafe.Add(a, _consts[1])) = gw
	hU = dA + 5
	if uint32(cn) <= uint32(hU) {
		h = k
		i = bA
		goto b
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if 41 < uint32(gZ) {
		goto rV
	}
	if 10 < uint32(gZ) {
		goto rW
	}
	if gZ == 10 {
		c3 = gw
		bY = aM
		goto w
	}
	if gZ == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = aM
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	a7 = gw
	bb = aM
	goto m
rU:
	if gY != 111 {
		a7 = gu
		bb = aM
		goto m
	}
	goto fZ
rV:
	if 77 < uint32(gZ) {
		goto rX
	}
	if gZ == 77 {
		goto f0
	}
	if gZ != 42 {
		a7 = gw
		bb = aM
		goto m
	}
	g0 = aM
	g1 = gw
	goto Q
rW:
	if gZ != 13 {
		a7 = gw
		bb = aM
		goto m
	}
	c3 = gw
	bY = aM
	goto w
f0:
	*(*int32)(unsafe.Add(a, _consts[1])) = hU
	by = dA + 6
	if uint32(cn) <= uint32(by) {
		h = k
		i = bA
		goto b
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	if 47 < uint32(e5) {
		goto rY
	}
	if 12 < uint32(e5) {
		goto rZ
	}
	if e5 == 10 {
		goto f1
	}
	if e5 == 0 {
		jr = t
		js = k
		jt = u
		ju = hU
		goto ae
	}
bl:
	*(*int32)(unsafe.Add(a, _consts[12])) = by
	*(*int32)(unsafe.Add(a, _consts[1])) = by
	if uint32(cn) <= uint32(dA+7) {
		h = k
		i = bA
		goto b
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if 12 < uint32(m0) {
		goto r0
	}
	HE = 91
	if m0 == 10 {
		c3 = by
		bY = HE
		goto w
	}
	if m0 != 0 {
		a7 = by
		bb = HE
		goto m
	}
	fK = t
	fL = k
	fM = u
	eU = by
	goto G
rX:
	if gZ != 109 {
		HN = gw
		goto fX
	}
	goto f0
f1:
	*(*int32)(unsafe.Add(a, _consts[12])) = by
	*(*int32)(unsafe.Add(a, _consts[1])) = by
	if uint32(cn) <= uint32(dA+7) {
		h = k
		i = bA
		goto b
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if 35 < uint32(eC) {
		goto rw
	}
	if 12 < uint32(eC) {
		goto r1
	}
	if eC == 0 {
		fK = t
		fL = k
		fM = u
		eU = by
		goto G
	}
	HG = 91
	if 2 <= uint32((eC+-9)&255) {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = HG
		bJ = G
		bK = H
		bL = I
		bM = by
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	c3 = by
	bY = HG
	goto w
rY:
	if 94 < uint32(e5) {
		goto r2
	}
	if uint32(e5) < 58 {
		a7 = hU
		bb = aM
		goto m
	}
	if uint32((e5+-65)&255) < 26 {
		a7 = hU
		bb = aM
		goto m
	}
	goto bl
rZ:
	if e5 == 13 {
		goto f1
	}
	if e5 != 42 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = by
	*(*int32)(unsafe.Add(a, _consts[1])) = by
	if uint32(cn) <= uint32(dA+7) {
		h = k
		i = bA
		goto b
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if 13 < uint32(jj) {
		goto ru
	}
	if 9 < uint32(jj) {
		goto rv
	}
	if jj != 0 {
		a7 = by
		bb = 91
		goto m
	}
	fK = t
	fL = k
	fM = u
	eU = by
	goto G
r2:
	if 96 < uint32(e5) {
		goto r3
	}
	if e5 == 95 {
		a7 = hU
		bb = aM
		goto m
	}
	goto bl
r3:
	if base.I32_extend8_s(e5) <= 122 {
		a7 = hU
		bb = aM
		goto m
	}
	goto bl
r0:
	HF = 91
	if m0 == 13 {
		c3 = by
		bY = HF
		goto w
	}
	if m0 != 42 {
		a7 = by
		bb = HF
		goto m
	}
	g0 = 91
	g1 = by
	goto Q
r1:
	if 31 < uint32(eC) {
		goto r4
	}
	HH = 91
	if eC != 13 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = HH
		bJ = G
		bK = H
		bL = I
		bM = by
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	c3 = by
	bY = HH
	goto w
r4:
	switch eC + -32 {
	case 0:
		goto rh
	default:
		goto rg
	case 3:
		aM = 91
		w4 = by
		goto ro
	}
rx:
	if 70 < uint32(eC) {
		goto r5
	}
	HI = 91
	if eC != 70 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = HI
		bJ = G
		bK = H
		bL = I
		bM = by
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	gx = by
	dg = HI
	goto bk
r5:
	HJ = 91
	if eC != 102 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = HJ
		bJ = G
		bK = H
		bL = I
		bM = by
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	gx = by
	dg = HJ
	goto bk
rl:
	if rx&223 != 82 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = dg
		bJ = G
		bK = H
		bL = I
		bM = m1
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kz
	kB = gx + 3
	if uint32(kA) <= uint32(kB) {
		h = k
		i = bA
		goto b
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	if 78 < uint32(ry) {
		goto r6
	}
	if ry == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = dg
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	if ry != 42 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = dg
		bJ = G
		bK = H
		bL = I
		bM = kz
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	jl = dg
	jm = kz
	goto af
r6:
	if ry&223 != 79 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = dg
		bJ = G
		bK = H
		bL = I
		bM = kz
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kB
	hV = gx + 4
	if uint32(kA) <= uint32(hV) {
		h = k
		i = bA
		goto b
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	if 76 < uint32(rz) {
		goto r7
	}
	if rz == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = dg
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	if rz != 42 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = dg
		bJ = G
		bK = H
		bL = I
		bM = kB
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	jl = dg
	jm = kB
	goto af
r7:
	if rz&223 != 77 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = dg
		bJ = G
		bK = H
		bL = I
		bM = kB
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = hV
	ej = gx + 5
	if uint32(kA) <= uint32(ej) {
		h = k
		i = bA
		goto b
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	if 64 < uint32(g2) {
		goto r8
	}
	if 42 < uint32(g2) {
		goto r9
	}
	if g2 == 42 {
		goto sa
	}
	if g2 == 0 {
		jr = t
		js = k
		jt = u
		ju = hV
		goto ae
	}
ca:
	*(*int32)(unsafe.Add(a, _consts[12])) = ej
	*(*int32)(unsafe.Add(a, _consts[1])) = ej
	if uint32(kA) <= uint32(gx+6) {
		h = k
		i = bA
		goto b
	}
	HP = 91
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if HQ == 42 {
		HS = HP
		goto f2
	}
	if HQ != 0 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = HP
		bJ = G
		bK = H
		bL = I
		bM = ej
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	fK = t
	fL = k
	fM = u
	eU = ej
	goto G
sb:
	HT = 91
	if rA == 47 {
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = HT
		dV = G
		dW = H
		dX = I
		dY = ej
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	}
	bC = E
	bD = t
	bE = k
	bF = u
	bG = F
	bH = aB
	bI = HT
	bJ = G
	bK = H
	bL = I
	bM = ej
	bN = J
	bO = K
	bP = L
	bQ = N
	bR = O
	bS = P
	bT = Q
	bU = R
	goto p
sc:
	if rA != 0 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = HR
		bJ = G
		bK = H
		bL = I
		bM = ej
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	fK = t
	fL = k
	fM = u
	eU = ej
	goto G
f2:
	jl = HS
	jm = ej
	goto af
sa:
	*(*int32)(unsafe.Add(a, _consts[12])) = ej
	*(*int32)(unsafe.Add(a, _consts[1])) = ej
	if uint32(kA) <= uint32(gx+6) {
		h = k
		i = bA
		goto b
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if 42 < uint32(rA) {
		goto sb
	}
	HR = 91
	if rA != 42 {
		goto sc
	}
	HS = HR
	goto f2
r9:
	if uint32((g2+-48)&255) < 10 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = dg
		bJ = G
		bK = H
		bL = I
		bM = hV
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	goto ca
r8:
	if 95 < uint32(g2) {
		goto sd
	}
	if uint32(g2) < 91 {
		goto f3
	}
	if g2 == 95 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = dg
		bJ = G
		bK = H
		bL = I
		bM = hV
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	goto ca
se:
	if int32(1)<<(uint(HO)%32)&-134217727 == 0 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = dg
		bJ = G
		bK = H
		bL = I
		bM = hV
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	goto ca
f3:
	bC = E
	bD = t
	bE = k
	bF = u
	bG = F
	bH = aB
	bI = dg
	bJ = G
	bK = H
	bL = I
	bM = hV
	bN = J
	bO = K
	bP = L
	bQ = N
	bR = O
	bS = P
	bT = Q
	bU = R
	goto p
sd:
	HO = g2 + -96
	if uint32(HO) <= 31 {
		goto se
	}
	goto f3
rk:
	*(*int32)(unsafe.Add(a, _consts[1])) = jk
	if uint32(cn) <= uint32(rB+3) {
		h = k
		i = bA
		goto b
	}
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	if 42 < uint32(rD) {
		goto sf
	}
	if rD == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = gy
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	if rD != 42 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = gy
		bJ = G
		bK = H
		bL = I
		bM = jk
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	jl = gy
	jm = jk
	goto af
rj:
	if rC != 47 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = gy
		bJ = G
		bK = H
		bL = I
		bM = m2
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	a7 = m2
	bb = gy
	goto m
sf:
	if rD != 47 {
		bC = E
		bD = t
		bE = k
		bF = u
		bG = F
		bH = aB
		bI = gy
		bJ = G
		bK = H
		bL = I
		bM = jk
		bN = J
		bO = K
		bP = L
		bQ = N
		bR = O
		bS = P
		bT = Q
		bU = R
		goto p
	}
	c3 = jk
	bY = gy
	goto w
qW:
	if jf != 114 {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = c8
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
	goto qX
qY:
	if 79 < uint32(jn) {
		goto sg
	}
	if jn != 79 {
		kE = hT
		goto aw
	}
sh:
	*(*int32)(unsafe.Add(a, _consts[1])) = hW
	hX = dL + 5
	if uint32(cn) <= uint32(hX) {
		h = k
		i = bA
		goto b
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(hW))))
	if 13 < uint32(jo) {
		goto si
	}
	if 9 < uint32(jo) {
		goto sj
	}
	if jo == 0 {
		V = E
		r = t
		p = k
		q = u
		W = F
		v = bz
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = P
		ag = Q
		ah = R
		goto e
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = hW
	b6 = bz
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
qZ:
	switch jn + -10 {
	case 0, 3:
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = bz
		dV = G
		dW = H
		dX = I
		dY = hT
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	default:
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = hT
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
sg:
	if jn != 111 {
		kE = hT
		goto aw
	}
	goto sh
si:
	if 77 < uint32(jo) {
		goto sk
	}
	if jo != 77 {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = hW
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
sl:
	*(*int32)(unsafe.Add(a, _consts[1])) = hX
	c4 = dL + 6
	if uint32(cn) <= uint32(c4) {
		h = k
		i = bA
		goto b
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	if 57 < uint32(fT) {
		goto sm
	}
	if 10 < uint32(fT) {
		goto sn
	}
	if fT == 10 {
		goto f4
	}
	if fT != 0 {
		goto aY
	}
	jr = t
	js = k
	jt = u
	ju = hX
	goto ae
sj:
	switch jo + -10 {
	case 0, 3:
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = bz
		dV = G
		dW = H
		dX = I
		dY = hW
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	default:
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = hW
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
sk:
	if jo != 109 {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = hW
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
	goto sl
f4:
	*(*int32)(unsafe.Add(a, _consts[12])) = c4
	*(*int32)(unsafe.Add(a, _consts[1])) = c4
	if uint32(cn) <= uint32(dL+11) {
		h = k
		i = bA
		goto b
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if 34 < uint32(g3) {
		goto so
	}
	if 12 < uint32(g3) {
		goto sp
	}
	if uint32((g3+-9)&255) < 2 {
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = 91
		dV = G
		dW = H
		dX = I
		dY = c4
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	}
	fK = t
	fL = k
	fM = u
	eU = c4
	goto G
aY:
	*(*int32)(unsafe.Add(a, _consts[12])) = c4
	*(*int32)(unsafe.Add(a, _consts[1])) = c4
	ai3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ai3+32) <= uint32(dL+7) {
		h = k
		i = bA
		goto b
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if 10 < uint32(rE) {
		goto sq
	}
	HV = 91
	if rE == 10 {
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = HV
		dV = G
		dW = H
		dX = I
		dY = c4
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	}
	if rE != 0 {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = c4
		b6 = HV
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
	fK = t
	fL = k
	fM = u
	eU = c4
	goto G
sm:
	if 95 < uint32(fT) {
		goto sr
	}
	if uint32(fT) < 65 {
		goto aY
	}
	if uint32(fT) < 91 {
		goto f5
	}
	if fT == 95 {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = hX
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
	goto aY
sn:
	if fT == 13 {
		goto f4
	}
	if 48 <= uint32(fT) {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = hX
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
	goto aY
ss:
	if int32(1)<<(uint(HU)%32)&-134217727 == 0 {
		b2 = E
		b3 = t
		b0 = k
		b4 = u
		b5 = F
		co = aB
		ct = hX
		b6 = bz
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = K
		cc = L
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		goto s
	}
	goto aY
f5:
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = hX
	b6 = bz
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
sr:
	HU = fT + -96
	if uint32(HU) <= 31 {
		goto ss
	}
	goto f5
sq:
	HW = 91
	if rE == 13 {
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = HW
		dV = G
		dW = H
		dX = I
		dY = c4
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	}
	b2 = E
	b3 = t
	b0 = k
	b4 = u
	b5 = F
	co = aB
	ct = c4
	b6 = HW
	b7 = G
	b8 = H
	b9 = I
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	goto s
so:
	if 69 < uint32(g3) {
		goto qL
	}
	if g3 == 35 {
		ky = 91
		w2 = c4
		goto qM
	}
	goto qS
sp:
	HX = 91
	if g3 == 13 {
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = HX
		dV = G
		dW = H
		dX = I
		dY = c4
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	}
	if g3 == 32 {
		dO = E
		dP = t
		dQ = k
		dR = u
		dS = F
		dT = aB
		dU = HX
		dV = G
		dW = H
		dX = I
		dY = c4
		dZ = J
		d0 = K
		d1 = L
		d2 = N
		d3 = O
		d4 = P
		d5 = Q
		d6 = R
		goto A
	}
	fK = t
	fL = k
	fM = u
	eU = c4
	goto G
mf:
	ai5 = *(*int32)(unsafe.Add(a, _consts[4]))
	kD = rV + 1
st:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kD
	if uint32(ai5+32) <= uint32(kD+1) {
		c0 = kC
		goto v
	}
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(kD))))
	if Ik == 0 {
		V = rF
		r = rG
		p = kC
		q = rH
		W = rI
		v = rJ
		X = rK
		Y = rL
		Z = rM
		aa = rN
		ab = rO
		ac = rP
		ad = rQ
		ae = rR
		af = rS
		ag = rT
		ah = rU
		goto e
	}
	if Ik != 42 {
		kD = kD + 1
		goto st
	}
	w6 = 1
	rV = kD + 0
	goto eQ
mh:
	if rW == 47 {
		dO = rF
		dP = rG
		dQ = kC
		dR = rH
		dS = rI
		dT = Ii
		dU = rJ
		dV = rK
		dW = rL
		dX = rM
		dY = jp
		dZ = rN
		d0 = rO
		d1 = rP
		d2 = rQ
		d3 = rR
		d4 = rS
		d5 = rT
		d6 = rU
		goto A
	}
	goto mi
su:
	if base.I32_extend8_s(jq) <= 122 {
		V = hY
		r = e6
		p = e7
		q = e8
		W = hZ
		v = h0
		X = h1
		Y = h2
		Z = h3
		aa = h4
		ab = h5
		ac = h6
		ad = h7
		ae = h8
		af = h9
		ag = ia
		ah = ib
		goto e
	}
	jr = e6
	js = e7
	jt = e8
	ju = eD + 4
	goto ae
qJ:
	if uint32((jq+-65)&255) < 26 {
		V = hY
		r = e6
		p = e7
		q = e8
		W = hZ
		v = h0
		X = h1
		Y = h2
		Z = h3
		aa = h4
		ab = h5
		ac = h6
		ad = h7
		ae = h8
		af = h9
		ag = ia
		ah = ib
		goto e
	}
	jr = e6
	js = e7
	jt = e8
	ju = eD + 4
	goto ae
qI:
	if 96 < uint32(jq) {
		goto su
	}
	if jq == 95 {
		V = hY
		r = e6
		p = e7
		q = e8
		W = hZ
		v = h0
		X = h1
		Y = h2
		Z = h3
		aa = h4
		ab = h5
		ac = h6
		ad = h7
		ae = h8
		af = h9
		ag = ia
		ah = ib
		goto e
	}
	jr = e6
	js = e7
	jt = e8
	ju = eD + 4
	goto ae
qF:
	if rX == 13 {
		dO = b2
		dP = b3
		dQ = b0
		dR = b4
		dS = b5
		dT = co
		dU = b6
		dV = b7
		dW = b8
		dX = b9
		dY = jv
		dZ = ca
		d0 = cb
		d1 = cc
		d2 = cd
		d3 = ce
		d4 = cf
		d5 = cg
		d6 = ch
		goto A
	}
	goto qG
sv:
	ax = 90
	aw = r3
	ay = m8
	goto i
sw:
	ax = 73
	aw = r1
	ay = m6
	goto i
sx:
	if 96 < uint32(ic) {
		goto sy
	}
	if ic != 95 {
		pE = g
		pF = d
		pG = f
		pH = gz
		goto aI
	}
	I1 = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = I1
	*(*int32)(unsafe.Add(a, _consts[1])) = I1
	I2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I2&223 != 79 {
		e = I2
		goto a
	}
	I3 = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = I3
	*(*int32)(unsafe.Add(a, _consts[1])) = I3
	I4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if I4&223 != 78 {
		e = I4
		goto a
	}
	I5 = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = I5
	*(*int32)(unsafe.Add(a, _consts[1])) = I5
	I6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if I6&223 != 67 {
		e = I6
		goto a
	}
	I7 = b + 11
	*(*int32)(unsafe.Add(a, _consts[12])) = I7
	*(*int32)(unsafe.Add(a, _consts[1])) = I7
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if r3&223 != 69 {
		e = r3
		goto a
	}
	m8 = b + 12
	*(*int32)(unsafe.Add(a, _consts[12])) = m8
	*(*int32)(unsafe.Add(a, _consts[1])) = m8
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ajh = int32(*(*int8)(unsafe.Add(a, uint32(I8)+uint32(_consts[5]))))
	if ajh < 0 {
		au = r3
		av = m8
		goto h
	}
	if I8 == 92 {
		goto sv
	}
	abu = g
	abv = d
	abw = f
	zV = b
	abx = m8
	goto c2
sz:
	if uint32(ic) < 91 {
		au = kF
		av = gz
		goto h
	}
	if ic != 92 {
		pE = g
		pF = d
		pG = f
		pH = gz
		goto aI
	}
	ax = 66
	aw = kF
	ay = gz
	goto i
f6:
	IV = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = IV
	*(*int32)(unsafe.Add(a, _consts[1])) = IV
	IW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if IW&223 != 85 {
		e = IW
		goto a
	}
	IX = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = IX
	*(*int32)(unsafe.Add(a, _consts[1])) = IX
	IY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if IY&223 != 82 {
		e = IY
		goto a
	}
	IZ = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = IZ
	*(*int32)(unsafe.Add(a, _consts[1])) = IZ
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if r2&223 != 78 {
		e = r2
		goto a
	}
	m7 = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = m7
	*(*int32)(unsafe.Add(a, _consts[1])) = m7
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ajg = int32(*(*int8)(unsafe.Add(a, uint32(I0)+uint32(_consts[5]))))
	if ajg < 0 {
		au = r2
		av = m7
		goto h
	}
	if I0 != 92 {
		aaG = g
		aaH = d
		aaI = f
		aaJ = m7
		goto dc
	}
	ax = 56
	aw = r2
	ay = m7
	goto i
f7:
	IO = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = IO
	*(*int32)(unsafe.Add(a, _consts[1])) = IO
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if IP&223 != 85 {
		e = IP
		goto a
	}
	IQ = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = IQ
	*(*int32)(unsafe.Add(a, _consts[1])) = IQ
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if IR&223 != 73 {
		e = IR
		goto a
	}
	IS = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = IS
	*(*int32)(unsafe.Add(a, _consts[1])) = IS
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if IT&223 != 82 {
		e = IT
		goto a
	}
	IU = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = IU
	*(*int32)(unsafe.Add(a, _consts[1])) = IU
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if kF&223 != 69 {
		e = kF
		goto a
	}
	gz = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = gz
	*(*int32)(unsafe.Add(a, _consts[1])) = gz
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if 92 < uint32(ic) {
		goto sx
	}
	if 64 < uint32(ic) {
		goto sz
	}
	if uint32((ic+-48)&255) < 10 {
		dk = gz
		dl = kF
		goto y
	}
	pE = g
	pF = d
	pG = f
	pH = gz
	goto aI
sA:
	switch fU + -113 {
	case 0:
		goto f7
	default:
		e = fU
		goto a
	case 3:
		goto f6
	}
eN:
	IE = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = IE
	*(*int32)(unsafe.Add(a, _consts[1])) = IE
	IF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if IF&223 != 68 {
		e = IF
		goto a
	}
	IG = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = IG
	*(*int32)(unsafe.Add(a, _consts[1])) = IG
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if IH&223 != 79 {
		e = IH
		goto a
	}
	II = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = II
	*(*int32)(unsafe.Add(a, _consts[1])) = II
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if IJ&223 != 78 {
		e = IJ
		goto a
	}
	IK = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = IK
	*(*int32)(unsafe.Add(a, _consts[1])) = IK
	IL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if IL&223 != 76 {
		e = IL
		goto a
	}
	IM = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = IM
	*(*int32)(unsafe.Add(a, _consts[1])) = IM
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if r1&223 != 89 {
		e = r1
		goto a
	}
	m6 = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = m6
	*(*int32)(unsafe.Add(a, _consts[1])) = m6
	IN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ajf = int32(*(*int8)(unsafe.Add(a, uint32(IN)+uint32(_consts[5]))))
	if ajf < 0 {
		au = r1
		av = m6
		goto h
	}
	if IN == 92 {
		goto sw
	}
	WV = g
	WW = d
	WX = f
	WY = m6
	goto dV
l3:
	if 112 < uint32(fU) {
		goto sA
	}
	if fU != 97 {
		e = fU
		goto a
	}
	goto eN
l4:
	switch fU + -81 {
	case 0:
		goto f7
	default:
		e = fU
		goto a
	case 3:
		goto f6
	}
sy:
	if base.I32_extend8_s(ic) < 123 {
		dk = gz
		dl = kF
		goto y
	}
	pE = g
	pF = d
	pG = f
	pH = gz
	goto aI
lU:
	Ju = 412
	goto lV
lW:
	Jv = Ju
	goto lX
lP:
	if r7 != 124 {
		cj = d
		ck = f
		b1 = b
		cl = w7
		goto r
	}
	Jy = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Jy
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jy
	al = d
	an = f
	aj = 368
	goto f
lQ:
	Jx = 408
	goto lR
bF:
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	al = d
	an = f
	aj = 403
	goto f
lI:
	JF = nd + -96
	if 31 < uint32(JF) {
		goto bG
	}
	if int32(1)<<(uint(JF)%32)&-134217727 == 0 {
		goto bG
	}
	goto bF
sB:
	JH = ne + -96
	if 31 < uint32(JH) {
		fV = jw
		goto U
	}
	if int32(1)<<(uint(JH)%32)&-134217727 == 0 {
		fV = jw
		goto U
	}
	w = 13
	x = T
	y = U
	z = n
	A = s
	B = o
	goto d
lJ:
	if 96 < uint32(ie) {
		goto sC
	}
	if ie == 95 {
		fV = fW
		goto U
	}
	ph = S
	pi = g
	pj = d
	pk = f
	pl = fW
	goto aN
lK:
	if uint32(ie) < 91 {
		fV = fW
		goto U
	}
	if ie != 92 {
		ph = S
		pi = g
		pj = d
		pk = f
		pl = fW
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jw
	if uint32(a6) <= uint32(fV+3) {
		h = d
		i = cm
		goto b
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	if 95 < uint32(ne) {
		goto sB
	}
	JG = 13
	if uint32(ne) < 65 {
		w = JG
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	if uint32(ne) < 91 {
		fV = jw
		goto U
	}
	if ne == 95 {
		fV = jw
		goto U
	}
	w = JG
	x = T
	y = U
	z = n
	A = s
	B = o
	goto d
sC:
	if base.I32_extend8_s(ie) < 123 {
		fV = fW
		goto U
	}
	ph = S
	pi = g
	pj = d
	pk = f
	pl = fW
	goto aN
eK:
	JQ = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = JQ
	*(*int32)(unsafe.Add(a, _consts[1])) = JQ
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if r9&223 != 69 {
		e = r9
		goto a
	}
	ng = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = ng
	*(*int32)(unsafe.Add(a, _consts[1])) = ng
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ajy = int32(*(*int8)(unsafe.Add(a, uint32(JR)+uint32(_consts[5]))))
	if ajy < 0 {
		au = r9
		av = ng
		goto h
	}
	if JR != 92 {
		XE = g
		XF = d
		XG = f
		XH = ng
		goto dN
	}
	ax = 23
	aw = r9
	ay = ng
	goto i
sD:
	if g4 != 115 {
		e = g4
		goto a
	}
	goto eK
eJ:
	JK = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = JK
	*(*int32)(unsafe.Add(a, _consts[1])) = JK
	JL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if JL&223 != 83 {
		e = JL
		goto a
	}
	JM = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = JM
	*(*int32)(unsafe.Add(a, _consts[1])) = JM
	JN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if JN&223 != 69 {
		e = JN
		goto a
	}
	JO = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = JO
	*(*int32)(unsafe.Add(a, _consts[1])) = JO
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r8&223 != 84 {
		e = r8
		goto a
	}
	nf = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = nf
	*(*int32)(unsafe.Add(a, _consts[1])) = nf
	JP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajx = int32(*(*int8)(unsafe.Add(a, uint32(JP)+uint32(_consts[5]))))
	if ajx < 0 {
		au = r8
		av = nf
		goto h
	}
	if JP != 92 {
		aak = g
		aal = d
		aam = f
		aan = nf
		goto dg
	}
	ax = 48
	aw = r8
	ay = nf
	goto i
lF:
	if 110 < uint32(g4) {
		goto sD
	}
	if g4 != 110 {
		e = g4
		goto a
	}
	goto eJ
eI:
	JZ = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = JZ
	*(*int32)(unsafe.Add(a, _consts[1])) = JZ
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 89 < uint32(fX) {
		goto sE
	}
	if fX == 65 {
		goto f8
	}
	if fX == 89 {
		goto f9
	}
	e = fX
	goto a
sF:
	if g5 != 114 {
		e = g5
		goto a
	}
	goto eI
eH:
	JT = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = JT
	*(*int32)(unsafe.Add(a, _consts[1])) = JT
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if JU&223 != 82 {
		e = JU
		goto a
	}
	JV = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = JV
	*(*int32)(unsafe.Add(a, _consts[1])) = JV
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if JW&223 != 79 {
		e = JW
		goto a
	}
	JX = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = JX
	*(*int32)(unsafe.Add(a, _consts[1])) = JX
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sa&223 != 87 {
		e = sa
		goto a
	}
	nh = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = nh
	*(*int32)(unsafe.Add(a, _consts[1])) = nh
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajz = int32(*(*int8)(unsafe.Add(a, uint32(JY)+uint32(_consts[5]))))
	if ajz < 0 {
		au = sa
		av = nh
		goto h
	}
	if JY != 92 {
		aaa = g
		aab = d
		aac = f
		aad = nh
		goto di
	}
	ax = 46
	aw = sa
	ay = nh
	goto i
lD:
	if 104 < uint32(g5) {
		goto sF
	}
	if g5 != 104 {
		e = g5
		goto a
	}
	goto eH
f9:
	nj = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = nj
	*(*int32)(unsafe.Add(a, _consts[1])) = nj
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ajB = int32(*(*int8)(unsafe.Add(a, uint32(J4)+uint32(_consts[5]))))
	if ajB < 0 {
		au = fX
		av = nj
		goto h
	}
	if J4 != 92 {
		Xz = g
		XA = d
		XB = f
		XC = nj
		goto dO
	}
	ax = 22
	aw = fX
	ay = nj
	goto i
sG:
	if fX != 121 {
		e = fX
		goto a
	}
	goto f9
f8:
	J0 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = J0
	*(*int32)(unsafe.Add(a, _consts[1])) = J0
	J1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if J1&223 != 73 {
		e = J1
		goto a
	}
	J2 = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = J2
	*(*int32)(unsafe.Add(a, _consts[1])) = J2
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sb&223 != 84 {
		e = sb
		goto a
	}
	ni = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = ni
	*(*int32)(unsafe.Add(a, _consts[1])) = ni
	J3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajA = int32(*(*int8)(unsafe.Add(a, uint32(J3)+uint32(_consts[5]))))
	if ajA < 0 {
		au = sb
		av = ni
		goto h
	}
	if J3 != 92 {
		aaf = g
		aag = d
		aah = f
		aai = ni
		goto dh
	}
	ax = 47
	aw = sb
	ay = ni
	goto i
sE:
	if 97 < uint32(fX) {
		goto sG
	}
	if fX != 97 {
		e = fX
		goto a
	}
	goto f8
eG:
	Ke = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Ke
	*(*int32)(unsafe.Add(a, _consts[1])) = Ke
	Kf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Kf&223 != 73 {
		e = Kf
		goto a
	}
	Kg = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Kg
	*(*int32)(unsafe.Add(a, _consts[1])) = Kg
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Kh&223 != 84 {
		e = Kh
		goto a
	}
	Ki = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Ki
	*(*int32)(unsafe.Add(a, _consts[1])) = Ki
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Kj&223 != 67 {
		e = Kj
		goto a
	}
	Kk = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Kk
	*(*int32)(unsafe.Add(a, _consts[1])) = Kk
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if sd&223 != 72 {
		e = sd
		goto a
	}
	nl = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = nl
	*(*int32)(unsafe.Add(a, _consts[1])) = nl
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ajD = int32(*(*int8)(unsafe.Add(a, uint32(Kl)+uint32(_consts[5]))))
	if ajD < 0 {
		au = sd
		av = nl
		goto h
	}
	if Kl != 92 {
		aaQ = g
		aaR = d
		aaS = f
		aaT = nl
		goto da
	}
	ax = 58
	aw = sd
	ay = nl
	goto i
sH:
	if ig != 119 {
		e = ig
		goto a
	}
	goto eG
eF:
	J6 = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = J6
	*(*int32)(unsafe.Add(a, _consts[1])) = J6
	J7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if J7&223 != 65 {
		e = J7
		goto a
	}
	J8 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = J8
	*(*int32)(unsafe.Add(a, _consts[1])) = J8
	J9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if J9&223 != 84 {
		e = J9
		goto a
	}
	Ka = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Ka
	*(*int32)(unsafe.Add(a, _consts[1])) = Ka
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Kb&223 != 73 {
		e = Kb
		goto a
	}
	Kc = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Kc
	*(*int32)(unsafe.Add(a, _consts[1])) = Kc
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if sc&223 != 67 {
		e = sc
		goto a
	}
	nk = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = nk
	*(*int32)(unsafe.Add(a, _consts[1])) = nk
	Kd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ajC = int32(*(*int8)(unsafe.Add(a, uint32(Kd)+uint32(_consts[5]))))
	if ajC < 0 {
		au = sc
		av = nk
		goto h
	}
	if Kd != 92 {
		aaL = g
		aaM = d
		aaN = f
		aaO = nk
		goto db
	}
	ax = 57
	aw = sc
	ay = nk
	goto i
lB:
	if 116 < uint32(ig) {
		goto sH
	}
	if ig != 116 {
		e = ig
		goto a
	}
	goto eF
sI:
	if w9 != 40 {
		ab2 = g
		ab3 = d
		ab4 = f
		zX = b
		ab5 = g9
		goto cV
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	sk = 80
	ajQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ajQ&223 != 83 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sk
		aO = g9
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 11
	ajR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if ajR&223 != 69 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sk
		aO = g9
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	ajS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ajS&223 != 84 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sk
		aO = g9
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 13
	ajT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if ajT != 41 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sk
		aO = g9
		goto l
	}
	KQ = 14
	*(*int32)(unsafe.Add(a, _consts[1])) = b + KQ
	ao = g
	ap = d
	aq = f
	ar = b
	as = KQ
	at = 328
	goto g
sJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	sj = 65
	ajM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ajM&223 != 83 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sj
		aO = ha
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 9
	ajN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ajN&223 != 69 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sj
		aO = ha
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	ajO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ajO&223 != 84 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sj
		aO = ha
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 11
	ajP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if ajP != 41 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sj
		aO = ha
		goto l
	}
	KP = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + KP
	ao = g
	ap = d
	aq = f
	ar = b
	as = KP
	at = 327
	goto g
sK:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 7
	si = 55
	ajI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ajI&223 != 83 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = si
		aO = g8
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	ajJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ajJ&223 != 69 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = si
		aO = g8
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 9
	ajK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ajK&223 != 84 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = si
		aO = g8
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	ajL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ajL != 41 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = si
		aO = g8
		goto l
	}
	KO = 11
	*(*int32)(unsafe.Add(a, _consts[1])) = b + KO
	ao = g
	ap = d
	aq = f
	ar = b
	as = KO
	at = 329
	goto g
sL:
	if xa == 40 {
		goto sJ
	}
	abq = g
	abr = d
	abs = f
	zU = b
	abt = ha
	goto c3
sM:
	if w8 == 40 {
		goto sK
	}
	aaC = g
	aaD = d
	aaE = f
	zT = b
	aaF = g8
	goto dd
ga:
	KJ = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = KJ
	*(*int32)(unsafe.Add(a, _consts[1])) = KJ
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KK&223 != 65 {
		e = KK
		goto a
	}
	KL = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = KL
	*(*int32)(unsafe.Add(a, _consts[1])) = KL
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if KM&223 != 84 {
		e = KM
		goto a
	}
	KN = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = KN
	*(*int32)(unsafe.Add(a, _consts[1])) = KN
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if sh&223 != 69 {
		e = sh
		goto a
	}
	ha = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = ha
	*(*int32)(unsafe.Add(a, _consts[1])) = ha
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ajH = int32(*(*int8)(unsafe.Add(a, uint32(xa)+uint32(_consts[5]))))
	if ajH < 0 {
		au = sh
		av = ha
		goto h
	}
	if xa != 92 {
		goto sL
	}
	ax = 65
	aw = sh
	ay = ha
	goto i
sN:
	if g7 != 118 {
		e = g7
		goto a
	}
	goto ga
gb:
	Ky = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Ky
	*(*int32)(unsafe.Add(a, _consts[1])) = Ky
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Kz&223 != 84 {
		e = Kz
		goto a
	}
	KA = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = KA
	*(*int32)(unsafe.Add(a, _consts[1])) = KA
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KB&223 != 69 {
		e = KB
		goto a
	}
	KC = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = KC
	*(*int32)(unsafe.Add(a, _consts[1])) = KC
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if KD&223 != 67 {
		e = KD
		goto a
	}
	KE = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = KE
	*(*int32)(unsafe.Add(a, _consts[1])) = KE
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if KF&223 != 84 {
		e = KF
		goto a
	}
	KG = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = KG
	*(*int32)(unsafe.Add(a, _consts[1])) = KG
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if KH&223 != 69 {
		e = KH
		goto a
	}
	KI = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = KI
	*(*int32)(unsafe.Add(a, _consts[1])) = KI
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if sg&223 != 68 {
		e = sg
		goto a
	}
	g9 = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = g9
	*(*int32)(unsafe.Add(a, _consts[1])) = g9
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajG = int32(*(*int8)(unsafe.Add(a, uint32(w9)+uint32(_consts[5]))))
	if ajG < 0 {
		au = sg
		av = g9
		goto h
	}
	if w9 != 92 {
		goto sI
	}
	ax = 80
	aw = sg
	ay = g9
	goto i
sO:
	if g6 != 111 {
		e = g6
		goto a
	}
	goto gb
gc:
	Kw = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Kw
	*(*int32)(unsafe.Add(a, _consts[1])) = Kw
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sf&223 != 84 {
		e = sf
		goto a
	}
	nm = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = nm
	*(*int32)(unsafe.Add(a, _consts[1])) = nm
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajF = int32(*(*int8)(unsafe.Add(a, uint32(Kx)+uint32(_consts[5]))))
	if ajF < 0 {
		au = sf
		av = nm
		goto h
	}
	if Kx != 92 {
		Z5 = g
		Z6 = d
		Z7 = f
		Z8 = nm
		goto dj
	}
	ax = 45
	aw = sf
	ay = nm
	goto i
sP:
	if 110 < uint32(g7) {
		goto sN
	}
	if g7 != 110 {
		e = g7
		goto a
	}
	goto gc
eE:
	Kp = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Kp
	*(*int32)(unsafe.Add(a, _consts[1])) = Kp
	Kq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Kq&223 != 66 {
		e = Kq
		goto a
	}
	Kr = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Kr
	*(*int32)(unsafe.Add(a, _consts[1])) = Kr
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Ks&223 != 76 {
		e = Ks
		goto a
	}
	Kt = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Kt
	*(*int32)(unsafe.Add(a, _consts[1])) = Kt
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ku&223 != 73 {
		e = Ku
		goto a
	}
	Kv = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Kv
	*(*int32)(unsafe.Add(a, _consts[1])) = Kv
	se = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if se&223 != 67 {
		e = se
		goto a
	}
	g8 = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = g8
	*(*int32)(unsafe.Add(a, _consts[1])) = g8
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ajE = int32(*(*int8)(unsafe.Add(a, uint32(w8)+uint32(_consts[5]))))
	if ajE < 0 {
		au = se
		av = g8
		goto h
	}
	if w8 != 92 {
		goto sM
	}
	ax = 55
	aw = se
	ay = g8
	goto i
sQ:
	if ih != 117 {
		e = ih
		goto a
	}
	goto eE
eD:
	Kn = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Kn
	*(*int32)(unsafe.Add(a, _consts[1])) = Kn
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 79 < uint32(g6) {
		goto sR
	}
	if g6 == 73 {
		goto gd
	}
	if g6 == 79 {
		goto gb
	}
	e = g6
	goto a
lz:
	if 114 < uint32(ih) {
		goto sQ
	}
	if ih != 114 {
		e = ih
		goto a
	}
	goto eD
gd:
	Ko = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Ko
	*(*int32)(unsafe.Add(a, _consts[1])) = Ko
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 86 < uint32(g7) {
		goto sP
	}
	if g7 == 78 {
		goto gc
	}
	if g7 == 86 {
		goto ga
	}
	e = g7
	goto a
sR:
	if 105 < uint32(g6) {
		goto sO
	}
	if g6 != 105 {
		e = g6
		goto a
	}
	goto gd
sS:
	if K5 != 92 {
		abY = g
		abZ = d
		ab0 = f
		zW = b
		ab1 = nn
		goto cW
	}
	sm = 79
	kG = nn
sT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K8 = kG + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = K8
	K9 = 0
	La = kG + 2
	if uint32(a6) <= uint32(La) {
		h = d
		i = K9
		goto b
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(K8))))
	if 95 < uint32(np) {
		goto sU
	}
	if uint32(np) < 65 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sm
		aO = kG
		goto l
	}
	if uint32(np) < 91 {
		goto bm
	}
	if np == 95 {
		goto bm
	}
	aP = S
	aQ = g
	aR = d
	aS = f
	aT = sm
	aO = kG
	goto l
eC:
	K6 = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = K6
	*(*int32)(unsafe.Add(a, _consts[1])) = K6
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if sl&223 != 87 {
		e = sl
		goto a
	}
	no = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = no
	*(*int32)(unsafe.Add(a, _consts[1])) = no
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ajV = int32(*(*int8)(unsafe.Add(a, uint32(K7)+uint32(_consts[5]))))
	if ajV < 0 {
		au = sl
		av = no
		goto h
	}
	if K7 != 92 {
		Xu = g
		Xv = d
		Xw = f
		Xx = no
		goto dP
	}
	ax = 21
	aw = sl
	ay = no
	goto i
sV:
	if ii != 101 {
		e = ii
		goto a
	}
	goto eC
eB:
	KS = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = KS
	*(*int32)(unsafe.Add(a, _consts[1])) = KS
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if KT&223 != 77 {
		e = KT
		goto a
	}
	KU = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = KU
	*(*int32)(unsafe.Add(a, _consts[1])) = KU
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if KV&223 != 69 {
		e = KV
		goto a
	}
	KW = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = KW
	*(*int32)(unsafe.Add(a, _consts[1])) = KW
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KX&223 != 83 {
		e = KX
		goto a
	}
	KY = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = KY
	*(*int32)(unsafe.Add(a, _consts[1])) = KY
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if KZ&223 != 80 {
		e = KZ
		goto a
	}
	K0 = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = K0
	*(*int32)(unsafe.Add(a, _consts[1])) = K0
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if K1&223 != 65 {
		e = K1
		goto a
	}
	K2 = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = K2
	*(*int32)(unsafe.Add(a, _consts[1])) = K2
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if K3&223 != 67 {
		e = K3
		goto a
	}
	K4 = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = K4
	*(*int32)(unsafe.Add(a, _consts[1])) = K4
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if xb&223 != 69 {
		e = xb
		goto a
	}
	nn = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = nn
	*(*int32)(unsafe.Add(a, _consts[1])) = nn
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajU = int32(*(*int8)(unsafe.Add(a, uint32(K5)+uint32(_consts[5]))))
	if 0 <= ajU {
		goto sS
	}
	dk = nn
	dl = xb
	goto y
lx:
	if 97 < uint32(ii) {
		goto sV
	}
	if ii != 97 {
		e = ii
		goto a
	}
	goto eB
bm:
	eE = La
bn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = eE
	*(*int32)(unsafe.Add(a, _consts[1])) = eE
	nq = eE + 1
	if uint32(a6) <= uint32(nq) {
		h = d
		i = K9
		goto b
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if 92 < uint32(ij) {
		goto sW
	}
	if 64 < uint32(ij) {
		goto sX
	}
	if uint32((ij+-48)&255) < 10 {
		eE = nq
		goto bn
	}
	pI = S
	pJ = g
	pK = d
	pL = f
	pM = b
	pN = eE
	goto aH
sU:
	Lb = np + -96
	if 31 < uint32(Lb) {
		goto bm
	}
	if int32(1)<<(uint(Lb)%32)&-134217727 != 0 {
		aP = S
		aQ = g
		aR = d
		aS = f
		aT = sm
		aO = kG
		goto l
	}
	goto bm
sW:
	if 96 < uint32(ij) {
		goto sY
	}
	if ij == 95 {
		eE = nq
		goto bn
	}
	pI = S
	pJ = g
	pK = d
	pL = f
	pM = b
	pN = eE
	goto aH
sX:
	if uint32(ij) <= 90 {
		eE = nq
		goto bn
	}
	if ij == 92 {
		sm = 88
		kG = eE
		goto sT
	}
	pI = S
	pJ = g
	pK = d
	pL = f
	pM = b
	pN = eE
	goto aH
sY:
	if base.I32_extend8_s(ij) < 123 {
		eE = nq
		goto bn
	}
	pI = S
	pJ = g
	pK = d
	pL = f
	pM = b
	pN = eE
	goto aH
ge:
	L2 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = L2
	*(*int32)(unsafe.Add(a, _consts[1])) = L2
	Ma = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Ma&223 != 84 {
		e = Ma
		goto a
	}
	Mb = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Mb
	*(*int32)(unsafe.Add(a, _consts[1])) = Mb
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 69 < uint32(il) {
		goto sZ
	}
	switch il + -65 {
	case 0:
		goto gf
	default:
		e = il
		goto a
	case 4:
		goto gg
	}
s0:
	ax = 89
	aw = sq
	ay = nu
	goto i
s1:
	ax = 85
	aw = sn
	ay = nr
	goto i
gh:
	Lz = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Lz
	*(*int32)(unsafe.Add(a, _consts[1])) = Lz
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 84 < uint32(eF) {
		goto s2
	}
	if 67 < uint32(eF) {
		goto s3
	}
	if eF == 67 {
		goto gi
	}
	e = eF
	goto a
gj:
	Lt = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Lt
	*(*int32)(unsafe.Add(a, _consts[1])) = Lt
	Lu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Lu&223 != 83 {
		e = Lu
		goto a
	}
	Lv = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Lv
	*(*int32)(unsafe.Add(a, _consts[1])) = Lv
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Lw&223 != 69 {
		e = Lw
		goto a
	}
	Lx = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Lx
	*(*int32)(unsafe.Add(a, _consts[1])) = Lx
	so = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if so&223 != 84 {
		e = so
		goto a
	}
	ns = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = ns
	*(*int32)(unsafe.Add(a, _consts[1])) = ns
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajX = int32(*(*int8)(unsafe.Add(a, uint32(Ly)+uint32(_consts[5]))))
	if ajX < 0 {
		au = so
		av = ns
		goto h
	}
	if Ly != 92 {
		ZV = g
		ZW = d
		ZX = f
		ZY = ns
		goto dl
	}
	ax = 43
	aw = so
	ay = ns
	goto i
s4:
	if dB == 110 {
		goto gh
	}
	if dB != 115 {
		e = dB
		goto a
	}
	goto gj
gk:
	Ld = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Ld
	*(*int32)(unsafe.Add(a, _consts[1])) = Ld
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Le&223 != 80 {
		e = Le
		goto a
	}
	Lf = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Lf
	*(*int32)(unsafe.Add(a, _consts[1])) = Lf
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Lg&223 != 76 {
		e = Lg
		goto a
	}
	Lh = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Lh
	*(*int32)(unsafe.Add(a, _consts[1])) = Lh
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Li&223 != 69 {
		e = Li
		goto a
	}
	Lj = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Lj
	*(*int32)(unsafe.Add(a, _consts[1])) = Lj
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Lk&223 != 77 {
		e = Lk
		goto a
	}
	Ll = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Ll
	*(*int32)(unsafe.Add(a, _consts[1])) = Ll
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Lm&223 != 69 {
		e = Lm
		goto a
	}
	Ln = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Ln
	*(*int32)(unsafe.Add(a, _consts[1])) = Ln
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Lo&223 != 78 {
		e = Lo
		goto a
	}
	Lp = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = Lp
	*(*int32)(unsafe.Add(a, _consts[1])) = Lp
	Lq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Lq&223 != 84 {
		e = Lq
		goto a
	}
	Lr = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = Lr
	*(*int32)(unsafe.Add(a, _consts[1])) = Lr
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if sn&223 != 83 {
		e = sn
		goto a
	}
	nr = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = nr
	*(*int32)(unsafe.Add(a, _consts[1])) = nr
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ajW = int32(*(*int8)(unsafe.Add(a, uint32(Ls)+uint32(_consts[5]))))
	if ajW < 0 {
		au = sn
		av = nr
		goto h
	}
	if Ls == 92 {
		goto s1
	}
	acy = g
	acz = d
	acA = f
	acB = nr
	goto cR
lt:
	if 109 < uint32(dB) {
		goto s4
	}
	if dB == 102 {
		goto lv
	}
	if dB != 109 {
		e = dB
		goto a
	}
	goto gk
lu:
	if dB == 77 {
		goto gk
	}
	if uint32(dB) < 79 {
		goto gh
	}
	if dB == 83 {
		goto gj
	}
	e = dB
	goto a
s5:
	ax = 78
	aw = sp
	ay = nt
	goto i
s6:
	if 96 < uint32(ik) {
		goto s7
	}
	if ik != 95 {
		pA = g
		pB = d
		pC = f
		pD = gA
		goto aJ
	}
	LT = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = LT
	*(*int32)(unsafe.Add(a, _consts[1])) = LT
	LU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if LU&223 != 79 {
		e = LU
		goto a
	}
	LV = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = LV
	*(*int32)(unsafe.Add(a, _consts[1])) = LV
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if LW&223 != 78 {
		e = LW
		goto a
	}
	LX = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = LX
	*(*int32)(unsafe.Add(a, _consts[1])) = LX
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if LY&223 != 67 {
		e = LY
		goto a
	}
	LZ = b + 11
	*(*int32)(unsafe.Add(a, _consts[12])) = LZ
	*(*int32)(unsafe.Add(a, _consts[1])) = LZ
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if sq&223 != 69 {
		e = sq
		goto a
	}
	nu = b + 12
	*(*int32)(unsafe.Add(a, _consts[12])) = nu
	*(*int32)(unsafe.Add(a, _consts[1])) = nu
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ajZ = int32(*(*int8)(unsafe.Add(a, uint32(L0)+uint32(_consts[5]))))
	if ajZ < 0 {
		au = sq
		av = nu
		goto h
	}
	if L0 == 92 {
		goto s0
	}
	abk = g
	abl = d
	abm = f
	abn = nu
	goto c4
s8:
	if uint32(ik) < 91 {
		au = kH
		av = gA
		goto h
	}
	if ik != 92 {
		pA = g
		pB = d
		pC = f
		pD = gA
		goto aJ
	}
	ax = 64
	aw = kH
	ay = gA
	goto i
gl:
	LH = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = LH
	*(*int32)(unsafe.Add(a, _consts[1])) = LH
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LI&223 != 69 {
		e = LI
		goto a
	}
	LJ = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = LJ
	*(*int32)(unsafe.Add(a, _consts[1])) = LJ
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if LK&223 != 82 {
		e = LK
		goto a
	}
	LL = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = LL
	*(*int32)(unsafe.Add(a, _consts[1])) = LL
	LM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if LM&223 != 70 {
		e = LM
		goto a
	}
	LN = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = LN
	*(*int32)(unsafe.Add(a, _consts[1])) = LN
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if LO&223 != 65 {
		e = LO
		goto a
	}
	LP = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = LP
	*(*int32)(unsafe.Add(a, _consts[1])) = LP
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if LQ&223 != 67 {
		e = LQ
		goto a
	}
	LR = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = LR
	*(*int32)(unsafe.Add(a, _consts[1])) = LR
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if sp&223 != 69 {
		e = sp
		goto a
	}
	nt = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = nt
	*(*int32)(unsafe.Add(a, _consts[1])) = nt
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajY = int32(*(*int8)(unsafe.Add(a, uint32(LS)+uint32(_consts[5]))))
	if ajY < 0 {
		au = sp
		av = nt
		goto h
	}
	if LS == 92 {
		goto s5
	}
	WL = g
	WM = d
	WN = f
	WO = nt
	goto dX
s9:
	if eF == 115 {
		goto ge
	}
	if 117 <= uint32(eF) {
		e = eF
		goto a
	}
	goto gl
gi:
	LA = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = LA
	*(*int32)(unsafe.Add(a, _consts[1])) = LA
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LB&223 != 76 {
		e = LB
		goto a
	}
	LC = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = LC
	*(*int32)(unsafe.Add(a, _consts[1])) = LC
	LD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if LD&223 != 85 {
		e = LD
		goto a
	}
	LE = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = LE
	*(*int32)(unsafe.Add(a, _consts[1])) = LE
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if LF&223 != 68 {
		e = LF
		goto a
	}
	LG = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = LG
	*(*int32)(unsafe.Add(a, _consts[1])) = LG
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if kH&223 != 69 {
		e = kH
		goto a
	}
	gA = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = gA
	*(*int32)(unsafe.Add(a, _consts[1])) = gA
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if 92 < uint32(ik) {
		goto s6
	}
	if 64 < uint32(ik) {
		goto s8
	}
	if uint32((ik+-48)&255) < 10 {
		dk = gA
		dl = kH
		goto y
	}
	pA = g
	pB = d
	pC = f
	pD = gA
	goto aJ
s2:
	if 114 < uint32(eF) {
		goto s9
	}
	if eF != 99 {
		e = eF
		goto a
	}
	goto gi
s3:
	if uint32(eF) < 83 {
		e = eF
		goto a
	}
	if eF == 84 {
		goto gl
	}
	goto ge
s7:
	if base.I32_extend8_s(ik) < 123 {
		dk = gA
		dl = kH
		goto y
	}
	pA = g
	pB = d
	pC = f
	pD = gA
	goto aJ
ta:
	ax = 86
	aw = sr
	ay = nv
	goto i
gg:
	Mm = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Mm
	*(*int32)(unsafe.Add(a, _consts[1])) = Mm
	Mn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Mn&223 != 65 {
		e = Mn
		goto a
	}
	Mo = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Mo
	*(*int32)(unsafe.Add(a, _consts[1])) = Mo
	Mp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Mp&223 != 68 {
		e = Mp
		goto a
	}
	Mq = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Mq
	*(*int32)(unsafe.Add(a, _consts[1])) = Mq
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Mr&223 != 79 {
		e = Mr
		goto a
	}
	Ms = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = Ms
	*(*int32)(unsafe.Add(a, _consts[1])) = Ms
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ss&223 != 70 {
		e = ss
		goto a
	}
	nw = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = nw
	*(*int32)(unsafe.Add(a, _consts[1])) = nw
	Mt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aj1 = int32(*(*int8)(unsafe.Add(a, uint32(Mt)+uint32(_consts[5]))))
	if aj1 < 0 {
		au = ss
		av = nw
		goto h
	}
	if Mt == 92 {
		goto tb
	}
	ZQ = g
	ZR = d
	ZS = f
	ZT = nw
	goto dm
tc:
	if il != 101 {
		e = il
		goto a
	}
	goto gg
gf:
	Mc = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Mc
	*(*int32)(unsafe.Add(a, _consts[1])) = Mc
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Md&223 != 78 {
		e = Md
		goto a
	}
	Me = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Me
	*(*int32)(unsafe.Add(a, _consts[1])) = Me
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Mf&223 != 67 {
		e = Mf
		goto a
	}
	Mg = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Mg
	*(*int32)(unsafe.Add(a, _consts[1])) = Mg
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Mh&223 != 69 {
		e = Mh
		goto a
	}
	Mi = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = Mi
	*(*int32)(unsafe.Add(a, _consts[1])) = Mi
	Mj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Mj&223 != 79 {
		e = Mj
		goto a
	}
	Mk = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = Mk
	*(*int32)(unsafe.Add(a, _consts[1])) = Mk
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if sr&223 != 70 {
		e = sr
		goto a
	}
	nv = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = nv
	*(*int32)(unsafe.Add(a, _consts[1])) = nv
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aj0 = int32(*(*int8)(unsafe.Add(a, uint32(Ml)+uint32(_consts[5]))))
	if aj0 < 0 {
		au = sr
		av = nv
		goto h
	}
	if Ml == 92 {
		goto ta
	}
	Yj = g
	Yk = d
	Yl = f
	Ym = nv
	goto dF
sZ:
	if 97 < uint32(il) {
		goto tc
	}
	if il != 97 {
		e = il
		goto a
	}
	goto gf
tb:
	ax = 77
	aw = ss
	ay = nw
	goto i
eA:
	ME = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = ME
	*(*int32)(unsafe.Add(a, _consts[1])) = ME
	MF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if MF&223 != 84 {
		e = MF
		goto a
	}
	MG = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = MG
	*(*int32)(unsafe.Add(a, _consts[1])) = MG
	su = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if su&223 != 79 {
		e = su
		goto a
	}
	nz = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = nz
	*(*int32)(unsafe.Add(a, _consts[1])) = nz
	MH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aj4 = int32(*(*int8)(unsafe.Add(a, uint32(MH)+uint32(_consts[5]))))
	if aj4 < 0 {
		au = su
		av = nz
		goto h
	}
	if MH != 92 {
		Ye = g
		Yf = d
		Yg = f
		Yh = nz
		goto dG
	}
	ax = 32
	aw = su
	ay = nz
	goto i
td:
	if im != 111 {
		e = im
		goto a
	}
	goto eA
ez:
	Mw = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Mw
	*(*int32)(unsafe.Add(a, _consts[1])) = Mw
	Mx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Mx&223 != 79 {
		e = Mx
		goto a
	}
	My = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = My
	*(*int32)(unsafe.Add(a, _consts[1])) = My
	Mz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Mz&223 != 66 {
		e = Mz
		goto a
	}
	MA = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = MA
	*(*int32)(unsafe.Add(a, _consts[1])) = MA
	MB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if MB&223 != 65 {
		e = MB
		goto a
	}
	MC = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = MC
	*(*int32)(unsafe.Add(a, _consts[1])) = MC
	st = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if st&223 != 76 {
		e = st
		goto a
	}
	ny = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = ny
	*(*int32)(unsafe.Add(a, _consts[1])) = ny
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aj3 = int32(*(*int8)(unsafe.Add(a, uint32(MD)+uint32(_consts[5]))))
	if aj3 < 0 {
		au = st
		av = ny
		goto h
	}
	if MD != 92 {
		aax = g
		aay = d
		aaz = f
		aaA = ny
		goto de
	}
	ax = 54
	aw = st
	ay = ny
	goto i
lr:
	if 108 < uint32(im) {
		goto td
	}
	if im != 108 {
		e = im
		goto a
	}
	goto ez
te:
	ax = 72
	aw = sv
	ay = nB
	goto i
gm:
	MW = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = MW
	*(*int32)(unsafe.Add(a, _consts[1])) = MW
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if in&223 != 82 {
		e = in
		goto a
	}
	eG = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = eG
	*(*int32)(unsafe.Add(a, _consts[1])) = eG
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 92 < uint32(e9) {
		goto tf
	}
	if 68 < uint32(e9) {
		goto tg
	}
	if uint32(e9) < 48 {
		lw = g
		lx = d
		ly = f
		lz = eG
		goto ao
	}
	if uint32((e9+-65)&255) < 249 {
		dk = eG
		dl = in
		goto y
	}
	lw = g
	lx = d
	ly = f
	lz = eG
	goto ao
gn:
	MK = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = MK
	*(*int32)(unsafe.Add(a, _consts[1])) = MK
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ML&223 != 78 {
		e = ML
		goto a
	}
	MM = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = MM
	*(*int32)(unsafe.Add(a, _consts[1])) = MM
	MN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if MN&223 != 67 {
		e = MN
		goto a
	}
	MO = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = MO
	*(*int32)(unsafe.Add(a, _consts[1])) = MO
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if MP&223 != 84 {
		e = MP
		goto a
	}
	MQ = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = MQ
	*(*int32)(unsafe.Add(a, _consts[1])) = MQ
	MR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if MR&223 != 73 {
		e = MR
		goto a
	}
	MS = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = MS
	*(*int32)(unsafe.Add(a, _consts[1])) = MS
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if MT&223 != 79 {
		e = MT
		goto a
	}
	MU = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = MU
	*(*int32)(unsafe.Add(a, _consts[1])) = MU
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if sv&223 != 78 {
		e = sv
		goto a
	}
	nB = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = nB
	*(*int32)(unsafe.Add(a, _consts[1])) = nB
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aj6 = int32(*(*int8)(unsafe.Add(a, uint32(MV)+uint32(_consts[5]))))
	if aj6 < 0 {
		au = sv
		av = nB
		goto h
	}
	if MV == 92 {
		goto te
	}
	acP = g
	acQ = d
	acR = f
	acS = nB
	goto cP
th:
	if dC == 111 {
		goto gm
	}
	if dC != 117 {
		e = dC
		goto a
	}
	goto gn
gp:
	nA = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = nA
	*(*int32)(unsafe.Add(a, _consts[1])) = nA
	MJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aj5 = int32(*(*int8)(unsafe.Add(a, uint32(MJ)+uint32(_consts[5]))))
	if aj5 < 0 {
		au = dC
		av = nA
		goto h
	}
	if MJ != 92 {
		WB = g
		WC = d
		WD = f
		WE = nA
		goto dZ
	}
	ax = 10
	aw = dC
	ay = nA
	goto i
ll:
	if 110 < uint32(dC) {
		goto th
	}
	if dC == 105 {
		goto ln
	}
	if dC != 110 {
		e = dC
		goto a
	}
	goto gp
lm:
	if dC == 78 {
		goto gp
	}
	if uint32(dC) < 80 {
		goto gm
	}
	if dC == 85 {
		goto gn
	}
	e = dC
	goto a
gq:
	MX = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = MX
	*(*int32)(unsafe.Add(a, _consts[1])) = MX
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if MY&223 != 65 {
		e = MY
		goto a
	}
	MZ = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = MZ
	*(*int32)(unsafe.Add(a, _consts[1])) = MZ
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if M0&223 != 67 {
		e = M0
		goto a
	}
	M1 = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = M1
	*(*int32)(unsafe.Add(a, _consts[1])) = M1
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if sw&223 != 72 {
		e = sw
		goto a
	}
	nC = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = nC
	*(*int32)(unsafe.Add(a, _consts[1])) = nC
	M2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aj7 = int32(*(*int8)(unsafe.Add(a, uint32(M2)+uint32(_consts[5]))))
	if aj7 < 0 {
		au = sw
		av = nC
		goto h
	}
	if M2 != 92 {
		abf = g
		abg = d
		abh = f
		abi = nC
		goto c5
	}
	ax = 63
	aw = sw
	ay = nC
	goto i
tf:
	if 100 < uint32(e9) {
		goto ti
	}
	if e9 == 95 {
		au = in
		av = eG
		goto h
	}
	if 96 < uint32(e9) {
		dk = eG
		dl = in
		goto y
	}
	lw = g
	lx = d
	ly = f
	lz = eG
	goto ao
tg:
	if e9 == 69 {
		goto gq
	}
	if uint32(e9) < 91 {
		au = in
		av = eG
		goto h
	}
	if e9 != 92 {
		lw = g
		lx = d
		ly = f
		lz = eG
		goto ao
	}
	ax = 20
	aw = in
	ay = eG
	goto i
ti:
	if e9 == 101 {
		goto gq
	}
	if base.I32_extend8_s(e9) < 123 {
		dk = eG
		dl = in
		goto y
	}
	lw = g
	lx = d
	ly = f
	lz = eG
	goto ao
gr:
	M8 = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = M8
	*(*int32)(unsafe.Add(a, _consts[1])) = M8
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if sx&223 != 89 {
		e = sx
		goto a
	}
	nD = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = nD
	*(*int32)(unsafe.Add(a, _consts[1])) = nD
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aj8 = int32(*(*int8)(unsafe.Add(a, uint32(M9)+uint32(_consts[5]))))
	if aj8 < 0 {
		au = sx
		av = nD
		goto h
	}
	if M9 != 92 {
		aba = g
		abb = d
		abc = f
		abd = nD
		goto c6
	}
	ax = 62
	aw = sx
	ay = nD
	goto i
lo:
	if 107 < uint32(fa) {
		goto tj
	}
	if fa == 95 {
		au = io
		av = eH
		goto h
	}
	if 96 < uint32(fa) {
		dk = eH
		dl = io
		goto y
	}
	lE = g
	lF = d
	lG = f
	lH = eH
	goto am
lp:
	if fa == 76 {
		goto gr
	}
	if uint32(fa) < 91 {
		au = io
		av = eH
		goto h
	}
	if fa != 92 {
		lE = g
		lF = d
		lG = f
		lH = eH
		goto am
	}
	ax = 42
	aw = io
	ay = eH
	goto i
tj:
	if fa == 108 {
		goto gr
	}
	if base.I32_extend8_s(fa) < 123 {
		dk = eH
		dl = io
		goto y
	}
	lE = g
	lF = d
	lG = f
	lH = eH
	goto am
cb:
	ai = S
	C = g
	j = d
	D = f
	aU = dn
	sJ = xd
	is = xc
	nP = bX
	ak = cm
	d9 = xe
	aV = do
	aW = T
	aX = fc
	aY = n
	aZ = dp
	a0 = dq
	a1 = dr
	a2 = ds
	ea = dz
	a3 = s
	a4 = o
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch sJ {
	case 0:
		goto tk
	case 1:
		goto tl
	default:
	}
	s5 = is + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = s5
	if uint32(nP+32) <= uint32(is+2) {
		h = j
		i = ak
		goto b
	}
	PR = int32(*(*uint8)(unsafe.Add(a, uint32(s5))))
	if PR != 42 {
		goto tm
	}
	xH = s5
	xI = d9
	xJ = ea
gs:
	bt = xH
	bu = xI
	bv = xJ
n:
	PS = 0
	PT = bt
	s7 = bu
	s8 = bv
tn:
	xL = PS
	s9 = PT
gt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch xL {
	case 0:
		goto to
	default:
	}
	PV = *(*int32)(unsafe.Add(a, _consts[4]))
	jU = s9 + 1
tp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jU
	if uint32(PV+32) <= uint32(jU+1) {
		h = j
		i = ak
		goto b
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(jU))))
	if 42 < uint32(ta) {
		goto tq
	}
	if ta == 42 {
		jU = jU + 1
		goto tp
	}
	if ta == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = s7
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = s8
		ag = a3
		ah = a4
		goto e
	}
tr:
	xL = 0
	s9 = jU
	goto gt
gu:
	xd = 0
	xe = Op
	goto cb
gv:
	Op = 4
	goto gu
ts:
	xd = 1
	xe = NH
	goto cb
tt:
	ax = 51
	aw = sH
	ay = nN
	goto i
tu:
	ax = 84
	aw = sI
	ay = nO
	goto i
tv:
	ax = 83
	aw = sD
	ay = nJ
	goto i
tw:
	ax = 76
	aw = sF
	ay = nL
	goto i
tx:
	ax = 71
	aw = sG
	ay = nM
	goto i
gw:
	Oj = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Oj
	*(*int32)(unsafe.Add(a, _consts[1])) = Oj
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Ok&223 != 65 {
		e = Ok
		goto a
	}
	Ol = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = Ol
	*(*int32)(unsafe.Add(a, _consts[1])) = Ol
	Om = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Om&223 != 67 {
		e = Om
		goto a
	}
	On = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = On
	*(*int32)(unsafe.Add(a, _consts[1])) = On
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if sI&223 != 72 {
		e = sI
		goto a
	}
	nO = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = nO
	*(*int32)(unsafe.Add(a, _consts[1])) = nO
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	akj = int32(*(*int8)(unsafe.Add(a, uint32(Oo)+uint32(_consts[5]))))
	if akj < 0 {
		au = sI
		av = nO
		goto h
	}
	if Oo == 92 {
		goto tu
	}
	abT = g
	abU = d
	abV = f
	abW = nO
	goto cX
ty:
	if 100 < uint32(fd) {
		goto tz
	}
	if fd == 95 {
		au = ir
		av = eJ
		goto h
	}
	if 96 < uint32(fd) {
		dk = eJ
		dl = ir
		goto y
	}
	lI = g
	lJ = d
	lK = f
	lL = eJ
	goto al
tA:
	if fd == 69 {
		goto gw
	}
	if uint32(fd) < 91 {
		au = ir
		av = eJ
		goto h
	}
	if fd != 92 {
		lI = g
		lJ = d
		lK = f
		lL = eJ
		goto al
	}
	ax = 52
	aw = ir
	ay = eJ
	goto i
gx:
	Oh = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Oh
	*(*int32)(unsafe.Add(a, _consts[1])) = Oh
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if sH&223 != 70 {
		e = sH
		goto a
	}
	nN = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = nN
	*(*int32)(unsafe.Add(a, _consts[1])) = nN
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aki = int32(*(*int8)(unsafe.Add(a, uint32(Oi)+uint32(_consts[5]))))
	if aki < 0 {
		au = sH
		av = nN
		goto h
	}
	if Oi == 92 {
		goto tt
	}
	aaq = g
	aar = d
	aas = f
	zS = b
	aat = nN
	goto df
tB:
	if fc != 47 {
		e = fc
		goto a
	}
	xd = 2
	xe = 4
	goto cb
gy:
	N9 = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = N9
	*(*int32)(unsafe.Add(a, _consts[1])) = N9
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Oa&223 != 72 {
		e = Oa
		goto a
	}
	Ob = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Ob
	*(*int32)(unsafe.Add(a, _consts[1])) = Ob
	Oc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Oc&223 != 73 {
		e = Oc
		goto a
	}
	Od = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Od
	*(*int32)(unsafe.Add(a, _consts[1])) = Od
	Oe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Oe&223 != 76 {
		e = Oe
		goto a
	}
	Of = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Of
	*(*int32)(unsafe.Add(a, _consts[1])) = Of
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if sG&223 != 69 {
		e = sG
		goto a
	}
	nM = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = nM
	*(*int32)(unsafe.Add(a, _consts[1])) = nM
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	akh = int32(*(*int8)(unsafe.Add(a, uint32(Og)+uint32(_consts[5]))))
	if akh < 0 {
		au = sG
		av = nM
		goto h
	}
	if Og == 92 {
		goto tx
	}
	ZJ = g
	ZK = d
	ZL = f
	ZM = nM
	goto dn
gz:
	NZ = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = NZ
	*(*int32)(unsafe.Add(a, _consts[1])) = NZ
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N0&223 != 87 {
		e = N0
		goto a
	}
	N1 = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = N1
	*(*int32)(unsafe.Add(a, _consts[1])) = N1
	N2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if N2&223 != 73 {
		e = N2
		goto a
	}
	N3 = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = N3
	*(*int32)(unsafe.Add(a, _consts[1])) = N3
	N4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if N4&223 != 84 {
		e = N4
		goto a
	}
	N5 = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = N5
	*(*int32)(unsafe.Add(a, _consts[1])) = N5
	N6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if N6&223 != 67 {
		e = N6
		goto a
	}
	N7 = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = N7
	*(*int32)(unsafe.Add(a, _consts[1])) = N7
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if sF&223 != 72 {
		e = sF
		goto a
	}
	nL = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = nL
	*(*int32)(unsafe.Add(a, _consts[1])) = nL
	N8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	akg = int32(*(*int8)(unsafe.Add(a, uint32(N8)+uint32(_consts[5]))))
	if akg < 0 {
		au = sF
		av = nL
		goto h
	}
	if N8 == 92 {
		goto tw
	}
	ZE = g
	ZF = d
	ZG = f
	ZH = nL
	goto do
gA:
	NX = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = NX
	*(*int32)(unsafe.Add(a, _consts[1])) = NX
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sE&223 != 70 {
		e = sE
		goto a
	}
	nK = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = nK
	*(*int32)(unsafe.Add(a, _consts[1])) = nK
	NY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akf = int32(*(*int8)(unsafe.Add(a, uint32(NY)+uint32(_consts[5]))))
	if akf < 0 {
		au = sE
		av = nK
		goto h
	}
	if NY != 92 {
		Zz = g
		ZA = d
		ZB = f
		ZC = nK
		goto dp
	}
	ax = 41
	aw = sE
	ay = nK
	goto i
gB:
	NU = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = NU
	*(*int32)(unsafe.Add(a, _consts[1])) = NU
	NV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NV&223 != 79 {
		e = NV
		goto a
	}
	NW = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = NW
	*(*int32)(unsafe.Add(a, _consts[1])) = NW
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ir&223 != 82 {
		e = ir
		goto a
	}
	eJ = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = eJ
	*(*int32)(unsafe.Add(a, _consts[1])) = eJ
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if 92 < uint32(fd) {
		goto ty
	}
	if 68 < uint32(fd) {
		goto tA
	}
	if uint32(fd) < 48 {
		lI = g
		lJ = d
		lK = f
		lL = eJ
		goto al
	}
	if uint32((fd+-65)&255) < 249 {
		dk = eJ
		dl = ir
		goto y
	}
	lI = g
	lJ = d
	lK = f
	lL = eJ
	goto al
gC:
	NI = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = NI
	*(*int32)(unsafe.Add(a, _consts[1])) = NI
	NJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NJ&223 != 69 {
		e = NJ
		goto a
	}
	NK = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = NK
	*(*int32)(unsafe.Add(a, _consts[1])) = NK
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if NL&223 != 67 {
		e = NL
		goto a
	}
	NM = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = NM
	*(*int32)(unsafe.Add(a, _consts[1])) = NM
	NN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if NN&223 != 76 {
		e = NN
		goto a
	}
	NO = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = NO
	*(*int32)(unsafe.Add(a, _consts[1])) = NO
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if NP&223 != 65 {
		e = NP
		goto a
	}
	NQ = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = NQ
	*(*int32)(unsafe.Add(a, _consts[1])) = NQ
	NR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if NR&223 != 82 {
		e = NR
		goto a
	}
	NS = b + 9
	*(*int32)(unsafe.Add(a, _consts[12])) = NS
	*(*int32)(unsafe.Add(a, _consts[1])) = NS
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if sD&223 != 69 {
		e = sD
		goto a
	}
	nJ = b + 10
	*(*int32)(unsafe.Add(a, _consts[12])) = nJ
	*(*int32)(unsafe.Add(a, _consts[1])) = nJ
	NT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ake = int32(*(*int8)(unsafe.Add(a, uint32(NT)+uint32(_consts[5]))))
	if ake < 0 {
		au = sD
		av = nJ
		goto h
	}
	if NT == 92 {
		goto tv
	}
	Zu = g
	Zv = d
	Zw = f
	Zx = nJ
	goto dq
tC:
	if 35 < uint32(fc) {
		goto tB
	}
	NH = 4
	switch fc + -32 {
	case 0:
		Op = NH
		goto gu
	default:
		e = fc
		goto a
	case 3:
		goto ts
	}
tD:
	if fc == 13 {
		goto gv
	}
	e = fc
	goto a
tE:
	if 104 < uint32(fb) {
		goto tF
	}
	if fb == 95 {
		au = iq
		av = eI
		goto h
	}
	if 96 < uint32(fb) {
		dk = eI
		dl = iq
		goto y
	}
	lA = g
	lB = d
	lC = f
	lD = eI
	goto an
tG:
	if fb == 73 {
		goto gx
	}
	if uint32(fb) < 91 {
		au = iq
		av = eI
		goto h
	}
	if fb != 92 {
		lA = g
		lB = d
		lC = f
		lD = eI
		goto an
	}
	ax = 29
	aw = iq
	ay = eI
	goto i
gD:
	Nz = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Nz
	*(*int32)(unsafe.Add(a, _consts[1])) = Nz
	NA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if NA&223 != 69 {
		e = NA
		goto a
	}
	NB = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = NB
	*(*int32)(unsafe.Add(a, _consts[1])) = NB
	NC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NC&223 != 78 {
		e = NC
		goto a
	}
	ND = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = ND
	*(*int32)(unsafe.Add(a, _consts[1])) = ND
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if NE&223 != 68 {
		e = NE
		goto a
	}
	NF = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = NF
	*(*int32)(unsafe.Add(a, _consts[1])) = NF
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if sC&223 != 83 {
		e = sC
		goto a
	}
	nI = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = nI
	*(*int32)(unsafe.Add(a, _consts[1])) = nI
	NG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	akd = int32(*(*int8)(unsafe.Add(a, uint32(NG)+uint32(_consts[5]))))
	if akd < 0 {
		au = sC
		av = nI
		goto h
	}
	if NG != 92 {
		aa5 = g
		aa6 = d
		aa7 = f
		aa8 = nI
		goto c7
	}
	ax = 61
	aw = sC
	ay = nI
	goto i
tH:
	if hd != 116 {
		e = hd
		goto a
	}
	goto gD
ex:
	Nv = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Nv
	*(*int32)(unsafe.Add(a, _consts[1])) = Nv
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nw&223 != 65 {
		e = Nw
		goto a
	}
	Nx = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Nx
	*(*int32)(unsafe.Add(a, _consts[1])) = Nx
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if sB&223 != 76 {
		e = sB
		goto a
	}
	nH = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = nH
	*(*int32)(unsafe.Add(a, _consts[1])) = nH
	Ny = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	akc = int32(*(*int8)(unsafe.Add(a, uint32(Ny)+uint32(_consts[5]))))
	if akc < 0 {
		au = sB
		av = nH
		goto h
	}
	if Ny != 92 {
		X4 = g
		X5 = d
		X6 = f
		X7 = nH
		goto dI
	}
	ax = 30
	aw = sB
	ay = nH
	goto i
gE:
	Nt = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Nt
	*(*int32)(unsafe.Add(a, _consts[1])) = Nt
	Nu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Nu&223 != 77 {
		e = Nu
		goto a
	}
	xc = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = xc
	*(*int32)(unsafe.Add(a, _consts[1])) = xc
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 31 < uint32(fc) {
		goto tC
	}
	if 10 < uint32(fc) {
		goto tD
	}
	if uint32(fc) < 9 {
		e = fc
		goto a
	}
	goto gv
tI:
	if hc != 117 {
		e = hc
		goto a
	}
	goto gE
tJ:
	switch ip + -100 {
	case 0:
		goto gC
	case 1, 3, 4:
		e = ip
		goto a
	case 2:
		goto gB
	case 5:
		goto gA
	default:
	}
	switch ip + -83 {
	case 0:
		goto gz
	case 1, 2, 3:
		e = ip
		goto a
	case 4:
		goto gy
	default:
	}
	switch ip + -115 {
	case 0:
		goto gz
	default:
		e = ip
		goto a
	case 4:
		goto gy
	}
ev:
	Nn = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Nn
	*(*int32)(unsafe.Add(a, _consts[1])) = Nn
	No = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if No&223 != 80 {
		e = No
		goto a
	}
	Np = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Np
	*(*int32)(unsafe.Add(a, _consts[1])) = Np
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Nq&223 != 84 {
		e = Nq
		goto a
	}
	Nr = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Nr
	*(*int32)(unsafe.Add(a, _consts[1])) = Nr
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sA&223 != 89 {
		e = sA
		goto a
	}
	nG = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = nG
	*(*int32)(unsafe.Add(a, _consts[1])) = nG
	Ns = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akb = int32(*(*int8)(unsafe.Add(a, uint32(Ns)+uint32(_consts[5]))))
	if akb < 0 {
		au = sA
		av = nG
		goto h
	}
	if Ns != 92 {
		Zp = g
		Zq = d
		Zr = f
		Zs = nG
		goto dr
	}
	ax = 40
	aw = sA
	ay = nG
	goto i
eu:
	Nk = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Nk
	*(*int32)(unsafe.Add(a, _consts[1])) = Nk
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nl&223 != 83 {
		e = Nl
		goto a
	}
	Nm = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Nm
	*(*int32)(unsafe.Add(a, _consts[1])) = Nm
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if iq&223 != 69 {
		e = iq
		goto a
	}
	eI = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = eI
	*(*int32)(unsafe.Add(a, _consts[1])) = eI
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 92 < uint32(fb) {
		goto tE
	}
	if 72 < uint32(fb) {
		goto tG
	}
	if uint32(fb) < 48 {
		lA = g
		lB = d
		lC = f
		lD = eI
		goto an
	}
	if uint32((fb+-65)&255) < 249 {
		dk = eI
		dl = iq
		goto y
	}
	lA = g
	lB = d
	lC = f
	lD = eI
	goto an
ey:
	Nh = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Nh
	*(*int32)(unsafe.Add(a, _consts[1])) = Nh
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 84 < uint32(hd) {
		goto tK
	}
	if hd == 73 {
		goto gF
	}
	if hd == 84 {
		goto gD
	}
	e = hd
	goto a
ew:
	Nf = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Nf
	*(*int32)(unsafe.Add(a, _consts[1])) = Nf
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 85 < uint32(hc) {
		goto tL
	}
	if hc == 68 {
		goto gG
	}
	if hc == 85 {
		goto gE
	}
	e = hc
	goto a
gG:
	Ng = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Ng
	*(*int32)(unsafe.Add(a, _consts[1])) = Ng
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	switch ip + -68 {
	case 0:
		goto gC
	case 1, 3, 4:
		e = ip
		goto a
	case 2:
		goto gB
	case 5:
		goto gA
	default:
		goto tJ
	}
tL:
	if 100 < uint32(hc) {
		goto tI
	}
	if hc != 100 {
		e = hc
		goto a
	}
	goto gG
gF:
	Ni = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Ni
	*(*int32)(unsafe.Add(a, _consts[1])) = Ni
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if sz&223 != 84 {
		e = sz
		goto a
	}
	nF = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = nF
	*(*int32)(unsafe.Add(a, _consts[1])) = nF
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aka = int32(*(*int8)(unsafe.Add(a, uint32(Nj)+uint32(_consts[5]))))
	if aka < 0 {
		au = sz
		av = nF
		goto h
	}
	if Nj != 92 {
		X9 = g
		Ya = d
		Yb = f
		Yc = nF
		goto dH
	}
	ax = 31
	aw = sz
	ay = nF
	goto i
tK:
	if 105 < uint32(hd) {
		goto tH
	}
	if hd != 105 {
		e = hd
		goto a
	}
	goto gF
tF:
	if fb == 105 {
		goto gx
	}
	if base.I32_extend8_s(fb) < 123 {
		dk = eI
		dl = iq
		goto y
	}
	lA = g
	lB = d
	lC = f
	lD = eI
	goto an
tz:
	if fd == 101 {
		goto gw
	}
	if base.I32_extend8_s(fd) < 123 {
		dk = eJ
		dl = ir
		goto y
	}
	lI = g
	lJ = d
	lK = f
	lL = eJ
	goto al
R:
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = ht
	aO = hs
	goto l
gH:
	P6 = da + P5 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = P6
	akA = int32(*(*uint8)(unsafe.Add(a, uint32(P6))))
	if akA&223 != 83 {
		aP = ai
		aQ = C
		aR = j
		aS = D
		aT = 53
		aO = P4
		goto l
	}
	ps = ai
	pt = C
	pu = j
	pv = D
	goto aL
gI:
	f0 = da + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = f0
	*(*int32)(unsafe.Add(a, _consts[1])) = f0
	aks = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if aks&223 != 77 {
		dH = C
		dI = j
		dJ = D
		goto z
	}
	PW = da + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = PW
	jV = 53
	akt = int32(*(*uint8)(unsafe.Add(a, uint32(PW))))
	if akt&223 != 80 {
		hs = f0
		ht = jV
		goto R
	}
	PX = da + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = PX
	aku = int32(*(*uint8)(unsafe.Add(a, uint32(PX))))
	if aku&223 != 76 {
		hs = f0
		ht = jV
		goto R
	}
	PY = da + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = PY
	akv = int32(*(*uint8)(unsafe.Add(a, uint32(PY))))
	if akv&223 != 69 {
		hs = f0
		ht = jV
		goto R
	}
	PZ = da + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = PZ
	akw = int32(*(*uint8)(unsafe.Add(a, uint32(PZ))))
	if akw&223 != 77 {
		hs = f0
		ht = jV
		goto R
	}
	P0 = da + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = P0
	akx = int32(*(*uint8)(unsafe.Add(a, uint32(P0))))
	if akx&223 != 69 {
		hs = f0
		ht = jV
		goto R
	}
	P1 = da + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = P1
	aky = int32(*(*uint8)(unsafe.Add(a, uint32(P1))))
	if aky&223 != 78 {
		hs = f0
		ht = jV
		goto R
	}
	P2 = 9
	P3 = da + P2
	*(*int32)(unsafe.Add(a, _consts[1])) = P3
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(P3))))
	if akz&223 != 84 {
		aP = ai
		aQ = C
		aR = j
		aS = D
		aT = jV
		aO = f0
		goto l
	}
	P4 = f0
	P5 = P2
	goto gH
t:
	ai = cx
	C = cy
	j = cz
	D = cA
	aU = cB
	sJ = 0
	is = cC
	nP = cD
	ak = cE
	d9 = cF
	aV = cG
	aW = cH
	aX = cI
	aY = cJ
	aZ = cK
	a0 = cL
	a1 = cM
	a2 = cN
	ea = cO
	a3 = cP
	a4 = cQ
	goto cc
k:
	xK = *(*int32)(unsafe.Add(a, _consts[4]))
	jT = aK + 1
tM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jT
	if uint32(xK+32) <= uint32(jT+1) {
		h = j
		i = ak
		goto b
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	if 10 < uint32(s6) {
		goto tN
	}
	if s6 == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = aH
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = aI
		ag = a3
		ah = a4
		goto e
	}
	if s6 == 10 {
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = jT
		cD = xK
		cE = ak
		cF = aH
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = aI
		cP = a3
		cQ = a4
		goto t
	}
tO:
	jT = jT + 1
	goto tM
tm:
	if PR != 47 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = d9
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = ea
		ag = a3
		ah = a4
		goto e
	}
	aK = s5
	aH = d9
	aI = ea
	goto k
tP:
	if dh != 95 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = d9
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = ea
		ag = a3
		ah = a4
		goto e
	}
	dH = C
	dI = j
	dJ = D
	goto z
tQ:
	PQ = 53
	switch jz + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = jy
		cD = bw
		cE = ak
		cF = PQ
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = jy
		aH = PQ
		aI = am
		goto k
	}
bo:
	jR = kU + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = jR
	iI = kU + 2
	if uint32(bw+32) <= uint32(iI) {
		h = j
		i = ak
		goto b
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR))))
	if 13 < uint32(jS) {
		goto tR
	}
	if 9 < uint32(jS) {
		goto tS
	}
	PM = 53
	if jS != 0 {
		aK = jR
		aH = PM
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = PM
	aO = br
	goto l
tT:
	if 84 < uint32(jz) {
		goto tU
	}
	if jz != 84 {
		aK = jy
		aH = 53
		aI = am
		goto k
	}
tV:
	*(*int32)(unsafe.Add(a, _consts[1])) = iu
	iH = cv + 5
	if uint32(bw+32) <= uint32(iH) {
		h = j
		i = ak
		goto b
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	if 13 < uint32(jO) {
		goto tW
	}
	if 9 < uint32(jO) {
		goto tX
	}
	PG = 53
	if jO != 0 {
		aK = iu
		aH = PG
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = PG
	aO = br
	goto l
tY:
	PF = 53
	switch jC + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = jB
		cD = bw
		cE = ak
		cF = PF
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = jB
		aH = PF
		aI = am
		goto k
	}
tZ:
	if 80 < uint32(jC) {
		goto t0
	}
	if jC != 80 {
		aK = jB
		aH = 53
		aI = am
		goto k
	}
t1:
	*(*int32)(unsafe.Add(a, _consts[1])) = iv
	iD = cv + 5
	if uint32(bw+32) <= uint32(iD) {
		h = j
		i = ak
		goto b
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	if 13 < uint32(jI) {
		goto t2
	}
	if 9 < uint32(jI) {
		goto t3
	}
	Pt = 53
	if jI != 0 {
		aK = iv
		aH = Pt
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = Pt
	aO = br
	goto l
t4:
	sJ = 2
	is = Oq
	goto cc
gJ:
	Ow = nR
	bw = nP
	dt = d9
	am = ea
t5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ox = bw + 32
	cv = Ow
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fY = cv + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fY
	br = cv + 2
	if uint32(Ox) <= uint32(br) {
		h = j
		i = ak
		goto b
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if 68 < uint32(di) {
		goto t6
	}
	if 31 < uint32(di) {
		goto t7
	}
	if 9 < uint32(di) {
		goto t8
	}
	if di == 9 {
		cv = fY
		goto bp
	}
	if di == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = dt
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = am
		ag = a3
		ah = a4
		goto e
	}
	aK = fY
	aH = dt
	aI = am
	goto k
t9:
	if nS == 91 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = d9
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = ea
		ag = a3
		ah = a4
		goto e
	}
	if nS != 13 {
		aK = nR
		aH = d9
		aI = ea
		goto k
	}
	goto gJ
ua:
	if dh == 105 {
		goto gI
	}
	if 122 < base.I32_extend8_s(dh) {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = d9
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = ea
		ag = a3
		ah = a4
		goto e
	}
	dH = C
	dI = j
	dJ = D
	goto z
gK:
	it = da + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = it
	*(*int32)(unsafe.Add(a, _consts[1])) = it
	akk = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	if akk&223 != 88 {
		dH = C
		dI = j
		dJ = D
		goto z
	}
	Or = da + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Or
	sK = 53
	akl = int32(*(*uint8)(unsafe.Add(a, uint32(Or))))
	if akl&223 != 84 {
		hs = it
		ht = sK
		goto R
	}
	Os = da + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Os
	akm = int32(*(*uint8)(unsafe.Add(a, uint32(Os))))
	if akm&223 != 69 {
		hs = it
		ht = sK
		goto R
	}
	Ot = da + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Ot
	akn = int32(*(*uint8)(unsafe.Add(a, uint32(Ot))))
	if akn&223 != 78 {
		hs = it
		ht = sK
		goto R
	}
	Ou = 6
	Ov = da + Ou
	*(*int32)(unsafe.Add(a, _consts[1])) = Ov
	ako = int32(*(*uint8)(unsafe.Add(a, uint32(Ov))))
	if ako&223 != 68 {
		aP = ai
		aQ = C
		aR = j
		aS = D
		aT = sK
		aO = it
		goto l
	}
	P4 = it
	P5 = Ou
	goto gH
ub:
	if 96 < uint32(dh) {
		goto uc
	}
	if 90 < uint32(dh) {
		goto tP
	}
	if dh != 73 {
		dH = C
		dI = j
		dJ = D
		goto z
	}
	goto gI
ud:
	if dh != 47 {
		goto ue
	}
	goto t4
tl:
	nR = is + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = nR
	if uint32(nP+32) <= uint32(is+2) {
		h = j
		i = ak
		goto b
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(nR))))
	if 12 < uint32(nS) {
		goto t9
	}
	if nS == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = d9
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = ea
		ag = a3
		ah = a4
		goto e
	}
	if nS == 10 {
		goto gJ
	}
	aK = nR
	aH = d9
	aI = ea
	goto k
tk:
	da = is
cd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nQ = da + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = nQ
	if uint32(nP+32) <= uint32(da+11) {
		h = j
		i = ak
		goto b
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(nQ))))
	if 69 < uint32(dh) {
		goto ub
	}
	if 32 < uint32(dh) {
		goto uf
	}
	if 12 < uint32(dh) {
		goto ug
	}
	if 2 <= uint32((dh+-9)&255) {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = d9
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = ea
		ag = a3
		ah = a4
		goto e
	}
	da = nQ
	goto cd
uf:
	Oq = da + 1
	if 46 < uint32(dh) {
		goto ud
	}
	if dh != 35 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = d9
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = ea
		ag = a3
		ah = a4
		goto e
	}
	sJ = 1
	is = Oq
	goto cc
ug:
	if dh == 13 {
		da = nQ
		goto cd
	}
	if dh != 32 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = d9
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = ea
		ag = a3
		ah = a4
		goto e
	}
	da = nQ
	goto cd
ue:
	if uint32(dh) < 65 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = d9
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = ea
		ag = a3
		ah = a4
		goto e
	}
	if dh == 69 {
		goto gK
	}
	dH = C
	dI = j
	dJ = D
	goto z
uc:
	if 104 < uint32(dh) {
		goto ua
	}
	if dh != 101 {
		dH = C
		dI = j
		dJ = D
		goto z
	}
	goto gK
uh:
	akp = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = br
	aD = akp
	aE = dt
	aF = am
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kJ = aA + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = kJ
	if uint32(aD+32) <= uint32(aA+2) {
		h = j
		i = ak
		goto b
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	if 12 < uint32(nU) {
		goto ui
	}
	if nU == 10 {
		goto gL
	}
	if nU == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = aE
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = aF
		ag = a3
		ah = a4
		goto e
	}
	aA = kJ
	goto j
gM:
	jB = cv + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = jB
	iv = cv + 4
	if uint32(bw+32) <= uint32(iv) {
		h = j
		i = ak
		goto b
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	if 13 < uint32(jC) {
		goto tZ
	}
	if 9 < uint32(jC) {
		goto tY
	}
	OD = 53
	if jC != 0 {
		aK = jB
		aH = OD
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = OD
	aO = br
	goto l
ay:
	aK = br
	aH = kI
	aI = am
	goto k
gN:
	*(*int32)(unsafe.Add(a, _consts[12])) = br
	*(*int32)(unsafe.Add(a, _consts[1])) = br
	if uint32(bw+32) <= uint32(cv+3) {
		h = j
		i = ak
		goto b
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if 13 < uint32(jA) {
		goto uj
	}
	if 9 < uint32(jA) {
		goto uk
	}
	if jA != 0 {
		aK = br
		aH = 53
		aI = am
		goto k
	}
	dH = C
	dI = j
	dJ = D
	goto z
ul:
	if 88 < uint32(jx) {
		goto um
	}
	if jx != 88 {
		kI = 53
		goto ay
	}
un:
	jy = cv + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = jy
	iu = cv + 4
	if uint32(bw+32) <= uint32(iu) {
		h = j
		i = ak
		goto b
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	if 13 < uint32(jz) {
		goto tT
	}
	if 9 < uint32(jz) {
		goto tQ
	}
	OB = 53
	if jz != 0 {
		aK = jy
		aH = OB
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = OB
	aO = br
	goto l
uo:
	OA = 53
	switch jx + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = br
		cD = bw
		cE = ak
		cF = OA
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = br
		aH = OA
		aI = am
		goto k
	}
up:
	Oz = 53
	if sL == 13 {
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = br
		cD = bw
		cE = ak
		cF = Oz
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	}
	aK = br
	aH = Oz
	aI = am
	goto k
uq:
	*(*int32)(unsafe.Add(a, _consts[1])) = br
	if uint32(bw+32) <= uint32(cv+3) {
		h = j
		i = ak
		goto b
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if 12 < uint32(nT) {
		goto ur
	}
	if nT == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = dt
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = am
		ag = a3
		ah = a4
		goto e
	}
	if nT == 10 {
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = br
		cD = bw
		cE = ak
		cF = dt
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	}
	aK = br
	aH = dt
	aI = am
	goto k
us:
	*(*int32)(unsafe.Add(a, _consts[1])) = br
	if uint32(Ox) <= uint32(cv+3) {
		h = j
		i = ak
		goto b
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if 10 < uint32(sM) {
		goto ut
	}
	if sM == 10 {
		cv = br
		goto bp
	}
	if sM == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = dt
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = am
		ag = a3
		ah = a4
		goto e
	}
	aK = br
	aH = dt
	aI = am
	goto k
az:
	*(*int32)(unsafe.Add(a, _consts[12])) = br
	*(*int32)(unsafe.Add(a, _consts[1])) = br
	if uint32(bw+32) <= uint32(cv+3) {
		h = j
		i = ak
		goto b
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if 10 < uint32(sL) {
		goto up
	}
	Oy = 53
	if sL == 10 {
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = br
		cD = bw
		cE = ak
		cF = Oy
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	}
	if sL != 0 {
		aK = br
		aH = Oy
		aI = am
		goto k
	}
	dH = C
	dI = j
	dJ = D
	goto z
t6:
	if 96 < uint32(di) {
		goto uu
	}
	if 73 < uint32(di) {
		goto uv
	}
	switch di + -69 {
	case 0:
		goto gO
	default:
		goto az
	case 4:
		goto gN
	}
t7:
	if 35 < uint32(di) {
		goto uw
	}
	switch di + -32 {
	case 0:
		cv = fY
		goto bp
	default:
		aK = fY
		aH = dt
		aI = am
		goto k
	case 3:
		goto us
	}
t8:
	switch di + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = fY
		cD = bw
		cE = ak
		cF = dt
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = fY
		aH = dt
		aI = am
		goto k
	}
uw:
	if di == 47 {
		goto uq
	}
	if uint32(di) < 65 {
		aK = fY
		aH = dt
		aI = am
		goto k
	}
	goto az
ux:
	if di == 105 {
		goto gN
	}
	if 122 < base.I32_extend8_s(di) {
		aK = fY
		aH = dt
		aI = am
		goto k
	}
	goto az
gO:
	*(*int32)(unsafe.Add(a, _consts[12])) = br
	*(*int32)(unsafe.Add(a, _consts[1])) = br
	if uint32(bw+32) <= uint32(cv+3) {
		h = j
		i = ak
		goto b
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if 13 < uint32(jx) {
		goto ul
	}
	if 9 < uint32(jx) {
		goto uo
	}
	if jx != 0 {
		aK = br
		aH = 53
		aI = am
		goto k
	}
	dH = C
	dI = j
	dJ = D
	goto z
uu:
	if 104 < uint32(di) {
		goto ux
	}
	if di != 101 {
		goto az
	}
	goto gO
uv:
	if uint32(di) < 91 {
		goto az
	}
	if di != 95 {
		aK = fY
		aH = dt
		aI = am
		goto k
	}
	goto az
ut:
	if sM == 13 {
		cv = br
		goto bp
	}
	kI = dt
	goto ay
ur:
	if nT == 42 {
		goto uh
	}
	if nT == 13 {
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = br
		cD = bw
		cE = ak
		cF = dt
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	}
	kI = dt
	goto ay
um:
	if jx != 120 {
		kI = 53
		goto ay
	}
	goto un
uj:
	if 77 < uint32(jA) {
		goto uy
	}
	if jA != 77 {
		kI = 53
		goto ay
	}
	goto gM
uk:
	OC = 53
	switch jA + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = br
		cD = bw
		cE = ak
		cF = OC
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = br
		aH = OC
		aI = am
		goto k
	}
uy:
	if jA == 109 {
		goto gM
	}
	kI = 53
	goto ay
gP:
	xf = OE
	iw = aD
	ix = aE
	OG = kJ
	iy = OF
gQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch xf {
	case 0:
		goto uz
	default:
	}
	fj = OG + 1
uA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fj
	if uint32(iw+32) <= uint32(fj+1) {
		h = j
		i = ak
		goto b
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if 13 < uint32(jH) {
		goto uB
	}
	if 9 < uint32(jH) {
		goto uC
	}
	if jH == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = ix
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = iy
		ag = a3
		ah = a4
		goto e
	}
	aA = fj
	aD = iw
	aE = ix
	aF = iy
	goto j
uD:
	if nU != 42 {
		aA = kJ
		goto j
	}
	OE = 1
	OF = aF
	goto gP
gL:
	OE = 0
	OF = kJ
	goto gP
ui:
	if nU != 13 {
		goto uD
	}
	goto gL
uz:
	OH = iw + 32
	az = ix
	l = iy
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eb = l + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eb
	bs = l + 2
	if uint32(OH) <= uint32(bs) {
		h = j
		i = ak
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if 64 < uint32(c5) {
		goto uE
	}
	if 32 < uint32(c5) {
		goto uF
	}
	if 10 < uint32(c5) {
		goto uG
	}
	if c5 == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = az
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = l
		ag = a3
		ah = a4
		goto e
	}
	if uint32(c5) < 9 {
		bt = eb
		bu = az
		bv = eb
		goto n
	}
	l = eb
	goto o
gR:
	aA = aN
	aD = aJ
	aE = Pr
	aF = Ps
	goto j
ag:
	aA = iC
	aD = aJ
	aE = 53
	aF = iC
	goto j
aZ:
	aA = n3
	aD = aJ
	aE = 53
	aF = n4
	goto j
x:
	xf = 1
	iw = aJ
	ix = dd
	OG = de
	iy = df
	goto gQ
uH:
	if n2 != 42 {
		aA = fi
		aD = aJ
		aE = xG
		aF = fi
		goto j
	}
	dd = xG
	de = fi
	df = fi
	goto x
ce:
	eK = n1 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eK
	fi = n1 + 2
	if uint32(OH) <= uint32(fi) {
		h = j
		i = ak
		goto b
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if 41 < uint32(hr) {
		goto uI
	}
	if 10 < uint32(hr) {
		goto uJ
	}
	xF = 53
	if hr == 10 {
		az = xF
		l = eK
		goto o
	}
	if hr != 0 {
		aA = eK
		aD = aJ
		aE = xF
		aF = eK
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xF
	aO = aN
	goto l
gS:
	*(*int32)(unsafe.Add(a, _consts[1])) = dG
	fh = cw + 4
	if uint32(db) <= uint32(fh) {
		h = j
		i = ak
		goto b
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if 41 < uint32(hn) {
		goto uK
	}
	if 10 < uint32(hn) {
		goto uL
	}
	xB = 53
	if hn == 10 {
		az = xB
		l = dG
		goto o
	}
	if hn != 0 {
		aA = dG
		aD = aJ
		aE = xB
		aF = dG
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xB
	aO = aN
	goto l
gT:
	Pr = 53
	Ps = Pf
	goto gR
gU:
	*(*int32)(unsafe.Add(a, _consts[12])) = aN
	*(*int32)(unsafe.Add(a, _consts[1])) = aN
	dG = cw + 3
	if uint32(db) <= uint32(dG) {
		h = j
		i = ak
		goto b
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if 41 < uint32(hm) {
		goto uM
	}
	if 10 < uint32(hm) {
		goto uN
	}
	Pc = 53
	if hm == 10 {
		az = Pc
		l = aN
		goto o
	}
	if hm == 0 {
		dH = C
		dI = j
		dJ = D
		goto z
	}
	aA = aN
	aD = aJ
	aE = Pc
	aF = aN
	goto j
B:
	PS = 1
	PT = d7
	s7 = d8
	s8 = l
	goto tn
uO:
	*(*int32)(unsafe.Add(a, _consts[1])) = iz
	if uint32(ON) <= uint32(l+4) {
		h = j
		i = ak
		goto b
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if uint32(s3) <= 42 {
		goto uP
	}
	if s3 != 47 {
		bt = iz
		bu = az
		bv = iz
		goto n
	}
	l = iz
	goto o
gV:
	n0 = s1 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = n0
	kT = s1 + 2
	O9 = O8 + 32
	if uint32(O9) <= uint32(kT) {
		h = j
		i = ak
		goto b
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(n0))))
	if 82 < uint32(s2) {
		goto uQ
	}
	xA = 53
	if s2 == 42 {
		d7 = n0
		d8 = xA
		goto B
	}
	if s2 != 0 {
		bt = n0
		bu = xA
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xA
	aO = bs
	goto l
uR:
	if sP&223 != 84 {
		bt = kK
		bu = nW
		bv = l
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kL
	kS = l + 5
	if uint32(nV) <= uint32(kS) {
		h = j
		i = ak
		goto b
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	if 68 < uint32(sY) {
		goto uS
	}
	xx = 53
	if sY != 42 {
		goto uT
	}
	d7 = kL
	d8 = xx
	goto B
uU:
	if sR&223 != 80 {
		bt = kM
		bu = iB
		bv = l
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kN
	kO = l + 5
	if uint32(iA) <= uint32(kO) {
		h = j
		i = ak
		goto b
	}
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	if 75 < uint32(sS) {
		goto uV
	}
	xr = 53
	if sS != 42 {
		goto uW
	}
	d7 = kN
	d8 = xr
	goto B
uX:
	cw = bs
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = cw + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ek
	aN = cw + 2
	if uint32(db) <= uint32(aN) {
		h = j
		i = ak
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if 64 < uint32(c9) {
		goto uY
	}
	if 31 < uint32(c9) {
		goto uZ
	}
	if 9 < uint32(c9) {
		goto u0
	}
	if c9 == 9 {
		cw = ek
		goto a0
	}
	if c9 == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = az
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = l
		ag = a3
		ah = a4
		goto e
	}
	aA = ek
	aD = aJ
	aE = az
	aF = l
	goto j
u1:
	iB = 53
	if sQ&223 != 77 {
		xH = bs
		xI = iB
		xJ = l
		goto gs
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kM
	kN = l + 4
	if uint32(iA) <= uint32(kN) {
		h = j
		i = ak
		goto b
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(kM))))
	if 79 < uint32(sR) {
		goto uU
	}
	xi = 53
	if sR == 42 {
		d7 = kM
		d8 = xi
		goto B
	}
	if sR != 0 {
		bt = kM
		bu = xi
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xi
	aO = bs
	goto l
u2:
	if sQ != 0 {
		bt = bs
		bu = OP
		bv = l
		goto n
	}
	dH = C
	dI = j
	dJ = D
	goto z
cf:
	d7 = bs
	d8 = xh
	goto B
gW:
	*(*int32)(unsafe.Add(a, _consts[12])) = bs
	*(*int32)(unsafe.Add(a, _consts[1])) = bs
	kM = l + 3
	OO = *(*int32)(unsafe.Add(a, _consts[4]))
	iA = OO + 32
	if uint32(iA) <= uint32(kM) {
		h = j
		i = ak
		goto b
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if 76 < uint32(sQ) {
		goto u1
	}
	OP = 53
	if sQ != 42 {
		goto u2
	}
	xh = OP
	goto cf
u3:
	nW = 53
	if sN&223 != 88 {
		xH = bs
		xI = nW
		xJ = l
		goto gs
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kK
	kL = l + 4
	if uint32(nV) <= uint32(kL) {
		h = j
		i = ak
		goto b
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	if 83 < uint32(sP) {
		goto uR
	}
	xg = 53
	if sP == 42 {
		d7 = kK
		d8 = xg
		goto B
	}
	if sP != 0 {
		bt = kK
		bu = xg
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xg
	aO = bs
	goto l
u4:
	*(*int32)(unsafe.Add(a, _consts[1])) = bs
	iz = l + 3
	OM = *(*int32)(unsafe.Add(a, _consts[4]))
	ON = OM + 32
	if uint32(ON) <= uint32(iz) {
		h = j
		i = ak
		goto b
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if 42 < uint32(sO) {
		goto u5
	}
	if sO == 42 {
		goto uO
	}
	if sO == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = az
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = l
		ag = a3
		ah = a4
		goto e
	}
	bt = bs
	bu = az
	bv = l
	goto n
u6:
	if 42 < uint32(jD) {
		goto u7
	}
	if jD != 42 {
		aA = bs
		aD = aJ
		aE = az
		aF = l
		goto j
	}
	dd = az
	de = bs
	df = l
	goto x
u8:
	switch jD + -10 {
	case 0, 3:
		goto uX
	default:
		aA = bs
		aD = aJ
		aE = az
		aF = l
		goto j
	}
uE:
	if 95 < uint32(c5) {
		goto u9
	}
	if 72 < uint32(c5) {
		goto va
	}
	if c5 == 69 {
		goto gX
	}
bq:
	*(*int32)(unsafe.Add(a, _consts[12])) = bs
	*(*int32)(unsafe.Add(a, _consts[1])) = bs
	akq = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(akq+32) <= uint32(l+3) {
		h = j
		i = ak
		goto b
	}
	OK = 53
	OL = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if OL == 42 {
		xh = OK
		goto cf
	}
	if OL != 0 {
		bt = bs
		bu = OK
		bv = l
		goto n
	}
	dH = C
	dI = j
	dJ = D
	goto z
uF:
	if 41 < uint32(c5) {
		goto vb
	}
	if c5 != 35 {
		bt = eb
		bu = az
		bv = l
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bs
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	db = aJ + 32
	if uint32(db) <= uint32(l+3) {
		h = j
		i = ak
		goto b
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if 13 < uint32(jD) {
		goto u6
	}
	if 9 < uint32(jD) {
		goto u8
	}
	if jD == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = az
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = l
		ag = a3
		ah = a4
		goto e
	}
	aA = bs
	aD = aJ
	aE = az
	aF = l
	goto j
uG:
	if c5 == 13 {
		l = eb
		goto o
	}
	if c5 != 32 {
		bt = eb
		bu = az
		bv = eb
		goto n
	}
	l = eb
	goto o
vb:
	if c5 == 47 {
		goto u4
	}
	if c5 != 42 {
		bt = eb
		bu = az
		bv = l
		goto n
	}
	d7 = eb
	d8 = az
	goto B
vc:
	if c5 == 105 {
		goto gW
	}
	if 122 < base.I32_extend8_s(c5) {
		bt = eb
		bu = az
		bv = l
		goto n
	}
	goto bq
gX:
	*(*int32)(unsafe.Add(a, _consts[12])) = bs
	*(*int32)(unsafe.Add(a, _consts[1])) = bs
	kK = l + 3
	OI = *(*int32)(unsafe.Add(a, _consts[4]))
	nV = OI + 32
	if uint32(nV) <= uint32(kK) {
		h = j
		i = ak
		goto b
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if 87 < uint32(sN) {
		goto u3
	}
	OJ = 53
	if sN == 42 {
		xh = OJ
		goto cf
	}
	if sN != 0 {
		bt = bs
		bu = OJ
		bv = l
		goto n
	}
	dH = C
	dI = j
	dJ = D
	goto z
u9:
	if 104 < uint32(c5) {
		goto vc
	}
	if c5 == 96 {
		bt = eb
		bu = az
		bv = l
		goto n
	}
	if c5 != 101 {
		goto bq
	}
	goto gX
va:
	if c5 == 73 {
		goto gW
	}
	if uint32(c5) < 91 {
		goto bq
	}
	if c5 != 95 {
		bt = eb
		bu = az
		bv = l
		goto n
	}
	goto bq
u7:
	if jD == 91 {
		bt = bs
		bu = az
		bv = l
		goto n
	}
	aA = bs
	aD = aJ
	aE = az
	aF = l
	goto j
u5:
	if sO != 47 {
		bt = bs
		bu = az
		bv = l
		goto n
	}
	aA = bs
	aD = OM
	aE = az
	aF = l
	goto j
vd:
	if 80 < uint32(hf) {
		goto ve
	}
	if hf == 80 {
		goto gY
	}
	OV = 53
	if hf != 42 {
		aA = dD
		aD = aJ
		aE = OV
		aF = dD
		goto j
	}
	dd = OV
	de = dD
	df = dD
	goto x
vf:
	OU = 53
	if hf != 13 {
		aA = dD
		aD = aJ
		aE = OU
		aF = dD
		goto j
	}
	az = OU
	l = dD
	goto o
vg:
	if jE != 42 {
		aA = fZ
		aD = aJ
		aE = az
		aF = l
		goto j
	}
	dd = az
	de = fZ
	df = l
	goto x
vh:
	*(*int32)(unsafe.Add(a, _consts[1])) = fZ
	if uint32(db) <= uint32(cw+4) {
		h = j
		i = ak
		goto b
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	if 13 < uint32(jE) {
		goto vi
	}
	if 9 < uint32(jE) {
		goto vj
	}
	if jE == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = az
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = l
		ag = a3
		ah = a4
		goto e
	}
	aA = fZ
	aD = aJ
	aE = az
	aF = l
	goto j
gZ:
	*(*int32)(unsafe.Add(a, _consts[12])) = aN
	*(*int32)(unsafe.Add(a, _consts[1])) = aN
	dD = cw + 3
	if uint32(db) <= uint32(dD) {
		h = j
		i = ak
		goto b
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if 41 < uint32(he) {
		goto vk
	}
	if 10 < uint32(he) {
		goto vl
	}
	OR = 53
	if he == 10 {
		az = OR
		l = aN
		goto o
	}
	if he == 0 {
		dH = C
		dI = j
		dJ = D
		goto z
	}
	aA = aN
	aD = aJ
	aE = OR
	aF = aN
	goto j
vm:
	xj = 53
	if nX == 13 {
		az = xj
		l = aN
		goto o
	}
	if nX != 42 {
		aA = aN
		aD = aJ
		aE = xj
		aF = aN
		goto j
	}
	dd = xj
	de = aN
	df = aN
	goto x
vn:
	*(*int32)(unsafe.Add(a, _consts[1])) = aN
	fZ = cw + 3
	if uint32(db) <= uint32(fZ) {
		h = j
		i = ak
		goto b
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if 12 < uint32(nZ) {
		goto vo
	}
	if nZ == 10 {
		l = aN
		goto o
	}
	if nZ == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = az
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = aN
		ag = a3
		ah = a4
		goto e
	}
	aA = aN
	aD = aJ
	aE = az
	aF = aN
	goto j
vp:
	*(*int32)(unsafe.Add(a, _consts[1])) = aN
	if uint32(db) <= uint32(cw+3) {
		h = j
		i = ak
		goto b
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if 12 < uint32(nY) {
		goto vq
	}
	if nY == 10 {
		cw = aN
		goto a0
	}
	if nY == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = az
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = l
		ag = a3
		ah = a4
		goto e
	}
	aA = aN
	aD = aJ
	aE = az
	aF = l
	goto j
uY:
	if 95 < uint32(c9) {
		goto vr
	}
	if 72 < uint32(c9) {
		goto vs
	}
	if c9 != 69 {
		goto a1
	}
	goto gU
uZ:
	if 41 < uint32(c9) {
		goto vt
	}
	switch c9 + -32 {
	case 0:
		cw = ek
		goto a0
	default:
		aA = ek
		aD = aJ
		aE = az
		aF = l
		goto j
	case 3:
		goto vp
	}
u0:
	switch c9 + -10 {
	case 0, 3:
		l = ek
		goto o
	default:
		aA = ek
		aD = aJ
		aE = az
		aF = ek
		goto j
	}
vt:
	if c9 == 47 {
		goto vn
	}
	if c9 != 42 {
		aA = ek
		aD = aJ
		aE = az
		aF = l
		goto j
	}
	dd = az
	de = ek
	df = l
	goto x
a1:
	*(*int32)(unsafe.Add(a, _consts[12])) = aN
	*(*int32)(unsafe.Add(a, _consts[1])) = aN
	if uint32(db) <= uint32(cw+3) {
		h = j
		i = ak
		goto b
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if 12 < uint32(nX) {
		goto vm
	}
	OQ = 53
	if nX == 10 {
		az = OQ
		l = aN
		goto o
	}
	if nX == 0 {
		dH = C
		dI = j
		dJ = D
		goto z
	}
	aA = aN
	aD = aJ
	aE = OQ
	aF = aN
	goto j
vr:
	if 104 < uint32(c9) {
		goto vu
	}
	if c9 == 101 {
		goto gU
	}
	if c9 == 96 {
		aA = ek
		aD = aJ
		aE = az
		aF = l
		goto j
	}
	goto a1
vs:
	if c9 == 73 {
		goto gZ
	}
	if uint32(c9) < 91 {
		goto a1
	}
	if c9 != 95 {
		aA = ek
		aD = aJ
		aE = az
		aF = l
		goto j
	}
	goto a1
vu:
	if c9 == 105 {
		goto gZ
	}
	if 122 < base.I32_extend8_s(c9) {
		aA = ek
		aD = aJ
		aE = az
		aF = l
		goto j
	}
	goto a1
vq:
	if nY == 13 {
		cw = aN
		goto a0
	}
	if nY != 42 {
		aA = aN
		aD = aJ
		aE = az
		aF = l
		goto j
	}
	dd = az
	de = aN
	df = l
	goto x
vo:
	if nZ == 42 {
		goto vh
	}
	if nZ != 13 {
		aA = aN
		aD = aJ
		aE = az
		aF = aN
		goto j
	}
	l = aN
	goto o
vk:
	if 77 < uint32(he) {
		goto vv
	}
	if he == 77 {
		goto g0
	}
	OT = 53
	if he != 42 {
		aA = aN
		aD = aJ
		aE = OT
		aF = dD
		goto j
	}
	dd = OT
	de = aN
	df = dD
	goto x
vl:
	OS = 53
	if he != 13 {
		aA = aN
		aD = aJ
		aE = OS
		aF = aN
		goto j
	}
	az = OS
	l = aN
	goto o
g0:
	*(*int32)(unsafe.Add(a, _consts[1])) = dD
	fe = cw + 4
	if uint32(db) <= uint32(fe) {
		h = j
		i = ak
		goto b
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if 41 < uint32(hf) {
		goto vd
	}
	if 10 < uint32(hf) {
		goto vf
	}
	xk = 53
	if hf == 10 {
		az = xk
		l = dD
		goto o
	}
	if hf != 0 {
		aA = dD
		aD = aJ
		aE = xk
		aF = dD
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xk
	aO = aN
	goto l
vv:
	if he != 109 {
		Pf = dD
		goto gT
	}
	goto g0
vi:
	if uint32(jE) <= 42 {
		goto vw
	}
	if jE != 47 {
		aA = fZ
		aD = aJ
		aE = az
		aF = l
		goto j
	}
	cw = fZ
	goto a0
vj:
	switch jE + -10 {
	case 0, 3:
		l = fZ
		goto o
	default:
		aA = fZ
		aD = aJ
		aE = az
		aF = fZ
		goto j
	}
vw:
	goto vg
gY:
	*(*int32)(unsafe.Add(a, _consts[1])) = fe
	dE = cw + 5
	if uint32(db) <= uint32(dE) {
		h = j
		i = ak
		goto b
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if 41 < uint32(hg) {
		goto vx
	}
	if 10 < uint32(hg) {
		goto vy
	}
	xl = 53
	if hg == 10 {
		az = xl
		l = fe
		goto o
	}
	if hg != 0 {
		aA = fe
		aD = aJ
		aE = xl
		aF = fe
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xl
	aO = aN
	goto l
ve:
	if hf != 112 {
		iC = dD
		goto ag
	}
	goto gY
vx:
	if 76 < uint32(hg) {
		goto vz
	}
	if hg == 76 {
		goto g1
	}
	OX = 53
	if hg != 42 {
		aA = fe
		aD = aJ
		aE = OX
		aF = dE
		goto j
	}
	dd = OX
	de = fe
	df = dE
	goto x
vy:
	OW = 53
	if hg != 13 {
		aA = fe
		aD = aJ
		aE = OW
		aF = fe
		goto j
	}
	az = OW
	l = fe
	goto o
g1:
	*(*int32)(unsafe.Add(a, _consts[1])) = dE
	ff = cw + 6
	if uint32(db) <= uint32(ff) {
		h = j
		i = ak
		goto b
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if 41 < uint32(hh) {
		goto vA
	}
	if 10 < uint32(hh) {
		goto vB
	}
	xm = 53
	if hh == 10 {
		az = xm
		l = dE
		goto o
	}
	if hh != 0 {
		aA = dE
		aD = aJ
		aE = xm
		aF = dE
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xm
	aO = aN
	goto l
vz:
	if hg != 108 {
		n3 = fe
		n4 = dE
		goto aZ
	}
	goto g1
vA:
	if 69 < uint32(hh) {
		goto vC
	}
	if hh == 69 {
		goto g2
	}
	OZ = 53
	if hh != 42 {
		aA = dE
		aD = aJ
		aE = OZ
		aF = dE
		goto j
	}
	dd = OZ
	de = dE
	df = dE
	goto x
vB:
	OY = 53
	if hh != 13 {
		aA = dE
		aD = aJ
		aE = OY
		aF = dE
		goto j
	}
	az = OY
	l = dE
	goto o
g2:
	*(*int32)(unsafe.Add(a, _consts[1])) = ff
	dF = cw + 7
	if uint32(db) <= uint32(dF) {
		h = j
		i = ak
		goto b
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if 41 < uint32(hi) {
		goto vD
	}
	if 10 < uint32(hi) {
		goto vE
	}
	xn = 53
	if hi == 10 {
		az = xn
		l = ff
		goto o
	}
	if hi != 0 {
		aA = ff
		aD = aJ
		aE = xn
		aF = ff
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xn
	aO = aN
	goto l
vC:
	if hh != 101 {
		iC = dE
		goto ag
	}
	goto g2
vD:
	if 77 < uint32(hi) {
		goto vF
	}
	if hi == 77 {
		goto g3
	}
	O1 = 53
	if hi != 42 {
		aA = ff
		aD = aJ
		aE = O1
		aF = dF
		goto j
	}
	dd = O1
	de = ff
	df = dF
	goto x
vE:
	O0 = 53
	if hi != 13 {
		aA = ff
		aD = aJ
		aE = O0
		aF = ff
		goto j
	}
	az = O0
	l = ff
	goto o
g3:
	*(*int32)(unsafe.Add(a, _consts[1])) = dF
	fg = cw + 8
	if uint32(db) <= uint32(fg) {
		h = j
		i = ak
		goto b
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if 41 < uint32(hj) {
		goto vG
	}
	if 10 < uint32(hj) {
		goto vH
	}
	xo = 53
	if hj == 10 {
		az = xo
		l = dF
		goto o
	}
	if hj != 0 {
		aA = dF
		aD = aJ
		aE = xo
		aF = dF
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xo
	aO = aN
	goto l
vF:
	if hi != 109 {
		n3 = ff
		n4 = dF
		goto aZ
	}
	goto g3
vG:
	if 69 < uint32(hj) {
		goto vI
	}
	if hj == 69 {
		goto g4
	}
	O3 = 53
	if hj != 42 {
		aA = dF
		aD = aJ
		aE = O3
		aF = dF
		goto j
	}
	dd = O3
	de = dF
	df = dF
	goto x
vH:
	O2 = 53
	if hj != 13 {
		aA = dF
		aD = aJ
		aE = O2
		aF = dF
		goto j
	}
	az = O2
	l = dF
	goto o
g4:
	*(*int32)(unsafe.Add(a, _consts[1])) = fg
	du = cw + 9
	if uint32(db) <= uint32(du) {
		h = j
		i = ak
		goto b
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	if 41 < uint32(hk) {
		goto vJ
	}
	if 10 < uint32(hk) {
		goto vK
	}
	xp = 53
	if hk == 10 {
		az = xp
		l = fg
		goto o
	}
	if hk != 0 {
		aA = fg
		aD = aJ
		aE = xp
		aF = fg
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xp
	aO = aN
	goto l
vI:
	if hj != 101 {
		iC = dF
		goto ag
	}
	goto g4
vJ:
	if 78 < uint32(hk) {
		goto vL
	}
	if hk == 78 {
		goto g5
	}
	O5 = 53
	if hk != 42 {
		aA = fg
		aD = aJ
		aE = O5
		aF = du
		goto j
	}
	dd = O5
	de = fg
	df = du
	goto x
vK:
	O4 = 53
	if hk != 13 {
		aA = fg
		aD = aJ
		aE = O4
		aF = fg
		goto j
	}
	az = O4
	l = fg
	goto o
g5:
	*(*int32)(unsafe.Add(a, _consts[1])) = du
	if uint32(db) <= uint32(cw+10) {
		h = j
		i = ak
		goto b
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if 41 < uint32(hl) {
		goto vM
	}
	if 10 < uint32(hl) {
		goto vN
	}
	xq = 53
	if hl == 10 {
		az = xq
		l = du
		goto o
	}
	if hl != 0 {
		aA = du
		aD = aJ
		aE = xq
		aF = du
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xq
	aO = aN
	goto l
vL:
	if hk != 110 {
		n3 = fg
		n4 = du
		goto aZ
	}
	goto g5
vM:
	if 84 < uint32(hl) {
		goto vO
	}
	if hl == 84 {
		goto g6
	}
	O7 = 53
	if hl != 42 {
		aA = du
		aD = aJ
		aE = O7
		aF = du
		goto j
	}
	dd = O7
	de = du
	df = du
	goto x
vN:
	O6 = 53
	if hl != 13 {
		aA = du
		aD = aJ
		aE = O6
		aF = du
		goto j
	}
	az = O6
	l = du
	goto o
g6:
	n1 = du
	goto ce
vO:
	if hl != 116 {
		iC = du
		goto ag
	}
	goto g6
uV:
	if sS&223 == 76 {
		goto vP
	}
	bt = kN
	bu = iB
	bv = l
	goto n
uW:
	if sS != 0 {
		bt = kN
		bu = xr
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xr
	aO = bs
	goto l
vP:
	*(*int32)(unsafe.Add(a, _consts[1])) = kO
	kP = l + 6
	if uint32(iA) <= uint32(kP) {
		h = j
		i = ak
		goto b
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	if 68 < uint32(sT) {
		goto vQ
	}
	xs = 53
	if sT == 42 {
		d7 = kO
		d8 = xs
		goto B
	}
	if sT != 0 {
		bt = kO
		bu = xs
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xs
	aO = bs
	goto l
vQ:
	if sT&223 != 69 {
		bt = kO
		bu = iB
		bv = l
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kP
	kQ = l + 7
	if uint32(iA) <= uint32(kQ) {
		h = j
		i = ak
		goto b
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	if 76 < uint32(sU) {
		goto vR
	}
	xt = 53
	if sU != 42 {
		goto vS
	}
	d7 = kP
	d8 = xt
	goto B
vR:
	if sU&223 == 77 {
		goto vT
	}
	bt = kP
	bu = iB
	bv = l
	goto n
vS:
	if sU != 0 {
		bt = kP
		bu = xt
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xt
	aO = bs
	goto l
vT:
	*(*int32)(unsafe.Add(a, _consts[1])) = kQ
	kR = l + 8
	if uint32(iA) <= uint32(kR) {
		h = j
		i = ak
		goto b
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(kQ))))
	if 68 < uint32(sV) {
		goto vU
	}
	xu = 53
	if sV == 42 {
		d7 = kQ
		d8 = xu
		goto B
	}
	if sV != 0 {
		bt = kQ
		bu = xu
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xu
	aO = bs
	goto l
vU:
	if sV&223 != 69 {
		bt = kQ
		bu = iB
		bv = l
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kR
	jF = l + 9
	if uint32(iA) <= uint32(jF) {
		h = j
		i = ak
		goto b
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	if 77 < uint32(sW) {
		goto vV
	}
	xv = 53
	if sW != 42 {
		goto vW
	}
	d7 = kR
	d8 = xv
	goto B
vV:
	if sW&223 == 78 {
		goto vX
	}
	bt = kR
	bu = iB
	bv = l
	goto n
vW:
	if sW != 0 {
		bt = kR
		bu = xv
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xv
	aO = bs
	goto l
vX:
	*(*int32)(unsafe.Add(a, _consts[1])) = jF
	if uint32(iA) <= uint32(l+10) {
		h = j
		i = ak
		goto b
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	if 83 < uint32(sX) {
		goto vY
	}
	xw = 53
	if sX == 42 {
		d7 = jF
		d8 = xw
		goto B
	}
	if sX != 0 {
		bt = jF
		bu = xw
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xw
	aO = bs
	goto l
vY:
	if sX&223 != 84 {
		bt = jF
		bu = iB
		bv = l
		goto n
	}
	O8 = OO
	s1 = jF
	goto gV
uS:
	if sY&223 == 69 {
		goto vZ
	}
	bt = kL
	bu = nW
	bv = l
	goto n
uT:
	if sY != 0 {
		bt = kL
		bu = xx
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xx
	aO = bs
	goto l
vZ:
	*(*int32)(unsafe.Add(a, _consts[1])) = kS
	jG = l + 6
	if uint32(nV) <= uint32(jG) {
		h = j
		i = ak
		goto b
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(kS))))
	if 77 < uint32(sZ) {
		goto v0
	}
	xy = 53
	if sZ == 42 {
		d7 = kS
		d8 = xy
		goto B
	}
	if sZ != 0 {
		bt = kS
		bu = xy
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xy
	aO = bs
	goto l
v0:
	if sZ&223 != 78 {
		bt = kS
		bu = nW
		bv = l
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jG
	if uint32(nV) <= uint32(l+7) {
		h = j
		i = ak
		goto b
	}
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	if 67 < uint32(s0) {
		goto v1
	}
	xz = 53
	if s0 != 42 {
		goto v2
	}
	d7 = jG
	d8 = xz
	goto B
v1:
	if s0&223 != 68 {
		bt = jG
		bu = nW
		bv = l
		goto n
	}
	O8 = OI
	s1 = jG
	goto gV
v2:
	if s0 != 0 {
		bt = jG
		bu = xz
		bv = l
		goto n
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xz
	aO = bs
	goto l
uQ:
	if s2&223 != 83 {
		bt = n0
		bu = 53
		bv = l
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = kT
	*(*int32)(unsafe.Add(a, _consts[1])) = kT
	if uint32(O9) <= uint32(s1+3) {
		h = j
		i = ak
		goto b
	}
	Pa = 94
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	if Pb == 42 {
		d7 = kT
		d8 = Pa
		goto B
	}
	if Pb == 0 {
		ps = ai
		pt = C
		pu = j
		pv = D
		goto aL
	}
	bt = kT
	bu = Pa
	bv = l
	goto n
uP:
	if s3 == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = az
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = l
		ag = a3
		ah = a4
		goto e
	}
	if s3 != 42 {
		bt = iz
		bu = az
		bv = l
		goto n
	}
	d7 = iz
	d8 = az
	goto B
uM:
	if 88 < uint32(hm) {
		goto v3
	}
	if hm == 88 {
		goto gS
	}
	Pe = 53
	if hm != 42 {
		aA = aN
		aD = aJ
		aE = Pe
		aF = dG
		goto j
	}
	dd = Pe
	de = aN
	df = dG
	goto x
uN:
	Pd = 53
	if hm == 13 {
		az = Pd
		l = aN
		goto o
	}
	Pr = Pd
	Ps = aN
	goto gR
v3:
	if hm == 120 {
		goto gS
	}
	Pf = dG
	goto gT
uK:
	if 84 < uint32(hn) {
		goto v4
	}
	if hn == 84 {
		goto g7
	}
	Ph = 53
	if hn != 42 {
		aA = dG
		aD = aJ
		aE = Ph
		aF = dG
		goto j
	}
	dd = Ph
	de = dG
	df = dG
	goto x
uL:
	Pg = 53
	if hn != 13 {
		aA = dG
		aD = aJ
		aE = Pg
		aF = dG
		goto j
	}
	az = Pg
	l = dG
	goto o
g7:
	*(*int32)(unsafe.Add(a, _consts[1])) = fh
	dc = cw + 5
	if uint32(db) <= uint32(dc) {
		h = j
		i = ak
		goto b
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if 41 < uint32(ho) {
		goto v5
	}
	if 10 < uint32(ho) {
		goto v6
	}
	xC = 53
	if ho == 10 {
		az = xC
		l = fh
		goto o
	}
	if ho != 0 {
		aA = fh
		aD = aJ
		aE = xC
		aF = fh
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xC
	aO = aN
	goto l
v4:
	if hn != 116 {
		iC = dG
		goto ag
	}
	goto g7
v5:
	if 69 < uint32(ho) {
		goto v7
	}
	if ho == 69 {
		goto g8
	}
	Pj = 53
	if ho != 42 {
		aA = fh
		aD = aJ
		aE = Pj
		aF = dc
		goto j
	}
	dd = Pj
	de = fh
	df = dc
	goto x
v6:
	Pi = 53
	if ho != 13 {
		aA = fh
		aD = aJ
		aE = Pi
		aF = fh
		goto j
	}
	az = Pi
	l = fh
	goto o
g8:
	*(*int32)(unsafe.Add(a, _consts[1])) = dc
	el = cw + 6
	if uint32(db) <= uint32(el) {
		h = j
		i = ak
		goto b
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if 41 < uint32(hp) {
		goto v8
	}
	if 10 < uint32(hp) {
		goto v9
	}
	xD = 53
	if hp == 10 {
		az = xD
		l = dc
		goto o
	}
	if hp != 0 {
		aA = dc
		aD = aJ
		aE = xD
		aF = dc
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xD
	aO = aN
	goto l
v7:
	if ho != 101 {
		n3 = fh
		n4 = dc
		goto aZ
	}
	goto g8
v8:
	if 78 < uint32(hp) {
		goto wa
	}
	if hp == 78 {
		goto g9
	}
	Pl = 53
	if hp != 42 {
		aA = dc
		aD = aJ
		aE = Pl
		aF = dc
		goto j
	}
	dd = Pl
	de = dc
	df = dc
	goto x
v9:
	Pk = 53
	if hp != 13 {
		aA = dc
		aD = aJ
		aE = Pk
		aF = dc
		goto j
	}
	az = Pk
	l = dc
	goto o
g9:
	*(*int32)(unsafe.Add(a, _consts[1])) = el
	if uint32(db) <= uint32(cw+7) {
		h = j
		i = ak
		goto b
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if 41 < uint32(hq) {
		goto wb
	}
	if 10 < uint32(hq) {
		goto wc
	}
	xE = 53
	if hq == 10 {
		az = xE
		l = el
		goto o
	}
	if hq != 0 {
		aA = el
		aD = aJ
		aE = xE
		aF = el
		goto j
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = xE
	aO = aN
	goto l
wa:
	if hp != 110 {
		iC = dc
		goto ag
	}
	goto g9
wb:
	if 68 < uint32(hq) {
		goto wd
	}
	if hq == 68 {
		n1 = el
		goto ce
	}
	Pn = 53
	if hq != 42 {
		aA = el
		aD = aJ
		aE = Pn
		aF = dc
		goto j
	}
	dd = Pn
	de = el
	df = dc
	goto x
wc:
	Pm = 53
	if hq != 13 {
		aA = el
		aD = aJ
		aE = Pm
		aF = el
		goto j
	}
	az = Pm
	l = el
	goto o
wd:
	if hq != 100 {
		n3 = el
		n4 = dc
		goto aZ
	}
	n1 = el
	goto ce
uI:
	if 83 < uint32(hr) {
		goto we
	}
	if hr == 83 {
		goto ha
	}
	Pp = 53
	if hr != 42 {
		aA = eK
		aD = aJ
		aE = Pp
		aF = eK
		goto j
	}
	dd = Pp
	de = eK
	df = eK
	goto x
uJ:
	Po = 53
	if hr != 13 {
		aA = eK
		aD = aJ
		aE = Po
		aF = eK
		goto j
	}
	az = Po
	l = eK
	goto o
ha:
	*(*int32)(unsafe.Add(a, _consts[12])) = fi
	*(*int32)(unsafe.Add(a, _consts[1])) = fi
	if uint32(db) <= uint32(n1+3) {
		h = j
		i = ak
		goto b
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if 12 < uint32(n2) {
		goto wf
	}
	Pq = 94
	if n2 == 10 {
		az = Pq
		l = fi
		goto o
	}
	if n2 == 0 {
		ps = ai
		pt = C
		pu = j
		pv = D
		goto aL
	}
	aA = fi
	aD = aJ
	aE = Pq
	aF = fi
	goto j
we:
	if hr != 115 {
		iC = eK
		goto ag
	}
	goto ha
wf:
	xG = 94
	if n2 == 13 {
		az = xG
		l = fi
		goto o
	}
	goto uH
wg:
	xf = 0
	iy = fj
	goto gQ
wh:
	if jH == 47 {
		Ow = fj
		bw = iw
		dt = ix
		am = iy
		goto t5
	}
	aA = fj
	aD = iw
	aE = ix
	aF = iy
	goto j
uB:
	if 42 < uint32(jH) {
		goto wi
	}
	if jH != 42 {
		aA = fj
		aD = iw
		aE = ix
		aF = iy
		goto j
	}
	fj = fj + 1
	goto uA
uC:
	switch jH + -10 {
	case 0, 3:
		goto wg
	default:
		aA = fj
		aD = iw
		aE = ix
		aF = fj
		goto j
	}
wi:
	goto wh
t0:
	if jC != 112 {
		aK = jB
		aH = 53
		aI = am
		goto k
	}
	goto t1
t2:
	if 76 < uint32(jI) {
		goto wj
	}
	if jI != 76 {
		aK = iv
		aH = 53
		aI = am
		goto k
	}
wk:
	*(*int32)(unsafe.Add(a, _consts[1])) = iD
	iE = cv + 6
	if uint32(bw+32) <= uint32(iE) {
		h = j
		i = ak
		goto b
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	if 13 < uint32(jJ) {
		goto wl
	}
	if 9 < uint32(jJ) {
		goto wm
	}
	Pv = 53
	if jJ != 0 {
		aK = iD
		aH = Pv
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = Pv
	aO = br
	goto l
t3:
	Pu = 53
	switch jI + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = iv
		cD = bw
		cE = ak
		cF = Pu
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = iv
		aH = Pu
		aI = am
		goto k
	}
wj:
	if jI != 108 {
		aK = iv
		aH = 53
		aI = am
		goto k
	}
	goto wk
wl:
	if 69 < uint32(jJ) {
		goto wn
	}
	if jJ != 69 {
		aK = iD
		aH = 53
		aI = am
		goto k
	}
wo:
	*(*int32)(unsafe.Add(a, _consts[1])) = iE
	iF = cv + 7
	if uint32(bw+32) <= uint32(iF) {
		h = j
		i = ak
		goto b
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if 13 < uint32(jK) {
		goto wp
	}
	if 9 < uint32(jK) {
		goto wq
	}
	Px = 53
	if jK != 0 {
		aK = iE
		aH = Px
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = Px
	aO = br
	goto l
wm:
	Pw = 53
	switch jJ + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = iD
		cD = bw
		cE = ak
		cF = Pw
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = iD
		aH = Pw
		aI = am
		goto k
	}
wn:
	if jJ != 101 {
		aK = iD
		aH = 53
		aI = am
		goto k
	}
	goto wo
wp:
	if 77 < uint32(jK) {
		goto wr
	}
	if jK != 77 {
		aK = iE
		aH = 53
		aI = am
		goto k
	}
ws:
	*(*int32)(unsafe.Add(a, _consts[1])) = iF
	iG = cv + 8
	if uint32(bw+32) <= uint32(iG) {
		h = j
		i = ak
		goto b
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	if 13 < uint32(jL) {
		goto wt
	}
	if 9 < uint32(jL) {
		goto wu
	}
	Pz = 53
	if jL != 0 {
		aK = iF
		aH = Pz
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = Pz
	aO = br
	goto l
wq:
	Py = 53
	switch jK + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = iE
		cD = bw
		cE = ak
		cF = Py
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = iE
		aH = Py
		aI = am
		goto k
	}
wr:
	if jK != 109 {
		aK = iE
		aH = 53
		aI = am
		goto k
	}
	goto ws
wt:
	if 69 < uint32(jL) {
		goto wv
	}
	if jL != 69 {
		aK = iF
		aH = 53
		aI = am
		goto k
	}
ww:
	*(*int32)(unsafe.Add(a, _consts[1])) = iG
	gB = cv + 9
	if uint32(bw+32) <= uint32(gB) {
		h = j
		i = ak
		goto b
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if 13 < uint32(jM) {
		goto wx
	}
	if 9 < uint32(jM) {
		goto wy
	}
	PB = 53
	if jM != 0 {
		aK = iG
		aH = PB
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = PB
	aO = br
	goto l
wu:
	PA = 53
	switch jL + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = iF
		cD = bw
		cE = ak
		cF = PA
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = iF
		aH = PA
		aI = am
		goto k
	}
wv:
	if jL != 101 {
		aK = iF
		aH = 53
		aI = am
		goto k
	}
	goto ww
wx:
	if 78 < uint32(jM) {
		goto wz
	}
	if jM != 78 {
		aK = iG
		aH = 53
		aI = am
		goto k
	}
wA:
	*(*int32)(unsafe.Add(a, _consts[1])) = gB
	if uint32(bw+32) <= uint32(cv+10) {
		h = j
		i = ak
		goto b
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if 13 < uint32(jN) {
		goto wB
	}
	if 9 < uint32(jN) {
		goto wC
	}
	PD = 53
	if jN != 0 {
		aK = gB
		aH = PD
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = PD
	aO = br
	goto l
wy:
	PC = 53
	switch jM + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = iG
		cD = bw
		cE = ak
		cF = PC
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = iG
		aH = PC
		aI = am
		goto k
	}
wz:
	if jM != 110 {
		aK = iG
		aH = 53
		aI = am
		goto k
	}
	goto wA
wB:
	if 84 < uint32(jN) {
		goto wD
	}
	if jN != 84 {
		aK = gB
		aH = 53
		aI = am
		goto k
	}
	kU = gB
	goto bo
wC:
	PE = 53
	switch jN + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = gB
		cD = bw
		cE = ak
		cF = PE
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = gB
		aH = PE
		aI = am
		goto k
	}
wD:
	if jN != 116 {
		aK = gB
		aH = 53
		aI = am
		goto k
	}
	kU = gB
	goto bo
tU:
	if jz != 116 {
		aK = jy
		aH = 53
		aI = am
		goto k
	}
	goto tV
tW:
	if 69 < uint32(jO) {
		goto wE
	}
	if jO != 69 {
		aK = iu
		aH = 53
		aI = am
		goto k
	}
wF:
	*(*int32)(unsafe.Add(a, _consts[1])) = iH
	gC = cv + 6
	if uint32(bw+32) <= uint32(gC) {
		h = j
		i = ak
		goto b
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if 13 < uint32(jP) {
		goto wG
	}
	if 9 < uint32(jP) {
		goto wH
	}
	PI = 53
	if jP != 0 {
		aK = iH
		aH = PI
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = PI
	aO = br
	goto l
tX:
	PH = 53
	switch jO + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = iu
		cD = bw
		cE = ak
		cF = PH
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = iu
		aH = PH
		aI = am
		goto k
	}
wE:
	if jO != 101 {
		aK = iu
		aH = 53
		aI = am
		goto k
	}
	goto wF
wG:
	if 78 < uint32(jP) {
		goto wI
	}
	if jP != 78 {
		aK = iH
		aH = 53
		aI = am
		goto k
	}
wJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = gC
	if uint32(bw+32) <= uint32(cv+7) {
		h = j
		i = ak
		goto b
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if 13 < uint32(jQ) {
		goto wK
	}
	if 9 < uint32(jQ) {
		goto wL
	}
	PK = 53
	if jQ != 0 {
		aK = gC
		aH = PK
		aI = am
		goto k
	}
	aP = ai
	aQ = C
	aR = j
	aS = D
	aT = PK
	aO = br
	goto l
wH:
	PJ = 53
	switch jP + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = iH
		cD = bw
		cE = ak
		cF = PJ
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = iH
		aH = PJ
		aI = am
		goto k
	}
wI:
	if jP != 110 {
		aK = iH
		aH = 53
		aI = am
		goto k
	}
	goto wJ
wK:
	if 68 < uint32(jQ) {
		goto wM
	}
	if jQ != 68 {
		aK = gC
		aH = 53
		aI = am
		goto k
	}
	kU = gC
	goto bo
wL:
	PL = 53
	switch jQ + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = gC
		cD = bw
		cE = ak
		cF = PL
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = gC
		aH = PL
		aI = am
		goto k
	}
wM:
	if jQ != 100 {
		aK = gC
		aH = 53
		aI = am
		goto k
	}
	kU = gC
	goto bo
tR:
	if 83 < uint32(jS) {
		goto wN
	}
	if jS != 83 {
		aK = jR
		aH = 53
		aI = am
		goto k
	}
wO:
	*(*int32)(unsafe.Add(a, _consts[12])) = iI
	*(*int32)(unsafe.Add(a, _consts[1])) = iI
	if uint32(bw+32) <= uint32(kU+3) {
		h = j
		i = ak
		goto b
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	if 10 < uint32(s4) {
		goto wP
	}
	PO = 94
	if s4 != 10 {
		goto wQ
	}
	cx = ai
	cy = C
	cz = j
	cA = D
	cB = aU
	cC = iI
	cD = bw
	cE = ak
	cF = PO
	cG = aV
	cH = aW
	cI = aX
	cJ = aY
	cK = aZ
	cL = a0
	cM = a1
	cN = a2
	cO = am
	cP = a3
	cQ = a4
	goto t
tS:
	PN = 53
	switch jS + -10 {
	case 0, 3:
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = jR
		cD = bw
		cE = ak
		cF = PN
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	default:
		aK = jR
		aH = PN
		aI = am
		goto k
	}
wN:
	if jS != 115 {
		aK = jR
		aH = 53
		aI = am
		goto k
	}
	goto wO
wP:
	PP = 94
	if s4 == 13 {
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = iI
		cD = bw
		cE = ak
		cF = PP
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = am
		cP = a3
		cQ = a4
		goto t
	}
	aK = iI
	aH = PP
	aI = am
	goto k
wQ:
	if s4 == 0 {
		ps = ai
		pt = C
		pu = j
		pv = D
		goto aL
	}
	aK = iI
	aH = PO
	aI = am
	goto k
tN:
	if s6 == 13 {
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = jT
		cD = xK
		cE = ak
		cF = aH
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = aI
		cP = a3
		cQ = a4
		goto t
	}
	goto tO
to:
	akr = *(*int32)(unsafe.Add(a, _consts[4]))
	kV = s9 + 1
wR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kV
	if uint32(akr+32) <= uint32(kV+1) {
		h = j
		i = ak
		goto b
	}
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	if PU == 0 {
		V = ai
		r = C
		p = j
		q = D
		W = aU
		v = s7
		X = aV
		Y = aW
		Z = aX
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = s8
		ag = a3
		ah = a4
		goto e
	}
	if PU != 42 {
		kV = kV + 1
		goto wR
	}
	xL = 1
	s9 = kV + 0
	goto gt
tq:
	if ta == 47 {
		cx = ai
		cy = C
		cz = j
		cA = D
		cB = aU
		cC = jU
		cD = PV
		cE = ak
		cF = s7
		cG = aV
		cH = aW
		cI = aX
		cJ = aY
		cK = aZ
		cL = a0
		cM = a1
		cN = a2
		cO = s8
		cP = a3
		cQ = a4
		goto t
	}
	goto tr
hb:
	Qq = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Qq
	*(*int32)(unsafe.Add(a, _consts[1])) = Qq
	td = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if td&223 != 69 {
		e = td
		goto a
	}
	n8 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = n8
	*(*int32)(unsafe.Add(a, _consts[1])) = n8
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	akE = int32(*(*int8)(unsafe.Add(a, uint32(Qr)+uint32(_consts[5]))))
	if akE < 0 {
		au = td
		av = n8
		goto h
	}
	if Qr != 92 {
		Xo = g
		Xp = d
		Xq = f
		Xr = n8
		goto dQ
	}
	ax = 19
	aw = td
	ay = n8
	goto i
hc:
	Qi = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Qi
	*(*int32)(unsafe.Add(a, _consts[1])) = Qi
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Qj&223 != 65 {
		e = Qj
		goto a
	}
	Qk = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Qk
	*(*int32)(unsafe.Add(a, _consts[1])) = Qk
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ql&223 != 85 {
		e = Ql
		goto a
	}
	Qm = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Qm
	*(*int32)(unsafe.Add(a, _consts[1])) = Qm
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qn&223 != 76 {
		e = Qn
		goto a
	}
	Qo = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Qo
	*(*int32)(unsafe.Add(a, _consts[1])) = Qo
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if tc&223 != 84 {
		e = tc
		goto a
	}
	n7 = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = n7
	*(*int32)(unsafe.Add(a, _consts[1])) = n7
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	akD = int32(*(*int8)(unsafe.Add(a, uint32(Qp)+uint32(_consts[5]))))
	if akD < 0 {
		au = tc
		av = n7
		goto h
	}
	if Qp != 92 {
		aa0 = g
		aa1 = d
		aa2 = f
		aa3 = n7
		goto c8
	}
	ax = 60
	aw = tc
	ay = n7
	goto i
wS:
	if iJ != 102 {
		e = iJ
		goto a
	}
	goto hc
hd:
	Qa = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Qa
	*(*int32)(unsafe.Add(a, _consts[1])) = Qa
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Qb&223 != 76 {
		e = Qb
		goto a
	}
	Qc = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Qc
	*(*int32)(unsafe.Add(a, _consts[1])) = Qc
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qd&223 != 65 {
		e = Qd
		goto a
	}
	Qe = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Qe
	*(*int32)(unsafe.Add(a, _consts[1])) = Qe
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qf&223 != 82 {
		e = Qf
		goto a
	}
	Qg = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = Qg
	*(*int32)(unsafe.Add(a, _consts[1])) = Qg
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if tb&223 != 69 {
		e = tb
		goto a
	}
	n6 = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = n6
	*(*int32)(unsafe.Add(a, _consts[1])) = n6
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	akC = int32(*(*int8)(unsafe.Add(a, uint32(Qh)+uint32(_consts[5]))))
	if akC < 0 {
		au = tb
		av = n6
		goto h
	}
	if Qh != 92 {
		aaV = g
		aaW = d
		aaX = f
		aaY = n6
		goto c9
	}
	ax = 59
	aw = tb
	ay = n6
	goto i
wT:
	if 99 < uint32(iJ) {
		goto wS
	}
	if iJ != 99 {
		e = iJ
		goto a
	}
	goto hd
he:
	n5 = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = n5
	*(*int32)(unsafe.Add(a, _consts[1])) = n5
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	akB = int32(*(*int8)(unsafe.Add(a, uint32(P9)+uint32(_consts[5]))))
	if akB < 0 {
		au = ec
		av = n5
		goto h
	}
	if P9 != 92 {
		Ww = g
		Wx = d
		Wy = f
		Wz = n5
		goto d0
	}
	ax = 9
	aw = ec
	ay = n5
	goto i
wU:
	if ec == 105 {
		goto hb
	}
	if ec != 111 {
		e = ec
		goto a
	}
	goto he
et:
	P8 = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = P8
	*(*int32)(unsafe.Add(a, _consts[1])) = P8
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 70 < uint32(iJ) {
		goto wT
	}
	switch iJ + -67 {
	case 0:
		goto hd
	default:
		e = iJ
		goto a
	case 3:
		goto hc
	}
lg:
	if 104 < uint32(ec) {
		goto wU
	}
	if ec != 101 {
		e = ec
		goto a
	}
	goto et
lh:
	if ec == 73 {
		goto hb
	}
	if ec == 79 {
		goto he
	}
	e = ec
	goto a
hf:
	Q4 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Q4
	*(*int32)(unsafe.Add(a, _consts[1])) = Q4
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if tk&223 != 69 {
		e = tk
		goto a
	}
	of = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = of
	*(*int32)(unsafe.Add(a, _consts[1])) = of
	Q5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	akL = int32(*(*int8)(unsafe.Add(a, uint32(Q5)+uint32(_consts[5]))))
	if akL < 0 {
		au = tk
		av = of
		goto h
	}
	if Q5 != 92 {
		XT = g
		XU = d
		XV = f
		XW = of
		goto dK
	}
	ax = 27
	aw = tk
	ay = of
	goto i
hg:
	QR = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = QR
	*(*int32)(unsafe.Add(a, _consts[1])) = QR
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if QS&223 != 78 {
		e = QS
		goto a
	}
	QT = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = QT
	*(*int32)(unsafe.Add(a, _consts[1])) = QT
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 84 < uint32(hv) {
		goto wV
	}
	if uint32(hv) < 83 {
		e = hv
		goto a
	}
	if hv == 84 {
		goto hh
	}
wW:
	Q2 = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Q2
	*(*int32)(unsafe.Add(a, _consts[1])) = Q2
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if tj&223 != 84 {
		e = tj
		goto a
	}
	oe = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = oe
	*(*int32)(unsafe.Add(a, _consts[1])) = oe
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akK = int32(*(*int8)(unsafe.Add(a, uint32(Q3)+uint32(_consts[5]))))
	if akK < 0 {
		au = tj
		av = oe
		goto h
	}
	if Q3 != 92 {
		Zk = g
		Zl = d
		Zm = f
		Zn = oe
		goto ds
	}
	ax = 39
	aw = tj
	ay = oe
	goto i
hi:
	QI = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = QI
	*(*int32)(unsafe.Add(a, _consts[1])) = QI
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 79 < uint32(hu) {
		goto wX
	}
	if hu == 65 {
		goto hj
	}
	if hu != 79 {
		e = hu
		goto a
	}
wY:
	QN = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = QN
	*(*int32)(unsafe.Add(a, _consts[1])) = QN
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QO&223 != 78 {
		e = QO
		goto a
	}
	QP = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = QP
	*(*int32)(unsafe.Add(a, _consts[1])) = QP
	th = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if th&223 != 69 {
		e = th
		goto a
	}
	oc = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = oc
	*(*int32)(unsafe.Add(a, _consts[1])) = oc
	QQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akI = int32(*(*int8)(unsafe.Add(a, uint32(QQ)+uint32(_consts[5]))))
	if akI < 0 {
		au = th
		av = oc
		goto h
	}
	if QQ != 92 {
		Zf = g
		Zg = d
		Zh = f
		Zi = oc
		goto dt
	}
	ax = 38
	aw = th
	ay = oc
	goto i
hk:
	QE = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = QE
	*(*int32)(unsafe.Add(a, _consts[1])) = QE
	QF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QF&223 != 67 {
		e = QF
		goto a
	}
	QG = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = QG
	*(*int32)(unsafe.Add(a, _consts[1])) = QG
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if tf&223 != 72 {
		e = tf
		goto a
	}
	oa = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = oa
	*(*int32)(unsafe.Add(a, _consts[1])) = oa
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akG = int32(*(*int8)(unsafe.Add(a, uint32(QH)+uint32(_consts[5]))))
	if akG < 0 {
		au = tf
		av = oa
		goto h
	}
	if QH != 92 {
		Y5 = g
		Y6 = d
		Y7 = f
		Y8 = oa
		goto dv
	}
	ax = 36
	aw = tf
	ay = oa
	goto i
wZ:
	if eL == 115 {
		goto hf
	}
	if 117 <= uint32(eL) {
		e = eL
		goto a
	}
	goto hk
hl:
	Qu = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Qu
	*(*int32)(unsafe.Add(a, _consts[1])) = Qu
	Qv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Qv&223 != 76 {
		e = Qv
		goto a
	}
	Qw = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Qw
	*(*int32)(unsafe.Add(a, _consts[1])) = Qw
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qx&223 != 65 {
		e = Qx
		goto a
	}
	Qy = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = Qy
	*(*int32)(unsafe.Add(a, _consts[1])) = Qy
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qz&223 != 66 {
		e = Qz
		goto a
	}
	QA = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = QA
	*(*int32)(unsafe.Add(a, _consts[1])) = QA
	QB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if QB&223 != 76 {
		e = QB
		goto a
	}
	QC = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = QC
	*(*int32)(unsafe.Add(a, _consts[1])) = QC
	te = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if te&223 != 69 {
		e = te
		goto a
	}
	n9 = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = n9
	*(*int32)(unsafe.Add(a, _consts[1])) = n9
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	akF = int32(*(*int8)(unsafe.Add(a, uint32(QD)+uint32(_consts[5]))))
	if akF < 0 {
		au = te
		av = n9
		goto h
	}
	if QD != 92 {
		abJ = g
		abK = d
		abL = f
		abM = n9
		goto cZ
	}
	ax = 69
	aw = te
	ay = n9
	goto i
w0:
	if 114 < uint32(eL) {
		goto wZ
	}
	if eL != 108 {
		e = eL
		goto a
	}
	goto hl
w1:
	if uint32(eL) < 83 {
		e = eL
		goto a
	}
	if eL == 84 {
		goto hk
	}
	goto hf
w2:
	switch f1 + -108 {
	case 0:
		goto hi
	default:
		e = f1
		goto a
	case 3:
		goto hg
	}
es:
	Qt = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Qt
	*(*int32)(unsafe.Add(a, _consts[1])) = Qt
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 84 < uint32(eL) {
		goto w0
	}
	if 76 < uint32(eL) {
		goto w1
	}
	if eL != 76 {
		e = eL
		goto a
	}
	goto hl
ld:
	if 107 < uint32(f1) {
		goto w2
	}
	if f1 != 97 {
		e = f1
		goto a
	}
	goto es
le:
	switch f1 + -76 {
	case 0:
		goto hi
	default:
		e = f1
		goto a
	case 3:
		goto hg
	}
w3:
	if hu != 111 {
		e = hu
		goto a
	}
	goto wY
hj:
	QJ = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = QJ
	*(*int32)(unsafe.Add(a, _consts[1])) = QJ
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QK&223 != 83 {
		e = QK
		goto a
	}
	QL = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = QL
	*(*int32)(unsafe.Add(a, _consts[1])) = QL
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if tg&223 != 83 {
		e = tg
		goto a
	}
	ob = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = ob
	*(*int32)(unsafe.Add(a, _consts[1])) = ob
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akH = int32(*(*int8)(unsafe.Add(a, uint32(QM)+uint32(_consts[5]))))
	if akH < 0 {
		au = tg
		av = ob
		goto h
	}
	if QM != 92 {
		Za = g
		Zb = d
		Zc = f
		Zd = ob
		goto du
	}
	ax = 37
	aw = tg
	ay = ob
	goto i
wX:
	if 97 < uint32(hu) {
		goto w3
	}
	if hu != 97 {
		e = hu
		goto a
	}
	goto hj
hh:
	QU = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = QU
	*(*int32)(unsafe.Add(a, _consts[1])) = QU
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if QV&223 != 73 {
		e = QV
		goto a
	}
	QW = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = QW
	*(*int32)(unsafe.Add(a, _consts[1])) = QW
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if QX&223 != 78 {
		e = QX
		goto a
	}
	QY = b + 6
	*(*int32)(unsafe.Add(a, _consts[12])) = QY
	*(*int32)(unsafe.Add(a, _consts[1])) = QY
	QZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if QZ&223 != 85 {
		e = QZ
		goto a
	}
	Q0 = b + 7
	*(*int32)(unsafe.Add(a, _consts[12])) = Q0
	*(*int32)(unsafe.Add(a, _consts[1])) = Q0
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ti&223 != 69 {
		e = ti
		goto a
	}
	od = b + 8
	*(*int32)(unsafe.Add(a, _consts[12])) = od
	*(*int32)(unsafe.Add(a, _consts[1])) = od
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	akJ = int32(*(*int8)(unsafe.Add(a, uint32(Q1)+uint32(_consts[5]))))
	if akJ < 0 {
		au = ti
		av = od
		goto h
	}
	if Q1 != 92 {
		abO = g
		abP = d
		abQ = f
		abR = od
		goto cY
	}
	ax = 70
	aw = ti
	ay = od
	goto i
wV:
	if uint32(hv) < 115 {
		e = hv
		goto a
	}
	if hv == 115 {
		goto wW
	}
	if 117 <= uint32(hv) {
		e = hv
		goto a
	}
	goto hh
la:
	if 82 < uint32(ed) {
		goto w4
	}
	if ed == 60 {
		goto w5
	}
	if ed != 82 {
		e = ed
		goto a
	}
w6:
	Q7 = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Q7
	*(*int32)(unsafe.Add(a, _consts[1])) = Q7
	Q8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Q8&223 != 69 {
		e = Q8
		goto a
	}
	Q9 = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Q9
	*(*int32)(unsafe.Add(a, _consts[1])) = Q9
	Ra = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Ra&223 != 65 {
		e = Ra
		goto a
	}
	Rb = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Rb
	*(*int32)(unsafe.Add(a, _consts[1])) = Rb
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if tl&223 != 75 {
		e = tl
		goto a
	}
	og = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = og
	*(*int32)(unsafe.Add(a, _consts[1])) = og
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akN = int32(*(*int8)(unsafe.Add(a, uint32(Rc)+uint32(_consts[5]))))
	if akN < 0 {
		au = tl
		av = og
		goto h
	}
	if Rc != 92 {
		Y0 = g
		Y1 = d
		Y2 = f
		Y3 = og
		goto dw
	}
	ax = 35
	aw = tl
	ay = og
	goto i
lb:
	if ed != 39 {
		e = ed
		goto a
	}
	UW = b + 1
	goto ec
w7:
	Rd = b + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Rd
	Re = 4
	akO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if akO != 60 {
		w = Re
		x = T
		y = ed
		z = n
		A = s
		B = o
		goto d
	}
	tu = Rd
	cX = Re
	cY = T
	cZ = ed
	goto eo
w4:
	if ed != 114 {
		e = ed
		goto a
	}
	goto w6
w5:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	akM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akM == 60 {
		goto w7
	}
	w = 4
	x = T
	y = ed
	z = n
	A = s
	B = o
	goto d
hm:
	Rj = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Rj
	*(*int32)(unsafe.Add(a, _consts[1])) = Rj
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Rk&223 != 82 {
		e = Rk
		goto a
	}
	Rl = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = Rl
	*(*int32)(unsafe.Add(a, _consts[1])) = Rl
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Rm&223 != 65 {
		e = Rm
		goto a
	}
	Rn = b + 4
	*(*int32)(unsafe.Add(a, _consts[12])) = Rn
	*(*int32)(unsafe.Add(a, _consts[1])) = Rn
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if tn&223 != 89 {
		e = tn
		goto a
	}
	oj = b + 5
	*(*int32)(unsafe.Add(a, _consts[12])) = oj
	*(*int32)(unsafe.Add(a, _consts[1])) = oj
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akR = int32(*(*int8)(unsafe.Add(a, uint32(Ro)+uint32(_consts[5]))))
	if akR < 0 {
		au = tn
		av = oj
		goto h
	}
	if Ro != 92 {
		YV = g
		YW = d
		YX = f
		YY = oj
		goto dx
	}
	ax = 34
	aw = tn
	ay = oj
	goto i
hn:
	oi = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = oi
	*(*int32)(unsafe.Add(a, _consts[1])) = oi
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	akQ = int32(*(*int8)(unsafe.Add(a, uint32(Ri)+uint32(_consts[5]))))
	if akQ < 0 {
		au = dj
		av = oi
		goto h
	}
	if Ri != 92 {
		act = g
		acu = d
		acv = f
		acw = oi
		goto cS
	}
	ax = 8
	aw = dj
	ay = oi
	goto i
w8:
	if uint32(dj) < 114 {
		e = dj
		goto a
	}
	if dj == 114 {
		goto hm
	}
	if 116 <= uint32(dj) {
		e = dj
		goto a
	}
	goto hn
ho:
	Rg = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = Rg
	*(*int32)(unsafe.Add(a, _consts[1])) = Rg
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if tm&223 != 68 {
		e = tm
		goto a
	}
	oh = b + 3
	*(*int32)(unsafe.Add(a, _consts[12])) = oh
	*(*int32)(unsafe.Add(a, _consts[1])) = oh
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	akP = int32(*(*int8)(unsafe.Add(a, uint32(Rh)+uint32(_consts[5]))))
	if akP < 0 {
		au = tm
		av = oh
		goto h
	}
	if Rh != 92 {
		Xj = g
		Xk = d
		Xl = f
		Xm = oh
		goto dR
	}
	ax = 17
	aw = tm
	ay = oh
	goto i
k6:
	if 110 < uint32(dj) {
		goto w8
	}
	if dj == 98 {
		goto k8
	}
	if dj != 110 {
		e = dj
		goto a
	}
	goto ho
k7:
	if dj == 78 {
		goto ho
	}
	if uint32(dj) < 82 {
		e = dj
		goto a
	}
	if dj == 83 {
		goto hn
	}
	goto hm
w9:
	xN = 1
	xO = akU
	goto er
k3:
	xP = xM + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = xP
	*(*int32)(unsafe.Add(a, _consts[1])) = xP
	akT = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(akT+32) <= uint32(xM+2) {
		h = d
		i = cm
		goto b
	}
	akU = int32(*(*uint8)(unsafe.Add(a, uint32(xP))))
	goto w9
k4:
	RF = *(*int32)(unsafe.Add(a, _consts[1]))
	if RE != 92 {
		acD = S
		acE = g
		acF = d
		acG = f
		acH = RF
		goto cQ
	}
	ax = 4
	aw = xO
	ay = RF
	goto i
kZ:
	RI = ol + -96
	if 31 < uint32(RI) {
		goto bE
	}
	if int32(1)<<(uint(RI)%32)&-134217727 != 0 {
		V = S
		r = g
		p = d
		q = f
		W = dn
		v = tp
		X = do
		Y = T
		Z = aw
		aa = n
		ab = dp
		ac = dq
		ad = dr
		ae = ds
		af = dz
		ag = s
		ah = o
		goto e
	}
	goto bE
xa:
	if iK != 92 {
		pn = S
		po = g
		pp = d
		pq = f
		pr = f2
		goto aM
	}
	tp = 18
	tq = f2
	goto kY
a7:
	f2 = f2 + 1
	goto k0
k1:
	if 96 < uint32(iK) {
		goto xb
	}
	if iK == 95 {
		goto a7
	}
	pn = S
	po = g
	pp = d
	pq = f
	pr = f2
	goto aM
k2:
	if 90 < uint32(iK) {
		goto xa
	}
	goto a7
xb:
	if 123 <= base.I32_extend8_s(iK) {
		pn = S
		po = g
		pp = d
		pq = f
		pr = f2
		goto aM
	}
	goto a7
kX:
	if tr == 62 {
		goto xc
	}
	if uint32(tr) < 64 {
		goto xd
	}
	cj = d
	ck = f
	b1 = b
	cl = b + 1
	goto r
cg:
	ak3 = 8
	*(*int32)(unsafe.Add(a, _consts[3])) = ak3
	*(*int32)(unsafe.Add(a, _consts[6])) = ts - b
	ak4 = int32(*(*uint8)(unsafe.Add(a, uint32(ts+-1))))
	if ak4 == 62 {
		goto xe
	}
	ak5 = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(ak5)
xe:
	if g != 0 {
		goto xf
	}
	RT = 396
xg:
	al = d
	an = f
	aj = RT
	goto f
xh:
	RS = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = RS
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RS
	al = d
	an = f
	aj = 367
	goto f
hp:
	RR = b + RQ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RR
	ts = RR
	goto cg
xi:
	RO = 3
	RP = b + RO
	*(*int32)(unsafe.Add(a, _consts[1])) = RP
	ak2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ak2 != 10 {
		ts = RP
		goto cg
	}
	RQ = RO
	goto hp
xd:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	ak1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ak1 == 61 {
		goto xh
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	al = d
	an = f
	aj = 405
	goto f
xc:
	RM = 2
	RN = b + RM
	*(*int32)(unsafe.Add(a, _consts[1])) = RN
	ak0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch ak0 + -10 {
	case 0:
		RQ = RM
		goto hp
	default:
		ts = RN
		goto cg
	case 3:
		goto xi
	}
xf:
	RT = 59
	goto xg
kV:
	RV = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = RV
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RV
	al = d
	an = f
	aj = 366
	goto f
kU:
	RU = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = RU
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RU
	al = d
	an = f
	aj = 375
	goto f
kS:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	ak7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ak7 != 61 {
		*(*int32)(unsafe.Add(a, _consts[6])) = 2
		al = d
		an = f
		aj = 370
		goto f
	}
	RX = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = RX
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RX
	al = d
	an = f
	aj = 372
	goto f
kQ:
	RY = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = RY
	RZ = RY
	goto ep
kP:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	ak8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ak8 == 62 {
		goto kL
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 2
	al = d
	an = f
	aj = 374
	goto f
kO:
	om = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = om
	*(*int32)(unsafe.Add(a, _consts[1])) = om
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(xV) < 60 {
		zE = d
		zF = f
		zG = b
		zH = om
		goto bB
	}
	if xV == 60 {
		tu = om
		cX = 7
		cY = xU
		cZ = U
		goto eo
	}
	if uint32(xV) < 62 {
		goto kM
	}
	zE = d
	zF = f
	zG = b
	zH = om
	goto bB
hq:
	*(*int32)(unsafe.Add(a, _consts[6])) = Sc - b
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c - 1
	f4 = Fn5389(m)
	a = m.M
	c = m.StepsLeft
	ald = m.ExcPending
	if ald != 0 {
		goto c
	}
	ale = 24
	alf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = alf + 1
	alg = base.B2i32(Sd != 60)
	if Sd != 60 {
		goto xj
	}
	Se = -4
xk:
	Sf = *(*int32)(unsafe.Add(a, _consts[6]))
	Sg = *(*int32)(unsafe.Add(a, _consts[2]))
	alh = int32(*(*uint8)(unsafe.Add(a, uint32(Sg+Sf+-2))))
	tx = Se + Sf - base.B2i32(alh == 13)
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = tx
	Sh = Sg + alg
	x3 = 3
	on = 0
xl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(Sh+x3))))
	if oo == 32 {
		goto xm
	}
	if oo != 9 {
		goto xn
	}
xm:
	Si = on + -1
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = Si + tx
	x3 = x3 + 1
	on = Si
	goto xl
ch:
	Sb = x2 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Sb
	Sc = Sb
	goto hq
hr:
	x1 = x0 + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = x1
	alc = int32(*(*uint8)(unsafe.Add(a, uint32(x0)+2)))
	if alc != 10 {
		Sc = x1
		goto hq
	}
	x2 = x1
	goto ch
hs:
	Sa = tw + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Sa
	alb = int32(*(*uint8)(unsafe.Add(a, uint32(tw)+1)))
	switch alb + -10 {
	case 0:
		x2 = Sa
		goto ch
	default:
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	case 3:
		x0 = tw
		goto hr
	}
xo:
	R7 = jW + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = R7
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(R7))))
	if xZ == 34 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	if uint32((xZ+-48)&255) < 10 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	kY = xZ
	kZ = tv
xp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 90 < uint32(kY&255) {
		goto xq
	}
	R8 = kY & 255
	if uint32(R8) <= 47 {
		goto xr
	}
	if uint32((kY+-58)&255) < 7 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
ht:
	*(*int32)(unsafe.Add(a, _consts[1])) = kZ
	if uint32(a6) <= uint32(kZ+3) {
		h = d
		i = cm
		goto b
	}
	ala = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	kY = ala
	kZ = kZ + 1
	goto xp
xs:
	kW = xY
	kX = tv
xt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 90 < uint32(kW&255) {
		goto xu
	}
	R5 = kW & 255
	if uint32(R5) <= 47 {
		goto xv
	}
	if uint32((kW+-58)&255) < 7 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
hu:
	*(*int32)(unsafe.Add(a, _consts[1])) = kX
	if uint32(a6) <= uint32(kX+3) {
		h = d
		i = cm
		goto b
	}
	ak9 = int32(*(*uint8)(unsafe.Add(a, uint32(kX))))
	kW = ak9
	kX = kX + 1
	goto xt
kI:
	if 95 < uint32(f3) {
		goto xw
	}
	if uint32(f3) < 65 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	if uint32(f3) < 91 {
		goto br
	}
	if f3 == 95 {
		goto br
	}
	w = cX
	x = cY
	y = cZ
	z = n
	A = s
	B = o
	goto d
kJ:
	if f3 == 34 {
		goto xo
	}
	if f3 != 39 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	R2 = jW + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = R2
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(R2))))
	if xY == 39 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	if uint32((xY+-48)&255) < 10 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	goto xs
br:
	jX = xW
xx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jX
	if uint32(a6) <= uint32(jX+2) {
		h = d
		i = cm
		goto b
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(jX))))
	if 64 < uint32(hw) {
		goto xy
	}
	if 12 < uint32(hw) {
		goto xz
	}
	if hw != 10 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	x2 = jX
	goto ch
xw:
	R3 = f3 + -96
	if 31 < uint32(R3) {
		goto br
	}
	if int32(1)<<(uint(R3)%32)&-134217727 != 0 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	goto br
a2:
	jX = jX + 1
	goto xx
xA:
	x0 = jX + -1
	goto hr
xy:
	if 95 < uint32(hw) {
		goto xB
	}
	if uint32(hw) < 91 {
		goto a2
	}
	if hw != 95 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	goto a2
xz:
	if hw == 13 {
		goto xA
	}
	if 10 <= uint32((hw+-48)&255) {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	goto a2
xB:
	R4 = hw + -96
	if 31 < uint32(R4) {
		goto a2
	}
	if int32(1)<<(uint(R4)%32)&-134217727 != 0 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	goto a2
xu:
	R6 = kW & 255
	if 96 < uint32(R6) {
		goto xC
	}
	if R6 != 95 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	goto hu
xv:
	if R5 != 39 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	tw = kX + -1
	goto hs
xC:
	if 122 < base.I32_extend8_s(kW) {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	goto hu
xq:
	R9 = kY & 255
	if 96 < uint32(R9) {
		goto xD
	}
	if R9 != 95 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	goto ht
xr:
	if R8 != 34 {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	tw = kZ + -1
	goto hs
xD:
	if 122 < base.I32_extend8_s(kY) {
		w = cX
		x = cY
		y = cZ
		z = n
		A = s
		B = o
		goto d
	}
	goto ht
xj:
	Se = -5
	goto xk
xn:
	Sj = Sh - on
	if oo == 39 {
		Sl = 10
		goto hv
	}
	Sk = 4
	if oo == 34 {
		Sl = Sk
		goto hv
	}
	Sn = Sk
	So = tx + on
	x4 = Sj + 3
xE:
	*(*int32)(unsafe.Add(a, _consts[3])) = Sn
	m.StepsLeft = c - 1
	ali = Fn5426(m, x4, So)
	a = m.M
	c = m.StepsLeft
	alj = m.ExcPending
	if alj != 0 {
		goto c
	}
	Sp = 0
	*(*uint8)(unsafe.Add(a, uint32(f4)+12)) = uint8(Sp)
	*(*int32)(unsafe.Add(a, uint32(f4))) = ali
	*(*int32)(unsafe.Add(a, uint32(f4)+8)) = Sp
	x5 = *(*int32)(unsafe.Add(a, _consts[1]))
	x6 = *(*int32)(unsafe.Add(a, _consts[16]))
	x7 = *(*int32)(unsafe.Add(a, _consts[30]))
	if x7 <= x6 {
		goto xF
	}
	alk = *(*int32)(unsafe.Add(a, _consts[17]))
	Su = x6
	yb = alk
xG:
	*(*int32)(unsafe.Add(a, _consts[17])) = yb + 4
	*(*int32)(unsafe.Add(a, _consts[16])) = Su + 1
	*(*int32)(unsafe.Add(a, uint32(yb))) = f4
	Sv = 0
	yc = *(*int32)(unsafe.Add(a, _consts[4]))
	yd = *(*int32)(unsafe.Add(a, _consts[1]))
	ye = yc - yd
	if uint32(yc) < uint32(ye) {
		goto xH
	}
	yf = ye
xI:
	jY = Sv
	yg = 0
xJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ty = yd + jY
	if yf == jY {
		Sx = yf
		goto hw
	}
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(ty))))
	if yh == 32 {
		goto xK
	}
	if yh != 9 {
		goto xL
	}
xK:
	yi = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ty + yi
	if yh == 9 {
		goto xM
	}
	Sw = yi
xN:
	jY = jY + yi
	yg = Sw | yg
	goto xJ
hv:
	Sm = tx + on + -2
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = Sm
	Sn = Sl
	So = Sm
	x4 = Sj + 4
	goto xE
xF:
	x8 = x7 + 64
	Sq = x6 + 1
	if Sq < x8 {
		goto xO
	}
	Sr = Sq
xP:
	x9 = x8 + (Sr+(x7^-1))&-64
	*(*int32)(unsafe.Add(a, _consts[30])) = x9
	Ss = *(*int32)(unsafe.Add(a, _consts[18]))
	all = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if all != 1 {
		goto xQ
	}
	m.StepsLeft = c - 1
	alm = Fn5422(m, Ss, 4, x9, 0)
	a = m.M
	c = m.StepsLeft
	aln = m.ExcPending
	if aln != 0 {
		goto c
	}
	ya = alm
xR:
	*(*int32)(unsafe.Add(a, _consts[18])) = ya
	St = *(*int32)(unsafe.Add(a, _consts[16]))
	Su = St
	yb = ya + St<<2
	goto xG
xO:
	Sr = x8
	goto xP
xQ:
	m.StepsLeft = c - 1
	alo = Fn5421(m, Ss, 4, x9, 0)
	a = m.M
	c = m.StepsLeft
	alp = m.ExcPending
	if alp != 0 {
		goto c
	}
	ya = alo
	goto xR
xH:
	yf = Sv
	goto xI
hw:
	if ty != yc {
		goto xS
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = x5
	al = d
	an = f
	aj = 398
	goto f
xL:
	Sx = jY
	goto hw
xM:
	Sw = 2
	goto xN
xS:
	tz = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	if ye-jY <= tz {
		goto aA
	}
	yj = 0
	if tz == yj {
		ym = yj
		goto hx
	}
	yk = ty
	yl = x4
	Sy = tz
xT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(yk))))
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(yl))))
	if Sz != SA {
		goto xU
	}
	SB = 1
	SC = Sy + -1
	if SC != 0 {
		yk = yk + SB
		yl = yl + SB
		Sy = SC
		goto xT
	}
	ym = yj
hx:
	if ym != 0 {
		goto aA
	}
	tA = int32(*(*int8)(unsafe.Add(a, uint32(yd+tz+jY))))
	if uint32((tA+-48)&255) < 10 {
		goto aA
	}
	if uint32((tA&-33+-65)&255) < 26 {
		goto aA
	}
	if tA == 95 {
		goto aA
	}
	if tA < 0 {
		goto aA
	}
	if yg != 3 {
		goto xV
	}
	alq = 0
	alr = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	als = Fn3385(m, alr, 8499854, alq)
	a = m.M
	c = m.StepsLeft
	alt = m.ExcPending
	if alt != 0 {
		goto c
	}
	if g != 0 {
		eX = d
		eY = f
		goto E
	}
xV:
	*(*int32)(unsafe.Add(a, uint32(f4)+8)) = Sx
	*(*int32)(unsafe.Add(a, _consts[1])) = x5
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	al = d
	an = f
	aj = 398
	goto f
aA:
	*(*int32)(unsafe.Add(a, _consts[1])) = x5
	SD = 398
	if oo == 39 {
		al = d
		an = f
		aj = SD
		goto f
	}
	alu = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if alu&1 != 0 {
		al = d
		an = f
		aj = SD
		goto f
	}
	alv = *(*int32)(unsafe.Add(a, _consts[11]))
	ci = d + 56
	alw = 8
	alx = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ci))) = alx
	aly = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = aly
	alz = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = alz
	alA = 20
	alB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = alB
	alC = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = alC
	alD = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ci)+20)) = alD
	aq8 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(ci)+28)) = aq8
	aq9 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(ci)+36)) = aq9
	m.StepsLeft = c - 1
	Fn91(m, 11164580, 4)
	a = m.M
	c = m.StepsLeft
	ara = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(ci)+72)) = ara
	arb = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(ci)+64)) = arb
	m.StepsLeft = c - 1
	Fn91(m, 11164616, alw)
	a = m.M
	c = m.StepsLeft
	alE = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(ci)+60)) = alE
	arc = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(ci)+52)) = arc
	ard = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(ci)+44)) = ard
	m.StepsLeft = c - 1
	Fn312(m, 11164596)
	a = m.M
	c = m.StepsLeft
	alF = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ci)+24)) = alF
	alG = 0
	alH = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ci)+80)) = alH
	are = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(ci)+84)) = base.I64_rotl(are, int64(32))
	alI = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(ci)+92)) = alI
	alJ = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(ci)+96)) = alJ
	alK = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(ci)+100)) = alK
	alL = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(ci)+104)) = alL
	alM = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(ci)+108)) = alM
	alN = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ci)+112)) = alN
	alO = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(ci)+116)) = alO
	alP = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ci)+120)) = alP
	alQ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ci)+124)) = alQ
	alR = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(ci)+128)) = alR
	*(*int32)(unsafe.Add(a, _consts[38])) = alG
	alS = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(ci)+132)) = alS
	yn = 0
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(yn)
	alT = 92
	*(*int32)(unsafe.Add(a, _consts[28])) = yn
	alU = 88
	alV = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(alV)
	*(*int64)(unsafe.Add(a, _consts[7])) = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = yn
	m.StepsLeft = c - 1
	Fn315(m, dn, alT)
	a = m.M
	c = m.StepsLeft
	alW = m.ExcPending
	if alW != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3377(m)
	a = m.M
	c = m.StepsLeft
	alX = m.ExcPending
	if alX != 0 {
		goto c
	}
	op = 0
	oq = 1
xW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if oq == 0 {
		goto xX
	}
	SE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = SE
	m.StepsLeft = c - 1
	yo = Fn501(m, d+40, SE)
	a = m.M
	c = m.StepsLeft
	alY = m.ExcPending
	if alY != 0 {
		goto c
	}
	alZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	if alZ == 0 {
		goto hy
	}
	SF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	al0 = *(*int32)(unsafe.Add(a, uint32(SF)))
	SG = al0 + -1
	*(*int32)(unsafe.Add(a, uint32(SF))) = SG
	if SG != 0 {
		goto hy
	}
	al1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = c - 1
	Fn5094(m, al1)
	a = m.M
	c = m.StepsLeft
	al2 = m.ExcPending
	if al2 != 0 {
		goto c
	}
hy:
	al3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if al3 == 0 {
		goto xY
	}
	m.StepsLeft = c - 1
	Fn3383(m)
	a = m.M
	c = m.StepsLeft
	al4 = m.ExcPending
	if al4 != 0 {
		goto c
	}
xX:
	m.StepsLeft = c - 1
	Fn3378(m)
	a = m.M
	c = m.StepsLeft
	al5 = m.ExcPending
	if al5 != 0 {
		goto c
	}
	yp = *(*int32)(unsafe.Add(a, _consts[28]))
	SH = base.B2i32(op != 266)&base.B2i32(op&-2 != 400) | base.B2i32(yp == 0)
	if SH != 0 {
		SI = yp
		goto xZ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = yp
	al6 = 0
	al7 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	al8 = Fn3405(m, al7, al6, 8561721, d+32)
	a = m.M
	c = m.StepsLeft
	al9 = m.ExcPending
	if al9 != 0 {
		goto c
	}
	ama = *(*int32)(unsafe.Add(a, _consts[28]))
	SI = ama
xZ:
	*(*int32)(unsafe.Add(a, uint32(f4)+8)) = SI
	amb = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(f4)+12)) = uint8(amb)
	m.StepsLeft = c - 1
	Fn483(m, d+56)
	a = m.M
	c = m.StepsLeft
	amc = m.ExcPending
	if amc != 0 {
		goto c
	}
	amd = 88
	*(*int32)(unsafe.Add(a, _consts[11])) = alv
	SJ = 0
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(SJ)
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(SJ)
	if SH != 0 {
		goto x0
	}
	SK = 412
x1:
	if g != 0 {
		goto x2
	}
	SL = 398
x3:
	al = d
	an = f
	aj = SL
	goto f
xU:
	ym = Sz - SA
	goto hx
xY:
	switch yo + -398 {
	case 0:
		goto x4
	case 1:
		goto x5
	default:
	}
	if yo != 0 {
		tB = oq
		goto ci
	}
	tB = 0
ci:
	if op != 0 {
		goto x6
	}
	SM = yo
x7:
	op = SM
	oq = tB
	goto xW
x0:
	SK = 398
	goto x1
x2:
	SL = SK
	goto x3
x5:
	tB = oq + -1
	goto ci
x4:
	tB = oq + 1
	goto ci
x6:
	SM = op
	goto x7
hz:
	ST = 3
	yw = k0
x8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yx = yw + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yx
	if uint32(a6) <= uint32(yw+2) {
		h = d
		i = cm
		goto b
	}
	amj = int32(*(*uint8)(unsafe.Add(a, uint32(yx))))
	if amj&248 != 48 {
		w = ST
		x = T
		y = U
		z = n
		A = eM
		B = o
		goto d
	}
	yy = yx
x9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k3 = yy + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = k3
	*(*int32)(unsafe.Add(a, _consts[1])) = k3
	if uint32(a6) <= uint32(yy+2) {
		h = d
		i = cm
		goto b
	}
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	if SU&248 == 48 {
		yy = k3
		goto x9
	}
	if SU == 95 {
		ST = 15
		yw = k3
		goto x8
	}
	gd = S
	o5 = g
	hz = d
	o6 = f
	Wh = k3
	goto d1
hA:
	SR = 3
	yt = k0
ya:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yu = yt + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yu
	if uint32(a6) <= uint32(yt+2) {
		h = d
		i = cm
		goto b
	}
	amg = int32(*(*uint8)(unsafe.Add(a, uint32(yu))))
	amh = int32(*(*uint8)(unsafe.Add(a, uint32(amg)+uint32(_consts[47]))))
	if amh&32 == 0 {
		w = SR
		x = T
		y = U
		z = n
		A = eM
		B = o
		goto d
	}
	yv = yu
yb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k2 = yv + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = k2
	*(*int32)(unsafe.Add(a, _consts[1])) = k2
	if uint32(a6) <= uint32(yv+2) {
		h = d
		i = cm
		goto b
	}
	SS = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	ami = int32(*(*uint8)(unsafe.Add(a, uint32(SS)+uint32(_consts[47]))))
	if ami&32 != 0 {
		yv = k2
		goto yb
	}
	if SS == 95 {
		SR = 16
		yt = k2
		goto ya
	}
	iZ = S
	uO = g
	hB = d
	uP = f
	Ai = k2
	goto cG
yc:
	if eM == 111 {
		goto hz
	}
	if eM != 120 {
		goto bD
	}
	goto hA
en:
	SP = 3
	yq = k0
yd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yr = yq + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yr
	if uint32(a6) <= uint32(yq+2) {
		h = d
		i = cm
		goto b
	}
	amf = int32(*(*uint8)(unsafe.Add(a, uint32(yr))))
	if uint32((amf+-50)&255) < 254 {
		w = SP
		x = T
		y = U
		z = n
		A = eM
		B = o
		goto d
	}
	ys = yr
ye:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k1 = ys + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = k1
	*(*int32)(unsafe.Add(a, _consts[1])) = k1
	if uint32(a6) <= uint32(ys+2) {
		h = d
		i = cm
		goto b
	}
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	if 253 < uint32((SQ+-50)&255) {
		ys = k1
		goto ye
	}
	if SQ&255 == 95 {
		SP = 14
		yq = k1
		goto yd
	}
	i1 = S
	uW = g
	hC = d
	uX = f
	As = k1
	goto cD
kE:
	if 110 < uint32(eM) {
		goto yc
	}
	if eM != 98 {
		goto bD
	}
	goto en
kF:
	if eM == 79 {
		goto hz
	}
	if eM == 88 {
		goto hA
	}
	goto bD
hB:
	tL = 3
	tM = T
	yH = iL
	tN = n
	tO = jZ
	tP = o
	goto eh
yf:
	S7 = 1
	S8 = T
	S9 = tD
	yE = jZ
	Ta = S0
	goto ej
kA:
	tC = yA + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = tC
	*(*int32)(unsafe.Add(a, _consts[1])) = tC
	if uint32(a6) <= uint32(yA+4) {
		h = d
		i = cm
		goto b
	}
	amk = int32(*(*uint8)(unsafe.Add(a, uint32(tC))))
	yz = 1
	iL = tC
	jZ = amk
	goto em
kB:
	if 69 < uint32(SY) {
		goto yg
	}
	SZ = jZ & 255
	if SZ == 46 {
		goto yh
	}
	if SZ != 69 {
		goto cj
	}
	goto hB
yh:
	tD = iL + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = tD
	*(*int32)(unsafe.Add(a, _consts[1])) = tD
	S0 = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if S0 != 95 {
		goto yf
	}
	fI = S
	iO = g
	fJ = d
	iP = f
	dy = b
	iQ = tD
	goto S
cj:
	gg = S
	pS = g
	eV = d
	pT = f
	eW = b
	ac3 = iL
	goto cJ
yg:
	yB = jZ & 255
	if 95 < uint32(yB) {
		goto yi
	}
	if yB != 95 {
		goto cj
	}
	yC = iL + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yC
	if uint32(a6) <= uint32(iL+2) {
		h = d
		i = cm
		goto b
	}
	amm = int32(*(*uint8)(unsafe.Add(a, uint32(yC))))
	amn = int32(*(*uint8)(unsafe.Add(a, uint32(amm)+uint32(_consts[5]))))
	if amn&64 != 0 {
		S1 = yC
		goto kC
	}
	w = 3
	x = T
	y = U
	z = n
	A = jZ
	B = o
	goto d
yi:
	if yB == 101 {
		goto hB
	}
	goto cj
yj:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 12 < uint32(tF) {
		goto yk
	}
	if uint32((tF+-9)&255) < 2 {
		goto ck
	}
yl:
	w = 6
	x = T
	y = U
	z = n
	A = s
	B = o
	goto d
ym:
	S3 = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = S3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S3
	al = d
	an = f
	aj = 359
	goto f
yn:
	S2 = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = S2
	AC = S2
	goto cA
kz:
	yD = b + 2
	*(*int32)(unsafe.Add(a, _consts[12])) = yD
	*(*int32)(unsafe.Add(a, _consts[1])) = yD
	amo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if amo == 42 {
		goto yj
	}
	oO = S
	ln = g
	iS = d
	lo = f
	oP = dn
	oQ = do
	oR = T
	oS = U
	lp = yD
	oT = n
	oU = dp
	oV = dq
	oW = dr
	oX = ds
	oY = dz
	oZ = s
	o0 = o
	goto a5
ky:
	if tE == 47 {
		goto yn
	}
	if tE == 61 {
		goto ym
	}
	cj = d
	ck = f
	b1 = b
	cl = b + 1
	goto r
ck:
	j0 = b + 4
yo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = j0
	if uint32(a6) <= uint32(j0+1) {
		h = d
		i = cm
		goto b
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(j0))))
	if 12 < uint32(tG) {
		goto yp
	}
	if 1 < uint32((tG+-9)&255) {
		oO = S
		ln = g
		iS = d
		lo = f
		oP = dn
		oQ = do
		oR = T
		oS = U
		lp = j0
		oT = n
		oU = dp
		oV = dq
		oW = dr
		oX = ds
		oY = dz
		oZ = s
		o0 = o
		goto a5
	}
hC:
	j0 = j0 + 1
	goto yo
yk:
	if tF == 32 {
		goto ck
	}
	if tF != 13 {
		goto yl
	}
	goto ck
yp:
	if tG == 13 {
		goto hC
	}
	if tG != 32 {
		oO = S
		ln = g
		iS = d
		lo = f
		oP = dn
		oQ = do
		oR = T
		oS = U
		lp = j0
		oT = n
		oU = dp
		oV = dq
		oW = dr
		oX = ds
		oY = dz
		oZ = s
		o0 = o
		goto a5
	}
	goto hC
kw:
	if uint32(tH) < 58 {
		goto yq
	}
	if tH != 61 {
		cj = d
		ck = f
		b1 = b
		cl = k4
		goto r
	}
	S6 = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = S6
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S6
	al = d
	an = f
	aj = 360
	goto f
yq:
	S7 = 0
	S8 = k4
	S9 = n
	yE = s
	Ta = o
	goto ej
yr:
	tL = 5
	tM = tI
	yH = f5
	tN = f5
	tO = yE
	tP = j1
	goto eh
kr:
	tJ = tI + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = tJ
	*(*int32)(unsafe.Add(a, _consts[1])) = tJ
	if uint32(a6) <= uint32(tI+3) {
		h = d
		i = cm
		goto b
	}
	amq = int32(*(*uint8)(unsafe.Add(a, uint32(tJ))))
	yF = 1
	f5 = tJ
	j1 = amq
	goto ek
hD:
	goto yr
ks:
	if 95 < uint32(yG) {
		goto ys
	}
	if j1&255 != 95 {
		fI = S
		iO = g
		fJ = d
		iP = f
		dy = b
		iQ = f5
		goto S
	}
	tK = f5 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = tK
	if uint32(a6) <= uint32(f5+2) {
		h = d
		i = cm
		goto b
	}
	amr = int32(*(*uint8)(unsafe.Add(a, uint32(tK))))
	if uint32((amr+-48)&255) < 10 {
		Tc = tK
		goto ku
	}
	w = 5
	x = tK
	y = U
	z = f5
	A = yE
	B = j1
	goto d
kt:
	if Tb != 69 {
		fI = S
		iO = g
		fJ = d
		iP = f
		dy = b
		iQ = f5
		goto S
	}
	goto hD
ys:
	if j1&255 == 101 {
		goto hD
	}
	fI = S
	iO = g
	fJ = d
	iP = f
	dy = b
	iQ = f5
	goto S
kl:
	if tQ == 45 {
		goto km
	}
	if 10 <= uint32((tQ+-48)&255) {
		w = tL
		x = tM
		y = U
		z = tN
		A = tO
		B = tP
		goto d
	}
	Te = 1
	goto kn
yt:
	yI = 1
	or = yJ
	goto ei
ko:
	yJ = or + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yJ
	if uint32(a6) <= uint32(or+2) {
		h = d
		i = cm
		goto b
	}
	ams = int32(*(*uint8)(unsafe.Add(a, uint32(yJ))))
	if 246 <= uint32((ams+-58)&255) {
		goto yt
	}
	w = Tf
	x = tM
	y = U
	z = Tg
	A = tO
	B = tP
	goto d
kq:
	yI = 0
	or = hx + 0
	Tf = 5
	Tg = Th
	goto ei
kk:
	if tR == 61 {
		goto yu
	}
	if 63 <= uint32(tR) {
		cj = d
		ck = f
		b1 = b
		cl = yL
		goto r
	}
	Tj = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Tj
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tj
	m.StepsLeft = c - 1
	Fn505(m, 1)
	a = m.M
	c = m.StepsLeft
	amt = m.ExcPending
	if amt != 0 {
		goto c
	}
	al = d
	an = f
	aj = 389
	goto f
yu:
	Tk = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Tk
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tk
	al = d
	an = f
	aj = 357
	goto f
kh:
	Tp = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Tp
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tp
	al = d
	an = f
	aj = 379
	goto f
kf:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	amu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if amu != 61 {
		*(*int32)(unsafe.Add(a, _consts[6])) = 2
		al = d
		an = f
		aj = 406
		goto f
	}
	Tt = 3
	*(*int32)(unsafe.Add(a, _consts[6])) = Tt
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tt
	al = d
	an = f
	aj = 407
	goto f
H:
	aL = b
	Tv = cR
	yM = 5
	eN = 0
	yN = 6
yv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tS = Tv & 255
	if tS == 9 {
		goto yw
	}
	if tS != 32 {
		goto yx
	}
yw:
	Tw = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Tw
	if uint32(a6) <= uint32(aL+9) {
		c0 = d
		goto v
	}
	tT = 1
	amA = int32(*(*uint8)(unsafe.Add(a, uint32(Tw))))
	aL = aL + tT
	Tv = amA
	yM = yM + tT
	eN = eN + tT
	yN = yN + tT
	goto yv
j9:
	if 102 < uint32(cR) {
		goto yy
	}
	if 98 < uint32(cR) {
		goto yz
	}
	if cR == 84 {
		es = d
		et = f
		eu = em
		goto C
	}
	if uint32((cR+-97)&255) < 246 {
		goto H
	}
	es = d
	et = f
	eu = em
	goto C
ka:
	if 73 < uint32(cR) {
		goto yA
	}
	switch cR + -70 {
	case 0, 3:
		goto H
	default:
		es = d
		et = f
		eu = em
		goto C
	}
kb:
	if uint32(cR) < 65 {
		es = d
		et = f
		eu = em
		goto C
	}
	if cR != 67 {
		goto H
	}
	es = d
	et = f
	eu = em
	goto C
yA:
	if cR == 79 {
		goto H
	}
	if 81 < uint32(cR) {
		goto H
	}
	es = d
	et = f
	eu = em
	goto C
yy:
	if 111 < uint32(cR) {
		goto yB
	}
	if cR == 111 {
		goto H
	}
	if cR != 105 {
		es = d
		et = f
		eu = em
		goto C
	}
	goto H
yz:
	if cR&125 == 100 {
		goto H
	}
	es = d
	et = f
	eu = em
	goto C
yB:
	if 115 < uint32(cR) {
		goto yC
	}
	if 113 < uint32(cR) {
		goto H
	}
	es = d
	et = f
	eu = em
	goto C
yC:
	if cR == 116 {
		es = d
		et = f
		eu = em
		goto C
	}
	if 119 <= uint32(cR) {
		es = d
		et = f
		eu = em
		goto C
	}
	goto H
yx:
	switch tS + -65 {
	case 0:
		goto hE
	case 1:
		goto hF
	case 2, 4, 6, 7, 9, 10, 11, 12, 13, 15, 16, 19:
		goto bs
	case 3:
		goto hG
	case 5:
		goto hH
	case 8:
		goto hI
	case 14:
		goto hJ
	case 17:
		goto hK
	case 18:
		goto hL
	case 20:
		goto hM
	case 21:
		goto hN
	default:
	}
	switch tS + -97 {
	case 0:
		goto hE
	case 1:
		goto hF
	default:
	case 3:
		goto hG
	case 5:
		goto hH
	case 8:
		goto hI
	case 14:
		goto hJ
	case 17:
		goto hK
	case 18:
		goto hL
	case 20:
		goto hM
	case 21:
		goto hN
	}
bs:
	w = 1
	x = T
	y = U
	z = n
	A = s
	B = o
	goto d
hO:
	UL = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = UL
	iM = 1
	ans = int32(*(*uint8)(unsafe.Add(a, uint32(UL))))
	if ans&223 != 79 {
		w = iM
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UM = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = UM
	ant = int32(*(*uint8)(unsafe.Add(a, uint32(UM))))
	if ant&223 != 76 {
		w = iM
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UN = aL + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = UN
	UO = int32(*(*uint8)(unsafe.Add(a, uint32(UN))))
	if UO&223 != 69 {
		goto yD
	}
	UP = aL + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = UP
	anu = int32(*(*uint8)(unsafe.Add(a, uint32(UP))))
	if anu&223 != 65 {
		w = iM
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UQ = aL + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = UQ
	anv = int32(*(*uint8)(unsafe.Add(a, uint32(UQ))))
	if anv&223 != 78 {
		w = iM
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UR = 0
	uf = UR
yE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yZ = aL + uf
	US = yZ + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = US
	if uint32(a6) <= uint32(yZ+9) {
		h = d
		i = UR
		goto b
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(US))))
	if 31 < uint32(ug) {
		goto yF
	}
	if ug != 9 {
		w = iM
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
yG:
	uf = uf + 1
	goto yE
yH:
	if k8 == 111 {
		goto hO
	}
	goto bs
cl:
	al = d
	an = f
	aj = 383
	goto f
hF:
	UD = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = UD
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(UD))))
	if 79 < uint32(k8) {
		goto yI
	}
	if k8 == 73 {
		goto hP
	}
	if k8 != 79 {
		goto bs
	}
	goto hO
bt:
	al = d
	an = f
	aj = 382
	goto f
hG:
	Uv = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Uv
	j4 = 1
	anf = int32(*(*uint8)(unsafe.Add(a, uint32(Uv))))
	if anf&223 != 79 {
		w = j4
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Uw = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Uw
	ang = int32(*(*uint8)(unsafe.Add(a, uint32(Uw))))
	if ang&223 != 85 {
		w = j4
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Ux = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Ux
	anh = int32(*(*uint8)(unsafe.Add(a, uint32(Ux))))
	if anh&223 != 66 {
		w = j4
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Uy = aL + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Uy
	ani = int32(*(*uint8)(unsafe.Add(a, uint32(Uy))))
	if ani&223 != 76 {
		w = j4
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Uz = aL + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Uz
	anj = int32(*(*uint8)(unsafe.Add(a, uint32(Uz))))
	if anj&223 != 69 {
		w = j4
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UA = 0
	ub = UA
yJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yX = aL + ub
	UB = yX + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = UB
	if uint32(a6) <= uint32(yX+8) {
		h = d
		i = UA
		goto b
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(UB))))
	if 31 < uint32(uc) {
		goto yK
	}
	if uc != 9 {
		w = j4
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
yL:
	ub = ub + 1
	goto yJ
hH:
	Uo = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Uo
	k7 = 1
	anb = int32(*(*uint8)(unsafe.Add(a, uint32(Uo))))
	if anb&223 != 76 {
		w = k7
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Up = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Up
	anc = int32(*(*uint8)(unsafe.Add(a, uint32(Up))))
	if anc&223 != 79 {
		w = k7
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Uq = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Uq
	and = int32(*(*uint8)(unsafe.Add(a, uint32(Uq))))
	if and&223 != 65 {
		w = k7
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Ur = aL + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Ur
	ane = int32(*(*uint8)(unsafe.Add(a, uint32(Ur))))
	if ane&223 != 84 {
		w = k7
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Us = 0
	t9 = Us
yM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yW = aL + t9
	Ut = yW + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Ut
	if uint32(a6) <= uint32(yW+7) {
		h = d
		i = Us
		goto b
	}
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(Ut))))
	if 31 < uint32(ua) {
		goto yN
	}
	if ua != 9 {
		w = k7
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
yO:
	t9 = t9 + 1
	goto yM
hI:
	Ud = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ud
	hy = 1
	am3 = int32(*(*uint8)(unsafe.Add(a, uint32(Ud))))
	if am3&223 != 78 {
		w = hy
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Ue = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ue
	am4 = int32(*(*uint8)(unsafe.Add(a, uint32(Ue))))
	if am4&223 != 84 {
		w = hy
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Uf = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Uf
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(Uf))))
	if Ug&223 != 69 {
		goto yP
	}
	Uh = aL + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Uh
	am5 = int32(*(*uint8)(unsafe.Add(a, uint32(Uh))))
	if am5&223 != 71 {
		w = hy
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Ui = aL + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Ui
	am6 = int32(*(*uint8)(unsafe.Add(a, uint32(Ui))))
	if am6&223 != 69 {
		w = hy
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Uj = aL + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Uj
	am7 = int32(*(*uint8)(unsafe.Add(a, uint32(Uj))))
	if am7&223 != 82 {
		w = hy
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Uk = 0
	t6 = Uk
yQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yU = aL + t6
	Ul = yU + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = Ul
	if uint32(a6) <= uint32(yU+9) {
		h = d
		i = Uk
		goto b
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(Ul))))
	if 31 < uint32(t7) {
		goto yR
	}
	if t7 != 9 {
		w = hy
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
yS:
	t6 = t6 + 1
	goto yQ
hJ:
	T5 = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = T5
	j3 = 1
	amY = int32(*(*uint8)(unsafe.Add(a, uint32(T5))))
	if amY&223 != 66 {
		w = j3
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	T6 = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = T6
	amZ = int32(*(*uint8)(unsafe.Add(a, uint32(T6))))
	if amZ&223 != 74 {
		w = j3
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	T7 = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = T7
	am0 = int32(*(*uint8)(unsafe.Add(a, uint32(T7))))
	if am0&223 != 69 {
		w = j3
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	T8 = aL + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = T8
	am1 = int32(*(*uint8)(unsafe.Add(a, uint32(T8))))
	if am1&223 != 67 {
		w = j3
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	T9 = aL + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = T9
	am2 = int32(*(*uint8)(unsafe.Add(a, uint32(T9))))
	if am2&223 != 84 {
		w = j3
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Ua = 0
	t4 = Ua
yT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yT = aL + t4
	Ub = yT + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Ub
	if uint32(a6) <= uint32(yT+8) {
		h = d
		i = Ua
		goto b
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(Ub))))
	if 31 < uint32(t5) {
		goto yU
	}
	if t5 != 9 {
		w = j3
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
yV:
	t4 = t4 + 1
	goto yT
hK:
	TY = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TY
	ot = 1
	amR = int32(*(*uint8)(unsafe.Add(a, uint32(TY))))
	if amR&223 != 69 {
		w = ot
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TZ = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TZ
	amS = int32(*(*uint8)(unsafe.Add(a, uint32(TZ))))
	if amS&223 != 65 {
		w = ot
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	T1 = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = T1
	amT = int32(*(*uint8)(unsafe.Add(a, uint32(T1))))
	if amT&223 != 76 {
		w = ot
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	T2 = 0
	t2 = T2
yW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yS = aL + t2
	T3 = yS + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = T3
	if uint32(a6) <= uint32(yS+6) {
		h = d
		i = T2
		goto b
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(T3))))
	if 31 < uint32(t3) {
		goto yX
	}
	if t3 != 9 {
		w = ot
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
yY:
	t2 = t2 + 1
	goto yW
hL:
	TQ = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TQ
	j2 = 1
	amM = int32(*(*uint8)(unsafe.Add(a, uint32(TQ))))
	if amM&223 != 84 {
		w = j2
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TR = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TR
	amN = int32(*(*uint8)(unsafe.Add(a, uint32(TR))))
	if amN&223 != 82 {
		w = j2
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TS = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TS
	amO = int32(*(*uint8)(unsafe.Add(a, uint32(TS))))
	if amO&223 != 73 {
		w = j2
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TT = aL + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TT
	amP = int32(*(*uint8)(unsafe.Add(a, uint32(TT))))
	if amP&223 != 78 {
		w = j2
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TU = aL + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = TU
	amQ = int32(*(*uint8)(unsafe.Add(a, uint32(TU))))
	if amQ&223 != 71 {
		w = j2
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TV = 0
	t0 = TV
yZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yR = aL + t0
	TW = yR + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = TW
	if uint32(a6) <= uint32(yR+8) {
		h = d
		i = TV
		goto b
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(TW))))
	if 31 < uint32(t1) {
		goto y0
	}
	if t1 != 9 {
		w = j2
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
y1:
	t0 = t0 + 1
	goto yZ
hM:
	TJ = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TJ
	k6 = 1
	amI = int32(*(*uint8)(unsafe.Add(a, uint32(TJ))))
	if amI&223 != 78 {
		w = k6
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TK = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TK
	amJ = int32(*(*uint8)(unsafe.Add(a, uint32(TK))))
	if amJ&223 != 83 {
		w = k6
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TL = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TL
	amK = int32(*(*uint8)(unsafe.Add(a, uint32(TL))))
	if amK&223 != 69 {
		w = k6
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TM = aL + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TM
	amL = int32(*(*uint8)(unsafe.Add(a, uint32(TM))))
	if amL&223 != 84 {
		w = k6
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TN = 0
	tY = TN
y2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yQ = aL + tY
	TO = yQ + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = TO
	if uint32(a6) <= uint32(yQ+7) {
		h = d
		i = TN
		goto b
	}
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(TO))))
	if 31 < uint32(tZ) {
		goto y3
	}
	if tZ != 9 {
		w = k6
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
y4:
	tY = tY + 1
	goto y2
hN:
	TE = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TE
	os = 1
	amF = int32(*(*uint8)(unsafe.Add(a, uint32(TE))))
	if amF&223 != 79 {
		w = os
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TF = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TF
	amG = int32(*(*uint8)(unsafe.Add(a, uint32(TF))))
	if amG&223 != 73 {
		w = os
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TG = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TG
	amH = int32(*(*uint8)(unsafe.Add(a, uint32(TG))))
	if amH&223 != 68 {
		w = os
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	tW = eN
y5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yP = b + tW
	TH = yP + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TH
	if uint32(a6) <= uint32(yP+6) {
		c0 = d
		goto v
	}
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(TH))))
	if 31 < uint32(tX) {
		goto y6
	}
	if tX != 9 {
		w = os
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
y7:
	tW = tW + 1
	goto y5
hE:
	Tx = aL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Tx
	k5 = 1
	amB = int32(*(*uint8)(unsafe.Add(a, uint32(Tx))))
	if amB&223 != 82 {
		w = k5
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Ty = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ty
	amC = int32(*(*uint8)(unsafe.Add(a, uint32(Ty))))
	if amC&223 != 82 {
		w = k5
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Tz = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Tz
	amD = int32(*(*uint8)(unsafe.Add(a, uint32(Tz))))
	if amD&223 != 65 {
		w = k5
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TA = aL + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TA
	amE = int32(*(*uint8)(unsafe.Add(a, uint32(TA))))
	if amE&223 != 89 {
		w = k5
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TB = 0
	tU = TB
y8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yO = aL + tU
	TC = yO + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = TC
	if uint32(a6) <= uint32(yO+7) {
		h = d
		i = TB
		goto b
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(TC))))
	if 31 < uint32(tV) {
		goto y9
	}
	if tV != 9 {
		w = k5
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
za:
	tU = tU + 1
	goto y8
y9:
	if tV == 32 {
		goto za
	}
	if tV != 41 {
		w = k5
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TD = 7
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + tU + TD
	*(*int32)(unsafe.Add(a, _consts[1])) = yO + TD
	al = d
	an = f
	aj = 384
	goto f
y6:
	if tX == 32 {
		goto y7
	}
	if tX != 41 {
		w = os
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TI = 6
	*(*int32)(unsafe.Add(a, _consts[6])) = tW + TI
	*(*int32)(unsafe.Add(a, _consts[1])) = yP + TI
	al = d
	an = f
	aj = 388
	goto f
y3:
	if tZ == 32 {
		goto y4
	}
	if tZ != 41 {
		w = k6
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TP = 7
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + tY + TP
	*(*int32)(unsafe.Add(a, _consts[1])) = yQ + TP
	al = d
	an = f
	aj = 387
	goto f
y0:
	if t1 == 32 {
		goto y1
	}
	if t1 != 41 {
		w = j2
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	TX = 8
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + t0 + TX
	*(*int32)(unsafe.Add(a, _consts[1])) = yR + TX
	goto cl
yX:
	if t3 == 32 {
		goto yY
	}
	if t3 != 41 {
		w = ot
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	T4 = 6
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + t2 + T4
	*(*int32)(unsafe.Add(a, _consts[1])) = yS + T4
	if g == 0 {
		goto bt
	}
	amU = 0
	amV = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	amW = Fn3385(m, amV, 8510641, amU)
	a = m.M
	c = m.StepsLeft
	amX = m.ExcPending
	if amX != 0 {
		goto c
	}
	eX = d
	eY = f
	goto E
yU:
	if t5 == 32 {
		goto yV
	}
	if t5 != 41 {
		w = j3
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Uc = 8
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + t4 + Uc
	*(*int32)(unsafe.Add(a, _consts[1])) = yT + Uc
	al = d
	an = f
	aj = 385
	goto f
cm:
	al = d
	an = f
	aj = 381
	goto f
yP:
	Un = Ug
	ou = yM
zb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t8 = Un & 255
	if 31 < uint32(t8) {
		goto zc
	}
	if t8 != 9 {
		w = hy
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
zd:
	yV = b + ou
	*(*int32)(unsafe.Add(a, _consts[1])) = yV
	if uint32(a6) <= uint32(yV+1) {
		c0 = d
		goto v
	}
	ana = int32(*(*uint8)(unsafe.Add(a, uint32(yV))))
	Un = ana
	ou = ou + 1
	goto zb
yR:
	if t7 == 32 {
		goto yS
	}
	if t7 != 41 {
		w = hy
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Um = 9
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + t6 + Um
	*(*int32)(unsafe.Add(a, _consts[1])) = yU + Um
	if g == 0 {
		goto cm
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8192, 8509578, 0)
	a = m.M
	c = m.StepsLeft
	am8 = m.ExcPending
	if am8 != 0 {
		goto c
	}
	am9 = *(*int32)(unsafe.Add(a, _consts[19]))
	if am9 != 0 {
		eX = d
		eY = f
		goto E
	}
	goto cm
ze:
	if t8 != 41 {
		w = hy
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = ou
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ou
	goto cm
zc:
	if t8 != 32 {
		goto ze
	}
	goto zd
yN:
	if ua == 32 {
		goto yO
	}
	if ua != 41 {
		w = k7
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	Uu = 7
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + t9 + Uu
	*(*int32)(unsafe.Add(a, _consts[1])) = yW + Uu
	goto bt
yK:
	if uc == 32 {
		goto yL
	}
	if uc != 41 {
		w = j4
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UC = 8
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + ub + UC
	*(*int32)(unsafe.Add(a, _consts[1])) = yX + UC
	if g == 0 {
		goto bt
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8192, 8509649, 0)
	a = m.M
	c = m.StepsLeft
	ank = m.ExcPending
	if ank != 0 {
		goto c
	}
	anl = *(*int32)(unsafe.Add(a, _consts[19]))
	if anl != 0 {
		eX = d
		eY = f
		goto E
	}
	goto bt
hP:
	UE = aL + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = UE
	k9 = 1
	anm = int32(*(*uint8)(unsafe.Add(a, uint32(UE))))
	if anm&223 != 78 {
		w = k9
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UF = aL + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = UF
	ann = int32(*(*uint8)(unsafe.Add(a, uint32(UF))))
	if ann&223 != 65 {
		w = k9
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UG = aL + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = UG
	ano = int32(*(*uint8)(unsafe.Add(a, uint32(UG))))
	if ano&223 != 82 {
		w = k9
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UH = aL + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = UH
	anp = int32(*(*uint8)(unsafe.Add(a, uint32(UH))))
	if anp&223 != 89 {
		w = k9
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UI = 0
	ud = UI
zf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yY = aL + ud
	UJ = yY + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = UJ
	if uint32(a6) <= uint32(yY+8) {
		h = d
		i = UI
		goto b
	}
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(UJ))))
	if 31 < uint32(ue) {
		goto zg
	}
	if ue != 9 {
		w = k9
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
zh:
	ud = ud + 1
	goto zf
yI:
	if 105 < uint32(k8) {
		goto yH
	}
	if k8 != 105 {
		goto bs
	}
	goto hP
zg:
	if ue == 32 {
		goto zh
	}
	if ue != 41 {
		w = k9
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UK = 8
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + ud + UK
	*(*int32)(unsafe.Add(a, _consts[1])) = yY + UK
	if g == 0 {
		goto cl
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8192, 8509793, 0)
	a = m.M
	c = m.StepsLeft
	anq = m.ExcPending
	if anq != 0 {
		goto c
	}
	anr = *(*int32)(unsafe.Add(a, _consts[19]))
	if anr != 0 {
		eX = d
		eY = f
		goto E
	}
	goto cl
cn:
	al = d
	an = f
	aj = 386
	goto f
yD:
	UU = UO
	ov = yN
zi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	uh = UU & 255
	if 31 < uint32(uh) {
		goto zj
	}
	if uh != 9 {
		w = iM
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
zk:
	y0 = b + ov
	*(*int32)(unsafe.Add(a, _consts[1])) = y0
	if uint32(a6) <= uint32(y0+1) {
		c0 = d
		goto v
	}
	anz = int32(*(*uint8)(unsafe.Add(a, uint32(y0))))
	UU = anz
	ov = ov + 1
	goto zi
yF:
	if ug == 32 {
		goto yG
	}
	if ug != 41 {
		w = iM
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	UT = 9
	*(*int32)(unsafe.Add(a, _consts[6])) = eN + uf + UT
	*(*int32)(unsafe.Add(a, _consts[1])) = yZ + UT
	if g == 0 {
		goto cn
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8192, 8509721, 0)
	a = m.M
	c = m.StepsLeft
	anw = m.ExcPending
	if anw != 0 {
		goto c
	}
	anx = *(*int32)(unsafe.Add(a, _consts[19]))
	if anx != 0 {
		eX = d
		eY = f
		goto E
	}
	goto cn
zl:
	if uh != 41 {
		w = iM
		x = T
		y = U
		z = n
		A = s
		B = o
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = ov
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ov
	goto cn
zj:
	if uh != 32 {
		goto zl
	}
	goto zk
bu:
	U8 = 269
	U9 = *(*int32)(unsafe.Add(a, _consts[10]))
	if U9 == 0 {
		c1 = S
		cS = g
		cT = d
		cU = f
		cV = U8
		goto u
	}
	Va = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Va
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Va
	Vb = *(*int32)(unsafe.Add(a, uint32(S)))
	Vc = Vb + 16
	anS = *(*int32)(unsafe.Add(a, uint32(Vb)+12))
	m.StepsLeft = c - 1
	anT = m.T0[U9].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+40, d+56, Vc, anS)
	a = m.M
	c = m.StepsLeft
	anU = m.ExcPending
	if anU != 0 {
		goto c
	}
	anV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	oz = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = c - 1
	ld = Fn5415(m, oz&-8+24)
	a = m.M
	c = m.StepsLeft
	anW = m.ExcPending
	if anW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ld)+12)) = oz
	Vd = 0
	*(*int32)(unsafe.Add(a, uint32(ld)+8)) = Vd
	*(*int64)(unsafe.Add(a, uint32(ld))) = 94489280513
	Ve = ld + 16
	if oz == Vd {
		goto zm
	}
	base.MemoryCopy(m, Ve, anV, oz)
zm:
	anX = 0
	*(*uint8)(unsafe.Add(a, uint32(Ve+oz))) = uint8(anX)
	Vf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if Vf == Vc {
		goto zn
	}
	m.StepsLeft = c - 1
	Fn5416(m, Vf)
	a = m.M
	c = m.StepsLeft
	anY = m.ExcPending
	if anY != 0 {
		goto c
	}
zn:
	uk = *(*int32)(unsafe.Add(a, uint32(S)))
	anZ = int32(*(*uint8)(unsafe.Add(a, uint32(uk)+4)))
	if anZ&64 != 0 {
		goto hQ
	}
	an0 = *(*int32)(unsafe.Add(a, uint32(uk)))
	Vg = an0 + -1
	*(*int32)(unsafe.Add(a, uint32(uk))) = Vg
	if Vg != 0 {
		goto hQ
	}
	m.StepsLeft = c - 1
	Fn5416(m, uk)
	a = m.M
	c = m.StepsLeft
	an1 = m.ExcPending
	if an1 != 0 {
		goto c
	}
hQ:
	*(*int32)(unsafe.Add(a, uint32(S))) = ld
	an2 = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	if an2&64 != 0 {
		goto zo
	}
	Vh = 262
zp:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Vh
	c1 = S
	cS = g
	cT = d
	cU = f
	cV = U8
	goto u
jX:
	if j5 != 0 {
		goto zq
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 6
	anG = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(S))) = anG
	goto bu
jV:
	*(*int32)(unsafe.Add(a, _consts[6])) = bX - b
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1
	goto T
jW:
	anF = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	if anF != 92 {
		iN = ow
		goto bC
	}
	if uint32(bX) <= uint32(ow) {
		iN = ow
		goto bC
	}
	U0 = iN + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = U0
	iN = U0
	goto bC
zq:
	U1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+y2)+1)))
	switch U1 + -10 {
	case 0, 3:
		goto zr
	default:
	}
zs:
	anJ = *(*int32)(unsafe.Add(a, uint32(U1<<2)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(S))) = anJ
	goto bu
zr:
	anH = 24
	anI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = anI + 1
	goto zs
a6:
	U7 = U2 + -1
	if U7 != 0 {
		U2 = U7
		lb = lb + 1
		ox = uj
		goto jZ
	}
	goto bu
ed:
	U6 = ox + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = U6
	uj = U6
	goto a6
j0:
	anR = int32(*(*uint8)(unsafe.Add(a, uint32(lb+1))))
	if anR == 10 {
		uj = ox
		goto a6
	}
	goto ed
j2:
	anQ = 0
	*(*uint8)(unsafe.Add(a, uint32(gD))) = uint8(anQ)
	U5 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(U5)+12)) = gD - U5 + -16
	goto bu
j3:
	*(*uint8)(unsafe.Add(a, uint32(gD))) = uint8(U4)
	y5 = gD + 1
	oy = lc
	goto ee
j5:
	anK = 92
	*(*uint8)(unsafe.Add(a, uint32(gD))) = uint8(anK)
	anL = int32(*(*uint8)(unsafe.Add(a, uint32(y3))))
	*(*uint8)(unsafe.Add(a, uint32(gD)+1)) = uint8(anL)
	y5 = gD + 2
	oy = y3
	goto ee
ef:
	anO = 24
	anP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = anP + 1
	goto eg
j6:
	anN = int32(*(*uint8)(unsafe.Add(a, uint32(oy)+1)))
	if anN == 10 {
		goto eg
	}
	goto ef
zo:
	Vh = 6
	goto zp
aQ:
	bd = S
	be = g
	aG = d
	a5 = f
	bf = dn
	fk = j6
	j7 = f6
	bx = a6
	dm = 0
	bg = do
	bh = T
	bi = U
	bj = n
	bk = dp
	bl = dq
	bm = dr
	bn = ds
	bo = dz
	bp = s
	bq = o
zt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y6 = j7 & 255
	if 32 < uint32(y6) {
		goto zu
	}
	if 12 < uint32(y6) {
		goto zv
	}
	if uint32((j7+-9)&255) < 2 {
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = fk
		eT = bx
		fw = dm
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	}
	V = bd
	r = be
	p = aG
	q = a5
	W = bf
	v = dm
	X = bg
	Y = bh
	Z = bi
	aa = bj
	ab = bk
	ac = bl
	ad = bm
	ae = bn
	af = bo
	ag = bp
	ah = bq
	goto e
jT:
	if 45 < uint32(f6) {
		goto zw
	}
	if uint32(f6) < 37 {
		goto aQ
	}
	if f6 != 38 {
		qg = d
		qh = f
		qi = b
		qj = j6
		goto aD
	}
	Vi = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Vi
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Vi
	al = d
	an = f
	aj = 369
	goto f
jU:
	if f6 == 32 {
		goto aQ
	}
	if f6 != 13 {
		qg = d
		qh = f
		qi = b
		qj = j6
		goto aD
	}
	goto aQ
zw:
	if uint32(f6) < 48 {
		goto aQ
	}
	if f6 != 61 {
		qg = d
		qh = f
		qi = b
		qj = j6
		goto aD
	}
	Vj = 2
	*(*int32)(unsafe.Add(a, _consts[6])) = Vj
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Vj
	al = d
	an = f
	aj = 362
	goto f
I:
	zn = eS + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = zn
	if uint32(eT) <= uint32(eS+4) {
		c0 = eR
		goto v
	}
	aoj = int32(*(*uint8)(unsafe.Add(a, uint32(zn))))
	bd = fs
	be = ft
	aG = eR
	a5 = fu
	bf = fv
	fk = zn
	j7 = aoj
	bx = eT
	dm = fw
	bg = fx
	bh = fy
	bi = fz
	bj = fA
	bk = fB
	bl = fC
	bm = fD
	bn = fE
	bo = fF
	bp = fG
	bq = fH
	goto zt
zu:
	if 36 < uint32(y6) {
		goto zx
	}
	Vl = j7 & 255
	if uint32(Vl) < 35 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = dm
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	if Vl == 36 {
		lj = aG
		lk = a5
		goto ap
	}
	oA = fk + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = oA
	if uint32(fk+2) < uint32(bx) {
		goto zy
	}
aB:
	h = aG
	i = 0
	goto b
zv:
	Vk = j7 & 255
	if Vk == 13 {
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = fk
		eT = bx
		fw = dm
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	}
	if Vk == 32 {
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = fk
		eT = bx
		fw = dm
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	}
	V = bd
	r = be
	p = aG
	q = a5
	W = bf
	v = dm
	X = bg
	Y = bh
	Z = bi
	aa = bj
	ab = bk
	ac = bl
	ad = bm
	ae = bn
	af = bo
	ag = bp
	ah = bq
	goto e
hR:
	zl = Vv
	Vy = Vw
	Vz = Vx
hS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch zl {
	case 0:
		goto zz
	default:
	}
	li = Vz + 1
zA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = li
	if uint32(bx) <= uint32(li+1) {
		c0 = aG
		goto v
	}
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	aoi = int32(*(*uint8)(unsafe.Add(a, uint32(zm)+uint32(_consts[47]))))
	if aoi&64 != 0 {
		li = li + 1
		goto zA
	}
	VB = li + 0
	if zm == 47 {
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = VB
		eT = bx
		fw = uu
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	}
	if zm == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = uu
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	zl = 0
	Vy = VB
	goto hS
J:
	Vv = 0
	Vw = fp
	Vx = fq
	uu = fr
	goto hR
hT:
	fp = zk
	fq = zk
	fr = Vu
	goto J
F:
	lg = eQ + 1
zB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = lg
	if uint32(bx) <= uint32(lg+1) {
		c0 = aG
		goto v
	}
	Vt = int32(*(*uint8)(unsafe.Add(a, uint32(lg))))
	aog = int32(*(*uint8)(unsafe.Add(a, uint32(Vt)+uint32(_consts[47]))))
	if aog&2 != 0 {
		lg = lg + 1
		goto zB
	}
	if Vt == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = eo
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	fs = bd
	ft = be
	eR = aG
	fu = a5
	fv = bf
	eS = lg + 0
	eT = bx
	fw = eo
	fx = bg
	fy = bh
	fz = bi
	fA = bj
	fB = bk
	fC = bl
	fD = bm
	fE = bn
	fF = bo
	fG = bp
	fH = bq
	goto I
hU:
	gE = oA
	cu = dm
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f7 = gE + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = f7
	dv = gE + 2
	if uint32(bx) <= uint32(dv) {
		goto aB
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	if 31 < uint32(fl) {
		goto zC
	}
	if 9 < uint32(fl) {
		goto zD
	}
	if fl == 9 {
		gE = f7
		goto bv
	}
	if fl == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = cu
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	eQ = f7
	eo = cu
	goto F
zE:
	ul = fk + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ul
	if uint32(bx) <= uint32(fk+2) {
		c0 = aG
		goto v
	}
	Vn = int32(*(*uint8)(unsafe.Add(a, uint32(ul))))
	if Vn == 42 {
		zk = ul
		Vu = dm
		goto hT
	}
	if Vn != 47 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = dm
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	eQ = ul
	eo = dm
	goto F
zF:
	*(*int32)(unsafe.Add(a, _consts[1])) = fk + 1
	an3 = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+1)))
	if an3 != 46 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = dm
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fk + 2
	an4 = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+2)))
	if an4 != 46 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = dm
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	lj = aG
	lk = a5
	goto ap
zy:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(oA))))
	if 12 < uint32(oB) {
		goto zG
	}
	if oB == 10 {
		goto hU
	}
	if oB == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = dm
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	eQ = oA
	eo = dm
	goto F
zx:
	Vm = j7 & 255
	if uint32(Vm) < 46 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = dm
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	if Vm == 46 {
		goto zF
	}
	if uint32(j7&255) < 48 {
		goto zE
	}
	V = bd
	r = be
	p = aG
	q = a5
	W = bf
	v = dm
	X = bg
	Y = bh
	Z = bi
	aa = bj
	ab = bk
	ac = bl
	ad = bm
	ae = bn
	af = bo
	ag = bp
	ah = bq
	goto e
zG:
	if oB == 13 {
		goto hU
	}
	if oB == 91 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = dm
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	eQ = oA
	eo = dm
	goto F
bw:
	eQ = us
	eo = ut
	goto F
hV:
	oG = zj + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = oG
	*(*int32)(unsafe.Add(a, _consts[1])) = oG
	if uint32(bx) <= uint32(zj+2) {
		h = aG
		i = 0
		goto b
	}
	Vs = int32(*(*uint8)(unsafe.Add(a, uint32(oG))))
	aof = int32(*(*uint8)(unsafe.Add(a, uint32(Vs)+uint32(_consts[47]))))
	if aof&2 != 0 {
		us = oG
		ut = 26
		goto bw
	}
	if Vs != 0 {
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = oG
		eT = bx
		fw = 26
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	}
	lj = aG
	lk = a5
	goto ap
zH:
	if oC == 13 {
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = dv
		eT = bx
		fw = cu
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	}
	us = dv
	ut = cu
	goto bw
zI:
	if oE == 46 {
		zj = j8
		goto hV
	}
	eQ = j8
	eo = cu
	goto F
hW:
	fs = bd
	ft = be
	eR = aG
	fu = a5
	fv = bf
	eS = j8
	eT = bx
	fw = cu
	fx = bg
	fy = bh
	fz = bi
	fA = bj
	fB = bk
	fC = bl
	fD = bm
	fE = bn
	fF = bo
	fG = bp
	fH = bq
	goto I
zJ:
	if oE != 13 {
		goto zI
	}
	goto hW
zC:
	if 36 < uint32(fl) {
		goto zK
	}
	if fl == 32 {
		gE = f7
		goto bv
	}
	if uint32(fl) < 35 {
		eQ = f7
		eo = cu
		goto F
	}
	if fl == 36 {
		zj = f7
		goto hV
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	if uint32(bx) <= uint32(gE+3) {
		goto aB
	}
	Vo = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	an5 = int32(*(*uint8)(unsafe.Add(a, uint32(Vo)+uint32(_consts[47]))))
	if an5&2 != 0 {
		us = dv
		ut = cu
		goto bw
	}
	if Vo == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = cu
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	gE = dv
	goto bv
zD:
	switch fl + -10 {
	case 0, 3:
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = f7
		eT = bx
		fw = cu
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	default:
		eQ = f7
		eo = cu
		goto F
	}
zK:
	if uint32(fl) < 46 {
		eQ = f7
		eo = cu
		goto F
	}
	if fl == 46 {
		goto zL
	}
	if 48 <= uint32(fl) {
		eQ = f7
		eo = cu
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	if uint32(bx) <= uint32(gE+3) {
		goto aB
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if 12 < uint32(oC) {
		goto zM
	}
	if oC == 10 {
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = dv
		eT = bx
		fw = cu
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	}
	if oC == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = cu
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	eQ = dv
	eo = cu
	goto F
zM:
	if oC != 42 {
		goto zH
	}
	bV = dv
	bZ = cu
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	um = bV + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = um
	if uint32(bx) <= uint32(bV+2) {
		goto aB
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(um))))
	an6 = int32(*(*int8)(unsafe.Add(a, uint32(y7)+uint32(_consts[47]))))
	if an6 < 0 {
		bV = um
		goto q
	}
	if y7 == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = bZ
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	if uint32(y7) < 14 {
		goto zN
	}
	Vp = 0
zO:
	y8 = Vp
	aC = bZ
	gF = um
hX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch y8 {
	case 0:
		goto zP
	default:
	}
	fm = gF + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fm
	eO = 0
	bW = gF + 2
	if uint32(bx) <= uint32(bW) {
		h = aG
		i = eO
		goto b
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	an7 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[47]))))
	if an7&64 != 0 {
		ur = fm
		goto co
	}
	if 32 < uint32(eP) {
		goto zQ
	}
	if 10 < uint32(eP) {
		goto zR
	}
	if eP == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	if uint32(eP) < 9 {
		fp = fm
		fq = bW
		fr = aC
		goto J
	}
	fn = aC
	fo = fm
K:
	y8 = 1
	aC = fn
	gF = fo
	goto hX
zL:
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	j8 = gE + 3
	if uint32(bx) <= uint32(j8) {
		goto aB
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if 12 < uint32(oD) {
		goto zS
	}
	if oD == 10 {
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = dv
		eT = bx
		fw = cu
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	}
	if oD == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = cu
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	eQ = dv
	eo = cu
	goto F
zS:
	if oD == 13 {
		fs = bd
		ft = be
		eR = aG
		fu = a5
		fv = bf
		eS = dv
		eT = bx
		fw = cu
		fx = bg
		fy = bh
		fz = bi
		fA = bj
		fB = bk
		fC = bl
		fD = bm
		fE = bn
		fF = bo
		fG = bp
		fH = bq
		goto I
	}
	if oD != 46 {
		us = dv
		ut = cu
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = j8
	if uint32(bx) <= uint32(gE+4) {
		goto aB
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(j8))))
	if 12 < uint32(oE) {
		goto zJ
	}
	if oE == 10 {
		goto hW
	}
	if oE == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = cu
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	eQ = j8
	eo = cu
	goto F
zN:
	Vp = 1
	goto zO
zT:
	if j9 != 47 {
		bV = f8
		bZ = aC
		goto q
	}
	gE = f8
	cu = aC
	goto bv
cp:
	Vv = 1
	Vw = zg
	Vx = zh
	uu = zi
	goto hR
co:
	zg = ur
	zh = ur
	zi = aC
	goto cp
hY:
	oF = uq + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = oF
	*(*int32)(unsafe.Add(a, _consts[1])) = oF
	if uint32(bx) <= uint32(uq+2) {
		h = aG
		i = eO
		goto b
	}
	Vr = int32(*(*uint8)(unsafe.Add(a, uint32(oF))))
	aoe = int32(*(*uint8)(unsafe.Add(a, uint32(Vr)+uint32(_consts[47]))))
	if aoe&4 != 0 {
		zk = oF
		Vu = 26
		goto hT
	}
	if Vr == 0 {
		lj = aG
		lk = a5
		goto ap
	}
	zg = uq
	zh = oF
	zi = 26
	goto cp
zU:
	*(*int32)(unsafe.Add(a, _consts[1])) = kb
	if uint32(bx) <= uint32(gF+4) {
		h = aG
		i = eO
		goto b
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(kb))))
	aod = int32(*(*uint8)(unsafe.Add(a, uint32(zf)+uint32(_consts[47]))))
	if aod&64 != 0 {
		ur = kb
		goto co
	}
	if zf == 46 {
		uq = kb
		goto hY
	}
	if zf == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	fp = kb
	fq = bW
	fr = aC
	goto J
zP:
	f8 = gF + 1
zV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = f8
	if uint32(bx) <= uint32(f8+1) {
		c0 = aG
		goto v
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	if 13 < uint32(j9) {
		goto zW
	}
	if 9 < uint32(j9) {
		goto zX
	}
	if j9 == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	bV = f8
	bZ = aC
	goto q
zW:
	if 42 < uint32(j9) {
		goto zT
	}
	if j9 != 42 {
		bV = f8
		bZ = aC
		goto q
	}
	f8 = f8 + 1
	goto zV
zX:
	switch j9 + -10 {
	case 0, 3:
		fn = aC
		fo = f8
		goto K
	default:
		bV = f8
		bZ = aC
		goto q
	}
zQ:
	if 36 < uint32(eP) {
		goto zY
	}
	if uint32(eP) < 35 {
		fp = fm
		fq = bW
		fr = aC
		goto J
	}
	if eP == 36 {
		uq = fm
		goto hY
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bW
	if uint32(bx) <= uint32(gF+3) {
		h = aG
		i = eO
		goto b
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if 13 < uint32(ka) {
		goto zZ
	}
	if 9 < uint32(ka) {
		goto z0
	}
	if ka == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	bV = bW
	bZ = aC
	goto q
zR:
	if eP == 13 {
		fn = aC
		fo = fm
		goto K
	}
	if eP != 32 {
		fp = fm
		fq = bW
		fr = aC
		goto J
	}
	fn = aC
	fo = fm
	goto K
z1:
	*(*int32)(unsafe.Add(a, _consts[1])) = le
	if uint32(bx) <= uint32(gF+4) {
		h = aG
		i = eO
		goto b
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	aoc = int32(*(*uint8)(unsafe.Add(a, uint32(ze)+uint32(_consts[47]))))
	if aoc&64 != 0 {
		ur = le
		goto co
	}
	if ze == 47 {
		fn = aC
		fo = le
		goto K
	}
	if ze == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	fp = le
	fq = bW
	fr = aC
	goto J
ah:
	y8 = 0
	aC = kf
	gF = kg
	goto hX
z2:
	f9 = bW
bx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	en = f9 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = en
	dw = f9 + 2
	if uint32(bx) <= uint32(dw) {
		h = aG
		i = eO
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if 32 < uint32(ee) {
		goto z3
	}
	if 10 < uint32(ee) {
		goto z4
	}
	if ee == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	if uint32(ee) < 9 {
		bV = en
		bZ = aC
		goto q
	}
	if ee != 10 {
		f9 = en
		goto bx
	}
	fn = aC
	fo = en
	goto K
z5:
	if un != 47 {
		fp = bW
		fq = bW
		fr = aC
		goto J
	}
	bV = bW
	bZ = aC
	goto q
z6:
	*(*int32)(unsafe.Add(a, _consts[1])) = bW
	kb = gF + 3
	if uint32(bx) <= uint32(kb) {
		h = aG
		i = eO
		goto b
	}
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	an8 = int32(*(*uint8)(unsafe.Add(a, uint32(y9)+uint32(_consts[47]))))
	if an8&64 != 0 {
		zg = kb
		zh = bW
		zi = aC
		goto cp
	}
	if y9 == 46 {
		goto zU
	}
	if y9 == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	fp = bW
	fq = bW
	fr = aC
	goto J
zZ:
	if 42 < uint32(ka) {
		goto z7
	}
	if ka != 42 {
		bV = bW
		bZ = aC
		goto q
	}
	kf = aC
	kg = bW
	goto ah
z0:
	switch ka + -10 {
	case 0, 3:
		goto z2
	default:
		bV = bW
		bZ = aC
		goto q
	}
zY:
	if uint32(eP) < 46 {
		fp = fm
		fq = bW
		fr = aC
		goto J
	}
	if eP == 46 {
		goto z6
	}
	if 48 <= uint32(eP) {
		fp = fm
		fq = bW
		fr = aC
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bW
	le = gF + 3
	if uint32(bx) <= uint32(le) {
		h = aG
		i = eO
		goto b
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if 42 < uint32(un) {
		goto z5
	}
	if un == 42 {
		goto z1
	}
	if un == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	fp = bW
	fq = bW
	fr = aC
	goto J
z7:
	if ka == 91 {
		fp = bW
		fq = bW
		fr = aC
		goto J
	}
	bV = bW
	bZ = aC
	goto q
z3:
	if 41 < uint32(ee) {
		goto z8
	}
	if uint32(ee) < 35 {
		bV = en
		bZ = aC
		goto q
	}
	if ee == 35 {
		goto z9
	}
	if 37 <= uint32(ee) {
		bV = en
		bZ = aC
		goto q
	}
	zc = en
Aa:
	lf = zc + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = lf
	*(*int32)(unsafe.Add(a, _consts[1])) = lf
	if uint32(bx) <= uint32(zc+2) {
		h = aG
		i = eO
		goto b
	}
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	aob = int32(*(*int8)(unsafe.Add(a, uint32(zd)+uint32(_consts[47]))))
	if 0 <= aob {
		goto Ab
	}
	uo = 26
	up = lf
cq:
	bV = up
	bZ = uo
	goto q
z4:
	if ee == 32 {
		f9 = en
		goto bx
	}
	if ee != 13 {
		bV = en
		bZ = aC
		goto q
	}
	fn = aC
	fo = en
	goto K
Ac:
	if 42 < uint32(kc) {
		goto Ad
	}
	if kc != 42 {
		bV = gG
		bZ = aC
		goto q
	}
	kf = aC
	kg = gG
	goto ah
Ae:
	switch kc + -10 {
	case 0, 3:
		fn = aC
		fo = gG
		goto K
	default:
		bV = gG
		bZ = aC
		goto q
	}
Af:
	*(*int32)(unsafe.Add(a, _consts[1])) = dw
	gH = f9 + 3
	if uint32(bx) <= uint32(gH) {
		h = aG
		i = eO
		goto b
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if 13 < uint32(kd) {
		goto Ag
	}
	if 9 < uint32(kd) {
		goto Ah
	}
	if kd == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	bV = dw
	bZ = aC
	goto q
z9:
	*(*int32)(unsafe.Add(a, _consts[1])) = dw
	if uint32(bx) <= uint32(f9+3) {
		h = aG
		i = eO
		goto b
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	aoa = int32(*(*int8)(unsafe.Add(a, uint32(zb)+uint32(_consts[47]))))
	if aoa < 0 {
		uo = aC
		up = dw
		goto cq
	}
	if zb == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	if 14 <= uint32(zb) {
		kf = aC
		kg = dw
		goto ah
	}
	f9 = dw
	goto bx
z8:
	if 45 < uint32(ee) {
		goto Ai
	}
	if ee != 42 {
		bV = en
		bZ = aC
		goto q
	}
	kf = aC
	kg = en
	goto ah
Ai:
	if ee == 46 {
		goto Af
	}
	if 48 <= uint32(ee) {
		bV = en
		bZ = aC
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = dw
	gG = f9 + 3
	if uint32(bx) <= uint32(gG) {
		h = aG
		i = eO
		goto b
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	an9 = int32(*(*int8)(unsafe.Add(a, uint32(za)+uint32(_consts[47]))))
	if an9 < 0 {
		uo = aC
		up = dw
		goto cq
	}
	if za == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	if uint32(za) < 14 {
		fn = aC
		fo = dw
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = gG
	if uint32(bx) <= uint32(f9+4) {
		c0 = aG
		goto v
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	if 13 < uint32(kc) {
		goto Ac
	}
	if 9 < uint32(kc) {
		goto Ae
	}
	if kc == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	bV = gG
	bZ = aC
	goto q
Ag:
	if 42 < uint32(kd) {
		goto Aj
	}
	if kd != 42 {
		bV = dw
		bZ = aC
		goto q
	}
	kf = aC
	kg = dw
	goto ah
Ah:
	switch kd + -10 {
	case 0, 3:
		fn = aC
		fo = dw
		goto K
	default:
		bV = dw
		bZ = aC
		goto q
	}
Aj:
	if kd != 46 {
		uo = aC
		up = dw
		goto cq
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = gH
	if uint32(bx) <= uint32(f9+4) {
		h = aG
		i = eO
		goto b
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if 13 < uint32(ke) {
		goto Ak
	}
	if 9 < uint32(ke) {
		goto Al
	}
	if ke == 0 {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = aC
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	bV = gH
	bZ = aC
	goto q
Ak:
	if 42 < uint32(ke) {
		goto Am
	}
	if ke != 42 {
		bV = gH
		bZ = aC
		goto q
	}
	kf = aC
	kg = gH
	goto ah
Al:
	switch ke + -10 {
	case 0, 3:
		fn = aC
		fo = gH
		goto K
	default:
		bV = gH
		bZ = aC
		goto q
	}
Am:
	if ke != 46 {
		bV = gH
		bZ = aC
		goto q
	}
	zc = gH
	goto Aa
Ab:
	if zd == 0 {
		lj = aG
		lk = a5
		goto ap
	}
	Vq = 26
	if 14 <= uint32(zd) {
		kf = Vq
		kg = lf
		goto ah
	}
	fn = Vq
	fo = lf
	goto K
Ad:
	if kc != 47 {
		bV = gG
		bZ = aC
		goto q
	}
	f9 = gG
	goto bx
zz:
	lh = Vy + 1
An:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = lh
	if uint32(bx) <= uint32(lh+1) {
		c0 = aG
		goto v
	}
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	aoh = int32(*(*uint8)(unsafe.Add(a, uint32(VA)+uint32(_consts[47]))))
	if aoh&4 != 0 {
		lh = lh + 1
		goto An
	}
	aeK = 0
	if VA == aeK {
		V = bd
		r = be
		p = aG
		q = a5
		W = bf
		v = uu
		X = bg
		Y = bh
		Z = bi
		aa = bj
		ab = bk
		ac = bl
		ad = bm
		ae = bn
		af = bo
		ag = bp
		ah = bq
		goto e
	}
	zl = 1
	Vz = lh + aeK
	goto hS
jO:
	if 18 < uint32(dx) {
		goto Ao
	}
	if 15 < uint32(dx) {
		goto Ap
	}
	switch dx + -13 {
	case 0:
		ph = gI
		pi = c6
		pj = cq
		pk = cr
		pl = cs
		goto aN
	default:
		i1 = gI
		uW = c6
		hC = cq
		uX = cr
		As = cs
		goto cD
	case 2:
		gd = gI
		o5 = c6
		hz = cq
		o6 = cr
		Wh = cs
		goto d1
	}
jP:
	if 9 < uint32(dx) {
		goto Aq
	}
	switch dx + -7 {
	case 0:
		goto Ar
	default:
		act = c6
		acu = cq
		acv = cr
		acw = cs
		goto cS
	case 2:
		Ww = c6
		Wx = cq
		Wy = cr
		Wz = cs
		goto d0
	}
jQ:
	switch dx + -4 {
	case 0:
		acD = gI
		acE = c6
		acF = cq
		acG = cr
		acH = cs
		goto cQ
	default:
		goto jD
	case 2:
		oO = gI
		ln = c6
		iS = cq
		lo = cr
		oP = VC
		oQ = VD
		oR = VE
		oS = VF
		lp = cs
		oT = VG
		oU = VH
		oV = VI
		oW = VJ
		oX = VK
		oY = VL
		oZ = VM
		o0 = VN
		goto a5
	}
jR:
	aok = *(*int32)(unsafe.Add(a, _consts[2]))
	qg = cq
	qh = cr
	qi = aok
	qj = cs
	goto aD
Aq:
	switch dx + -10 {
	case 0:
		WB = c6
		WC = cq
		WD = cr
		WE = cs
		goto dZ
	default:
		WG = c6
		WH = cq
		WI = cr
		WJ = cs
		goto dY
	case 2:
		WQ = c6
		WR = cq
		WS = cr
		WT = cs
		goto dW
	}
Ar:
	aol = *(*int32)(unsafe.Add(a, _consts[2]))
	zE = cq
	zF = cr
	zG = aol
	zH = cs
	goto bB
Ao:
	if 21 < uint32(dx) {
		goto As
	}
	switch dx + -19 {
	case 0:
		Xo = c6
		Xp = cq
		Xq = cr
		Xr = cs
		goto dQ
	default:
		lw = c6
		lx = cq
		ly = cr
		lz = cs
		goto ao
	case 2:
		Xu = c6
		Xv = cq
		Xw = cr
		Xx = cs
		goto dP
	}
Ap:
	switch dx + -16 {
	case 0:
		iZ = gI
		uO = c6
		hB = cq
		uP = cr
		Ai = cs
		goto cG
	default:
		Xj = c6
		Xk = cq
		Xl = cr
		Xm = cs
		goto dR
	case 2:
		pn = gI
		po = c6
		pp = cq
		pq = cr
		pr = cs
		goto aM
	}
As:
	switch dx + -22 {
	case 0:
		Xz = c6
		XA = cq
		XB = cr
		XC = cs
		goto dO
	default:
		XE = c6
		XF = cq
		XG = cr
		XH = cs
		goto dN
	case 2:
		W0 = c6
		W1 = cq
		W2 = cr
		W3 = cs
		goto dU
	}
jL:
	if 42 < uint32(v) {
		goto At
	}
	if 39 < uint32(v) {
		goto Au
	}
	switch v + -37 {
	case 0:
		Za = r
		Zb = p
		Zc = q
		Zd = cp
		goto du
	default:
		Zf = r
		Zg = p
		Zh = q
		Zi = cp
		goto dt
	case 2:
		Zk = r
		Zl = p
		Zm = q
		Zn = cp
		goto ds
	}
jM:
	if 33 < uint32(v) {
		goto Av
	}
	switch v + -31 {
	case 0:
		X9 = r
		Ya = p
		Yb = q
		Yc = cp
		goto dH
	default:
		Ye = r
		Yf = p
		Yg = q
		Yh = cp
		goto dG
	case 2:
		Yo = r
		Yp = p
		Yq = q
		Yr = cp
		goto dE
	}
jN:
	switch v + -28 {
	case 0:
		XY = r
		XZ = p
		X0 = q
		X1 = cp
		goto dJ
	default:
		lA = r
		lB = p
		lC = q
		lD = cp
		goto an
	case 2:
		X4 = r
		X5 = p
		X6 = q
		X7 = cp
		goto dI
	}
Av:
	switch v + -34 {
	case 0:
		YV = r
		YW = p
		YX = q
		YY = cp
		goto dx
	default:
		Y0 = r
		Y1 = p
		Y2 = q
		Y3 = cp
		goto dw
	case 2:
		Y5 = r
		Y6 = p
		Y7 = q
		Y8 = cp
		goto dv
	}
At:
	if 45 < uint32(v) {
		goto Aw
	}
	switch v + -43 {
	case 0:
		ZV = r
		ZW = p
		ZX = q
		ZY = cp
		goto dl
	default:
		Z0 = r
		Z1 = p
		Z2 = q
		Z3 = cp
		goto dk
	case 2:
		Z5 = r
		Z6 = p
		Z7 = q
		Z8 = cp
		goto dj
	}
Au:
	switch v + -40 {
	case 0:
		Zp = r
		Zq = p
		Zr = q
		Zs = cp
		goto dr
	default:
		Zz = r
		ZA = p
		ZB = q
		ZC = cp
		goto dp
	case 2:
		lE = r
		lF = p
		lG = q
		lH = cp
		goto am
	}
Aw:
	switch v + -46 {
	case 0:
		aaa = r
		aab = p
		aac = q
		aad = cp
		goto di
	default:
		aaf = r
		aag = p
		aah = q
		aai = cp
		goto dh
	case 2:
		aak = r
		aal = p
		aam = q
		aan = cp
		goto dg
	}
jE:
	if 84 < uint32(bB) {
		goto Ax
	}
	if 78 < uint32(bB) {
		goto Ay
	}
	if 75 < uint32(bB) {
		goto Az
	}
	switch bB + -73 {
	case 0:
		WV = a8
		WW = a9
		WX = ba
		WY = bc
		goto dV
	default:
		XO = a8
		XP = a9
		XQ = ba
		XR = bc
		goto dL
	case 2:
		YH = a8
		YI = a9
		YJ = ba
		YK = bc
		goto dA
	}
jF:
	if 66 < uint32(bB) {
		goto AA
	}
	if 63 < uint32(bB) {
		goto AB
	}
	switch bB + -61 {
	case 0:
		aa5 = a8
		aa6 = a9
		aa7 = ba
		aa8 = bc
		goto c7
	default:
		aba = a8
		abb = a9
		abc = ba
		abd = bc
		goto c6
	case 2:
		abf = a8
		abg = a9
		abh = ba
		abi = bc
		goto c5
	}
jG:
	if 57 < uint32(bB) {
		goto AC
	}
	switch bB + -55 {
	case 0:
		goto AD
	default:
		aaG = a8
		aaH = a9
		aaI = ba
		aaJ = bc
		goto dc
	case 2:
		aaL = a8
		aaM = a9
		aaN = ba
		aaO = bc
		goto db
	}
jH:
	switch bB + -52 {
	case 0:
		lI = a8
		lJ = a9
		lK = ba
		lL = bc
		goto al
	default:
		dH = a8
		dI = a9
		dJ = ba
		goto z
	case 2:
		aax = a8
		aay = a9
		aaz = ba
		aaA = bc
		goto de
	}
jI:
	aon = *(*int32)(unsafe.Add(a, _consts[2]))
	W5 = a8
	W6 = a9
	W7 = ba
	zI = aon
	W8 = bc
	goto dT
jJ:
	aom = *(*int32)(unsafe.Add(a, _consts[2]))
	aaq = a8
	aar = a9
	aas = ba
	zS = aom
	aat = bc
	goto df
AC:
	switch bB + -58 {
	case 0:
		aaQ = a8
		aaR = a9
		aaS = ba
		aaT = bc
		goto da
	default:
		aaV = a8
		aaW = a9
		aaX = ba
		aaY = bc
		goto c9
	case 2:
		aa0 = a8
		aa1 = a9
		aa2 = ba
		aa3 = bc
		goto c8
	}
AD:
	aoo = *(*int32)(unsafe.Add(a, _consts[2]))
	aaC = a8
	aaD = a9
	aaE = ba
	zT = aoo
	aaF = bc
	goto dd
AA:
	if 69 < uint32(bB) {
		goto AE
	}
	switch bB + -67 {
	case 0:
		abz = a8
		abA = a9
		abB = ba
		abC = bc
		goto c1
	default:
		abE = a8
		abF = a9
		abG = ba
		abH = bc
		goto c0
	case 2:
		abJ = a8
		abK = a9
		abL = ba
		abM = bc
		goto cZ
	}
AB:
	switch bB + -64 {
	case 0:
		pA = a8
		pB = a9
		pC = ba
		pD = bc
		goto aJ
	default:
	case 2:
		pE = a8
		pF = a9
		pG = ba
		pH = bc
		goto aI
	}
	aop = *(*int32)(unsafe.Add(a, _consts[2]))
	abq = a8
	abr = a9
	abs = ba
	zU = aop
	abt = bc
	goto c3
AE:
	switch bB + -70 {
	case 0:
		abO = a8
		abP = a9
		abQ = ba
		abR = bc
		goto cY
	default:
		ZJ = a8
		ZK = a9
		ZL = ba
		ZM = bc
		goto dn
	case 2:
		acP = a8
		acQ = a9
		acR = ba
		acS = bc
		goto cP
	}
Ax:
	if 90 < uint32(bB) {
		goto AF
	}
	if 87 < uint32(bB) {
		goto AG
	}
	switch bB + -85 {
	case 0:
		acy = a8
		acz = a9
		acA = ba
		acB = bc
		goto cR
	default:
		Yj = a8
		Yk = a9
		Yl = ba
		Ym = bc
		goto dF
	case 2:
		YM = a8
		YN = a9
		YO = ba
		YP = bc
		goto dz
	}
Ay:
	if 81 < uint32(bB) {
		goto AH
	}
	switch bB + -79 {
	case 0:
		goto jb
	default:
		goto ja
	case 2:
		Yt = a8
		Yu = a9
		Yv = ba
		Yw = bc
		goto dD
	}
Az:
	switch bB + -76 {
	case 0:
		ZE = a8
		ZF = a9
		ZG = ba
		ZH = bc
		goto do
	default:
		ZQ = a8
		ZR = a9
		ZS = ba
		ZT = bc
		goto dm
	case 2:
		WL = a8
		WM = a9
		WN = ba
		WO = bc
		goto dX
	}
AH:
	switch bB + -82 {
	case 0:
		ab6 = a8
		ab7 = a9
		ab8 = ba
		ab9 = bc
		goto cU
	default:
		Zu = a8
		Zv = a9
		Zw = ba
		Zx = bc
		goto dq
	case 2:
		abT = a8
		abU = a9
		abV = ba
		abW = bc
		goto cX
	}
AF:
	if 93 < uint32(bB) {
		goto AI
	}
	switch bB + -91 {
	case 0:
		fK = a8
		fL = a9
		fM = ba
		eU = bc
		goto G
	default:
	case 2:
		goto AJ
	}
	aos = *(*int32)(unsafe.Add(a, _consts[2]))
	Yy = a8
	Yz = a9
	YA = ba
	zQ = aos
	YB = bc
	goto dC
AG:
	switch bB + -88 {
	case 0:
	default:
		abk = a8
		abl = a9
		abm = ba
		abn = bc
		goto c4
	case 2:
		goto AK
	}
	aor = *(*int32)(unsafe.Add(a, _consts[2]))
	pI = zo
	pJ = a8
	pK = a9
	pL = ba
	pM = aor
	pN = bc
	goto aH
AK:
	aoq = *(*int32)(unsafe.Add(a, _consts[2]))
	abu = a8
	abv = a9
	abw = ba
	zV = aoq
	abx = bc
	goto c2
AI:
	if 95 < uint32(bB) {
		YC = a8
		YD = a9
		YE = ba
		YF = bc
		goto dB
	}
	if bB == 94 {
		ps = zo
		pt = a8
		pu = a9
		pv = ba
		goto aL
	}
	VO = a8
	VP = a9
	VQ = ba
	VR = bc
	goto d9
AJ:
	aot = *(*int32)(unsafe.Add(a, _consts[2]))
	YR = a8
	YS = a9
	YT = ba
	zR = aot
	YU = bc
	goto dy
hZ:
	c1 = fI
	cS = iO
	cT = fJ
	cU = iP
	cV = 261
	goto u
jy:
	m.StepsLeft = c - 1
	arg = Fn143(m, dy, fJ+56)
	a = m.M
	c = m.StepsLeft
	aoI = m.ExcPending
	if aoI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(fI))) = arg
	goto hZ
cr:
	V8 = 0
	goto jx
Z:
	if iR == 0 {
		goto cr
	}
	aoA = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	if aoA == 95 {
		zr = gb
		uw = gc
		goto h0
	}
	if uint32(gc) < 4 {
		zr = gb
		uw = gc
		goto h0
	}
	uv = gb
	zp = gc
AL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aoB = *(*int32)(unsafe.Add(a, uint32(uv)))
	V3 = aoB ^ 1600085855
	V4 = -2139062144
	if (16843008-V3|V3)&V4 != V4 {
		ll = uv
		lm = zp
		goto aP
	}
	V5 = uv + 4
	zq = zp + -4
	if 3 < uint32(zq) {
		uv = V5
		zp = zq
		goto AL
	}
	zr = V5
	uw = zq
h0:
	if uw == 0 {
		goto cr
	}
	ll = zr
	lm = uw
	goto aP
d8:
	iR = base.B2i32(ga != VU)
	gb = dy
	gc = ga
	goto Z
ju:
	oH = ga + -1
	VV = 0
	VW = base.B2i32(oH != VV)
	oI = dy + 1
	if oI&3 == VV {
		iR = VW
		gb = oI
		gc = oH
		goto Z
	}
	if oH == 0 {
		iR = VW
		gb = oI
		gc = oH
		goto Z
	}
	aox = int32(*(*uint8)(unsafe.Add(a, uint32(oI))))
	if aox == 95 {
		ll = oI
		lm = oH
		goto aP
	}
	oJ = ga + -2
	VX = 0
	VY = base.B2i32(oJ != VX)
	oK = dy + 2
	if oK&3 == VX {
		iR = VY
		gb = oK
		gc = oJ
		goto Z
	}
	if oJ == 0 {
		iR = VY
		gb = oK
		gc = oJ
		goto Z
	}
	aoy = int32(*(*uint8)(unsafe.Add(a, uint32(oK))))
	if aoy == 95 {
		ll = oK
		lm = oJ
		goto aP
	}
	oL = ga + -3
	VZ = 0
	V0 = base.B2i32(oL != VZ)
	V1 = 3
	oM = dy + V1
	if oM&V1 == VZ {
		iR = V0
		gb = oM
		gc = oL
		goto Z
	}
	if oL == 0 {
		iR = V0
		gb = oM
		gc = oL
		goto Z
	}
	aoz = int32(*(*uint8)(unsafe.Add(a, uint32(oM))))
	if aoz == 95 {
		ll = oM
		lm = oL
		goto aP
	}
	V2 = ga + -4
	iR = base.B2i32(V2 != 0)
	gb = dy + 4
	gc = V2
	goto Z
jw:
	V7 = V6 + -1
	if V7 != 0 {
		ux = ux + 1
		V6 = V7
		goto jv
	}
	goto cr
AM:
	m.StepsLeft = c - 1
	arf = Fn143(m, uy, fJ+56)
	a = m.M
	c = m.StepsLeft
	aoG = m.ExcPending
	if aoG != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(fI))) = arf
	m.StepsLeft = c - 1
	Fn5416(m, uy)
	a = m.M
	c = m.StepsLeft
	aoH = m.ExcPending
	if aoH != 0 {
		goto c
	}
	goto hZ
jB:
	aoF = 0
	*(*uint8)(unsafe.Add(a, uint32(oN))) = uint8(aoF)
	goto AM
jA:
	aoE = *(*int32)(unsafe.Add(a, uint32(V9)))
	*(*int32)(unsafe.Add(a, uint32(V9))) = aoE + -1
	Wa = oN
	goto jC
jp:
	aoQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(iS)+16)) = aoQ
	aoR = 0
	aoS = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	aoT = Fn3405(m, aoS, aoR, 8513534, iS+16)
	a = m.M
	c = m.StepsLeft
	aoU = m.ExcPending
	if aoU != 0 {
		goto c
	}
	if ln != 0 {
		eX = iS
		eY = lo
		goto E
	}
	aoV = *(*int32)(unsafe.Add(a, _consts[1]))
	zy = aoV
	goto jq
js:
	if uint32(zu) < 3 {
		u3 = oO
		ql = ln
		qm = iS
		qn = lo
		u4 = oP
		u5 = oQ
		u6 = oR
		u7 = oS
		u8 = zx
		u9 = oT
		va = oU
		vb = oV
		vc = oW
		vd = oX
		ve = oY
		vf = oZ
		vg = o0
		goto a3
	}
	m.StepsLeft = c - 1
	o4 = Fn5415(m, lq&-8+24)
	a = m.M
	c = m.StepsLeft
	aoZ = m.ExcPending
	if aoZ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o4)+12)) = lq
	Wf = 0
	*(*int32)(unsafe.Add(a, uint32(o4)+8)) = Wf
	*(*int64)(unsafe.Add(a, uint32(o4))) = 94489280513
	Wg = o4 + 16
	if lq == Wf {
		goto AN
	}
	base.MemoryCopy(m, Wg, zz, lq)
AN:
	*(*int32)(unsafe.Add(a, _consts[11])) = o4
	ao0 = 0
	*(*uint8)(unsafe.Add(a, uint32(Wg+lq))) = uint8(ao0)
	ace = oO
	zZ = ln
	z0 = iS
	z1 = lo
	acf = oP
	acg = oQ
	ach = oR
	aci = oS
	acj = zx
	ack = oT
	acl = oU
	acm = oV
	acn = oW
	aco = oX
	acp = oY
	acq = oZ
	acr = o0
	goto cT
d6:
	We = uz + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = We
	zA = We
	goto d7
jt:
	aoY = int32(*(*uint8)(unsafe.Add(a, uint32(o3+1))))
	if aoY == 10 {
		zA = uz
		goto d7
	}
	goto d6
cs:
	uD = 0
	goto jl
aa:
	if iU == 0 {
		goto cs
	}
	ao5 = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if ao5 == 95 {
		zD = ge
		uB = gf
		goto h1
	}
	if uint32(gf) < 4 {
		zD = ge
		uB = gf
		goto h1
	}
	uA = ge
	zB = gf
AO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao6 = *(*int32)(unsafe.Add(a, uint32(uA)))
	Wq = ao6 ^ 1600085855
	Wr = -2139062144
	if (16843008-Wq|Wq)&Wr != Wr {
		lt = uA
		lu = zB
		goto aO
	}
	Ws = uA + 4
	zC = zB + -4
	if 3 < uint32(zC) {
		uA = Ws
		zB = zC
		goto AO
	}
	zD = Ws
	uB = zC
h1:
	if uB == 0 {
		goto cs
	}
	lt = zD
	lu = uB
	goto aO
d2:
	iU = base.B2i32(o8 != Wi)
	ge = o7
	gf = o8
	goto aa
ji:
	o9 = ls + -3
	Wj = 0
	Wk = base.B2i32(o9 != Wj)
	aeL = 3
	pa = lr + aeL
	if pa&aeL == Wj {
		iU = Wk
		ge = pa
		gf = o9
		goto aa
	}
	if o9 == 0 {
		iU = Wk
		ge = pa
		gf = o9
		goto aa
	}
	ao2 = int32(*(*uint8)(unsafe.Add(a, uint32(pa))))
	if ao2 == 95 {
		lt = pa
		lu = o9
		goto aO
	}
	pb = ls + -4
	Wl = 0
	Wm = base.B2i32(pb != Wl)
	pc = lr + 4
	if pc&3 == Wl {
		iU = Wm
		ge = pc
		gf = pb
		goto aa
	}
	if pb == 0 {
		iU = Wm
		ge = pc
		gf = pb
		goto aa
	}
	ao3 = int32(*(*uint8)(unsafe.Add(a, uint32(pc))))
	if ao3 == 95 {
		lt = pc
		lu = pb
		goto aO
	}
	pd = ls + -5
	Wn = 0
	Wo = base.B2i32(pd != Wn)
	pe = lr + 5
	if pe&3 == Wn {
		iU = Wo
		ge = pe
		gf = pd
		goto aa
	}
	if pd == 0 {
		iU = Wo
		ge = pe
		gf = pd
		goto aa
	}
	ao4 = int32(*(*uint8)(unsafe.Add(a, uint32(pe))))
	if ao4 == 95 {
		lt = pe
		lu = pd
		goto aO
	}
	Wp = ls + -6
	iU = base.B2i32(Wp != 0)
	ge = lr + 6
	gf = Wp
	goto aa
jk:
	Wu = Wt + -1
	if Wu != 0 {
		uC = uC + 1
		Wt = Wu
		goto jj
	}
	goto cs
dS:
	apc = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = apc
	m.StepsLeft = c - 1
	apd = Fn7204(m, lv, hz+40, 8)
	a = m.M
	c = m.StepsLeft
	ape = m.ExcPending
	if ape != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = apd
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = 4
	apf = *(*int32)(unsafe.Add(a, _consts[26]))
	if apf != 0 {
		goto AP
	}
	Xb = 260
	if uD != 0 {
		Xi = Xb
		goto h2
	}
	c1 = gd
	cS = o5
	cT = hz
	cU = o6
	cV = Xb
	goto u
AQ:
	lv = zJ
	goto dS
jf:
	apb = 0
	*(*uint8)(unsafe.Add(a, uint32(pm))) = uint8(apb)
	goto AQ
je:
	apa = *(*int32)(unsafe.Add(a, uint32(W9)))
	*(*int32)(unsafe.Add(a, uint32(W9))) = apa + -1
	Xa = pm
	goto jg
h2:
	m.StepsLeft = c - 1
	Fn5416(m, lv)
	a = m.M
	c = m.StepsLeft
	aph = m.ExcPending
	if aph != 0 {
		goto c
	}
	c1 = gd
	cS = o5
	cT = hz
	cU = o6
	cV = Xi
	goto u
AP:
	Xc = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = Xc
	Xd = hz + 40
	Xe = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	if Xe == Xc {
		goto AR
	}
	zN = lv
	zP = Xe
	A3 = float64(0)
	zM = zN
	zO = zP
	A2 = A3
AS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32((zO+-56)&255) < 248 {
		Xg = zM
		aeM = A2
		goto h3
	}
	Xf = zM + 1
	apg = int32(*(*uint8)(unsafe.Add(a, uint32(Xf))))
	zN = Xf
	zP = apg
	A3 = base.F64_add(base.F64_add(base.F64_mul(A2, float64(8)), base.F64_convert_i32_u(zO&255)), float64(-48))
	zM = zN
	zO = zP
	A2 = A3
	goto AS
AT:
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(gd))) = aeM
	Xh = 261
	if uD == 0 {
		c1 = gd
		cS = o5
		cT = hz
		cU = o6
		cV = Xh
		goto u
	}
	Xi = Xh
	goto h2
h3:
	if Xd == 0 {
		goto AU
	}
	*(*int32)(unsafe.Add(a, uint32(Xd))) = Xg
AU:
	goto AT
AR:
	Xg = lv
	aeM = float64(0)
	goto h3
i9:
	apn = int32(*(*uint8)(unsafe.Add(a, uint32(pO))))
	switch apn + -10 {
	case 0:
		goto h4
	default:
		zY = uF
	case 3:
		goto AV
	}
h5:
	pO = pO + 1
	uF = zY
	goto i8
h4:
	acd = uF + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = acd
	zY = acd
	goto h5
AV:
	apo = int32(*(*uint8)(unsafe.Add(a, uint32(pO+1))))
	if apo == 10 {
		zY = uF
		goto h5
	}
	goto h4
i6:
	apz = *(*int32)(unsafe.Add(a, _consts[2]))
	acM = apz + hA
	apA = *(*int32)(unsafe.Add(a, _consts[6]))
	lM = apA - hA
	if lM == 1 {
		apB = int32(*(*uint8)(unsafe.Add(a, uint32(acM))))
		apC = *(*int32)(unsafe.Add(a, uint32(apB<<2)+uint32(_consts[23])))
		*(*int32)(unsafe.Add(a, uint32(ep)+8)) = 6
		*(*int32)(unsafe.Add(a, uint32(ep))) = apC
		c1 = ep
		cS = iV
		cT = ef
		cU = iW
		cV = iX
		goto u
	}
	m.StepsLeft = c - 1
	pR = Fn5415(m, lM&-8+24)
	a = m.M
	c = m.StepsLeft
	apD = m.ExcPending
	if apD != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pR)+12)) = lM
	acN = 0
	*(*int32)(unsafe.Add(a, uint32(pR)+8)) = acN
	*(*int64)(unsafe.Add(a, uint32(pR))) = 94489280513
	acO = pR + 16
	if lM == acN {
		goto AW
	}
	base.MemoryCopy(m, acO, acM, lM)
AW:
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(ep))) = pR
	apE = 0
	*(*uint8)(unsafe.Add(a, uint32(acO+lM))) = uint8(apE)
	c1 = ep
	cS = iV
	cT = ef
	cU = iW
	cV = iX
	goto u
cL:
	adk = *(*int32)(unsafe.Add(a, uint32(eV)+56))
	if z7&255 != 48 {
		goto h6
	}
	lP = 0
AX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if adk == lP {
		goto h6
	}
	apT = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+lP))))
	if apT&254 != 56 {
		goto AY
	}
	apU = 0
	apV = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	apW = Fn3385(m, apV, 8465846, apU)
	a = m.M
	c = m.StepsLeft
	apX = m.ExcPending
	if apX != 0 {
		goto c
	}
	if pS == 0 {
		goto AZ
	}
	if p0 == 0 {
		goto A0
	}
	m.StepsLeft = c - 1
	Fn5416(m, gJ)
	a = m.M
	c = m.StepsLeft
	apY = m.ExcPending
	if apY != 0 {
		goto c
	}
A0:
	*(*int32)(unsafe.Add(a, uint32(gg)+8)) = 0
	eX = eV
	eY = pT
	goto E
ct:
	p0 = 0
	goto i0
ab:
	if iY == 0 {
		goto ct
	}
	apN = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if apN == 95 {
		Aa = gi
		uM = gj
		goto h7
	}
	if uint32(gj) < 4 {
		Aa = gi
		uM = gj
		goto h7
	}
	uL = gi
	z8 = gj
A1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apO = *(*int32)(unsafe.Add(a, uint32(uL)))
	add = apO ^ 1600085855
	ade = -2139062144
	if (16843008-add|add)&ade != ade {
		lN = uL
		lO = z8
		goto aG
	}
	adf = uL + 4
	z9 = z8 + -4
	if 3 < uint32(z9) {
		uL = adf
		z8 = z9
		goto A1
	}
	Aa = adf
	uM = z9
h7:
	if uM == 0 {
		goto ct
	}
	lN = Aa
	lO = uM
	goto aG
cK:
	iY = base.B2i32(gh != ac4)
	gi = eW
	gj = gh
	goto ab
iX:
	pU = gh + -1
	ac5 = 0
	ac6 = base.B2i32(pU != ac5)
	pV = eW + 1
	if pV&3 == ac5 {
		iY = ac6
		gi = pV
		gj = pU
		goto ab
	}
	if pU == 0 {
		iY = ac6
		gi = pV
		gj = pU
		goto ab
	}
	apK = int32(*(*uint8)(unsafe.Add(a, uint32(pV))))
	if apK == 95 {
		lN = pV
		lO = pU
		goto aG
	}
	pW = gh + -2
	ac7 = 0
	ac8 = base.B2i32(pW != ac7)
	pX = eW + 2
	if pX&3 == ac7 {
		iY = ac8
		gi = pX
		gj = pW
		goto ab
	}
	if pW == 0 {
		iY = ac8
		gi = pX
		gj = pW
		goto ab
	}
	apL = int32(*(*uint8)(unsafe.Add(a, uint32(pX))))
	if apL == 95 {
		lN = pX
		lO = pW
		goto aG
	}
	pY = gh + -3
	ac9 = 0
	ada = base.B2i32(pY != ac9)
	adb = 3
	pZ = eW + adb
	if pZ&adb == ac9 {
		iY = ada
		gi = pZ
		gj = pY
		goto ab
	}
	if pY == 0 {
		iY = ada
		gi = pZ
		gj = pY
		goto ab
	}
	apM = int32(*(*uint8)(unsafe.Add(a, uint32(pZ))))
	if apM == 95 {
		lN = pZ
		lO = pY
		goto aG
	}
	adc = gh + -4
	iY = base.B2i32(adc != 0)
	gi = eW + 4
	gj = adc
	goto ab
iZ:
	adh = adg + -1
	if adh != 0 {
		uN = uN + 1
		adg = adh
		goto iY
	}
	goto ct
A2:
	gJ = Ab
	goto cL
i3:
	apS = 0
	*(*uint8)(unsafe.Add(a, uint32(p1))) = uint8(apS)
	goto A2
i2:
	apR = *(*int32)(unsafe.Add(a, uint32(adi)))
	*(*int32)(unsafe.Add(a, uint32(adi))) = apR + -1
	adj = p1
	goto i4
h8:
	apZ = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = apZ
	if 9 < uint32(adl) {
		goto A3
	}
	if z7&255 == 48 {
		goto A4
	}
	adm = 10
A5:
	m.StepsLeft = c - 1
	ap0 = Fn7204(m, gJ, eV+40, adm)
	a = m.M
	c = m.StepsLeft
	ap1 = m.ExcPending
	if ap1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(gg)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(gg))) = ap0
A6:
	ads = 260
	if p0 == 0 {
		c1 = gg
		cS = pS
		cT = eV
		cU = pT
		cV = ads
		goto u
	}
	adt = ads
A7:
	m.StepsLeft = c - 1
	Fn5416(m, gJ)
	a = m.M
	c = m.StepsLeft
	ap8 = m.ExcPending
	if ap8 != 0 {
		goto c
	}
	c1 = gg
	cS = pS
	cT = eV
	cU = pT
	cV = adt
	goto u
h6:
	adl = adk
	goto h8
AZ:
	*(*int32)(unsafe.Add(a, uint32(eV)+56)) = lP
	adl = lP
	goto h8
AY:
	lP = lP + 1
	goto AX
A3:
	m.StepsLeft = c - 1
	ap2 = Fn7204(m, gJ, eV+40, 0)
	a = m.M
	c = m.StepsLeft
	ap3 = m.ExcPending
	if ap3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = ap2
	*(*int32)(unsafe.Add(a, uint32(gg)+8)) = 4
	ap4 = *(*int32)(unsafe.Add(a, _consts[26]))
	if ap4 != 68 {
		goto A6
	}
	ap5 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ap5
	if z7&255 != 48 {
		goto A8
	}
	adn = eV + 40
	ado = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if ado == 0 {
		goto A9
	}
	Af = gJ
	Ah = ado
	A5 = float64(0)
	Ae = Af
	Ag = Ah
	A4 = A5
Ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32((Ag+-56)&255) < 248 {
		adq = Ae
		aeN = A4
		goto h9
	}
	adp = Ae + 1
	ap6 = int32(*(*uint8)(unsafe.Add(a, uint32(adp))))
	Af = adp
	Ah = ap6
	A5 = base.F64_add(base.F64_add(base.F64_mul(A4, float64(8)), base.F64_convert_i32_u(Ag&255)), float64(-48))
	Ae = Af
	Ag = Ah
	A4 = A5
	goto Ba
A4:
	adm = 8
	goto A5
ia:
	*(*int32)(unsafe.Add(a, uint32(gg)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(gg))) = aeO
	adr = 261
	if p0 == 0 {
		c1 = gg
		cS = pS
		cT = eV
		cU = pT
		cV = adr
		goto u
	}
	adt = adr
	goto A7
A8:
	m.StepsLeft = c - 1
	arh = Fn143(m, gJ, eV+40)
	a = m.M
	c = m.StepsLeft
	ap7 = m.ExcPending
	if ap7 != 0 {
		goto c
	}
	aeO = arh
	goto ia
Bb:
	aeO = aeN
	goto ia
h9:
	if adn == 0 {
		goto Bc
	}
	*(*int32)(unsafe.Add(a, uint32(adn))) = adq
Bc:
	goto Bb
A9:
	adq = gJ
	aeN = float64(0)
	goto h9
iN:
	adw = int32(*(*uint8)(unsafe.Add(a, uint32(uQ))))
	if adw == 95 {
		goto Bd
	}
	if adw != 48 {
		gk = uQ
		goto iO
	}
Bd:
	eq = eq + -1
	uQ = uQ + 1
	goto iM
cI:
	if uint32(uV) < 8 {
		goto Be
	}
	if uV != 8 {
		goto ib
	}
	aqk = int32(*(*int8)(unsafe.Add(a, uint32(gK))))
	if 56 <= aqk {
		goto ib
	}
Bf:
	aqn = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = aqn
	m.StepsLeft = c - 1
	aqo = Fn7204(m, gK, hB+40, 16)
	a = m.M
	c = m.StepsLeft
	aqp = m.ExcPending
	if aqp != 0 {
		goto c
	}
	adS = aqo
Bg:
	*(*int32)(unsafe.Add(a, uint32(iZ)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(iZ))) = adS
	adT = 260
	if uU == 0 {
		c1 = iZ
		cS = uO
		cT = hB
		cU = uP
		cV = adT
		goto u
	}
	adU = adT
Bh:
	m.StepsLeft = c - 1
	Fn5416(m, gK)
	a = m.M
	c = m.StepsLeft
	aqq = m.ExcPending
	if aqq != 0 {
		goto c
	}
	c1 = iZ
	cS = uO
	cT = hB
	cU = uP
	cV = adU
	goto u
cu:
	uU = 0
	goto iS
ac:
	if i0 == 0 {
		goto cu
	}
	aqd = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if aqd == 95 {
		Al = gl
		uS = gm
		goto ic
	}
	if uint32(gm) < 4 {
		Al = gl
		uS = gm
		goto ic
	}
	uR = gl
	Aj = gm
Bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aqe = *(*int32)(unsafe.Add(a, uint32(uR)))
	adG = aqe ^ 1600085855
	adH = -2139062144
	if (16843008-adG|adG)&adH != adH {
		lQ = uR
		lR = Aj
		goto aF
	}
	adI = uR + 4
	Ak = Aj + -4
	if 3 < uint32(Ak) {
		uR = adI
		Aj = Ak
		goto Bi
	}
	Al = adI
	uS = Ak
ic:
	if uS == 0 {
		goto cu
	}
	lQ = Al
	lR = uS
	goto aF
cH:
	i0 = base.B2i32(eq != adx)
	gl = gk
	gm = eq
	goto ac
iP:
	p2 = eq + -1
	ady = 0
	adz = base.B2i32(p2 != ady)
	p3 = gk + 1
	if p3&3 == ady {
		i0 = adz
		gl = p3
		gm = p2
		goto ac
	}
	if p2 == 0 {
		i0 = adz
		gl = p3
		gm = p2
		goto ac
	}
	aqa = int32(*(*uint8)(unsafe.Add(a, uint32(p3))))
	if aqa == 95 {
		lQ = p3
		lR = p2
		goto aF
	}
	p4 = eq + -2
	adA = 0
	adB = base.B2i32(p4 != adA)
	p5 = gk + 2
	if p5&3 == adA {
		i0 = adB
		gl = p5
		gm = p4
		goto ac
	}
	if p4 == 0 {
		i0 = adB
		gl = p5
		gm = p4
		goto ac
	}
	aqb = int32(*(*uint8)(unsafe.Add(a, uint32(p5))))
	if aqb == 95 {
		lQ = p5
		lR = p4
		goto aF
	}
	p6 = eq + -3
	adC = 0
	adD = base.B2i32(p6 != adC)
	adE = 3
	p7 = gk + adE
	if p7&adE == adC {
		i0 = adD
		gl = p7
		gm = p6
		goto ac
	}
	if p6 == 0 {
		i0 = adD
		gl = p7
		gm = p6
		goto ac
	}
	aqc = int32(*(*uint8)(unsafe.Add(a, uint32(p7))))
	if aqc == 95 {
		lQ = p7
		lR = p6
		goto aF
	}
	adF = eq + -4
	i0 = base.B2i32(adF != 0)
	gl = gk + 4
	gm = adF
	goto ac
iR:
	adK = adJ + -1
	if adK != 0 {
		uT = uT + 1
		adJ = adK
		goto iQ
	}
	goto cu
Bj:
	aqj = *(*int32)(unsafe.Add(a, uint32(hB)+56))
	uV = aqj
	gK = Am
	goto cI
iV:
	aqi = 0
	*(*uint8)(unsafe.Add(a, uint32(p8))) = uint8(aqi)
	goto Bj
iU:
	aqh = *(*int32)(unsafe.Add(a, uint32(adL)))
	*(*int32)(unsafe.Add(a, uint32(adL))) = aqh + -1
	adM = p8
	goto iW
ib:
	adN = hB + 40
	aql = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if aql != 48 {
		Ap = gK
		goto id
	}
	aqm = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+1)))
	if aqm|32 != 120 {
		Ap = gK
		goto id
	}
	Ap = gK + 2
id:
	adO = gK
	Aq = Ap
	A6 = float64(0)
Bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(Aq))))
	if lS == 0 {
		goto ie
	}
	adP = lS + -48
	if uint32(adP&255) < 10 {
		Ar = adP
		goto ig
	}
	if 5 < uint32((lS+-65)&255) {
		goto Bl
	}
	Ar = lS + -55
ig:
	adQ = Aq + 1
	adO = adQ
	Aq = adQ
	A6 = base.F64_add(base.F64_mul(A6, float64(16)), base.F64_convert_i32_u(Ar&255))
	goto Bk
Be:
	if uV != 0 {
		goto Bf
	}
	adS = 0
	goto Bg
Bm:
	*(*int32)(unsafe.Add(a, uint32(iZ)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(iZ))) = A6
	adR = 261
	if uU == 0 {
		c1 = iZ
		cS = uO
		cT = hB
		cU = uP
		cV = adR
		goto u
	}
	adU = adR
	goto Bh
ie:
	if adN == 0 {
		goto Bn
	}
	*(*int32)(unsafe.Add(a, uint32(adN))) = adO
Bn:
	goto Bm
Bl:
	if 5 < uint32((lS+-97)&255) {
		goto ie
	}
	Ar = lS + -87
	goto ig
iC:
	adX = int32(*(*uint8)(unsafe.Add(a, uint32(uY))))
	if adX == 95 {
		goto Bo
	}
	if adX != 48 {
		gn = uY
		goto iD
	}
Bo:
	er = er + -1
	uY = uY + 1
	goto iB
cF:
	if 31 < uint32(Az) {
		goto Bp
	}
	if Az != 0 {
		goto Bq
	}
	aee = 0
Br:
	*(*int32)(unsafe.Add(a, uint32(i1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i1))) = aee
	aef = 260
	if u2 != 0 {
		ael = aef
		goto ih
	}
	c1 = i1
	cS = uW
	cT = hC
	cU = uX
	cV = aef
	goto u
cv:
	u2 = 0
	goto iH
ad:
	if i2 == 0 {
		goto cv
	}
	aqv = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if aqv == 95 {
		Av = gp
		u0 = gq
		goto ii
	}
	if uint32(gq) < 4 {
		Av = gp
		u0 = gq
		goto ii
	}
	uZ = gp
	At = gq
Bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aqw = *(*int32)(unsafe.Add(a, uint32(uZ)))
	ad7 = aqw ^ 1600085855
	ad8 = -2139062144
	if (16843008-ad7|ad7)&ad8 != ad8 {
		lT = uZ
		lU = At
		goto aE
	}
	ad9 = uZ + 4
	Au = At + -4
	if 3 < uint32(Au) {
		uZ = ad9
		At = Au
		goto Bs
	}
	Av = ad9
	u0 = Au
ii:
	if u0 == 0 {
		goto cv
	}
	lT = Av
	lU = u0
	goto aE
cE:
	i2 = base.B2i32(er != adY)
	gp = gn
	gq = er
	goto ad
iE:
	p9 = er + -1
	adZ = 0
	ad0 = base.B2i32(p9 != adZ)
	qa = gn + 1
	if qa&3 == adZ {
		i2 = ad0
		gp = qa
		gq = p9
		goto ad
	}
	if p9 == 0 {
		i2 = ad0
		gp = qa
		gq = p9
		goto ad
	}
	aqs = int32(*(*uint8)(unsafe.Add(a, uint32(qa))))
	if aqs == 95 {
		lT = qa
		lU = p9
		goto aE
	}
	qb = er + -2
	ad1 = 0
	ad2 = base.B2i32(qb != ad1)
	qc = gn + 2
	if qc&3 == ad1 {
		i2 = ad2
		gp = qc
		gq = qb
		goto ad
	}
	if qb == 0 {
		i2 = ad2
		gp = qc
		gq = qb
		goto ad
	}
	aqt = int32(*(*uint8)(unsafe.Add(a, uint32(qc))))
	if aqt == 95 {
		lT = qc
		lU = qb
		goto aE
	}
	qd = er + -3
	ad3 = 0
	ad4 = base.B2i32(qd != ad3)
	ad5 = 3
	qe = gn + ad5
	if qe&ad5 == ad3 {
		i2 = ad4
		gp = qe
		gq = qd
		goto ad
	}
	if qd == 0 {
		i2 = ad4
		gp = qe
		gq = qd
		goto ad
	}
	aqu = int32(*(*uint8)(unsafe.Add(a, uint32(qe))))
	if aqu == 95 {
		lT = qe
		lU = qd
		goto aE
	}
	ad6 = er + -4
	i2 = base.B2i32(ad6 != 0)
	gp = gn + 4
	gq = ad6
	goto ad
iG:
	aeb = aea + -1
	if aeb != 0 {
		u1 = u1 + 1
		aea = aeb
		goto iF
	}
	goto cv
Bt:
	aqB = *(*int32)(unsafe.Add(a, uint32(hC)+56))
	Az = aqB
	hD = Aw
	goto cF
iK:
	aqA = 0
	*(*uint8)(unsafe.Add(a, uint32(qf))) = uint8(aqA)
	goto Bt
iJ:
	aqz = *(*int32)(unsafe.Add(a, uint32(aec)))
	*(*int32)(unsafe.Add(a, uint32(aec))) = aqz + -1
	aed = qf
	goto iL
ih:
	m.StepsLeft = c - 1
	Fn5416(m, hD)
	a = m.M
	c = m.StepsLeft
	aqH = m.ExcPending
	if aqH != 0 {
		goto c
	}
	c1 = i1
	cS = uW
	cT = hC
	cU = uX
	cV = ael
	goto u
Bp:
	aeg = hC + 40
	aqF = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if aqF != 48 {
		AA = hD
		goto ij
	}
	aqG = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+1)))
	if aqG|32 != 98 {
		AA = hD
		goto ij
	}
	AA = hD + 2
ij:
	aeh = hD
	AB = AA
	vz = float64(0)
Bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aei = int32(*(*uint8)(unsafe.Add(a, uint32(AB))))
	if aei&254 != 48 {
		goto Bv
	}
	aej = AB + 1
	aeh = aej
	AB = aej
	vz = base.F64_add(base.F64_add(base.F64_add(vz, vz), base.F64_convert_i32_u(aei)), float64(-48))
	goto Bu
Bq:
	aqC = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = aqC
	m.StepsLeft = c - 1
	aqD = Fn7204(m, hD, hC+40, 2)
	a = m.M
	c = m.StepsLeft
	aqE = m.ExcPending
	if aqE != 0 {
		goto c
	}
	aee = aqD
	goto Br
Bw:
	*(*int32)(unsafe.Add(a, uint32(i1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(i1))) = vz
	aek = 261
	if u2 == 0 {
		c1 = i1
		cS = uW
		cT = hC
		cU = uX
		cV = aek
		goto u
	}
	ael = aek
	goto ih
Bv:
	if aeg == 0 {
		goto Bx
	}
	*(*int32)(unsafe.Add(a, uint32(aeg))) = aeh
Bx:
	goto Bw
cB:
	*(*int32)(unsafe.Add(a, _consts[6])) = AD
	u3 = S
	ql = g
	qm = d
	qn = f
	u4 = dn
	u5 = do
	u6 = T
	u7 = U
	u8 = hE
	u9 = n
	va = dp
	vb = dq
	vc = dr
	vd = ds
	ve = dz
	vf = s
	vg = o
	goto a3
By:
	*(*int32)(unsafe.Add(a, _consts[1])) = qk
	goto cB
cC:
	goto By
iy:
	aqN = int32(*(*uint8)(unsafe.Add(a, uint32(AE))))
	if aqN == 62 {
		goto cC
	}
	goto iz
iw:
	if uint32(bX) <= uint32(gL) {
		gr = gL
		goto aj
	}
	aeA = gr + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = aeA
	gr = aeA
	goto aj
iv:
	aez = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	AI = base.I32_extend8_s(aez)
	if AI < 0 {
		goto ai
	}
	if uint32((aez&-33+-65)&255) < 26 {
		goto ai
	}
	if AI == 95 {
		goto ai
	}
	if AI&255 != 123 {
		gr = gL
		goto aj
	}
	goto ai
iu:
	aew = gL - b
	*(*int32)(unsafe.Add(a, _consts[6])) = aew
	if aev != 34 {
		goto Bz
	}
	aex = -2
BA:
	m.StepsLeft = c - 1
	aqT = Fn507(m, S, b+base.B2i32(aev != 34)+1, aex+aew, 34)
	a = m.M
	c = m.StepsLeft
	aqU = m.ExcPending
	if aqU != 0 {
		goto c
	}
	if aqT == 0 {
		c1 = S
		cS = g
		cT = d
		cU = f
		cV = 269
		goto u
	}
	if g != 0 {
		goto BB
	}
	aey = 269
BC:
	al = d
	an = f
	aj = aey
	goto f
Bz:
	aex = -3
	goto BA
BB:
	aey = 412
	goto BC
ir:
	aeI = *(*int32)(unsafe.Add(a, _consts[7]))
	if aeI == 0 {
		goto BD
	}
	aq5 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	m.T0[aeI].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, 397, f, b, aeG, aq5)
	a = m.M
	c = m.StepsLeft
	aq6 = m.ExcPending
	if aq6 != 0 {
		goto c
	}
BD:
	if g != 0 {
		AM = S
		AN = g
		AO = d
		AP = dn
		AQ = do
		AR = T
		AS = U
		AT = hE
		AU = n
		AV = dp
		AW = dq
		AX = dr
		AY = ds
		AZ = dz
		A0 = s
		A1 = o
		goto bz
	}
	h = d
	i = 397
	goto b
by:
	aeH = vy + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = aeH
	AL = aeH
	goto cw
is:
	aq4 = int32(*(*uint8)(unsafe.Add(a, uint32(qo+1))))
	if aq4 == 10 {
		AL = vy
		goto cw
	}
	goto by
	goto by
}
