//go:build !arm64 && !amd64

package p2

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	"unsafe"
)

func Fn370(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var fu, aer, vu, aes, F, g, hw, U, dy, d, p, cT, T, s, q, f int32
	var c1, dp, dg, aet, b, hx, bW, a3, bz, By, aeu, pM, vv, aev, aew, Bz int32
	var gD, vw, BA, dJ, j8, hy, BB, aex, vx, aey, aez, aeA, aeB, aeC, BC, pN int32
	var aeD, aeE, BD, aeF, aeG, BE, BF, aeH, aeI, BG, BH, BI, aeJ, BJ, aeK, BK int32
	var BL, aeL, pO, lG, BM, iK, vy, iL, aeM, aeN, BN, BO, aeO, aeP, vz, lH int32
	var gd, lI, lJ, aeQ, aeR, BP, j9, BQ, vA, vB, hz, hA, gE, vC, vD, BR int32
	var ge, aeS, lK, pP, aeT, aeU, BS, vE, BT, BU, pQ, aeV, vF, vG, vH, BV int32
	var BW, BX, vI, BY, vJ, pR, BZ, aeW, aeX, aeY, pS, aeZ, ae0, B0, ae1, ae2 int32
	var ae3, ae4, vK, B1, B2, pT, vL, B3, lL, lM, ae5, B4, B5, ae6, B6, ae7 int32
	var B7, ae8, ae9, B8, afa, afb, lN, pU, afc, afd, B9, vM, iM, afe, lO, aff int32
	var afg, afh, Ca, Cb, lP, vN, Cc, afi, afj, afk, vO, pV, afl, Cd, Ce, afm int32
	var Cf, Cg, vP, afn, afo, afp, afq, Ch, vQ, afr, eQ, hB, pW, afs, Ci, pX int32
	var vR, pY, aft, Cj, pZ, vS, p0, afu, vT, p1, vU, p2, afv, Ck, Cl, iN int32
	var iO, lQ, afw, p3, vV, afx, Cm, Cn, Co, Cp, vW, Cq, vX, ka, kb, p4 int32
	var Cr, afy, Cs, Ct, vY, er, afz, afA, Cu, Cv, vZ, lR, v0, lS, v1, Cw int32
	var afB, afC, v2, Cx, Cy, Cz, v3, v4, afD, afE, afF, CA, afG, CB, CC, CD int32
	var hC, CE, CF, v5, afH, afI, lT, lU, afJ, CG, afK, afL, afM, afN, afO, afP int32
	var afQ, lV, afR, CH, afS, CI, afT, afU, lW, p5, afV, afW, CJ, v6, afX, afY int32
	var CK, p6, CL, CM, CN, afZ, af0, af1, eR, c2, es, eS, lX, v7, CO, CP int32
	var CQ, p7, lY, CR, iP, v8, iQ, CS, CT, af2, af3, CU, CV, CW, CX, v9 int32
	var p8, CY, CZ, wa, af4, iR, wb, wc, C0, p9, C1, wd, af5, af6, we, kc int32
	var C2, af7, qa, C3, wf, af8, wg, kd, C4, qb, C5, wh, af9, wi, ke, C6 int32
	var kf, qc, hD, qd, wj, C7, wk, wl, wm, qe, C8, wn, wo, aga, agb, agc int32
	var agd, age, wp, iS, lZ, agf, C9, agg, kg, iT, agh, agi, l2, agj, Da, agk int32
	var Db, Dc, qf, agl, wq, wr, Dd, agm, agn, De, ago, agp, Df, Dg, agq, agr int32
	var Dh, Di, Dj, l3, Dk, Dl, fv, l4, Dm, qg, ags, Dn, Do, agt, Dp, agu int32
	var agv, Dq, agw, Dr, agx, agy, agz, Ds, qh, hE, Dt, l5, Du, ws, iU, l6 int32
	var agA, eT, Dv, agB, Dw, l7, agC, agD, agE, agF, Dx, agG, agH, Dy, agI, Dz int32
	var agJ, DA, DB, agK, DC, l8, DD, agL, agM, DE, DF, agN, agO, qi, dh, eh int32
	var qj, agP, agQ, DG, kh, DH, wt, wu, hF, qk, gF, wv, ww, DI, l9, agR int32
	var ma, ql, agS, agT, DJ, wx, DK, DL, qm, agU, wy, wz, wA, DM, DN, DO int32
	var wB, DP, wC, qn, DQ, agV, agW, agX, mb, agY, agZ, DR, DS, ag0, DT, DU int32
	var ag1, DV, wD, ag2, DW, qo, wE, mc, DX, md, iV, ag3, wF, DY, wG, ag4 int32
	var ag5, DZ, ag6, ag7, D0, ag8, ag9, aha, ahb, ahc, ahd, ahe, ahf, me, qp, ahg int32
	var ahh, D1, wH, qq, D2, D3, D4, mf, hG, D5, mg, D6, wI, iW, mh, ahi int32
	var eU, D7, ahj, D8, mi, ahk, ahl, D9, ahm, ahn, Ea, aho, ahp, Eb, ahq, Ec int32
	var ahr, Ed, Ee, ahs, Ef, mj, Eg, gG, Eh, Ei, aht, ahu, Ej, Ek, ahv, El int32
	var Em, En, wJ, wK, Eo, Ep, eV, gf, wL, ahw, Eq, wM, wN, Er, ahx, ahy int32
	var Es, qr, mk, hH, Et, Eu, Ev, ml, Ew, wO, iX, mm, ahz, eW, Ex, ahA int32
	var Ey, mn, ahB, ahC, Ez, ahD, ahE, EA, ahF, ahG, EB, ahH, EC, ED, ahI, EE int32
	var mo, EF, EG, ahJ, EH, dP, dQ, qs, ahK, gH, ahL, ahM, EI, EJ, ahN, EK int32
	var EL, EM, qt, wP, EN, EO, ki, qu, kj, wQ, EP, wR, ahO, ahP, ahQ, EQ int32
	var qv, ER, eX, ahR, qw, wS, ahS, ahT, ES, ahU, ahV, ET, EU, wT, wU, EV int32
	var ahW, ahX, EW, ahY, ahZ, EX, EY, ah0, EZ, qx, ah1, qy, kk, E0, qz, mp int32
	var qA, ah2, mq, ah3, ah4, E1, ah5, ah6, ah7, qB, wV, kl, mr, ah8, ah9, wW int32
	var E2, aia, aib, aic, aid, aie, wX, wY, E3, aif, ms, qC, aig, aih, E4, wZ int32
	var E5, aii, aij, E6, w0, E7, mt, w1, w2, E8, aik, E9, Fa, Fb, qD, Fc int32
	var gI, Fd, Fe, Ff, Fg, Fh, Fi, Fj, qE, mu, Fk, ail, Fl, Fm, Fn, Fo int32
	var Fp, Fq, Fr, Fs, Ft, Fu, Fv, qF, mv, Fw, aim, Fx, Fy, Fz, FA, FB int32
	var FC, FD, qG, mw, FE, ain, FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO int32
	var FP, FQ, FR, FS, FT, qH, mx, FU, aio, FV, FW, FX, FY, FZ, F0, F1 int32
	var F2, F3, F4, F5, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh int32
	var Gi, qI, my, Gj, aip, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs, qJ, mz int32
	var Gt, aiq, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG, qK int32
	var mA, GH, air, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU int32
	var GV, GW, GX, GY, GZ, G1, qL, mB, G2, ais, G3, G4, G5, G6, G7, G8 int32
	var G9, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj, qM, mC, Hk, ait, Hl int32
	var Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv, qN, mD, Hw, aiu, Hx, Hy int32
	var Hz, HA, HB, HC, HD, mE, gJ, gg, aiv, HE, HF, w3, w4, w5, G, t int32
	var qO, iY, H, aB, eY, E, I, k, J, K, L, N, O, u, P, Q int32
	var R, w6, mF, HG, gK, w7, qP, HH, cm, w8, km, mG, mH, dK, bx, fw int32
	var c3, et, mI, hI, iZ, qQ, bs, bw, mJ, mK, HI, w9, qR, gL, fx, i0 int32
	var HJ, cU, bX, dL, eu, xa, aS, gM, i1, dz, ei, cR, dM, mL, gh, gN int32
	var gi, mM, i2, gj, gO, i3, gP, bu, eZ, i4, mN, HK, HL, ev, HM, HN int32
	var xb, xc, HO, HP, HQ, gQ, gR, gS, gk, HR, HS, gl, di, mO, kn, aiw int32
	var ko, qS, kp, qT, hJ, qU, ej, gT, HT, HU, HV, qV, HW, HX, HY, qW int32
	var gm, mP, i5, qX, qY, i6, i7, hK, i8, hL, i9, c4, fy, HZ, aix, qZ int32
	var H0, H1, gU, H2, aiy, H3, H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, Id int32
	var Ie, If, Ig, Ih, Ii, Ij, Ik, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, q0, q1, Il, q2, Im, q3, In int32
	var q4, kq, q5, q6, q7, q8, q9, ra, rb, rc, rd, Io, xd, re, aiz, rf int32
	var xe, Ip, Iq, aiA, kr, Ir, rg, ks, hM, e0, e1, hN, hO, hP, e2, hQ int32
	var hR, hS, hT, hU, e3, hV, hW, hX, aiB, aiC, aiD, Is, ja, jb, jc, jd int32
	var je, b1, b2, ct, b3, cn, b4, co, b5, bZ, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, aiE, jf, rh, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, It, Iu, Iv, ri, mQ, Iw, aiF, Ix int32
	var Iy, Iz, IA, IB, IC, ID, rj, mR, IE, aiG, IF, IG, IH, rk, mS, II int32
	var aiH, IJ, IK, IL, fz, IM, IN, IO, IP, IQ, IR, IS, IT, IU, rl, mT int32
	var IV, aiI, IW, IX, IY, IZ, I0, I1, I2, kt, gn, hY, I3, I4, I5, I6 int32
	var I7, rm, mU, I8, aiJ, I9, Ja, Jb, Jc, Jd, Je, Jf, rn, mV, Jg, aiK int32
	var Jh, ro, mW, Ji, aiL, Jj, Jk, Jl, Jm, Jn, Jo, Jp, rp, mX, Jq, aiM int32
	var Jr, Js, Jt, Ju, Jv, rq, mY, Jw, aiN, hZ, h0, Jx, aiO, Jy, mZ, aiP int32
	var aiQ, Jz, aiR, aiS, JA, aiT, aiU, JB, aiV, aiW, JC, JD, xf, rr, JE, JF int32
	var JG, JH, aiX, JI, aiY, JJ, JK, aiZ, JL, JM, m0, JN, gV, fA, m1, h1 int32
	var m2, JO, JP, JQ, JR, gW, JS, JT, JU, JV, JW, rs, m3, JX, ai0, JY int32
	var rt, m4, JZ, ai1, J0, gX, J1, J2, J3, J4, J5, ru, m5, J6, ai2, J7 int32
	var fB, J8, J9, Ka, rv, m6, Kb, ai3, m7, Kc, ai4, Kd, h2, Ke, Kf, Kg int32
	var Kh, Ki, Kj, Kk, rw, m8, Kl, ai5, Km, Kn, Ko, Kp, Kq, Kr, Ks, rx int32
	var m9, Kt, ai6, Ku, h3, Kv, gY, Kw, gZ, Kx, Ky, Kz, KA, KB, KC, KD int32
	var ry, g0, xg, ai7, KE, rz, na, KF, ai8, KG, KH, KI, KJ, KK, KL, KM int32
	var KN, KO, KP, KQ, rA, g1, xh, ai9, KR, KS, KT, KU, KV, rB, g2, xi int32
	var aja, rC, ajb, ajc, ajd, aje, KW, rD, ajf, ajg, ajh, aji, KX, rE, ajj, ajk int32
	var ajl, ajm, KY, KZ, h4, K0, K1, K2, K3, K4, K5, K6, K7, K8, K9, La int32
	var Lb, Lc, xj, nb, Ld, ajn, Le, rF, nc, Lf, ajo, ku, rG, Lg, Lh, nd int32
	var Li, ew, ne, h5, Lj, dA, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt int32
	var Lu, Lv, Lw, Lx, Ly, rH, nf, Lz, ajp, LA, LB, LC, LD, LE, rI, ng int32
	var LF, ajq, LG, ex, LH, LI, LJ, LK, LL, LM, LN, kv, gp, h6, LO, LP int32
	var LQ, LR, LS, LT, LU, LV, LW, LX, LY, rJ, nh, LZ, ajr, L0, L2, Ma int32
	var Mb, Mc, Md, Me, rK, ni, Mf, ajs, Mg, Mh, Mi, h7, Mj, Mk, Ml, Mm int32
	var Mn, Mo, Mp, Mq, Mr, rL, nj, Ms, ajt, Mt, Mu, Mv, Mw, Mx, My, Mz int32
	var rM, nk, MA, aju, nl, MB, ajv, MC, h8, MD, ME, MF, MG, MH, MI, MJ int32
	var rN, nm, MK, ajw, ML, MM, MN, rO, nn, MO, ajx, MP, dB, no, MQ, ajy int32
	var MR, MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1, rP, np, M2, ajz, M3 int32
	var h9, ey, e4, M4, M5, M6, M7, M8, rQ, nq, M9, ajA, Na, Nb, Nc, Nd int32
	var Ne, ia, ez, e5, Nf, rR, nr, Ng, ajB, Nh, g3, Ni, Nj, Nk, rS, ns int32
	var Nl, ajC, Nm, g4, Nn, ib, No, g5, Np, rT, nt, Nq, ajD, Nr, Ns, Nt int32
	var ic, eA, e6, Nu, Nv, Nw, Nx, Ny, rU, nu, Nz, ajE, NA, NB, xk, e7 int32
	var NC, ND, NE, rV, nv, NF, ajF, NG, NH, NI, NJ, NK, NL, NM, rW, nw int32
	var NN, ajG, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ, rX, nx int32
	var N0, ajH, N1, N2, N3, id, eB, e8, N4, rY, ny, N5, ajI, N6, N7, N8 int32
	var N9, Oa, Ob, Oc, Od, Oe, rZ, nz, Of, ajJ, Og, Oh, Oi, Oj, Ok, Ol int32
	var Om, r0, nA, On, ajK, Oo, r1, nB, Op, ajL, Oq, Or, Os, Ot, Ou, r2 int32
	var nC, Ov, ajM, Ow, xl, xm, ah, w, r3, ie, aT, nD, d9, aj, ea, j int32
	var aU, aV, aW, aX, aY, x, aZ, a0, a1, da, nE, dj, Ox, nF, nG, ig int32
	var ajN, Oy, nH, ajO, Oz, ajP, OA, ajQ, OB, OC, ajR, OD, bt, dq, al, OE int32
	var cv, fC, ba, dk, jg, r4, OF, r5, nI, OG, OH, OI, OJ, cf, jh, ih int32
	var ji, jj, OK, OL, OM, kw, a9, jk, ii, jl, ajS, az, aC, aD, aE, kx int32
	var nJ, ON, OO, xn, OP, ij, ik, il, OQ, ay, l, eb, bo, cV, aI, db int32
	var jm, ky, OR, nK, r6, OS, ajT, OT, OU, im, OV, OW, r7, dr, kz, r8 int32
	var kA, OX, in, r9, OY, xo, bT, kB, sa, cw, ek, aL, c5, nL, OZ, nM int32
	var fD, nN, xp, dC, g6, O0, O1, O2, e9, g7, xq, jn, O3, O4, dD, g8 int32
	var xr, O5, O6, fa, g9, xs, O7, O8, dE, ha, xt, O9, Pa, fb, hb, xu int32
	var Pb, Pc, ds, hc, xv, Pd, Pe, hd, xw, Pf, Pg, kC, sb, kD, sc, kE int32
	var sd, kF, se, jo, sf, sg, kG, sh, jp, si, sj, sk, Ph, nO, nP, kH int32
	var Pi, sl, Pj, Pk, sm, dN, dO, dF, he, Pl, Pm, Pn, Po, fc, hf, xx int32
	var Pp, Pq, dc, hg, xy, Pr, Ps, el, hh, xz, Pt, Pu, hi, xA, Pv, Pw int32
	var nQ, eC, fd, hj, xB, Px, Py, nR, Pz, xC, dd, de, df, nS, nT, io int32
	var PA, PB, fe, jq, ip, jr, iq, js, ir, jt, is, ju, gq, jv, jw, it int32
	var jx, gr, jy, jz, kI, hk, jA, iu, jB, sn, PC, PD, so, PE, xD, xE int32
	var xF, bp, bq, br, aJ, aF, aG, xG, jC, sp, PF, PG, sq, sr, xH, ss int32
	var ajU, st, xI, PH, PI, PJ, kJ, PK, su, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, fE, ajV, PL, iv, ajW int32
	var PM, ajX, PN, ajY, PO, ajZ, PP, aj0, PQ, aj1, PR, PS, aj2, PT, PU, PV int32
	var PW, aj3, hl, hm, aN, aO, aM, aP, aQ, aR, PX, ec, PY, iw, nU, PZ int32
	var aj4, P0, P1, P2, P3, P4, P5, P6, sv, nV, P7, aj5, P8, P9, Qa, Qb int32
	var Qc, Qd, Qe, sw, nW, Qf, aj6, Qg, sx, nX, Qh, aj7, Qi, fF, Qj, eD int32
	var Qk, Ql, Qm, Qn, Qo, Qp, Qq, Qr, Qs, sy, nY, Qt, aj8, Qu, Qv, Qw int32
	var sz, nZ, Qx, aj9, Qy, hn, Qz, QA, QB, sA, n0, QC, aka, QD, QE, QF int32
	var sB, n1, QG, akb, QH, QI, QJ, ho, QK, QL, QM, QN, QO, QP, QQ, sC int32
	var n2, QR, akc, QS, sD, n3, QT, akd, QU, sE, n4, QV, ake, xJ, ed, akf int32
	var QW, QX, QY, QZ, Q0, sF, n5, Q1, akg, Q2, Q3, akh, Q4, dl, Q5, sG int32
	var n6, Q6, aki, n7, Q7, akj, Q8, Q9, Ra, Rb, Rc, sH, n8, Rd, akk, Re int32
	var Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, Rn, Ro, sI, n9, Rp, akl, e, at int32
	var au, dm, dn, Rq, Rr, Rs, xK, xL, sJ, xM, akm, akn, ako, akp, Rt, aw int32
	var av, ax, akq, Ru, sK, sL, Rv, oa, Rw, fG, ix, Rx, sM, Ry, akr, Rz int32
	var aks, RA, RB, akt, aku, RC, RD, akv, RE, RF, RG, sN, akw, akx, RH, xN int32
	var xO, aky, RI, RJ, xP, xQ, RK, akz, RL, sO, sP, ob, xR, akA, RM, RN int32
	var RO, RP, sQ, c6, c7, c8, sR, jD, xS, fH, xT, RQ, xU, RR, jE, hp int32
	var RS, kK, oc, xV, RT, akB, RU, xW, kL, od, xX, RV, akC, RW, RX, xY int32
	var RY, akD, xZ, x0, akE, x1, RZ, R0, R1, fI, akF, akG, akH, R2, akI, R3 int32
	var R4, akJ, sS, R5, x2, oe, of, R6, R7, R8, R9, Sa, Sb, Sc, Sd, x3 int32
	var akK, akL, Se, x4, x5, x6, akM, x7, Sf, Sg, x8, akN, Sh, akO, akP, akQ int32
	var akR, akS, x9, Si, Sj, ya, Sk, yb, yc, yd, ye, jF, yf, sT, yg, yh int32
	var Sl, Sm, sU, yi, yj, yk, Sn, So, Sp, yl, Sq, ym, sV, Sr, akT, akU int32
	var Ss, akV, akW, cg, akX, akY, akZ, ak0, ak1, ak2, ak3, ak4, ak5, ak6, ak7, ak8 int32
	var ak9, ala, alb, alc, ald, ale, alf, alg, alh, ali, alj, og, alk, yn, yo, all int32
	var alm, aln, alo, alp, oh, oi, St, yp, alq, alr, Su, als, Sv, alt, alu, alv int32
	var alw, alx, yq, Sw, aly, alz, alA, alB, Sx, alC, alD, Sy, Sz, SA, sW, SB int32
	var SC, alE, SD, kM, eE, yr, SE, ys, alF, yt, kN, SF, yu, SG, yv, alG int32
	var alH, yw, kO, SH, alI, yx, SI, yy, alJ, yz, kP, SJ, SK, SL, SM, iy int32
	var yA, yB, fJ, sX, alK, alL, yC, alM, alN, sY, SN, SO, SP, sZ, yD, alO int32
	var SQ, SR, s0, jG, s1, kQ, s2, SS, alP, ST, SU, SV, SW, yE, SX, SY int32
	var yF, fK, s3, gs, s4, alQ, s5, alR, SZ, yG, s6, s7, s8, s9, ta, S0 int32
	var tb, S1, yH, oj, S2, S3, yI, alS, kR, tc, yJ, S4, yK, td, S5, S6 int32
	var alT, S7, S8, S9, Ta, Tb, Tc, Td, Te, Tf, alU, Tg, Th, alV, alW, alX int32
	var Ti, alY, alZ, eF, cP, eG, aK, yL, Tj, yM, te, Tk, tf, al0, Tl, kS int32
	var al1, Tm, al2, Tn, al3, To, al4, Tp, tg, yN, Tq, th, Tr, Ts, ok, al5 int32
	var Tt, al6, Tu, al7, ti, yO, Tv, tj, Tw, Tx, kT, al8, Ty, al9, Tz, ama int32
	var TA, amb, TB, tk, yP, TC, tl, TD, TE, jH, amc, TF, amd, TG, ame, TH int32
	var amf, TI, amg, TJ, tm, yQ, TK, tn, TL, TM, ol, amh, TN, ami, TO, amj int32
	var TP, to, yR, TQ, tp, TR, amk, aml, TS, jI, amm, TT, amn, TU, amo, TV int32
	var amp, TW, amq, TX, tq, yS, TY, tr, TZ, T1, hq, amr, T2, ams, T3, T4 int32
	var T5, amt, T6, amu, T7, amv, T8, ts, yT, T9, tt, Ua, amw, amx, Ub, om int32
	var tu, yU, amy, Uc, kU, amz, Ud, amA, Ue, amB, Uf, amC, Ug, tv, yV, Uh int32
	var tw, Ui, Uj, jJ, amD, Uk, amE, Ul, amF, Um, amG, Un, amH, Uo, tx, yW int32
	var Up, ty, Uq, amI, amJ, Ur, kV, Us, kW, amK, Ut, amL, Uu, amM, Uv, amN int32
	var Uw, tz, yX, Ux, tA, Uy, amO, amP, Uz, iz, amQ, UA, amR, UB, UC, UD int32
	var amS, UE, amT, UF, tB, yY, UG, tC, UH, amU, amV, on, UI, tD, yZ, amW int32
	var y, z, A, B, C, D, UJ, UK, y0, amX, y1, jK, amY, tE, UL, UM int32
	var jL, kX, amZ, tF, am0, UN, am1, am2, UO, am3, UP, am4, am5, am6, UQ, kY int32
	var oo, UR, kZ, gt, US, y2, y3, am7, am8, op, y4, am9, ana, anb, anc, and int32
	var UT, ane, UU, tG, UV, UW, UX, UY, UZ, U0, U1, anf, ang, anh, ani, oq int32
	var k0, anj, U2, ank, U3, anl, tH, anm, ann, U4, ano, anp, U5, jM, fL, U6 int32
	var U7, bb, bc, fM, bd, k1, dt, bv, ch, be, aH, bf, bg, bh, bi, bj int32
	var a4, bk, bl, bm, y5, U8, U9, or, y6, os, anq, anr, tI, Va, gu, cu int32
	var fN, du, ff, Vb, ans, ot, jN, ou, ov, bU, bY, tJ, y7, ant, y8, gv int32
	var aA, fO, jO, fg, bV, eH, anu, jP, k2, tK, jQ, y9, anv, fP, em, dv int32
	var ee, gw, za, anw, jR, zb, anx, gx, jS, jT, zc, k3, zd, anz, Vc, tL int32
	var tM, jU, jV, ze, anA, fh, fi, zf, anB, tN, ow, Vd, Ve, anC, tO, zg int32
	var zh, zi, zj, ox, Vf, Vg, anD, tP, tQ, eI, en, tR, zk, Vh, anE, zl int32
	var Vi, fj, fk, fl, Vj, Vk, tS, Vl, zm, Vm, Vn, tT, zn, Vo, anF, tU int32
	var zo, zp, anG, Vp, fQ, fR, fm, fS, fT, fn, fU, fV, fo, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, zq, anH, V, r, W, v, X, n, Y, Z int32
	var aa, ab, ac, o, ad, ae, af, cp, gy, cW, cq, Vq, dw, Vr, cr, Vs int32
	var Vt, Vu, Vv, Vw, cs, Vx, Vy, Vz, anI, anJ, zr, a5, a8, by, a6, a7 int32
	var anK, anL, anM, anN, anO, anP, anQ, anR, VA, VB, VC, VD, VE, k4, k5, VF int32
	var anS, anT, fp, iA, dx, fq, iB, iC, f5, tV, anU, VG, tW, zs, tX, anV int32
	var VH, tY, zt, tZ, anW, zu, t0, zv, t1, anX, VI, VJ, jW, jX, oy, anY int32
	var t2, zw, anZ, VK, VL, VM, VN, zx, VO, zy, k6, k7, t3, VP, an0, VQ int32
	var VR, VS, t4, an1, VT, zz, oz, zA, an2, VU, an3, an4, an5, an6, oA, k8 int32
	var k9, oB, oC, iD, oD, oE, oF, oG, oH, la, oI, oJ, oK, an7, zB, oL int32
	var an8, an9, VV, aoa, aob, zC, VW, jY, lb, aoc, aod, zD, zE, VX, aoe, aof int32
	var aog, aoh, aoi, zF, zG, VY, aoj, oM, t5, aok, aol, VZ, zH, f6, oN, V0 int32
	var hr, oO, lc, V1, V2, oP, hs, t6, aom, t7, zI, t8, aon, t9, zJ, ua int32
	var aoo, V3, ub, zK, uc, aop, V4, jZ, j0, oQ, aoq, ud, zL, aor, V5, V6 int32
	var V7, V8, zM, V9, zN, ld, le, ue, Wa, aos, Wb, Wc, uf, oR, oS, Wd int32
	var We, zO, zP, zQ, zR, Wf, Wg, Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp int32
	var Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx, Wy, Wz, WA, WB, WC, WD, WE, WF int32
	var WG, WH, WI, WJ, WK, WL, WM, WN, WO, zS, WP, WQ, WR, oT, oU, oV int32
	var oW, oX, aot, zT, aou, WS, zU, oY, zV, aov, WT, aow, lf, aox, aoy, aoz int32
	var WU, WV, WW, zW, zX, zY, zZ, WX, aoA, WY, WZ, W0, aoB, W1, W2, W3 int32
	var W4, W5, oZ, o0, o1, o2, o3, aoC, W6, W7, W8, W9, Xa, lg, lh, li int32
	var lj, Xb, Xc, Xd, Xe, Xf, Xg, Xh, Xi, Xj, Xk, Xl, Xm, Xn, Xo, Xp int32
	var Xq, Xr, Xs, Xt, Xu, Xv, Xw, Xx, Xy, Xz, XA, XB, XC, XD, XE, XF int32
	var XG, XH, XI, XJ, XK, lk, ll, lm, ln, XL, XM, XN, XO, XP, XQ, XR int32
	var XS, XT, XU, XV, XW, XX, XY, XZ, X0, X1, X2, X3, X4, X5, X6, X7 int32
	var X8, X9, Ya, Yb, Yc, Yd, Ye, Yf, Yg, z0, Yh, Yi, Yj, Yk, Yl, Ym int32
	var Yn, Yo, Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, Yy, Yz, z1, YA, YB int32
	var YC, YD, YE, YF, YG, YH, YI, YJ, YK, YL, YM, YN, YO, YP, YQ, YR int32
	var YS, YT, YU, YV, YW, YX, YY, YZ, Y0, Y1, Y2, Y3, Y4, Y5, Y6, Y7 int32
	var Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn int32
	var Zo, Zp, Zq, Zr, Zs, Zt, Zu, Zv, o4, o5, o6, o7, Zw, aoD, lo, lp int32
	var lq, lr, Zx, Zy, Zz, ZA, ZB, ZC, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK int32
	var ZL, ZM, ZN, ZO, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, ZX, ZY, ZZ, Z0 int32
	var Z1, Z2, Z3, Z4, Z5, Z6, o8, o9, pa, pb, Z7, Z8, z2, Z9, aaa, aab int32
	var ls, lt, lu, lv, aac, dG, dH, dI, aad, aae, aaf, aag, aah, aai, aaj, aak int32
	var z3, aal, aam, aan, aao, aap, aaq, aar, aas, aat, aau, aav, aaw, aax, aay, aaz int32
	var aaA, aaB, aaC, aaD, aaE, aaF, aaG, aaH, aaI, aaJ, aaK, aaL, aaM, aaN, aaO, aaP int32
	var aaQ, aaR, aaS, aaT, aaU, aaV, aaW, aaX, aaY, aaZ, aa0, aa1, aa2, aa3, aa4, aa5 int32
	var aa6, pc, pd, pe, pf, aa7, aa8, z4, aa9, aba, abb, abc, z5, abd, abe, abf int32
	var pg, ph, pi, pj, abg, abh, abi, abj, abk, abl, abm, abn, abo, abp, abq, abr int32
	var abs, abt, abu, abv, abw, abx, aby, abz, abA, abB, abC, abD, abE, abF, aoE, abG int32
	var z6, abH, abI, abJ, aoF, abK, z7, abL, abM, abN, abO, abP, abQ, abR, abS, pk int32
	var pl, pm, pn, po, pp, fr, eJ, fs, ft, ug, abT, aoG, pq, uh, aoH, aoI int32
	var abU, z8, abV, z9, abW, abX, abY, lw, abZ, Aa, ab0, ab1, ab2, ab3, ab4, Ab int32
	var ab5, ab6, ab7, pr, aoJ, ab8, aoK, ab9, aca, acb, acc, acd, ace, cS, acf, acg int32
	var ach, aci, acj, ack, acl, acm, acn, aco, aoL, ui, uj, uk, ul, eo, iE, ht int32
	var ef, iF, iG, acp, acq, aoM, aoN, aoO, aoP, aoQ, ps, pt, aoR, acr, aoS, aoT int32
	var aoU, aoV, acs, aoW, lx, aoX, aoY, pu, aoZ, act, ao0, acu, acv, acw, acx, acy int32
	var an, ao, ap, aq, ar, as, Ac, acz, Ad, Ae, Af, acA, acB, acC, acD, acE int32
	var um, Ag, acF, acG, ao1, ao2, ao3, ao4, acH, gz, un, eK, acI, f7, uo, f8 int32
	var Ah, up, ao5, acJ, uq, Ai, ur, ao6, acK, us, Aj, ut, ao7, Ak, uu, Al int32
	var uv, ao8, acL, acM, j1, j2, pv, ao9, uw, Am, apa, acN, acO, acP, acQ, An int32
	var acR, Ao, ly, lz, ux, acS, apb, acT, acU, uy, Ap, apc, acV, Aq, pw, Ar int32
	var apd, acW, ape, gA, acX, lA, apf, apg, aph, api, acY, acZ, apj, apk, As, apl int32
	var apm, apn, ac0, At, Au, Av, Aw, ac1, apo, ac2, app, Ax, apq, j3, Ay, Az int32
	var iH, AA, ac3, ac4, ac5, ep, uz, ac6, ac7, f9, uA, apr, ac8, uB, AB, uC int32
	var aps, ac9, uD, AC, uE, apt, AD, uF, AE, uG, apu, ada, adb, j4, j5, px int32
	var apv, uH, AF, apw, adc, add, ade, adf, AG, adg, AH, lB, lC, uI, adh, apx int32
	var adi, adj, AI, AJ, apy, adk, AK, py, AL, apz, adl, apA, apB, uJ, gB, apC int32
	var adm, apD, apE, AM, adn, AN, lD, ado, AO, adp, apF, apG, adq, AP, apH, iI int32
	var uK, AQ, hu, uL, adr, ads, adt, eq, uM, adu, adv, ga, uN, apI, adw, uO int32
	var AR, uP, apJ, adx, uQ, AS, uR, apK, AT, uS, AU, uT, apL, ady, adz, j6 int32
	var j7, pz, apM, uU, AV, apN, adA, adB, adC, adD, AW, adE, AX, lE, lF, uV int32
	var adF, apO, adG, adH, uW, AY, apP, adI, AZ, pA, A0, apQ, adJ, apR, apS, A1 int32
	var hv, apT, apU, adK, adL, adM, apV, apW, A2, adN, A3, adO, adP, adQ, adR, apX int32
	var eL, eM, eN, eO, eP, adS, apY, apZ, ap0, ap1, pB, pC, pD, pE, adT, ap2 int32
	var adU, A4, adV, pF, A5, A6, adW, ap3, uX, pG, uY, uZ, u0, pH, u1, u2 int32
	var u3, u4, u5, pI, u6, u7, u8, adX, u9, va, vb, vc, A7, vd, ve, vf int32
	var vg, vh, vi, vj, A8, vk, vl, vm, adY, ap4, ap5, ap6, ap7, adZ, vn, ad0 int32
	var ad1, gb, gC, A9, ap8, ad2, ad3, ap9, aqa, ad4, ad5, Ba, ad6, c9, cX, cY int32
	var cZ, c0, Bb, ad7, ad8, ad9, Bc, pJ, aqb, aqc, b0, ci, cj, ck, aqd, ai int32
	var ak, am, aea, aqe, aqf, aqg, aqh, aeb, aec, aed, aqi, pK, vo, aqj, aqk, aee int32
	var Bd, aef, aql, aqm, h, i, Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn int32
	var Bo, Bp, Bq, Br, aqn, aeg, aeh int32
	var do, S, aei, bS, vp, iJ, cl, eg, a2, cQ, bn, gc, ag, vq, aqo, aqp float64
	var pL, aej, Bs, Bt, aek, ael, aem, Bu, Bv, aen, aqq, aeo, aep, Bw, aeq, vr float64
	var vs, vt, Bx float64
	var aqr, aqs, aqt, aqu, aqv, aqw, aqx, aqy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aet, aex, aey, aez, aeB, ae2, afk, afo, af0, ah2, aic, akG, akN, ak8, alz, am4
	_, _, _, _ = anb, ang, aog, aoO
	fu = 0
	aer = m.G0
	vu = aer - 192
	m.G0 = vu
	aes = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fu
	F = l0
	g = l1
	hw = fu
	U = fu
	dy = fu
	d = vu
	p = fu
	cT = fu
	T = fu
	s = fu
	q = fu
	f = aes
	c1 = fu
	dp = fu
	dg = vu + 100
	do = float64(0)
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aet = 11164564
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	hx = *(*int32)(unsafe.Add(a, _consts[3]))
	if hx <= 4 {
		goto hz
	}
	if uint32(hx) <= 7 {
		goto hA
	}
	if hx == 8 {
		goto hB
	}
	j8 = b + 1
	hy = *(*int32)(unsafe.Add(a, _consts[4]))
	BB = hy + 32
	if 10 <= uint32(hx) {
		goto hC
	}
	if uint32(BB) <= uint32(j8) {
		cS = d
		goto u
	}
	aex = 11164552
	vx = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = vx
	aey = 11164564
	*(*int32)(unsafe.Add(a, _consts[1])) = j8
	aez = 11164596
	aeA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aeA - vx
	aeB = 11164608
	aeC = *(*int32)(unsafe.Add(a, _consts[7]))
	BC = aeC - 4
	*(*int32)(unsafe.Add(a, _consts[7])) = BC
	pN = *(*int32)(unsafe.Add(a, uint32(BC)))
	aeD = *(*int32)(unsafe.Add(a, uint32(pN)+4))
	aeE = *(*int32)(unsafe.Add(a, uint32(pN)+8))
	BD = aeD + aeE
	*(*int32)(unsafe.Add(a, _consts[5])) = BD
	*(*int32)(unsafe.Add(a, _consts[1])) = BD + j8 - vx
	m.StepsLeft = c - 1
	Fn356(m, pN)
	a = m.M
	c = m.StepsLeft
	aeF = m.ExcPending
	if aeF != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4610(m, pN)
	a = m.M
	c = m.StepsLeft
	aeG = m.ExcPending
	if aeG != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	ai = 399
	ak = d
	am = f
f:
	aea = *(*int32)(unsafe.Add(a, _consts[8]))
	if aea == 0 {
		h = ai
		i = ak
		goto b
	}
	aqe = *(*int32)(unsafe.Add(a, _consts[2]))
	aqf = *(*int32)(unsafe.Add(a, _consts[5]))
	aqg = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	m.T0[aea].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, ai, am, aqe, aqf, aqg)
	a = m.M
	c = m.StepsLeft
	aqh = m.ExcPending
	if aqh != 0 {
		goto c
	}
	h = ai
	i = ak
b:
	m.G0 = i + 192
	m.StepsLeft = c
	return h
bq:
	aqn = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Be
	g = Bf
	hw = Bg
	U = Bh
	dy = Bi
	d = Bj
	p = Bk
	cT = Bl
	T = Bm
	s = Bn
	q = Bo
	f = aqn
	c1 = Bp
	dp = Bq
	dg = Br
	do = Bx
	goto at
cb:
	aec = aeb - 1
	aed = aec - b
	*(*int32)(unsafe.Add(a, _consts[5])) = aed
	aqi = *(*int32)(unsafe.Add(a, _consts[0]))
	pK = b
	vo = aqi
hD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(pK) < uint32(aec) {
		goto hE
	}
	aef = *(*int32)(unsafe.Add(a, _consts[8]))
	if aef != 0 {
		goto hF
	}
cc:
	if g != 0 {
		Be = F
		Bf = g
		Bg = hw
		Bh = U
		Bi = dy
		Bj = d
		Bk = p
		Bl = cT
		Bm = T
		Bn = s
		Bo = q
		Bp = c1
		Bq = dp
		Br = dg
		Bx = do
		goto bq
	}
	h = 397
	i = d
	goto b
cd:
	ai = 411
	ak = d
	am = f
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[5])) = cj - b0
	aqd = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	ai = aqd
	ak = ci
	am = ck
	goto f
hG:
	b0 = b
	ci = d
	cj = b + 1
	ck = f
	goto r
aU:
	*(*int32)(unsafe.Add(a, _consts[3])) = 3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ad0
	*(*int32)(unsafe.Add(a, _consts[10])) = gb - vn
	ai = 34
	ak = d
	am = f
	goto f
ce:
	m.StepsLeft = c - 1
	pJ = Fn304(m, 24)
	a = m.M
	c = m.StepsLeft
	aqb = m.ExcPending
	if aqb != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pJ))) = 64
	aqy = *(*int64)(unsafe.Add(a, uint32(Bb)))
	aqc = *(*int32)(unsafe.Add(a, uint32(Bb)+8))
	*(*int32)(unsafe.Add(a, uint32(pJ)+20)) = Bc
	*(*int32)(unsafe.Add(a, uint32(pJ)+16)) = aqc
	*(*int64)(unsafe.Add(a, uint32(pJ)+8)) = aqy
	*(*int32)(unsafe.Add(a, uint32(ad7))) = pJ
	ai = ad8
	ak = ad9
	am = Bc
	goto f
v:
	if cX == 0 {
		ai = cY
		ak = cZ
		am = c0
		goto f
	}
	Bb = c9
	ad7 = cX
	ad8 = cY
	ad9 = cZ
	Bc = c0
	goto ce
cf:
	vn = adZ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = vn
	ad0 = vn - b
	*(*int32)(unsafe.Add(a, _consts[5])) = ad0
	ad1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	gb = vn
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(gb) {
		goto aU
	}
	gC = gb + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gC
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	switch A9 - 34 {
	case 0:
		goto hH
	case 1:
		gb = gC
		goto ad
	case 2:
		goto hI
	default:
	}
	if A9 == 92 {
		goto hJ
	}
	if A9 != 123 {
		gb = gC
		goto ad
	}
	ap8 = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if ap8 != 36 {
		gb = gC
		goto ad
	}
	goto aU
br:
	adY = *(*int32)(unsafe.Add(a, _consts[8]))
	if adY == 0 {
		Be = u9
		Bf = va
		Bg = vb
		Bh = vc
		Bi = vd
		Bj = ve
		Bk = vf
		Bl = vg
		Bm = vh
		Bn = vi
		Bo = vj
		Bp = vk
		Bq = vl
		Br = vm
		Bx = vt
		goto bq
	}
	ap4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ap5 = *(*int32)(unsafe.Add(a, _consts[5]))
	ap6 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	m.T0[adY].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, A7, A8, ap4, ap5, ap6)
	a = m.M
	c = m.StepsLeft
	ap7 = m.ExcPending
	if ap7 != 0 {
		goto c
	}
	Be = u9
	Bf = va
	Bg = vb
	Bh = vc
	Bi = vd
	Bj = ve
	Bk = vf
	Bl = vg
	Bm = vh
	Bn = vi
	Bo = vj
	Bp = vk
	Bq = vl
	Br = vm
	Bx = vt
	goto bq
aV:
	adX = 392
	if pG == 0 {
		ai = adX
		ak = pH
		am = pI
		goto f
	}
	u9 = uX
	va = pG
	vb = uY
	vc = uZ
	A7 = adX
	vd = u0
	ve = pH
	vf = u1
	vg = u2
	vh = u3
	vi = u4
	vj = u5
	A8 = pI
	vk = u6
	vl = u7
	vm = u8
	vt = vs
	goto br
cg:
	adV = A4 - b
	*(*int32)(unsafe.Add(a, _consts[5])) = adV
	pF = A4
	A5 = adV
hK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(pF) {
		goto ch
	}
	A6 = pF + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = A6
	adW = int32(*(*uint8)(unsafe.Add(a, uint32(pF))))
	if adW != 63 {
		goto hL
	}
	ap3 = int32(*(*uint8)(unsafe.Add(a, uint32(A6))))
	if ap3 == 62 {
		goto ci
	}
hM:
	pF = A6
	A5 = A5 + 1
	goto hK
hN:
	adT = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = adT
	ap2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ap2 != 61 {
		b0 = b
		ci = d
		cj = adT
		ck = f
		goto r
	}
	adU = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = adU
	*(*int32)(unsafe.Add(a, _consts[1])) = b + adU
	ai = 361
	ak = d
	am = f
	goto f
au:
	*(*int32)(unsafe.Add(a, _consts[5])) = pC - pB
	ai = 410
	ak = pD
	am = pE
	goto f
D:
	adS = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = eN - adS
	apY = int32(*(*int8)(unsafe.Add(a, uint32(adS))))
	m.StepsLeft = c - 1
	Fn375(m, apY)
	a = m.M
	c = m.StepsLeft
	apZ = m.ExcPending
	if apZ != 0 {
		goto c
	}
	ap0 = *(*int32)(unsafe.Add(a, _consts[2]))
	ap1 = int32(*(*int8)(unsafe.Add(a, uint32(ap0))))
	ai = ap1
	ak = eO
	am = eP
	goto f
E:
	ai = 412
	ak = eL
	am = eM
	goto f
cj:
	adr = *(*int32)(unsafe.Add(a, _consts[2]))
	ads = AQ - adr
	*(*int32)(unsafe.Add(a, _consts[5])) = ads
	adt = 2
	eq = ads - adt
	uM = adr + adt
hO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if eq == 0 {
		goto hP
	}
	adu = int32(*(*uint8)(unsafe.Add(a, uint32(uM))))
	if base.B2i32(adu != 95)&base.B2i32(adu != 48) != 0 {
		ga = uM
		goto ck
	}
	adv = 1
	eq = eq - adv
	uM = uM + adv
	goto hO
cl:
	ac3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ac4 = Az - ac3
	*(*int32)(unsafe.Add(a, _consts[5])) = ac4
	ac5 = 2
	ep = ac4 - ac5
	uz = ac3 + ac5
hQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ep == 0 {
		goto hR
	}
	ac6 = int32(*(*uint8)(unsafe.Add(a, uint32(uz))))
	if base.B2i32(ac6 != 95)&base.B2i32(ac6 != 48) != 0 {
		f9 = uz
		goto cm
	}
	ac7 = 1
	ep = ep - ac7
	uz = uz + ac7
	goto hQ
cn:
	f8 = acI - eK
	*(*int32)(unsafe.Add(a, _consts[5])) = f8
	*(*int32)(unsafe.Add(a, uint32(f7)+56)) = f8
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	up = 0
	if base.B2i32(eK&3 == up)|base.B2i32(f8 == up) == up {
		goto hS
	}
	j1 = eK
	j2 = f8
	pv = base.B2i32(f8 != up)
aW:
	if pv == 0 {
		goto co
	}
	ao9 = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	if base.B2i32(95 == ao9)|base.B2i32(uint32(j2) < 4) == 0 {
		goto hT
	}
	acR = j1
	Ao = j2
hU:
	if Ao == 0 {
		goto co
	}
	ly = acR
	lz = Ao
av:
	ux = ly
	acS = lz
hV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apb = int32(*(*uint8)(unsafe.Add(a, uint32(ux))))
	if 95 == apb {
		goto hW
	}
	acT = 1
	acU = acS - acT
	if acU != 0 {
		ux = ux + acT
		acS = acU
		goto hV
	}
co:
	uy = 0
hX:
	if uy != 0 {
		goto hY
	}
	gA = eK
hZ:
	acX = *(*int32)(unsafe.Add(a, uint32(f7)+56))
	if Ah != 48 {
		goto cp
	}
	lA = 0
h0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if acX == lA {
		goto cp
	}
	apf = int32(*(*uint8)(unsafe.Add(a, uint32(gA+lA))))
	if apf&254 == 56 {
		goto h1
	}
	lA = lA + 1
	goto h0
h2:
	acH = *(*int32)(unsafe.Add(a, _consts[2]))
	if dw == 2 {
		b0 = acH
		ci = cr
		cj = cq
		ck = cs
		goto r
	}
	gz = gy
	un = cW
	eK = acH
	acI = cq
	f7 = cr
	uo = cs
	goto cn
cq:
	acG = *(*int32)(unsafe.Add(a, _consts[8]))
	if acG == 0 {
		h = um
		i = Ag
		goto b
	}
	ao1 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao2 = *(*int32)(unsafe.Add(a, _consts[5]))
	ao3 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	m.T0[acG].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, um, acF, ao1, ao2, ao3)
	a = m.M
	c = m.StepsLeft
	ao4 = m.ExcPending
	if ao4 != 0 {
		goto c
	}
	h = um
	i = Ag
	goto b
cr:
	*(*int32)(unsafe.Add(a, uint32(acA))) = acB
	um = acC
	Ag = acD
	acF = acE
	goto cq
cs:
	if Ac == 0 {
		um = Ad
		Ag = Ae
		acF = Af
		goto cq
	}
	acA = Ac
	acB = acz
	acC = Ad
	acD = Ae
	acE = Af
	goto cr
g:
	*(*int32)(unsafe.Add(a, _consts[5])) = as
	Ac = an
	acz = ao
	Ad = ap
	Ae = aq
	Af = ar
	goto cs
ct:
	acy = *(*int32)(unsafe.Add(a, _consts[2]))
	an = acu
	ao = acy
	ap = 310
	aq = acw
	ar = acx
	as = acv - acy
	goto g
ae:
	acp = *(*int32)(unsafe.Add(a, _consts[11]))
	if acp != 0 {
		goto h3
	}
	aoV = *(*int32)(unsafe.Add(a, _consts[2]))
	acs = aoV + ht
	aoW = *(*int32)(unsafe.Add(a, _consts[5]))
	lx = aoW - ht
	if lx == 1 {
		goto h4
	}
	m.StepsLeft = c - 1
	pu = Fn4609(m, lx&-8+24)
	a = m.M
	c = m.StepsLeft
	aoZ = m.ExcPending
	if aoZ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pu)+12)) = lx
	*(*int32)(unsafe.Add(a, uint32(pu)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(pu))) = 94489280513
	act = pu + 16
	if lx != 0 {
		goto h5
	}
h6:
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(eo))) = pu
	ao0 = 0
	*(*uint8)(unsafe.Add(a, uint32(lx+act))) = uint8(ao0)
	c9 = eo
	cX = iE
	cY = iG
	cZ = ef
	c0 = iF
	goto v
aX:
	eo = ui
	iE = uj
	ht = 0
	ef = uk
	iF = ul
	iG = 262
	goto ae
cu:
	aoL = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = acm - aoL
	ui = ack
	uj = acl
	uk = acn
	ul = aco
	goto aX
cv:
	acj = *(*int32)(unsafe.Add(a, _consts[2]))
	an = acf
	ao = acj
	ap = 341
	aq = ach
	ar = aci
	as = acg - acj
	goto g
u:
	h = 0
	i = cS
	goto b
cw:
	ace = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aca
	ao = ace
	ap = 301
	aq = acc
	ar = acd
	as = acb - ace
	goto g
cx:
	m.StepsLeft = c - 1
	pr = Fn4609(m, lw&-8+24)
	a = m.M
	c = m.StepsLeft
	aoJ = m.ExcPending
	if aoJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pr)+12)) = lw
	*(*int32)(unsafe.Add(a, uint32(pr)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(pr))) = 94489280513
	ab8 = pr + 16
	if lw != 0 {
		goto h7
	}
h8:
	*(*int32)(unsafe.Add(a, _consts[12])) = pr
	aoK = 0
	*(*uint8)(unsafe.Add(a, uint32(ab8+lw))) = uint8(aoK)
	ab9 = 393
	if z9 != 0 {
		u9 = abV
		va = z9
		vb = abW
		vc = abX
		A7 = ab9
		vd = abZ
		ve = Aa
		vf = ab0
		vg = ab1
		vh = ab2
		vi = ab3
		vj = ab4
		A8 = Ab
		vk = ab5
		vl = ab6
		vm = ab7
		vt = ael
		goto br
	}
	ai = ab9
	ak = Aa
	am = Ab
	goto f
G:
	ug = *(*int32)(unsafe.Add(a, _consts[2]))
	abT = ug ^ -1 + eJ
	*(*int32)(unsafe.Add(a, _consts[5])) = abT
	*(*int32)(unsafe.Add(a, _consts[1])) = abT + ug
	aoG = *(*int32)(unsafe.Add(a, _consts[0]))
	pq = ug
	uh = aoG
h9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eJ-1) <= uint32(pq) {
		goto ia
	}
	aoH = int32(*(*uint8)(unsafe.Add(a, uint32(pq))))
	switch aoH - 10 {
	case 0:
		goto cy
	default:
		z8 = uh
	case 3:
		goto ib
	}
cz:
	pq = pq + 1
	uh = z8
	goto h9
aw:
	*(*int32)(unsafe.Add(a, _consts[5])) = pn - pm
	eo = pk
	iE = pl
	ht = 10
	ef = po
	iF = pp
	iG = 264
	goto ae
cA:
	abS = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abO
	ao = abS
	ap = 350
	aq = abQ
	ar = abR
	as = abP - abS
	goto g
cB:
	an = abK
	ao = z7
	ap = 325
	aq = abM
	ar = abN
	as = abL - z7
	goto g
ic:
	aoF = *(*int32)(unsafe.Add(a, _consts[2]))
	abK = a5
	z7 = aoF
	abL = a8
	abM = a6
	abN = a7
	goto cB
cC:
	an = abG
	ao = z6
	ap = 342
	aq = abI
	ar = abJ
	as = abH - z6
	goto g
id:
	aoE = *(*int32)(unsafe.Add(a, _consts[2]))
	abG = a5
	z6 = aoE
	abH = a8
	abI = a6
	abJ = a7
	goto cC
cD:
	abF = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abB
	ao = abF
	ap = 298
	aq = abD
	ar = abE
	as = abC - abF
	goto g
cE:
	abA = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abw
	ao = abA
	ap = 308
	aq = aby
	ar = abz
	as = abx - abA
	goto g
cF:
	abv = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abr
	ao = abv
	ap = 345
	aq = abt
	ar = abu
	as = abs - abv
	goto g
cG:
	abq = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abm
	ao = abq
	ap = 322
	aq = abo
	ar = abp
	as = abn - abq
	goto g
cH:
	abl = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abh
	ao = abl
	ap = 348
	aq = abj
	ar = abk
	as = abi - abl
	goto g
ax:
	abg = *(*int32)(unsafe.Add(a, _consts[2]))
	an = pg
	ao = abg
	ap = 275
	aq = pi
	ar = pj
	as = ph - abg
	goto g
cI:
	an = abc
	ao = z5
	ap = 276
	aq = abe
	ar = abf
	as = abd - z5
	goto g
cJ:
	an = aa8
	ao = z4
	ap = 324
	aq = aba
	ar = abb
	as = aa9 - z4
	goto g
ay:
	aa7 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = pc
	ao = aa7
	ap = 272
	aq = pe
	ar = pf
	as = pd - aa7
	goto g
cK:
	aa6 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aa2
	ao = aa6
	ap = 273
	aq = aa4
	ar = aa5
	as = aa3 - aa6
	goto g
cL:
	aa1 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaX
	ao = aa1
	ap = 297
	aq = aaZ
	ar = aa0
	as = aaY - aa1
	goto g
cM:
	aaW = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaS
	ao = aaW
	ap = 316
	aq = aaU
	ar = aaV
	as = aaT - aaW
	goto g
cN:
	aaR = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaN
	ao = aaR
	ap = 340
	aq = aaP
	ar = aaQ
	as = aaO - aaR
	goto g
cO:
	aaM = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaI
	ao = aaM
	ap = 305
	aq = aaK
	ar = aaL
	as = aaJ - aaM
	goto g
cP:
	aaH = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaD
	ao = aaH
	ap = 299
	aq = aaF
	ar = aaG
	as = aaE - aaH
	goto g
cQ:
	aaC = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aay
	ao = aaC
	ap = 302
	aq = aaA
	ar = aaB
	as = aaz - aaC
	goto g
cR:
	aax = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aat
	ao = aax
	ap = 321
	aq = aav
	ar = aaw
	as = aau - aax
	goto g
cS:
	aas = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aao
	ao = aas
	ap = 313
	aq = aaq
	ar = aar
	as = aap - aas
	goto g
cT:
	an = aak
	ao = z3
	ap = 326
	aq = aam
	ar = aan
	as = aal - z3
	goto g
cU:
	aaj = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaf
	ao = aaj
	ap = 320
	aq = aah
	ar = aai
	as = aag - aaj
	goto g
z:
	aad = *(*int32)(unsafe.Add(a, _consts[2]))
	aae = 4
	*(*int32)(unsafe.Add(a, _consts[1])) = aad + aae
	an = dG
	ao = aad
	ap = 339
	aq = dH
	ar = dI
	as = aae
	goto g
af:
	aac = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ls
	ao = aac
	ap = 296
	aq = lu
	ar = lv
	as = lt - aac
	goto g
cV:
	an = Z8
	ao = z2
	ap = 288
	aq = aaa
	ar = aab
	as = Z9 - z2
	goto g
az:
	Z7 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = o8
	ao = Z7
	ap = 281
	aq = pa
	ar = pb
	as = o9 - Z7
	goto g
cW:
	Z6 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Z2
	ao = Z6
	ap = 332
	aq = Z4
	ar = Z5
	as = Z3 - Z6
	goto g
cX:
	Z1 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZX
	ao = Z1
	ap = 337
	aq = ZZ
	ar = Z0
	as = ZY - Z1
	goto g
cY:
	ZW = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZS
	ao = ZW
	ap = 317
	aq = ZU
	ar = ZV
	as = ZT - ZW
	goto g
cZ:
	ZR = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZN
	ao = ZR
	ap = 280
	aq = ZP
	ar = ZQ
	as = ZO - ZR
	goto g
c0:
	ZM = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZI
	ao = ZM
	ap = 306
	aq = ZK
	ar = ZL
	as = ZJ - ZM
	goto g
c1:
	ZH = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZD
	ao = ZH
	ap = 333
	aq = ZF
	ar = ZG
	as = ZE - ZH
	goto g
c2:
	ZC = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zy
	ao = ZC
	ap = 319
	aq = ZA
	ar = ZB
	as = Zz - ZC
	goto g
ag:
	Zx = *(*int32)(unsafe.Add(a, _consts[2]))
	an = lo
	ao = Zx
	ap = 323
	aq = lq
	ar = lr
	as = lp - Zx
	goto g
aA:
	Zw = 4
	*(*int32)(unsafe.Add(a, _consts[5])) = Zw
	aoD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aoD + Zw
	ui = o4
	uj = o5
	uk = o6
	ul = o7
	goto aX
c3:
	Zv = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zr
	ao = Zv
	ap = 294
	aq = Zt
	ar = Zu
	as = Zs - Zv
	goto g
c4:
	Zq = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zm
	ao = Zq
	ap = 303
	aq = Zo
	ar = Zp
	as = Zn - Zq
	goto g
c5:
	Zl = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zh
	ao = Zl
	ap = 290
	aq = Zj
	ar = Zk
	as = Zi - Zl
	goto g
c6:
	Zg = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zc
	ao = Zg
	ap = 300
	aq = Ze
	ar = Zf
	as = Zd - Zg
	goto g
c7:
	Zb = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Y7
	ao = Zb
	ap = 334
	aq = Y9
	ar = Za
	as = Y8 - Zb
	goto g
c8:
	Y6 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Y2
	ao = Y6
	ap = 312
	aq = Y4
	ar = Y5
	as = Y3 - Y6
	goto g
c9:
	Y1 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YX
	ao = Y1
	ap = 285
	aq = YZ
	ar = Y0
	as = YY - Y1
	goto g
da:
	YW = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YS
	ao = YW
	ap = 336
	aq = YU
	ar = YV
	as = YT - YW
	goto g
db:
	YR = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YN
	ao = YR
	ap = 315
	aq = YP
	ar = YQ
	as = YO - YR
	goto g
dc:
	YM = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YI
	ao = YM
	ap = 307
	aq = YK
	ar = YL
	as = YJ - YM
	goto g
dd:
	YH = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YD
	ao = YH
	ap = 344
	aq = YF
	ar = YG
	as = YE - YH
	goto g
de:
	an = Yz
	ao = z1
	ap = 353
	aq = YB
	ar = YC
	as = YA - z1
	goto g
df:
	Yy = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Yu
	ao = Yy
	ap = 351
	aq = Yw
	ar = Yx
	as = Yv - Yy
	goto g
dg:
	Yt = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Yp
	ao = Yt
	ap = 346
	aq = Yr
	ar = Ys
	as = Yq - Yt
	goto g
dh:
	Yo = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Yk
	ao = Yo
	ap = 335
	aq = Ym
	ar = Yn
	as = Yl - Yo
	goto g
di:
	an = Yg
	ao = z0
	ap = 352
	aq = Yi
	ar = Yj
	as = Yh - z0
	goto g
dj:
	Yf = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Yb
	ao = Yf
	ap = 349
	aq = Yd
	ar = Ye
	as = Yc - Yf
	goto g
dk:
	Ya = *(*int32)(unsafe.Add(a, _consts[2]))
	an = X6
	ao = Ya
	ap = 343
	aq = X8
	ar = X9
	as = X7 - Ya
	goto g
dl:
	X5 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = X1
	ao = X5
	ap = 283
	aq = X3
	ar = X4
	as = X2 - X5
	goto g
dm:
	X0 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XW
	ao = X0
	ap = 309
	aq = XY
	ar = XZ
	as = XX - X0
	goto g
dn:
	XV = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XR
	ao = XV
	ap = 286
	aq = XT
	ar = XU
	as = XS - XV
	goto g
do:
	XQ = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XM
	ao = XQ
	ap = 274
	aq = XO
	ar = XP
	as = XN - XQ
	goto g
ah:
	XL = *(*int32)(unsafe.Add(a, _consts[2]))
	an = lk
	ao = XL
	ap = 289
	aq = lm
	ar = ln
	as = ll - XL
	goto g
dp:
	XK = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XG
	ao = XK
	ap = 291
	aq = XI
	ar = XJ
	as = XH - XK
	goto g
dq:
	XF = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XB
	ao = XF
	ap = 304
	aq = XD
	ar = XE
	as = XC - XF
	goto g
dr:
	XA = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xw
	ao = XA
	ap = 347
	aq = Xy
	ar = Xz
	as = Xx - XA
	goto g
ds:
	Xv = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xr
	ao = Xv
	ap = 278
	aq = Xt
	ar = Xu
	as = Xs - Xv
	goto g
dt:
	Xq = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xm
	ao = Xq
	ap = 318
	aq = Xo
	ar = Xp
	as = Xn - Xq
	goto g
du:
	Xl = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xh
	ao = Xl
	ap = 314
	aq = Xj
	ar = Xk
	as = Xi - Xl
	goto g
dv:
	Xg = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xc
	ao = Xg
	ap = 284
	aq = Xe
	ar = Xf
	as = Xd - Xg
	goto g
ai:
	Xb = *(*int32)(unsafe.Add(a, _consts[2]))
	an = lg
	ao = Xb
	ap = 295
	aq = li
	ar = lj
	as = lh - Xb
	goto g
dw:
	Xa = *(*int32)(unsafe.Add(a, _consts[2]))
	an = W6
	ao = Xa
	ap = 286
	aq = W8
	ar = W9
	as = W7 - Xa
	goto g
aB:
	aoC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = o1 - aoC
	eo = oZ
	iE = o0
	ht = 0
	ef = o2
	iF = o3
	iG = 265
	goto ae
dx:
	W5 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = W1
	ao = W5
	ap = 279
	aq = W3
	ar = W4
	as = W2 - W5
	goto g
ie:
	*(*int32)(unsafe.Add(a, uint32(hr)+56)) = oR
	if uf != 0 {
		goto ig
	}
	lf = oS
ih:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	m.StepsLeft = c - 1
	aox = Fn6128(m, lf, hr+40, 8)
	a = m.M
	c = m.StepsLeft
	aoy = m.ExcPending
	if aoy != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = aox
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = 4
	aoz = *(*int32)(unsafe.Add(a, _consts[13]))
	if aoz == 0 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	WV = hr + 40
	aej = float64(0)
	WW = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	if WW != 0 {
		goto ij
	}
	WY = lf
	aek = aej
ik:
	if WV != 0 {
		goto il
	}
im:
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(f6))) = aek
	WZ = 261
	if uf == 0 {
		c9 = f6
		cX = oN
		cY = WZ
		cZ = hr
		c0 = oO
		goto v
	}
	W0 = WZ
in:
	m.StepsLeft = c - 1
	Fn4610(m, lf)
	a = m.M
	c = m.StepsLeft
	aoB = m.ExcPending
	if aoB != 0 {
		goto c
	}
	c9 = f6
	cX = oN
	cY = W0
	cZ = hr
	c0 = oO
	goto v
io:
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	c9 = f6
	cX = oN
	cY = 260
	cZ = hr
	c0 = oO
	goto v
aC:
	aot = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = oV - aot
	eo = oT
	iE = oU
	ht = 1
	ef = oW
	iF = oX
	iG = 263
	goto ae
dy:
	an = WO
	ao = zS
	ap = 293
	aq = WQ
	ar = WR
	as = WP - zS
	goto g
dz:
	WN = *(*int32)(unsafe.Add(a, _consts[2]))
	an = WJ
	ao = WN
	ap = 331
	aq = WL
	ar = WM
	as = WK - WN
	goto g
dA:
	WI = *(*int32)(unsafe.Add(a, _consts[2]))
	an = WE
	ao = WI
	ap = 330
	aq = WG
	ar = WH
	as = WF - WI
	goto g
dB:
	WD = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Wz
	ao = WD
	ap = 277
	aq = WB
	ar = WC
	as = WA - WD
	goto g
dC:
	Wy = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Wu
	ao = Wy
	ap = 338
	aq = Ww
	ar = Wx
	as = Wv - Wy
	goto g
dD:
	Wt = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Wp
	ao = Wt
	ap = 287
	aq = Wr
	ar = Ws
	as = Wq - Wt
	goto g
dE:
	Wo = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Wk
	ao = Wo
	ap = 311
	aq = Wm
	ar = Wn
	as = Wl - Wo
	goto g
dF:
	Wj = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Wf
	ao = Wj
	ap = 292
	aq = Wh
	ar = Wi
	as = Wg - Wj
	goto g
bs:
	*(*int32)(unsafe.Add(a, _consts[5])) = zP - zO
	ai = 377
	ak = zQ
	am = zR
	goto f
dG:
	lc = *(*int32)(unsafe.Add(a, _consts[2]))
	V1 = V0 - lc
	*(*int32)(unsafe.Add(a, _consts[5])) = V1
	V2 = 2
	oP = lc + V2
	hs = V1 - V2
	t6 = 0
	if base.B2i32(oP&3 == t6)|base.B2i32(hs == t6) == t6 {
		goto ip
	}
	jZ = oP
	j0 = hs
	oQ = base.B2i32(hs != t6)
aY:
	if oQ == 0 {
		goto dH
	}
	aoq = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	if base.B2i32(95 == aoq)|base.B2i32(uint32(j0) < 4) == 0 {
		goto iq
	}
	V9 = jZ
	zN = j0
ir:
	if zN == 0 {
		goto dH
	}
	ld = V9
	le = zN
aD:
	ue = ld
	Wa = le
is:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aos = int32(*(*uint8)(unsafe.Add(a, uint32(ue))))
	if 95 == aos {
		goto it
	}
	Wb = 1
	Wc = Wa - Wb
	if Wc != 0 {
		ue = ue + Wb
		Wa = Wc
		goto is
	}
dH:
	uf = 0
iu:
	oR = hs
	oS = oP
iv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if oR == 0 {
		goto io
	}
	Wd = int32(*(*uint8)(unsafe.Add(a, uint32(oS))))
	if base.B2i32(Wd != 95)&base.B2i32(Wd != 48) != 0 {
		goto ie
	}
	We = 1
	oR = oR - We
	oS = oS + We
	goto iv
aZ:
	an7 = *(*int32)(unsafe.Add(a, _consts[2]))
	zB = k9 - an7
	*(*int32)(unsafe.Add(a, _consts[5])) = zB
	if uint32(zB) < 3 {
		zC = k9
		goto dI
	}
	oL = *(*int32)(unsafe.Add(a, _consts[12]))
	if oL == 0 {
		zC = k9
		goto dI
	}
	an8 = int32(*(*uint8)(unsafe.Add(a, uint32(oL)+4)))
	if an8&64 != 0 {
		goto dJ
	}
	an9 = *(*int32)(unsafe.Add(a, uint32(oL)))
	VV = an9 - 1
	*(*int32)(unsafe.Add(a, uint32(oL))) = VV
	if VV != 0 {
		goto dJ
	}
	m.StepsLeft = c - 1
	Fn4610(m, oL)
	a = m.M
	c = m.StepsLeft
	aoa = m.ExcPending
	if aoa != 0 {
		goto c
	}
dJ:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	aob = *(*int32)(unsafe.Add(a, _consts[1]))
	zC = aob
dI:
	VW = *(*int32)(unsafe.Add(a, _consts[4]))
	jY = zC
dK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(VW) <= uint32(jY) {
		zD = jY
		zE = jY
		goto iw
	}
	lb = jY + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = lb
	aoc = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	if aoc != 42 {
		jY = lb
		goto dK
	}
	aod = int32(*(*uint8)(unsafe.Add(a, uint32(lb))))
	if aod != 47 {
		jY = lb
		goto dK
	}
	zD = lb
	zE = lb
iw:
	if uint32(zD) < uint32(VW) {
		goto ix
	}
	aoe = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(iD)+16)) = aoe
	aof = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	aog = Fn2795(m, aof, 0, 8513534, iD+16)
	a = m.M
	c = m.StepsLeft
	aoh = m.ExcPending
	if aoh != 0 {
		goto c
	}
	if k8 != 0 {
		eL = iD
		eM = la
		goto E
	}
	aoi = *(*int32)(unsafe.Add(a, _consts[1]))
	zF = aoi
iy:
	zG = *(*int32)(unsafe.Add(a, _consts[2]))
	VY = zF - zG
	*(*int32)(unsafe.Add(a, _consts[5])) = VY
	aoj = *(*int32)(unsafe.Add(a, _consts[0]))
	oM = zG
	t5 = aoj
iz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(oM) < uint32(zF) {
		goto iA
	}
	if uint32(zB) < 3 {
		uX = oA
		pG = k8
		uY = zE
		uZ = oB
		u0 = oC
		pH = iD
		u1 = oD
		u2 = oE
		u3 = oF
		u4 = oG
		u5 = oH
		pI = la
		u6 = oI
		u7 = oJ
		u8 = oK
		vs = pL
		goto aV
	}
	abV = oA
	z9 = k8
	abW = zE
	abX = oB
	abY = zG
	lw = VY
	abZ = oC
	Aa = iD
	ab0 = oD
	ab1 = oE
	ab2 = oF
	ab3 = oG
	ab4 = oH
	Ab = la
	ab5 = oI
	ab6 = oJ
	ab7 = oK
	ael = pL
	goto cx
S:
	f5 = iB - dx
	*(*int32)(unsafe.Add(a, _consts[5])) = f5
	*(*int32)(unsafe.Add(a, uint32(fq)+40)) = f5
	tV = 0
	if base.B2i32(dx&3 == tV)|base.B2i32(f5 == tV) == tV {
		goto iB
	}
	jW = dx
	jX = f5
	oy = base.B2i32(f5 != tV)
a0:
	if oy == 0 {
		goto dL
	}
	anY = int32(*(*uint8)(unsafe.Add(a, uint32(jW))))
	if base.B2i32(95 == anY)|base.B2i32(uint32(jX) < 4) == 0 {
		goto iC
	}
	VO = jW
	zy = jX
iD:
	if zy == 0 {
		goto dL
	}
	k6 = VO
	k7 = zy
aE:
	t3 = k6
	VP = k7
iE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an0 = int32(*(*uint8)(unsafe.Add(a, uint32(t3))))
	if 95 == an0 {
		goto iF
	}
	VQ = 1
	VR = VP - VQ
	if VR != 0 {
		t3 = t3 + VQ
		VP = VR
		goto iE
	}
dL:
	VS = 0
iG:
	if VS != 0 {
		goto iH
	}
	m.StepsLeft = c - 1
	aqp = Fn92(m, dx, fq+56)
	a = m.M
	c = m.StepsLeft
	an6 = m.ExcPending
	if an6 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(fp))) = aqp
iI:
	c9 = fp
	cX = iA
	cY = 261
	cZ = fq
	c0 = iC
	goto v
iJ:
	anT = *(*int32)(unsafe.Add(a, _consts[2]))
	fp = gy
	iA = cW
	dx = anT
	fq = cr
	iB = cq
	iC = cs
	goto S
aj:
	VF = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = VF
	anS = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = anS + VF
	ai = 409
	ak = k4
	am = k5
	goto f
dM:
	VE = *(*int32)(unsafe.Add(a, _consts[2]))
	an = VA
	ao = VE
	ap = 354
	aq = VC
	ar = VD
	as = VB - VE
	goto g
dN:
	if uint32(by) <= 72 {
		goto iK
	}
	if uint32(by) <= 84 {
		goto iL
	}
	if uint32(by) <= 90 {
		goto iM
	}
	if uint32(by) <= 93 {
		goto iN
	}
	if 95 < uint32(by) {
		Yk = a5
		Yl = a8
		Ym = a6
		Yn = a7
		goto dh
	}
	if by == 94 {
		o4 = zr
		o5 = a5
		o6 = a6
		o7 = a7
		goto aA
	}
	VA = a5
	VB = a8
	VC = a6
	VD = a7
	goto dM
iO:
	if uint32(v) <= 36 {
		goto iP
	}
	if uint32(v) <= 42 {
		goto iQ
	}
	if uint32(v) <= 45 {
		goto iR
	}
	switch v - 46 {
	case 0:
		ZS = r
		ZT = cp
		ZU = n
		ZV = o
		goto cY
	default:
		ZX = r
		ZY = cp
		ZZ = n
		Z0 = o
		goto cX
	case 2:
		Z2 = r
		Z3 = cp
		Z4 = n
		Z5 = o
		goto cW
	}
dO:
	if uint32(dw) <= 12 {
		goto iS
	}
	if uint32(dw) <= 18 {
		goto iT
	}
	if uint32(dw) <= 21 {
		goto iU
	}
	switch dw - 22 {
	case 0:
		Xh = cW
		Xi = cq
		Xj = cr
		Xk = cs
		goto du
	default:
		Xm = cW
		Xn = cq
		Xo = cr
		Xp = cs
		goto dt
	case 2:
		WJ = cW
		WK = cq
		WL = cr
		WM = cs
		goto dz
	}
e:
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cp
	if 48 < uint32(v) {
		zr = V
		a5 = r
		a8 = cp
		by = v
		a6 = n
		a7 = o
		goto dN
	}
	if 24 < uint32(v) {
		goto iO
	}
	gy = V
	cW = r
	cq = cp
	Vq = W
	dw = v
	Vr = X
	cr = n
	Vs = Y
	Vt = Z
	Vu = aa
	Vv = ab
	Vw = ac
	cs = o
	Vx = ad
	Vy = ae
	Vz = af
	vq = ag
	goto dO
iV:
	jM = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = jM
	*(*int32)(unsafe.Add(a, _consts[1])) = jM
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(fL) <= 34 {
		goto iW
	}
	if uint32(fL) <= 45 {
		goto iX
	}
	if uint32(fL) < 48 {
		goto aF
	}
	if fL != 61 {
		pB = b
		pC = jM
		pD = d
		pE = f
		goto au
	}
	U7 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = U7
	*(*int32)(unsafe.Add(a, _consts[1])) = b + U7
	ai = 362
	ak = d
	am = f
	goto f
T:
	c9 = F
	cX = g
	cY = 268
	cZ = d
	c0 = f
	goto v
dP:
	y0 = UK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = y0
	*(*int32)(unsafe.Add(a, _consts[5])) = y0 - b
	amX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y1 = base.B2i32(amX != 39)
	jK = y0
dQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(jK) < uint32(bW) {
		goto iY
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = bW - b
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	goto T
iZ:
	UK = b
	goto dP
d:
	UJ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[1])) = UJ
	gy = F
	cW = g
	cq = UJ
	Vq = y
	dw = z
	Vr = dy
	cr = d
	Vs = A
	Vt = cT
	Vu = B
	Vv = C
	Vw = D
	cs = f
	Vx = c1
	Vy = dp
	Vz = dg
	vq = do
	goto dO
i0:
	eF = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = eF
	*(*int32)(unsafe.Add(a, _consts[1])) = eF
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(cP) <= 83 {
		goto i1
	}
	if uint32(cP) <= 102 {
		goto i2
	}
	if uint32(cP) <= 111 {
		goto i3
	}
	if uint32(cP) <= 115 {
		goto i4
	}
	if base.B2i32(cP == 116)|base.B2i32(119 <= uint32(cP)) != 0 {
		eN = eF
		eO = d
		eP = f
		goto D
	}
L:
	eG = 0
	aK = b
	yL = 6
	Tj = cP
	yM = 5
i5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	te = Tj & 255
	if base.B2i32(te != 9)&base.B2i32(te != 32) == 0 {
		goto i6
	}
	switch te - 65 {
	case 0:
		goto dR
	case 1:
		goto dS
	case 2, 4, 6, 7, 9, 10, 11, 12, 13, 15, 16, 19:
		goto a1
	case 3:
		goto dT
	case 5:
		goto dU
	case 8:
		goto dV
	case 14:
		goto dW
	case 17:
		goto dX
	case 18:
		goto dY
	case 20:
		goto dZ
	case 21:
		goto d0
	default:
	}
	switch te - 97 {
	case 0:
		goto dR
	case 1:
		goto dS
	default:
	case 3:
		goto dT
	case 5:
		goto dU
	case 8:
		goto dV
	case 14:
		goto dW
	case 17:
		goto dX
	case 18:
		goto dY
	case 20:
		goto dZ
	case 21:
		goto d0
	}
a1:
	y = U
	z = 1
	A = p
	B = T
	C = s
	D = q
	goto d
i7:
	Th = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Th
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Th
	alV = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c - 1
	alW = Fn377(m, alV)
	a = m.M
	c = m.StepsLeft
	alX = m.ExcPending
	if alX != 0 {
		goto c
	}
	if alW != 0 {
		goto i8
	}
	Ti = 0
i9:
	if Ti != 0 {
		eL = d
		eM = f
		goto E
	}
	alY = *(*int32)(unsafe.Add(a, _consts[2]))
	alZ = int32(*(*int8)(unsafe.Add(a, uint32(alY))))
	ai = alZ
	ak = d
	am = f
	goto f
ja:
	Td = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Td
	Te = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Te != 42 {
		goto jb
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	alU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if alU != 61 {
		goto jc
	}
	Tg = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Tg
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tg
	ai = 407
	ak = d
	am = f
	goto f
jd:
	S9 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = S9
	Ta = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Ta != 43 {
		goto je
	}
	Tc = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Tc
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tc
	ai = 379
	ak = d
	am = f
	goto f
jf:
	S8 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = S8
	b0 = b
	ci = d
	cj = S8
	ck = f
	goto r
jg:
	yK = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yK
	td = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(td) <= 60 {
		goto jh
	}
	if td != 61 {
		goto ji
	}
	S7 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = S7
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S7
	ai = 357
	ak = d
	am = f
	goto f
d1:
	S0 = yG + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = S0
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(yG)+1)))
	if uint32(tb) <= 44 {
		goto jj
	}
	if tb == 45 {
		goto d2
	}
	if 10 <= uint32((tb-48)&255) {
		y = U
		z = ta
		A = s6
		B = s7
		C = s8
		D = s9
		goto d
	}
	S1 = 1
jk:
	yH = S1
	oj = S0
	S2 = ta
	S3 = s6
d3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if yH == 0 {
		goto jl
	}
	kR = oj + 1
jm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = kR
	*(*int32)(unsafe.Add(a, _consts[1])) = kR
	tc = kR + 1
	if uint32(a3) <= uint32(tc) {
		h = bz
		i = d
		goto b
	}
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	if uint32(yJ) < 48 {
		fp = F
		iA = g
		dx = b
		fq = d
		iB = kR
		iC = f
		goto S
	}
	if uint32(yJ) < 58 {
		kR = tc
		goto jm
	}
	S4 = tc - 1
	if yJ != 95 {
		goto jn
	}
	yH = 0
	oj = S4
	S2 = 5
	S3 = tc
	goto d3
d4:
	yF = SY
	fK = SV
	s3 = SW
	gs = SX
d5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if yF == 0 {
		goto jo
	}
	if uint32(gs) <= 69 {
		goto jp
	}
	if uint32(gs) <= 95 {
		goto jq
	}
	if gs == 101 {
		goto d6
	}
	fp = F
	iA = g
	dx = b
	fq = d
	iB = fK
	iC = f
	goto S
jr:
	kQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kQ
	*(*int32)(unsafe.Add(a, _consts[1])) = kQ
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(s2) <= 47 {
		goto js
	}
	if 58 <= uint32(s2) {
		goto jt
	}
	SV = p
	SW = kQ
	yE = s
	SX = q
	SY = 0
	goto d4
ju:
	SP = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = SP
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(sZ) <= 46 {
		goto jv
	}
	if sZ == 47 {
		goto jw
	}
	if sZ == 61 {
		goto jx
	}
	b0 = b
	ci = d
	cj = b + 1
	ck = f
	goto r
d7:
	iy = SK
	yA = SM
	yB = b
	fJ = SL
d8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if yA == 0 {
		goto jy
	}
	alL = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[16]))))
	if alL&64 != 0 {
		goto jz
	}
	if uint32(fJ) <= 69 {
		goto jA
	}
	if uint32(fJ) <= 95 {
		goto jB
	}
	if fJ == 101 {
		goto d9
	}
ea:
	gz = F
	un = g
	eK = b
	acI = iy
	f7 = d
	uo = f
	goto cn
jC:
	kM = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kM
	*(*int32)(unsafe.Add(a, _consts[1])) = kM
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(eE) <= 88 {
		goto jD
	}
	if 110 < uint32(eE) {
		goto jE
	}
	if eE != 98 {
		goto a2
	}
jF:
	yr = kM
	SE = 3
jG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ys = yr + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ys
	if uint32(a3) <= uint32(yr+2) {
		h = bz
		i = d
		goto b
	}
	alF = int32(*(*uint8)(unsafe.Add(a, uint32(ys))))
	if uint32((alF-50)&255) < 254 {
		y = U
		z = SE
		A = p
		B = T
		C = eE
		D = q
		goto d
	}
	yt = ys
jH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kN = yt + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kN
	*(*int32)(unsafe.Add(a, _consts[1])) = kN
	if uint32(a3) <= uint32(yt+2) {
		h = bz
		i = d
		goto b
	}
	SF = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	if 253 < uint32((SF-50)&255) {
		yt = kN
		goto jH
	}
	if SF == 95 {
		yr = kN
		SE = 14
		goto jG
	}
	iI = F
	uK = g
	AQ = kN
	hu = d
	uL = f
	aeq = do
	goto cj
jI:
	SC = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = SC
	alE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if alE != 58 {
		b0 = b
		ci = d
		cj = SC
		ck = f
		goto r
	}
	SD = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = SD
	*(*int32)(unsafe.Add(a, _consts[1])) = b + SD
	ai = 402
	ak = d
	am = f
	goto f
eb:
	sR = sQ + 3
	jD = sQ + 1
	xS = sQ + 2
jJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jD
	if uint32(a3) <= uint32(jD+2) {
		h = bz
		i = d
		goto b
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if 39 < uint32(fH) {
		goto jK
	}
	if uint32(fH) <= 32 {
		goto jL
	}
	if fH == 34 {
		goto jM
	}
	if fH != 39 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	RQ = jD + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RQ
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(RQ))))
	if base.B2i32(xU == 39)|base.B2i32(uint32((xU-48)&255) < 10) != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	kK = sR
	oc = xU
jN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xV = oc & 255
	if uint32(xV) <= 90 {
		goto jO
	}
	RT = oc & 255
	if uint32(RT) <= 96 {
		goto jP
	}
	if 122 < base.I32_extend8_s(oc) {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
ec:
	*(*int32)(unsafe.Add(a, _consts[1])) = kK
	if uint32(a3) <= uint32(kK+3) {
		h = bz
		i = d
		goto b
	}
	akB = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kK = kK + 1
	oc = akB
	goto jN
jQ:
	RP = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RP
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RP
	ai = 376
	ak = d
	am = f
	goto f
jR:
	RO = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RO
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RO
	ai = 365
	ak = d
	am = f
	goto f
ed:
	*(*int32)(unsafe.Add(a, _consts[5])) = RN - b
	ai = 371
	ak = d
	am = f
	goto f
jS:
	sO = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = sO
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(sP) < 60 {
		b0 = b
		ci = d
		cj = sO
		ck = f
		goto r
	}
	if sP != 60 {
		goto jT
	}
	ob = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = ob
	*(*int32)(unsafe.Add(a, _consts[1])) = ob
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(xR) < 60 {
		zO = b
		zP = ob
		zQ = d
		zR = f
		goto bs
	}
	if xR == 60 {
		sQ = ob
		c6 = U
		c7 = 7
		c8 = sO
		goto eb
	}
	if uint32(xR) < 62 {
		goto jR
	}
	zO = b
	zP = ob
	zQ = d
	zR = f
	goto bs
jU:
	xP = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xP
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(xQ) < 61 {
		b0 = b
		ci = d
		cj = xP
		ck = f
		goto r
	}
	if xQ != 61 {
		goto jV
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akz != 61 {
		goto jW
	}
	RL = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RL
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RL
	ai = 372
	ak = d
	am = f
	goto f
jX:
	xN = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xN
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(xO) < 61 {
		b0 = b
		ci = d
		cj = xN
		ck = f
		goto r
	}
	if xO != 61 {
		goto jY
	}
	RI = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = RI
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RI
	ai = 375
	ak = d
	am = f
	goto f
jZ:
	Rx = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Rx
	*(*int32)(unsafe.Add(a, _consts[1])) = Rx
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(sM) <= 61 {
		goto j0
	}
	if sM != 62 {
		goto j1
	}
	RA = 2
	RB = b + RA
	*(*int32)(unsafe.Add(a, _consts[1])) = RB
	akt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch akt - 10 {
	case 0:
		RE = RA
		goto ee
	default:
		sN = RB
	case 3:
		goto j2
	}
ef:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = sN - b
	akw = int32(*(*uint8)(unsafe.Add(a, uint32(sN-1))))
	if akw != 62 {
		goto j3
	}
j4:
	if g != 0 {
		goto j5
	}
	RH = 396
j6:
	ai = RH
	ak = d
	am = f
	goto f
i:
	akq = *(*int32)(unsafe.Add(a, _consts[4]))
	Ru = akq + 32
	sK = aw
	sL = ax
j7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Rv = sK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Rv
	if uint32(Ru) <= uint32(sK+2) {
		h = bz
		i = d
		goto b
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(Rv))))
	if uint32(oa) <= 95 {
		goto j8
	}
	Rw = oa - 96
	if 31 < uint32(Rw) {
		goto bt
	}
	if int32(1)<<(uint(Rw)%32)&-134217727 != 0 {
		V = F
		r = g
		W = av
		v = sL
		X = dy
		n = d
		Y = p
		Z = cT
		aa = T
		ab = s
		ac = q
		o = f
		ad = c1
		ae = dp
		af = dg
		ag = do
		goto e
	}
bt:
	fG = sK + 2
j9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = fG
	*(*int32)(unsafe.Add(a, _consts[1])) = fG
	if uint32(Ru) <= uint32(fG+1) {
		h = bz
		i = d
		goto b
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if uint32(ix) <= 92 {
		goto ka
	}
	if uint32(ix) <= 96 {
		goto kb
	}
	if 123 <= base.I32_extend8_s(ix) {
		oZ = F
		o0 = g
		o1 = fG
		o2 = d
		o3 = f
		goto aB
	}
bu:
	fG = fG + 1
	goto j9
eg:
	xK = Rq
	xL = Rs
	sJ = Rr
eh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if xL == 0 {
		goto kc
	}
	ako = int32(*(*int8)(unsafe.Add(a, uint32(sJ)+uint32(_consts[16]))))
	if ako < 0 {
		goto kd
	}
	Rt = *(*int32)(unsafe.Add(a, _consts[1]))
	if sJ != 92 {
		ack = F
		acl = g
		acm = Rt
		acn = d
		aco = f
		goto cu
	}
	aw = Rt
	av = sJ
	ax = 4
	goto i
y:
	Rq = dm
	Rr = dn
	Rs = 0
	goto eg
h:
	dm = at
	dn = au
	goto y
a:
	Rq = b
	Rr = e
	Rs = 1
	goto eg
ke:
	Q4 = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Q4
	*(*int32)(unsafe.Add(a, _consts[1])) = Q4
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(dl) <= 83 {
		goto kf
	}
	if 110 < uint32(dl) {
		goto kg
	}
	if dl == 98 {
		goto ei
	}
	if dl != 110 {
		e = dl
		goto a
	}
kh:
	Q5 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Q5
	*(*int32)(unsafe.Add(a, _consts[1])) = Q5
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if sG&223 != 68 {
		e = sG
		goto a
	}
	n6 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = n6
	*(*int32)(unsafe.Add(a, _consts[1])) = n6
	Q6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aki = int32(*(*int8)(unsafe.Add(a, uint32(Q6)+uint32(_consts[16]))))
	if aki < 0 {
		at = n6
		au = sG
		goto h
	}
	if Q6 != 92 {
		W1 = g
		W2 = n6
		W3 = d
		W4 = f
		goto dx
	}
	aw = n6
	av = sG
	ax = 17
	goto i
ki:
	xJ = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = xJ
	*(*int32)(unsafe.Add(a, _consts[1])) = xJ
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(ed) <= 59 {
		goto kj
	}
	if uint32(ed) <= 82 {
		goto kk
	}
	if ed != 114 {
		e = ed
		goto a
	}
kl:
	QW = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = QW
	*(*int32)(unsafe.Add(a, _consts[1])) = QW
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if QX&223 != 69 {
		e = QX
		goto a
	}
	QY = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = QY
	*(*int32)(unsafe.Add(a, _consts[1])) = QY
	QZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QZ&223 != 65 {
		e = QZ
		goto a
	}
	Q0 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Q0
	*(*int32)(unsafe.Add(a, _consts[1])) = Q0
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sF&223 != 75 {
		e = sF
		goto a
	}
	n5 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n5
	*(*int32)(unsafe.Add(a, _consts[1])) = n5
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akg = int32(*(*int8)(unsafe.Add(a, uint32(Q1)+uint32(_consts[16]))))
	if akg < 0 {
		at = n5
		au = sF
		goto h
	}
	if Q1 != 92 {
		YI = g
		YJ = n5
		YK = d
		YL = f
		goto dc
	}
	aw = n5
	av = sF
	ax = 35
	goto i
km:
	Qi = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Qi
	*(*int32)(unsafe.Add(a, _consts[1])) = Qi
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(fF) <= 79 {
		goto kn
	}
	if 107 < uint32(fF) {
		goto ko
	}
	if fF != 97 {
		e = fF
		goto a
	}
kp:
	Qj = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Qj
	*(*int32)(unsafe.Add(a, _consts[1])) = Qj
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 84 < uint32(eD) {
		goto kq
	}
	if 76 < uint32(eD) {
		goto kr
	}
	if eD != 76 {
		e = eD
		goto a
	}
ks:
	Qk = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Qk
	*(*int32)(unsafe.Add(a, _consts[1])) = Qk
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Ql&223 != 76 {
		e = Ql
		goto a
	}
	Qm = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Qm
	*(*int32)(unsafe.Add(a, _consts[1])) = Qm
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qn&223 != 65 {
		e = Qn
		goto a
	}
	Qo = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Qo
	*(*int32)(unsafe.Add(a, _consts[1])) = Qo
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qp&223 != 66 {
		e = Qp
		goto a
	}
	Qq = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Qq
	*(*int32)(unsafe.Add(a, _consts[1])) = Qq
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Qr&223 != 76 {
		e = Qr
		goto a
	}
	Qs = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Qs
	*(*int32)(unsafe.Add(a, _consts[1])) = Qs
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if sy&223 != 69 {
		e = sy
		goto a
	}
	nY = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = nY
	*(*int32)(unsafe.Add(a, _consts[1])) = nY
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aj8 = int32(*(*int8)(unsafe.Add(a, uint32(Qt)+uint32(_consts[16]))))
	if aj8 < 0 {
		at = nY
		au = sy
		goto h
	}
	if Qt != 92 {
		abr = g
		abs = nY
		abt = d
		abu = f
		goto cF
	}
	aw = nY
	av = sy
	ax = 69
	goto i
kt:
	PX = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = PX
	*(*int32)(unsafe.Add(a, _consts[1])) = PX
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(ec) <= 79 {
		goto ku
	}
	if 104 < uint32(ec) {
		goto kv
	}
	if ec != 101 {
		e = ec
		goto a
	}
kw:
	PY = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = PY
	*(*int32)(unsafe.Add(a, _consts[1])) = PY
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 70 < uint32(iw) {
		goto kx
	}
	switch iw - 67 {
	case 0:
		goto ej
	default:
		e = iw
		goto a
	case 3:
		goto ek
	}
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = aM
	zr = aN
	a5 = aO
	a8 = aM
	by = aP
	a6 = aQ
	a7 = aR
	goto dN
ky:
	Nh = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Nh
	*(*int32)(unsafe.Add(a, _consts[1])) = Nh
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch g3 - 76 {
	case 0:
		goto el
	case 1:
		goto em
	case 2:
		goto en
	default:
	}
	switch g3 - 108 {
	case 0:
		goto el
	case 1:
		goto em
	case 2:
		goto en
	default:
	}
	switch g3 - 86 {
	case 0:
		goto eo
	case 1:
		e = g3
		goto a
	case 2:
		goto ep
	default:
	}
	switch g3 - 118 {
	case 0:
		goto eo
	case 1:
		e = g3
		goto a
	case 2:
		goto ep
	default:
	}
	if base.B2i32(g3 != 67)&base.B2i32(g3 != 99) != 0 {
		e = g3
		goto a
	}
	Ni = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Ni
	*(*int32)(unsafe.Add(a, _consts[1])) = Ni
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nj&223 != 72 {
		e = Nj
		goto a
	}
	Nk = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nk
	*(*int32)(unsafe.Add(a, _consts[1])) = Nk
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rS&223 != 79 {
		e = rS
		goto a
	}
	ns = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = ns
	*(*int32)(unsafe.Add(a, _consts[1])) = ns
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ajC = int32(*(*int8)(unsafe.Add(a, uint32(Nl)+uint32(_consts[16]))))
	if ajC < 0 {
		at = ns
		au = rS
		goto h
	}
	if Nl != 92 {
		XG = g
		XH = ns
		XI = d
		XJ = f
		goto dp
	}
	aw = ns
	av = rS
	ax = 28
	goto i
kz:
	MP = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = MP
	*(*int32)(unsafe.Add(a, _consts[1])) = MP
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(dB) <= 85 {
		goto kA
	}
	if 110 < uint32(dB) {
		goto kB
	}
	if dB == 105 {
		goto eq
	}
	if dB != 110 {
		e = dB
		goto a
	}
kC:
	no = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = no
	*(*int32)(unsafe.Add(a, _consts[1])) = no
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ajy = int32(*(*int8)(unsafe.Add(a, uint32(MQ)+uint32(_consts[16]))))
	if ajy < 0 {
		at = no
		au = dB
		goto h
	}
	if MQ != 92 {
		Wk = g
		Wl = no
		Wm = d
		Wn = f
		goto dE
	}
	aw = no
	av = dB
	ax = 10
	goto i
kD:
	MC = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = MC
	*(*int32)(unsafe.Add(a, _consts[1])) = MC
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h8) <= 79 {
		goto kE
	}
	if 108 < uint32(h8) {
		goto kF
	}
	if h8 != 108 {
		e = h8
		goto a
	}
kG:
	MD = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = MD
	*(*int32)(unsafe.Add(a, _consts[1])) = MD
	ME = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ME&223 != 79 {
		e = ME
		goto a
	}
	MF = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = MF
	*(*int32)(unsafe.Add(a, _consts[1])) = MF
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if MG&223 != 66 {
		e = MG
		goto a
	}
	MH = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = MH
	*(*int32)(unsafe.Add(a, _consts[1])) = MH
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if MI&223 != 65 {
		e = MI
		goto a
	}
	MJ = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = MJ
	*(*int32)(unsafe.Add(a, _consts[1])) = MJ
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if rN&223 != 76 {
		e = rN
		goto a
	}
	nm = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = nm
	*(*int32)(unsafe.Add(a, _consts[1])) = nm
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ajw = int32(*(*int8)(unsafe.Add(a, uint32(MK)+uint32(_consts[16]))))
	if ajw < 0 {
		at = nm
		au = rN
		goto h
	}
	if MK != 92 {
		aaf = g
		aag = nm
		aah = d
		aai = f
		goto cU
	}
	aw = nm
	av = rN
	ax = 54
	goto i
kH:
	Lj = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Lj
	*(*int32)(unsafe.Add(a, _consts[1])) = Lj
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(dA) <= 83 {
		goto kI
	}
	if 109 < uint32(dA) {
		goto kJ
	}
	if dA == 102 {
		goto er
	}
	if dA != 109 {
		e = dA
		goto a
	}
kK:
	Lk = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Lk
	*(*int32)(unsafe.Add(a, _consts[1])) = Lk
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ll&223 != 80 {
		e = Ll
		goto a
	}
	Lm = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Lm
	*(*int32)(unsafe.Add(a, _consts[1])) = Lm
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Ln&223 != 76 {
		e = Ln
		goto a
	}
	Lo = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Lo
	*(*int32)(unsafe.Add(a, _consts[1])) = Lo
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Lp&223 != 69 {
		e = Lp
		goto a
	}
	Lq = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Lq
	*(*int32)(unsafe.Add(a, _consts[1])) = Lq
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Lr&223 != 77 {
		e = Lr
		goto a
	}
	Ls = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Ls
	*(*int32)(unsafe.Add(a, _consts[1])) = Ls
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Lt&223 != 69 {
		e = Lt
		goto a
	}
	Lu = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Lu
	*(*int32)(unsafe.Add(a, _consts[1])) = Lu
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Lv&223 != 78 {
		e = Lv
		goto a
	}
	Lw = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Lw
	*(*int32)(unsafe.Add(a, _consts[1])) = Lw
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Lx&223 != 84 {
		e = Lx
		goto a
	}
	Ly = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Ly
	*(*int32)(unsafe.Add(a, _consts[1])) = Ly
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if rH&223 != 83 {
		e = rH
		goto a
	}
	nf = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = nf
	*(*int32)(unsafe.Add(a, _consts[1])) = nf
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ajp = int32(*(*int8)(unsafe.Add(a, uint32(Lz)+uint32(_consts[16]))))
	if ajp < 0 {
		at = nf
		au = rH
		goto h
	}
	if Lz == 92 {
		goto kL
	}
	acf = g
	acg = nf
	ach = d
	aci = f
	goto cv
kM:
	KZ = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = KZ
	*(*int32)(unsafe.Add(a, _consts[1])) = KZ
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h4) <= 69 {
		goto kN
	}
	if 97 < uint32(h4) {
		goto kO
	}
	if h4 != 97 {
		e = h4
		goto a
	}
kP:
	K0 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = K0
	*(*int32)(unsafe.Add(a, _consts[1])) = K0
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if K1&223 != 77 {
		e = K1
		goto a
	}
	K2 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = K2
	*(*int32)(unsafe.Add(a, _consts[1])) = K2
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if K3&223 != 69 {
		e = K3
		goto a
	}
	K4 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = K4
	*(*int32)(unsafe.Add(a, _consts[1])) = K4
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if K5&223 != 83 {
		e = K5
		goto a
	}
	K6 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = K6
	*(*int32)(unsafe.Add(a, _consts[1])) = K6
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if K7&223 != 80 {
		e = K7
		goto a
	}
	K8 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = K8
	*(*int32)(unsafe.Add(a, _consts[1])) = K8
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if K9&223 != 65 {
		e = K9
		goto a
	}
	La = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = La
	*(*int32)(unsafe.Add(a, _consts[1])) = La
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Lb&223 != 67 {
		e = Lb
		goto a
	}
	Lc = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Lc
	*(*int32)(unsafe.Add(a, _consts[1])) = Lc
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if xj&223 != 69 {
		e = xj
		goto a
	}
	nb = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = nb
	*(*int32)(unsafe.Add(a, _consts[1])) = nb
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajn = int32(*(*int8)(unsafe.Add(a, uint32(Ld)+uint32(_consts[16]))))
	if 0 <= ajn {
		goto kQ
	}
	dm = nb
	dn = xj
	goto y
kR:
	Ku = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Ku
	*(*int32)(unsafe.Add(a, _consts[1])) = Ku
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h3) <= 85 {
		goto kS
	}
	if 114 < uint32(h3) {
		goto kT
	}
	if h3 != 114 {
		e = h3
		goto a
	}
kU:
	Kv = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Kv
	*(*int32)(unsafe.Add(a, _consts[1])) = Kv
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(gY) <= 79 {
		goto kV
	}
	if 105 < uint32(gY) {
		goto kW
	}
	if gY != 105 {
		e = gY
		goto a
	}
kX:
	Kw = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Kw
	*(*int32)(unsafe.Add(a, _consts[1])) = Kw
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 86 < uint32(gZ) {
		goto kY
	}
	if gZ == 78 {
		goto es
	}
	if gZ == 86 {
		goto et
	}
	e = gZ
	goto a
kZ:
	Kd = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Kd
	*(*int32)(unsafe.Add(a, _consts[1])) = Kd
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h2) <= 87 {
		goto k0
	}
	if 116 < uint32(h2) {
		goto k1
	}
	if h2 != 116 {
		e = h2
		goto a
	}
k2:
	Ke = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Ke
	*(*int32)(unsafe.Add(a, _consts[1])) = Ke
	Kf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Kf&223 != 65 {
		e = Kf
		goto a
	}
	Kg = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Kg
	*(*int32)(unsafe.Add(a, _consts[1])) = Kg
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Kh&223 != 84 {
		e = Kh
		goto a
	}
	Ki = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ki
	*(*int32)(unsafe.Add(a, _consts[1])) = Ki
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Kj&223 != 73 {
		e = Kj
		goto a
	}
	Kk = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Kk
	*(*int32)(unsafe.Add(a, _consts[1])) = Kk
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if rw&223 != 67 {
		e = rw
		goto a
	}
	m8 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = m8
	*(*int32)(unsafe.Add(a, _consts[1])) = m8
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ai5 = int32(*(*int8)(unsafe.Add(a, uint32(Kl)+uint32(_consts[16]))))
	if ai5 < 0 {
		at = m8
		au = rw
		goto h
	}
	if Kl != 92 {
		aat = g
		aau = m8
		aav = d
		aaw = f
		goto cR
	}
	aw = m8
	av = rw
	ax = 57
	goto i
k3:
	J0 = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = J0
	*(*int32)(unsafe.Add(a, _consts[1])) = J0
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(gX) <= 82 {
		goto k4
	}
	if 104 < uint32(gX) {
		goto k5
	}
	if gX != 104 {
		e = gX
		goto a
	}
k6:
	J1 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = J1
	*(*int32)(unsafe.Add(a, _consts[1])) = J1
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if J2&223 != 82 {
		e = J2
		goto a
	}
	J3 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = J3
	*(*int32)(unsafe.Add(a, _consts[1])) = J3
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if J4&223 != 79 {
		e = J4
		goto a
	}
	J5 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = J5
	*(*int32)(unsafe.Add(a, _consts[1])) = J5
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ru&223 != 87 {
		e = ru
		goto a
	}
	m5 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = m5
	*(*int32)(unsafe.Add(a, _consts[1])) = m5
	J6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ai2 = int32(*(*int8)(unsafe.Add(a, uint32(J6)+uint32(_consts[16]))))
	if ai2 < 0 {
		at = m5
		au = ru
		goto h
	}
	if J6 != 92 {
		ZS = g
		ZT = m5
		ZU = d
		ZV = f
		goto cY
	}
	aw = m5
	av = ru
	ax = 46
	goto i
k7:
	JR = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = JR
	*(*int32)(unsafe.Add(a, _consts[1])) = JR
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(gW) <= 83 {
		goto k8
	}
	if 110 < uint32(gW) {
		goto k9
	}
	if gW != 110 {
		e = gW
		goto a
	}
la:
	JS = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = JS
	*(*int32)(unsafe.Add(a, _consts[1])) = JS
	JT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if JT&223 != 83 {
		e = JT
		goto a
	}
	JU = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = JU
	*(*int32)(unsafe.Add(a, _consts[1])) = JU
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if JV&223 != 69 {
		e = JV
		goto a
	}
	JW = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = JW
	*(*int32)(unsafe.Add(a, _consts[1])) = JW
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rs&223 != 84 {
		e = rs
		goto a
	}
	m3 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = m3
	*(*int32)(unsafe.Add(a, _consts[1])) = m3
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ai0 = int32(*(*int8)(unsafe.Add(a, uint32(JX)+uint32(_consts[16]))))
	if ai0 < 0 {
		at = m3
		au = rs
		goto h
	}
	if JX != 92 {
		Z2 = g
		Z3 = m3
		Z4 = d
		Z5 = f
		goto cW
	}
	aw = m3
	av = rs
	ax = 48
	goto i
lb:
	JQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = JQ
	eN = JQ
	eO = d
	eP = f
	goto D
lc:
	JM = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = JM
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(m0) <= 95 {
		goto ld
	}
	JN = m0 - 96
	if base.B2i32(31 < uint32(JN))|base.B2i32(int32(1)<<(uint(JN)%32)&-134217727 == 0) != 0 {
		goto bv
	}
eu:
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	ai = 403
	ak = d
	am = f
	goto f
le:
	JK = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = JK
	aiZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aiZ != 61 {
		b0 = b
		ci = d
		cj = JK
		ck = f
		goto r
	}
	JL = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = JL
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JL
	ai = 364
	ak = d
	am = f
	goto f
lf:
	*(*int32)(unsafe.Add(a, _consts[3])) = 2
	JJ = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = JJ
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JJ
	ai = 96
	ak = d
	am = f
	goto f
lg:
	JH = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = JH
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JH
	m.StepsLeft = c - 1
	Fn374(m, 0)
	a = m.M
	c = m.StepsLeft
	aiX = m.ExcPending
	if aiX != 0 {
		goto c
	}
	JI = 123
	m.StepsLeft = c - 1
	Fn375(m, JI)
	a = m.M
	c = m.StepsLeft
	aiY = m.ExcPending
	if aiY != 0 {
		goto c
	}
	ai = JI
	ak = d
	am = f
	goto f
lh:
	xf = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xf
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(rr) <= 62 {
		goto li
	}
	if rr != 124 {
		b0 = b
		ci = d
		cj = xf
		ck = f
		goto r
	}
	JG = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = JG
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JG
	ai = 368
	ak = d
	am = f
	goto f
lj:
	Jy = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Jy
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jy
	mZ = *(*int32)(unsafe.Add(a, _consts[12]))
	if mZ != 0 {
		goto lk
	}
ll:
	aiS = *(*int32)(unsafe.Add(a, _consts[17]))
	if base.B2i32(aiS == 0) == 0 {
		goto lm
	}
ln:
	JB = 125
	m.StepsLeft = c - 1
	aiV = Fn377(m, JB)
	a = m.M
	c = m.StepsLeft
	aiW = m.ExcPending
	if aiW != 0 {
		goto c
	}
	if aiV != 0 {
		goto lo
	}
	JC = JB
lp:
	if g != 0 {
		goto lq
	}
	JD = 125
lr:
	ai = JD
	ak = d
	am = f
	goto f
ls:
	Jx = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Jx
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jx
	m.StepsLeft = c - 1
	Fn375(m, 91)
	a = m.M
	c = m.StepsLeft
	aiO = m.ExcPending
	if aiO != 0 {
		goto c
	}
	ai = 355
	ak = d
	am = f
	goto f
U:
	eo = F
	iE = g
	ht = h0
	ef = d
	iF = f
	iG = 266
	goto ae
V:
	*(*int32)(unsafe.Add(a, _consts[5])) = hZ
	h0 = 1
	goto U
lt:
	Jr = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Jr
	*(*int32)(unsafe.Add(a, _consts[1])) = Jr
	Js = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Js&223 != 73 {
		e = Js
		goto a
	}
	Jt = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Jt
	*(*int32)(unsafe.Add(a, _consts[1])) = Jt
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ju&223 != 83 {
		e = Ju
		goto a
	}
	Jv = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Jv
	*(*int32)(unsafe.Add(a, _consts[1])) = Jv
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rq&223 != 84 {
		e = rq
		goto a
	}
	mY = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = mY
	*(*int32)(unsafe.Add(a, _consts[1])) = mY
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aiN = int32(*(*int8)(unsafe.Add(a, uint32(Jw)+uint32(_consts[16]))))
	if aiN < 0 {
		at = mY
		au = rq
		goto h
	}
	if Jw != 92 {
		X6 = g
		X7 = mY
		X8 = d
		X9 = f
		goto dk
	}
	aw = mY
	av = rq
	ax = 33
	goto i
lu:
	Jj = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Jj
	*(*int32)(unsafe.Add(a, _consts[1])) = Jj
	Jk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Jk&223 != 65 {
		e = Jk
		goto a
	}
	Jl = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Jl
	*(*int32)(unsafe.Add(a, _consts[1])) = Jl
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Jm&223 != 84 {
		e = Jm
		goto a
	}
	Jn = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Jn
	*(*int32)(unsafe.Add(a, _consts[1])) = Jn
	Jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Jo&223 != 67 {
		e = Jo
		goto a
	}
	Jp = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Jp
	*(*int32)(unsafe.Add(a, _consts[1])) = Jp
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rp&223 != 72 {
		e = rp
		goto a
	}
	mX = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = mX
	*(*int32)(unsafe.Add(a, _consts[1])) = mX
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aiM = int32(*(*int8)(unsafe.Add(a, uint32(Jq)+uint32(_consts[16]))))
	if aiM < 0 {
		at = mX
		au = rp
		goto h
	}
	if Jq != 92 {
		ZI = g
		ZJ = mX
		ZK = d
		ZL = f
		goto c0
	}
	aw = mX
	av = rp
	ax = 44
	goto i
lv:
	Jh = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Jh
	*(*int32)(unsafe.Add(a, _consts[1])) = Jh
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ro&223 != 82 {
		e = ro
		goto a
	}
	mW = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = mW
	*(*int32)(unsafe.Add(a, _consts[1])) = mW
	Ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aiL = int32(*(*int8)(unsafe.Add(a, uint32(Ji)+uint32(_consts[16]))))
	if aiL < 0 {
		at = mW
		au = ro
		goto h
	}
	if Ji != 92 {
		Wz = g
		WA = mW
		WB = d
		WC = f
		goto dB
	}
	aw = mW
	av = ro
	ax = 12
	goto i
lw:
	IJ = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = IJ
	*(*int32)(unsafe.Add(a, _consts[1])) = IJ
	IK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if IK&223 != 69 {
		e = IK
		goto a
	}
	IL = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = IL
	*(*int32)(unsafe.Add(a, _consts[1])) = IL
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(fz) <= 84 {
		goto lx
	}
	if 112 < uint32(fz) {
		goto ly
	}
	if fz != 97 {
		e = fz
		goto a
	}
lz:
	IM = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = IM
	*(*int32)(unsafe.Add(a, _consts[1])) = IM
	IN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if IN&223 != 68 {
		e = IN
		goto a
	}
	IO = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = IO
	*(*int32)(unsafe.Add(a, _consts[1])) = IO
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if IP&223 != 79 {
		e = IP
		goto a
	}
	IQ = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = IQ
	*(*int32)(unsafe.Add(a, _consts[1])) = IQ
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if IR&223 != 78 {
		e = IR
		goto a
	}
	IS = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = IS
	*(*int32)(unsafe.Add(a, _consts[1])) = IS
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if IT&223 != 76 {
		e = IT
		goto a
	}
	IU = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = IU
	*(*int32)(unsafe.Add(a, _consts[1])) = IU
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if rl&223 != 89 {
		e = rl
		goto a
	}
	mT = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = mT
	*(*int32)(unsafe.Add(a, _consts[1])) = mT
	IV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aiI = int32(*(*int8)(unsafe.Add(a, uint32(IV)+uint32(_consts[16]))))
	if aiI < 0 {
		at = mT
		au = rl
		goto h
	}
	if IV == 92 {
		goto lA
	}
	WE = g
	WF = mT
	WG = d
	WH = f
	goto dA
lB:
	IF = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = IF
	*(*int32)(unsafe.Add(a, _consts[1])) = IF
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if IG&223 != 65 {
		e = IG
		goto a
	}
	IH = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = IH
	*(*int32)(unsafe.Add(a, _consts[1])) = IH
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if rk&223 != 82 {
		e = rk
		goto a
	}
	mS = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = mS
	*(*int32)(unsafe.Add(a, _consts[1])) = mS
	II = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aiH = int32(*(*int8)(unsafe.Add(a, uint32(II)+uint32(_consts[16]))))
	if aiH < 0 {
		at = mS
		au = rk
		goto h
	}
	if II == 92 {
		aw = mS
		av = rk
		ax = 24
		goto i
	}
	WJ = g
	WK = mS
	WL = d
	WM = f
	goto dz
lC:
	Ix = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Ix
	*(*int32)(unsafe.Add(a, _consts[1])) = Ix
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Iy&223 != 72 {
		e = Iy
		goto a
	}
	Iz = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Iz
	*(*int32)(unsafe.Add(a, _consts[1])) = Iz
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if IA&223 != 73 {
		e = IA
		goto a
	}
	IB = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = IB
	*(*int32)(unsafe.Add(a, _consts[1])) = IB
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if IC&223 != 76 {
		e = IC
		goto a
	}
	ID = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = ID
	*(*int32)(unsafe.Add(a, _consts[1])) = ID
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rj&223 != 69 {
		e = rj
		goto a
	}
	mR = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = mR
	*(*int32)(unsafe.Add(a, _consts[1])) = mR
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aiG = int32(*(*int8)(unsafe.Add(a, uint32(IE)+uint32(_consts[16]))))
	if aiG < 0 {
		at = mR
		au = rj
		goto h
	}
	if IE != 92 {
		WO = g
		zS = b
		WP = mR
		WQ = d
		WR = f
		goto dy
	}
	aw = mR
	av = rj
	ax = 49
	goto i
lD:
	It = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = It
	*(*int32)(unsafe.Add(a, _consts[1])) = It
	Iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Iu&223 != 79 {
		e = Iu
		goto a
	}
	Iv = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Iv
	*(*int32)(unsafe.Add(a, _consts[1])) = Iv
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ri&223 != 82 {
		e = ri
		goto a
	}
	mQ = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = mQ
	*(*int32)(unsafe.Add(a, _consts[1])) = mQ
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aiF = int32(*(*int8)(unsafe.Add(a, uint32(Iw)+uint32(_consts[16]))))
	if aiF < 0 {
		at = mQ
		au = ri
		goto h
	}
	if Iw != 92 {
		Xr = g
		Xs = mQ
		Xt = d
		Xu = f
		goto ds
	}
	aw = mQ
	av = ri
	ax = 25
	goto i
lE:
	Hx = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Hx
	*(*int32)(unsafe.Add(a, _consts[1])) = Hx
	Hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Hy&223 != 73 {
		e = Hy
		goto a
	}
	Hz = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Hz
	*(*int32)(unsafe.Add(a, _consts[1])) = Hz
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if HA&223 != 69 {
		e = HA
		goto a
	}
	HB = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = HB
	*(*int32)(unsafe.Add(a, _consts[1])) = HB
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if HC&223 != 76 {
		e = HC
		goto a
	}
	HD = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = HD
	*(*int32)(unsafe.Add(a, _consts[1])) = HD
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if mE&223 != 68 {
		e = mE
		goto a
	}
	gJ = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = gJ
	*(*int32)(unsafe.Add(a, _consts[1])) = gJ
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aiv = int32(*(*int8)(unsafe.Add(a, uint32(gg)+uint32(_consts[16]))))
	if aiv < 0 {
		at = gJ
		au = mE
		goto h
	}
	if uint32(gg) <= 32 {
		goto lF
	}
	if uint32(gg) <= 46 {
		goto lG
	}
	HF = 50
	if gg == 47 {
		goto lH
	}
	if gg == 92 {
		aw = gJ
		av = mE
		ax = HF
		goto i
	}
	o8 = g
	o9 = gJ
	pa = d
	pb = f
	goto az
lI:
	E9 = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = E9
	*(*int32)(unsafe.Add(a, _consts[1])) = E9
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Fa != 95 {
		e = Fa
		goto a
	}
	Fb = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Fb
	*(*int32)(unsafe.Add(a, _consts[1])) = Fb
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch qD - 67 {
	case 0:
		goto ev
	case 1:
		goto ew
	case 2, 4, 6, 7, 8, 12, 14, 15, 16:
		e = qD
		goto a
	case 3:
		goto ex
	case 5:
		goto ey
	case 9:
		goto ez
	case 10:
		goto eA
	case 11:
		goto eB
	case 13:
		goto eC
	case 17:
		goto eD
	default:
	}
	switch qD - 99 {
	case 0:
		goto ev
	case 1:
		goto ew
	default:
		e = qD
		goto a
	case 3:
		goto ex
	case 5:
		goto ey
	case 9:
		goto ez
	case 10:
		goto eA
	case 11:
		goto eB
	case 13:
		goto eC
	case 17:
		goto eD
	}
lJ:
	qv = 0
	ER = b + 4
	if uint32(a3) <= uint32(ER) {
		h = qv
		i = d
		goto b
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ahR = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[18]))))
	if ahR&64 != 0 {
		goto lK
	}
	if uint32(eX) <= 63 {
		goto lL
	}
	if uint32(eX) <= 95 {
		goto lM
	}
	EU = eX - 96
	if 31 < uint32(EU) {
		goto eE
	}
	if int32(1)<<(uint(EU)%32)&-134217727 != 0 {
		goto M
	}
eE:
	wT = 1
lN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wU = b + wT
	*(*int32)(unsafe.Add(a, _consts[1])) = wU
	if uint32(a3) <= uint32(wU+1) {
		h = qv
		i = d
		goto b
	}
	EV = wT + 1
	ahW = int32(*(*uint8)(unsafe.Add(a, uint32(wU))))
	ahX = int32(*(*int8)(unsafe.Add(a, uint32(ahW)+uint32(_consts[18]))))
	if ahX < 0 {
		wT = EV
		goto lN
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = EV - 1
	EW = 11164580
	m.StepsLeft = c - 1
	ahY = Fn61(m, EW)
	a = m.M
	c = m.StepsLeft
	ahZ = *(*int32)(unsafe.Add(a, uint32(ahY)))
	*(*int32)(unsafe.Add(a, _consts[3])) = ahZ
	m.StepsLeft = c - 1
	Fn62(m, EW)
	a = m.M
	c = m.StepsLeft
	ui = F
	uj = g
	uk = d
	ul = f
	goto aX
ak:
	*(*int32)(unsafe.Add(a, _consts[5])) = gH - b
	if uint32(bW) < uint32(gH) {
		goto lO
	}
	if uint32(bW) <= uint32(gH) {
		EK = cT
		goto eF
	}
	ahN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ahN != 92 {
		EK = b
		goto eF
	}
	EL = b
	EM = 0
lP:
	qt = gH
	wP = EM
	EN = EL
eG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if wP == 0 {
		goto lQ
	}
	ki = qt
	qu = qt - b
lR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ki) < uint32(bW) {
		goto lS
	}
lT:
	*(*int32)(unsafe.Add(a, _consts[5])) = qu
	m.StepsLeft = c - 1
	ahP = Fn376(m, F, b, qu, 96)
	a = m.M
	c = m.StepsLeft
	ahQ = m.ExcPending
	if ahQ != 0 {
		goto c
	}
	if ahP == 0 {
		goto T
	}
	if g != 0 {
		goto lU
	}
	EQ = 268
lV:
	ai = EQ
	ak = d
	am = f
	goto f
bw:
	*(*int32)(unsafe.Add(a, _consts[5])) = ml + 2
	h0 = 1
	goto U
N:
	*(*int32)(unsafe.Add(a, _consts[1])) = eW + 1
	goto bw
B:
	qs = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = dQ + qs
	*(*int32)(unsafe.Add(a, _consts[1])) = dP + qs
	m.StepsLeft = c - 1
	Fn374(m, qs)
	a = m.M
	c = m.StepsLeft
	ahK = m.ExcPending
	if ahK != 0 {
		goto c
	}
	h0 = qs
	goto U
lW:
	if uint32(a3) <= uint32(gD) {
		cS = d
		goto u
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(qr) <= 95 {
		goto lX
	}
	Et = 96
	if qr == Et {
		goto lY
	}
	if qr == 123 {
		goto lZ
	}
l0:
	Eu = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Eu
	gH = Eu
	goto ak
l1:
	if uint32(a3) <= uint32(gD) {
		cS = d
		goto u
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(qq) <= 35 {
		goto l2
	}
	if qq == 36 {
		goto l3
	}
	if qq == 123 {
		goto l4
	}
l5:
	D4 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = D4
	gG = D4
aG:
	*(*int32)(unsafe.Add(a, _consts[5])) = gG - b
	Eh = *(*int32)(unsafe.Add(a, _consts[10]))
	if Eh != 0 {
		goto l6
	}
	if uint32(bW) < uint32(gG) {
		goto l7
	}
	if uint32(bW) <= uint32(gG) {
		El = cT
		goto eH
	}
	ahv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ahv != 92 {
		El = b
		goto eH
	}
	Em = b
	En = 0
l8:
	wJ = gG
	wK = En
	Eo = Em
eI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if wK == 0 {
		goto l9
	}
	eV = wJ
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(eV) {
		wN = eV
		goto eJ
	}
	gf = eV + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gf
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	switch wL - 34 {
	case 0:
		goto bx
	case 1:
		eV = gf
		goto aH
	case 2:
		goto ma
	default:
	}
	if wL == 92 {
		goto mb
	}
	if wL != 123 {
		eV = gf
		goto aH
	}
	ahw = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	if ahw != 36 {
		eV = gf
		goto aH
	}
bx:
	*(*int32)(unsafe.Add(a, _consts[1])) = eV
	wN = eV
eJ:
	Er = wN - b
	*(*int32)(unsafe.Add(a, _consts[5])) = Er
	m.StepsLeft = c - 1
	ahx = Fn376(m, F, b, Er, 34)
	a = m.M
	c = m.StepsLeft
	ahy = m.ExcPending
	if ahy != 0 {
		goto c
	}
	if ahx == 0 {
		goto T
	}
	if g != 0 {
		goto mc
	}
	Es = 268
md:
	ai = Es
	ak = d
	am = f
	goto f
me:
	if uint32(a3) <= uint32(gD) {
		cS = d
		goto u
	}
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	qh = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qh
	if Ds != 36 {
		goto mf
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(qh))))
	if uint32(hE) <= 95 {
		goto mg
	}
	if uint32(hE) <= 122 {
		goto mh
	}
	if hE == 123 {
		goto mi
	}
	if 0 <= base.I32_extend8_s(hE) {
		goto al
	}
by:
	Dt = 0
	l5 = Dt
mj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Du = b + l5
	ws = Du + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = ws
	*(*int32)(unsafe.Add(a, _consts[1])) = ws
	if uint32(a3) <= uint32(Du+6) {
		h = Dt
		i = d
		goto b
	}
	iU = l5 + 1
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(ws))))
	agA = int32(*(*int8)(unsafe.Add(a, uint32(l6)+uint32(_consts[19]))))
	if agA < 0 {
		l5 = iU
		goto mj
	}
	eT = b + iU
	if uint32(l6) <= 62 {
		goto mk
	}
	if l6 == 63 {
		goto ml
	}
	if uint32((l6-65)&255) < 27 {
		goto mm
	}
eK:
	*(*int32)(unsafe.Add(a, _consts[5])) = l5 + 2
	h0 = 1
	goto U
mn:
	Dj = 0
	if uint32(dJ) <= uint32(vw) {
		h = Dj
		i = d
		goto b
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(l3) <= 95 {
		goto mo
	}
	Dk = l3 - 96
	if 31 < uint32(Dk) {
		goto bz
	}
	if int32(1)<<(uint(Dk)%32)&-134217727 != 0 {
		goto W
	}
bz:
	Dl = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Dl
	*(*int32)(unsafe.Add(a, _consts[1])) = Dl
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(fv) <= 95 {
		goto mp
	}
	if uint32(fv) <= 124 {
		goto mq
	}
	if fv == 125 {
		goto aI
	}
	if 0 <= base.I32_extend8_s(fv) {
		goto W
	}
aI:
	l4 = 1
	Dm = fv
mr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qg = Dm & 255
	ags = int32(*(*int8)(unsafe.Add(a, uint32(qg)+uint32(_consts[19]))))
	if ags < 0 {
		goto ms
	}
	if base.B2i32(qg != 125)&base.B2i32(92 <= uint32(qg))|base.B2i32(uint32(qg) < 65) != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = l4
	*(*int32)(unsafe.Add(a, _consts[1])) = b + l4
	Dp = 11164580
	m.StepsLeft = c - 1
	agu = Fn61(m, Dp)
	a = m.M
	c = m.StepsLeft
	agv = *(*int32)(unsafe.Add(a, uint32(agu)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agv
	m.StepsLeft = c - 1
	Fn62(m, Dp)
	a = m.M
	c = m.StepsLeft
	Dq = 0
	m.StepsLeft = c - 1
	Fn374(m, Dq)
	a = m.M
	c = m.StepsLeft
	agw = m.ExcPending
	if agw != 0 {
		goto c
	}
	eo = F
	iE = g
	ht = Dq
	ef = d
	iF = f
	iG = 270
	goto ae
mt:
	eR = 0
	if uint32(dJ) <= uint32(vw) {
		h = eR
		i = d
		goto b
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(c2) <= 48 {
		goto mu
	}
	if uint32(c2) <= 93 {
		goto mv
	}
	if uint32(c2) <= 96 {
		goto mw
	}
	if uint32(c2) < 123 {
		goto bA
	}
	if uint32(c2) < 127 {
		goto am
	}
	if 0 <= base.I32_extend8_s(c2) {
		goto bB
	}
bA:
	wq = 1
mx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wr = b + wq
	*(*int32)(unsafe.Add(a, _consts[1])) = wr
	if uint32(dJ) <= uint32(wr+1) {
		h = eR
		i = d
		goto b
	}
	Dd = wq + 1
	agm = int32(*(*uint8)(unsafe.Add(a, uint32(wr))))
	agn = int32(*(*uint8)(unsafe.Add(a, uint32(agm)+uint32(_consts[20]))))
	if agn&16 != 0 {
		wq = Dd
		goto mx
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = Dd - 1
	ui = F
	uj = g
	uk = d
	ul = f
	goto aX
my:
	if uint32(dJ) <= uint32(vw) {
		cS = d
		goto u
	}
	afX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if afX != 35 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	afY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if afY != 33 {
		goto eL
	}
	CK = 0
	p6 = CK
mz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	CL = b + p6
	CM = CL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = CM
	if uint32(dJ) <= uint32(CL+3) {
		h = CK
		i = d
		goto b
	}
	CN = p6 + 1
	afZ = int32(*(*uint8)(unsafe.Add(a, uint32(CM))))
	if afZ != 10 {
		p6 = CN
		goto mz
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = p6 + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + CN + 2
	af0 = 11252084
	af1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = af1 + 1
	goto at
hB:
	iM = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(iM+32) <= uint32(b+7) {
		cS = d
		goto u
	}
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lO = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = lO
	if afe == 60 {
		goto mA
	}
mB:
	*(*int32)(unsafe.Add(a, _consts[5])) = lO - b
	if uint32(lO) <= uint32(iM) {
		vQ = lO
		goto bC
	}
	m.StepsLeft = c - 1
	afg = Fn371(m)
	a = m.M
	c = m.StepsLeft
	afh = m.ExcPending
	if afh != 0 {
		goto c
	}
	if afg != 0 {
		goto mC
	}
	Ca = 0
mD:
	if g != 0 {
		goto mE
	}
	Cb = 0
mF:
	ai = Cb
	ak = d
	am = f
	goto f
hC:
	if uint32(BB) <= uint32(j8) {
		cS = d
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = j8
	if uint32(hy) < uint32(j8) {
		goto mG
	}
	aeO = *(*int32)(unsafe.Add(a, _consts[21]))
	aeP = *(*int32)(unsafe.Add(a, _consts[6]))
	vz = *(*int32)(unsafe.Add(a, uint32(aeO+aeP<<2-4)))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	lH = 0
	gd = b
	lI = -1
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(hy) <= uint32(gd) {
		goto mH
	}
	lJ = gd + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = lJ
	aeQ = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	switch aeQ - 10 {
	case 0:
		j9 = lJ
		goto bD
	default:
		gd = lJ
		goto aJ
	case 3:
		goto mI
	}
mJ:
	switch By {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 127:
		goto mK
	case 32, 33:
		goto mL
	case 34:
		goto mM
	case 35:
		goto mN
	case 36:
		goto mO
	case 37:
		goto hN
	case 38:
		goto iV
	case 39:
		goto iZ
	case 40:
		goto i0
	case 41, 93:
		goto i7
	case 42:
		goto ja
	case 43:
		goto jd
	case 44, 59, 64, 126:
		goto jf
	case 45:
		goto jg
	case 46:
		goto jr
	case 47:
		goto ju
	case 48:
		goto jC
	case 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto mP
	case 58:
		goto jI
	case 60:
		goto jS
	case 61:
		goto jU
	case 62:
		goto jX
	case 63:
		goto jZ
	case 65, 97:
		goto ke
	case 66, 98:
		goto ki
	case 67, 99:
		goto km
	case 68, 100:
		goto kt
	case 69, 101:
		goto ky
	case 70, 102:
		goto kz
	case 71, 103:
		goto kD
	default:
		dm = b
		dn = U
		goto y
	case 73, 105:
		goto kH
	case 76, 108:
		goto lt
	case 77, 109:
		goto lu
	case 78, 110:
		goto kM
	case 79, 111:
		goto lv
	case 80, 112:
		goto kR
	case 82, 114:
		goto lw
	case 83, 115:
		goto kZ
	case 84, 116:
		goto k3
	case 85, 117:
		goto k7
	case 86, 118:
		goto lB
	case 87, 119:
		goto lC
	case 88, 120:
		goto lD
	case 89, 121:
		goto lE
	case 91:
		goto lb
	case 92:
		goto lc
	case 94:
		goto le
	case 95:
		goto lI
	case 96:
		goto lf
	case 123:
		goto lg
	case 124:
		goto lh
	case 125:
		goto lj
	}
hz:
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	a3 = bW + 32
	if hx <= 1 {
		goto mQ
	}
	Bz = 2
	gD = b + Bz
	switch hx - Bz {
	case 0:
		goto lW
	default:
		goto l1
	case 2:
		goto me
	}
mQ:
	if hx == 1 {
		goto lJ
	}
	bz = 0
	if uint32(a3) <= uint32(b+16) {
		h = bz
		i = d
		goto b
	}
	By = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aeu = int32(*(*uint8)(unsafe.Add(a, uint32(By)+uint32(_consts[16]))))
	if aeu&32 == 0 {
		goto mJ
	}
	pM = b + 1
mR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = pM
	vv = pM + 1
	if uint32(a3) <= uint32(vv) {
		h = bz
		i = d
		goto b
	}
	aev = int32(*(*uint8)(unsafe.Add(a, uint32(pM))))
	aew = int32(*(*uint8)(unsafe.Add(a, uint32(aev)+uint32(_consts[16]))))
	if aew&32 != 0 {
		pM = vv
		goto mR
	}
	aeb = vv
	goto cb
hA:
	vw = b + 2
	BA = *(*int32)(unsafe.Add(a, _consts[4]))
	dJ = BA + 32
	switch hx - 5 {
	case 0:
		goto mn
	default:
		goto mt
	case 2:
		goto my
	}
c:
	m.StepsLeft = c
	return 0
mP:
	SK = hw
	SL = s
	SM = 0
	goto d7
mO:
	pO = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = pO
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(lG) <= 95 {
		goto mS
	}
	BM = lG - 96
	if 31 < uint32(BM) {
		goto bE
	}
	if int32(1)<<(uint(BM)%32)&-134217727 != 0 {
		b0 = b
		ci = d
		cj = pO
		ck = f
		goto r
	}
bE:
	iK = 2
mT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	vy = b + iK
	*(*int32)(unsafe.Add(a, _consts[1])) = vy
	if uint32(a3) <= uint32(vy+1) {
		h = bz
		i = d
		goto b
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(vy))))
	if uint32(iL) <= 94 {
		goto mU
	}
	if uint32(iL) <= 96 {
		goto mV
	}
	if base.I32_extend8_s(iL) < 123 {
		goto a3
	}
	hZ = iK
	goto V
mN:
	BL = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = BL
	aeL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aeL == 91 {
		goto ls
	}
	A4 = BL
	goto cg
mM:
	adZ = b
	goto cf
mL:
	BI = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = BI
	aeJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aeJ != 61 {
		b0 = b
		ci = d
		cj = BI
		ck = f
		goto r
	}
	BJ = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = BJ
	aeK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aeK != 61 {
		RN = BJ
		goto ed
	}
	BK = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = BK
	*(*int32)(unsafe.Add(a, _consts[1])) = b + BK
	ai = 373
	ak = d
	am = f
	goto f
mK:
	BE = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = BE
	BF = b + BE
	*(*int32)(unsafe.Add(a, _consts[1])) = BF
	if uint32(BF) <= uint32(bW) {
		goto cd
	}
	m.StepsLeft = c - 1
	aeH = Fn371(m)
	a = m.M
	c = m.StepsLeft
	aeI = m.ExcPending
	if aeI != 0 {
		goto c
	}
	if aeH != 0 {
		goto mW
	}
	BG = 0
mX:
	if g != 0 {
		goto mY
	}
	BH = 0
mZ:
	ai = BH
	ak = d
	am = f
	goto f
mW:
	BG = 412
	goto mX
mY:
	BH = BG
	goto mZ
mS:
	if uint32(lG) < 65 {
		b0 = b
		ci = d
		cj = pO
		ck = f
		goto r
	}
	if uint32(lG) < 91 {
		goto bE
	}
	if lG != 95 {
		b0 = b
		ci = d
		cj = pO
		ck = f
		goto r
	}
	goto bE
a3:
	iK = iK + 1
	goto mT
mU:
	if uint32(iL) <= 57 {
		goto m0
	}
	if uint32((iL-65)&255) < 26 {
		goto a3
	}
	hZ = iK
	goto V
m0:
	if 48 <= uint32(iL) {
		goto a3
	}
	hZ = iK
	goto V
mV:
	if iL != 95 {
		hZ = iK
		goto V
	}
	goto a3
mG:
	m.StepsLeft = c - 1
	aeM = Fn371(m)
	a = m.M
	c = m.StepsLeft
	aeN = m.ExcPending
	if aeN != 0 {
		goto c
	}
	if aeM != 0 {
		goto m1
	}
	BN = 0
m2:
	if g != 0 {
		goto m3
	}
	BO = 0
m4:
	ai = BO
	ak = d
	am = f
	goto f
m1:
	BN = 412
	goto m2
m3:
	BO = BN
	goto m4
eM:
	B3 = B2 - vK
	*(*int32)(unsafe.Add(a, _consts[5])) = B3
	lL = B3 - pT
	m.StepsLeft = c - 1
	lM = Fn4609(m, lL&-8+24)
	a = m.M
	c = m.StepsLeft
	ae5 = m.ExcPending
	if ae5 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(lM)+12)) = lL
	*(*int32)(unsafe.Add(a, uint32(lM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lM))) = 94489280513
	B4 = lM + 16
	if lL != 0 {
		goto m5
	}
m6:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = lM
	B5 = 0
	*(*uint8)(unsafe.Add(a, uint32(lL+B4))) = uint8(B5)
	if g == B5 {
		goto eN
	}
	ae6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if ae6|base.B2i32(vL == -1) != 0 {
		goto eN
	}
	B6 = 1
	ae7 = *(*int32)(unsafe.Add(a, _consts[2]))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae7-B6))))
	m.StepsLeft = c - 1
	ae8 = Fn372(m, F, B1, base.B2i32(vL == B6), base.B2i32(B7 == 10)|base.B2i32(B7 == 13), base.B2i32(pT != 0))
	a = m.M
	c = m.StepsLeft
	ae9 = m.ExcPending
	if ae9 != 0 {
		goto c
	}
	if ae8 == 0 {
		eL = d
		eM = f
		goto E
	}
eN:
	B8 = *(*int32)(unsafe.Add(a, _consts[2]))
	afa = *(*int32)(unsafe.Add(a, _consts[5]))
	afb = *(*int32)(unsafe.Add(a, _consts[0]))
	lN = B8
	pU = afb
m7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(B8+(afa-pT)) <= uint32(lN) {
		goto T
	}
	afc = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	switch afc - 10 {
	case 0:
		goto eO
	default:
		vM = pU
	case 3:
		goto m8
	}
eP:
	lN = lN + 1
	pU = vM
	goto m7
m9:
	if hA != 3 {
		goto na
	}
	aeW = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	Fn2776(m, aeW, 8499854, 0)
	a = m.M
	c = m.StepsLeft
	aeX = m.ExcPending
	if aeX != 0 {
		goto c
	}
	if g != 0 {
		eL = d
		eM = f
		goto E
	}
	aeY = *(*int32)(unsafe.Add(a, _consts[1]))
	pS = aeY
nb:
	aeZ = int32(*(*uint8)(unsafe.Add(a, uint32(pS-ge-2))))
	if aeZ == 13 {
		goto nc
	}
nd:
	B0 = 1
ne:
	ae1 = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(ae1)
	ae2 = 11164564
	*(*int32)(unsafe.Add(a, _consts[1])) = pS + (0 - ge)
	*(*int32)(unsafe.Add(a, uint32(vz)+8)) = ge
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	ae3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ae4 = *(*int32)(unsafe.Add(a, _consts[1]))
	vK = ae3
	B1 = ge
	B2 = ae4
	pT = B0
	vL = hA
	goto eM
mH:
	vK = b
	B1 = lH
	B2 = gd
	pT = 0
	vL = lI
	goto eM
bD:
	BQ = 0
	vA = hy - j9
	if uint32(vA) <= uint32(hy) {
		goto nf
	}
	vB = BQ
ng:
	hz = BQ
	hA = 0
nh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gE = hz + j9
	if vB == hz {
		ge = vB
		goto ni
	}
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	if base.B2i32(vC != 32)&base.B2i32(vC != 9) == 0 {
		goto nj
	}
	ge = hz
ni:
	if gE == hy {
		goto nk
	}
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	if uint32((BT&223-65)&255) < 26 {
		goto eQ
	}
	BU = base.I32_extend8_s(BT)
	if BU == 95 {
		goto eQ
	}
	if 0 <= BU {
		lH = ge
		gd = gE
		lI = hA
		goto aJ
	}
eQ:
	pQ = *(*int32)(unsafe.Add(a, uint32(vz)+4))
	if vA-hz <= pQ {
		lH = ge
		gd = gE
		lI = hA
		goto aJ
	}
	aeV = *(*int32)(unsafe.Add(a, uint32(vz)))
	vF = 0
	if pQ == vF {
		vJ = vF
		goto eR
	}
	vG = gE
	vH = aeV
	BV = pQ
nl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(vG))))
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(vH))))
	if BW == BX {
		goto nm
	}
	vJ = BW - BX
eR:
	if vJ != 0 {
		lH = ge
		gd = gE
		lI = hA
		goto aJ
	}
	pR = int32(*(*int8)(unsafe.Add(a, uint32(j9+pQ+hz))))
	BZ = 255
	if base.B2i32(uint32((pR-48)&BZ) < 10)|base.B2i32(uint32((pR&-33-65)&BZ) < 26)|(base.B2i32(pR == 95)|base.B2i32(pR < 0)) != 0 {
		lH = ge
		gd = gE
		lI = hA
		goto aJ
	}
	goto m9
mI:
	aeR = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	if aeR != 10 {
		j9 = lJ
		goto bD
	}
	BP = gd + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = BP
	j9 = BP
	goto bD
nf:
	vB = vA
	goto ng
nj:
	vD = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gE + vD
	if vC == 9 {
		goto nn
	}
	BR = vD
no:
	hz = hz + vD
	hA = BR | hA
	goto nh
nn:
	BR = 2
	goto no
nk:
	*(*int32)(unsafe.Add(a, _consts[5])) = hy - b
	aeS = *(*int32)(unsafe.Add(a, _consts[0]))
	lK = b
	pP = aeS
np:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(lK) < uint32(hy)) {
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
		goto T
	}
	aeT = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	switch aeT - 10 {
	case 0:
		goto eS
	default:
		vE = pP
	case 3:
		goto nq
	}
eT:
	lK = lK + 1
	pP = vE
	goto np
eS:
	BS = pP + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = BS
	vE = BS
	goto eT
nq:
	aeU = int32(*(*uint8)(unsafe.Add(a, uint32(lK+1))))
	if aeU == 10 {
		vE = pP
		goto eT
	}
	goto eS
nm:
	vI = 1
	BY = BV - vI
	if BY != 0 {
		vG = vG + vI
		vH = vH + vI
		BV = BY
		goto nl
	}
	vJ = vF
	goto eR
na:
	pS = hz + j9
	goto nb
nc:
	ae0 = int32(*(*uint8)(unsafe.Add(a, uint32(pS+(ge^-1)))))
	if ae0 == 10 {
		B0 = 2
		goto ne
	}
	goto nd
m5:
	base.MemoryCopy(m, B4, vK, lL)
	goto m6
eO:
	B9 = pU + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = B9
	vM = B9
	goto eP
m8:
	afd = int32(*(*uint8)(unsafe.Add(a, uint32(lN+1))))
	if afd == 10 {
		vM = pU
		goto eP
	}
	goto eO
bC:
	afr = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	eQ = vQ
bF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hB = iM - eQ
	pW = 0
	if base.B2i32(eQ&3 == pW)|base.B2i32(hB == pW) == pW {
		goto nr
	}
	iN = eQ
	iO = hB
	lQ = base.B2i32(hB != pW)
a4:
	if lQ == 0 {
		goto eU
	}
	afw = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	if base.B2i32(60 == afw)|base.B2i32(uint32(iO) < 4) == 0 {
		goto ns
	}
	Cq = iN
	vX = iO
nt:
	if vX == 0 {
		goto eU
	}
	ka = Cq
	kb = vX
aK:
	p4 = ka
	Cr = kb
nu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	afy = int32(*(*uint8)(unsafe.Add(a, uint32(p4))))
	if 60 == afy {
		goto nv
	}
	Cs = 1
	Ct = Cr - Cs
	if Ct != 0 {
		p4 = p4 + Cs
		Cr = Ct
		goto nu
	}
eU:
	vY = 0
nw:
	if vY != 0 {
		goto nx
	}
	er = iM
ny:
	*(*int32)(unsafe.Add(a, _consts[1])) = er
	if uint32(iM) <= uint32(er) {
		CD = er
		goto nz
	}
	afz = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if afz != 63 {
		eQ = er
		goto bF
	}
	if afr&1 != 0 {
		goto bG
	}
	afA = int32(*(*uint8)(unsafe.Add(a, uint32(er)+1)))
	if afA == 61 {
		goto bG
	}
	Cu = 8447549
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(er+1))))
	if Cv != 0 {
		goto nA
	}
	Cz = Cu
nB:
	v3 = Cz
	v4 = 0
eV:
	m.StepsLeft = c - 1
	afD = Fn6049(m, v4)
	a = m.M
	c = m.StepsLeft
	afE = int32(*(*uint8)(unsafe.Add(a, uint32(v3))))
	m.StepsLeft = c - 1
	afF = Fn6049(m, afE)
	a = m.M
	c = m.StepsLeft
	if afD-afF != 0 {
		eQ = er
		goto bF
	}
	CA = er + 4
	if CA == iM {
		goto bG
	}
	afG = int32(*(*uint8)(unsafe.Add(a, uint32(CA))))
	CB = afG - 9
	if base.B2i32(23 < uint32(CB))|base.B2i32(int32(1)<<(uint(CB)%32)&8388627 == 0) != 0 {
		eQ = er
		goto bF
	}
bG:
	CC = er - 1
	*(*int32)(unsafe.Add(a, _consts[1])) = CC
	CD = CC
nz:
	hC = CD - b
	*(*int32)(unsafe.Add(a, _consts[5])) = hC
	CE = *(*int32)(unsafe.Add(a, _consts[11]))
	if CE != 0 {
		goto nC
	}
	if hC == 1 {
		goto nD
	}
	m.StepsLeft = c - 1
	lV = Fn4609(m, hC&-8+24)
	a = m.M
	c = m.StepsLeft
	afR = m.ExcPending
	if afR != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(lV)+12)) = hC
	*(*int32)(unsafe.Add(a, uint32(lV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lV))) = 94489280513
	CH = lV + 16
	if hC != 0 {
		goto nE
	}
nF:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = lV
	afS = 0
	*(*uint8)(unsafe.Add(a, uint32(hC+CH))) = uint8(afS)
bH:
	CI = *(*int32)(unsafe.Add(a, _consts[2]))
	afT = *(*int32)(unsafe.Add(a, _consts[5]))
	afU = *(*int32)(unsafe.Add(a, _consts[0]))
	lW = CI
	p5 = afU
nG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(CI+afT) <= uint32(lW) {
		goto nH
	}
	afV = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	switch afV - 10 {
	case 0:
		goto eW
	default:
		v6 = p5
	case 3:
		goto nI
	}
eX:
	lW = lW + 1
	p5 = v6
	goto nG
nJ:
	lP = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = lP
	*(*int32)(unsafe.Add(a, _consts[1])) = lP
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(vN) <= 79 {
		goto nK
	}
	if vN&223 != 80 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	afi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if afi&223 != 72 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	afj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if afj&223 != 80 {
		goto eY
	}
	afk = 11164564
	vO = b + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = vO
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32(pV) <= 12 {
		goto nL
	}
	if pV == 13 {
		goto nM
	}
	if pV == 32 {
		goto eZ
	}
nN:
	*(*int32)(unsafe.Add(a, _consts[5])) = 5
	if vO == iM {
		goto a5
	}
	afl = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if afl != 1 {
		vQ = vO
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = lP
nO:
	Ch = 394
	if g != 0 {
		u9 = F
		va = g
		vb = hw
		vc = U
		A7 = Ch
		vd = dy
		ve = d
		vf = p
		vg = cT
		vh = T
		vi = s
		vj = q
		A8 = f
		vk = c1
		vl = dp
		vm = dg
		vt = do
		goto br
	}
	ai = Ch
	ak = d
	am = f
	goto f
mA:
	aff = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	if aff == 63 {
		goto nJ
	}
	goto mB
mC:
	Ca = 412
	goto mD
mE:
	Cb = Ca
	goto mF
a5:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	goto nO
bI:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	afq = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if afq != 1 {
		vQ = lP
		goto bC
	}
	goto a5
nK:
	if vN != 61 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	Cc = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Cc
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Cc
	if g != 0 {
		acA = g
		acB = b
		acC = 291
		acD = d
		acE = f
		goto cr
	}
	ai = 395
	ak = d
	am = f
	goto f
eY:
	*(*int32)(unsafe.Add(a, _consts[1])) = lP
	goto bI
e0:
	*(*int32)(unsafe.Add(a, _consts[5])) = vP - b
	afn = int32(*(*uint8)(unsafe.Add(a, uint32(vP-1))))
	switch afn - 10 {
	case 0, 3:
		goto nP
	default:
		goto a5
	}
e1:
	Cg = Cf + b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Cg
	vP = Cg
	goto e0
eZ:
	Cf = 5
	goto e1
nM:
	Cd = 6
	Ce = b + Cd
	*(*int32)(unsafe.Add(a, _consts[1])) = Ce
	afm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if afm == 10 {
		Cf = Cd
		goto e1
	}
	vP = Ce
	goto e0
nL:
	if 2 <= uint32((pV-9)&255) {
		goto nN
	}
	goto eZ
nP:
	afo = 11252084
	afp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = afp + 1
	goto a5
nr:
	afs = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if afs == 60 {
		goto nQ
	}
	Ci = 1
	pX = hB - Ci
	vR = 0
	pY = eQ + Ci
	if base.B2i32(pY&3 == vR)|base.B2i32(pX == vR) != 0 {
		iN = pY
		iO = pX
		lQ = base.B2i32(pX != vR)
		goto a4
	}
	aft = int32(*(*uint8)(unsafe.Add(a, uint32(pY))))
	if aft == 60 {
		ka = pY
		kb = pX
		goto aK
	}
	Cj = 2
	pZ = hB - Cj
	vS = 0
	p0 = eQ + Cj
	if base.B2i32(p0&3 == vS)|base.B2i32(pZ == vS) != 0 {
		iN = p0
		iO = pZ
		lQ = base.B2i32(pZ != vS)
		goto a4
	}
	afu = int32(*(*uint8)(unsafe.Add(a, uint32(p0))))
	if afu == 60 {
		ka = p0
		kb = pZ
		goto aK
	}
	vT = 3
	p1 = hB - vT
	vU = 0
	p2 = eQ + vT
	if base.B2i32(p2&vT == vU)|base.B2i32(p1 == vU) != 0 {
		iN = p2
		iO = p1
		lQ = base.B2i32(p1 != vU)
		goto a4
	}
	afv = int32(*(*uint8)(unsafe.Add(a, uint32(p2))))
	if afv == 60 {
		ka = p2
		kb = p1
		goto aK
	}
	Ck = 4
	Cl = hB - Ck
	iN = eQ + Ck
	iO = Cl
	lQ = base.B2i32(Cl != 0)
	goto a4
nQ:
	ka = eQ
	kb = hB
	goto aK
ns:
	p3 = iN
	vV = iO
nR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	afx = *(*int32)(unsafe.Add(a, uint32(p3)))
	Cm = afx ^ 1010580540
	Cn = -2139062144
	if (16843008-Cm|Cm)&Cn != Cn {
		ka = p3
		kb = vV
		goto aK
	}
	Co = 4
	Cp = p3 + Co
	vW = vV - Co
	if 3 < uint32(vW) {
		p3 = Cp
		vV = vW
		goto nR
	}
	Cq = Cp
	vX = vW
	goto nt
nv:
	vY = p4
	goto nw
nx:
	er = vY + 1
	goto ny
nA:
	aeg = 2
	vZ = er + aeg
	lR = Cu
	v0 = aeg
	lS = Cv
nS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	Cw = 0
	if base.B2i32(v1 == Cw)|base.B2i32(v0 == Cw) != 0 {
		v3 = lR
		v4 = lS
		goto eV
	}
	if lS != v1 {
		goto nT
	}
nU:
	v2 = 1
	Cx = lR + v2
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(vZ))))
	if Cy != 0 {
		vZ = vZ + v2
		lR = Cx
		v0 = v0 - v2
		lS = Cy
		goto nS
	}
	Cz = Cx
	goto nB
nT:
	m.StepsLeft = c - 1
	afB = Fn6049(m, lS)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	afC = Fn6049(m, v1)
	a = m.M
	c = m.StepsLeft
	if afB != afC {
		v3 = lR
		v4 = lS
		goto eV
	}
	goto nU
nC:
	CF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = CF
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = CF
	m.StepsLeft = c - 1
	v5 = m.T0[CE].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+56, d+40, b, hC)
	a = m.M
	c = m.StepsLeft
	afH = m.ExcPending
	if afH != 0 {
		goto c
	}
	afI = *(*int32)(unsafe.Add(a, uint32(d)+56))
	lT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = c - 1
	lU = Fn4609(m, lT&-8+24)
	a = m.M
	c = m.StepsLeft
	afJ = m.ExcPending
	if afJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(lU)+12)) = lT
	*(*int32)(unsafe.Add(a, uint32(lU)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lU))) = 94489280513
	CG = lU + 16
	if lT != 0 {
		goto nV
	}
nW:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = lU
	afK = 0
	*(*uint8)(unsafe.Add(a, uint32(lT+CG))) = uint8(afK)
	afL = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = c - 1
	Fn4610(m, afL)
	a = m.M
	c = m.StepsLeft
	afM = m.ExcPending
	if afM != 0 {
		goto c
	}
	afN = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(afN) <= uint32(v5) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = v5
	afO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = afO + v5
	goto bH
nV:
	base.MemoryCopy(m, CG, afI, lT)
	goto nW
nD:
	afP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	afQ = *(*int32)(unsafe.Add(a, uint32(afP<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(F))) = afQ
	goto bH
nE:
	base.MemoryCopy(m, CH, b, hC)
	goto nF
nH:
	c9 = F
	cX = g
	cY = 267
	cZ = d
	c0 = f
	goto v
eW:
	CJ = p5 + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = CJ
	v6 = CJ
	goto eX
nI:
	afW = int32(*(*uint8)(unsafe.Add(a, uint32(lW+1))))
	if afW == 10 {
		v6 = p5
		goto eX
	}
	goto eW
eL:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	goto at
bB:
	Df = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Df
	Dg = b + Df
	*(*int32)(unsafe.Add(a, _consts[1])) = Dg
	if uint32(Dg) <= uint32(BA) {
		goto cd
	}
	m.StepsLeft = c - 1
	agq = Fn371(m)
	a = m.M
	c = m.StepsLeft
	agr = m.ExcPending
	if agr != 0 {
		goto c
	}
	if agq != 0 {
		goto nX
	}
	Dh = 0
nY:
	if g != 0 {
		goto nZ
	}
	Di = 0
n0:
	ai = Di
	ak = d
	am = f
	goto f
aL:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	De = 11164580
	m.StepsLeft = c - 1
	ago = Fn61(m, De)
	a = m.M
	c = m.StepsLeft
	agp = *(*int32)(unsafe.Add(a, uint32(ago)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agp
	m.StepsLeft = c - 1
	Fn62(m, De)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	goto T
a6:
	*(*int32)(unsafe.Add(a, _consts[5])) = qf - b
	agl = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	ai = agl
	ak = d
	am = f
	goto f
bJ:
	c9 = F
	cX = g
	cY = 271
	cZ = d
	c0 = f
	goto v
an:
	iT = kg - b
	*(*int32)(unsafe.Add(a, _consts[5])) = iT
	if iT == 1 {
		goto n1
	}
	m.StepsLeft = c - 1
	l2 = Fn4609(m, iT&-8+24)
	a = m.M
	c = m.StepsLeft
	agj = m.ExcPending
	if agj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = iT
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = 94489280513
	Da = l2 + 16
	if iT != 0 {
		goto n2
	}
n3:
	agk = 0
	*(*uint8)(unsafe.Add(a, uint32(iT+Da))) = uint8(agk)
	Db = l2
	Dc = 262
n4:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Dc
	*(*int32)(unsafe.Add(a, uint32(F))) = Db
	goto bJ
X:
	qd = hD - b
	*(*int32)(unsafe.Add(a, _consts[5])) = qd
	if 10 <= uint32(qd) {
		goto n5
	}
n6:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	m.StepsLeft = c - 1
	aga = Fn6128(m, b, d+56, 10)
	a = m.M
	c = m.StepsLeft
	agb = m.ExcPending
	if agb != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aga
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	agc = *(*int32)(unsafe.Add(a, _consts[13]))
	if agc != 68 {
		goto bJ
	}
	agd = *(*int32)(unsafe.Add(a, _consts[5]))
	age = *(*int32)(unsafe.Add(a, _consts[2]))
	wp = age
	iS = agd
e2:
	m.StepsLeft = c - 1
	lZ = Fn4609(m, iS&-8+24)
	a = m.M
	c = m.StepsLeft
	agf = m.ExcPending
	if agf != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(lZ)+12)) = iS
	*(*int32)(unsafe.Add(a, uint32(lZ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lZ))) = 94489280513
	C9 = lZ + 16
	if iS != 0 {
		goto n7
	}
n8:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = lZ
	agg = 0
	*(*uint8)(unsafe.Add(a, uint32(iS+C9))) = uint8(agg)
	goto bJ
a7:
	*(*int32)(unsafe.Add(a, _consts[1])) = kf
	if qc != 0 {
		kg = kf
		goto an
	}
	hD = kf
	goto X
e3:
	qb = es
	C5 = c1
n9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wh = qb + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wh
	if uint32(dJ) <= uint32(qb+2) {
		h = eR
		i = d
		goto b
	}
	af9 = int32(*(*uint8)(unsafe.Add(a, uint32(wh))))
	if uint32((af9-50)&255) < 254 {
		kf = qb
		qc = C5
		goto a7
	}
	wi = wh
oa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ke = wi + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ke
	*(*int32)(unsafe.Add(a, _consts[1])) = ke
	if uint32(dJ) <= uint32(wi+2) {
		h = eR
		i = d
		goto b
	}
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(ke))))
	if 253 < uint32((C6-50)&255) {
		wi = ke
		goto oa
	}
	if C6 == 95 {
		qb = ke
		C5 = 1
		goto n9
	}
	kg = ke
	goto an
ob:
	if eS != 66 {
		hD = es
		goto X
	}
	goto e3
e4:
	qa = es
	C3 = c1
oc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wf = qa + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wf
	if uint32(dJ) <= uint32(qa+2) {
		h = eR
		i = d
		goto b
	}
	af8 = int32(*(*uint8)(unsafe.Add(a, uint32(wf))))
	if af8&248 != 48 {
		kf = qa
		qc = C3
		goto a7
	}
	wg = wf
od:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kd = wg + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kd
	*(*int32)(unsafe.Add(a, _consts[1])) = kd
	if uint32(dJ) <= uint32(wg+2) {
		h = eR
		i = d
		goto b
	}
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	if C4&248 == 48 {
		wg = kd
		goto od
	}
	if C4 == 95 {
		qa = kd
		C3 = 1
		goto oc
	}
	kg = kd
	goto an
e5:
	p9 = es
	C1 = c1
oe:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wd = p9 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wd
	if uint32(dJ) <= uint32(p9+2) {
		h = eR
		i = d
		goto b
	}
	af5 = int32(*(*uint8)(unsafe.Add(a, uint32(wd))))
	af6 = int32(*(*int8)(unsafe.Add(a, uint32(af5)+uint32(_consts[20]))))
	if 0 <= af6 {
		kf = p9
		qc = C1
		goto a7
	}
	we = wd
of:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kc = we + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kc
	*(*int32)(unsafe.Add(a, _consts[1])) = kc
	if uint32(dJ) <= uint32(we+2) {
		h = eR
		i = d
		goto b
	}
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	af7 = int32(*(*int8)(unsafe.Add(a, uint32(C2)+uint32(_consts[20]))))
	if af7 < 0 {
		we = kc
		goto of
	}
	if C2 == 95 {
		p9 = kc
		C1 = 1
		goto oe
	}
	kg = kc
	goto an
og:
	if eS == 79 {
		goto e4
	}
	if eS != 88 {
		hD = es
		goto X
	}
	goto e5
e6:
	v9 = CX
	p8 = CV
	CY = c1
	CZ = CW
e7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v9 == 0 {
		goto oh
	}
	iR = CZ + 1
oi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = iR
	*(*int32)(unsafe.Add(a, _consts[1])) = iR
	wb = iR + 1
	if uint32(dJ) <= uint32(wb) {
		h = eR
		i = d
		goto b
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	if uint32(wc) < 48 {
		kg = iR
		goto an
	}
	if uint32(wc) < 58 {
		iR = wb
		goto oi
	}
	C0 = 1
	if wc != 95 {
		kg = iR
		goto an
	}
	v9 = 0
	p8 = wb - C0
	CY = C0
	goto e7
e8:
	CV = CU
	CW = dp
	CX = 0
	goto e6
oj:
	if uint32(eS) <= 98 {
		goto ok
	}
	if uint32(eS) <= 111 {
		goto ol
	}
	if eS == 120 {
		goto e5
	}
	hD = es
	goto X
om:
	CS = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = CS
	*(*int32)(unsafe.Add(a, _consts[1])) = b + CS
	CT = 11164580
	m.StepsLeft = c - 1
	af2 = Fn61(m, CT)
	a = m.M
	c = m.StepsLeft
	af3 = *(*int32)(unsafe.Add(a, uint32(af2)))
	*(*int32)(unsafe.Add(a, _consts[3])) = af3
	m.StepsLeft = c - 1
	Fn62(m, CT)
	a = m.M
	c = m.StepsLeft
	ai = 93
	ak = d
	am = f
	goto f
on:
	CV = cT
	CW = es
	CX = 1
	goto e6
oo:
	p7 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = p7
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(lY) <= 95 {
		goto op
	}
	CR = lY - 96
	if 31 < uint32(CR) {
		goto bK
	}
	if int32(1)<<(uint(CR)%32)&-134217727 != 0 {
		qf = p7
		goto a6
	}
bK:
	iP = 2
oq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v8 = b + iP
	*(*int32)(unsafe.Add(a, _consts[1])) = v8
	if uint32(dJ) <= uint32(v8+1) {
		h = eR
		i = d
		goto b
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(v8))))
	if uint32(iQ) <= 94 {
		goto or
	}
	if uint32(iQ) <= 96 {
		goto os
	}
	if base.I32_extend8_s(iQ) < 123 {
		goto a8
	}
	hZ = iP
	goto V
am:
	CQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = CQ
	qf = CQ
	goto a6
mu:
	if uint32(c2) <= 32 {
		goto ot
	}
	if uint32(c2) <= 36 {
		goto ou
	}
	if c2 == 39 {
		goto aL
	}
	if c2 != 48 {
		goto am
	}
	es = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = es
	*(*int32)(unsafe.Add(a, _consts[1])) = es
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 88 < uint32(eS) {
		goto oj
	}
	if 66 < uint32(eS) {
		goto og
	}
	if uint32(eS) < 48 {
		hD = es
		goto X
	}
	if 58 <= uint32(eS) {
		goto ob
	}
	goto on
ot:
	if uint32(c2) <= 12 {
		goto ov
	}
	if base.B2i32(c2 == 13)|base.B2i32(c2 == 32) != 0 {
		goto aL
	}
	goto bB
ov:
	if 2 <= uint32((c2-9)&255) {
		goto bB
	}
	goto aL
ou:
	if uint32(c2) < 35 {
		goto am
	}
	if c2 == 36 {
		goto oo
	}
	goto aL
ow:
	if 65 <= uint32(c2) {
		goto bA
	}
	goto am
mv:
	if uint32(c2) <= 90 {
		goto ox
	}
	switch c2 - 91 {
	case 0:
		goto am
	default:
		goto aL
	case 2:
		goto om
	}
ox:
	if 57 < uint32(c2) {
		goto ow
	}
	lX = b + 1
oy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = lX
	*(*int32)(unsafe.Add(a, _consts[1])) = lX
	v7 = lX + 1
	if uint32(dJ) <= uint32(v7) {
		h = eR
		i = d
		goto b
	}
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	if 245 < uint32((CO-58)&255) {
		lX = v7
		goto oy
	}
	CP = v7 - 1
	if CO != 95 {
		hD = CP
		goto X
	}
	CU = CP
	goto e8
mw:
	if c2 == 95 {
		goto bA
	}
	goto am
op:
	if uint32(lY) < 65 {
		qf = p7
		goto a6
	}
	if uint32(lY) < 91 {
		goto bK
	}
	if lY != 95 {
		qf = p7
		goto a6
	}
	goto bK
a8:
	iP = iP + 1
	goto oq
or:
	if uint32(iQ) <= 57 {
		goto oz
	}
	if uint32((iQ-65)&255) < 26 {
		goto a8
	}
	hZ = iP
	goto V
oz:
	if 48 <= uint32(iQ) {
		goto a8
	}
	hZ = iP
	goto V
os:
	if iQ != 95 {
		hZ = iP
		goto V
	}
	goto a8
oA:
	CU = es
	goto e8
ok:
	switch eS - 95 {
	case 0:
		goto oA
	default:
		hD = es
		goto X
	case 3:
		goto e3
	}
ol:
	if eS != 111 {
		hD = es
		goto X
	}
	goto e4
oh:
	wa = p8 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wa
	if uint32(dJ) <= uint32(p8+2) {
		h = eR
		i = d
		goto b
	}
	af4 = int32(*(*uint8)(unsafe.Add(a, uint32(wa))))
	if 9 < uint32((af4-48)&255) {
		kf = p8
		qc = CY
		goto a7
	}
	v9 = 1
	CZ = wa
	goto e7
n5:
	if qd != 10 {
		wp = b
		iS = qd
		goto e2
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C7 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if base.B2i32(wj == 0)|base.B2i32(wj != C7) != 0 {
		wn = wj
		wo = C7
		goto e9
	}
	wk = b + 1
	wl = 8642497
oB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(wl))))
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(wk))))
	if qe == 0 {
		wn = qe
		wo = wm
		goto e9
	}
	C8 = 1
	if qe == wm {
		wk = wk + C8
		wl = wl + C8
		goto oB
	}
	wn = qe
	wo = wm
e9:
	if 0 <= wn-wo {
		wp = b
		iS = 10
		goto e2
	}
	goto n6
n7:
	base.MemoryCopy(m, C9, wp, iS)
	goto n8
n1:
	agh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	agi = *(*int32)(unsafe.Add(a, uint32(agh<<2)+uint32(_consts[25])))
	Db = agi
	Dc = 6
	goto n4
n2:
	base.MemoryCopy(m, Da, b, iT)
	goto n3
nX:
	Dh = 412
	goto nY
nZ:
	Di = Dh
	goto n0
W:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	Dr = 11164580
	m.StepsLeft = c - 1
	agx = Fn61(m, Dr)
	a = m.M
	c = m.StepsLeft
	agy = *(*int32)(unsafe.Add(a, uint32(agx)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agy
	m.StepsLeft = c - 1
	Fn62(m, Dr)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn374(m, 0)
	a = m.M
	c = m.StepsLeft
	agz = m.ExcPending
	if agz != 0 {
		goto c
	}
	goto at
mo:
	if uint32(l3) < 65 {
		goto W
	}
	if uint32(l3) < 91 {
		goto bz
	}
	if l3 != 95 {
		goto W
	}
	goto bz
mp:
	if uint32(fv) <= 64 {
		goto oC
	}
	if uint32(fv) < 92 {
		goto aI
	}
	if fv != 95 {
		goto W
	}
	goto aI
oC:
	if 10 <= uint32((fv-48)&255) {
		goto W
	}
	goto aI
mq:
	if base.B2i32(fv == 96)|base.B2i32(123 <= uint32(fv)) != 0 {
		goto W
	}
	goto aI
ms:
	Dn = b + l4
	Do = Dn + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Do
	if uint32(dJ) <= uint32(Dn+2) {
		h = Dj
		i = d
		goto b
	}
	agt = int32(*(*uint8)(unsafe.Add(a, uint32(Do))))
	l4 = l4 + 1
	Dm = agt
	goto mr
al:
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	if uint32(bW) < uint32(qh) {
		goto oD
	}
	agN = *(*int32)(unsafe.Add(a, _consts[21]))
	agO = *(*int32)(unsafe.Add(a, _consts[6]))
	qi = *(*int32)(unsafe.Add(a, uint32(agN+agO<<2-4)))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	dh = b
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(dh) {
		qo = b
		wE = dh
		mc = cT
		goto fa
	}
	eh = dh + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eh
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	switch qj - 10 {
	case 0:
		kh = eh
		goto bL
	case 1, 2:
		dh = eh
		goto J
	case 3:
		goto oE
	default:
	}
	if qj == 36 {
		goto oF
	}
	if qj == 92 {
		goto oG
	}
	if qj != 123 {
		dh = eh
		goto J
	}
	agP = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if agP != 36 {
		dh = eh
		goto J
	}
fb:
	*(*int32)(unsafe.Add(a, _consts[1])) = dh
	qo = b
	wE = dh
	mc = cT
fa:
	DX = wE - qo
	*(*int32)(unsafe.Add(a, _consts[5])) = DX
	md = DX - mc
	m.StepsLeft = c - 1
	iV = Fn4609(m, md&-8+24)
	a = m.M
	c = m.StepsLeft
	ag3 = m.ExcPending
	if ag3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(iV)+12)) = md
	*(*int32)(unsafe.Add(a, uint32(iV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(iV))) = 94489280513
	wF = iV + 16
	if md != 0 {
		goto oH
	}
oI:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = iV
	DY = 0
	*(*uint8)(unsafe.Add(a, uint32(md+wF))) = uint8(DY)
	wG = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == DY {
		goto bM
	}
	ag4 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ag4&1 != 0 {
		goto bM
	}
	ag5 = *(*int32)(unsafe.Add(a, _consts[22]))
	if ag5 != 0 {
		goto bM
	}
	DZ = 412
	ag6 = *(*int32)(unsafe.Add(a, uint32(qi)+8))
	ag7 = int32(*(*uint8)(unsafe.Add(a, uint32(qi)+12)))
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(wG-1))))
	m.StepsLeft = c - 1
	ag8 = Fn372(m, F, ag6, ag7, base.B2i32(D0 == 10)|base.B2i32(D0 == 13), base.B2i32(mc != 0))
	a = m.M
	c = m.StepsLeft
	ag9 = m.ExcPending
	if ag9 != 0 {
		goto c
	}
	if ag8 == 0 {
		ai = DZ
		ak = d
		am = f
		goto f
	}
	aha = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	m.StepsLeft = c - 1
	ahb = Fn376(m, F, wF, aha, 0)
	a = m.M
	c = m.StepsLeft
	ahc = m.ExcPending
	if ahc != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4610(m, iV)
	a = m.M
	c = m.StepsLeft
	ahd = m.ExcPending
	if ahd != 0 {
		goto c
	}
	if ahb != 0 {
		ai = DZ
		ak = d
		am = f
		goto f
	}
	Bb = F
	ad7 = g
	ad8 = 268
	ad9 = d
	Bc = f
	goto ce
O:
	*(*int32)(unsafe.Add(a, _consts[1])) = eT + 1
	goto eK
oJ:
	DB = eT + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = DB
	agK = int32(*(*uint8)(unsafe.Add(a, uint32(DB))))
	if agK != 62 {
		goto O
	}
	DC = eT + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = DC
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(DC))))
	if uint32(l8) <= 95 {
		goto oK
	}
	DD = l8 - 96
	if 31 < uint32(DD) {
		goto bN
	}
	if int32(1)<<(uint(DD)%32)&-134217727 != 0 {
		goto O
	}
bN:
	dP = eT
	dQ = iU
	goto B
oL:
	DA = l7 - 96
	if 31 < uint32(DA) {
		dP = eT
		dQ = iU
		goto B
	}
	if int32(1)<<(uint(DA)%32)&-134217727 != 0 {
		goto O
	}
	dP = eT
	dQ = iU
	goto B
mm:
	Dz = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = l5 + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = eT + Dz
	m.StepsLeft = c - 1
	Fn374(m, 6)
	a = m.M
	c = m.StepsLeft
	agJ = m.ExcPending
	if agJ != 0 {
		goto c
	}
	h0 = Dz
	goto U
ml:
	Dy = eT + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Dy
	agI = int32(*(*uint8)(unsafe.Add(a, uint32(Dy))))
	if agI == 45 {
		goto oJ
	}
	goto O
oM:
	agE = int32(*(*uint8)(unsafe.Add(a, uint32(qh))))
	if agE != 36 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn374(m, 0)
	a = m.M
	c = m.StepsLeft
	agF = m.ExcPending
	if agF != 0 {
		goto c
	}
	Dx = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Dx
	agG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = agG + Dx
	m.StepsLeft = c - 1
	Fn375(m, 123)
	a = m.M
	c = m.StepsLeft
	agH = m.ExcPending
	if agH != 0 {
		goto c
	}
	ai = 401
	ak = d
	am = f
	goto f
mf:
	if Ds == 123 {
		goto oM
	}
	goto al
mi:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn374(m, 5)
	a = m.M
	c = m.StepsLeft
	agC = m.ExcPending
	if agC != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn375(m, 123)
	a = m.M
	c = m.StepsLeft
	agD = m.ExcPending
	if agD != 0 {
		goto c
	}
	ai = 400
	ak = d
	am = f
	goto f
mg:
	if uint32(hE) < 65 {
		goto al
	}
	if uint32(hE) < 91 {
		goto by
	}
	if hE != 95 {
		goto al
	}
	goto by
mh:
	if hE == 96 {
		goto al
	}
	goto by
mk:
	if l6 != 45 {
		goto eK
	}
	Dv = eT + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Dv
	agB = int32(*(*uint8)(unsafe.Add(a, uint32(Dv))))
	if agB != 62 {
		goto O
	}
	Dw = eT + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Dw
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(Dw))))
	if 95 < uint32(l7) {
		goto oL
	}
	if uint32(l7) < 65 {
		goto O
	}
	if uint32(l7) < 91 {
		dP = eT
		dQ = iU
		goto B
	}
	if l7 != 95 {
		goto O
	}
	dP = eT
	dQ = iU
	goto B
oK:
	if uint32(l8) < 65 {
		goto O
	}
	if uint32(l8) < 91 {
		goto bN
	}
	if l8 != 95 {
		goto O
	}
	goto bN
oD:
	m.StepsLeft = c - 1
	agL = Fn371(m)
	a = m.M
	c = m.StepsLeft
	agM = m.ExcPending
	if agM != 0 {
		goto c
	}
	if agL != 0 {
		goto oN
	}
	DE = 0
oO:
	if g != 0 {
		goto oP
	}
	DF = 0
oQ:
	ai = DF
	ak = d
	am = f
	goto f
oN:
	DE = 412
	goto oO
oP:
	DF = DE
	goto oQ
oG:
	if uint32(bW) <= uint32(eh) {
		dh = eh
		goto J
	}
	ag2 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	switch ag2 - 10 {
	case 0, 3:
		dh = eh
		goto J
	default:
	}
	DW = dh + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = DW
	dh = DW
	goto J
oF:
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	wD = base.I32_extend8_s(DV)
	if base.B2i32(wD < 0)|base.B2i32(uint32((DV&-33-65)&255) < 26)|base.B2i32(wD == 95) != 0 {
		goto fb
	}
	if wD&255 != 123 {
		dh = eh
		goto J
	}
	goto fb
bL:
	DH = 0
	wt = bW - kh
	if uint32(wt) <= uint32(bW) {
		goto oR
	}
	wu = DH
oS:
	hF = DH
	qk = 0
oT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gF = hF + kh
	if wu == hF {
		l9 = wu
		goto oU
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if base.B2i32(wv != 32)&base.B2i32(wv != 9) == 0 {
		goto oV
	}
	l9 = hF
oU:
	if gF == bW {
		goto oW
	}
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if uint32((DK&223-65)&255) < 26 {
		goto fc
	}
	DL = base.I32_extend8_s(DK)
	if DL == 95 {
		goto fc
	}
	if 0 <= DL {
		dh = gF
		goto J
	}
fc:
	qm = *(*int32)(unsafe.Add(a, uint32(qi)+4))
	if wt-hF <= qm {
		dh = gF
		goto J
	}
	agU = *(*int32)(unsafe.Add(a, uint32(qi)))
	wy = 0
	if qm == wy {
		wC = wy
		goto fd
	}
	wz = gF
	wA = agU
	DM = qm
oX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(wz))))
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(wA))))
	if DN == DO {
		goto oY
	}
	wC = DN - DO
fd:
	if wC != 0 {
		dh = gF
		goto J
	}
	qn = int32(*(*int8)(unsafe.Add(a, uint32(qm+kh+hF))))
	DQ = 255
	if base.B2i32(uint32((qn-48)&DQ) < 10)|base.B2i32(uint32((qn&-33-65)&DQ) < 26)|(base.B2i32(qn == 95)|base.B2i32(qn < 0)) != 0 {
		dh = gF
		goto J
	}
	if qk != 3 {
		goto oZ
	}
	agV = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	Fn2776(m, agV, 8499854, 0)
	a = m.M
	c = m.StepsLeft
	agW = m.ExcPending
	if agW != 0 {
		goto c
	}
	if g != 0 {
		eL = d
		eM = f
		goto E
	}
	agX = *(*int32)(unsafe.Add(a, _consts[1]))
	mb = agX
o0:
	agY = int32(*(*uint8)(unsafe.Add(a, uint32(mb-l9-2))))
	if agY == 13 {
		goto o1
	}
o2:
	DR = 1
o3:
	DS = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(DS)
	ag0 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ag0 == DS {
		goto o4
	}
	DT = mb - l9
	*(*int32)(unsafe.Add(a, _consts[1])) = DT
	DU = DT
o5:
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	ag1 = *(*int32)(unsafe.Add(a, _consts[2]))
	qo = ag1
	wE = DU
	mc = DR
	goto fa
oE:
	agQ = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if agQ != 10 {
		kh = eh
		goto bL
	}
	DG = dh + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = DG
	kh = DG
	goto bL
oR:
	wu = wt
	goto oS
oV:
	ww = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gF + ww
	if wv == 9 {
		goto o6
	}
	DI = ww
o7:
	hF = hF + ww
	qk = DI | qk
	goto oT
o6:
	DI = 2
	goto o7
oW:
	*(*int32)(unsafe.Add(a, _consts[5])) = bW - b
	agR = *(*int32)(unsafe.Add(a, _consts[0]))
	ma = b
	ql = agR
o8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(ma) < uint32(bW)) {
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
		goto T
	}
	agS = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	switch agS - 10 {
	case 0:
		goto fe
	default:
		wx = ql
	case 3:
		goto o9
	}
ff:
	ma = ma + 1
	ql = wx
	goto o8
fe:
	DJ = ql + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = DJ
	wx = DJ
	goto ff
o9:
	agT = int32(*(*uint8)(unsafe.Add(a, uint32(ma+1))))
	if agT == 10 {
		wx = ql
		goto ff
	}
	goto fe
oY:
	wB = 1
	DP = DM - wB
	if DP != 0 {
		wz = wz + wB
		wA = wA + wB
		DM = DP
		goto oX
	}
	wC = wy
	goto fd
oZ:
	mb = hF + kh
	goto o0
o1:
	agZ = int32(*(*uint8)(unsafe.Add(a, uint32(mb+(l9^-1)))))
	if agZ == 10 {
		DR = 2
		goto o3
	}
	goto o2
o4:
	*(*int32)(unsafe.Add(a, _consts[28])) = l9
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(base.B2i32(qk == 1))
	DU = mb
	goto o5
oH:
	base.MemoryCopy(m, wF, qo, md)
	goto oI
bM:
	ahe = *(*int32)(unsafe.Add(a, _consts[5]))
	ahf = *(*int32)(unsafe.Add(a, _consts[0]))
	me = wG
	qp = ahf
pa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(wG+(ahe-mc)) <= uint32(me) {
		goto T
	}
	ahg = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	switch ahg - 10 {
	case 0:
		goto fg
	default:
		wH = qp
	case 3:
		goto pb
	}
fh:
	me = me + 1
	qp = wH
	goto pa
fg:
	D1 = qp + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = D1
	wH = D1
	goto fh
pb:
	ahh = int32(*(*uint8)(unsafe.Add(a, uint32(me+1))))
	if ahh == 10 {
		wH = qp
		goto fh
	}
	goto fg
bO:
	*(*int32)(unsafe.Add(a, _consts[5])) = mg + 2
	h0 = 1
	goto U
P:
	*(*int32)(unsafe.Add(a, _consts[1])) = eU + 1
	goto bO
pc:
	Ee = eU + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ee
	ahs = int32(*(*uint8)(unsafe.Add(a, uint32(Ee))))
	if ahs != 62 {
		goto P
	}
	Ef = eU + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Ef
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(Ef))))
	if uint32(mj) <= 95 {
		goto pd
	}
	Eg = mj - 96
	if 31 < uint32(Eg) {
		goto bP
	}
	if int32(1)<<(uint(Eg)%32)&-134217727 != 0 {
		goto P
	}
bP:
	dP = eU
	dQ = iW
	goto B
pe:
	Ed = mi - 96
	if 31 < uint32(Ed) {
		dP = eU
		dQ = iW
		goto B
	}
	if int32(1)<<(uint(Ed)%32)&-134217727 != 0 {
		goto P
	}
	dP = eU
	dQ = iW
	goto B
pf:
	Ec = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = mg + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = eU + Ec
	m.StepsLeft = c - 1
	Fn374(m, 6)
	a = m.M
	c = m.StepsLeft
	ahr = m.ExcPending
	if ahr != 0 {
		goto c
	}
	h0 = Ec
	goto U
pg:
	Eb = eU + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Eb
	ahq = int32(*(*uint8)(unsafe.Add(a, uint32(Eb))))
	if ahq == 45 {
		goto pc
	}
	goto P
l4:
	D9 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = D9
	ahm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ahm != 36 {
		gG = D9
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn374(m, 0)
	a = m.M
	c = m.StepsLeft
	ahn = m.ExcPending
	if ahn != 0 {
		goto c
	}
	Ea = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Ea
	aho = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aho + Ea
	m.StepsLeft = c - 1
	Fn375(m, 123)
	a = m.M
	c = m.StepsLeft
	ahp = m.ExcPending
	if ahp != 0 {
		goto c
	}
	ai = 401
	ak = d
	am = f
	goto f
l3:
	mf = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mf
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(hG) <= 95 {
		goto ph
	}
	if uint32(hG) <= 122 {
		goto pi
	}
	if hG == 123 {
		goto pj
	}
	if 0 <= base.I32_extend8_s(hG) {
		gG = mf
		goto aG
	}
bQ:
	D5 = 0
	mg = D5
pk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D6 = b + mg
	wI = D6 + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = wI
	*(*int32)(unsafe.Add(a, _consts[1])) = wI
	if uint32(a3) <= uint32(D6+6) {
		h = D5
		i = d
		goto b
	}
	iW = mg + 1
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(wI))))
	ahi = int32(*(*int8)(unsafe.Add(a, uint32(mh)+uint32(_consts[19]))))
	if ahi < 0 {
		mg = iW
		goto pk
	}
	eU = b + iW
	if uint32(mh) <= 62 {
		goto pl
	}
	if mh == 63 {
		goto pg
	}
	if uint32((mh-65)&255) < 27 {
		goto pf
	}
	goto bO
l2:
	D2 = 34
	if qq != D2 {
		goto l5
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	D3 = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = D3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + D3
	ai = D2
	ak = d
	am = f
	goto f
pj:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn374(m, 5)
	a = m.M
	c = m.StepsLeft
	ahk = m.ExcPending
	if ahk != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn375(m, 123)
	a = m.M
	c = m.StepsLeft
	ahl = m.ExcPending
	if ahl != 0 {
		goto c
	}
	ai = 400
	ak = d
	am = f
	goto f
ph:
	if uint32(hG) < 65 {
		gG = mf
		goto aG
	}
	if uint32(hG) < 91 {
		goto bQ
	}
	if hG != 95 {
		gG = mf
		goto aG
	}
	goto bQ
pi:
	if hG == 96 {
		gG = mf
		goto aG
	}
	goto bQ
pl:
	if mh != 45 {
		goto bO
	}
	D7 = eU + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = D7
	ahj = int32(*(*uint8)(unsafe.Add(a, uint32(D7))))
	if ahj != 62 {
		goto P
	}
	D8 = eU + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = D8
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(D8))))
	if 95 < uint32(mi) {
		goto pe
	}
	if uint32(mi) < 65 {
		goto P
	}
	if uint32(mi) < 91 {
		dP = eU
		dQ = iW
		goto B
	}
	if mi != 95 {
		goto P
	}
	dP = eU
	dQ = iW
	goto B
pd:
	if uint32(mj) < 65 {
		goto P
	}
	if uint32(mj) < 91 {
		goto bP
	}
	if mj != 95 {
		goto P
	}
	goto bP
l6:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	Ei = b + Eh
	*(*int32)(unsafe.Add(a, _consts[1])) = Ei
	wN = Ei
	goto eJ
l7:
	m.StepsLeft = c - 1
	aht = Fn371(m)
	a = m.M
	c = m.StepsLeft
	ahu = m.ExcPending
	if ahu != 0 {
		goto c
	}
	if aht != 0 {
		goto pm
	}
	Ej = 0
pn:
	if g != 0 {
		goto po
	}
	Ek = 0
pp:
	ai = Ek
	ak = d
	am = f
	goto f
pm:
	Ej = 412
	goto pn
po:
	Ek = Ej
	goto pp
eH:
	Em = El
	En = 1
	goto l8
l9:
	Ep = Eo + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ep
	wJ = Ep
	wK = 1
	goto eI
pq:
	wJ = gf
	wK = 0
	Eo = eV
	goto eI
mb:
	if uint32(bW) <= uint32(gf) {
		eV = gf
		goto aH
	}
	goto pq
ma:
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	wM = base.I32_extend8_s(Eq)
	if base.B2i32(wM < 0)|base.B2i32(uint32((Eq&-33-65)&255) < 26)|base.B2i32(wM == 95) != 0 {
		goto bx
	}
	if wM&255 != 123 {
		eV = gf
		goto aH
	}
	goto bx
mc:
	Es = 412
	goto md
lY:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	EH = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = EH
	*(*int32)(unsafe.Add(a, _consts[1])) = b + EH
	ai = Et
	ak = d
	am = f
	goto f
pr:
	EG = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = ml + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = eW + EG
	m.StepsLeft = c - 1
	Fn374(m, 6)
	a = m.M
	c = m.StepsLeft
	ahJ = m.ExcPending
	if ahJ != 0 {
		goto c
	}
	h0 = EG
	goto U
ps:
	ED = eW + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = ED
	ahI = int32(*(*uint8)(unsafe.Add(a, uint32(ED))))
	if ahI != 62 {
		goto N
	}
	EE = eW + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = EE
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(EE))))
	if uint32(mo) <= 95 {
		goto pt
	}
	EF = mo - 96
	if 31 < uint32(EF) {
		goto bR
	}
	if int32(1)<<(uint(EF)%32)&-134217727 != 0 {
		goto N
	}
bR:
	dP = eW
	dQ = iX
	goto B
pu:
	EC = mn - 96
	if 31 < uint32(EC) {
		dP = eW
		dQ = iX
		goto B
	}
	if int32(1)<<(uint(EC)%32)&-134217727 != 0 {
		goto N
	}
	dP = eW
	dQ = iX
	goto B
pv:
	EB = eW + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = EB
	ahH = int32(*(*uint8)(unsafe.Add(a, uint32(EB))))
	if ahH == 45 {
		goto ps
	}
	goto N
lZ:
	Ez = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ez
	ahD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ahD != 36 {
		gH = Ez
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn374(m, 0)
	a = m.M
	c = m.StepsLeft
	ahE = m.ExcPending
	if ahE != 0 {
		goto c
	}
	EA = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = EA
	ahF = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ahF + EA
	m.StepsLeft = c - 1
	Fn375(m, 123)
	a = m.M
	c = m.StepsLeft
	ahG = m.ExcPending
	if ahG != 0 {
		goto c
	}
	ai = 401
	ak = d
	am = f
	goto f
pw:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn374(m, 5)
	a = m.M
	c = m.StepsLeft
	ahB = m.ExcPending
	if ahB != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn375(m, 123)
	a = m.M
	c = m.StepsLeft
	ahC = m.ExcPending
	if ahC != 0 {
		goto c
	}
	ai = 400
	ak = d
	am = f
	goto f
a9:
	Ev = 0
	ml = Ev
px:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ew = b + ml
	wO = Ew + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = wO
	*(*int32)(unsafe.Add(a, _consts[1])) = wO
	if uint32(a3) <= uint32(Ew+6) {
		h = Ev
		i = d
		goto b
	}
	iX = ml + 1
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(wO))))
	ahz = int32(*(*int8)(unsafe.Add(a, uint32(mm)+uint32(_consts[19]))))
	if ahz < 0 {
		ml = iX
		goto px
	}
	eW = b + iX
	if uint32(mm) <= 62 {
		goto py
	}
	if mm == 63 {
		goto pv
	}
	if uint32((mm-65)&255) < 27 {
		goto pr
	}
	goto bw
pz:
	if uint32(hH) <= 122 {
		goto pA
	}
	if hH == 123 {
		goto pw
	}
	if 0 <= base.I32_extend8_s(hH) {
		gH = mk
		goto ak
	}
	goto a9
lX:
	if qr != 36 {
		goto l0
	}
	mk = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mk
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 95 < uint32(hH) {
		goto pz
	}
	if uint32(hH) < 65 {
		gH = mk
		goto ak
	}
	if uint32(hH) < 91 {
		goto a9
	}
	if hH != 95 {
		gH = mk
		goto ak
	}
	goto a9
pA:
	if hH == 96 {
		gH = mk
		goto ak
	}
	goto a9
py:
	if mm != 45 {
		goto bw
	}
	Ex = eW + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ex
	ahA = int32(*(*uint8)(unsafe.Add(a, uint32(Ex))))
	if ahA != 62 {
		goto N
	}
	Ey = eW + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ey
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(Ey))))
	if 95 < uint32(mn) {
		goto pu
	}
	if uint32(mn) < 65 {
		goto N
	}
	if uint32(mn) < 91 {
		dP = eW
		dQ = iX
		goto B
	}
	if mn != 95 {
		goto N
	}
	dP = eW
	dQ = iX
	goto B
pt:
	if uint32(mo) < 65 {
		goto N
	}
	if uint32(mo) < 91 {
		goto bR
	}
	if mo != 95 {
		goto N
	}
	goto bR
lO:
	m.StepsLeft = c - 1
	ahL = Fn371(m)
	a = m.M
	c = m.StepsLeft
	ahM = m.ExcPending
	if ahM != 0 {
		goto c
	}
	if ahL != 0 {
		goto pB
	}
	EI = 0
pC:
	if g != 0 {
		goto pD
	}
	EJ = 0
pE:
	ai = EJ
	ak = d
	am = f
	goto f
pB:
	EI = 412
	goto pC
pD:
	EJ = EI
	goto pE
eF:
	EL = EK
	EM = 1
	goto lP
lQ:
	EO = EN + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = EO
	qt = EO
	wP = 1
	goto eG
aM:
	ki = kj
	qu = qu + 1
	goto lR
pF:
	qt = kj
	wP = 0
	EN = ki
	goto eG
lS:
	kj = ki + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = kj
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	switch wQ - 92 {
	case 0:
		goto pG
	case 1, 2, 3:
		goto aM
	case 4:
		goto bS
	default:
	}
	if wQ != 36 {
		goto pH
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	wR = base.I32_extend8_s(EP)
	if base.B2i32(wR < 0)|base.B2i32(uint32((EP&-33-65)&255) < 26)|base.B2i32(wR == 95) != 0 {
		goto bS
	}
	if wR&255 != 123 {
		goto aM
	}
bS:
	*(*int32)(unsafe.Add(a, _consts[1])) = ki
	goto lT
pI:
	ahO = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	if ahO != 36 {
		goto aM
	}
	goto bS
pG:
	if uint32(kj) < uint32(bW) {
		goto pF
	}
	goto aM
pH:
	if wQ == 123 {
		goto pI
	}
	goto aM
lU:
	EQ = 412
	goto lV
lK:
	qw = b + 1
pJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = qw
	wS = qw + 1
	if uint32(a3) <= uint32(wS) {
		h = qv
		i = d
		goto b
	}
	ahS = int32(*(*uint8)(unsafe.Add(a, uint32(qw))))
	ahT = int32(*(*uint8)(unsafe.Add(a, uint32(ahS)+uint32(_consts[18]))))
	if ahT&64 != 0 {
		qw = wS
		goto pJ
	}
	aeb = wS
	goto cb
fi:
	w0 = E6 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = w0
	E7 = w0 - b
	*(*int32)(unsafe.Add(a, _consts[5])) = E7
	mt = w0
	w1 = E7
pK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(mt) {
		goto fj
	}
	w2 = mt + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = w2
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(mt))))
	if E8 != 63 {
		goto pL
	}
	aik = int32(*(*uint8)(unsafe.Add(a, uint32(w2))))
	if aik == 62 {
		goto fk
	}
pM:
	mt = w2
	w1 = w1 + 1
	goto pK
M:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	E5 = 11164580
	m.StepsLeft = c - 1
	aii = Fn61(m, E5)
	a = m.M
	c = m.StepsLeft
	aij = *(*int32)(unsafe.Add(a, uint32(aii)))
	*(*int32)(unsafe.Add(a, _consts[3])) = aij
	m.StepsLeft = c - 1
	Fn62(m, E5)
	a = m.M
	c = m.StepsLeft
	goto at
pN:
	qx = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = qx
	*(*int32)(unsafe.Add(a, _consts[1])) = qx
	ah1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ah1 == 42 {
		goto pO
	}
pP:
	mp = qx
fl:
	qA = mp - b
	*(*int32)(unsafe.Add(a, _consts[5])) = qA
	ah2 = base.B2i32(uint32(qA) < 3)
	if uint32(qA) < 3 {
		qB = bW
		wV = mp
		goto fm
	}
	mq = *(*int32)(unsafe.Add(a, _consts[12]))
	if mq == 0 {
		qB = bW
		wV = mp
		goto fm
	}
	ah3 = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+4)))
	if ah3&64 != 0 {
		goto fn
	}
	ah4 = *(*int32)(unsafe.Add(a, uint32(mq)))
	E1 = ah4 - 1
	*(*int32)(unsafe.Add(a, uint32(mq))) = E1
	if E1 != 0 {
		goto fn
	}
	m.StepsLeft = c - 1
	Fn4610(m, mq)
	a = m.M
	c = m.StepsLeft
	ah5 = m.ExcPending
	if ah5 != 0 {
		goto c
	}
fn:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	ah6 = *(*int32)(unsafe.Add(a, _consts[1]))
	ah7 = *(*int32)(unsafe.Add(a, _consts[4]))
	qB = ah7
	wV = ah6
fm:
	kl = wV
fo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(qB) <= uint32(kl) {
		wW = kl
		goto pQ
	}
	mr = kl + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mr
	ah8 = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	if ah8 != 42 {
		kl = mr
		goto fo
	}
	ah9 = int32(*(*uint8)(unsafe.Add(a, uint32(mr))))
	if ah9 != 47 {
		kl = mr
		goto fo
	}
	wW = mr
pQ:
	if uint32(wW) < uint32(qB) {
		goto pR
	}
	aia = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d))) = aia
	aib = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	aic = Fn2795(m, aib, 0, 8513534, d)
	a = m.M
	c = m.StepsLeft
	aid = m.ExcPending
	if aid != 0 {
		goto c
	}
	if g != 0 {
		eL = d
		eM = f
		goto E
	}
	aie = *(*int32)(unsafe.Add(a, _consts[1]))
	wX = aie
pS:
	wY = *(*int32)(unsafe.Add(a, _consts[2]))
	E3 = wX - wY
	*(*int32)(unsafe.Add(a, _consts[5])) = E3
	aif = *(*int32)(unsafe.Add(a, _consts[0]))
	ms = wY
	qC = aif
pT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ms) < uint32(wX) {
		goto pU
	}
	if uint32(qA) < 3 {
		uX = F
		pG = g
		uY = hw
		uZ = U
		u0 = dy
		pH = d
		u1 = p
		u2 = cT
		u3 = T
		u4 = s
		u5 = q
		pI = f
		u6 = c1
		u7 = dp
		u8 = dg
		vs = do
		goto aV
	}
	abV = F
	z9 = g
	abW = hw
	abX = U
	abY = wY
	lw = E3
	abZ = dy
	Aa = d
	ab0 = p
	ab1 = cT
	ab2 = T
	ab3 = s
	ab4 = q
	Ab = f
	ab5 = c1
	ab6 = dp
	ab7 = dg
	ael = do
	goto cx
pV:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	ah0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ah0 != 62 {
		goto M
	}
	EZ = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = EZ
	*(*int32)(unsafe.Add(a, _consts[1])) = b + EZ
	ai = 389
	ak = d
	am = f
	goto f
pW:
	EX = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = EX
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if EY == 42 {
		goto pN
	}
	if EY == 47 {
		E6 = EX
		goto fi
	}
	goto M
lL:
	if uint32(eX) <= 45 {
		goto pX
	}
	if eX == 47 {
		goto pW
	}
	if eX != 63 {
		goto M
	}
	ES = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ES
	*(*int32)(unsafe.Add(a, _consts[1])) = ES
	ahU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ahU != 45 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	ahV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ahV != 62 {
		goto M
	}
	ET = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = ET
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ET
	ai = 390
	ak = d
	am = f
	goto f
pX:
	if eX == 45 {
		goto pV
	}
	if eX != 35 {
		goto M
	}
	E6 = b
	goto fi
lM:
	if eX == 64 {
		goto M
	}
	if base.B2i32(eX == 95)|base.B2i32(uint32(eX) < 91) != 0 {
		goto eE
	}
	goto M
pO:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(qy) <= 12 {
		goto pY
	}
	if qy == 32 {
		goto fp
	}
	if qy != 13 {
		goto fq
	}
fp:
	kk = ER
pZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kk
	E0 = kk + 1
	if uint32(a3) <= uint32(E0) {
		h = qv
		i = d
		goto b
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	if uint32(qz) <= 12 {
		goto p0
	}
	if qz == 13 {
		goto fr
	}
	if qz != 32 {
		mp = kk
		goto fl
	}
fr:
	kk = E0
	goto pZ
fq:
	*(*int32)(unsafe.Add(a, _consts[1])) = qx
	goto pP
pY:
	if uint32((qy-9)&255) < 2 {
		goto fp
	}
	goto fq
p0:
	if 1 < uint32((qz-9)&255) {
		mp = kk
		goto fl
	}
	goto fr
pR:
	E2 = wW + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = E2
	wX = E2
	goto pS
pU:
	aig = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	switch aig - 10 {
	case 0:
		goto fs
	default:
		wZ = qC
	case 3:
		goto p1
	}
ft:
	ms = ms + 1
	qC = wZ
	goto pT
fs:
	E4 = qC + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = E4
	wZ = E4
	goto ft
p1:
	aih = int32(*(*uint8)(unsafe.Add(a, uint32(ms+1))))
	if aih == 10 {
		wZ = qC
		goto ft
	}
	goto fs
fj:
	*(*int32)(unsafe.Add(a, _consts[5])) = w1
	uX = F
	pG = g
	uY = hw
	uZ = U
	u0 = dy
	pH = d
	u1 = p
	u2 = cT
	u3 = T
	u4 = s
	u5 = q
	pI = f
	u6 = c1
	u7 = dp
	u8 = dg
	vs = do
	goto aV
p2:
	*(*int32)(unsafe.Add(a, _consts[1])) = mt
	goto fj
fk:
	goto p2
pL:
	switch E8 - 10 {
	case 0, 3:
		goto fk
	default:
		goto pM
	}
p3:
	aw = mD
	av = qN
	ax = 82
	goto i
p4:
	aw = my
	av = qI
	ax = 96
	goto i
p5:
	aw = mB
	av = qL
	ax = 95
	goto i
p6:
	aw = mC
	av = qM
	ax = 93
	goto i
p7:
	aw = mA
	av = qK
	ax = 87
	goto i
p8:
	if Hw == 92 {
		goto p3
	}
	abO = g
	abP = mD
	abQ = d
	abR = f
	goto cA
p9:
	aw = mv
	av = qF
	ax = 81
	goto i
qa:
	aw = mz
	av = qJ
	ax = 75
	goto i
qb:
	aw = mu
	av = qE
	ax = 74
	goto i
eD:
	Hl = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Hl
	*(*int32)(unsafe.Add(a, _consts[1])) = Hl
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Hm&223 != 82 {
		e = Hm
		goto a
	}
	Hn = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Hn
	*(*int32)(unsafe.Add(a, _consts[1])) = Hn
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ho&223 != 65 {
		e = Ho
		goto a
	}
	Hp = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Hp
	*(*int32)(unsafe.Add(a, _consts[1])) = Hp
	Hq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Hq&223 != 73 {
		e = Hq
		goto a
	}
	Hr = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Hr
	*(*int32)(unsafe.Add(a, _consts[1])) = Hr
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Hs&223 != 84 {
		e = Hs
		goto a
	}
	Ht = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Ht
	*(*int32)(unsafe.Add(a, _consts[1])) = Ht
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Hu != 95 {
		e = Hu
		goto a
	}
	Hv = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Hv
	*(*int32)(unsafe.Add(a, _consts[1])) = Hv
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if qN != 95 {
		e = qN
		goto a
	}
	mD = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = mD
	*(*int32)(unsafe.Add(a, _consts[1])) = mD
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aiu = int32(*(*int8)(unsafe.Add(a, uint32(Hw)+uint32(_consts[16]))))
	if 0 <= aiu {
		goto p8
	}
	at = mD
	au = qN
	goto h
eC:
	G3 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = G3
	*(*int32)(unsafe.Add(a, _consts[1])) = G3
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if G4&223 != 82 {
		e = G4
		goto a
	}
	G5 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = G5
	*(*int32)(unsafe.Add(a, _consts[1])) = G5
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G6&223 != 79 {
		e = G6
		goto a
	}
	G7 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = G7
	*(*int32)(unsafe.Add(a, _consts[1])) = G7
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if G8&223 != 80 {
		e = G8
		goto a
	}
	G9 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = G9
	*(*int32)(unsafe.Add(a, _consts[1])) = G9
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Ha&223 != 69 {
		e = Ha
		goto a
	}
	Hb = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Hb
	*(*int32)(unsafe.Add(a, _consts[1])) = Hb
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Hc&223 != 82 {
		e = Hc
		goto a
	}
	Hd = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Hd
	*(*int32)(unsafe.Add(a, _consts[1])) = Hd
	He = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if He&223 != 84 {
		e = He
		goto a
	}
	Hf = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Hf
	*(*int32)(unsafe.Add(a, _consts[1])) = Hf
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Hg&223 != 89 {
		e = Hg
		goto a
	}
	Hh = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = Hh
	*(*int32)(unsafe.Add(a, _consts[1])) = Hh
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Hi != 95 {
		e = Hi
		goto a
	}
	Hj = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = Hj
	*(*int32)(unsafe.Add(a, _consts[1])) = Hj
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if qM != 95 {
		e = qM
		goto a
	}
	mC = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = mC
	*(*int32)(unsafe.Add(a, _consts[1])) = mC
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ait = int32(*(*int8)(unsafe.Add(a, uint32(Hk)+uint32(_consts[16]))))
	if ait < 0 {
		at = mC
		au = qM
		goto h
	}
	if Hk == 92 {
		goto p6
	}
	Yz = g
	z1 = b
	YA = mC
	YB = d
	YC = f
	goto de
eB:
	GI = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = GI
	*(*int32)(unsafe.Add(a, _consts[1])) = GI
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if GJ&223 != 65 {
		e = GJ
		goto a
	}
	GK = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = GK
	*(*int32)(unsafe.Add(a, _consts[1])) = GK
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if GL&223 != 77 {
		e = GL
		goto a
	}
	GM = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = GM
	*(*int32)(unsafe.Add(a, _consts[1])) = GM
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if GN&223 != 69 {
		e = GN
		goto a
	}
	GO = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = GO
	*(*int32)(unsafe.Add(a, _consts[1])) = GO
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if GP&223 != 83 {
		e = GP
		goto a
	}
	GQ = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = GQ
	*(*int32)(unsafe.Add(a, _consts[1])) = GQ
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if GR&223 != 80 {
		e = GR
		goto a
	}
	GS = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = GS
	*(*int32)(unsafe.Add(a, _consts[1])) = GS
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if GT&223 != 65 {
		e = GT
		goto a
	}
	GU = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = GU
	*(*int32)(unsafe.Add(a, _consts[1])) = GU
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if GV&223 != 67 {
		e = GV
		goto a
	}
	GW = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = GW
	*(*int32)(unsafe.Add(a, _consts[1])) = GW
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if GX&223 != 69 {
		e = GX
		goto a
	}
	GY = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = GY
	*(*int32)(unsafe.Add(a, _consts[1])) = GY
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if GZ != 95 {
		e = GZ
		goto a
	}
	G1 = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = G1
	*(*int32)(unsafe.Add(a, _consts[1])) = G1
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if qL != 95 {
		e = qL
		goto a
	}
	mB = b + 13
	*(*int32)(unsafe.Add(a, _consts[15])) = mB
	*(*int32)(unsafe.Add(a, _consts[1])) = mB
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ais = int32(*(*int8)(unsafe.Add(a, uint32(G2)+uint32(_consts[16]))))
	if ais < 0 {
		at = mB
		au = qL
		goto h
	}
	if G2 == 92 {
		goto p5
	}
	VA = g
	VB = mB
	VC = d
	VD = f
	goto dM
eA:
	Gu = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Gu
	*(*int32)(unsafe.Add(a, _consts[1])) = Gu
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Gv&223 != 69 {
		e = Gv
		goto a
	}
	Gw = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Gw
	*(*int32)(unsafe.Add(a, _consts[1])) = Gw
	Gx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Gx&223 != 84 {
		e = Gx
		goto a
	}
	Gy = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Gy
	*(*int32)(unsafe.Add(a, _consts[1])) = Gy
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Gz&223 != 72 {
		e = Gz
		goto a
	}
	GA = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = GA
	*(*int32)(unsafe.Add(a, _consts[1])) = GA
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if GB&223 != 79 {
		e = GB
		goto a
	}
	GC = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = GC
	*(*int32)(unsafe.Add(a, _consts[1])) = GC
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if GD&223 != 68 {
		e = GD
		goto a
	}
	GE = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = GE
	*(*int32)(unsafe.Add(a, _consts[1])) = GE
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if GF != 95 {
		e = GF
		goto a
	}
	GG = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = GG
	*(*int32)(unsafe.Add(a, _consts[1])) = GG
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if qK != 95 {
		e = qK
		goto a
	}
	mA = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = mA
	*(*int32)(unsafe.Add(a, _consts[1])) = mA
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	air = int32(*(*int8)(unsafe.Add(a, uint32(GH)+uint32(_consts[16]))))
	if air < 0 {
		at = mA
		au = qK
		goto h
	}
	if GH == 92 {
		goto p7
	}
	Yu = g
	Yv = mA
	Yw = d
	Yx = f
	goto df
ez:
	Gk = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Gk
	*(*int32)(unsafe.Add(a, _consts[1])) = Gk
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Gl&223 != 73 {
		e = Gl
		goto a
	}
	Gm = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Gm
	*(*int32)(unsafe.Add(a, _consts[1])) = Gm
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Gn&223 != 78 {
		e = Gn
		goto a
	}
	Go = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Go
	*(*int32)(unsafe.Add(a, _consts[1])) = Go
	Gp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Gp&223 != 69 {
		e = Gp
		goto a
	}
	Gq = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Gq
	*(*int32)(unsafe.Add(a, _consts[1])) = Gq
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Gr != 95 {
		e = Gr
		goto a
	}
	Gs = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Gs
	*(*int32)(unsafe.Add(a, _consts[1])) = Gs
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if qJ != 95 {
		e = qJ
		goto a
	}
	mz = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = mz
	*(*int32)(unsafe.Add(a, _consts[1])) = mz
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aiq = int32(*(*int8)(unsafe.Add(a, uint32(Gt)+uint32(_consts[16]))))
	if aiq < 0 {
		at = mz
		au = qJ
		goto h
	}
	if Gt == 92 {
		goto qa
	}
	Yp = g
	Yq = mz
	Yr = d
	Ys = f
	goto dg
ey:
	FW = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = FW
	*(*int32)(unsafe.Add(a, _consts[1])) = FW
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if FX&223 != 65 {
		e = FX
		goto a
	}
	FY = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = FY
	*(*int32)(unsafe.Add(a, _consts[1])) = FY
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if FZ&223 != 76 {
		e = FZ
		goto a
	}
	F0 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = F0
	*(*int32)(unsafe.Add(a, _consts[1])) = F0
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if F1&223 != 84 {
		e = F1
		goto a
	}
	F2 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = F2
	*(*int32)(unsafe.Add(a, _consts[1])) = F2
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if F3 != 95 {
		e = F3
		goto a
	}
	F4 = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = F4
	*(*int32)(unsafe.Add(a, _consts[1])) = F4
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if F5&223 != 67 {
		e = F5
		goto a
	}
	F6 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = F6
	*(*int32)(unsafe.Add(a, _consts[1])) = F6
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F7&223 != 79 {
		e = F7
		goto a
	}
	F8 = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = F8
	*(*int32)(unsafe.Add(a, _consts[1])) = F8
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if F9&223 != 77 {
		e = F9
		goto a
	}
	Ga = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = Ga
	*(*int32)(unsafe.Add(a, _consts[1])) = Ga
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Gb&223 != 80 {
		e = Gb
		goto a
	}
	Gc = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = Gc
	*(*int32)(unsafe.Add(a, _consts[1])) = Gc
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if Gd&223 != 73 {
		e = Gd
		goto a
	}
	Ge = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = Ge
	*(*int32)(unsafe.Add(a, _consts[1])) = Ge
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Gf&223 != 76 {
		e = Gf
		goto a
	}
	Gg = b + 13
	*(*int32)(unsafe.Add(a, _consts[15])) = Gg
	*(*int32)(unsafe.Add(a, _consts[1])) = Gg
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if Gh&223 != 69 {
		e = Gh
		goto a
	}
	Gi = b + 14
	*(*int32)(unsafe.Add(a, _consts[15])) = Gi
	*(*int32)(unsafe.Add(a, _consts[1])) = Gi
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if qI&223 != 82 {
		e = qI
		goto a
	}
	my = b + 15
	*(*int32)(unsafe.Add(a, _consts[15])) = my
	*(*int32)(unsafe.Add(a, _consts[1])) = my
	Gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aip = int32(*(*int8)(unsafe.Add(a, uint32(Gj)+uint32(_consts[16]))))
	if aip < 0 {
		at = my
		au = qI
		goto h
	}
	if Gj == 92 {
		goto p4
	}
	Yk = g
	Yl = my
	Ym = d
	Yn = f
	goto dh
fu:
	FF = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = FF
	*(*int32)(unsafe.Add(a, _consts[1])) = FF
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if FG&223 != 78 {
		e = FG
		goto a
	}
	FH = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = FH
	*(*int32)(unsafe.Add(a, _consts[1])) = FH
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if FI&223 != 67 {
		e = FI
		goto a
	}
	FJ = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = FJ
	*(*int32)(unsafe.Add(a, _consts[1])) = FJ
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if FK&223 != 84 {
		e = FK
		goto a
	}
	FL = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = FL
	*(*int32)(unsafe.Add(a, _consts[1])) = FL
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if FM&223 != 73 {
		e = FM
		goto a
	}
	FN = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = FN
	*(*int32)(unsafe.Add(a, _consts[1])) = FN
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if FO&223 != 79 {
		e = FO
		goto a
	}
	FP = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = FP
	*(*int32)(unsafe.Add(a, _consts[1])) = FP
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if FQ&223 != 78 {
		e = FQ
		goto a
	}
	FR = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = FR
	*(*int32)(unsafe.Add(a, _consts[1])) = FR
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if FS != 95 {
		e = FS
		goto a
	}
	FT = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = FT
	*(*int32)(unsafe.Add(a, _consts[1])) = FT
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if qH != 95 {
		e = qH
		goto a
	}
	mx = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = mx
	*(*int32)(unsafe.Add(a, _consts[1])) = mx
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aio = int32(*(*int8)(unsafe.Add(a, uint32(FU)+uint32(_consts[16]))))
	if aio < 0 {
		at = mx
		au = qH
		goto h
	}
	FV = 92
	if FU == FV {
		aw = mx
		av = qH
		ax = FV
		goto i
	}
	Yg = g
	z0 = b
	Yh = mx
	Yi = d
	Yj = f
	goto di
qc:
	if gI != 117 {
		e = gI
		goto a
	}
	goto fu
ew:
	Fx = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Fx
	*(*int32)(unsafe.Add(a, _consts[1])) = Fx
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Fy&223 != 73 {
		e = Fy
		goto a
	}
	Fz = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Fz
	*(*int32)(unsafe.Add(a, _consts[1])) = Fz
	FA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if FA&223 != 82 {
		e = FA
		goto a
	}
	FB = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = FB
	*(*int32)(unsafe.Add(a, _consts[1])) = FB
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if FC != 95 {
		e = FC
		goto a
	}
	FD = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = FD
	*(*int32)(unsafe.Add(a, _consts[1])) = FD
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if qG != 95 {
		e = qG
		goto a
	}
	mw = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = mw
	*(*int32)(unsafe.Add(a, _consts[1])) = mw
	FE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ain = int32(*(*int8)(unsafe.Add(a, uint32(FE)+uint32(_consts[16]))))
	if ain < 0 {
		at = mw
		au = qG
		goto h
	}
	if FE != 92 {
		abh = g
		abi = mw
		abj = d
		abk = f
		goto cH
	}
	aw = mw
	av = qG
	ax = 67
	goto i
ev:
	Fl = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Fl
	*(*int32)(unsafe.Add(a, _consts[1])) = Fl
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Fm&223 != 76 {
		e = Fm
		goto a
	}
	Fn = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Fn
	*(*int32)(unsafe.Add(a, _consts[1])) = Fn
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Fo&223 != 65 {
		e = Fo
		goto a
	}
	Fp = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Fp
	*(*int32)(unsafe.Add(a, _consts[1])) = Fp
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Fq&223 != 83 {
		e = Fq
		goto a
	}
	Fr = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Fr
	*(*int32)(unsafe.Add(a, _consts[1])) = Fr
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Fs&223 != 83 {
		e = Fs
		goto a
	}
	Ft = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Ft
	*(*int32)(unsafe.Add(a, _consts[1])) = Ft
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Fu != 95 {
		e = Fu
		goto a
	}
	Fv = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Fv
	*(*int32)(unsafe.Add(a, _consts[1])) = Fv
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if qF != 95 {
		e = qF
		goto a
	}
	mv = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = mv
	*(*int32)(unsafe.Add(a, _consts[1])) = mv
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aim = int32(*(*int8)(unsafe.Add(a, uint32(Fw)+uint32(_consts[16]))))
	if aim < 0 {
		at = mv
		au = qF
		goto h
	}
	if Fw == 92 {
		goto p9
	}
	Yb = g
	Yc = mv
	Yd = d
	Ye = f
	goto dj
ex:
	Fc = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Fc
	*(*int32)(unsafe.Add(a, _consts[1])) = Fc
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(gI) <= 85 {
		goto qd
	}
	if 105 < uint32(gI) {
		goto qc
	}
	if gI != 105 {
		e = gI
		goto a
	}
qe:
	Fd = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Fd
	*(*int32)(unsafe.Add(a, _consts[1])) = Fd
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Fe&223 != 76 {
		e = Fe
		goto a
	}
	Ff = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Ff
	*(*int32)(unsafe.Add(a, _consts[1])) = Ff
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Fg&223 != 69 {
		e = Fg
		goto a
	}
	Fh = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Fh
	*(*int32)(unsafe.Add(a, _consts[1])) = Fh
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Fi != 95 {
		e = Fi
		goto a
	}
	Fj = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Fj
	*(*int32)(unsafe.Add(a, _consts[1])) = Fj
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if qE != 95 {
		e = qE
		goto a
	}
	mu = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = mu
	*(*int32)(unsafe.Add(a, _consts[1])) = mu
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ail = int32(*(*int8)(unsafe.Add(a, uint32(Fk)+uint32(_consts[16]))))
	if ail < 0 {
		at = mu
		au = qE
		goto h
	}
	if Fk == 92 {
		goto qb
	}
	Xw = g
	Xx = mu
	Xy = d
	Xz = f
	goto dr
qd:
	if gI == 73 {
		goto qe
	}
	if gI == 85 {
		goto fu
	}
	e = gI
	goto a
bT:
	G = F
	t = g
	qO = w5
	iY = gJ
	H = mE
	aB = bW
	eY = w4
	E = bz
	I = dy
	k = d
	J = p
	K = cT
	L = T
	N = s
	O = q
	u = f
	P = c1
	Q = dp
	R = dg
	S = do
bU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch qO {
	case 0:
		goto qf
	case 1:
		goto qg
	default:
	}
	qP = iY + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qP
	if uint32(aB+32) <= uint32(iY+2) {
		cS = k
		goto u
	}
	HH = int32(*(*uint8)(unsafe.Add(a, uint32(qP))))
	if HH == 42 {
		goto qh
	}
	if HH != 47 {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = qP
	b3 = H
	cn = aB
	b4 = eY
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
s:
	aiE = *(*int32)(unsafe.Add(a, _consts[4]))
	jf = ct + 1
qi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jf
	if uint32(aiE+32) <= uint32(jf+1) {
		cS = bZ
		goto u
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	if uint32(rh) <= 10 {
		goto qj
	}
	if rh == 13 {
		dR = b1
		dS = b2
		dT = jf
		dU = b3
		dV = cn
		dW = b4
		dX = co
		dY = b5
		dZ = bZ
		d0 = b6
		d1 = b7
		d2 = b8
		d3 = b9
		d4 = ca
		d5 = cb
		d6 = cc
		d7 = cd
		d8 = ce
		eg = cl
		goto C
	}
qk:
	jf = jf + 1
	goto qi
lH:
	w4 = HF
	w5 = 2
	goto bT
ql:
	w4 = 50
	w5 = 1
	goto bT
bV:
	w4 = w3
	w5 = 0
	goto bT
lF:
	if uint32(gg) <= 12 {
		goto qm
	}
	HE = 50
	if gg == 13 {
		w3 = HE
		goto bV
	}
	if gg != 32 {
		o8 = g
		o9 = gJ
		pa = d
		pb = f
		goto az
	}
	w3 = HE
	goto bV
qm:
	if 2 <= uint32((gg-9)&255) {
		o8 = g
		o9 = gJ
		pa = d
		pb = f
		goto az
	}
	w3 = 50
	goto bV
lG:
	if gg != 35 {
		o8 = g
		o9 = gJ
		pa = d
		pb = f
		goto az
	}
	goto ql
C:
	G = dR
	t = dS
	qO = 0
	iY = dT
	H = dU
	aB = dV
	eY = dW
	E = dX
	I = dY
	k = dZ
	J = d0
	K = d1
	L = d2
	N = d3
	O = d4
	u = d5
	P = d6
	Q = d7
	R = d8
	S = eg
	goto bU
qn:
	if mI != 13 {
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	dR = G
	dS = t
	dT = c3
	dU = H
	dV = aB
	dW = bx
	dX = E
	dY = I
	dZ = k
	d0 = J
	d1 = K
	d2 = L
	d3 = N
	d4 = O
	d5 = u
	d6 = P
	d7 = Q
	d8 = R
	eg = S
	goto C
Y:
	fr = jb
	eJ = jc + 1
	fs = jd
	ft = je
	goto G
fv:
	*(*int32)(unsafe.Add(a, _consts[1])) = e1 + 1
	aiB = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+1)))
	if aiB&223 != 82 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = e1 + 2
	aiC = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+2)))
	if aiC&223 != 79 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = e1 + 3
	aiD = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+3)))
	if aiD&223 != 77 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	Is = e1 + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Is
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+4)))
	if uint32(ja) <= 94 {
		goto qo
	}
	if 96 < uint32(ja) {
		goto qp
	}
	if ja == 95 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	jb = e0
	jc = e1 + 4
	jd = e2
	je = e3
	goto Y
ao:
	b1 = G
	b2 = t
	ct = ks
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
fw:
	xd = Io
	re = Il
fx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if xd == 0 {
		goto qq
	}
	aiA = *(*int32)(unsafe.Add(a, _consts[4]))
	kr = re + 1
qr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kr
	Ir = kr + 1
	if uint32(aiA+32) <= uint32(Ir) {
		cS = kq
		goto u
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(kr))))
	if 42 < uint32(rg) {
		goto qs
	}
	if rg == 42 {
		kr = Ir
		goto qr
	}
	if rg == 0 {
		V = q0
		r = q1
		W = q2
		v = q3
		X = q4
		n = kq
		Y = q5
		Z = q6
		aa = q7
		ab = q8
		ac = q9
		o = ra
		ad = rb
		ae = rc
		af = rd
		ag = vp
		goto e
	}
qt:
	xd = 0
	re = kr
	goto fx
p:
	q0 = bA
	q1 = bB
	Il = bC
	q2 = bD
	Im = bE
	q3 = bF
	In = bG
	q4 = bH
	kq = bI
	q5 = bJ
	q6 = bK
	q7 = bL
	q8 = bM
	q9 = bN
	ra = bO
	rb = bP
	rc = bQ
	rd = bR
	vp = bS
	Io = 0
	goto fw
qu:
	switch iZ - 10 {
	case 0, 3:
		dR = G
		dS = t
		dT = c3
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	default:
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
qv:
	if gU&223 == 70 {
		hM = G
		e0 = t
		e1 = c4
		hN = H
		hO = 91
		hP = I
		e2 = k
		hQ = J
		hR = K
		hS = L
		hT = N
		hU = O
		e3 = u
		hV = P
		hW = Q
		hX = R
		iJ = S
		goto fv
	}
	fr = t
	eJ = c4
	fs = k
	ft = u
	goto G
fy:
	G = H3
	t = H4
	qO = 2
	iY = H5
	H = H6
	aB = H7
	eY = H8
	E = H9
	I = Ia
	k = Ib
	J = Ic
	K = Id
	L = Ie
	N = If
	O = Ig
	u = Ih
	P = Ii
	Q = Ij
	R = Ik
	S = aei
	goto bU
qg:
	cm = aB + 32
	w8 = iY
	km = eY
qw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mG = w8 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mG
	if uint32(cm) <= uint32(w8+2) {
		h = E
		i = k
		goto b
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	if uint32(mH) <= 12 {
		goto qx
	}
	if mH == 13 {
		goto fz
	}
	if mH == 91 {
		V = G
		r = t
		W = H
		v = km
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = mG
	b3 = H
	cn = aB
	b4 = km
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qf:
	w6 = *(*int32)(unsafe.Add(a, _consts[4]))
	mF = iY + 6
qy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	HG = mF - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = HG
	if uint32(w6+32) <= uint32(mF) {
		cS = k
		goto u
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(HG))))
	if uint32(gK) <= 34 {
		goto qz
	}
	w7 = mF - 5
	if uint32(gK) <= 69 {
		goto qA
	}
	if gK&223 != 70 {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	hM = G
	e0 = t
	e1 = w7
	hN = H
	hO = eY
	hP = I
	e2 = k
	hQ = J
	hR = K
	hS = L
	hT = N
	hU = O
	e3 = u
	hV = P
	hW = Q
	hX = R
	iJ = S
	goto fv
bW:
	mF = mF + 1
	goto qy
qz:
	if uint32(gK) <= 12 {
		goto qB
	}
	if gK == 13 {
		goto bW
	}
	if gK != 32 {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	goto bW
qB:
	if 1 < uint32((gK-9)&255) {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	goto bW
qA:
	if gK == 47 {
		H3 = G
		H4 = t
		H5 = w7
		H6 = H
		H7 = w6
		H8 = eY
		H9 = E
		Ia = I
		Ib = k
		Ic = J
		Id = K
		Ie = L
		If = N
		Ig = O
		Ih = u
		Ii = P
		Ij = Q
		Ik = R
		aei = S
		goto fy
	}
	if gK != 35 {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	qO = 1
	iY = w7
	aB = w6
	goto bU
qh:
	bA = G
	bB = t
	bC = qP
	bD = H
	bE = aB
	bF = eY
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
qC:
	if gU != 47 {
		fr = t
		eJ = c4
		fs = k
		ft = u
		goto G
	}
	aiy = *(*int32)(unsafe.Add(a, _consts[4]))
	H3 = G
	H4 = t
	H5 = c4
	H6 = H
	H7 = aiy
	H8 = H2
	H9 = E
	Ia = I
	Ib = k
	Ic = J
	Id = K
	Ie = L
	If = N
	Ig = O
	Ih = u
	Ii = P
	Ij = Q
	Ik = R
	aei = S
	goto fy
fz:
	dK = mG
	bx = km
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fw = dK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fw
	c3 = dK + 2
	if uint32(cm) <= uint32(c3) {
		h = E
		i = k
		goto b
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if uint32(et) <= 32 {
		goto qD
	}
	if uint32(et) <= 47 {
		goto qE
	}
	if uint32(et) <= 70 {
		goto qF
	}
	if et != 102 {
		ks = fw
		goto ao
	}
qG:
	*(*int32)(unsafe.Add(a, _consts[1])) = c3
	hI = dK + 3
	if uint32(cm) <= uint32(hI) {
		h = E
		i = k
		goto b
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if 13 < uint32(iZ) {
		goto qH
	}
	if 9 < uint32(iZ) {
		goto qu
	}
	if iZ == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = c3
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qx:
	if mH == 10 {
		goto fz
	}
	if mH == 0 {
		V = G
		r = t
		W = H
		v = km
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = mG
	b3 = H
	cn = aB
	b4 = km
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qH:
	if uint32(iZ) <= 82 {
		goto qI
	}
	if iZ != 114 {
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
qJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = hI
	hK = dK + 4
	if uint32(cm) <= uint32(hK) {
		h = E
		i = k
		goto b
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if uint32(i8) <= 13 {
		goto qK
	}
	if uint32(i8) <= 79 {
		goto qL
	}
	if i8 != 111 {
		ks = hI
		goto ao
	}
qM:
	*(*int32)(unsafe.Add(a, _consts[1])) = hK
	hL = dK + 5
	if uint32(cm) <= uint32(hL) {
		h = E
		i = k
		goto b
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	if uint32(i9) <= 13 {
		goto qN
	}
	if uint32(i9) <= 77 {
		goto qO
	}
	if i9 != 109 {
		b1 = G
		b2 = t
		ct = hK
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
qP:
	*(*int32)(unsafe.Add(a, _consts[1])) = hL
	c4 = dK + 6
	if uint32(cm) <= uint32(c4) {
		h = E
		i = k
		goto b
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	if uint32(fy) <= 57 {
		goto qQ
	}
	if uint32(fy) <= 95 {
		goto qR
	}
	HZ = fy - 96
	if uint32(HZ) <= 31 {
		goto qS
	}
qT:
	b1 = G
	b2 = t
	ct = hL
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qD:
	if uint32(et) <= 10 {
		goto qU
	}
	if et == 32 {
		dK = fw
		goto ap
	}
	if et == 13 {
		dR = G
		dS = t
		dT = fw
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	b1 = G
	b2 = t
	ct = fw
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qU:
	if et == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if uint32(et) < 9 {
		ks = fw
		goto ao
	}
	if et == 10 {
		dR = G
		dS = t
		dT = fw
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	dK = fw
	goto ap
qV:
	if mI != 42 {
		goto qn
	}
	bs = c3
	bw = bx
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mJ = bs + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mJ
	if uint32(cm) <= uint32(bs+2) {
		h = E
		i = k
		goto b
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	if uint32(mK) <= 12 {
		goto qW
	}
	if mK == 13 {
		goto fA
	}
	if mK != 42 {
		bs = mJ
		goto o
	}
	HI = 1
qX:
	w9 = HI
	qR = mJ
	gL = bw
fB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w9 == 0 {
		goto qY
	}
	fx = qR + 1
qZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fx
	if uint32(cm) <= uint32(fx+1) {
		h = E
		i = k
		goto b
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	if uint32(i0) <= 13 {
		goto q0
	}
	if 42 < uint32(i0) {
		goto q1
	}
	if i0 == 42 {
		fx = fx + 1
		goto qZ
	}
	bs = fx
	bw = gL
	goto o
q2:
	*(*int32)(unsafe.Add(a, _consts[1])) = c3
	if uint32(cm) <= uint32(dK+3) {
		h = E
		i = k
		goto b
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if uint32(qQ) <= 10 {
		goto q3
	}
	if qQ != 13 {
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	dK = c3
	goto ap
qE:
	if et == 35 {
		goto q2
	}
	if et != 47 {
		ks = fw
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c3
	if uint32(cm) <= uint32(dK+3) {
		h = E
		i = k
		goto b
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if 12 < uint32(mI) {
		goto qV
	}
	if mI == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if mI == 10 {
		dR = G
		dS = t
		dT = c3
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	b1 = G
	b2 = t
	ct = c3
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qF:
	if et != 70 {
		ks = fw
		goto ao
	}
	goto qG
q3:
	if qQ == 10 {
		dK = c3
		goto ap
	}
	if qQ == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = c3
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
q4:
	dK = fx
	bx = gL
	goto ap
fA:
	HI = 0
	goto qX
qW:
	if mK == 10 {
		goto fA
	}
	if mK == 0 {
		V = G
		r = t
		W = H
		v = bw
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = mJ
	goto o
q1:
	if i0 != 47 {
		bs = fx
		bw = gL
		goto o
	}
	goto q4
q5:
	bA = G
	bB = t
	bC = bu
	bD = H
	bE = aB
	bF = xb
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
fC:
	cU = HJ
	bX = gL
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dL = cU + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = dL
	if uint32(cm) <= uint32(cU+2) {
		h = E
		i = k
		goto b
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if uint32(eu) <= 35 {
		goto q6
	}
	if uint32(eu) <= 47 {
		goto q7
	}
	if 70 < uint32(eu) {
		goto q8
	}
	if eu != 70 {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	gl = dL
	di = bX
bX:
	mO = gl + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mO
	kn = gl + 2
	aiw = *(*int32)(unsafe.Add(a, _consts[4]))
	ko = aiw + 32
	if uint32(ko) <= uint32(kn) {
		h = E
		i = k
		goto b
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	if uint32(qS) <= 81 {
		goto q9
	}
	if qS&223 != 82 {
		bA = G
		bB = t
		bC = mO
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kn
	kp = gl + 3
	if uint32(ko) <= uint32(kp) {
		h = E
		i = k
		goto b
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	if uint32(qT) <= 78 {
		goto ra
	}
	if qT&223 != 79 {
		goto rb
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kp
	hJ = gl + 4
	if uint32(ko) <= uint32(hJ) {
		h = E
		i = k
		goto b
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(kp))))
	if uint32(qU) <= 76 {
		goto rc
	}
	if qU&223 != 77 {
		bA = G
		bB = t
		bC = kp
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = hJ
	ej = gl + 5
	if uint32(ko) <= uint32(ej) {
		h = E
		i = k
		goto b
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if uint32(gT) <= 64 {
		goto rd
	}
	if uint32(gT) <= 95 {
		goto re
	}
	HT = gT - 96
	if uint32(HT) <= 31 {
		goto rf
	}
rg:
	bA = G
	bB = t
	bC = hJ
	bD = H
	bE = aB
	bF = di
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
qY:
	HJ = qR
	goto fC
q0:
	if uint32(i0) <= 9 {
		goto rh
	}
	switch i0 - 10 {
	case 0, 3:
		HJ = fx
		goto fC
	default:
		bs = fx
		bw = gL
		goto o
	}
rh:
	if i0 == 0 {
		V = G
		r = t
		W = H
		v = gL
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = fx
	bw = gL
	goto o
ri:
	w9 = 0
	qR = bu
	gL = xb
	goto fB
rj:
	q0 = G
	q1 = t
	Il = i6
	q2 = H
	Im = aB
	q3 = i7
	In = E
	q4 = I
	kq = k
	q5 = J
	q6 = K
	q7 = L
	q8 = N
	q9 = O
	ra = u
	rb = P
	rc = Q
	rd = R
	vp = S
	Io = 1
	goto fw
Z:
	goto rj
fD:
	mP = qW + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mP
	i5 = qW + 2
	if uint32(cm) <= uint32(i5) {
		h = E
		i = k
		goto b
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(mP))))
	if uint32(qX) <= 42 {
		goto rk
	}
	if qX != 47 {
		bA = G
		bB = t
		bC = mP
		bD = H
		bE = aB
		bF = gm
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	bs = mP
	bw = gm
	goto o
q8:
	if eu != 102 {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	gl = dL
	di = bX
	goto bX
rl:
	xa = dL
	aS = bX
rm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gM = xa + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gM
	if uint32(cm) <= uint32(xa+2) {
		h = E
		i = k
		goto b
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if uint32(i1) <= 13 {
		goto rn
	}
	if uint32(i1) <= 42 {
		goto ro
	}
	if i1 == 91 {
		bA = G
		bB = t
		bC = gM
		bD = H
		bE = aB
		bF = aS
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	bs = gM
	bw = aS
	goto o
q6:
	if uint32(eu) <= 12 {
		goto rp
	}
	if uint32(eu) <= 31 {
		goto rq
	}
	switch eu - 32 {
	case 0:
		cU = dL
		goto w
	default:
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	case 3:
		goto rl
	}
rp:
	if eu == 0 {
		V = G
		r = t
		W = H
		v = bX
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if 2 <= uint32((eu-9)&255) {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = dL
	goto w
rq:
	if eu != 13 {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = dL
	goto w
q7:
	if eu == 47 {
		qW = dL
		gm = bX
		goto fD
	}
	if eu != 42 {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = dL
	i7 = bX
	goto Z
fE:
	bs = HS
	bw = aS
	goto o
rr:
	HR = 91
	if i4 == 47 {
		dK = bu
		bx = HR
		goto ap
	}
	bs = bu
	bw = HR
	goto o
Q:
	if gS != 42 {
		bs = gQ
		bw = gk
		goto o
	}
	w9 = 1
	qR = gR
	gL = gk
	goto fB
rs:
	if 42 < uint32(i4) {
		goto rr
	}
	gQ = bu
	gR = bu
	gS = i4
	gk = 91
	goto Q
rt:
	HQ = 91
	switch i4 - 10 {
	case 0, 3:
		cU = bu
		bX = HQ
		goto w
	default:
		bs = bu
		bw = HQ
		goto o
	}
ru:
	if uint32(ev) <= 47 {
		goto rv
	}
	if uint32(ev) <= 70 {
		goto rw
	}
	HP = 91
	if ev != 102 {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = HP
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	gl = bu
	di = HP
	goto bX
rx:
	dz = gM
aN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ei = dz + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ei
	cR = dz + 2
	if uint32(cm) <= uint32(cR) {
		h = E
		i = k
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if uint32(dM) <= 34 {
		goto ry
	}
	if uint32(dM) <= 47 {
		goto rz
	}
	if uint32(dM) <= 70 {
		goto rA
	}
	if dM != 102 {
		bs = ei
		bw = aS
		goto o
	}
rB:
	*(*int32)(unsafe.Add(a, _consts[1])) = cR
	gh = dz + 3
	if uint32(cm) <= uint32(gh) {
		h = E
		i = k
		goto b
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if 41 < uint32(gN) {
		goto rC
	}
	if 10 < uint32(gN) {
		goto rD
	}
	if gN == 10 {
		cU = cR
		bX = aS
		goto w
	}
	if gN == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = cR
	bw = aS
	goto o
rn:
	if uint32(i1) <= 9 {
		goto rE
	}
	switch i1 - 10 {
	case 0, 3:
		goto rx
	default:
		bs = gM
		bw = aS
		goto o
	}
rE:
	if i1 == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = gM
	bw = aS
	goto o
ro:
	gQ = gM
	gR = gM
	gS = i1
	gk = aS
	goto Q
rF:
	*(*int32)(unsafe.Add(a, _consts[1])) = gh
	gj = dz + 4
	if uint32(cm) <= uint32(gj) {
		h = E
		i = k
		goto b
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if uint32(gO) <= 41 {
		goto rG
	}
	if uint32(gO) <= 79 {
		goto rH
	}
	if gO != 111 {
		bs = gh
		bw = aS
		goto o
	}
rI:
	*(*int32)(unsafe.Add(a, _consts[1])) = gj
	i3 = dz + 5
	if uint32(cm) <= uint32(i3) {
		h = E
		i = k
		goto b
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if uint32(gP) <= 41 {
		goto rJ
	}
	if uint32(gP) <= 77 {
		goto rK
	}
	if gP != 109 {
		HS = gj
		goto fE
	}
rL:
	*(*int32)(unsafe.Add(a, _consts[1])) = i3
	bu = dz + 6
	if uint32(cm) <= uint32(bu) {
		h = E
		i = k
		goto b
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	if uint32(eZ) <= 47 {
		goto rM
	}
	if uint32(eZ) <= 94 {
		goto rN
	}
	if uint32(eZ) <= 96 {
		goto rO
	}
	if base.I32_extend8_s(eZ) <= 122 {
		bs = i3
		bw = aS
		goto o
	}
ba:
	*(*int32)(unsafe.Add(a, _consts[15])) = bu
	*(*int32)(unsafe.Add(a, _consts[1])) = bu
	if uint32(cm) <= uint32(dz+7) {
		h = E
		i = k
		goto b
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32(mN) <= 12 {
		goto rP
	}
	HL = 91
	if mN == 13 {
		cU = bu
		bX = HL
		goto w
	}
	gQ = bu
	gR = bu
	gS = mN
	gk = HL
	goto Q
ry:
	if uint32(dM) <= 10 {
		goto rQ
	}
	if uint32(dM) <= 13 {
		goto rR
	}
	if dM != 32 {
		bs = ei
		bw = aS
		goto o
	}
	dz = ei
	goto aN
rQ:
	if dM == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if uint32(dM) < 9 {
		bs = ei
		bw = aS
		goto o
	}
	if dM == 10 {
		cU = ei
		bX = aS
		goto w
	}
	dz = ei
	goto aN
rR:
	if dM != 13 {
		bs = ei
		bw = aS
		goto o
	}
	cU = ei
	bX = aS
	goto w
fF:
	goto rF
rS:
	*(*int32)(unsafe.Add(a, _consts[1])) = gi
	if uint32(cm) <= uint32(dz+4) {
		h = E
		i = k
		goto b
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if uint32(i2) <= 13 {
		goto rT
	}
	if uint32(i2) <= 42 {
		goto rU
	}
	if i2 != 47 {
		bs = gi
		bw = aS
		goto o
	}
	dz = gi
	goto aN
rC:
	if uint32(gN) <= 82 {
		goto rV
	}
	if gN == 114 {
		goto fF
	}
	HS = cR
	goto fE
rD:
	if gN != 13 {
		bs = cR
		bw = aS
		goto o
	}
	cU = cR
	bX = aS
	goto w
rW:
	*(*int32)(unsafe.Add(a, _consts[1])) = cR
	gi = dz + 3
	if uint32(cm) <= uint32(gi) {
		h = E
		i = k
		goto b
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if uint32(mM) <= 12 {
		goto rX
	}
	if mM == 42 {
		goto rS
	}
	if mM != 13 {
		bs = cR
		bw = aS
		goto o
	}
	cU = cR
	bX = aS
	goto w
rY:
	if mL == 13 {
		dz = cR
		goto aN
	}
	gQ = cR
	gR = cR
	gS = mL
	gk = aS
	goto Q
rz:
	if uint32(dM) <= 41 {
		goto rZ
	}
	if dM == 47 {
		goto rW
	}
	gQ = ei
	gR = ei
	gS = dM
	gk = aS
	goto Q
rZ:
	if dM != 35 {
		bs = ei
		bw = aS
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = cR
	if uint32(cm) <= uint32(dz+3) {
		h = E
		i = k
		goto b
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if 12 < uint32(mL) {
		goto rY
	}
	if mL == 10 {
		dz = cR
		goto aN
	}
	if mL == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = cR
	bw = aS
	goto o
rA:
	if dM != 70 {
		bs = ei
		bw = aS
		goto o
	}
	goto rB
rX:
	if mM == 10 {
		cU = cR
		bX = aS
		goto w
	}
	if mM == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = cR
	bw = aS
	goto o
rV:
	if gN == 82 {
		goto fF
	}
	gQ = cR
	gR = cR
	gS = gN
	gk = aS
	goto Q
rT:
	if uint32(i2) <= 9 {
		goto r0
	}
	switch i2 - 10 {
	case 0, 3:
		cU = gi
		bX = aS
		goto w
	default:
		bs = gi
		bw = aS
		goto o
	}
r0:
	if i2 == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = gi
	bw = aS
	goto o
rU:
	gQ = gi
	gR = gi
	gS = i2
	gk = aS
	goto Q
rG:
	if uint32(gO) <= 10 {
		goto r1
	}
	if gO != 13 {
		bs = gh
		bw = aS
		goto o
	}
	cU = gh
	bX = aS
	goto w
r1:
	if gO == 10 {
		cU = gh
		bX = aS
		goto w
	}
	if gO == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = gh
	bw = aS
	goto o
rH:
	if gO == 79 {
		goto rI
	}
	gQ = gh
	gR = gh
	gS = gO
	gk = aS
	goto Q
rJ:
	if uint32(gP) <= 10 {
		goto r2
	}
	if gP != 13 {
		bs = gj
		bw = aS
		goto o
	}
	cU = gj
	bX = aS
	goto w
r2:
	if gP == 10 {
		cU = gj
		bX = aS
		goto w
	}
	if gP == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = gj
	bw = aS
	goto o
rK:
	if gP == 77 {
		goto rL
	}
	gQ = gj
	gR = gj
	gS = gP
	gk = aS
	goto Q
fG:
	*(*int32)(unsafe.Add(a, _consts[15])) = bu
	*(*int32)(unsafe.Add(a, _consts[1])) = bu
	if uint32(cm) <= uint32(dz+7) {
		h = E
		i = k
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32(ev) <= 35 {
		goto r3
	}
	goto ru
rM:
	if uint32(eZ) <= 12 {
		goto r4
	}
	if eZ == 13 {
		goto fG
	}
	if eZ != 42 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = bu
	*(*int32)(unsafe.Add(a, _consts[1])) = bu
	if uint32(cm) <= uint32(dz+7) {
		h = E
		i = k
		goto b
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if 13 < uint32(i4) {
		goto rs
	}
	if 9 < uint32(i4) {
		goto rt
	}
	if i4 != 0 {
		bs = bu
		bw = 91
		goto o
	}
	fr = t
	eJ = bu
	fs = k
	ft = u
	goto G
r4:
	if eZ == 10 {
		goto fG
	}
	if eZ == 0 {
		jb = t
		jc = i3
		jd = k
		je = u
		goto Y
	}
	goto ba
rN:
	if base.B2i32(uint32(eZ) < 58)|base.B2i32(uint32((eZ-65)&255) < 26) != 0 {
		bs = i3
		bw = aS
		goto o
	}
	goto ba
rO:
	if eZ == 95 {
		bs = i3
		bw = aS
		goto o
	}
	goto ba
rP:
	HK = 91
	if mN == 10 {
		cU = bu
		bX = HK
		goto w
	}
	if mN != 0 {
		bs = bu
		bw = HK
		goto o
	}
	fr = t
	eJ = bu
	fs = k
	ft = u
	goto G
r3:
	if uint32(ev) <= 12 {
		goto r5
	}
	if uint32(ev) <= 31 {
		goto r6
	}
	xb = 91
	switch ev - 32 {
	case 0:
		goto ri
	default:
		goto q5
	case 3:
		xa = bu
		aS = xb
		goto rm
	}
r5:
	if ev == 0 {
		fr = t
		eJ = bu
		fs = k
		ft = u
		goto G
	}
	HM = 91
	if 2 <= uint32((ev-9)&255) {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = HM
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = bu
	bX = HM
	goto w
r6:
	HN = 91
	if ev != 13 {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = HN
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = bu
	bX = HN
	goto w
rv:
	xc = 91
	if ev == 47 {
		qW = bu
		gm = xc
		goto fD
	}
	if ev != 42 {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = xc
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = bu
	i7 = xc
	goto Z
rw:
	HO = 91
	if ev != 70 {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = HO
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	gl = bu
	di = HO
	goto bX
q9:
	if qS == 0 {
		V = G
		r = t
		W = H
		v = di
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if qS != 42 {
		bA = G
		bB = t
		bC = mO
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = mO
	i7 = di
	goto Z
ra:
	if qT == 0 {
		V = G
		r = t
		W = H
		v = di
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if qT != 42 {
		bA = G
		bB = t
		bC = kn
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = kn
	i7 = di
	goto Z
rb:
	bA = G
	bB = t
	bC = kn
	bD = H
	bE = aB
	bF = di
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
rc:
	if qU == 0 {
		V = G
		r = t
		W = H
		v = di
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if qU != 42 {
		bA = G
		bB = t
		bC = kp
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = kp
	i7 = di
	goto Z
r7:
	HY = 91
	if qV == 47 {
		dR = G
		dS = t
		dT = ej
		dU = H
		dV = aB
		dW = HY
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	bA = G
	bB = t
	bC = ej
	bD = H
	bE = aB
	bF = HY
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
r8:
	if qV != 0 {
		bA = G
		bB = t
		bC = ej
		bD = H
		bE = aB
		bF = HW
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	fr = t
	eJ = ej
	fs = k
	ft = u
	goto G
fH:
	i6 = ej
	i7 = HX
	goto Z
r9:
	*(*int32)(unsafe.Add(a, _consts[15])) = ej
	*(*int32)(unsafe.Add(a, _consts[1])) = ej
	if uint32(ko) <= uint32(gl+6) {
		h = E
		i = k
		goto b
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if 42 < uint32(qV) {
		goto r7
	}
	HW = 91
	if qV != 42 {
		goto r8
	}
	HX = HW
	goto fH
bb:
	*(*int32)(unsafe.Add(a, _consts[15])) = ej
	*(*int32)(unsafe.Add(a, _consts[1])) = ej
	if uint32(ko) <= uint32(gl+6) {
		h = E
		i = k
		goto b
	}
	HU = 91
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if HV == 42 {
		HX = HU
		goto fH
	}
	if HV != 0 {
		bA = G
		bB = t
		bC = ej
		bD = H
		bE = aB
		bF = HU
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	fr = t
	eJ = ej
	fs = k
	ft = u
	goto G
sa:
	if uint32((gT-48)&255) < 10 {
		bA = G
		bB = t
		bC = hJ
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	goto bb
rd:
	if 42 < uint32(gT) {
		goto sa
	}
	if gT == 42 {
		goto r9
	}
	if gT == 0 {
		jb = t
		jc = hJ
		jd = k
		je = u
		goto Y
	}
	goto bb
rf:
	if int32(1)<<(uint(HT)%32)&-134217727 == 0 {
		bA = G
		bB = t
		bC = hJ
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	goto bb
re:
	if uint32(gT) < 91 {
		goto rg
	}
	if gT == 95 {
		bA = G
		bB = t
		bC = hJ
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	goto bb
sb:
	*(*int32)(unsafe.Add(a, _consts[1])) = i5
	if uint32(cm) <= uint32(qW+3) {
		h = E
		i = k
		goto b
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if uint32(qY) <= 42 {
		goto sc
	}
	if qY != 47 {
		bA = G
		bB = t
		bC = i5
		bD = H
		bE = aB
		bF = gm
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = i5
	bX = gm
	goto w
rk:
	if qX == 42 {
		goto sb
	}
	if qX == 0 {
		V = G
		r = t
		W = H
		v = gm
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bA = G
	bB = t
	bC = mP
	bD = H
	bE = aB
	bF = gm
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
sc:
	if qY == 0 {
		V = G
		r = t
		W = H
		v = gm
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if qY != 42 {
		bA = G
		bB = t
		bC = i5
		bD = H
		bE = aB
		bF = gm
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = i5
	i7 = gm
	goto Z
qI:
	if iZ != 82 {
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto qJ
qK:
	if uint32(i8) <= 9 {
		goto sd
	}
	switch i8 - 10 {
	case 0, 3:
		dR = G
		dS = t
		dT = hI
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	default:
		b1 = G
		b2 = t
		ct = hI
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
sd:
	if i8 == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = hI
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qL:
	if i8 != 79 {
		ks = hI
		goto ao
	}
	goto qM
qN:
	if uint32(i9) <= 9 {
		goto se
	}
	switch i9 - 10 {
	case 0, 3:
		dR = G
		dS = t
		dT = hK
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	default:
		b1 = G
		b2 = t
		ct = hK
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
se:
	if i9 == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = hK
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qO:
	if i9 != 77 {
		b1 = G
		b2 = t
		ct = hK
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto qP
fI:
	*(*int32)(unsafe.Add(a, _consts[15])) = c4
	*(*int32)(unsafe.Add(a, _consts[1])) = c4
	if uint32(cm) <= uint32(dK+11) {
		h = E
		i = k
		goto b
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if uint32(gU) <= 34 {
		goto sf
	}
	if 69 < uint32(gU) {
		goto qv
	}
	H2 = 91
	if gU == 35 {
		w8 = c4
		km = H2
		goto qw
	}
	goto qC
aO:
	*(*int32)(unsafe.Add(a, _consts[15])) = c4
	*(*int32)(unsafe.Add(a, _consts[1])) = c4
	aix = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aix+32) <= uint32(dK+7) {
		h = E
		i = k
		goto b
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if uint32(qZ) <= 10 {
		goto sg
	}
	H1 = 91
	if qZ == 13 {
		dR = G
		dS = t
		dT = c4
		dU = H
		dV = aB
		dW = H1
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	b1 = G
	b2 = t
	ct = c4
	b3 = H
	cn = aB
	b4 = H1
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qQ:
	if uint32(fy) <= 10 {
		goto sh
	}
	if fy == 13 {
		goto fI
	}
	if 48 <= uint32(fy) {
		b1 = G
		b2 = t
		ct = hL
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto aO
sh:
	if fy == 10 {
		goto fI
	}
	if fy != 0 {
		goto aO
	}
	jb = t
	jc = hL
	jd = k
	je = u
	goto Y
qS:
	if int32(1)<<(uint(HZ)%32)&-134217727 == 0 {
		b1 = G
		b2 = t
		ct = hL
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto aO
qR:
	if uint32(fy) < 65 {
		goto aO
	}
	if uint32(fy) < 91 {
		goto qT
	}
	if fy == 95 {
		b1 = G
		b2 = t
		ct = hL
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto aO
sg:
	H0 = 91
	if qZ == 10 {
		dR = G
		dS = t
		dT = c4
		dU = H
		dV = aB
		dW = H0
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	if qZ != 0 {
		b1 = G
		b2 = t
		ct = c4
		b3 = H
		cn = aB
		b4 = H0
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	fr = t
	eJ = c4
	fs = k
	ft = u
	goto G
sf:
	if uint32(gU) <= 12 {
		goto si
	}
	if base.B2i32(gU == 13)|base.B2i32(gU == 32) != 0 {
		dR = G
		dS = t
		dT = c4
		dU = H
		dV = aB
		dW = 91
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	fr = t
	eJ = c4
	fs = k
	ft = u
	goto G
si:
	if uint32((gU-9)&255) < 2 {
		dR = G
		dS = t
		dT = c4
		dU = H
		dV = aB
		dW = 91
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	fr = t
	eJ = c4
	fs = k
	ft = u
	goto G
qq:
	aiz = *(*int32)(unsafe.Add(a, _consts[4]))
	rf = re + 1
sj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = rf
	xe = rf + 1
	if uint32(aiz+32) <= uint32(xe) {
		cS = kq
		goto u
	}
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(rf))))
	if Ip == 0 {
		V = q0
		r = q1
		W = q2
		v = q3
		X = q4
		n = kq
		Y = q5
		Z = q6
		aa = q7
		ab = q8
		ac = q9
		o = ra
		ad = rb
		ae = rc
		af = rd
		ag = vp
		goto e
	}
	if Ip != 42 {
		rf = xe
		goto sj
	}
	Iq = 1
	xd = Iq
	re = xe - Iq
	goto fx
qs:
	if rg == 47 {
		dR = q0
		dS = q1
		dT = kr
		dU = q2
		dV = Im
		dW = q3
		dX = In
		dY = q4
		dZ = kq
		d0 = q5
		d1 = q6
		d2 = q7
		d3 = q8
		d4 = q9
		d5 = ra
		d6 = rb
		d7 = rc
		d8 = rd
		eg = vp
		goto C
	}
	goto qt
qp:
	if base.I32_extend8_s(ja) <= 122 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	jb = e0
	jc = e1 + 4
	jd = e2
	je = e3
	goto Y
sk:
	if uint32((ja-65)&255) < 26 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	jb = e0
	jc = e1 + 4
	jd = e2
	je = e3
	goto Y
qo:
	if 57 < uint32(ja) {
		goto sk
	}
	if 48 <= uint32(ja) {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	jb = e0
	jc = Is
	jd = e2
	je = e3
	goto Y
qj:
	if rh == 0 {
		V = b1
		r = b2
		W = b3
		v = b4
		X = b5
		n = bZ
		Y = b6
		Z = b7
		aa = b8
		ab = b9
		ac = ca
		o = cb
		ad = cc
		ae = cd
		af = ce
		ag = cl
		goto e
	}
	if rh == 10 {
		dR = b1
		dS = b2
		dT = jf
		dU = b3
		dV = cn
		dW = b4
		dX = co
		dY = b5
		dZ = bZ
		d0 = b6
		d1 = b7
		d2 = b8
		d3 = b9
		d4 = ca
		d5 = cb
		d6 = cc
		d7 = cd
		d8 = ce
		eg = cl
		goto C
	}
	goto qk
sl:
	aw = mV
	av = rn
	ax = 90
	goto i
lA:
	aw = mT
	av = rl
	ax = 73
	goto i
sm:
	if uint32(hY) <= 96 {
		goto sn
	}
	if base.I32_extend8_s(hY) < 123 {
		dm = gn
		dn = kt
		goto y
	}
	pg = g
	ph = gn
	pi = d
	pj = f
	goto ax
so:
	if uint32(hY) < 91 {
		at = gn
		au = kt
		goto h
	}
	if hY != 92 {
		pg = g
		ph = gn
		pi = d
		pj = f
		goto ax
	}
	aw = gn
	av = kt
	ax = 66
	goto i
fJ:
	I3 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = I3
	*(*int32)(unsafe.Add(a, _consts[1])) = I3
	I4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if I4&223 != 85 {
		e = I4
		goto a
	}
	I5 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = I5
	*(*int32)(unsafe.Add(a, _consts[1])) = I5
	I6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I6&223 != 82 {
		e = I6
		goto a
	}
	I7 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = I7
	*(*int32)(unsafe.Add(a, _consts[1])) = I7
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if rm&223 != 78 {
		e = rm
		goto a
	}
	mU = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = mU
	*(*int32)(unsafe.Add(a, _consts[1])) = mU
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aiJ = int32(*(*int8)(unsafe.Add(a, uint32(I8)+uint32(_consts[16]))))
	if aiJ < 0 {
		at = mU
		au = rm
		goto h
	}
	if I8 != 92 {
		aao = g
		aap = mU
		aaq = d
		aar = f
		goto cS
	}
	aw = mU
	av = rm
	ax = 56
	goto i
fK:
	IW = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = IW
	*(*int32)(unsafe.Add(a, _consts[1])) = IW
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if IX&223 != 85 {
		e = IX
		goto a
	}
	IY = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = IY
	*(*int32)(unsafe.Add(a, _consts[1])) = IY
	IZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if IZ&223 != 73 {
		e = IZ
		goto a
	}
	I0 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = I0
	*(*int32)(unsafe.Add(a, _consts[1])) = I0
	I1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if I1&223 != 82 {
		e = I1
		goto a
	}
	I2 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = I2
	*(*int32)(unsafe.Add(a, _consts[1])) = I2
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if kt&223 != 69 {
		e = kt
		goto a
	}
	gn = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = gn
	*(*int32)(unsafe.Add(a, _consts[1])) = gn
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if 92 < uint32(hY) {
		goto sm
	}
	if 64 < uint32(hY) {
		goto so
	}
	if uint32((hY-48)&255) < 10 {
		dm = gn
		dn = kt
		goto y
	}
	pg = g
	ph = gn
	pi = d
	pj = f
	goto ax
ly:
	switch fz - 113 {
	case 0:
		goto fK
	default:
		e = fz
		goto a
	case 3:
		goto fJ
	}
lx:
	if uint32(fz) <= 80 {
		goto sp
	}
	switch fz - 81 {
	case 0:
		goto fK
	default:
		e = fz
		goto a
	case 3:
		goto fJ
	}
sp:
	if fz == 65 {
		goto lz
	}
	e = fz
	goto a
sn:
	if hY != 95 {
		pg = g
		ph = gn
		pi = d
		pj = f
		goto ax
	}
	I9 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = I9
	*(*int32)(unsafe.Add(a, _consts[1])) = I9
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Ja&223 != 79 {
		e = Ja
		goto a
	}
	Jb = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Jb
	*(*int32)(unsafe.Add(a, _consts[1])) = Jb
	Jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Jc&223 != 78 {
		e = Jc
		goto a
	}
	Jd = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = Jd
	*(*int32)(unsafe.Add(a, _consts[1])) = Jd
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Je&223 != 67 {
		e = Je
		goto a
	}
	Jf = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = Jf
	*(*int32)(unsafe.Add(a, _consts[1])) = Jf
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if rn&223 != 69 {
		e = rn
		goto a
	}
	mV = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = mV
	*(*int32)(unsafe.Add(a, _consts[1])) = mV
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aiK = int32(*(*int8)(unsafe.Add(a, uint32(Jg)+uint32(_consts[16]))))
	if aiK < 0 {
		at = mV
		au = rn
		goto h
	}
	if Jg == 92 {
		goto sl
	}
	abc = g
	z5 = b
	abd = mV
	abe = d
	abf = f
	goto cI
lk:
	aiP = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+4)))
	if aiP&64 != 0 {
		goto fL
	}
	aiQ = *(*int32)(unsafe.Add(a, uint32(mZ)))
	Jz = aiQ - 1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = Jz
	if Jz != 0 {
		goto fL
	}
	m.StepsLeft = c - 1
	Fn4610(m, mZ)
	a = m.M
	c = m.StepsLeft
	aiR = m.ExcPending
	if aiR != 0 {
		goto c
	}
fL:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto ll
lm:
	JA = 11164580
	m.StepsLeft = c - 1
	aiT = Fn61(m, JA)
	a = m.M
	c = m.StepsLeft
	aiU = *(*int32)(unsafe.Add(a, uint32(aiT)))
	*(*int32)(unsafe.Add(a, _consts[3])) = aiU
	m.StepsLeft = c - 1
	Fn62(m, JA)
	a = m.M
	c = m.StepsLeft
	goto ln
lo:
	JC = 412
	goto lp
lq:
	JD = JC
	goto lr
li:
	if uint32(rr) < 61 {
		b0 = b
		ci = d
		cj = xf
		ck = f
		goto r
	}
	JE = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = JE
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JE
	if rr == 62 {
		goto sq
	}
	JF = 363
sr:
	ai = JF
	ak = d
	am = f
	goto f
sq:
	JF = 408
	goto sr
bv:
	gV = JM
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fA = gV + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = fA
	*(*int32)(unsafe.Add(a, _consts[1])) = fA
	m1 = gV + 2
	if uint32(a3) <= uint32(m1) {
		h = bz
		i = d
		goto b
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if uint32(h1) <= 92 {
		goto ss
	}
	if uint32(h1) <= 96 {
		goto st
	}
	if base.I32_extend8_s(h1) < 123 {
		gV = fA
		goto aq
	}
	oT = F
	oU = g
	oV = fA
	oW = d
	oX = f
	goto aC
ld:
	if uint32(m0) < 65 {
		goto eu
	}
	if uint32(m0) < 91 {
		goto bv
	}
	if m0 != 95 {
		goto eu
	}
	goto bv
su:
	y = U
	z = 13
	A = p
	B = T
	C = s
	D = q
	goto d
sv:
	JP = m2 - 96
	if base.B2i32(31 < uint32(JP))|base.B2i32(int32(1)<<(uint(JP)%32)&-134217727 == 0) != 0 {
		gV = m1
		goto aq
	}
	goto su
ss:
	if uint32(h1) <= 64 {
		goto sw
	}
	if uint32(h1) < 91 {
		gV = fA
		goto aq
	}
	if h1 != 92 {
		oT = F
		oU = g
		oV = fA
		oW = d
		oX = f
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = m1
	if uint32(a3) <= uint32(gV+3) {
		h = bz
		i = d
		goto b
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(m1))))
	if 95 < uint32(m2) {
		goto sv
	}
	JO = 13
	if uint32(m2) < 65 {
		y = U
		z = JO
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	if base.B2i32(m2 == 95)|base.B2i32(uint32(m2) < 91) != 0 {
		gV = m1
		goto aq
	}
	y = U
	z = JO
	A = p
	B = T
	C = s
	D = q
	goto d
sw:
	if uint32((h1-48)&255) < 10 {
		gV = fA
		goto aq
	}
	oT = F
	oU = g
	oV = fA
	oW = d
	oX = f
	goto aC
st:
	if h1 == 95 {
		gV = fA
		goto aq
	}
	oT = F
	oU = g
	oV = fA
	oW = d
	oX = f
	goto aC
fM:
	JY = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = JY
	*(*int32)(unsafe.Add(a, _consts[1])) = JY
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if rt&223 != 69 {
		e = rt
		goto a
	}
	m4 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = m4
	*(*int32)(unsafe.Add(a, _consts[1])) = m4
	JZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ai1 = int32(*(*int8)(unsafe.Add(a, uint32(JZ)+uint32(_consts[16]))))
	if ai1 < 0 {
		at = m4
		au = rt
		goto h
	}
	if JZ != 92 {
		Xm = g
		Xn = m4
		Xo = d
		Xp = f
		goto dt
	}
	aw = m4
	av = rt
	ax = 23
	goto i
k9:
	if gW != 115 {
		e = gW
		goto a
	}
	goto fM
k8:
	if gW == 78 {
		goto la
	}
	if gW == 83 {
		goto fM
	}
	e = gW
	goto a
fN:
	J7 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = J7
	*(*int32)(unsafe.Add(a, _consts[1])) = J7
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(fB) <= 89 {
		goto sx
	}
	if 97 < uint32(fB) {
		goto sy
	}
	if fB != 97 {
		e = fB
		goto a
	}
sz:
	J8 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = J8
	*(*int32)(unsafe.Add(a, _consts[1])) = J8
	J9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if J9&223 != 73 {
		e = J9
		goto a
	}
	Ka = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ka
	*(*int32)(unsafe.Add(a, _consts[1])) = Ka
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rv&223 != 84 {
		e = rv
		goto a
	}
	m6 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = m6
	*(*int32)(unsafe.Add(a, _consts[1])) = m6
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ai3 = int32(*(*int8)(unsafe.Add(a, uint32(Kb)+uint32(_consts[16]))))
	if ai3 < 0 {
		at = m6
		au = rv
		goto h
	}
	if Kb != 92 {
		ZX = g
		ZY = m6
		ZZ = d
		Z0 = f
		goto cX
	}
	aw = m6
	av = rv
	ax = 47
	goto i
k5:
	if gX != 114 {
		e = gX
		goto a
	}
	goto fN
k4:
	if gX == 72 {
		goto k6
	}
	if gX == 82 {
		goto fN
	}
	e = gX
	goto a
fO:
	m7 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = m7
	*(*int32)(unsafe.Add(a, _consts[1])) = m7
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ai4 = int32(*(*int8)(unsafe.Add(a, uint32(Kc)+uint32(_consts[16]))))
	if ai4 < 0 {
		at = m7
		au = fB
		goto h
	}
	if Kc != 92 {
		Xh = g
		Xi = m7
		Xj = d
		Xk = f
		goto du
	}
	aw = m7
	av = fB
	ax = 22
	goto i
sy:
	if fB != 121 {
		e = fB
		goto a
	}
	goto fO
sx:
	if fB == 65 {
		goto sz
	}
	if fB == 89 {
		goto fO
	}
	e = fB
	goto a
fP:
	Km = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Km
	*(*int32)(unsafe.Add(a, _consts[1])) = Km
	Kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Kn&223 != 73 {
		e = Kn
		goto a
	}
	Ko = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Ko
	*(*int32)(unsafe.Add(a, _consts[1])) = Ko
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Kp&223 != 84 {
		e = Kp
		goto a
	}
	Kq = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Kq
	*(*int32)(unsafe.Add(a, _consts[1])) = Kq
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Kr&223 != 67 {
		e = Kr
		goto a
	}
	Ks = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Ks
	*(*int32)(unsafe.Add(a, _consts[1])) = Ks
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if rx&223 != 72 {
		e = rx
		goto a
	}
	m9 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = m9
	*(*int32)(unsafe.Add(a, _consts[1])) = m9
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ai6 = int32(*(*int8)(unsafe.Add(a, uint32(Kt)+uint32(_consts[16]))))
	if ai6 < 0 {
		at = m9
		au = rx
		goto h
	}
	if Kt != 92 {
		aay = g
		aaz = m9
		aaA = d
		aaB = f
		goto cQ
	}
	aw = m9
	av = rx
	ax = 58
	goto i
k1:
	if h2 != 119 {
		e = h2
		goto a
	}
	goto fP
k0:
	switch h2 - 84 {
	case 0:
		goto k2
	default:
		e = h2
		goto a
	case 3:
		goto fP
	}
sA:
	if xh != 40 {
		abK = g
		z7 = b
		abL = g1
		abM = d
		abN = f
		goto cB
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	rE = 80
	ajj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ajj&223 != 83 {
		aN = F
		aO = g
		aM = g1
		aP = rE
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 11
	ajk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if ajk&223 != 69 {
		aN = F
		aO = g
		aM = g1
		aP = rE
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	ajl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ajl&223 != 84 {
		aN = F
		aO = g
		aM = g1
		aP = rE
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 13
	ajm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if ajm != 41 {
		aN = F
		aO = g
		aM = g1
		aP = rE
		aQ = d
		aR = f
		goto l
	}
	KY = 14
	*(*int32)(unsafe.Add(a, _consts[1])) = b + KY
	an = g
	ao = b
	ap = 328
	aq = d
	ar = f
	as = KY
	goto g
sB:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	rD = 65
	ajf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ajf&223 != 83 {
		aN = F
		aO = g
		aM = g2
		aP = rD
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 9
	ajg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ajg&223 != 69 {
		aN = F
		aO = g
		aM = g2
		aP = rD
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	ajh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ajh&223 != 84 {
		aN = F
		aO = g
		aM = g2
		aP = rD
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 11
	aji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if aji != 41 {
		aN = F
		aO = g
		aM = g2
		aP = rD
		aQ = d
		aR = f
		goto l
	}
	KX = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + KX
	an = g
	ao = b
	ap = 327
	aq = d
	ar = f
	as = KX
	goto g
sC:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 7
	rC = 55
	ajb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ajb&223 != 83 {
		aN = F
		aO = g
		aM = g0
		aP = rC
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	ajc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ajc&223 != 69 {
		aN = F
		aO = g
		aM = g0
		aP = rC
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 9
	ajd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ajd&223 != 84 {
		aN = F
		aO = g
		aM = g0
		aP = rC
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	aje = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aje != 41 {
		aN = F
		aO = g
		aM = g0
		aP = rC
		aQ = d
		aR = f
		goto l
	}
	KW = 11
	*(*int32)(unsafe.Add(a, _consts[1])) = b + KW
	an = g
	ao = b
	ap = 329
	aq = d
	ar = f
	as = KW
	goto g
sD:
	if xi == 40 {
		goto sB
	}
	aa8 = g
	z4 = b
	aa9 = g2
	aba = d
	abb = f
	goto cJ
sE:
	if xg == 40 {
		goto sC
	}
	aak = g
	z3 = b
	aal = g0
	aam = d
	aan = f
	goto cT
et:
	KR = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = KR
	*(*int32)(unsafe.Add(a, _consts[1])) = KR
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KS&223 != 65 {
		e = KS
		goto a
	}
	KT = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = KT
	*(*int32)(unsafe.Add(a, _consts[1])) = KT
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if KU&223 != 84 {
		e = KU
		goto a
	}
	KV = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = KV
	*(*int32)(unsafe.Add(a, _consts[1])) = KV
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if rB&223 != 69 {
		e = rB
		goto a
	}
	g2 = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = g2
	*(*int32)(unsafe.Add(a, _consts[1])) = g2
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aja = int32(*(*int8)(unsafe.Add(a, uint32(xi)+uint32(_consts[16]))))
	if aja < 0 {
		at = g2
		au = rB
		goto h
	}
	if xi != 92 {
		goto sD
	}
	aw = g2
	av = rB
	ax = 65
	goto i
sF:
	if gZ != 118 {
		e = gZ
		goto a
	}
	goto et
fQ:
	KG = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = KG
	*(*int32)(unsafe.Add(a, _consts[1])) = KG
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if KH&223 != 84 {
		e = KH
		goto a
	}
	KI = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = KI
	*(*int32)(unsafe.Add(a, _consts[1])) = KI
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KJ&223 != 69 {
		e = KJ
		goto a
	}
	KK = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = KK
	*(*int32)(unsafe.Add(a, _consts[1])) = KK
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if KL&223 != 67 {
		e = KL
		goto a
	}
	KM = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = KM
	*(*int32)(unsafe.Add(a, _consts[1])) = KM
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if KN&223 != 84 {
		e = KN
		goto a
	}
	KO = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = KO
	*(*int32)(unsafe.Add(a, _consts[1])) = KO
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if KP&223 != 69 {
		e = KP
		goto a
	}
	KQ = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = KQ
	*(*int32)(unsafe.Add(a, _consts[1])) = KQ
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rA&223 != 68 {
		e = rA
		goto a
	}
	g1 = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = g1
	*(*int32)(unsafe.Add(a, _consts[1])) = g1
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ai9 = int32(*(*int8)(unsafe.Add(a, uint32(xh)+uint32(_consts[16]))))
	if ai9 < 0 {
		at = g1
		au = rA
		goto h
	}
	if xh != 92 {
		goto sA
	}
	aw = g1
	av = rA
	ax = 80
	goto i
kW:
	if gY != 111 {
		e = gY
		goto a
	}
	goto fQ
es:
	KE = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = KE
	*(*int32)(unsafe.Add(a, _consts[1])) = KE
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rz&223 != 84 {
		e = rz
		goto a
	}
	na = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = na
	*(*int32)(unsafe.Add(a, _consts[1])) = na
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ai8 = int32(*(*int8)(unsafe.Add(a, uint32(KF)+uint32(_consts[16]))))
	if ai8 < 0 {
		at = na
		au = rz
		goto h
	}
	if KF != 92 {
		ZN = g
		ZO = na
		ZP = d
		ZQ = f
		goto cZ
	}
	aw = na
	av = rz
	ax = 45
	goto i
kY:
	if 110 < uint32(gZ) {
		goto sF
	}
	if gZ != 110 {
		e = gZ
		goto a
	}
	goto es
fR:
	Kx = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Kx
	*(*int32)(unsafe.Add(a, _consts[1])) = Kx
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ky&223 != 66 {
		e = Ky
		goto a
	}
	Kz = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Kz
	*(*int32)(unsafe.Add(a, _consts[1])) = Kz
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if KA&223 != 76 {
		e = KA
		goto a
	}
	KB = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = KB
	*(*int32)(unsafe.Add(a, _consts[1])) = KB
	KC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KC&223 != 73 {
		e = KC
		goto a
	}
	KD = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = KD
	*(*int32)(unsafe.Add(a, _consts[1])) = KD
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ry&223 != 67 {
		e = ry
		goto a
	}
	g0 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = g0
	*(*int32)(unsafe.Add(a, _consts[1])) = g0
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ai7 = int32(*(*int8)(unsafe.Add(a, uint32(xg)+uint32(_consts[16]))))
	if ai7 < 0 {
		at = g0
		au = ry
		goto h
	}
	if xg != 92 {
		goto sE
	}
	aw = g0
	av = ry
	ax = 55
	goto i
kT:
	if h3 != 117 {
		e = h3
		goto a
	}
	goto fR
kS:
	switch h3 - 82 {
	case 0:
		goto kU
	default:
		e = h3
		goto a
	case 3:
		goto fR
	}
kV:
	if gY == 73 {
		goto kX
	}
	if gY == 79 {
		goto fQ
	}
	e = gY
	goto a
kQ:
	if Ld != 92 {
		abG = g
		z6 = b
		abH = nb
		abI = d
		abJ = f
		goto cC
	}
	ku = nb
	rG = 79
sG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Lg = ku + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Lg
	Lh = ku + 2
	if uint32(a3) <= uint32(Lh) {
		h = bz
		i = d
		goto b
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(Lg))))
	if uint32(nd) <= 95 {
		goto sH
	}
	Li = nd - 96
	if 31 < uint32(Li) {
		goto fS
	}
	if int32(1)<<(uint(Li)%32)&-134217727 != 0 {
		aN = F
		aO = g
		aM = ku
		aP = rG
		aQ = d
		aR = f
		goto l
	}
fS:
	ew = Lh
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ew
	*(*int32)(unsafe.Add(a, _consts[1])) = ew
	ne = ew + 1
	if uint32(a3) <= uint32(ne) {
		h = bz
		i = d
		goto b
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if uint32(h5) <= 92 {
		goto sI
	}
	if uint32(h5) <= 96 {
		goto sJ
	}
	if base.I32_extend8_s(h5) < 123 {
		ew = ne
		goto bc
	}
	pk = F
	pl = g
	pm = b
	pn = ew
	po = d
	pp = f
	goto aw
fT:
	Le = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Le
	*(*int32)(unsafe.Add(a, _consts[1])) = Le
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if rF&223 != 87 {
		e = rF
		goto a
	}
	nc = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = nc
	*(*int32)(unsafe.Add(a, _consts[1])) = nc
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ajo = int32(*(*int8)(unsafe.Add(a, uint32(Lf)+uint32(_consts[16]))))
	if ajo < 0 {
		at = nc
		au = rF
		goto h
	}
	if Lf != 92 {
		Xc = g
		Xd = nc
		Xe = d
		Xf = f
		goto dv
	}
	aw = nc
	av = rF
	ax = 21
	goto i
kO:
	if h4 != 101 {
		e = h4
		goto a
	}
	goto fT
kN:
	switch h4 - 65 {
	case 0:
		goto kP
	default:
		e = h4
		goto a
	case 4:
		goto fT
	}
sH:
	if uint32(nd) < 65 {
		aN = F
		aO = g
		aM = ku
		aP = rG
		aQ = d
		aR = f
		goto l
	}
	if base.B2i32(nd == 95)|base.B2i32(uint32(nd) < 91) != 0 {
		goto fS
	}
	aN = F
	aO = g
	aM = ku
	aP = rG
	aQ = d
	aR = f
	goto l
sI:
	if uint32(h5) <= 64 {
		goto sK
	}
	if uint32(h5) <= 90 {
		ew = ne
		goto bc
	}
	if h5 == 92 {
		ku = ew
		rG = 88
		goto sG
	}
	pk = F
	pl = g
	pm = b
	pn = ew
	po = d
	pp = f
	goto aw
sK:
	if uint32((h5-48)&255) < 10 {
		ew = ne
		goto bc
	}
	pk = F
	pl = g
	pm = b
	pn = ew
	po = d
	pp = f
	goto aw
sJ:
	if h5 == 95 {
		ew = ne
		goto bc
	}
	pk = F
	pl = g
	pm = b
	pn = ew
	po = d
	pp = f
	goto aw
er:
	nl = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = nl
	*(*int32)(unsafe.Add(a, _consts[1])) = nl
	MB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ajv = int32(*(*int8)(unsafe.Add(a, uint32(MB)+uint32(_consts[16]))))
	if ajv < 0 {
		at = nl
		au = dA
		goto h
	}
	if MB != 92 {
		Wp = g
		Wq = nl
		Wr = d
		Ws = f
		goto dD
	}
	aw = nl
	av = dA
	ax = 11
	goto i
fU:
	Mg = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Mg
	*(*int32)(unsafe.Add(a, _consts[1])) = Mg
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Mh&223 != 84 {
		e = Mh
		goto a
	}
	Mi = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Mi
	*(*int32)(unsafe.Add(a, _consts[1])) = Mi
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32(h7) <= 69 {
		goto sL
	}
	if 97 < uint32(h7) {
		goto sM
	}
	if h7 != 97 {
		e = h7
		goto a
	}
sN:
	Mj = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Mj
	*(*int32)(unsafe.Add(a, _consts[1])) = Mj
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Mk&223 != 78 {
		e = Mk
		goto a
	}
	Ml = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Ml
	*(*int32)(unsafe.Add(a, _consts[1])) = Ml
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Mm&223 != 67 {
		e = Mm
		goto a
	}
	Mn = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Mn
	*(*int32)(unsafe.Add(a, _consts[1])) = Mn
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Mo&223 != 69 {
		e = Mo
		goto a
	}
	Mp = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Mp
	*(*int32)(unsafe.Add(a, _consts[1])) = Mp
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Mq&223 != 79 {
		e = Mq
		goto a
	}
	Mr = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Mr
	*(*int32)(unsafe.Add(a, _consts[1])) = Mr
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if rL&223 != 70 {
		e = rL
		goto a
	}
	nj = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = nj
	*(*int32)(unsafe.Add(a, _consts[1])) = nj
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ajt = int32(*(*int8)(unsafe.Add(a, uint32(Ms)+uint32(_consts[16]))))
	if ajt < 0 {
		at = nj
		au = rL
		goto h
	}
	if Ms == 92 {
		goto sO
	}
	X1 = g
	X2 = nj
	X3 = d
	X4 = f
	goto dl
sP:
	aw = ni
	av = rK
	ax = 89
	goto i
kL:
	aw = nf
	av = rH
	ax = 85
	goto i
fV:
	LG = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = LG
	*(*int32)(unsafe.Add(a, _consts[1])) = LG
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(ex) <= 84 {
		goto sQ
	}
	if 114 < uint32(ex) {
		goto sR
	}
	if ex != 99 {
		e = ex
		goto a
	}
sS:
	LH = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = LH
	*(*int32)(unsafe.Add(a, _consts[1])) = LH
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LI&223 != 76 {
		e = LI
		goto a
	}
	LJ = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = LJ
	*(*int32)(unsafe.Add(a, _consts[1])) = LJ
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if LK&223 != 85 {
		e = LK
		goto a
	}
	LL = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = LL
	*(*int32)(unsafe.Add(a, _consts[1])) = LL
	LM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if LM&223 != 68 {
		e = LM
		goto a
	}
	LN = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = LN
	*(*int32)(unsafe.Add(a, _consts[1])) = LN
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if kv&223 != 69 {
		e = kv
		goto a
	}
	gp = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = gp
	*(*int32)(unsafe.Add(a, _consts[1])) = gp
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if 92 < uint32(h6) {
		goto sT
	}
	if 64 < uint32(h6) {
		goto sU
	}
	if uint32((h6-48)&255) < 10 {
		dm = gp
		dn = kv
		goto y
	}
	pc = g
	pd = gp
	pe = d
	pf = f
	goto ay
fW:
	LA = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = LA
	*(*int32)(unsafe.Add(a, _consts[1])) = LA
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if LB&223 != 83 {
		e = LB
		goto a
	}
	LC = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = LC
	*(*int32)(unsafe.Add(a, _consts[1])) = LC
	LD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LD&223 != 69 {
		e = LD
		goto a
	}
	LE = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = LE
	*(*int32)(unsafe.Add(a, _consts[1])) = LE
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rI&223 != 84 {
		e = rI
		goto a
	}
	ng = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = ng
	*(*int32)(unsafe.Add(a, _consts[1])) = ng
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajq = int32(*(*int8)(unsafe.Add(a, uint32(LF)+uint32(_consts[16]))))
	if ajq < 0 {
		at = ng
		au = rI
		goto h
	}
	if LF != 92 {
		ZD = g
		ZE = ng
		ZF = d
		ZG = f
		goto c1
	}
	aw = ng
	av = rI
	ax = 43
	goto i
kJ:
	if dA == 110 {
		goto fV
	}
	if dA != 115 {
		e = dA
		goto a
	}
	goto fW
kI:
	if uint32(dA) <= 76 {
		goto sV
	}
	if dA == 77 {
		goto kK
	}
	if uint32(dA) < 79 {
		goto fV
	}
	if dA == 83 {
		goto fW
	}
	e = dA
	goto a
sV:
	if dA != 70 {
		e = dA
		goto a
	}
	goto er
sW:
	aw = nh
	av = rJ
	ax = 78
	goto i
sT:
	if uint32(h6) <= 96 {
		goto sX
	}
	if base.I32_extend8_s(h6) < 123 {
		dm = gp
		dn = kv
		goto y
	}
	pc = g
	pd = gp
	pe = d
	pf = f
	goto ay
sU:
	if uint32(h6) < 91 {
		at = gp
		au = kv
		goto h
	}
	if h6 != 92 {
		pc = g
		pd = gp
		pe = d
		pf = f
		goto ay
	}
	aw = gp
	av = kv
	ax = 64
	goto i
fX:
	LO = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = LO
	*(*int32)(unsafe.Add(a, _consts[1])) = LO
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LP&223 != 69 {
		e = LP
		goto a
	}
	LQ = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = LQ
	*(*int32)(unsafe.Add(a, _consts[1])) = LQ
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if LR&223 != 82 {
		e = LR
		goto a
	}
	LS = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = LS
	*(*int32)(unsafe.Add(a, _consts[1])) = LS
	LT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if LT&223 != 70 {
		e = LT
		goto a
	}
	LU = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = LU
	*(*int32)(unsafe.Add(a, _consts[1])) = LU
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if LV&223 != 65 {
		e = LV
		goto a
	}
	LW = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = LW
	*(*int32)(unsafe.Add(a, _consts[1])) = LW
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if LX&223 != 67 {
		e = LX
		goto a
	}
	LY = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = LY
	*(*int32)(unsafe.Add(a, _consts[1])) = LY
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rJ&223 != 69 {
		e = rJ
		goto a
	}
	nh = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = nh
	*(*int32)(unsafe.Add(a, _consts[1])) = nh
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajr = int32(*(*int8)(unsafe.Add(a, uint32(LZ)+uint32(_consts[16]))))
	if ajr < 0 {
		at = nh
		au = rJ
		goto h
	}
	if LZ == 92 {
		goto sW
	}
	Wu = g
	Wv = nh
	Ww = d
	Wx = f
	goto dC
sR:
	if ex == 115 {
		goto fU
	}
	if 117 <= uint32(ex) {
		e = ex
		goto a
	}
	goto fX
sQ:
	if uint32(ex) <= 67 {
		goto sY
	}
	if uint32(ex) < 83 {
		e = ex
		goto a
	}
	if ex == 84 {
		goto fX
	}
	goto fU
sY:
	if ex == 67 {
		goto sS
	}
	e = ex
	goto a
sX:
	if h6 != 95 {
		pc = g
		pd = gp
		pe = d
		pf = f
		goto ay
	}
	L0 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = L0
	*(*int32)(unsafe.Add(a, _consts[1])) = L0
	L2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L2&223 != 79 {
		e = L2
		goto a
	}
	Ma = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Ma
	*(*int32)(unsafe.Add(a, _consts[1])) = Ma
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Mb&223 != 78 {
		e = Mb
		goto a
	}
	Mc = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = Mc
	*(*int32)(unsafe.Add(a, _consts[1])) = Mc
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Md&223 != 67 {
		e = Md
		goto a
	}
	Me = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = Me
	*(*int32)(unsafe.Add(a, _consts[1])) = Me
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if rK&223 != 69 {
		e = rK
		goto a
	}
	ni = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = ni
	*(*int32)(unsafe.Add(a, _consts[1])) = ni
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ajs = int32(*(*int8)(unsafe.Add(a, uint32(Mf)+uint32(_consts[16]))))
	if ajs < 0 {
		at = ni
		au = rK
		goto h
	}
	if Mf == 92 {
		goto sP
	}
	aa2 = g
	aa3 = ni
	aa4 = d
	aa5 = f
	goto cK
sO:
	aw = nj
	av = rL
	ax = 86
	goto i
fY:
	Mt = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Mt
	*(*int32)(unsafe.Add(a, _consts[1])) = Mt
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Mu&223 != 65 {
		e = Mu
		goto a
	}
	Mv = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Mv
	*(*int32)(unsafe.Add(a, _consts[1])) = Mv
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Mw&223 != 68 {
		e = Mw
		goto a
	}
	Mx = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Mx
	*(*int32)(unsafe.Add(a, _consts[1])) = Mx
	My = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if My&223 != 79 {
		e = My
		goto a
	}
	Mz = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Mz
	*(*int32)(unsafe.Add(a, _consts[1])) = Mz
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rM&223 != 70 {
		e = rM
		goto a
	}
	nk = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = nk
	*(*int32)(unsafe.Add(a, _consts[1])) = nk
	MA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aju = int32(*(*int8)(unsafe.Add(a, uint32(MA)+uint32(_consts[16]))))
	if aju < 0 {
		at = nk
		au = rM
		goto h
	}
	if MA != 92 {
		goto sZ
	}
	aw = nk
	av = rM
	ax = 77
	goto i
sM:
	if h7 != 101 {
		e = h7
		goto a
	}
	goto fY
sL:
	switch h7 - 65 {
	case 0:
		goto sN
	default:
		e = h7
		goto a
	case 4:
		goto fY
	}
sZ:
	Zy = g
	Zz = nk
	ZA = d
	ZB = f
	goto c2
fZ:
	ML = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = ML
	*(*int32)(unsafe.Add(a, _consts[1])) = ML
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if MM&223 != 84 {
		e = MM
		goto a
	}
	MN = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = MN
	*(*int32)(unsafe.Add(a, _consts[1])) = MN
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rO&223 != 79 {
		e = rO
		goto a
	}
	nn = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = nn
	*(*int32)(unsafe.Add(a, _consts[1])) = nn
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ajx = int32(*(*int8)(unsafe.Add(a, uint32(MO)+uint32(_consts[16]))))
	if ajx < 0 {
		at = nn
		au = rO
		goto h
	}
	if MO != 92 {
		XW = g
		XX = nn
		XY = d
		XZ = f
		goto dm
	}
	aw = nn
	av = rO
	ax = 32
	goto i
kF:
	if h8 != 111 {
		e = h8
		goto a
	}
	goto fZ
kE:
	switch h8 - 76 {
	case 0:
		goto kG
	default:
		e = h8
		goto a
	case 3:
		goto fZ
	}
eq:
	Na = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Na
	*(*int32)(unsafe.Add(a, _consts[1])) = Na
	Nb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nb&223 != 78 {
		e = Nb
		goto a
	}
	Nc = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nc
	*(*int32)(unsafe.Add(a, _consts[1])) = Nc
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Nd&223 != 65 {
		e = Nd
		goto a
	}
	Ne = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ne
	*(*int32)(unsafe.Add(a, _consts[1])) = Ne
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ia&223 != 76 {
		e = ia
		goto a
	}
	ez = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = ez
	*(*int32)(unsafe.Add(a, _consts[1])) = ez
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32(e5) <= 92 {
		goto s0
	}
	if uint32(e5) <= 107 {
		goto s1
	}
	if e5 == 108 {
		goto f0
	}
	if base.I32_extend8_s(e5) < 123 {
		dm = ez
		dn = ia
		goto y
	}
	lo = g
	lp = ez
	lq = d
	lr = f
	goto ag
s2:
	aw = np
	av = rP
	ax = 72
	goto i
f1:
	M3 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = M3
	*(*int32)(unsafe.Add(a, _consts[1])) = M3
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if h9&223 != 82 {
		e = h9
		goto a
	}
	ey = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = ey
	*(*int32)(unsafe.Add(a, _consts[1])) = ey
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(e4) <= 92 {
		goto s3
	}
	if uint32(e4) <= 100 {
		goto s4
	}
	if e4 == 101 {
		goto f2
	}
	if base.I32_extend8_s(e4) < 123 {
		dm = ey
		dn = h9
		goto y
	}
	lg = g
	lh = ey
	li = d
	lj = f
	goto ai
f3:
	MR = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = MR
	*(*int32)(unsafe.Add(a, _consts[1])) = MR
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if MS&223 != 78 {
		e = MS
		goto a
	}
	MT = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = MT
	*(*int32)(unsafe.Add(a, _consts[1])) = MT
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if MU&223 != 67 {
		e = MU
		goto a
	}
	MV = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = MV
	*(*int32)(unsafe.Add(a, _consts[1])) = MV
	MW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if MW&223 != 84 {
		e = MW
		goto a
	}
	MX = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = MX
	*(*int32)(unsafe.Add(a, _consts[1])) = MX
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if MY&223 != 73 {
		e = MY
		goto a
	}
	MZ = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = MZ
	*(*int32)(unsafe.Add(a, _consts[1])) = MZ
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if M0&223 != 79 {
		e = M0
		goto a
	}
	M1 = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = M1
	*(*int32)(unsafe.Add(a, _consts[1])) = M1
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if rP&223 != 78 {
		e = rP
		goto a
	}
	np = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = np
	*(*int32)(unsafe.Add(a, _consts[1])) = np
	M2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ajz = int32(*(*int8)(unsafe.Add(a, uint32(M2)+uint32(_consts[16]))))
	if ajz < 0 {
		at = np
		au = rP
		goto h
	}
	if M2 == 92 {
		goto s2
	}
	acu = g
	acv = np
	acw = d
	acx = f
	goto ct
kB:
	if dB == 111 {
		goto f1
	}
	if dB != 117 {
		e = dB
		goto a
	}
	goto f3
kA:
	if uint32(dB) <= 77 {
		goto s5
	}
	if dB == 78 {
		goto kC
	}
	if uint32(dB) < 80 {
		goto f1
	}
	if dB == 85 {
		goto f3
	}
	e = dB
	goto a
s5:
	if dB != 73 {
		e = dB
		goto a
	}
	goto eq
f2:
	M4 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = M4
	*(*int32)(unsafe.Add(a, _consts[1])) = M4
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if M5&223 != 65 {
		e = M5
		goto a
	}
	M6 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = M6
	*(*int32)(unsafe.Add(a, _consts[1])) = M6
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if M7&223 != 67 {
		e = M7
		goto a
	}
	M8 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = M8
	*(*int32)(unsafe.Add(a, _consts[1])) = M8
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if rQ&223 != 72 {
		e = rQ
		goto a
	}
	nq = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nq
	*(*int32)(unsafe.Add(a, _consts[1])) = nq
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ajA = int32(*(*int8)(unsafe.Add(a, uint32(M9)+uint32(_consts[16]))))
	if ajA < 0 {
		at = nq
		au = rQ
		goto h
	}
	if M9 != 92 {
		aaX = g
		aaY = nq
		aaZ = d
		aa0 = f
		goto cL
	}
	aw = nq
	av = rQ
	ax = 63
	goto i
s3:
	if uint32(e4) <= 68 {
		goto s6
	}
	if e4 == 69 {
		goto f2
	}
	if uint32(e4) < 91 {
		at = ey
		au = h9
		goto h
	}
	if e4 != 92 {
		lg = g
		lh = ey
		li = d
		lj = f
		goto ai
	}
	aw = ey
	av = h9
	ax = 20
	goto i
s6:
	if uint32(e4) < 48 {
		lg = g
		lh = ey
		li = d
		lj = f
		goto ai
	}
	if uint32((e4-65)&255) < 249 {
		dm = ey
		dn = h9
		goto y
	}
	lg = g
	lh = ey
	li = d
	lj = f
	goto ai
s4:
	if e4 == 95 {
		at = ey
		au = h9
		goto h
	}
	if 96 < uint32(e4) {
		dm = ey
		dn = h9
		goto y
	}
	lg = g
	lh = ey
	li = d
	lj = f
	goto ai
f0:
	Nf = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Nf
	*(*int32)(unsafe.Add(a, _consts[1])) = Nf
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if rR&223 != 89 {
		e = rR
		goto a
	}
	nr = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nr
	*(*int32)(unsafe.Add(a, _consts[1])) = nr
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ajB = int32(*(*int8)(unsafe.Add(a, uint32(Ng)+uint32(_consts[16]))))
	if ajB < 0 {
		at = nr
		au = rR
		goto h
	}
	if Ng != 92 {
		aaS = g
		aaT = nr
		aaU = d
		aaV = f
		goto cM
	}
	aw = nr
	av = rR
	ax = 62
	goto i
s0:
	if uint32(e5) <= 75 {
		goto s7
	}
	if e5 == 76 {
		goto f0
	}
	if uint32(e5) < 91 {
		at = ez
		au = ia
		goto h
	}
	if e5 != 92 {
		lo = g
		lp = ez
		lq = d
		lr = f
		goto ag
	}
	aw = ez
	av = ia
	ax = 42
	goto i
s7:
	if uint32(e5) < 48 {
		lo = g
		lp = ez
		lq = d
		lr = f
		goto ag
	}
	if 249 <= uint32((e5-65)&255) {
		lo = g
		lp = ez
		lq = d
		lr = f
		goto ag
	}
	dm = ez
	dn = ia
	goto y
s1:
	if e5 == 95 {
		at = ez
		au = ia
		goto h
	}
	if 96 < uint32(e5) {
		dm = ez
		dn = ia
		goto y
	}
	lo = g
	lp = ez
	lq = d
	lr = f
	goto ag
bY:
	ah = F
	w = g
	r3 = xm
	ie = xk
	aT = e7
	nD = bW
	d9 = xl
	aj = bz
	ea = dy
	j = d
	aU = p
	aV = cT
	aW = T
	aX = s
	aY = q
	x = f
	aZ = c1
	a0 = dp
	a1 = dg
	a2 = do
bZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch r3 {
	case 0:
		goto s8
	case 1:
		goto s9
	default:
	}
	so = ie + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = so
	if uint32(nD+32) <= uint32(ie+2) {
		h = aj
		i = j
		goto b
	}
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(so))))
	if PE != 42 {
		goto ta
	}
	xD = so
	xE = d9
	xF = ea
f4:
	bp = xD
	bq = xE
	br = xF
m:
	PF = 0
	PG = bp
	sq = bq
	sr = br
tb:
	xH = PF
	ss = PG
f5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if xH == 0 {
		goto tc
	}
	PJ = *(*int32)(unsafe.Add(a, _consts[4]))
	kJ = ss + 1
td:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kJ
	PK = kJ + 1
	if uint32(PJ+32) <= uint32(PK) {
		h = aj
		i = j
		goto b
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	if 42 < uint32(su) {
		goto te
	}
	if su == 42 {
		kJ = PK
		goto td
	}
	if su == 0 {
		V = ah
		r = w
		W = aT
		v = sq
		X = sr
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
tf:
	xH = 0
	ss = kJ
	goto f5
f6:
	xl = Ow
	xm = 0
	goto bY
f7:
	Ow = 4
	goto f6
tg:
	xl = NO
	xm = 1
	goto bY
th:
	aw = nB
	av = r1
	ax = 51
	goto i
ti:
	aw = nC
	av = r2
	ax = 84
	goto i
tj:
	aw = nx
	av = rX
	ax = 83
	goto i
tk:
	aw = nz
	av = rZ
	ax = 76
	goto i
tl:
	aw = nA
	av = r0
	ax = 71
	goto i
f8:
	Oq = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Oq
	*(*int32)(unsafe.Add(a, _consts[1])) = Oq
	Or = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Or&223 != 65 {
		e = Or
		goto a
	}
	Os = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Os
	*(*int32)(unsafe.Add(a, _consts[1])) = Os
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Ot&223 != 67 {
		e = Ot
		goto a
	}
	Ou = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Ou
	*(*int32)(unsafe.Add(a, _consts[1])) = Ou
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if r2&223 != 72 {
		e = r2
		goto a
	}
	nC = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = nC
	*(*int32)(unsafe.Add(a, _consts[1])) = nC
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ajM = int32(*(*int8)(unsafe.Add(a, uint32(Ov)+uint32(_consts[16]))))
	if ajM < 0 {
		at = nC
		au = r2
		goto h
	}
	if Ov == 92 {
		goto ti
	}
	abB = g
	abC = nC
	abD = d
	abE = f
	goto cD
tm:
	if uint32(e8) <= 100 {
		goto tn
	}
	if e8 == 101 {
		goto f8
	}
	if base.I32_extend8_s(e8) < 123 {
		dm = eB
		dn = id
		goto y
	}
	ls = g
	lt = eB
	lu = d
	lv = f
	goto af
to:
	if e8 == 69 {
		goto f8
	}
	if uint32(e8) < 91 {
		at = eB
		au = id
		goto h
	}
	if e8 != 92 {
		ls = g
		lt = eB
		lu = d
		lv = f
		goto af
	}
	aw = eB
	av = id
	ax = 52
	goto i
f9:
	Oo = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Oo
	*(*int32)(unsafe.Add(a, _consts[1])) = Oo
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if r1&223 != 70 {
		e = r1
		goto a
	}
	nB = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = nB
	*(*int32)(unsafe.Add(a, _consts[1])) = nB
	Op = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ajL = int32(*(*int8)(unsafe.Add(a, uint32(Op)+uint32(_consts[16]))))
	if ajL < 0 {
		at = nB
		au = r1
		goto h
	}
	if Op == 92 {
		goto th
	}
	Z8 = g
	z2 = b
	Z9 = nB
	aaa = d
	aab = f
	goto cV
tp:
	if e7 != 47 {
		e = e7
		goto a
	}
	xl = 4
	xm = 2
	goto bY
ga:
	Og = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Og
	*(*int32)(unsafe.Add(a, _consts[1])) = Og
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Oh&223 != 72 {
		e = Oh
		goto a
	}
	Oi = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Oi
	*(*int32)(unsafe.Add(a, _consts[1])) = Oi
	Oj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Oj&223 != 73 {
		e = Oj
		goto a
	}
	Ok = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Ok
	*(*int32)(unsafe.Add(a, _consts[1])) = Ok
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Ol&223 != 76 {
		e = Ol
		goto a
	}
	Om = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Om
	*(*int32)(unsafe.Add(a, _consts[1])) = Om
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if r0&223 != 69 {
		e = r0
		goto a
	}
	nA = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = nA
	*(*int32)(unsafe.Add(a, _consts[1])) = nA
	On = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ajK = int32(*(*int8)(unsafe.Add(a, uint32(On)+uint32(_consts[16]))))
	if ajK < 0 {
		at = nA
		au = r0
		goto h
	}
	if On == 92 {
		goto tl
	}
	Zr = g
	Zs = nA
	Zt = d
	Zu = f
	goto c3
gb:
	N6 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = N6
	*(*int32)(unsafe.Add(a, _consts[1])) = N6
	N7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N7&223 != 87 {
		e = N7
		goto a
	}
	N8 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = N8
	*(*int32)(unsafe.Add(a, _consts[1])) = N8
	N9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if N9&223 != 73 {
		e = N9
		goto a
	}
	Oa = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Oa
	*(*int32)(unsafe.Add(a, _consts[1])) = Oa
	Ob = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Ob&223 != 84 {
		e = Ob
		goto a
	}
	Oc = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Oc
	*(*int32)(unsafe.Add(a, _consts[1])) = Oc
	Od = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Od&223 != 67 {
		e = Od
		goto a
	}
	Oe = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Oe
	*(*int32)(unsafe.Add(a, _consts[1])) = Oe
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rZ&223 != 72 {
		e = rZ
		goto a
	}
	nz = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = nz
	*(*int32)(unsafe.Add(a, _consts[1])) = nz
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajJ = int32(*(*int8)(unsafe.Add(a, uint32(Of)+uint32(_consts[16]))))
	if ajJ < 0 {
		at = nz
		au = rZ
		goto h
	}
	if Of == 92 {
		goto tk
	}
	Zm = g
	Zn = nz
	Zo = d
	Zp = f
	goto c4
gc:
	N4 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = N4
	*(*int32)(unsafe.Add(a, _consts[1])) = N4
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rY&223 != 70 {
		e = rY
		goto a
	}
	ny = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = ny
	*(*int32)(unsafe.Add(a, _consts[1])) = ny
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajI = int32(*(*int8)(unsafe.Add(a, uint32(N5)+uint32(_consts[16]))))
	if ajI < 0 {
		at = ny
		au = rY
		goto h
	}
	if N5 != 92 {
		Zh = g
		Zi = ny
		Zj = d
		Zk = f
		goto c5
	}
	aw = ny
	av = rY
	ax = 41
	goto i
gd:
	N1 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = N1
	*(*int32)(unsafe.Add(a, _consts[1])) = N1
	N2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N2&223 != 79 {
		e = N2
		goto a
	}
	N3 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = N3
	*(*int32)(unsafe.Add(a, _consts[1])) = N3
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if id&223 != 82 {
		e = id
		goto a
	}
	eB = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = eB
	*(*int32)(unsafe.Add(a, _consts[1])) = eB
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if 92 < uint32(e8) {
		goto tm
	}
	if 68 < uint32(e8) {
		goto to
	}
	if uint32(e8) < 48 {
		ls = g
		lt = eB
		lu = d
		lv = f
		goto af
	}
	if uint32((e8-65)&255) < 249 {
		dm = eB
		dn = id
		goto y
	}
	ls = g
	lt = eB
	lu = d
	lv = f
	goto af
ge:
	NP = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = NP
	*(*int32)(unsafe.Add(a, _consts[1])) = NP
	NQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NQ&223 != 69 {
		e = NQ
		goto a
	}
	NR = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = NR
	*(*int32)(unsafe.Add(a, _consts[1])) = NR
	NS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if NS&223 != 67 {
		e = NS
		goto a
	}
	NT = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = NT
	*(*int32)(unsafe.Add(a, _consts[1])) = NT
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if NU&223 != 76 {
		e = NU
		goto a
	}
	NV = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = NV
	*(*int32)(unsafe.Add(a, _consts[1])) = NV
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if NW&223 != 65 {
		e = NW
		goto a
	}
	NX = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = NX
	*(*int32)(unsafe.Add(a, _consts[1])) = NX
	NY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if NY&223 != 82 {
		e = NY
		goto a
	}
	NZ = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = NZ
	*(*int32)(unsafe.Add(a, _consts[1])) = NZ
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if rX&223 != 69 {
		e = rX
		goto a
	}
	nx = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = nx
	*(*int32)(unsafe.Add(a, _consts[1])) = nx
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ajH = int32(*(*int8)(unsafe.Add(a, uint32(N0)+uint32(_consts[16]))))
	if ajH < 0 {
		at = nx
		au = rX
		goto h
	}
	if N0 == 92 {
		goto tj
	}
	Zc = g
	Zd = nx
	Ze = d
	Zf = f
	goto c6
tq:
	if 35 < uint32(e7) {
		goto tp
	}
	NO = 4
	switch e7 - 32 {
	case 0:
		Ow = NO
		goto f6
	default:
		e = e7
		goto a
	case 3:
		goto tg
	}
tr:
	if e7 == 13 {
		goto f7
	}
	e = e7
	goto a
ts:
	if uint32(e6) <= 104 {
		goto tt
	}
	if e6 == 105 {
		goto f9
	}
	if base.I32_extend8_s(e6) < 123 {
		dm = eA
		dn = ic
		goto y
	}
	lk = g
	ll = eA
	lm = d
	ln = f
	goto ah
tu:
	if e6 == 73 {
		goto f9
	}
	if uint32(e6) < 91 {
		at = eA
		au = ic
		goto h
	}
	if e6 != 92 {
		lk = g
		ll = eA
		lm = d
		ln = f
		goto ah
	}
	aw = eA
	av = ic
	ax = 29
	goto i
gf:
	NG = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = NG
	*(*int32)(unsafe.Add(a, _consts[1])) = NG
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if NH&223 != 69 {
		e = NH
		goto a
	}
	NI = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = NI
	*(*int32)(unsafe.Add(a, _consts[1])) = NI
	NJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NJ&223 != 78 {
		e = NJ
		goto a
	}
	NK = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = NK
	*(*int32)(unsafe.Add(a, _consts[1])) = NK
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if NL&223 != 68 {
		e = NL
		goto a
	}
	NM = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = NM
	*(*int32)(unsafe.Add(a, _consts[1])) = NM
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if rW&223 != 83 {
		e = rW
		goto a
	}
	nw = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nw
	*(*int32)(unsafe.Add(a, _consts[1])) = nw
	NN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ajG = int32(*(*int8)(unsafe.Add(a, uint32(NN)+uint32(_consts[16]))))
	if ajG < 0 {
		at = nw
		au = rW
		goto h
	}
	if NN != 92 {
		aaN = g
		aaO = nw
		aaP = d
		aaQ = f
		goto cN
	}
	aw = nw
	av = rW
	ax = 61
	goto i
tv:
	if g5 != 116 {
		e = g5
		goto a
	}
	goto gf
eo:
	NC = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = NC
	*(*int32)(unsafe.Add(a, _consts[1])) = NC
	ND = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ND&223 != 65 {
		e = ND
		goto a
	}
	NE = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = NE
	*(*int32)(unsafe.Add(a, _consts[1])) = NE
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rV&223 != 76 {
		e = rV
		goto a
	}
	nv = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = nv
	*(*int32)(unsafe.Add(a, _consts[1])) = nv
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ajF = int32(*(*int8)(unsafe.Add(a, uint32(NF)+uint32(_consts[16]))))
	if ajF < 0 {
		at = nv
		au = rV
		goto h
	}
	if NF != 92 {
		XM = g
		XN = nv
		XO = d
		XP = f
		goto do
	}
	aw = nv
	av = rV
	ax = 30
	goto i
gg:
	NA = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = NA
	*(*int32)(unsafe.Add(a, _consts[1])) = NA
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if NB&223 != 77 {
		e = NB
		goto a
	}
	xk = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = xk
	*(*int32)(unsafe.Add(a, _consts[1])) = xk
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 31 < uint32(e7) {
		goto tq
	}
	if 10 < uint32(e7) {
		goto tr
	}
	if uint32(e7) < 9 {
		e = e7
		goto a
	}
	goto f7
tw:
	if g4 != 117 {
		e = g4
		goto a
	}
	goto gg
tx:
	switch ib - 100 {
	case 0:
		goto ge
	case 1, 3, 4:
		e = ib
		goto a
	case 2:
		goto gd
	case 5:
		goto gc
	default:
	}
	switch ib - 83 {
	case 0:
		goto gb
	case 1, 2, 3:
		e = ib
		goto a
	case 4:
		goto ga
	default:
	}
	switch ib - 115 {
	case 0:
		goto gb
	default:
		e = ib
		goto a
	case 4:
		goto ga
	}
em:
	Nu = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Nu
	*(*int32)(unsafe.Add(a, _consts[1])) = Nu
	Nv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nv&223 != 80 {
		e = Nv
		goto a
	}
	Nw = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nw
	*(*int32)(unsafe.Add(a, _consts[1])) = Nw
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Nx&223 != 84 {
		e = Nx
		goto a
	}
	Ny = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ny
	*(*int32)(unsafe.Add(a, _consts[1])) = Ny
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rU&223 != 89 {
		e = rU
		goto a
	}
	nu = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = nu
	*(*int32)(unsafe.Add(a, _consts[1])) = nu
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajE = int32(*(*int8)(unsafe.Add(a, uint32(Nz)+uint32(_consts[16]))))
	if ajE < 0 {
		at = nu
		au = rU
		goto h
	}
	if Nz != 92 {
		Y7 = g
		Y8 = nu
		Y9 = d
		Za = f
		goto c7
	}
	aw = nu
	av = rU
	ax = 40
	goto i
el:
	Nr = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Nr
	*(*int32)(unsafe.Add(a, _consts[1])) = Nr
	Ns = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ns&223 != 83 {
		e = Ns
		goto a
	}
	Nt = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nt
	*(*int32)(unsafe.Add(a, _consts[1])) = Nt
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ic&223 != 69 {
		e = ic
		goto a
	}
	eA = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = eA
	*(*int32)(unsafe.Add(a, _consts[1])) = eA
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 92 < uint32(e6) {
		goto ts
	}
	if 72 < uint32(e6) {
		goto tu
	}
	if uint32(e6) < 48 {
		lk = g
		ll = eA
		lm = d
		ln = f
		goto ah
	}
	if uint32((e6-65)&255) < 249 {
		dm = eA
		dn = ic
		goto y
	}
	lk = g
	ll = eA
	lm = d
	ln = f
	goto ah
ep:
	No = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = No
	*(*int32)(unsafe.Add(a, _consts[1])) = No
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(g5) <= 84 {
		goto ty
	}
	if 105 < uint32(g5) {
		goto tv
	}
	if g5 != 105 {
		e = g5
		goto a
	}
tz:
	Np = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Np
	*(*int32)(unsafe.Add(a, _consts[1])) = Np
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rT&223 != 84 {
		e = rT
		goto a
	}
	nt = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = nt
	*(*int32)(unsafe.Add(a, _consts[1])) = nt
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ajD = int32(*(*int8)(unsafe.Add(a, uint32(Nq)+uint32(_consts[16]))))
	if ajD < 0 {
		at = nt
		au = rT
		goto h
	}
	if Nq != 92 {
		XR = g
		XS = nt
		XT = d
		XU = f
		goto dn
	}
	aw = nt
	av = rT
	ax = 31
	goto i
en:
	Nm = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Nm
	*(*int32)(unsafe.Add(a, _consts[1])) = Nm
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(g4) <= 85 {
		goto tA
	}
	if 100 < uint32(g4) {
		goto tw
	}
	if g4 != 100 {
		e = g4
		goto a
	}
tB:
	Nn = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nn
	*(*int32)(unsafe.Add(a, _consts[1])) = Nn
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	switch ib - 68 {
	case 0:
		goto ge
	case 1, 3, 4:
		e = ib
		goto a
	case 2:
		goto gd
	case 5:
		goto gc
	default:
		goto tx
	}
tA:
	if g4 == 68 {
		goto tB
	}
	if g4 == 85 {
		goto gg
	}
	e = g4
	goto a
ty:
	if g5 == 73 {
		goto tz
	}
	if g5 == 84 {
		goto gf
	}
	e = g5
	goto a
tt:
	if e6 == 95 {
		at = eA
		au = ic
		goto h
	}
	if 96 < uint32(e6) {
		dm = eA
		dn = ic
		goto y
	}
	lk = g
	ll = eA
	lm = d
	ln = f
	goto ah
tn:
	if e8 == 95 {
		at = eB
		au = id
		goto h
	}
	if 96 < uint32(e8) {
		dm = eB
		dn = id
		goto y
	}
	ls = g
	lt = eB
	lu = d
	lv = f
	goto af
R:
	aN = ah
	aO = w
	aM = hl
	aP = hm
	aQ = j
	aR = x
	goto l
gh:
	PW = da + PU + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = PW
	aj3 = int32(*(*uint8)(unsafe.Add(a, uint32(PW))))
	if aj3&223 != 83 {
		aN = ah
		aO = w
		aM = PT
		aP = PV
		aQ = j
		aR = x
		goto l
	}
	o4 = ah
	o5 = w
	o6 = j
	o7 = x
	goto aA
tC:
	fE = da + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = fE
	*(*int32)(unsafe.Add(a, _consts[1])) = fE
	ajV = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if ajV&223 != 77 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	PL = da + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = PL
	iv = 53
	ajW = int32(*(*uint8)(unsafe.Add(a, uint32(PL))))
	if ajW&223 != 80 {
		hl = fE
		hm = iv
		goto R
	}
	PM = da + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = PM
	ajX = int32(*(*uint8)(unsafe.Add(a, uint32(PM))))
	if ajX&223 != 76 {
		hl = fE
		hm = iv
		goto R
	}
	PN = da + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = PN
	ajY = int32(*(*uint8)(unsafe.Add(a, uint32(PN))))
	if ajY&223 != 69 {
		hl = fE
		hm = iv
		goto R
	}
	PO = da + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = PO
	ajZ = int32(*(*uint8)(unsafe.Add(a, uint32(PO))))
	if ajZ&223 != 77 {
		hl = fE
		hm = iv
		goto R
	}
	PP = da + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = PP
	aj0 = int32(*(*uint8)(unsafe.Add(a, uint32(PP))))
	if aj0&223 != 69 {
		hl = fE
		hm = iv
		goto R
	}
	PQ = da + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = PQ
	aj1 = int32(*(*uint8)(unsafe.Add(a, uint32(PQ))))
	if aj1&223 != 78 {
		hl = fE
		hm = iv
		goto R
	}
	PR = 9
	PS = da + PR
	*(*int32)(unsafe.Add(a, _consts[1])) = PS
	aj2 = int32(*(*uint8)(unsafe.Add(a, uint32(PS))))
	if aj2&223 != 84 {
		aN = ah
		aO = w
		aM = fE
		aP = iv
		aQ = j
		aR = x
		goto l
	}
	PT = fE
	PU = PR
	PV = iv
	goto gh
gi:
	goto tC
t:
	ah = cx
	w = cy
	r3 = 0
	ie = cz
	aT = cA
	nD = cB
	d9 = cC
	aj = cD
	ea = cE
	j = cF
	aU = cG
	aV = cH
	aW = cI
	aX = cJ
	aY = cK
	x = cL
	aZ = cM
	a0 = cN
	a1 = cO
	a2 = cQ
	goto bZ
k:
	xG = *(*int32)(unsafe.Add(a, _consts[4]))
	jC = aJ + 1
tD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jC
	if uint32(xG+32) <= uint32(jC+1) {
		h = aj
		i = j
		goto b
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	if uint32(sp) <= 10 {
		goto tE
	}
	if sp == 13 {
		cx = ah
		cy = w
		cz = jC
		cA = aT
		cB = xG
		cC = aF
		cD = aj
		cE = aG
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
tF:
	jC = jC + 1
	goto tD
ta:
	if PE != 47 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	aJ = so
	aF = d9
	aG = ea
	goto k
tG:
	if dj != 95 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	dG = w
	dH = j
	dI = x
	goto z
tH:
	switch ji - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = jh
		cA = aT
		cB = bt
		cC = cf
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = jh
		aF = cf
		aG = al
		goto k
	}
bd:
	jA = kI + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = jA
	iu = kI + 2
	if uint32(bt+32) <= uint32(iu) {
		h = aj
		i = j
		goto b
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	if uint32(jB) <= 13 {
		goto tI
	}
	if uint32(jB) <= 83 {
		goto tJ
	}
	if jB != 115 {
		aJ = jA
		aF = hk
		aG = al
		goto k
	}
tK:
	*(*int32)(unsafe.Add(a, _consts[15])) = iu
	*(*int32)(unsafe.Add(a, _consts[1])) = iu
	if uint32(bt+32) <= uint32(kI+3) {
		h = aj
		i = j
		goto b
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	if uint32(sn) <= 10 {
		goto tL
	}
	PD = 94
	if sn == 13 {
		cx = ah
		cy = w
		cz = iu
		cA = aT
		cB = bt
		cC = PD
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	aJ = iu
	aF = PD
	aG = al
	goto k
tM:
	if uint32(ji) <= 84 {
		goto tN
	}
	if ji != 116 {
		aJ = jh
		aF = cf
		aG = al
		goto k
	}
tO:
	*(*int32)(unsafe.Add(a, _consts[1])) = ih
	it = cv + 5
	if uint32(bt+32) <= uint32(it) {
		h = aj
		i = j
		goto b
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	if uint32(jx) <= 13 {
		goto tP
	}
	if uint32(jx) <= 69 {
		goto tQ
	}
	if jx != 101 {
		aJ = ih
		aF = cf
		aG = al
		goto k
	}
tR:
	*(*int32)(unsafe.Add(a, _consts[1])) = it
	gr = cv + 6
	if uint32(bt+32) <= uint32(gr) {
		h = aj
		i = j
		goto b
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	if uint32(jy) <= 13 {
		goto tS
	}
	if uint32(jy) <= 78 {
		goto tT
	}
	if jy != 110 {
		aJ = it
		aF = cf
		aG = al
		goto k
	}
tU:
	*(*int32)(unsafe.Add(a, _consts[1])) = gr
	if uint32(bt+32) <= uint32(cv+7) {
		h = aj
		i = j
		goto b
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	if uint32(jz) <= 13 {
		goto tV
	}
	if uint32(jz) <= 68 {
		goto tW
	}
	if jz != 100 {
		aJ = gr
		aF = cf
		aG = al
		goto k
	}
	kI = gr
	hk = cf
	goto bd
tX:
	switch jl - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = jk
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = jk
		aF = a9
		aG = al
		goto k
	}
tY:
	if uint32(jl) <= 80 {
		goto tZ
	}
	if jl != 112 {
		aJ = jk
		aF = a9
		aG = al
		goto k
	}
t0:
	*(*int32)(unsafe.Add(a, _consts[1])) = ii
	ip = cv + 5
	if uint32(bt+32) <= uint32(ip) {
		h = aj
		i = j
		goto b
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	if uint32(jr) <= 13 {
		goto t1
	}
	if uint32(jr) <= 76 {
		goto t2
	}
	if jr != 108 {
		aJ = ii
		aF = a9
		aG = al
		goto k
	}
t3:
	*(*int32)(unsafe.Add(a, _consts[1])) = ip
	iq = cv + 6
	if uint32(bt+32) <= uint32(iq) {
		h = aj
		i = j
		goto b
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if uint32(js) <= 13 {
		goto t4
	}
	if uint32(js) <= 69 {
		goto t5
	}
	if js != 101 {
		aJ = ip
		aF = a9
		aG = al
		goto k
	}
t6:
	*(*int32)(unsafe.Add(a, _consts[1])) = iq
	ir = cv + 7
	if uint32(bt+32) <= uint32(ir) {
		h = aj
		i = j
		goto b
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if uint32(jt) <= 13 {
		goto t7
	}
	if uint32(jt) <= 77 {
		goto t8
	}
	if jt != 109 {
		aJ = iq
		aF = a9
		aG = al
		goto k
	}
t9:
	*(*int32)(unsafe.Add(a, _consts[1])) = ir
	is = cv + 8
	if uint32(bt+32) <= uint32(is) {
		h = aj
		i = j
		goto b
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if uint32(ju) <= 13 {
		goto ua
	}
	if uint32(ju) <= 69 {
		goto ub
	}
	if ju != 101 {
		aJ = ir
		aF = a9
		aG = al
		goto k
	}
uc:
	*(*int32)(unsafe.Add(a, _consts[1])) = is
	gq = cv + 9
	if uint32(bt+32) <= uint32(gq) {
		h = aj
		i = j
		goto b
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(is))))
	if uint32(jv) <= 13 {
		goto ud
	}
	if uint32(jv) <= 78 {
		goto ue
	}
	if jv != 110 {
		aJ = is
		aF = a9
		aG = al
		goto k
	}
uf:
	*(*int32)(unsafe.Add(a, _consts[1])) = gq
	if uint32(bt+32) <= uint32(cv+10) {
		h = aj
		i = j
		goto b
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if uint32(jw) <= 13 {
		goto ug
	}
	if uint32(jw) <= 84 {
		goto uh
	}
	if jw != 116 {
		aJ = gq
		aF = a9
		aG = al
		goto k
	}
	kI = gq
	hk = a9
	goto bd
ui:
	r3 = 2
	ie = Ox
	goto bZ
gj:
	OD = nF
	bt = nD
	dq = d9
	al = ea
uj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	OE = bt + 32
	cv = OD
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fC = cv + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fC
	ba = cv + 2
	if uint32(OE) <= uint32(ba) {
		h = aj
		i = j
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if uint32(dk) <= 68 {
		goto uk
	}
	if uint32(dk) <= 96 {
		goto ul
	}
	if 104 < uint32(dk) {
		goto um
	}
	if dk != 101 {
		goto ar
	}
un:
	*(*int32)(unsafe.Add(a, _consts[15])) = ba
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(bt+32) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if 13 < uint32(jg) {
		goto uo
	}
	if 9 < uint32(jg) {
		goto up
	}
	if jg != 0 {
		aJ = ba
		aF = 53
		aG = al
		goto k
	}
	dG = w
	dH = j
	dI = x
	goto z
uq:
	if nG == 91 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if nG != 13 {
		aJ = nF
		aF = d9
		aG = ea
		goto k
	}
	goto gj
ur:
	if dj == 105 {
		goto gi
	}
	if 122 < base.I32_extend8_s(dj) {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	dG = w
	dH = j
	dI = x
	goto z
gk:
	ig = da + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = ig
	*(*int32)(unsafe.Add(a, _consts[1])) = ig
	ajN = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if ajN&223 != 88 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	Oy = da + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Oy
	nH = 53
	ajO = int32(*(*uint8)(unsafe.Add(a, uint32(Oy))))
	if ajO&223 != 84 {
		hl = ig
		hm = nH
		goto R
	}
	Oz = da + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Oz
	ajP = int32(*(*uint8)(unsafe.Add(a, uint32(Oz))))
	if ajP&223 != 69 {
		hl = ig
		hm = nH
		goto R
	}
	OA = da + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = OA
	ajQ = int32(*(*uint8)(unsafe.Add(a, uint32(OA))))
	if ajQ&223 != 78 {
		hl = ig
		hm = nH
		goto R
	}
	OB = 6
	OC = da + OB
	*(*int32)(unsafe.Add(a, _consts[1])) = OC
	ajR = int32(*(*uint8)(unsafe.Add(a, uint32(OC))))
	if ajR&223 != 68 {
		aN = ah
		aO = w
		aM = ig
		aP = nH
		aQ = j
		aR = x
		goto l
	}
	PT = ig
	PU = OB
	PV = nH
	goto gh
us:
	if uint32(dj) <= 96 {
		goto ut
	}
	if 104 < uint32(dj) {
		goto ur
	}
	if dj != 101 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	goto gk
uu:
	if dj == 47 {
		goto ui
	}
	if uint32(dj) < 65 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if dj == 69 {
		goto gk
	}
	dG = w
	dH = j
	dI = x
	goto z
s9:
	nF = ie + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = nF
	if uint32(nD+32) <= uint32(ie+2) {
		h = aj
		i = j
		goto b
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	if 12 < uint32(nG) {
		goto uq
	}
	if nG == 0 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if nG == 10 {
		goto gj
	}
	aJ = nF
	aF = d9
	aG = ea
	goto k
s8:
	da = ie
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nE = da + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = nE
	if uint32(nD+32) <= uint32(da+11) {
		h = aj
		i = j
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(nE))))
	if 69 < uint32(dj) {
		goto us
	}
	if uint32(dj) <= 32 {
		goto uv
	}
	Ox = da + 1
	if 46 < uint32(dj) {
		goto uu
	}
	if dj != 35 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	r3 = 1
	ie = Ox
	goto bZ
uv:
	if uint32(dj) <= 12 {
		goto uw
	}
	if dj == 13 {
		da = nE
		goto b0
	}
	if dj != 32 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	da = nE
	goto b0
uw:
	if 2 <= uint32((dj-9)&255) {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	da = nE
	goto b0
ut:
	if 90 < uint32(dj) {
		goto tG
	}
	if dj != 73 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	goto gi
ux:
	ajS = *(*int32)(unsafe.Add(a, _consts[4]))
	az = ba
	aC = ajS
	aD = dq
	aE = al
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kx = az + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = kx
	if uint32(aC+32) <= uint32(az+2) {
		h = aj
		i = j
		goto b
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	if uint32(nJ) <= 12 {
		goto uy
	}
	if nJ != 13 {
		goto uz
	}
uA:
	ON = kx
	OO = 0
uB:
	xn = OO
	OP = kx
	ij = aC
	ik = aD
	il = ON
gl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if xn == 0 {
		goto uC
	}
	fe = OP + 1
uD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fe
	if uint32(ij+32) <= uint32(fe+1) {
		h = aj
		i = j
		goto b
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if uint32(jq) <= 13 {
		goto uE
	}
	if uint32(jq) <= 42 {
		goto uF
	}
	if jq == 47 {
		OD = fe
		bt = ij
		dq = ik
		al = il
		goto uj
	}
	az = fe
	aC = ij
	aD = ik
	aE = il
	goto j
gm:
	jk = cv + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = jk
	ii = cv + 4
	if uint32(bt+32) <= uint32(ii) {
		h = aj
		i = j
		goto b
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	if 13 < uint32(jl) {
		goto tY
	}
	if 9 < uint32(jl) {
		goto tX
	}
	if jl != 0 {
		aJ = jk
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
as:
	aJ = ba
	aF = kw
	aG = al
	goto k
gn:
	*(*int32)(unsafe.Add(a, _consts[15])) = ba
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(bt+32) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32(jj) <= 13 {
		goto uG
	}
	if uint32(jj) <= 77 {
		goto uH
	}
	OM = 53
	if jj == 109 {
		a9 = OM
		goto gm
	}
	kw = OM
	goto as
uo:
	if uint32(jg) <= 88 {
		goto uI
	}
	OJ = 53
	if jg != 120 {
		kw = OJ
		goto as
	}
	cf = OJ
uJ:
	jh = cv + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = jh
	ih = cv + 4
	if uint32(bt+32) <= uint32(ih) {
		h = aj
		i = j
		goto b
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if 13 < uint32(ji) {
		goto tM
	}
	if 9 < uint32(ji) {
		goto tH
	}
	if ji != 0 {
		aJ = jh
		aF = cf
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = cf
	aQ = j
	aR = x
	goto l
up:
	OH = 53
	switch jg - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = OH
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ba
		aF = OH
		aG = al
		goto k
	}
uK:
	OG = 53
	if r4 == 13 {
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = OG
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	aJ = ba
	aF = OG
	aG = al
	goto k
uL:
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(bt+32) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32(nI) <= 12 {
		goto uM
	}
	if nI == 42 {
		goto ux
	}
	if nI == 13 {
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = dq
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	kw = dq
	goto as
uN:
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(OE) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32(r5) <= 10 {
		goto uO
	}
	if r5 == 13 {
		cv = ba
		goto be
	}
	kw = dq
	goto as
ar:
	*(*int32)(unsafe.Add(a, _consts[15])) = ba
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(bt+32) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if 10 < uint32(r4) {
		goto uK
	}
	OF = 53
	if r4 == 10 {
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = OF
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	if r4 != 0 {
		aJ = ba
		aF = OF
		aG = al
		goto k
	}
	dG = w
	dH = j
	dI = x
	goto z
uk:
	if uint32(dk) <= 31 {
		goto uP
	}
	if uint32(dk) <= 35 {
		goto uQ
	}
	if dk == 47 {
		goto uL
	}
	if uint32(dk) < 65 {
		aJ = fC
		aF = dq
		aG = al
		goto k
	}
	goto ar
uP:
	if uint32(dk) <= 9 {
		goto uR
	}
	switch dk - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = fC
		cA = aT
		cB = bt
		cC = dq
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = fC
		aF = dq
		aG = al
		goto k
	}
uR:
	if dk == 9 {
		cv = fC
		goto be
	}
	if dk == 0 {
		V = ah
		r = w
		W = aT
		v = dq
		X = al
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	aJ = fC
	aF = dq
	aG = al
	goto k
uQ:
	switch dk - 32 {
	case 0:
		cv = fC
		goto be
	default:
		aJ = fC
		aF = dq
		aG = al
		goto k
	case 3:
		goto uN
	}
um:
	if dk == 105 {
		goto gn
	}
	if 122 < base.I32_extend8_s(dk) {
		aJ = fC
		aF = dq
		aG = al
		goto k
	}
	goto ar
ul:
	if uint32(dk) <= 73 {
		goto uS
	}
	if uint32(dk) < 91 {
		goto ar
	}
	if dk != 95 {
		aJ = fC
		aF = dq
		aG = al
		goto k
	}
	goto ar
uS:
	switch dk - 69 {
	case 0:
		goto un
	default:
		goto ar
	case 4:
		goto gn
	}
uO:
	if r5 == 10 {
		cv = ba
		goto be
	}
	if r5 == 0 {
		V = ah
		r = w
		W = aT
		v = dq
		X = al
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	aJ = ba
	aF = dq
	aG = al
	goto k
uM:
	if nI == 0 {
		V = ah
		r = w
		W = aT
		v = dq
		X = al
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if nI == 10 {
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = dq
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	aJ = ba
	aF = dq
	aG = al
	goto k
uI:
	OI = 53
	if jg != 88 {
		kw = OI
		goto as
	}
	cf = OI
	goto uJ
uG:
	if uint32(jj) <= 9 {
		goto uT
	}
	OK = 53
	switch jj - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = OK
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ba
		aF = OK
		aG = al
		goto k
	}
uT:
	if jj != 0 {
		aJ = ba
		aF = 53
		aG = al
		goto k
	}
	dG = w
	dH = j
	dI = x
	goto z
uH:
	OL = 53
	if jj != 77 {
		kw = OL
		goto as
	}
	a9 = OL
	goto gm
uz:
	if nJ != 42 {
		az = kx
		goto j
	}
	ON = aE
	OO = 1
	goto uB
uy:
	if nJ == 10 {
		goto uA
	}
	if nJ == 0 {
		V = ah
		r = w
		W = aT
		v = aD
		X = aE
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = kx
	goto j
uC:
	OQ = ij + 32
	ay = ik
	l = il
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eb = l + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eb
	bo = l + 2
	if uint32(OQ) <= uint32(bo) {
		h = aj
		i = j
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if uint32(cV) <= 64 {
		goto uU
	}
	if uint32(cV) <= 95 {
		goto uV
	}
	if 104 < uint32(cV) {
		goto uW
	}
	if cV == 96 {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	if cV != 101 {
		goto aP
	}
uX:
	*(*int32)(unsafe.Add(a, _consts[15])) = bo
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	ky = l + 3
	OR = *(*int32)(unsafe.Add(a, _consts[4]))
	nK = OR + 32
	if uint32(nK) <= uint32(ky) {
		h = aj
		i = j
		goto b
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if 87 < uint32(r6) {
		goto uY
	}
	OS = 53
	if r6 == 42 {
		xo = OS
		goto b1
	}
	if r6 != 0 {
		bp = bo
		bq = OS
		br = l
		goto m
	}
	dG = w
	dH = j
	dI = x
	goto z
gp:
	az = aL
	aC = aI
	aD = PA
	aE = PB
	goto j
aa:
	az = io
	aC = aI
	aD = 53
	aE = io
	goto j
aQ:
	az = nS
	aC = aI
	aD = 53
	aE = nT
	goto j
x:
	xn = 1
	OP = dd
	ij = aI
	ik = de
	il = df
	goto gl
uZ:
	if nR != 42 {
		az = fd
		aC = aI
		aD = xC
		aE = fd
		goto j
	}
	dd = fd
	de = xC
	df = fd
	goto x
b2:
	eC = nQ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eC
	fd = nQ + 2
	if uint32(OQ) <= uint32(fd) {
		h = aj
		i = j
		goto b
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if uint32(hj) <= 41 {
		goto u0
	}
	if uint32(hj) <= 83 {
		goto u1
	}
	if hj != 115 {
		io = eC
		goto aa
	}
u2:
	*(*int32)(unsafe.Add(a, _consts[15])) = fd
	*(*int32)(unsafe.Add(a, _consts[1])) = fd
	if uint32(db) <= uint32(nQ+3) {
		h = aj
		i = j
		goto b
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if uint32(nR) <= 12 {
		goto u3
	}
	xC = 94
	if nR == 13 {
		ay = xC
		l = fd
		goto n
	}
	goto uZ
gq:
	*(*int32)(unsafe.Add(a, _consts[1])) = dF
	fc = cw + 4
	if uint32(db) <= uint32(fc) {
		h = aj
		i = j
		goto b
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if uint32(hf) <= 41 {
		goto u4
	}
	if uint32(hf) <= 84 {
		goto u5
	}
	if hf != 116 {
		io = dF
		goto aa
	}
u6:
	*(*int32)(unsafe.Add(a, _consts[1])) = fc
	dc = cw + 5
	if uint32(db) <= uint32(dc) {
		h = aj
		i = j
		goto b
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if uint32(hg) <= 41 {
		goto u7
	}
	if uint32(hg) <= 69 {
		goto u8
	}
	if hg != 101 {
		nS = fc
		nT = dc
		goto aQ
	}
u9:
	*(*int32)(unsafe.Add(a, _consts[1])) = dc
	el = cw + 6
	if uint32(db) <= uint32(el) {
		h = aj
		i = j
		goto b
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if uint32(hh) <= 41 {
		goto va
	}
	if uint32(hh) <= 78 {
		goto vb
	}
	if hh != 110 {
		io = dc
		goto aa
	}
vc:
	*(*int32)(unsafe.Add(a, _consts[1])) = el
	if uint32(db) <= uint32(cw+7) {
		h = aj
		i = j
		goto b
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if uint32(hi) <= 41 {
		goto vd
	}
	if uint32(hi) <= 68 {
		goto ve
	}
	if hi != 100 {
		nS = el
		nT = dc
		goto aQ
	}
	nQ = el
	goto b2
gr:
	PA = 53
	PB = Po
	goto gp
gs:
	*(*int32)(unsafe.Add(a, _consts[15])) = aL
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	dF = cw + 3
	if uint32(db) <= uint32(dF) {
		h = aj
		i = j
		goto b
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(he) <= 41 {
		goto vf
	}
	if uint32(he) <= 88 {
		goto vg
	}
	if he == 120 {
		goto gq
	}
	Po = dF
	goto gr
A:
	PF = 1
	PG = dN
	sq = dO
	sr = l
	goto tb
vh:
	*(*int32)(unsafe.Add(a, _consts[1])) = im
	if uint32(OW) <= uint32(l+4) {
		h = aj
		i = j
		goto b
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	if 42 < uint32(sm) {
		goto vi
	}
	if sm == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if sm != 42 {
		bp = im
		bq = ay
		br = l
		goto m
	}
	dN = im
	dO = ay
	goto A
gt:
	nP = sk + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = nP
	kH = sk + 2
	Pi = Ph + 32
	if uint32(Pi) <= uint32(kH) {
		h = aj
		i = j
		goto b
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(nP))))
	if uint32(sl) <= 82 {
		goto vj
	}
	if sl&223 != 83 {
		bp = nP
		bq = nO
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = kH
	*(*int32)(unsafe.Add(a, _consts[1])) = kH
	if uint32(Pi) <= uint32(sk+3) {
		h = aj
		i = j
		goto b
	}
	Pj = 94
	Pk = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	if Pk == 42 {
		goto vk
	}
	if Pk == 0 {
		o4 = ah
		o5 = w
		o6 = j
		o7 = x
		goto aA
	}
	bp = kH
	bq = Pj
	br = l
	goto m
vl:
	if r8&223 != 84 {
		bp = ky
		bq = dr
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kz
	kG = l + 5
	if uint32(nK) <= uint32(kG) {
		h = aj
		i = j
		goto b
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	if uint32(sh) <= 68 {
		goto vm
	}
	if sh&223 != 69 {
		goto vn
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kG
	jp = l + 6
	if uint32(nK) <= uint32(jp) {
		h = aj
		i = j
		goto b
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(kG))))
	if uint32(si) <= 77 {
		goto vo
	}
	if si&223 != 78 {
		bp = kG
		bq = dr
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jp
	if uint32(nK) <= uint32(l+7) {
		h = aj
		i = j
		goto b
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	if uint32(sj) <= 67 {
		goto vp
	}
	if sj&223 != 68 {
		bp = jp
		bq = dr
		br = l
		goto m
	}
	sk = jp
	Ph = OR
	nO = dr
	goto gt
vq:
	if sa&223 != 80 {
		bp = kA
		bq = bT
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kB
	kC = l + 5
	if uint32(in) <= uint32(kC) {
		h = aj
		i = j
		goto b
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	if uint32(sb) <= 75 {
		goto vr
	}
	if sb&223 != 76 {
		goto vs
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kC
	kD = l + 6
	if uint32(in) <= uint32(kD) {
		h = aj
		i = j
		goto b
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	if uint32(sc) <= 68 {
		goto vt
	}
	if sc&223 != 69 {
		bp = kC
		bq = bT
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kD
	kE = l + 7
	if uint32(in) <= uint32(kE) {
		h = aj
		i = j
		goto b
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(kD))))
	if uint32(sd) <= 76 {
		goto vu
	}
	if sd&223 != 77 {
		goto vv
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kE
	kF = l + 8
	if uint32(in) <= uint32(kF) {
		h = aj
		i = j
		goto b
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(kE))))
	if uint32(se) <= 68 {
		goto vw
	}
	if se&223 != 69 {
		bp = kE
		bq = bT
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kF
	jo = l + 9
	if uint32(in) <= uint32(jo) {
		h = aj
		i = j
		goto b
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	if uint32(sf) <= 77 {
		goto vx
	}
	if sf&223 != 78 {
		goto vy
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jo
	if uint32(in) <= uint32(l+10) {
		h = aj
		i = j
		goto b
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	if uint32(sg) <= 83 {
		goto vz
	}
	if sg&223 != 84 {
		bp = jo
		bq = bT
		br = l
		goto m
	}
	sk = jo
	Ph = OX
	nO = bT
	goto gt
vA:
	cw = bo
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = cw + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ek
	aL = cw + 2
	if uint32(db) <= uint32(aL) {
		h = aj
		i = j
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if uint32(c5) <= 64 {
		goto vB
	}
	if uint32(c5) <= 95 {
		goto vC
	}
	if uint32(c5) <= 104 {
		goto vD
	}
	if c5 == 105 {
		goto gu
	}
	if 122 < base.I32_extend8_s(c5) {
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	}
bf:
	*(*int32)(unsafe.Add(a, _consts[15])) = aL
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	if uint32(db) <= uint32(cw+3) {
		h = aj
		i = j
		goto b
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if 12 < uint32(nL) {
		goto vE
	}
	OZ = 53
	if nL == 10 {
		ay = OZ
		l = aL
		goto n
	}
	if nL == 0 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	az = aL
	aC = aI
	aD = OZ
	aE = aL
	goto j
vF:
	bT = 53
	if r9&223 != 77 {
		xD = bo
		xE = bT
		xF = l
		goto f4
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kA
	kB = l + 4
	if uint32(in) <= uint32(kB) {
		h = aj
		i = j
		goto b
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(kA))))
	if 79 < uint32(sa) {
		goto vq
	}
	if sa == 42 {
		dN = kA
		dO = bT
		goto A
	}
	if sa != 0 {
		bp = kA
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
vG:
	if r9 != 0 {
		bp = bo
		bq = OY
		br = l
		goto m
	}
	dG = w
	dH = j
	dI = x
	goto z
b1:
	dN = bo
	dO = xo
	goto A
gv:
	*(*int32)(unsafe.Add(a, _consts[15])) = bo
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	kA = l + 3
	OX = *(*int32)(unsafe.Add(a, _consts[4]))
	in = OX + 32
	if uint32(in) <= uint32(kA) {
		h = aj
		i = j
		goto b
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if 76 < uint32(r9) {
		goto vF
	}
	OY = 53
	if r9 != 42 {
		goto vG
	}
	xo = OY
	goto b1
uY:
	dr = 53
	if r6&223 != 88 {
		xD = bo
		xE = dr
		xF = l
		goto f4
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ky
	kz = l + 4
	if uint32(nK) <= uint32(kz) {
		h = aj
		i = j
		goto b
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	if 83 < uint32(r8) {
		goto vl
	}
	if r8 == 42 {
		dN = ky
		dO = dr
		goto A
	}
	if r8 != 0 {
		bp = ky
		bq = dr
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = dr
	aQ = j
	aR = x
	goto l
vH:
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	im = l + 3
	OV = *(*int32)(unsafe.Add(a, _consts[4]))
	OW = OV + 32
	if uint32(OW) <= uint32(im) {
		h = aj
		i = j
		goto b
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if uint32(r7) <= 42 {
		goto vI
	}
	if r7 != 47 {
		bp = bo
		bq = ay
		br = l
		goto m
	}
	az = bo
	aC = OV
	aD = ay
	aE = l
	goto j
vJ:
	if uint32(jm) <= 42 {
		goto vK
	}
	if jm == 91 {
		bp = bo
		bq = ay
		br = l
		goto m
	}
	az = bo
	aC = aI
	aD = ay
	aE = l
	goto j
vL:
	switch jm - 10 {
	case 0, 3:
		goto vA
	default:
		az = bo
		aC = aI
		aD = ay
		aE = l
		goto j
	}
uU:
	if uint32(cV) <= 32 {
		goto vM
	}
	if uint32(cV) <= 41 {
		goto vN
	}
	if cV == 47 {
		goto vH
	}
	if cV != 42 {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	dN = eb
	dO = ay
	goto A
vM:
	if uint32(cV) <= 10 {
		goto vO
	}
	if cV == 13 {
		l = eb
		goto n
	}
	if cV != 32 {
		bp = eb
		bq = ay
		br = eb
		goto m
	}
	l = eb
	goto n
vO:
	if cV == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if uint32(cV) < 9 {
		bp = eb
		bq = ay
		br = eb
		goto m
	}
	l = eb
	goto n
vN:
	if cV != 35 {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	db = aI + 32
	if uint32(db) <= uint32(l+3) {
		h = aj
		i = j
		goto b
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if 13 < uint32(jm) {
		goto vJ
	}
	if 9 < uint32(jm) {
		goto vL
	}
	if jm == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = bo
	aC = aI
	aD = ay
	aE = l
	goto j
aP:
	*(*int32)(unsafe.Add(a, _consts[15])) = bo
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	ajT = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ajT+32) <= uint32(l+3) {
		h = aj
		i = j
		goto b
	}
	OT = 53
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if OU == 42 {
		xo = OT
		goto b1
	}
	if OU != 0 {
		bp = bo
		bq = OT
		br = l
		goto m
	}
	dG = w
	dH = j
	dI = x
	goto z
uW:
	if cV == 105 {
		goto gv
	}
	if 122 < base.I32_extend8_s(cV) {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	goto aP
uV:
	if uint32(cV) <= 72 {
		goto vP
	}
	if cV == 73 {
		goto gv
	}
	if uint32(cV) < 91 {
		goto aP
	}
	if cV != 95 {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	goto aP
vP:
	if cV == 69 {
		goto uX
	}
	goto aP
vK:
	if jm != 42 {
		az = bo
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	dd = bo
	de = ay
	df = l
	goto x
vI:
	if r7 == 42 {
		goto vh
	}
	if r7 == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	bp = bo
	bq = ay
	br = l
	goto m
vQ:
	if uint32(g7) <= 80 {
		goto vR
	}
	if g7 != 112 {
		io = dC
		goto aa
	}
vS:
	*(*int32)(unsafe.Add(a, _consts[1])) = e9
	dD = cw + 5
	if uint32(db) <= uint32(dD) {
		h = aj
		i = j
		goto b
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if uint32(g8) <= 41 {
		goto vT
	}
	if uint32(g8) <= 76 {
		goto vU
	}
	if g8 != 108 {
		nS = e9
		nT = dD
		goto aQ
	}
vV:
	*(*int32)(unsafe.Add(a, _consts[1])) = dD
	fa = cw + 6
	if uint32(db) <= uint32(fa) {
		h = aj
		i = j
		goto b
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if uint32(g9) <= 41 {
		goto vW
	}
	if uint32(g9) <= 69 {
		goto vX
	}
	if g9 != 101 {
		io = dD
		goto aa
	}
vY:
	*(*int32)(unsafe.Add(a, _consts[1])) = fa
	dE = cw + 7
	if uint32(db) <= uint32(dE) {
		h = aj
		i = j
		goto b
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if uint32(ha) <= 41 {
		goto vZ
	}
	if uint32(ha) <= 77 {
		goto v0
	}
	if ha != 109 {
		nS = fa
		nT = dE
		goto aQ
	}
v1:
	*(*int32)(unsafe.Add(a, _consts[1])) = dE
	fb = cw + 8
	if uint32(db) <= uint32(fb) {
		h = aj
		i = j
		goto b
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if uint32(hb) <= 41 {
		goto v2
	}
	if uint32(hb) <= 69 {
		goto v3
	}
	if hb != 101 {
		io = dE
		goto aa
	}
v4:
	*(*int32)(unsafe.Add(a, _consts[1])) = fb
	ds = cw + 9
	if uint32(db) <= uint32(ds) {
		h = aj
		i = j
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if uint32(hc) <= 41 {
		goto v5
	}
	if uint32(hc) <= 78 {
		goto v6
	}
	if hc != 110 {
		nS = fb
		nT = ds
		goto aQ
	}
v7:
	*(*int32)(unsafe.Add(a, _consts[1])) = ds
	if uint32(db) <= uint32(cw+10) {
		h = aj
		i = j
		goto b
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if uint32(hd) <= 41 {
		goto v8
	}
	if uint32(hd) <= 84 {
		goto v9
	}
	if hd != 116 {
		io = ds
		goto aa
	}
wa:
	nQ = ds
	goto b2
wb:
	O3 = 53
	if g7 != 13 {
		az = dC
		aC = aI
		aD = O3
		aE = dC
		goto j
	}
	ay = O3
	l = dC
	goto n
wc:
	if jn != 42 {
		az = fD
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	dd = fD
	de = ay
	df = l
	goto x
wd:
	*(*int32)(unsafe.Add(a, _consts[1])) = fD
	if uint32(db) <= uint32(cw+4) {
		h = aj
		i = j
		goto b
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if uint32(jn) <= 13 {
		goto we
	}
	if 42 < uint32(jn) {
		goto wf
	}
	goto wc
gu:
	*(*int32)(unsafe.Add(a, _consts[15])) = aL
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	dC = cw + 3
	if uint32(db) <= uint32(dC) {
		h = aj
		i = j
		goto b
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(g6) <= 41 {
		goto wg
	}
	if uint32(g6) <= 77 {
		goto wh
	}
	if g6 != 109 {
		Po = dC
		goto gr
	}
wi:
	*(*int32)(unsafe.Add(a, _consts[1])) = dC
	e9 = cw + 4
	if uint32(db) <= uint32(e9) {
		h = aj
		i = j
		goto b
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if 41 < uint32(g7) {
		goto vQ
	}
	if 10 < uint32(g7) {
		goto wb
	}
	xq = 53
	if g7 == 10 {
		ay = xq
		l = dC
		goto n
	}
	if g7 != 0 {
		az = dC
		aC = aI
		aD = xq
		aE = dC
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xq
	aQ = j
	aR = x
	goto l
vE:
	xp = 53
	if nL == 13 {
		ay = xp
		l = aL
		goto n
	}
	if nL != 42 {
		az = aL
		aC = aI
		aD = xp
		aE = aL
		goto j
	}
	dd = aL
	de = xp
	df = aL
	goto x
wj:
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	fD = cw + 3
	if uint32(db) <= uint32(fD) {
		h = aj
		i = j
		goto b
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(nN) <= 12 {
		goto wk
	}
	if nN == 42 {
		goto wd
	}
	if nN != 13 {
		az = aL
		aC = aI
		aD = ay
		aE = aL
		goto j
	}
	l = aL
	goto n
wl:
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	if uint32(db) <= uint32(cw+3) {
		h = aj
		i = j
		goto b
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(nM) <= 12 {
		goto wm
	}
	if nM == 13 {
		cw = aL
		goto aR
	}
	if nM != 42 {
		az = aL
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	dd = aL
	de = ay
	df = l
	goto x
vB:
	if uint32(c5) <= 31 {
		goto wn
	}
	if uint32(c5) <= 41 {
		goto wo
	}
	if c5 == 47 {
		goto wj
	}
	if c5 != 42 {
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	dd = ek
	de = ay
	df = l
	goto x
wn:
	if uint32(c5) <= 9 {
		goto wp
	}
	switch c5 - 10 {
	case 0, 3:
		l = ek
		goto n
	default:
		az = ek
		aC = aI
		aD = ay
		aE = ek
		goto j
	}
wp:
	if c5 == 9 {
		cw = ek
		goto aR
	}
	if c5 == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = ek
	aC = aI
	aD = ay
	aE = l
	goto j
wo:
	switch c5 - 32 {
	case 0:
		cw = ek
		goto aR
	default:
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	case 3:
		goto wl
	}
vC:
	if uint32(c5) <= 72 {
		goto wq
	}
	if c5 == 73 {
		goto gu
	}
	if uint32(c5) < 91 {
		goto bf
	}
	if c5 != 95 {
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	goto bf
wq:
	if c5 != 69 {
		goto bf
	}
	goto gs
vD:
	if c5 == 101 {
		goto gs
	}
	if c5 == 96 {
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	goto bf
wm:
	if nM == 10 {
		cw = aL
		goto aR
	}
	if nM == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = aL
	aC = aI
	aD = ay
	aE = l
	goto j
wk:
	if nN == 10 {
		l = aL
		goto n
	}
	if nN == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = aL
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = aL
	aC = aI
	aD = ay
	aE = aL
	goto j
wg:
	if uint32(g6) <= 10 {
		goto wr
	}
	O1 = 53
	if g6 != 13 {
		az = aL
		aC = aI
		aD = O1
		aE = aL
		goto j
	}
	ay = O1
	l = aL
	goto n
wr:
	O0 = 53
	if g6 == 10 {
		ay = O0
		l = aL
		goto n
	}
	if g6 == 0 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	az = aL
	aC = aI
	aD = O0
	aE = aL
	goto j
wh:
	if g6 == 77 {
		goto wi
	}
	O2 = 53
	if g6 != 42 {
		az = aL
		aC = aI
		aD = O2
		aE = dC
		goto j
	}
	dd = aL
	de = O2
	df = dC
	goto x
we:
	if uint32(jn) <= 9 {
		goto ws
	}
	switch jn - 10 {
	case 0, 3:
		l = fD
		goto n
	default:
		az = fD
		aC = aI
		aD = ay
		aE = fD
		goto j
	}
ws:
	if jn == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = fD
	aC = aI
	aD = ay
	aE = l
	goto j
wf:
	if jn != 47 {
		az = fD
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	cw = fD
	goto aR
vR:
	if g7 == 80 {
		goto vS
	}
	O4 = 53
	if g7 != 42 {
		az = dC
		aC = aI
		aD = O4
		aE = dC
		goto j
	}
	dd = dC
	de = O4
	df = dC
	goto x
vT:
	if uint32(g8) <= 10 {
		goto wt
	}
	O5 = 53
	if g8 != 13 {
		az = e9
		aC = aI
		aD = O5
		aE = e9
		goto j
	}
	ay = O5
	l = e9
	goto n
wt:
	xr = 53
	if g8 == 10 {
		ay = xr
		l = e9
		goto n
	}
	if g8 != 0 {
		az = e9
		aC = aI
		aD = xr
		aE = e9
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xr
	aQ = j
	aR = x
	goto l
vU:
	if g8 == 76 {
		goto vV
	}
	O6 = 53
	if g8 != 42 {
		az = e9
		aC = aI
		aD = O6
		aE = dD
		goto j
	}
	dd = e9
	de = O6
	df = dD
	goto x
vW:
	if uint32(g9) <= 10 {
		goto wu
	}
	O7 = 53
	if g9 != 13 {
		az = dD
		aC = aI
		aD = O7
		aE = dD
		goto j
	}
	ay = O7
	l = dD
	goto n
wu:
	xs = 53
	if g9 == 10 {
		ay = xs
		l = dD
		goto n
	}
	if g9 != 0 {
		az = dD
		aC = aI
		aD = xs
		aE = dD
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xs
	aQ = j
	aR = x
	goto l
vX:
	if g9 == 69 {
		goto vY
	}
	O8 = 53
	if g9 != 42 {
		az = dD
		aC = aI
		aD = O8
		aE = dD
		goto j
	}
	dd = dD
	de = O8
	df = dD
	goto x
vZ:
	if uint32(ha) <= 10 {
		goto wv
	}
	O9 = 53
	if ha != 13 {
		az = fa
		aC = aI
		aD = O9
		aE = fa
		goto j
	}
	ay = O9
	l = fa
	goto n
wv:
	xt = 53
	if ha == 10 {
		ay = xt
		l = fa
		goto n
	}
	if ha != 0 {
		az = fa
		aC = aI
		aD = xt
		aE = fa
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xt
	aQ = j
	aR = x
	goto l
v0:
	if ha == 77 {
		goto v1
	}
	Pa = 53
	if ha != 42 {
		az = fa
		aC = aI
		aD = Pa
		aE = dE
		goto j
	}
	dd = fa
	de = Pa
	df = dE
	goto x
v2:
	if uint32(hb) <= 10 {
		goto ww
	}
	Pb = 53
	if hb != 13 {
		az = dE
		aC = aI
		aD = Pb
		aE = dE
		goto j
	}
	ay = Pb
	l = dE
	goto n
ww:
	xu = 53
	if hb == 10 {
		ay = xu
		l = dE
		goto n
	}
	if hb != 0 {
		az = dE
		aC = aI
		aD = xu
		aE = dE
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xu
	aQ = j
	aR = x
	goto l
v3:
	if hb == 69 {
		goto v4
	}
	Pc = 53
	if hb != 42 {
		az = dE
		aC = aI
		aD = Pc
		aE = dE
		goto j
	}
	dd = dE
	de = Pc
	df = dE
	goto x
v5:
	if uint32(hc) <= 10 {
		goto wx
	}
	Pd = 53
	if hc != 13 {
		az = fb
		aC = aI
		aD = Pd
		aE = fb
		goto j
	}
	ay = Pd
	l = fb
	goto n
wx:
	xv = 53
	if hc == 10 {
		ay = xv
		l = fb
		goto n
	}
	if hc != 0 {
		az = fb
		aC = aI
		aD = xv
		aE = fb
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xv
	aQ = j
	aR = x
	goto l
v6:
	if hc == 78 {
		goto v7
	}
	Pe = 53
	if hc != 42 {
		az = fb
		aC = aI
		aD = Pe
		aE = ds
		goto j
	}
	dd = fb
	de = Pe
	df = ds
	goto x
v8:
	if uint32(hd) <= 10 {
		goto wy
	}
	Pf = 53
	if hd != 13 {
		az = ds
		aC = aI
		aD = Pf
		aE = ds
		goto j
	}
	ay = Pf
	l = ds
	goto n
wy:
	xw = 53
	if hd == 10 {
		ay = xw
		l = ds
		goto n
	}
	if hd != 0 {
		az = ds
		aC = aI
		aD = xw
		aE = ds
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xw
	aQ = j
	aR = x
	goto l
v9:
	if hd == 84 {
		goto wa
	}
	Pg = 53
	if hd != 42 {
		az = ds
		aC = aI
		aD = Pg
		aE = ds
		goto j
	}
	dd = ds
	de = Pg
	df = ds
	goto x
vr:
	if sb == 42 {
		goto wz
	}
	if sb != 0 {
		bp = kB
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
wz:
	dN = kB
	dO = bT
	goto A
vs:
	bp = kB
	bq = bT
	br = l
	goto m
vt:
	if sc == 42 {
		dN = kC
		dO = bT
		goto A
	}
	if sc != 0 {
		bp = kC
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
vu:
	if sd == 42 {
		goto wA
	}
	if sd != 0 {
		bp = kD
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
wA:
	dN = kD
	dO = bT
	goto A
vv:
	bp = kD
	bq = bT
	br = l
	goto m
vw:
	if se == 42 {
		dN = kE
		dO = bT
		goto A
	}
	if se != 0 {
		bp = kE
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
vx:
	if sf == 42 {
		goto wB
	}
	if sf != 0 {
		bp = kF
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
wB:
	dN = kF
	dO = bT
	goto A
vy:
	bp = kF
	bq = bT
	br = l
	goto m
vz:
	if sg == 42 {
		dN = jo
		dO = bT
		goto A
	}
	if sg != 0 {
		bp = jo
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
vm:
	if sh == 42 {
		goto wC
	}
	if sh != 0 {
		bp = kz
		bq = dr
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = dr
	aQ = j
	aR = x
	goto l
wC:
	dN = kz
	dO = dr
	goto A
vn:
	bp = kz
	bq = dr
	br = l
	goto m
vo:
	if si == 42 {
		dN = kG
		dO = dr
		goto A
	}
	if si != 0 {
		bp = kG
		bq = dr
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = dr
	aQ = j
	aR = x
	goto l
vp:
	if sj == 42 {
		goto wD
	}
	if sj != 0 {
		bp = jp
		bq = dr
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = dr
	aQ = j
	aR = x
	goto l
wD:
	dN = jp
	dO = dr
	goto A
vj:
	if sl == 42 {
		dN = nP
		dO = nO
		goto A
	}
	if sl != 0 {
		bp = nP
		bq = nO
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = nO
	aQ = j
	aR = x
	goto l
vk:
	dN = kH
	dO = Pj
	goto A
vi:
	if sm != 47 {
		bp = im
		bq = ay
		br = im
		goto m
	}
	l = im
	goto n
vf:
	if uint32(he) <= 10 {
		goto wE
	}
	Pm = 53
	if he == 13 {
		ay = Pm
		l = aL
		goto n
	}
	PA = Pm
	PB = aL
	goto gp
wE:
	Pl = 53
	if he == 10 {
		ay = Pl
		l = aL
		goto n
	}
	if he == 0 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	az = aL
	aC = aI
	aD = Pl
	aE = aL
	goto j
vg:
	if he == 88 {
		goto gq
	}
	Pn = 53
	if he != 42 {
		az = aL
		aC = aI
		aD = Pn
		aE = dF
		goto j
	}
	dd = aL
	de = Pn
	df = dF
	goto x
u4:
	if uint32(hf) <= 10 {
		goto wF
	}
	Pp = 53
	if hf != 13 {
		az = dF
		aC = aI
		aD = Pp
		aE = dF
		goto j
	}
	ay = Pp
	l = dF
	goto n
wF:
	xx = 53
	if hf == 10 {
		ay = xx
		l = dF
		goto n
	}
	if hf != 0 {
		az = dF
		aC = aI
		aD = xx
		aE = dF
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xx
	aQ = j
	aR = x
	goto l
u5:
	if hf == 84 {
		goto u6
	}
	Pq = 53
	if hf != 42 {
		az = dF
		aC = aI
		aD = Pq
		aE = dF
		goto j
	}
	dd = dF
	de = Pq
	df = dF
	goto x
u7:
	if uint32(hg) <= 10 {
		goto wG
	}
	Pr = 53
	if hg != 13 {
		az = fc
		aC = aI
		aD = Pr
		aE = fc
		goto j
	}
	ay = Pr
	l = fc
	goto n
wG:
	xy = 53
	if hg == 10 {
		ay = xy
		l = fc
		goto n
	}
	if hg != 0 {
		az = fc
		aC = aI
		aD = xy
		aE = fc
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xy
	aQ = j
	aR = x
	goto l
u8:
	if hg == 69 {
		goto u9
	}
	Ps = 53
	if hg != 42 {
		az = fc
		aC = aI
		aD = Ps
		aE = dc
		goto j
	}
	dd = fc
	de = Ps
	df = dc
	goto x
va:
	if uint32(hh) <= 10 {
		goto wH
	}
	Pt = 53
	if hh != 13 {
		az = dc
		aC = aI
		aD = Pt
		aE = dc
		goto j
	}
	ay = Pt
	l = dc
	goto n
wH:
	xz = 53
	if hh == 10 {
		ay = xz
		l = dc
		goto n
	}
	if hh != 0 {
		az = dc
		aC = aI
		aD = xz
		aE = dc
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xz
	aQ = j
	aR = x
	goto l
vb:
	if hh == 78 {
		goto vc
	}
	Pu = 53
	if hh != 42 {
		az = dc
		aC = aI
		aD = Pu
		aE = dc
		goto j
	}
	dd = dc
	de = Pu
	df = dc
	goto x
vd:
	if uint32(hi) <= 10 {
		goto wI
	}
	Pv = 53
	if hi != 13 {
		az = el
		aC = aI
		aD = Pv
		aE = el
		goto j
	}
	ay = Pv
	l = el
	goto n
wI:
	xA = 53
	if hi == 10 {
		ay = xA
		l = el
		goto n
	}
	if hi != 0 {
		az = el
		aC = aI
		aD = xA
		aE = el
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xA
	aQ = j
	aR = x
	goto l
ve:
	if hi == 68 {
		nQ = el
		goto b2
	}
	Pw = 53
	if hi != 42 {
		az = el
		aC = aI
		aD = Pw
		aE = dc
		goto j
	}
	dd = el
	de = Pw
	df = dc
	goto x
u0:
	if uint32(hj) <= 10 {
		goto wJ
	}
	Px = 53
	if hj != 13 {
		az = eC
		aC = aI
		aD = Px
		aE = eC
		goto j
	}
	ay = Px
	l = eC
	goto n
wJ:
	xB = 53
	if hj == 10 {
		ay = xB
		l = eC
		goto n
	}
	if hj != 0 {
		az = eC
		aC = aI
		aD = xB
		aE = eC
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xB
	aQ = j
	aR = x
	goto l
u1:
	if hj == 83 {
		goto u2
	}
	Py = 53
	if hj != 42 {
		az = eC
		aC = aI
		aD = Py
		aE = eC
		goto j
	}
	dd = eC
	de = Py
	df = eC
	goto x
u3:
	Pz = 94
	if nR == 10 {
		ay = Pz
		l = fd
		goto n
	}
	if nR == 0 {
		o4 = ah
		o5 = w
		o6 = j
		o7 = x
		goto aA
	}
	az = fd
	aC = aI
	aD = Pz
	aE = fd
	goto j
wK:
	xn = 0
	il = fe
	goto gl
uE:
	if uint32(jq) <= 9 {
		goto wL
	}
	switch jq - 10 {
	case 0, 3:
		goto wK
	default:
		az = fe
		aC = ij
		aD = ik
		aE = fe
		goto j
	}
wL:
	if jq == 0 {
		V = ah
		r = w
		W = aT
		v = ik
		X = il
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = fe
	aC = ij
	aD = ik
	aE = il
	goto j
uF:
	if jq != 42 {
		az = fe
		aC = ij
		aD = ik
		aE = il
		goto j
	}
	fe = fe + 1
	goto uD
tZ:
	if jl != 80 {
		aJ = jk
		aF = a9
		aG = al
		goto k
	}
	goto t0
t1:
	if uint32(jr) <= 9 {
		goto wM
	}
	switch jr - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ii
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ii
		aF = a9
		aG = al
		goto k
	}
wM:
	if jr != 0 {
		aJ = ii
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
t2:
	if jr != 76 {
		aJ = ii
		aF = a9
		aG = al
		goto k
	}
	goto t3
t4:
	if uint32(js) <= 9 {
		goto wN
	}
	switch js - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ip
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ip
		aF = a9
		aG = al
		goto k
	}
wN:
	if js != 0 {
		aJ = ip
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
t5:
	if js != 69 {
		aJ = ip
		aF = a9
		aG = al
		goto k
	}
	goto t6
t7:
	if uint32(jt) <= 9 {
		goto wO
	}
	switch jt - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = iq
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = iq
		aF = a9
		aG = al
		goto k
	}
wO:
	if jt != 0 {
		aJ = iq
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
t8:
	if jt != 77 {
		aJ = iq
		aF = a9
		aG = al
		goto k
	}
	goto t9
ua:
	if uint32(ju) <= 9 {
		goto wP
	}
	switch ju - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ir
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ir
		aF = a9
		aG = al
		goto k
	}
wP:
	if ju != 0 {
		aJ = ir
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
ub:
	if ju != 69 {
		aJ = ir
		aF = a9
		aG = al
		goto k
	}
	goto uc
ud:
	if uint32(jv) <= 9 {
		goto wQ
	}
	switch jv - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = is
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = is
		aF = a9
		aG = al
		goto k
	}
wQ:
	if jv != 0 {
		aJ = is
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
ue:
	if jv != 78 {
		aJ = is
		aF = a9
		aG = al
		goto k
	}
	goto uf
ug:
	if uint32(jw) <= 9 {
		goto wR
	}
	switch jw - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = gq
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = gq
		aF = a9
		aG = al
		goto k
	}
wR:
	if jw != 0 {
		aJ = gq
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
uh:
	if jw != 84 {
		aJ = gq
		aF = a9
		aG = al
		goto k
	}
	kI = gq
	hk = a9
	goto bd
tN:
	if ji != 84 {
		aJ = jh
		aF = cf
		aG = al
		goto k
	}
	goto tO
tP:
	if uint32(jx) <= 9 {
		goto wS
	}
	switch jx - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ih
		cA = aT
		cB = bt
		cC = cf
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ih
		aF = cf
		aG = al
		goto k
	}
wS:
	if jx != 0 {
		aJ = ih
		aF = cf
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = cf
	aQ = j
	aR = x
	goto l
tQ:
	if jx != 69 {
		aJ = ih
		aF = cf
		aG = al
		goto k
	}
	goto tR
tS:
	if uint32(jy) <= 9 {
		goto wT
	}
	switch jy - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = it
		cA = aT
		cB = bt
		cC = cf
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = it
		aF = cf
		aG = al
		goto k
	}
wT:
	if jy != 0 {
		aJ = it
		aF = cf
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = cf
	aQ = j
	aR = x
	goto l
tT:
	if jy != 78 {
		aJ = it
		aF = cf
		aG = al
		goto k
	}
	goto tU
tV:
	if uint32(jz) <= 9 {
		goto wU
	}
	switch jz - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = gr
		cA = aT
		cB = bt
		cC = cf
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = gr
		aF = cf
		aG = al
		goto k
	}
wU:
	if jz != 0 {
		aJ = gr
		aF = cf
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = cf
	aQ = j
	aR = x
	goto l
tW:
	if jz != 68 {
		aJ = gr
		aF = cf
		aG = al
		goto k
	}
	kI = gr
	hk = cf
	goto bd
tI:
	if uint32(jB) <= 9 {
		goto wV
	}
	switch jB - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = jA
		cA = aT
		cB = bt
		cC = hk
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = jA
		aF = hk
		aG = al
		goto k
	}
wV:
	if jB != 0 {
		aJ = jA
		aF = hk
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = hk
	aQ = j
	aR = x
	goto l
tJ:
	if jB != 83 {
		aJ = jA
		aF = hk
		aG = al
		goto k
	}
	goto tK
tL:
	PC = 94
	if sn == 10 {
		goto wW
	}
	if sn == 0 {
		o4 = ah
		o5 = w
		o6 = j
		o7 = x
		goto aA
	}
	aJ = iu
	aF = PC
	aG = al
	goto k
wW:
	cx = ah
	cy = w
	cz = iu
	cA = aT
	cB = bt
	cC = PC
	cD = aj
	cE = al
	cF = j
	cG = aU
	cH = aV
	cI = aW
	cJ = aX
	cK = aY
	cL = x
	cM = aZ
	cN = a0
	cO = a1
	cQ = a2
	goto t
tE:
	if sp == 0 {
		V = ah
		r = w
		W = aT
		v = aF
		X = aG
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if sp == 10 {
		cx = ah
		cy = w
		cz = jC
		cA = aT
		cB = xG
		cC = aF
		cD = aj
		cE = aG
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	goto tF
tc:
	ajU = *(*int32)(unsafe.Add(a, _consts[4]))
	st = ss + 1
wX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = st
	xI = st + 1
	if uint32(ajU+32) <= uint32(xI) {
		h = aj
		i = j
		goto b
	}
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(st))))
	if PH == 0 {
		V = ah
		r = w
		W = aT
		v = sq
		X = sr
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if PH != 42 {
		st = xI
		goto wX
	}
	PI = 1
	xH = PI
	ss = xI - PI
	goto f5
te:
	if su == 47 {
		cx = ah
		cy = w
		cz = kJ
		cA = aT
		cB = PJ
		cC = sq
		cD = aj
		cE = sr
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	goto tf
gw:
	Qg = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Qg
	*(*int32)(unsafe.Add(a, _consts[1])) = Qg
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if sx&223 != 69 {
		e = sx
		goto a
	}
	nX = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = nX
	*(*int32)(unsafe.Add(a, _consts[1])) = nX
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aj7 = int32(*(*int8)(unsafe.Add(a, uint32(Qh)+uint32(_consts[16]))))
	if aj7 < 0 {
		at = nX
		au = sx
		goto h
	}
	if Qh != 92 {
		W6 = g
		W7 = nX
		W8 = d
		W9 = f
		goto dw
	}
	aw = nX
	av = sx
	ax = 19
	goto i
ek:
	P8 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = P8
	*(*int32)(unsafe.Add(a, _consts[1])) = P8
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if P9&223 != 65 {
		e = P9
		goto a
	}
	Qa = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Qa
	*(*int32)(unsafe.Add(a, _consts[1])) = Qa
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qb&223 != 85 {
		e = Qb
		goto a
	}
	Qc = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Qc
	*(*int32)(unsafe.Add(a, _consts[1])) = Qc
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qd&223 != 76 {
		e = Qd
		goto a
	}
	Qe = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Qe
	*(*int32)(unsafe.Add(a, _consts[1])) = Qe
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if sw&223 != 84 {
		e = sw
		goto a
	}
	nW = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nW
	*(*int32)(unsafe.Add(a, _consts[1])) = nW
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aj6 = int32(*(*int8)(unsafe.Add(a, uint32(Qf)+uint32(_consts[16]))))
	if aj6 < 0 {
		at = nW
		au = sw
		goto h
	}
	if Qf != 92 {
		aaI = g
		aaJ = nW
		aaK = d
		aaL = f
		goto cO
	}
	aw = nW
	av = sw
	ax = 60
	goto i
wY:
	if iw != 102 {
		e = iw
		goto a
	}
	goto ek
ej:
	P0 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = P0
	*(*int32)(unsafe.Add(a, _consts[1])) = P0
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if P1&223 != 76 {
		e = P1
		goto a
	}
	P2 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = P2
	*(*int32)(unsafe.Add(a, _consts[1])) = P2
	P3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P3&223 != 65 {
		e = P3
		goto a
	}
	P4 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = P4
	*(*int32)(unsafe.Add(a, _consts[1])) = P4
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if P5&223 != 82 {
		e = P5
		goto a
	}
	P6 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = P6
	*(*int32)(unsafe.Add(a, _consts[1])) = P6
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if sv&223 != 69 {
		e = sv
		goto a
	}
	nV = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nV
	*(*int32)(unsafe.Add(a, _consts[1])) = nV
	P7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aj5 = int32(*(*int8)(unsafe.Add(a, uint32(P7)+uint32(_consts[16]))))
	if aj5 < 0 {
		at = nV
		au = sv
		goto h
	}
	if P7 != 92 {
		aaD = g
		aaE = nV
		aaF = d
		aaG = f
		goto cP
	}
	aw = nV
	av = sv
	ax = 59
	goto i
kx:
	if 99 < uint32(iw) {
		goto wY
	}
	if iw != 99 {
		e = iw
		goto a
	}
	goto ej
gx:
	nU = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = nU
	*(*int32)(unsafe.Add(a, _consts[1])) = nU
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aj4 = int32(*(*int8)(unsafe.Add(a, uint32(PZ)+uint32(_consts[16]))))
	if aj4 < 0 {
		at = nU
		au = ec
		goto h
	}
	if PZ != 92 {
		Wf = g
		Wg = nU
		Wh = d
		Wi = f
		goto dF
	}
	aw = nU
	av = ec
	ax = 9
	goto i
kv:
	if ec == 105 {
		goto gw
	}
	if ec != 111 {
		e = ec
		goto a
	}
	goto gx
ku:
	if uint32(ec) <= 72 {
		goto wZ
	}
	if ec == 73 {
		goto gw
	}
	if ec == 79 {
		goto gx
	}
	e = ec
	goto a
wZ:
	if ec == 69 {
		goto kw
	}
	e = ec
	goto a
gy:
	QU = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = QU
	*(*int32)(unsafe.Add(a, _consts[1])) = QU
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if sE&223 != 69 {
		e = sE
		goto a
	}
	n4 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = n4
	*(*int32)(unsafe.Add(a, _consts[1])) = n4
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ake = int32(*(*int8)(unsafe.Add(a, uint32(QV)+uint32(_consts[16]))))
	if ake < 0 {
		at = n4
		au = sE
		goto h
	}
	if QV != 92 {
		XB = g
		XC = n4
		XD = d
		XE = f
		goto dq
	}
	aw = n4
	av = sE
	ax = 27
	goto i
gz:
	QH = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = QH
	*(*int32)(unsafe.Add(a, _consts[1])) = QH
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if QI&223 != 78 {
		e = QI
		goto a
	}
	QJ = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = QJ
	*(*int32)(unsafe.Add(a, _consts[1])) = QJ
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(ho) <= 84 {
		goto w0
	}
	if uint32(ho) < 115 {
		e = ho
		goto a
	}
	if ho == 115 {
		goto gA
	}
	if 117 <= uint32(ho) {
		e = ho
		goto a
	}
w1:
	QK = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = QK
	*(*int32)(unsafe.Add(a, _consts[1])) = QK
	QL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if QL&223 != 73 {
		e = QL
		goto a
	}
	QM = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = QM
	*(*int32)(unsafe.Add(a, _consts[1])) = QM
	QN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if QN&223 != 78 {
		e = QN
		goto a
	}
	QO = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = QO
	*(*int32)(unsafe.Add(a, _consts[1])) = QO
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if QP&223 != 85 {
		e = QP
		goto a
	}
	QQ = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = QQ
	*(*int32)(unsafe.Add(a, _consts[1])) = QQ
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if sC&223 != 69 {
		e = sC
		goto a
	}
	n2 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = n2
	*(*int32)(unsafe.Add(a, _consts[1])) = n2
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	akc = int32(*(*int8)(unsafe.Add(a, uint32(QR)+uint32(_consts[16]))))
	if akc < 0 {
		at = n2
		au = sC
		goto h
	}
	if QR != 92 {
		abw = g
		abx = n2
		aby = d
		abz = f
		goto cE
	}
	aw = n2
	av = sC
	ax = 70
	goto i
gB:
	Qy = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Qy
	*(*int32)(unsafe.Add(a, _consts[1])) = Qy
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(hn) <= 79 {
		goto w2
	}
	if 97 < uint32(hn) {
		goto w3
	}
	if hn != 97 {
		e = hn
		goto a
	}
w4:
	Qz = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Qz
	*(*int32)(unsafe.Add(a, _consts[1])) = Qz
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QA&223 != 83 {
		e = QA
		goto a
	}
	QB = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = QB
	*(*int32)(unsafe.Add(a, _consts[1])) = QB
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sA&223 != 83 {
		e = sA
		goto a
	}
	n0 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n0
	*(*int32)(unsafe.Add(a, _consts[1])) = n0
	QC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aka = int32(*(*int8)(unsafe.Add(a, uint32(QC)+uint32(_consts[16]))))
	if aka < 0 {
		at = n0
		au = sA
		goto h
	}
	if QC != 92 {
		YS = g
		YT = n0
		YU = d
		YV = f
		goto da
	}
	aw = n0
	av = sA
	ax = 37
	goto i
gC:
	Qu = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Qu
	*(*int32)(unsafe.Add(a, _consts[1])) = Qu
	Qv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Qv&223 != 67 {
		e = Qv
		goto a
	}
	Qw = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Qw
	*(*int32)(unsafe.Add(a, _consts[1])) = Qw
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sz&223 != 72 {
		e = sz
		goto a
	}
	nZ = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = nZ
	*(*int32)(unsafe.Add(a, _consts[1])) = nZ
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aj9 = int32(*(*int8)(unsafe.Add(a, uint32(Qx)+uint32(_consts[16]))))
	if aj9 < 0 {
		at = nZ
		au = sz
		goto h
	}
	if Qx != 92 {
		YN = g
		YO = nZ
		YP = d
		YQ = f
		goto db
	}
	aw = nZ
	av = sz
	ax = 36
	goto i
w5:
	if eD == 115 {
		goto gy
	}
	if 117 <= uint32(eD) {
		e = eD
		goto a
	}
	goto gC
kq:
	if 114 < uint32(eD) {
		goto w5
	}
	if eD != 108 {
		e = eD
		goto a
	}
	goto ks
kr:
	if uint32(eD) < 83 {
		e = eD
		goto a
	}
	if eD == 84 {
		goto gC
	}
	goto gy
ko:
	switch fF - 108 {
	case 0:
		goto gB
	default:
		e = fF
		goto a
	case 3:
		goto gz
	}
kn:
	if uint32(fF) <= 75 {
		goto w6
	}
	switch fF - 76 {
	case 0:
		goto gB
	default:
		e = fF
		goto a
	case 3:
		goto gz
	}
w6:
	if fF == 65 {
		goto kp
	}
	e = fF
	goto a
gD:
	QD = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = QD
	*(*int32)(unsafe.Add(a, _consts[1])) = QD
	QE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QE&223 != 78 {
		e = QE
		goto a
	}
	QF = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = QF
	*(*int32)(unsafe.Add(a, _consts[1])) = QF
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sB&223 != 69 {
		e = sB
		goto a
	}
	n1 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n1
	*(*int32)(unsafe.Add(a, _consts[1])) = n1
	QG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akb = int32(*(*int8)(unsafe.Add(a, uint32(QG)+uint32(_consts[16]))))
	if akb < 0 {
		at = n1
		au = sB
		goto h
	}
	if QG != 92 {
		YX = g
		YY = n1
		YZ = d
		Y0 = f
		goto c9
	}
	aw = n1
	av = sB
	ax = 38
	goto i
w3:
	if hn != 111 {
		e = hn
		goto a
	}
	goto gD
w2:
	if hn == 65 {
		goto w4
	}
	if hn != 79 {
		e = hn
		goto a
	}
	goto gD
gA:
	QS = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = QS
	*(*int32)(unsafe.Add(a, _consts[1])) = QS
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sD&223 != 84 {
		e = sD
		goto a
	}
	n3 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n3
	*(*int32)(unsafe.Add(a, _consts[1])) = n3
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akd = int32(*(*int8)(unsafe.Add(a, uint32(QT)+uint32(_consts[16]))))
	if akd < 0 {
		at = n3
		au = sD
		goto h
	}
	if QT != 92 {
		Y2 = g
		Y3 = n3
		Y4 = d
		Y5 = f
		goto c8
	}
	aw = n3
	av = sD
	ax = 39
	goto i
w0:
	if uint32(ho) < 83 {
		e = ho
		goto a
	}
	if ho == 84 {
		goto w1
	}
	goto gA
kj:
	if uint32(ed) <= 34 {
		goto w7
	}
	if ed != 39 {
		e = ed
		goto a
	}
	UK = b + 1
	goto dP
w7:
	if ed != 34 {
		e = ed
		goto a
	}
	adZ = xJ
	goto cf
w8:
	Q2 = b + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Q2
	Q3 = 4
	akh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if akh != 60 {
		y = ed
		z = Q3
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	sQ = Q2
	c6 = ed
	c7 = Q3
	c8 = T
	goto eb
kk:
	if ed != 60 {
		goto w9
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	akf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akf == 60 {
		goto w8
	}
	y = ed
	z = 4
	A = p
	B = T
	C = s
	D = q
	goto d
w9:
	if ed != 82 {
		e = ed
		goto a
	}
	goto kl
ei:
	Re = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Re
	*(*int32)(unsafe.Add(a, _consts[1])) = Re
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Rf&223 != 83 {
		e = Rf
		goto a
	}
	Rg = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Rg
	*(*int32)(unsafe.Add(a, _consts[1])) = Rg
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Rh&223 != 84 {
		e = Rh
		goto a
	}
	Ri = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ri
	*(*int32)(unsafe.Add(a, _consts[1])) = Ri
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Rj&223 != 82 {
		e = Rj
		goto a
	}
	Rk = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Rk
	*(*int32)(unsafe.Add(a, _consts[1])) = Rk
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Rl&223 != 65 {
		e = Rl
		goto a
	}
	Rm = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Rm
	*(*int32)(unsafe.Add(a, _consts[1])) = Rm
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Rn&223 != 67 {
		e = Rn
		goto a
	}
	Ro = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Ro
	*(*int32)(unsafe.Add(a, _consts[1])) = Ro
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if sI&223 != 84 {
		e = sI
		goto a
	}
	n9 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = n9
	*(*int32)(unsafe.Add(a, _consts[1])) = n9
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	akl = int32(*(*int8)(unsafe.Add(a, uint32(Rp)+uint32(_consts[16]))))
	if akl < 0 {
		at = n9
		au = sI
		goto h
	}
	if Rp != 92 {
		abm = g
		abn = n9
		abo = d
		abp = f
		goto cG
	}
	aw = n9
	av = sI
	ax = 68
	goto i
gE:
	Q8 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Q8
	*(*int32)(unsafe.Add(a, _consts[1])) = Q8
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Q9&223 != 82 {
		e = Q9
		goto a
	}
	Ra = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Ra
	*(*int32)(unsafe.Add(a, _consts[1])) = Ra
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Rb&223 != 65 {
		e = Rb
		goto a
	}
	Rc = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Rc
	*(*int32)(unsafe.Add(a, _consts[1])) = Rc
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sH&223 != 89 {
		e = sH
		goto a
	}
	n8 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n8
	*(*int32)(unsafe.Add(a, _consts[1])) = n8
	Rd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akk = int32(*(*int8)(unsafe.Add(a, uint32(Rd)+uint32(_consts[16]))))
	if akk < 0 {
		at = n8
		au = sH
		goto h
	}
	if Rd != 92 {
		YD = g
		YE = n8
		YF = d
		YG = f
		goto dd
	}
	aw = n8
	av = sH
	ax = 34
	goto i
gF:
	n7 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = n7
	*(*int32)(unsafe.Add(a, _consts[1])) = n7
	Q7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	akj = int32(*(*int8)(unsafe.Add(a, uint32(Q7)+uint32(_consts[16]))))
	if akj < 0 {
		at = n7
		au = dl
		goto h
	}
	if Q7 != 92 {
		aca = g
		acb = n7
		acc = d
		acd = f
		goto cw
	}
	aw = n7
	av = dl
	ax = 8
	goto i
kg:
	if uint32(dl) < 114 {
		e = dl
		goto a
	}
	if dl == 114 {
		goto gE
	}
	if 116 <= uint32(dl) {
		e = dl
		goto a
	}
	goto gF
kf:
	if uint32(dl) <= 77 {
		goto xa
	}
	if dl == 78 {
		goto kh
	}
	if uint32(dl) < 82 {
		e = dl
		goto a
	}
	if dl == 83 {
		goto gF
	}
	goto gE
xa:
	if dl != 66 {
		e = dl
		goto a
	}
	goto ei
xb:
	xL = 1
	sJ = akn
	goto eh
kc:
	xM = xK + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = xM
	*(*int32)(unsafe.Add(a, _consts[1])) = xM
	akm = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(akm+32) <= uint32(xK+2) {
		h = bz
		i = d
		goto b
	}
	akn = int32(*(*uint8)(unsafe.Add(a, uint32(xM))))
	goto xb
xc:
	xK = akp
	xL = 0
	goto eh
kd:
	akp = *(*int32)(unsafe.Add(a, _consts[1]))
	goto xc
xd:
	oZ = F
	o0 = g
	o1 = fG
	o2 = d
	o3 = f
	goto aB
j8:
	if uint32(oa) < 65 {
		V = F
		r = g
		W = av
		v = sL
		X = dy
		n = d
		Y = p
		Z = cT
		aa = T
		ab = s
		ac = q
		o = f
		ad = c1
		ae = dp
		af = dg
		ag = do
		goto e
	}
	if uint32(oa) < 91 {
		goto bt
	}
	if oa != 95 {
		V = F
		r = g
		W = av
		v = sL
		X = dy
		n = d
		Y = p
		Z = cT
		aa = T
		ab = s
		ac = q
		o = f
		ad = c1
		ae = dp
		af = dg
		ag = do
		goto e
	}
	goto bt
xe:
	if ix == 92 {
		sK = fG
		sL = 18
		goto j7
	}
	goto xd
ka:
	if uint32(ix) <= 64 {
		goto xf
	}
	if 90 < uint32(ix) {
		goto xe
	}
	goto bu
xf:
	if uint32((ix-48)&255) < 10 {
		goto bu
	}
	oZ = F
	o0 = g
	o1 = fG
	o2 = d
	o3 = f
	goto aB
kb:
	if ix == 95 {
		goto bu
	}
	oZ = F
	o0 = g
	o1 = fG
	o2 = d
	o3 = f
	goto aB
j0:
	if sM != 45 {
		goto hG
	}
	Ry = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ry
	akr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akr != 62 {
		y = U
		z = Ry
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Rz = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Rz
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Rz
	m.StepsLeft = c - 1
	Fn374(m, 1)
	a = m.M
	c = m.StepsLeft
	aks = m.ExcPending
	if aks != 0 {
		goto c
	}
	ai = 390
	ak = d
	am = f
	goto f
xg:
	RG = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RG
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RG
	ai = 367
	ak = d
	am = f
	goto f
ee:
	RF = b + RE + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RF
	sN = RF
	goto ef
j2:
	RC = 3
	RD = b + RC
	*(*int32)(unsafe.Add(a, _consts[1])) = RD
	akv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if akv != 10 {
		sN = RD
		goto ef
	}
	RE = RC
	goto ee
xh:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	aku = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aku == 61 {
		goto xg
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 405
	ak = d
	am = f
	goto f
j1:
	if uint32(sM) < 64 {
		goto xh
	}
	b0 = b
	ci = d
	cj = b + 1
	ck = f
	goto r
j3:
	akx = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(akx)
	goto j4
j5:
	RH = 59
	goto j6
xi:
	RJ = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RJ
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RJ
	ai = 366
	ak = d
	am = f
	goto f
jY:
	if 63 <= uint32(xO) {
		b0 = b
		ci = d
		cj = xN
		ck = f
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	aky = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aky == 61 {
		goto xi
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 378
	ak = d
	am = f
	goto f
jV:
	if 63 <= uint32(xQ) {
		b0 = b
		ci = d
		cj = xP
		ck = f
		goto r
	}
	RK = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = RK
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RK
	ai = 391
	ak = d
	am = f
	goto f
jW:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 370
	ak = d
	am = f
	goto f
xj:
	RM = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = RM
	RN = RM
	goto ed
xk:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	akA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akA == 62 {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 374
	ak = d
	am = f
	goto f
jT:
	if uint32(sP) < 62 {
		goto xk
	}
	if sP == 62 {
		goto xj
	}
	b0 = b
	ci = d
	cj = sO
	ck = f
	goto r
gG:
	*(*int32)(unsafe.Add(a, _consts[5])) = R0 - b
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c - 1
	fI = Fn4586(m)
	a = m.M
	c = m.StepsLeft
	akF = m.ExcPending
	if akF != 0 {
		goto c
	}
	akG = 11252084
	akH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = akH + 1
	R2 = *(*int32)(unsafe.Add(a, _consts[5]))
	akI = base.B2i32(R1 != 60)
	if R1 != 60 {
		goto xl
	}
	R3 = -4
xm:
	R4 = *(*int32)(unsafe.Add(a, _consts[2]))
	akJ = int32(*(*uint8)(unsafe.Add(a, uint32(R2+R4-2))))
	sS = R2 + R3 - base.B2i32(akJ == 13)
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = sS
	R5 = akI + R4
	x2 = 3
	oe = 0
xn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(x2+R5))))
	if base.B2i32(of != 32)&base.B2i32(of != 9) == 0 {
		goto xo
	}
	R8 = R5 - oe
	if of == 39 {
		Sa = 10
		goto gH
	}
	R9 = 4
	if of == 34 {
		Sa = R9
		goto gH
	}
	Sc = R9
	Sd = sS + oe
	x3 = R8 + 3
xp:
	*(*int32)(unsafe.Add(a, _consts[3])) = Sc
	m.StepsLeft = c - 1
	akK = Fn4620(m, x3, Sd)
	a = m.M
	c = m.StepsLeft
	akL = m.ExcPending
	if akL != 0 {
		goto c
	}
	Se = 0
	*(*uint8)(unsafe.Add(a, uint32(fI)+12)) = uint8(Se)
	*(*int32)(unsafe.Add(a, uint32(fI))) = akK
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = Se
	x4 = *(*int32)(unsafe.Add(a, _consts[1]))
	x5 = *(*int32)(unsafe.Add(a, _consts[6]))
	x6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if x5 < x6 {
		goto xq
	}
	x7 = x6 - -64
	Sf = x5 + 1
	if Sf < x7 {
		goto xr
	}
	Sg = Sf
xs:
	x8 = x7 + (x6^-1+Sg)&-64
	*(*int32)(unsafe.Add(a, _consts[30])) = x8
	akN = 11164604
	Sh = *(*int32)(unsafe.Add(a, _consts[21]))
	akO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if akO == 1 {
		goto xt
	}
	m.StepsLeft = c - 1
	akR = Fn4615(m, Sh, 4, x8, 0)
	a = m.M
	c = m.StepsLeft
	akS = m.ExcPending
	if akS != 0 {
		goto c
	}
	x9 = akR
xu:
	*(*int32)(unsafe.Add(a, _consts[21])) = x9
	Si = *(*int32)(unsafe.Add(a, _consts[6]))
	Sj = Si
	ya = x9 + Si<<2
xv:
	*(*int32)(unsafe.Add(a, _consts[7])) = ya + 4
	*(*int32)(unsafe.Add(a, _consts[6])) = Sj + 1
	*(*int32)(unsafe.Add(a, uint32(ya))) = fI
	Sk = 0
	yb = *(*int32)(unsafe.Add(a, _consts[4]))
	yc = *(*int32)(unsafe.Add(a, _consts[1]))
	yd = yb - yc
	if uint32(yd) <= uint32(yb) {
		goto xw
	}
	ye = Sk
xx:
	jF = Sk
	yf = bz
xy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sT = jF + yc
	if jF == ye {
		Sm = ye
		goto xz
	}
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(sT))))
	if base.B2i32(yg != 32)&base.B2i32(yg != 9) == 0 {
		goto xA
	}
	Sm = jF
xz:
	if sT == yb {
		goto xB
	}
	sU = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if yd-jF <= sU {
		goto b3
	}
	yi = 0
	if sU == yi {
		ym = yi
		goto gI
	}
	yj = sT
	yk = x3
	Sn = sU
xC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	So = int32(*(*uint8)(unsafe.Add(a, uint32(yj))))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(yk))))
	if So == Sp {
		goto xD
	}
	ym = So - Sp
gI:
	if ym != 0 {
		goto b3
	}
	sV = int32(*(*int8)(unsafe.Add(a, uint32(yc+sU+jF))))
	Sr = 255
	if base.B2i32(uint32((sV-48)&Sr) < 10)|base.B2i32(uint32((sV&-33-65)&Sr) < 26)|(base.B2i32(sV == 95)|base.B2i32(sV < 0)) != 0 {
		goto b3
	}
	if yf == 3 {
		goto xE
	}
xF:
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = Sm
	*(*int32)(unsafe.Add(a, _consts[1])) = x4
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	ai = 398
	ak = d
	am = f
	goto f
b4:
	RZ = x1 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RZ
	R0 = RZ
	goto gG
gJ:
	x0 = xZ + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = x0
	akE = int32(*(*uint8)(unsafe.Add(a, uint32(xZ)+2)))
	if akE != 10 {
		R0 = x0
		goto gG
	}
	x1 = x0
	goto b4
gK:
	RX = 1
	xY = RW - RX
	RY = xY + RX
	*(*int32)(unsafe.Add(a, _consts[1])) = RY
	akD = int32(*(*uint8)(unsafe.Add(a, uint32(xY)+1)))
	switch akD - 10 {
	case 0:
		x1 = RY
		goto b4
	default:
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	case 3:
		xZ = xY
		goto gJ
	}
jM:
	RU = jD + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RU
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(RU))))
	if base.B2i32(xW == 34)|base.B2i32(uint32((xW-48)&255) < 10) != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	kL = sR
	od = xW
xG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xX = od & 255
	if uint32(xX) <= 90 {
		goto xH
	}
	RV = od & 255
	if uint32(RV) <= 96 {
		goto xI
	}
	if 122 < base.I32_extend8_s(od) {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
gL:
	*(*int32)(unsafe.Add(a, _consts[1])) = kL
	if uint32(a3) <= uint32(kL+3) {
		h = bz
		i = d
		goto b
	}
	akC = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	kL = kL + 1
	od = akC
	goto xG
jK:
	if uint32(fH) <= 95 {
		goto xJ
	}
	RR = fH - 96
	if 31 < uint32(RR) {
		goto gM
	}
	if int32(1)<<(uint(RR)%32)&-134217727 != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
gM:
	jE = xS
xK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jE
	if uint32(a3) <= uint32(jE+2) {
		h = bz
		i = d
		goto b
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	if uint32(hp) <= 64 {
		goto xL
	}
	if uint32(hp) <= 95 {
		goto xM
	}
	RS = hp - 96
	if 31 < uint32(RS) {
		goto bg
	}
	if int32(1)<<(uint(RS)%32)&-134217727 != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
bg:
	jE = jE + 1
	goto xK
jL:
	if base.B2i32(fH != 32)&base.B2i32(fH != 9) != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	xT = 1
	sR = sR + xT
	jD = jD + xT
	xS = xS + xT
	goto jJ
xJ:
	if uint32(fH) < 65 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	if base.B2i32(fH == 95)|base.B2i32(uint32(fH) < 91) != 0 {
		goto gM
	}
	y = c6
	z = c7
	A = p
	B = c8
	C = s
	D = q
	goto d
xN:
	xZ = jE - 1
	goto gJ
xL:
	if uint32(hp) <= 12 {
		goto xO
	}
	if hp == 13 {
		goto xN
	}
	if 10 <= uint32((hp-48)&255) {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	goto bg
xO:
	if hp != 10 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	x1 = jE
	goto b4
xM:
	if uint32(hp) < 91 {
		goto bg
	}
	if hp != 95 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	goto bg
jO:
	if 47 < uint32(xV) {
		goto xP
	}
	if xV != 39 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	RW = kK
	goto gK
xP:
	if uint32((oc-58)&255) < 7 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	goto ec
jP:
	if RT != 95 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	goto ec
xH:
	if 47 < uint32(xX) {
		goto xQ
	}
	if xX != 34 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	RW = kL
	goto gK
xQ:
	if uint32((od-58)&255) < 7 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	goto gL
xI:
	if RV != 95 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto d
	}
	goto gL
xl:
	R3 = -5
	goto xm
xo:
	R6 = 1
	R7 = oe - R6
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = R7 + sS
	x2 = x2 + R6
	oe = R7
	goto xn
gH:
	Sb = sS + oe - 2
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = Sb
	Sc = Sa
	Sd = Sb
	x3 = R8 + 4
	goto xp
xq:
	akM = *(*int32)(unsafe.Add(a, _consts[7]))
	Sj = x5
	ya = akM
	goto xv
xr:
	Sg = x7
	goto xs
xt:
	m.StepsLeft = c - 1
	akP = Fn4616(m, Sh, 4, x8)
	a = m.M
	c = m.StepsLeft
	akQ = m.ExcPending
	if akQ != 0 {
		goto c
	}
	x9 = akP
	goto xu
xw:
	ye = yd
	goto xx
xA:
	yh = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = sT + yh
	if yg == 9 {
		goto xR
	}
	Sl = yh
xS:
	jF = jF + yh
	yf = Sl | yf
	goto xy
xR:
	Sl = 2
	goto xS
xB:
	*(*int32)(unsafe.Add(a, _consts[1])) = x4
	ai = 398
	ak = d
	am = f
	goto f
b3:
	*(*int32)(unsafe.Add(a, _consts[1])) = x4
	Ss = 398
	if of == 39 {
		ai = Ss
		ak = d
		am = f
		goto f
	}
	akV = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if akV&1 != 0 {
		ai = Ss
		ak = d
		am = f
		goto f
	}
	akW = *(*int32)(unsafe.Add(a, _consts[12]))
	cg = d + 56
	akX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cg))) = akX
	akY = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = akY
	akZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = akZ
	ak0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ak0
	ak1 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = ak1
	ak2 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cg)+20)) = ak2
	ak3 = 11164580
	aqr = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(cg)+28)) = aqr
	aqs = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(cg)+36)) = aqs
	m.StepsLeft = c - 1
	Fn59(m, ak3, 4)
	a = m.M
	c = m.StepsLeft
	aqt = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(cg)+72)) = aqt
	ak4 = 11164616
	aqu = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(cg)+64)) = aqu
	m.StepsLeft = c - 1
	Fn59(m, ak4, 8)
	a = m.M
	c = m.StepsLeft
	ak5 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(cg)+60)) = ak5
	aqv = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(cg)+52)) = aqv
	aqw = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(cg)+44)) = aqw
	m.StepsLeft = c - 1
	Fn225(m)
	a = m.M
	c = m.StepsLeft
	ak6 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cg)+24)) = ak6
	ak7 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(cg)+80)) = ak7
	ak8 = 11252080
	aqx = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(cg)+84)) = base.I64_rotl(aqx, int64(32))
	ak9 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(cg)+92)) = ak9
	ala = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(cg)+96)) = ala
	alb = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(cg)+100)) = alb
	alc = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(cg)+104)) = alc
	ald = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(cg)+108)) = ald
	ale = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(cg)+112)) = ale
	alf = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(cg)+116)) = alf
	alg = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(cg)+120)) = alg
	alh = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(cg)+124)) = alh
	ali = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(cg)+128)) = ali
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	alj = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(cg)+132)) = alj
	og = 0
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(og)
	*(*int32)(unsafe.Add(a, _consts[28])) = og
	alk = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(alk)
	*(*int64)(unsafe.Add(a, _consts[8])) = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = og
	yn = og
	yo = og
xT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	all = *(*int32)(unsafe.Add(a, uint32(dg)))
	if yn < all {
		goto xU
	}
	m.StepsLeft = c - 1
	Fn2768(m)
	a = m.M
	c = m.StepsLeft
	alp = m.ExcPending
	if alp != 0 {
		goto c
	}
	oh = 0
	oi = 1
xV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if oi != 0 {
		goto xW
	}
xX:
	m.StepsLeft = c - 1
	Fn2769(m)
	a = m.M
	c = m.StepsLeft
	alx = m.ExcPending
	if alx != 0 {
		goto c
	}
	yq = *(*int32)(unsafe.Add(a, _consts[28]))
	Sw = base.B2i32(yq == 0) | base.B2i32(oh != 266)&base.B2i32(oh&-2 != 400)
	if Sw != 0 {
		goto xY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = yq
	aly = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	alz = Fn2795(m, aly, 0, 8561721, d+32)
	a = m.M
	c = m.StepsLeft
	alA = m.ExcPending
	if alA != 0 {
		goto c
	}
	alB = *(*int32)(unsafe.Add(a, _consts[28]))
	Sx = alB
xZ:
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = Sx
	alC = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(fI)+12)) = uint8(alC)
	m.StepsLeft = c - 1
	Fn358(m, d+56)
	a = m.M
	c = m.StepsLeft
	alD = m.ExcPending
	if alD != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = akW
	Sy = 0
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(Sy)
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(Sy)
	if Sw != 0 {
		goto x0
	}
	Sz = 412
x1:
	if g != 0 {
		goto x2
	}
	SA = 398
x3:
	ai = SA
	ak = d
	am = f
	goto f
xD:
	yl = 1
	Sq = Sn - yl
	if Sq != 0 {
		yj = yj + yl
		yk = yk + yl
		Sn = Sq
		goto xC
	}
	ym = yi
	goto gI
xE:
	akT = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	Fn2776(m, akT, 8499854, 0)
	a = m.M
	c = m.StepsLeft
	akU = m.ExcPending
	if akU != 0 {
		goto c
	}
	if g != 0 {
		eL = d
		eM = f
		goto E
	}
	goto xF
xU:
	alm = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	aln = *(*int32)(unsafe.Add(a, uint32(alm+yo)))
	m.StepsLeft = c - 1
	Fn378(m, aln)
	a = m.M
	c = m.StepsLeft
	alo = m.ExcPending
	if alo != 0 {
		goto c
	}
	yn = yn + 1
	yo = yo + 4
	goto xT
x4:
	switch yp - 398 {
	case 0:
		goto x5
	case 1:
		goto x6
	default:
	}
	if yp != 0 {
		sW = oi
		goto b5
	}
	sW = 0
b5:
	if oh != 0 {
		goto x7
	}
	SB = yp
x8:
	oh = SB
	oi = sW
	goto xV
xW:
	St = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = St
	m.StepsLeft = c - 1
	yp = Fn370(m, d+40, St)
	a = m.M
	c = m.StepsLeft
	alq = m.ExcPending
	if alq != 0 {
		goto c
	}
	alr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	if alr == 0 {
		goto gN
	}
	Su = *(*int32)(unsafe.Add(a, uint32(d)+40))
	als = *(*int32)(unsafe.Add(a, uint32(Su)))
	Sv = als - 1
	*(*int32)(unsafe.Add(a, uint32(Su))) = Sv
	if Sv != 0 {
		goto gN
	}
	alt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = c - 1
	Fn4336(m, alt)
	a = m.M
	c = m.StepsLeft
	alu = m.ExcPending
	if alu != 0 {
		goto c
	}
gN:
	alv = *(*int32)(unsafe.Add(a, _consts[22]))
	if alv == 0 {
		goto x4
	}
	m.StepsLeft = c - 1
	Fn2774(m)
	a = m.M
	c = m.StepsLeft
	alw = m.ExcPending
	if alw != 0 {
		goto c
	}
	goto xX
xY:
	Sx = yq
	goto xZ
x0:
	Sz = 398
	goto x1
x2:
	SA = Sz
	goto x3
x6:
	sW = oi - 1
	goto b5
x5:
	sW = oi + 1
	goto b5
x7:
	SB = oh
	goto x8
a2:
	SK = kM
	SL = eE
	SM = 1
	goto d7
gO:
	yx = kM
	SI = 3
x9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yy = yx + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yy
	if uint32(a3) <= uint32(yx+2) {
		h = bz
		i = d
		goto b
	}
	alJ = int32(*(*uint8)(unsafe.Add(a, uint32(yy))))
	if alJ&248 != 48 {
		y = U
		z = SI
		A = p
		B = T
		C = eE
		D = q
		goto d
	}
	yz = yy
ya:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kP = yz + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kP
	*(*int32)(unsafe.Add(a, _consts[1])) = kP
	if uint32(a3) <= uint32(yz+2) {
		h = bz
		i = d
		goto b
	}
	SJ = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	if SJ&248 == 48 {
		yz = kP
		goto ya
	}
	if SJ == 95 {
		yx = kP
		SI = 15
		goto x9
	}
	f6 = F
	oN = g
	V0 = kP
	hr = d
	oO = f
	goto dG
gP:
	yu = kM
	SG = 3
yb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yv = yu + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yv
	if uint32(a3) <= uint32(yu+2) {
		h = bz
		i = d
		goto b
	}
	alG = int32(*(*uint8)(unsafe.Add(a, uint32(yv))))
	alH = int32(*(*uint8)(unsafe.Add(a, uint32(alG)+uint32(_consts[47]))))
	if alH&32 == 0 {
		y = U
		z = SG
		A = p
		B = T
		C = eE
		D = q
		goto d
	}
	yw = yv
yc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kO = yw + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kO
	*(*int32)(unsafe.Add(a, _consts[1])) = kO
	if uint32(a3) <= uint32(yw+2) {
		h = bz
		i = d
		goto b
	}
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	alI = int32(*(*uint8)(unsafe.Add(a, uint32(SH)+uint32(_consts[47]))))
	if alI&32 != 0 {
		yw = kO
		goto yc
	}
	if SH == 95 {
		yu = kO
		SG = 16
		goto yb
	}
	j3 = F
	Ay = g
	Az = kO
	iH = d
	AA = f
	aep = do
	goto cl
jE:
	if eE == 111 {
		goto gO
	}
	if eE != 120 {
		goto a2
	}
	goto gP
jD:
	if uint32(eE) <= 78 {
		goto yd
	}
	if eE == 79 {
		goto gO
	}
	if eE == 88 {
		goto gP
	}
	goto a2
yd:
	if eE == 66 {
		goto jF
	}
	goto a2
d9:
	yG = iy
	s6 = p
	s7 = T
	s8 = fJ
	s9 = q
	ta = 3
	goto d1
ye:
	SV = sY
	SW = T
	yE = fJ
	SX = SN
	SY = 1
	goto d4
jy:
	sX = yB + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = sX
	*(*int32)(unsafe.Add(a, _consts[1])) = sX
	if uint32(a3) <= uint32(yB+4) {
		h = bz
		i = d
		goto b
	}
	alK = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	iy = sX
	yA = 1
	fJ = alK
	goto d8
gQ:
	yA = 0
	yB = SO
	goto d8
jz:
	SO = iy
	goto gQ
yf:
	sY = iy + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = sY
	*(*int32)(unsafe.Add(a, _consts[1])) = sY
	SN = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+1)))
	if SN != 95 {
		goto ye
	}
	fp = F
	iA = g
	dx = b
	fq = d
	iB = sY
	iC = f
	goto S
jA:
	if fJ == 46 {
		goto yf
	}
	if fJ != 69 {
		goto ea
	}
	goto d9
jB:
	if fJ != 95 {
		goto ea
	}
	yC = iy + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yC
	if uint32(a3) <= uint32(iy+2) {
		h = bz
		i = d
		goto b
	}
	alM = int32(*(*uint8)(unsafe.Add(a, uint32(yC))))
	alN = int32(*(*uint8)(unsafe.Add(a, uint32(alM)+uint32(_consts[16]))))
	if alN&64 != 0 {
		SO = yC
		goto gQ
	}
	y = U
	z = 3
	A = p
	B = T
	C = fJ
	D = q
	goto d
yg:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(s0) <= 12 {
		goto yh
	}
	if s0 == 32 {
		goto gR
	}
	if s0 != 13 {
		goto gS
	}
gR:
	jG = b + 4
yi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jG
	if uint32(a3) <= uint32(jG+1) {
		h = bz
		i = d
		goto b
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	if uint32(s1) <= 12 {
		goto yj
	}
	if s1 == 13 {
		goto gT
	}
	if s1 != 32 {
		oA = F
		k8 = g
		k9 = jG
		oB = U
		oC = dy
		iD = d
		oD = p
		oE = cT
		oF = T
		oG = s
		oH = q
		la = f
		oI = c1
		oJ = dp
		oK = dg
		pL = do
		goto aZ
	}
gT:
	jG = jG + 1
	goto yi
jx:
	SR = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = SR
	*(*int32)(unsafe.Add(a, _consts[1])) = b + SR
	ai = 359
	ak = d
	am = f
	goto f
jw:
	SQ = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = SQ
	A4 = SQ
	goto cg
yk:
	yD = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = yD
	*(*int32)(unsafe.Add(a, _consts[1])) = yD
	alO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if alO == 42 {
		goto yg
	}
	oA = F
	k8 = g
	k9 = yD
	oB = U
	oC = dy
	iD = d
	oD = p
	oE = cT
	oF = T
	oG = s
	oH = q
	la = f
	oI = c1
	oJ = dp
	oK = dg
	pL = do
	goto aZ
jv:
	if sZ == 42 {
		goto yk
	}
	b0 = b
	ci = d
	cj = SP
	ck = f
	goto r
gS:
	y = U
	z = 6
	A = p
	B = T
	C = s
	D = q
	goto d
yh:
	if uint32((s0-9)&255) < 2 {
		goto gR
	}
	goto gS
yj:
	if 1 < uint32((s1-9)&255) {
		oA = F
		k8 = g
		k9 = jG
		oB = U
		oC = dy
		iD = d
		oD = p
		oE = cT
		oF = T
		oG = s
		oH = q
		la = f
		oI = c1
		oJ = dp
		oK = dg
		pL = do
		goto aZ
	}
	goto gT
js:
	if s2 != 46 {
		b0 = b
		ci = d
		cj = kQ
		ck = f
		goto r
	}
	SS = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b + SS
	alP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if alP != 46 {
		y = U
		z = SS
		A = p
		B = kQ
		C = s
		D = q
		goto d
	}
	ST = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = ST
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ST
	ai = 404
	ak = d
	am = f
	goto f
jt:
	if s2 != 61 {
		b0 = b
		ci = d
		cj = kQ
		ck = f
		goto r
	}
	SU = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = SU
	*(*int32)(unsafe.Add(a, _consts[1])) = b + SU
	ai = 360
	ak = d
	am = f
	goto f
yl:
	yG = fK
	s6 = fK
	s7 = s3
	s8 = yE
	s9 = gs
	ta = 5
	goto d1
jo:
	s4 = s3 + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = s4
	*(*int32)(unsafe.Add(a, _consts[1])) = s4
	if uint32(a3) <= uint32(s3+3) {
		h = bz
		i = d
		goto b
	}
	alQ = int32(*(*uint8)(unsafe.Add(a, uint32(s4))))
	yF = 1
	fK = s4
	gs = alQ
	goto d5
d6:
	goto yl
gU:
	yF = 0
	s3 = SZ
	goto d5
jp:
	if uint32(gs) < 48 {
		fp = F
		iA = g
		dx = b
		fq = d
		iB = fK
		iC = f
		goto S
	}
	if uint32(gs) < 58 {
		goto ym
	}
	if gs != 69 {
		fp = F
		iA = g
		dx = b
		fq = d
		iB = fK
		iC = f
		goto S
	}
	goto d6
ym:
	SZ = fK
	goto gU
jq:
	if gs != 95 {
		fp = F
		iA = g
		dx = b
		fq = d
		iB = fK
		iC = f
		goto S
	}
	s5 = fK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = s5
	if uint32(a3) <= uint32(fK+2) {
		h = bz
		i = d
		goto b
	}
	alR = int32(*(*uint8)(unsafe.Add(a, uint32(s5))))
	if uint32((alR-48)&255) < 10 {
		SZ = s5
		goto gU
	}
	y = U
	z = 5
	A = fK
	B = s5
	C = yE
	D = gs
	goto d
d2:
	S1 = 0
	goto jk
jj:
	if tb != 43 {
		y = U
		z = ta
		A = s6
		B = s7
		C = s8
		D = s9
		goto d
	}
	goto d2
yn:
	yH = 1
	oj = yI
	goto d3
jl:
	yI = oj + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yI
	if uint32(a3) <= uint32(oj+2) {
		h = bz
		i = d
		goto b
	}
	alS = int32(*(*uint8)(unsafe.Add(a, uint32(yI))))
	if 246 <= uint32((alS-58)&255) {
		goto yn
	}
	y = U
	z = S2
	A = S3
	B = s7
	C = s8
	D = s9
	goto d
jn:
	fp = F
	iA = g
	dx = b
	fq = d
	iB = S4
	iC = f
	goto S
jh:
	if td != 45 {
		b0 = b
		ci = d
		cj = yK
		ck = f
		goto r
	}
	S5 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = S5
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S5
	ai = 380
	ak = d
	am = f
	goto f
ji:
	if 63 <= uint32(td) {
		b0 = b
		ci = d
		cj = yK
		ck = f
		goto r
	}
	S6 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = S6
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S6
	m.StepsLeft = c - 1
	Fn374(m, 1)
	a = m.M
	c = m.StepsLeft
	alT = m.ExcPending
	if alT != 0 {
		goto c
	}
	ai = 389
	ak = d
	am = f
	goto f
je:
	if Ta != 61 {
		b0 = b
		ci = d
		cj = S9
		ck = f
		goto r
	}
	Tb = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Tb
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tb
	ai = 356
	ak = d
	am = f
	goto f
jb:
	if Te != 61 {
		b0 = b
		ci = d
		cj = Td
		ck = f
		goto r
	}
	Tf = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Tf
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tf
	ai = 358
	ak = d
	am = f
	goto f
jc:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 406
	ak = d
	am = f
	goto f
i8:
	Ti = g
	goto i9
i1:
	if uint32(cP) <= 68 {
		goto yo
	}
	if uint32(cP) <= 73 {
		goto yp
	}
	if base.B2i32(cP == 79)|base.B2i32(81 < uint32(cP)) != 0 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
yo:
	if uint32(cP) <= 32 {
		goto yq
	}
	if uint32(cP) < 65 {
		eN = eF
		eO = d
		eP = f
		goto D
	}
	if cP != 67 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
yq:
	if base.B2i32(cP == 9)|base.B2i32(cP == 32) != 0 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
yp:
	switch cP - 70 {
	case 0, 3:
		goto L
	default:
		eN = eF
		eO = d
		eP = f
		goto D
	}
i2:
	if uint32(cP) <= 98 {
		goto yr
	}
	if cP&125 == 100 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
yr:
	if cP == 84 {
		eN = eF
		eO = d
		eP = f
		goto D
	}
	if uint32((cP-97)&255) < 246 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
i3:
	if cP == 111 {
		goto L
	}
	if cP != 105 {
		eN = eF
		eO = d
		eP = f
		goto D
	}
	goto L
i4:
	if 113 < uint32(cP) {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
i6:
	Tk = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Tk
	if uint32(a3) <= uint32(aK+9) {
		cS = d
		goto u
	}
	tf = 1
	al0 = int32(*(*uint8)(unsafe.Add(a, uint32(Tk))))
	eG = eG + tf
	aK = aK + tf
	yL = yL + tf
	Tj = al0
	yM = yM + tf
	goto i5
gV:
	Uz = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Uz
	iz = 1
	amQ = int32(*(*uint8)(unsafe.Add(a, uint32(Uz))))
	if amQ&223 != 79 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	UA = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = UA
	amR = int32(*(*uint8)(unsafe.Add(a, uint32(UA))))
	if amR&223 != 76 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	UB = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = UB
	UC = int32(*(*uint8)(unsafe.Add(a, uint32(UB))))
	if UC&223 == 69 {
		goto ys
	}
	on = yL
	UI = UC
yt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tD = UI & 255
	if uint32(tD) <= 31 {
		goto yu
	}
	if tD != 32 {
		goto yv
	}
yw:
	yZ = b + on
	*(*int32)(unsafe.Add(a, _consts[1])) = yZ
	if uint32(a3) <= uint32(yZ+1) {
		cS = d
		goto u
	}
	amW = int32(*(*uint8)(unsafe.Add(a, uint32(yZ))))
	on = on + 1
	UI = amW
	goto yt
yx:
	if kV == 111 {
		goto gV
	}
	goto a1
b6:
	ai = 383
	ak = d
	am = f
	goto f
dS:
	Ur = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ur
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(Ur))))
	if uint32(kV) <= 79 {
		goto yy
	}
	if 105 < uint32(kV) {
		goto yx
	}
	if kV != 105 {
		goto a1
	}
yz:
	Us = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Us
	kW = 1
	amK = int32(*(*uint8)(unsafe.Add(a, uint32(Us))))
	if amK&223 != 78 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Ut = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Ut
	amL = int32(*(*uint8)(unsafe.Add(a, uint32(Ut))))
	if amL&223 != 65 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Uu = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Uu
	amM = int32(*(*uint8)(unsafe.Add(a, uint32(Uu))))
	if amM&223 != 82 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Uv = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Uv
	amN = int32(*(*uint8)(unsafe.Add(a, uint32(Uv))))
	if amN&223 != 89 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Uw = 0
	tz = Uw
yA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yX = tz + aK
	Ux = yX + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Ux
	if uint32(a3) <= uint32(yX+8) {
		h = Uw
		i = d
		goto b
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(Ux))))
	if uint32(tA) <= 31 {
		goto yB
	}
	if tA == 32 {
		goto gW
	}
	if tA != 41 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Uy = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = tz + eG + Uy
	*(*int32)(unsafe.Add(a, _consts[1])) = yX + Uy
	if g == 0 {
		goto b6
	}
	m.StepsLeft = c - 1
	Fn4545(m, 8192, 8509793, 0)
	a = m.M
	c = m.StepsLeft
	amO = m.ExcPending
	if amO != 0 {
		goto c
	}
	amP = *(*int32)(unsafe.Add(a, _consts[22]))
	if amP != 0 {
		eL = d
		eM = f
		goto E
	}
	goto b6
bh:
	ai = 382
	ak = d
	am = f
	goto f
dT:
	Uj = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Uj
	jJ = 1
	amD = int32(*(*uint8)(unsafe.Add(a, uint32(Uj))))
	if amD&223 != 79 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Uk = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Uk
	amE = int32(*(*uint8)(unsafe.Add(a, uint32(Uk))))
	if amE&223 != 85 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Ul = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Ul
	amF = int32(*(*uint8)(unsafe.Add(a, uint32(Ul))))
	if amF&223 != 66 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Um = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Um
	amG = int32(*(*uint8)(unsafe.Add(a, uint32(Um))))
	if amG&223 != 76 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Un = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Un
	amH = int32(*(*uint8)(unsafe.Add(a, uint32(Un))))
	if amH&223 != 69 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Uo = 0
	tx = Uo
yC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yW = tx + aK
	Up = yW + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Up
	if uint32(a3) <= uint32(yW+8) {
		h = Uo
		i = d
		goto b
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(Up))))
	if uint32(ty) <= 31 {
		goto yD
	}
	if ty == 32 {
		goto gX
	}
	if ty != 41 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Uq = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = tx + eG + Uq
	*(*int32)(unsafe.Add(a, _consts[1])) = yW + Uq
	if g == 0 {
		goto bh
	}
	m.StepsLeft = c - 1
	Fn4545(m, 8192, 8509649, 0)
	a = m.M
	c = m.StepsLeft
	amI = m.ExcPending
	if amI != 0 {
		goto c
	}
	amJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if amJ != 0 {
		eL = d
		eM = f
		goto E
	}
	goto bh
dU:
	Uc = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Uc
	kU = 1
	amz = int32(*(*uint8)(unsafe.Add(a, uint32(Uc))))
	if amz&223 != 76 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Ud = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ud
	amA = int32(*(*uint8)(unsafe.Add(a, uint32(Ud))))
	if amA&223 != 79 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Ue = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Ue
	amB = int32(*(*uint8)(unsafe.Add(a, uint32(Ue))))
	if amB&223 != 65 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Uf = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Uf
	amC = int32(*(*uint8)(unsafe.Add(a, uint32(Uf))))
	if amC&223 != 84 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Ug = 0
	tv = Ug
yE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yV = tv + aK
	Uh = yV + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Uh
	if uint32(a3) <= uint32(yV+7) {
		h = Ug
		i = d
		goto b
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(Uh))))
	if uint32(tw) <= 31 {
		goto yF
	}
	if tw == 32 {
		goto gY
	}
	if tw != 41 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Ui = 7
	*(*int32)(unsafe.Add(a, _consts[5])) = tv + eG + Ui
	*(*int32)(unsafe.Add(a, _consts[1])) = yV + Ui
	goto bh
dV:
	T1 = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = T1
	hq = 1
	amr = int32(*(*uint8)(unsafe.Add(a, uint32(T1))))
	if amr&223 != 78 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	T2 = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = T2
	ams = int32(*(*uint8)(unsafe.Add(a, uint32(T2))))
	if ams&223 != 84 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	T3 = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = T3
	T4 = int32(*(*uint8)(unsafe.Add(a, uint32(T3))))
	if T4&223 == 69 {
		goto yG
	}
	Ub = T4
	om = yM
yH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tu = Ub & 255
	if uint32(tu) <= 31 {
		goto yI
	}
	if tu != 32 {
		goto yJ
	}
yK:
	yU = b + om
	*(*int32)(unsafe.Add(a, _consts[1])) = yU
	if uint32(a3) <= uint32(yU+1) {
		cS = d
		goto u
	}
	amy = int32(*(*uint8)(unsafe.Add(a, uint32(yU))))
	Ub = amy
	om = om + 1
	goto yH
dW:
	TS = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TS
	jI = 1
	amm = int32(*(*uint8)(unsafe.Add(a, uint32(TS))))
	if amm&223 != 66 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TT = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TT
	amn = int32(*(*uint8)(unsafe.Add(a, uint32(TT))))
	if amn&223 != 74 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TU = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TU
	amo = int32(*(*uint8)(unsafe.Add(a, uint32(TU))))
	if amo&223 != 69 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TV = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TV
	amp = int32(*(*uint8)(unsafe.Add(a, uint32(TV))))
	if amp&223 != 67 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TW = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = TW
	amq = int32(*(*uint8)(unsafe.Add(a, uint32(TW))))
	if amq&223 != 84 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TX = 0
	tq = TX
yL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yS = tq + aK
	TY = yS + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = TY
	if uint32(a3) <= uint32(yS+8) {
		h = TX
		i = d
		goto b
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(TY))))
	if uint32(tr) <= 31 {
		goto yM
	}
	if tr == 32 {
		goto gZ
	}
	if tr != 41 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TZ = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = tq + eG + TZ
	*(*int32)(unsafe.Add(a, _consts[1])) = yS + TZ
	ai = 385
	ak = d
	am = f
	goto f
dX:
	TM = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TM
	ol = 1
	amh = int32(*(*uint8)(unsafe.Add(a, uint32(TM))))
	if amh&223 != 69 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TN = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TN
	ami = int32(*(*uint8)(unsafe.Add(a, uint32(TN))))
	if ami&223 != 65 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TO = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TO
	amj = int32(*(*uint8)(unsafe.Add(a, uint32(TO))))
	if amj&223 != 76 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TP = 0
	to = TP
yN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yR = to + aK
	TQ = yR + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TQ
	if uint32(a3) <= uint32(yR+6) {
		h = TP
		i = d
		goto b
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(TQ))))
	if uint32(tp) <= 31 {
		goto yO
	}
	if tp == 32 {
		goto g0
	}
	if tp != 41 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TR = 6
	*(*int32)(unsafe.Add(a, _consts[5])) = to + eG + TR
	*(*int32)(unsafe.Add(a, _consts[1])) = yR + TR
	if g == 0 {
		goto bh
	}
	amk = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	Fn2776(m, amk, 8510641, 0)
	a = m.M
	c = m.StepsLeft
	aml = m.ExcPending
	if aml != 0 {
		goto c
	}
	eL = d
	eM = f
	goto E
dY:
	TE = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TE
	jH = 1
	amc = int32(*(*uint8)(unsafe.Add(a, uint32(TE))))
	if amc&223 != 84 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TF = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TF
	amd = int32(*(*uint8)(unsafe.Add(a, uint32(TF))))
	if amd&223 != 82 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TG = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TG
	ame = int32(*(*uint8)(unsafe.Add(a, uint32(TG))))
	if ame&223 != 73 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TH = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TH
	amf = int32(*(*uint8)(unsafe.Add(a, uint32(TH))))
	if amf&223 != 78 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TI = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = TI
	amg = int32(*(*uint8)(unsafe.Add(a, uint32(TI))))
	if amg&223 != 71 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TJ = 0
	tm = TJ
yP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yQ = tm + aK
	TK = yQ + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = TK
	if uint32(a3) <= uint32(yQ+8) {
		h = TJ
		i = d
		goto b
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(TK))))
	if uint32(tn) <= 31 {
		goto yQ
	}
	if tn == 32 {
		goto g1
	}
	if tn != 41 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TL = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = tm + eG + TL
	*(*int32)(unsafe.Add(a, _consts[1])) = yQ + TL
	goto b6
dZ:
	Tx = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Tx
	kT = 1
	al8 = int32(*(*uint8)(unsafe.Add(a, uint32(Tx))))
	if al8&223 != 78 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Ty = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ty
	al9 = int32(*(*uint8)(unsafe.Add(a, uint32(Ty))))
	if al9&223 != 83 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Tz = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Tz
	ama = int32(*(*uint8)(unsafe.Add(a, uint32(Tz))))
	if ama&223 != 69 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TA = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TA
	amb = int32(*(*uint8)(unsafe.Add(a, uint32(TA))))
	if amb&223 != 84 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TB = 0
	tk = TB
yR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yP = tk + aK
	TC = yP + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = TC
	if uint32(a3) <= uint32(yP+7) {
		h = TB
		i = d
		goto b
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(TC))))
	if uint32(tl) <= 31 {
		goto yS
	}
	if tl == 32 {
		goto g2
	}
	if tl != 41 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	TD = 7
	*(*int32)(unsafe.Add(a, _consts[5])) = tk + eG + TD
	*(*int32)(unsafe.Add(a, _consts[1])) = yP + TD
	ai = 387
	ak = d
	am = f
	goto f
d0:
	Ts = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ts
	ok = 1
	al5 = int32(*(*uint8)(unsafe.Add(a, uint32(Ts))))
	if al5&223 != 79 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Tt = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Tt
	al6 = int32(*(*uint8)(unsafe.Add(a, uint32(Tt))))
	if al6&223 != 73 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Tu = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Tu
	al7 = int32(*(*uint8)(unsafe.Add(a, uint32(Tu))))
	if al7&223 != 68 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	ti = eG
yT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yO = b + ti
	Tv = yO + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Tv
	if uint32(a3) <= uint32(yO+6) {
		cS = d
		goto u
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(Tv))))
	if uint32(tj) <= 31 {
		goto yU
	}
	if tj == 32 {
		goto g3
	}
	if tj != 41 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Tw = 6
	*(*int32)(unsafe.Add(a, _consts[5])) = ti + Tw
	*(*int32)(unsafe.Add(a, _consts[1])) = yO + Tw
	ai = 388
	ak = d
	am = f
	goto f
dR:
	Tl = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Tl
	kS = 1
	al1 = int32(*(*uint8)(unsafe.Add(a, uint32(Tl))))
	if al1&223 != 82 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Tm = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Tm
	al2 = int32(*(*uint8)(unsafe.Add(a, uint32(Tm))))
	if al2&223 != 82 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Tn = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Tn
	al3 = int32(*(*uint8)(unsafe.Add(a, uint32(Tn))))
	if al3&223 != 65 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	To = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = To
	al4 = int32(*(*uint8)(unsafe.Add(a, uint32(To))))
	if al4&223 != 89 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Tp = 0
	tg = Tp
yV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yN = tg + aK
	Tq = yN + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Tq
	if uint32(a3) <= uint32(yN+7) {
		h = Tp
		i = d
		goto b
	}
	th = int32(*(*uint8)(unsafe.Add(a, uint32(Tq))))
	if uint32(th) <= 31 {
		goto yW
	}
	if th == 32 {
		goto g4
	}
	if th != 41 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Tr = 7
	*(*int32)(unsafe.Add(a, _consts[5])) = tg + eG + Tr
	*(*int32)(unsafe.Add(a, _consts[1])) = yN + Tr
	ai = 384
	ak = d
	am = f
	goto f
g4:
	tg = tg + 1
	goto yV
yW:
	if th != 9 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto g4
g3:
	ti = ti + 1
	goto yT
yU:
	if tj != 9 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto g3
g2:
	tk = tk + 1
	goto yR
yS:
	if tl != 9 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto g2
g1:
	tm = tm + 1
	goto yP
yQ:
	if tn != 9 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto g1
g0:
	to = to + 1
	goto yN
yO:
	if tp != 9 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto g0
gZ:
	tq = tq + 1
	goto yL
yM:
	if tr != 9 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto gZ
b7:
	ai = 381
	ak = d
	am = f
	goto f
yG:
	T5 = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = T5
	amt = int32(*(*uint8)(unsafe.Add(a, uint32(T5))))
	if amt&223 != 71 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	T6 = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = T6
	amu = int32(*(*uint8)(unsafe.Add(a, uint32(T6))))
	if amu&223 != 69 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	T7 = aK + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = T7
	amv = int32(*(*uint8)(unsafe.Add(a, uint32(T7))))
	if amv&223 != 82 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	T8 = 0
	ts = T8
yX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yT = ts + aK
	T9 = yT + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = T9
	if uint32(a3) <= uint32(yT+9) {
		h = T8
		i = d
		goto b
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(T9))))
	if uint32(tt) <= 31 {
		goto yY
	}
	if tt == 32 {
		goto g5
	}
	if tt != 41 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	Ua = 9
	*(*int32)(unsafe.Add(a, _consts[5])) = ts + eG + Ua
	*(*int32)(unsafe.Add(a, _consts[1])) = yT + Ua
	if g == 0 {
		goto b7
	}
	m.StepsLeft = c - 1
	Fn4545(m, 8192, 8509578, 0)
	a = m.M
	c = m.StepsLeft
	amw = m.ExcPending
	if amw != 0 {
		goto c
	}
	amx = *(*int32)(unsafe.Add(a, _consts[22]))
	if amx != 0 {
		eL = d
		eM = f
		goto E
	}
	goto b7
g5:
	ts = ts + 1
	goto yX
yY:
	if tt != 9 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto g5
yJ:
	if tu != 41 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = om
	*(*int32)(unsafe.Add(a, _consts[1])) = b + om
	goto b7
yI:
	if tu != 9 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto yK
gY:
	tv = tv + 1
	goto yE
yF:
	if tw != 9 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto gY
gX:
	tx = tx + 1
	goto yC
yD:
	if ty != 9 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto gX
yy:
	if kV == 73 {
		goto yz
	}
	if kV != 79 {
		goto a1
	}
	goto gV
gW:
	tz = tz + 1
	goto yA
yB:
	if tA != 9 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto gW
b8:
	ai = 386
	ak = d
	am = f
	goto f
ys:
	UD = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = UD
	amS = int32(*(*uint8)(unsafe.Add(a, uint32(UD))))
	if amS&223 != 65 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	UE = aK + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = UE
	amT = int32(*(*uint8)(unsafe.Add(a, uint32(UE))))
	if amT&223 != 78 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	UF = 0
	tB = UF
yZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yY = tB + aK
	UG = yY + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = UG
	if uint32(a3) <= uint32(yY+9) {
		h = UF
		i = d
		goto b
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(UG))))
	if uint32(tC) <= 31 {
		goto y0
	}
	if tC == 32 {
		goto g6
	}
	if tC != 41 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	UH = 9
	*(*int32)(unsafe.Add(a, _consts[5])) = tB + eG + UH
	*(*int32)(unsafe.Add(a, _consts[1])) = yY + UH
	if g == 0 {
		goto b8
	}
	m.StepsLeft = c - 1
	Fn4545(m, 8192, 8509721, 0)
	a = m.M
	c = m.StepsLeft
	amU = m.ExcPending
	if amU != 0 {
		goto c
	}
	amV = *(*int32)(unsafe.Add(a, _consts[22]))
	if amV != 0 {
		eL = d
		eM = f
		goto E
	}
	goto b8
g6:
	tB = tB + 1
	goto yZ
y0:
	if tC != 9 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto g6
yv:
	if tD != 41 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = on
	*(*int32)(unsafe.Add(a, _consts[1])) = b + on
	goto b8
yu:
	if tD != 9 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto d
	}
	goto yw
bi:
	UX = 269
	UY = *(*int32)(unsafe.Add(a, _consts[11]))
	if UY == 0 {
		c9 = F
		cX = g
		cY = UX
		cZ = d
		c0 = f
		goto v
	}
	UZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = UZ
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = UZ
	U0 = *(*int32)(unsafe.Add(a, uint32(F)))
	U1 = U0 + 16
	anf = *(*int32)(unsafe.Add(a, uint32(U0)+12))
	m.StepsLeft = c - 1
	ang = m.T0[UY].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+40, d+56, U1, anf)
	a = m.M
	c = m.StepsLeft
	anh = m.ExcPending
	if anh != 0 {
		goto c
	}
	ani = *(*int32)(unsafe.Add(a, uint32(d)+40))
	oq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = c - 1
	k0 = Fn4609(m, oq&-8+24)
	a = m.M
	c = m.StepsLeft
	anj = m.ExcPending
	if anj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k0)+12)) = oq
	*(*int32)(unsafe.Add(a, uint32(k0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k0))) = 94489280513
	U2 = k0 + 16
	if oq != 0 {
		goto y1
	}
y2:
	ank = 0
	*(*uint8)(unsafe.Add(a, uint32(oq+U2))) = uint8(ank)
	U3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if U1 != U3 {
		goto y3
	}
y4:
	tH = *(*int32)(unsafe.Add(a, uint32(F)))
	anm = int32(*(*uint8)(unsafe.Add(a, uint32(tH)+4)))
	if anm&64 != 0 {
		goto g7
	}
	ann = *(*int32)(unsafe.Add(a, uint32(tH)))
	U4 = ann - 1
	*(*int32)(unsafe.Add(a, uint32(tH))) = U4
	if U4 != 0 {
		goto g7
	}
	m.StepsLeft = c - 1
	Fn4610(m, tH)
	a = m.M
	c = m.StepsLeft
	ano = m.ExcPending
	if ano != 0 {
		goto c
	}
g7:
	*(*int32)(unsafe.Add(a, uint32(F))) = k0
	anp = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	if anp&64 != 0 {
		goto y5
	}
	U5 = 262
y6:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = U5
	c9 = F
	cX = g
	cY = UX
	cZ = d
	c0 = f
	goto v
y7:
	UQ = UN
	kY = tF
	oo = am1
y8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	UR = int32(*(*uint8)(unsafe.Add(a, uint32(kY))))
	switch UR - 10 {
	case 0:
		goto g8
	case 1, 2:
		tG = oo
		goto bj
	case 3:
		goto y9
	default:
	}
	if UR != 92 {
		tG = oo
		goto bj
	}
	kZ = kY
	gt = kY
za:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(kZ) < uint32(tF+UN) {
		goto zb
	}
	and = 0
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(and)
	UT = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(UT)+12)) = gt - UT - 16
	goto bi
zc:
	if jL == 0 {
		goto zd
	}
	UP = int32(*(*uint8)(unsafe.Add(a, uint32(b+y1)+1)))
	switch UP - 10 {
	case 0, 3:
		goto ze
	default:
	}
zf:
	am6 = *(*int32)(unsafe.Add(a, uint32(UP<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(F))) = am6
	goto bi
iY:
	amY = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	tE = jK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = tE
	if amY == 39 {
		goto zg
	}
	am2 = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	if base.B2i32(am2 != 92)|base.B2i32(uint32(bW) <= uint32(tE)) != 0 {
		jK = tE
		goto dQ
	}
	UO = jK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = UO
	jK = UO
	goto dQ
zg:
	UL = tE - b
	*(*int32)(unsafe.Add(a, _consts[5])) = UL
	UM = 2
	jL = UL - y1 - UM
	if uint32(jL) < uint32(UM) {
		goto zc
	}
	m.StepsLeft = c - 1
	kX = Fn4609(m, jL&-8+24)
	a = m.M
	c = m.StepsLeft
	amZ = m.ExcPending
	if amZ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(kX)+12)) = jL
	*(*int32)(unsafe.Add(a, uint32(kX)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(kX))) = 94489280513
	tF = kX + 16
	if jL != 0 {
		goto zh
	}
zi:
	am0 = 0
	*(*uint8)(unsafe.Add(a, uint32(jL+tF))) = uint8(am0)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = kX
	UN = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	am1 = *(*int32)(unsafe.Add(a, _consts[0]))
	goto y7
zh:
	base.MemoryCopy(m, tF, b+y1+1, jL)
	goto zi
zd:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 6
	am3 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(F))) = am3
	goto bi
ze:
	am4 = 11252084
	am5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = am5 + 1
	goto zf
bj:
	UV = 1
	UW = UQ - UV
	if UW != 0 {
		UQ = UW
		kY = kY + UV
		oo = tG
		goto y8
	}
	goto bi
g8:
	UU = oo + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = UU
	tG = UU
	goto bj
y9:
	ane = int32(*(*uint8)(unsafe.Add(a, uint32(kY+1))))
	if ane == 10 {
		tG = oo
		goto bj
	}
	goto g8
zb:
	US = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	if US == 92 {
		goto zj
	}
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(US)
	op = kZ
	y4 = gt + 1
g9:
	am9 = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	switch am9 - 10 {
	case 0:
		goto ha
	default:
	case 3:
		goto zk
	}
hb:
	kZ = op + 1
	gt = y4
	goto za
zj:
	y2 = kZ + 1
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+1)))
	if base.B2i32(y3 != 92)&base.B2i32(y3 != 39) != 0 {
		am7 = 92
		*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(am7)
		am8 = int32(*(*uint8)(unsafe.Add(a, uint32(y2))))
		*(*uint8)(unsafe.Add(a, uint32(gt)+1)) = uint8(am8)
		op = y2
		y4 = gt + 2
		goto g9
	}
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(y3)
	op = y2
	y4 = gt + 1
	goto g9
ha:
	anb = 11252084
	anc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = anc + 1
	goto hb
zk:
	ana = int32(*(*uint8)(unsafe.Add(a, uint32(op)+1)))
	if ana == 10 {
		goto hb
	}
	goto ha
y1:
	base.MemoryCopy(m, U2, ani, oq)
	goto y2
y3:
	m.StepsLeft = c - 1
	Fn4610(m, U3)
	a = m.M
	c = m.StepsLeft
	anl = m.ExcPending
	if anl != 0 {
		goto c
	}
	goto y4
y5:
	U5 = 6
	goto y6
aF:
	bb = F
	bc = g
	fM = jM
	bd = U
	k1 = fL
	dt = 0
	bv = a3
	ch = bz
	be = dy
	aH = d
	bf = p
	bg = cT
	bh = T
	bi = s
	bj = q
	a4 = f
	bk = c1
	bl = dp
	bm = dg
	bn = do
zl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y5 = k1 & 255
	if uint32(y5) <= 32 {
		goto zm
	}
	if uint32(y5) <= 36 {
		goto zn
	}
	y6 = k1 & 255
	if uint32(y6) < 46 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if y6 == 46 {
		goto zo
	}
	if uint32(y6) < 48 {
		goto zp
	}
	V = bb
	r = bc
	W = bd
	v = dt
	X = be
	n = aH
	Y = bf
	Z = bg
	aa = bh
	ab = bi
	ac = bj
	o = a4
	ad = bk
	ae = bl
	af = bm
	ag = bn
	goto e
iW:
	if uint32(fL) <= 12 {
		goto zq
	}
	if fL == 32 {
		goto aF
	}
	if fL != 13 {
		pB = b
		pC = jM
		pD = d
		pE = f
		goto au
	}
	goto aF
zq:
	if uint32((fL-9)&255) < 2 {
		goto aF
	}
	pB = b
	pC = jM
	pD = d
	pE = f
	goto au
iX:
	if uint32(fL) < 37 {
		goto aF
	}
	if fL != 38 {
		pB = b
		pC = jM
		pD = d
		pE = f
		goto au
	}
	U6 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = U6
	*(*int32)(unsafe.Add(a, _consts[1])) = b + U6
	ai = 369
	ak = d
	am = f
	goto f
K:
	zq = fm + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = zq
	if uint32(fn) <= uint32(fm+4) {
		cS = fo
		goto u
	}
	anH = int32(*(*uint8)(unsafe.Add(a, uint32(zq))))
	bb = fQ
	bc = fR
	fM = zq
	bd = fS
	k1 = anH
	dt = fT
	bv = fn
	ch = fU
	be = fV
	aH = fo
	bf = fW
	bg = fX
	bh = fY
	bi = fZ
	bj = f0
	a4 = f1
	bk = f2
	bl = f3
	bm = f4
	bn = gc
	goto zl
zm:
	if uint32(y5) <= 12 {
		goto zr
	}
	U8 = k1 & 255
	if base.B2i32(U8 == 13)|base.B2i32(U8 == 32) != 0 {
		fQ = bb
		fR = bc
		fm = fM
		fS = bd
		fT = dt
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	V = bb
	r = bc
	W = bd
	v = dt
	X = be
	n = aH
	Y = bf
	Z = bg
	aa = bh
	ab = bi
	ac = bj
	o = a4
	ad = bk
	ae = bl
	af = bm
	ag = bn
	goto e
zr:
	if uint32((k1-9)&255) < 2 {
		fQ = bb
		fR = bc
		fm = fM
		fS = bd
		fT = dt
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	V = bb
	r = bc
	W = bd
	v = dt
	X = be
	n = aH
	Y = bf
	Z = bg
	aa = bh
	ab = bi
	ac = bj
	o = a4
	ad = bk
	ae = bl
	af = bm
	ag = bn
	goto e
ab:
	h = ch
	i = aH
	goto b
hc:
	zm = Vl
	Vm = Vj
	Vn = Vk
hd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if zm == 0 {
		goto zs
	}
	tU = Vn + 1
zt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = tU
	zo = tU + 1
	if uint32(bv) <= uint32(zo) {
		cS = aH
		goto u
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(tU))))
	anG = int32(*(*uint8)(unsafe.Add(a, uint32(zp)+uint32(_consts[47]))))
	if anG&64 != 0 {
		tU = zo
		goto zt
	}
	Vp = zo - 1
	if zp == 47 {
		fQ = bb
		fR = bc
		fm = Vp
		fS = bd
		fT = tS
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	if zp == 0 {
		V = bb
		r = bc
		W = bd
		v = tS
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	zm = 0
	Vm = Vp
	goto hd
H:
	Vj = fj
	Vk = fk
	tS = fl
	Vl = 0
	goto hc
he:
	fj = zl
	fk = zl
	fl = Vi
	goto H
F:
	tR = eI + 1
zu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = tR
	zk = tR + 1
	if uint32(bv) <= uint32(zk) {
		cS = aH
		goto u
	}
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(tR))))
	anE = int32(*(*uint8)(unsafe.Add(a, uint32(Vh)+uint32(_consts[47]))))
	if anE&2 != 0 {
		tR = zk
		goto zu
	}
	if Vh == 0 {
		V = bb
		r = bc
		W = bd
		v = en
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fQ = bb
	fR = bc
	fm = zk - 1
	fS = bd
	fT = en
	fn = bv
	fU = ch
	fV = be
	fo = aH
	fW = bf
	fX = bg
	fY = bh
	fZ = bi
	f0 = bj
	f1 = a4
	f2 = bk
	f3 = bl
	f4 = bm
	gc = bn
	goto K
hf:
	gu = or
	cu = dt
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fN = gu + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fN
	du = gu + 2
	if uint32(bv) <= uint32(du) {
		goto ab
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	if uint32(ff) <= 31 {
		goto zv
	}
	if uint32(ff) <= 36 {
		goto zw
	}
	if uint32(ff) < 46 {
		eI = fN
		en = cu
		goto F
	}
	if ff != 46 {
		goto zx
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = du
	jN = gu + 3
	if uint32(bv) <= uint32(jN) {
		goto ab
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if uint32(ou) <= 12 {
		goto zy
	}
	if ou == 13 {
		fQ = bb
		fR = bc
		fm = du
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	if ou != 46 {
		tP = du
		tQ = cu
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jN
	if uint32(bv) <= uint32(gu+4) {
		goto ab
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	if 12 < uint32(ov) {
		goto zz
	}
	if ov == 10 {
		goto hg
	}
	if ov == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = jN
	en = cu
	goto F
zp:
	tI = fM + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = tI
	if uint32(bv) <= uint32(fM+2) {
		cS = aH
		goto u
	}
	Va = int32(*(*uint8)(unsafe.Add(a, uint32(tI))))
	if Va == 42 {
		zl = tI
		Vi = dt
		goto he
	}
	if Va != 47 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = tI
	en = dt
	goto F
zo:
	*(*int32)(unsafe.Add(a, _consts[1])) = fM + 1
	anq = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+1)))
	if anq != 46 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fM + 2
	anr = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+2)))
	if anr != 46 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	k4 = aH
	k5 = a4
	goto aj
zA:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	if uint32(os) <= 12 {
		goto zB
	}
	if os == 13 {
		goto hf
	}
	if os == 91 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = or
	en = dt
	goto F
zn:
	U9 = k1 & 255
	if uint32(U9) < 35 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if U9 == 36 {
		k4 = aH
		k5 = a4
		goto aj
	}
	or = fM + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = or
	if uint32(fM+2) < uint32(bv) {
		goto zA
	}
	goto ab
zB:
	if os == 10 {
		goto hf
	}
	if os == 0 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = or
	en = dt
	goto F
bl:
	eI = tP
	en = tQ
	goto F
hh:
	ox = zj + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ox
	*(*int32)(unsafe.Add(a, _consts[1])) = ox
	if uint32(bv) <= uint32(zj+2) {
		h = ch
		i = aH
		goto b
	}
	Vf = 26
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(ox))))
	anD = int32(*(*uint8)(unsafe.Add(a, uint32(Vg)+uint32(_consts[47]))))
	if anD&2 != 0 {
		tP = ox
		tQ = Vf
		goto bl
	}
	if Vg != 0 {
		fQ = bb
		fR = bc
		fm = ox
		fS = bd
		fT = Vf
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	k4 = aH
	k5 = a4
	goto aj
zC:
	if ot == 13 {
		fQ = bb
		fR = bc
		fm = du
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	tP = du
	tQ = cu
	goto bl
zD:
	if ov == 46 {
		zj = jN
		goto hh
	}
	eI = jN
	en = cu
	goto F
hg:
	fQ = bb
	fR = bc
	fm = jN
	fS = bd
	fT = cu
	fn = bv
	fU = ch
	fV = be
	fo = aH
	fW = bf
	fX = bg
	fY = bh
	fZ = bi
	f0 = bj
	f1 = a4
	f2 = bk
	f3 = bl
	f4 = bm
	gc = bn
	goto K
zz:
	if ov != 13 {
		goto zD
	}
	goto hg
zv:
	if uint32(ff) <= 9 {
		goto zE
	}
	switch ff - 10 {
	case 0, 3:
		fQ = bb
		fR = bc
		fm = fN
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	default:
		eI = fN
		en = cu
		goto F
	}
zE:
	if ff == 9 {
		gu = fN
		goto bk
	}
	if ff == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = fN
	en = cu
	goto F
zw:
	if ff == 32 {
		gu = fN
		goto bk
	}
	if uint32(ff) < 35 {
		eI = fN
		en = cu
		goto F
	}
	if ff == 36 {
		zj = fN
		goto hh
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = du
	if uint32(bv) <= uint32(gu+3) {
		goto ab
	}
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	ans = int32(*(*uint8)(unsafe.Add(a, uint32(Vb)+uint32(_consts[47]))))
	if ans&2 != 0 {
		tP = du
		tQ = cu
		goto bl
	}
	if Vb == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	gu = du
	goto bk
zF:
	if ot != 42 {
		goto zC
	}
	bU = du
	bY = cu
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tJ = bU + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = tJ
	if uint32(bv) <= uint32(bU+2) {
		goto ab
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(tJ))))
	ant = int32(*(*int8)(unsafe.Add(a, uint32(y7)+uint32(_consts[47]))))
	if ant < 0 {
		bU = tJ
		goto q
	}
	if y7 == 0 {
		V = bb
		r = bc
		W = bd
		v = bY
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	y8 = base.B2i32(uint32(y7) < 14)
	gv = tJ
	aA = bY
hi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y8 == 0 {
		goto zG
	}
	fg = gv + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fg
	bV = gv + 2
	if uint32(bv) <= uint32(bV) {
		h = ch
		i = aH
		goto b
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	anu = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[47]))))
	if anu&64 != 0 {
		tO = fg
		goto b9
	}
	if uint32(eH) <= 32 {
		goto zH
	}
	if uint32(eH) <= 36 {
		goto zI
	}
	if uint32(eH) < 46 {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	if eH == 46 {
		goto zJ
	}
	if 48 <= uint32(eH) {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bV
	k2 = gv + 3
	if uint32(bv) <= uint32(k2) {
		h = ch
		i = aH
		goto b
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if 42 < uint32(tK) {
		goto zK
	}
	if tK == 42 {
		goto zL
	}
	if tK == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fj = bV
	fk = bV
	fl = aA
	goto H
zx:
	if 48 <= uint32(ff) {
		eI = fN
		en = cu
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = du
	if uint32(bv) <= uint32(gu+3) {
		goto ab
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if 12 < uint32(ot) {
		goto zF
	}
	if ot == 10 {
		fQ = bb
		fR = bc
		fm = du
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	if ot == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = du
	en = cu
	goto F
zy:
	if ou == 10 {
		fQ = bb
		fR = bc
		fm = du
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	if ou == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = du
	en = cu
	goto F
zM:
	gu = fO
	cu = aA
	goto bk
zN:
	if jO != 47 {
		bU = fO
		bY = aA
		goto q
	}
	goto zM
ca:
	Vj = zg
	Vk = zh
	tS = zi
	Vl = 1
	goto hc
b9:
	zg = tO
	zh = tO
	zi = aA
	goto ca
hj:
	ow = tN + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ow
	*(*int32)(unsafe.Add(a, _consts[1])) = ow
	if uint32(bv) <= uint32(tN+2) {
		h = ch
		i = aH
		goto b
	}
	Vd = 26
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(ow))))
	anC = int32(*(*uint8)(unsafe.Add(a, uint32(Ve)+uint32(_consts[47]))))
	if anC&4 != 0 {
		zl = ow
		Vi = Vd
		goto he
	}
	if Ve == 0 {
		k4 = aH
		k5 = a4
		goto aj
	}
	zg = tN
	zh = ow
	zi = Vd
	goto ca
zO:
	*(*int32)(unsafe.Add(a, _consts[1])) = jQ
	if uint32(bv) <= uint32(gv+4) {
		h = ch
		i = aH
		goto b
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	anB = int32(*(*uint8)(unsafe.Add(a, uint32(zf)+uint32(_consts[47]))))
	if anB&64 != 0 {
		tO = jQ
		goto b9
	}
	if zf == 46 {
		tN = jQ
		goto hj
	}
	if zf == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fj = jQ
	fk = bV
	fl = aA
	goto H
I:
	y8 = 1
	gv = fh
	aA = fi
	goto hi
zG:
	fO = gv + 1
zP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fO
	if uint32(bv) <= uint32(fO+1) {
		cS = aH
		goto u
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if uint32(jO) <= 13 {
		goto zQ
	}
	if 42 < uint32(jO) {
		goto zN
	}
	if jO == 42 {
		fO = fO + 1
		goto zP
	}
	bU = fO
	bY = aA
	goto q
zQ:
	if uint32(jO) <= 9 {
		goto zR
	}
	switch jO - 10 {
	case 0, 3:
		fh = fO
		fi = aA
		goto I
	default:
		bU = fO
		bY = aA
		goto q
	}
zR:
	if jO == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = fO
	bY = aA
	goto q
zH:
	if uint32(eH) <= 10 {
		goto zS
	}
	if eH == 13 {
		fh = fg
		fi = aA
		goto I
	}
	if eH != 32 {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	fh = fg
	fi = aA
	goto I
zS:
	if eH == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if uint32(eH) < 9 {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	fh = fg
	fi = aA
	goto I
zL:
	*(*int32)(unsafe.Add(a, _consts[1])) = k2
	if uint32(bv) <= uint32(gv+4) {
		h = ch
		i = aH
		goto b
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	anA = int32(*(*uint8)(unsafe.Add(a, uint32(ze)+uint32(_consts[47]))))
	if anA&64 != 0 {
		tO = k2
		goto b9
	}
	if ze == 47 {
		fh = k2
		fi = aA
		goto I
	}
	if ze == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fj = k2
	fk = bV
	fl = aA
	goto H
ac:
	y8 = 0
	gv = jU
	aA = jV
	goto hi
zT:
	fP = bV
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	em = fP + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = em
	dv = fP + 2
	if uint32(bv) <= uint32(dv) {
		h = ch
		i = aH
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if uint32(ee) <= 32 {
		goto zU
	}
	if uint32(ee) <= 41 {
		goto zV
	}
	if uint32(ee) <= 45 {
		goto zW
	}
	if ee == 46 {
		goto zX
	}
	if 48 <= uint32(ee) {
		bU = em
		bY = aA
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	gw = fP + 3
	if uint32(bv) <= uint32(gw) {
		h = ch
		i = aH
		goto b
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	anw = int32(*(*int8)(unsafe.Add(a, uint32(za)+uint32(_consts[47]))))
	if anw < 0 {
		tL = dv
		tM = aA
		goto bn
	}
	if za == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if uint32(za) < 14 {
		fh = dv
		fi = aA
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = gw
	if uint32(bv) <= uint32(fP+4) {
		cS = aH
		goto u
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if 13 < uint32(jR) {
		goto zY
	}
	if 9 < uint32(jR) {
		goto zZ
	}
	if jR == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = gw
	bY = aA
	goto q
zK:
	if tK != 47 {
		fj = bV
		fk = bV
		fl = aA
		goto H
	}
	bU = bV
	bY = aA
	goto q
zJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = bV
	jQ = gv + 3
	if uint32(bv) <= uint32(jQ) {
		h = ch
		i = aH
		goto b
	}
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	anv = int32(*(*uint8)(unsafe.Add(a, uint32(y9)+uint32(_consts[47]))))
	if anv&64 != 0 {
		zg = jQ
		zh = bV
		zi = aA
		goto ca
	}
	if y9 == 46 {
		goto zO
	}
	if y9 == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fj = bV
	fk = bV
	fl = aA
	goto H
z0:
	if uint32(jP) <= 42 {
		goto z1
	}
	if jP == 91 {
		fj = bV
		fk = bV
		fl = aA
		goto H
	}
	bU = bV
	bY = aA
	goto q
z2:
	switch jP - 10 {
	case 0, 3:
		goto zT
	default:
		bU = bV
		bY = aA
		goto q
	}
zI:
	if uint32(eH) < 35 {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	if eH == 36 {
		tN = fg
		goto hj
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bV
	if uint32(bv) <= uint32(gv+3) {
		h = ch
		i = aH
		goto b
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if 13 < uint32(jP) {
		goto z0
	}
	if 9 < uint32(jP) {
		goto z2
	}
	if jP == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = bV
	bY = aA
	goto q
z1:
	if jP != 42 {
		bU = bV
		bY = aA
		goto q
	}
	jU = bV
	jV = aA
	goto ac
z3:
	bU = gw
	bY = aA
	goto q
zU:
	if uint32(ee) <= 10 {
		goto z4
	}
	if ee == 32 {
		fP = em
		goto bm
	}
	if ee != 13 {
		bU = em
		bY = aA
		goto q
	}
	fh = em
	fi = aA
	goto I
z4:
	if ee == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if uint32(ee) < 9 {
		bU = em
		bY = aA
		goto q
	}
	if ee != 10 {
		fP = em
		goto bm
	}
	fh = em
	fi = aA
	goto I
zY:
	if uint32(jR) <= 42 {
		goto z5
	}
	if jR == 47 {
		fP = gw
		goto bm
	}
	goto z3
zZ:
	switch jR - 10 {
	case 0, 3:
		fh = gw
		fi = aA
		goto I
	default:
		bU = gw
		bY = aA
		goto q
	}
bn:
	bU = tL
	bY = tM
	goto q
hk:
	k3 = zc + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = k3
	*(*int32)(unsafe.Add(a, _consts[1])) = k3
	if uint32(bv) <= uint32(zc+2) {
		h = ch
		i = aH
		goto b
	}
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	anz = int32(*(*int8)(unsafe.Add(a, uint32(zd)+uint32(_consts[47]))))
	if anz < 0 {
		goto z6
	}
	if zd == 0 {
		k4 = aH
		k5 = a4
		goto aj
	}
	Vc = 26
	if 14 <= uint32(zd) {
		jU = k3
		jV = Vc
		goto ac
	}
	fh = k3
	fi = Vc
	goto I
zX:
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	gx = fP + 3
	if uint32(bv) <= uint32(gx) {
		h = ch
		i = aH
		goto b
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if uint32(jS) <= 13 {
		goto z7
	}
	if uint32(jS) <= 42 {
		goto z8
	}
	if jS != 46 {
		tL = dv
		tM = aA
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = gx
	if uint32(bv) <= uint32(fP+4) {
		h = ch
		i = aH
		goto b
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	if uint32(jT) <= 13 {
		goto z9
	}
	if uint32(jT) <= 42 {
		goto Aa
	}
	if jT != 46 {
		bU = gx
		bY = aA
		goto q
	}
	zc = gx
	goto hk
Ab:
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	if uint32(bv) <= uint32(fP+3) {
		h = ch
		i = aH
		goto b
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	anx = int32(*(*int8)(unsafe.Add(a, uint32(zb)+uint32(_consts[47]))))
	if anx < 0 {
		tL = dv
		tM = aA
		goto bn
	}
	if zb == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if 14 <= uint32(zb) {
		jU = dv
		jV = aA
		goto ac
	}
	fP = dv
	goto bm
zV:
	if uint32(ee) < 35 {
		bU = em
		bY = aA
		goto q
	}
	if ee == 35 {
		goto Ab
	}
	if 37 <= uint32(ee) {
		bU = em
		bY = aA
		goto q
	}
	zc = em
	goto hk
zW:
	if ee != 42 {
		bU = em
		bY = aA
		goto q
	}
	jU = em
	jV = aA
	goto ac
z7:
	if uint32(jS) <= 9 {
		goto Ac
	}
	switch jS - 10 {
	case 0, 3:
		fh = dv
		fi = aA
		goto I
	default:
		bU = dv
		bY = aA
		goto q
	}
Ac:
	if jS == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = dv
	bY = aA
	goto q
z8:
	if jS != 42 {
		bU = dv
		bY = aA
		goto q
	}
	jU = dv
	jV = aA
	goto ac
z9:
	if uint32(jT) <= 9 {
		goto Ad
	}
	switch jT - 10 {
	case 0, 3:
		fh = gx
		fi = aA
		goto I
	default:
		bU = gx
		bY = aA
		goto q
	}
Ad:
	if jT == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = gx
	bY = aA
	goto q
Aa:
	if jT != 42 {
		bU = gx
		bY = aA
		goto q
	}
	jU = gx
	jV = aA
	goto ac
z6:
	tL = k3
	tM = 26
	goto bn
z5:
	if jR != 42 {
		bU = gw
		bY = aA
		goto q
	}
	jU = gw
	jV = aA
	goto ac
zs:
	tT = Vm + 1
Ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = tT
	zn = tT + 1
	if uint32(bv) <= uint32(zn) {
		cS = aH
		goto u
	}
	Vo = int32(*(*uint8)(unsafe.Add(a, uint32(tT))))
	anF = int32(*(*uint8)(unsafe.Add(a, uint32(Vo)+uint32(_consts[47]))))
	if anF&4 != 0 {
		tT = zn
		goto Ae
	}
	if Vo == 0 {
		V = bb
		r = bc
		W = bd
		v = tS
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	zm = 1
	Vn = zn - 1
	goto hd
iS:
	if uint32(dw) <= 6 {
		goto Af
	}
	if uint32(dw) <= 9 {
		goto Ag
	}
	switch dw - 10 {
	case 0:
		Wk = cW
		Wl = cq
		Wm = cr
		Wn = cs
		goto dE
	default:
		Wp = cW
		Wq = cq
		Wr = cr
		Ws = cs
		goto dD
	case 2:
		Wz = cW
		WA = cq
		WB = cr
		WC = cs
		goto dB
	}
Af:
	if uint32(dw) <= 3 {
		goto Ah
	}
	switch dw - 4 {
	case 0:
		ack = gy
		acl = cW
		acm = cq
		acn = cr
		aco = cs
		goto cu
	default:
		goto iJ
	case 2:
		oA = gy
		k8 = cW
		k9 = cq
		oB = Vq
		oC = Vr
		iD = cr
		oD = Vs
		oE = Vt
		oF = Vu
		oG = Vv
		oH = Vw
		la = cs
		oI = Vx
		oJ = Vy
		oK = Vz
		pL = vq
		goto aZ
	}
Ah:
	if 1 < uint32(dw) {
		goto h2
	}
	if dw == 0 {
		anI = *(*int32)(unsafe.Add(a, _consts[2]))
		pB = anI
		pC = cq
		pD = cr
		pE = cs
		goto au
	}
	eN = cq
	eO = cr
	eP = cs
	goto D
Ag:
	switch dw - 7 {
	case 0:
	default:
		aca = cW
		acb = cq
		acc = cr
		acd = cs
		goto cw
	case 2:
		Wf = cW
		Wg = cq
		Wh = cr
		Wi = cs
		goto dF
	}
	anJ = *(*int32)(unsafe.Add(a, _consts[2]))
	zO = anJ
	zP = cq
	zQ = cr
	zR = cs
	goto bs
iT:
	if uint32(dw) <= 15 {
		goto Ai
	}
	switch dw - 16 {
	case 0:
		j3 = gy
		Ay = cW
		Az = cq
		iH = cr
		AA = cs
		aep = vq
		goto cl
	default:
		W1 = cW
		W2 = cq
		W3 = cr
		W4 = cs
		goto dx
	case 2:
		oZ = gy
		o0 = cW
		o1 = cq
		o2 = cr
		o3 = cs
		goto aB
	}
Ai:
	switch dw - 13 {
	case 0:
		oT = gy
		oU = cW
		oV = cq
		oW = cr
		oX = cs
		goto aC
	default:
		iI = gy
		uK = cW
		AQ = cq
		hu = cr
		uL = cs
		aeq = vq
		goto cj
	case 2:
		f6 = gy
		oN = cW
		V0 = cq
		hr = cr
		oO = cs
		goto dG
	}
iU:
	switch dw - 19 {
	case 0:
		W6 = cW
		W7 = cq
		W8 = cr
		W9 = cs
		goto dw
	default:
		lg = cW
		lh = cq
		li = cr
		lj = cs
		goto ai
	case 2:
		Xc = cW
		Xd = cq
		Xe = cr
		Xf = cs
		goto dv
	}
iP:
	if uint32(v) <= 30 {
		goto Aj
	}
	if uint32(v) <= 33 {
		goto Ak
	}
	switch v - 34 {
	case 0:
		YD = r
		YE = cp
		YF = n
		YG = o
		goto dd
	default:
		YI = r
		YJ = cp
		YK = n
		YL = o
		goto dc
	case 2:
		YN = r
		YO = cp
		YP = n
		YQ = o
		goto db
	}
Aj:
	if uint32(v) <= 27 {
		goto Al
	}
	switch v - 28 {
	case 0:
		XG = r
		XH = cp
		XI = n
		XJ = o
		goto dp
	default:
		lk = r
		ll = cp
		lm = n
		ln = o
		goto ah
	case 2:
		XM = r
		XN = cp
		XO = n
		XP = o
		goto do
	}
Al:
	switch v - 25 {
	case 0:
		Xr = r
		Xs = cp
		Xt = n
		Xu = o
		goto ds
	default:
		k4 = n
		k5 = o
		goto aj
	case 2:
		XB = r
		XC = cp
		XD = n
		XE = o
		goto dq
	}
Ak:
	switch v - 31 {
	case 0:
		XR = r
		XS = cp
		XT = n
		XU = o
		goto dn
	default:
		XW = r
		XX = cp
		XY = n
		XZ = o
		goto dm
	case 2:
		X6 = r
		X7 = cp
		X8 = n
		X9 = o
		goto dk
	}
iQ:
	if uint32(v) <= 39 {
		goto Am
	}
	switch v - 40 {
	case 0:
		Y7 = r
		Y8 = cp
		Y9 = n
		Za = o
		goto c7
	default:
		Zh = r
		Zi = cp
		Zj = n
		Zk = o
		goto c5
	case 2:
		lo = r
		lp = cp
		lq = n
		lr = o
		goto ag
	}
Am:
	switch v - 37 {
	case 0:
		YS = r
		YT = cp
		YU = n
		YV = o
		goto da
	default:
		YX = r
		YY = cp
		YZ = n
		Y0 = o
		goto c9
	case 2:
		Y2 = r
		Y3 = cp
		Y4 = n
		Y5 = o
		goto c8
	}
iR:
	switch v - 43 {
	case 0:
		ZD = r
		ZE = cp
		ZF = n
		ZG = o
		goto c1
	default:
		ZI = r
		ZJ = cp
		ZK = n
		ZL = o
		goto c0
	case 2:
		ZN = r
		ZO = cp
		ZP = n
		ZQ = o
		goto cZ
	}
iK:
	if uint32(by) <= 60 {
		goto An
	}
	if uint32(by) <= 66 {
		goto Ao
	}
	if uint32(by) <= 69 {
		goto Ap
	}
	switch by - 70 {
	case 0:
		abw = a5
		abx = a8
		aby = a6
		abz = a7
		goto cE
	default:
		Zr = a5
		Zs = a8
		Zt = a6
		Zu = a7
		goto c3
	case 2:
		acu = a5
		acv = a8
		acw = a6
		acx = a7
		goto ct
	}
An:
	if uint32(by) <= 54 {
		goto Aq
	}
	if uint32(by) <= 57 {
		goto Ar
	}
	switch by - 58 {
	case 0:
		aay = a5
		aaz = a8
		aaA = a6
		aaB = a7
		goto cQ
	default:
		aaD = a5
		aaE = a8
		aaF = a6
		aaG = a7
		goto cP
	case 2:
		aaI = a5
		aaJ = a8
		aaK = a6
		aaL = a7
		goto cO
	}
Aq:
	if uint32(by) <= 51 {
		goto As
	}
	switch by - 52 {
	case 0:
		ls = a5
		lt = a8
		lu = a6
		lv = a7
		goto af
	default:
		dG = a5
		dH = a6
		dI = a7
		goto z
	case 2:
		aaf = a5
		aag = a8
		aah = a6
		aai = a7
		goto cU
	}
As:
	switch by - 49 {
	case 0:
	default:
		o8 = a5
		o9 = a8
		pa = a6
		pb = a7
		goto az
	case 2:
		goto At
	}
	anL = *(*int32)(unsafe.Add(a, _consts[2]))
	WO = a5
	zS = anL
	WP = a8
	WQ = a6
	WR = a7
	goto dy
At:
	anK = *(*int32)(unsafe.Add(a, _consts[2]))
	Z8 = a5
	z2 = anK
	Z9 = a8
	aaa = a6
	aab = a7
	goto cV
Ar:
	switch by - 55 {
	case 0:
	default:
		aao = a5
		aap = a8
		aaq = a6
		aar = a7
		goto cS
	case 2:
		aat = a5
		aau = a8
		aav = a6
		aaw = a7
		goto cR
	}
	anM = *(*int32)(unsafe.Add(a, _consts[2]))
	aak = a5
	z3 = anM
	aal = a8
	aam = a6
	aan = a7
	goto cT
Ao:
	if uint32(by) <= 63 {
		goto Au
	}
	switch by + -64 {
	case 0:
		pc = a5
		pd = a8
		pe = a6
		pf = a7
		goto ay
	default:
	case 2:
		pg = a5
		ph = a8
		pi = a6
		pj = a7
		goto ax
	}
	anN = *(*int32)(unsafe.Add(a, _consts[2]))
	aa8 = a5
	z4 = anN
	aa9 = a8
	aba = a6
	abb = a7
	goto cJ
Au:
	switch by - 61 {
	case 0:
		aaN = a5
		aaO = a8
		aaP = a6
		aaQ = a7
		goto cN
	default:
		aaS = a5
		aaT = a8
		aaU = a6
		aaV = a7
		goto cM
	case 2:
		aaX = a5
		aaY = a8
		aaZ = a6
		aa0 = a7
		goto cL
	}
Ap:
	switch by - 67 {
	case 0:
		abh = a5
		abi = a8
		abj = a6
		abk = a7
		goto cH
	default:
		abm = a5
		abn = a8
		abo = a6
		abp = a7
		goto cG
	case 2:
		abr = a5
		abs = a8
		abt = a6
		abu = a7
		goto cF
	}
iL:
	if uint32(by) <= 78 {
		goto Av
	}
	if uint32(by) <= 81 {
		goto Aw
	}
	switch by - 82 {
	case 0:
		abO = a5
		abP = a8
		abQ = a6
		abR = a7
		goto cA
	default:
		Zc = a5
		Zd = a8
		Ze = a6
		Zf = a7
		goto c6
	case 2:
		abB = a5
		abC = a8
		abD = a6
		abE = a7
		goto cD
	}
Av:
	if uint32(by) <= 75 {
		goto Ax
	}
	switch by - 76 {
	case 0:
		Zm = a5
		Zn = a8
		Zo = a6
		Zp = a7
		goto c4
	default:
		Zy = a5
		Zz = a8
		ZA = a6
		ZB = a7
		goto c2
	case 2:
		Wu = a5
		Wv = a8
		Ww = a6
		Wx = a7
		goto dC
	}
Ax:
	switch by - 73 {
	case 0:
		WE = a5
		WF = a8
		WG = a6
		WH = a7
		goto dA
	default:
		Xw = a5
		Xx = a8
		Xy = a6
		Xz = a7
		goto dr
	case 2:
		Yp = a5
		Yq = a8
		Yr = a6
		Ys = a7
		goto dg
	}
Aw:
	switch by - 79 {
	case 0:
		goto id
	default:
		goto ic
	case 2:
		Yb = a5
		Yc = a8
		Yd = a6
		Ye = a7
		goto dj
	}
iM:
	if uint32(by) <= 87 {
		goto Ay
	}
	switch by - 88 {
	case 0:
		goto Az
	default:
		aa2 = a5
		aa3 = a8
		aa4 = a6
		aa5 = a7
		goto cK
	case 2:
		goto AA
	}
Ay:
	switch by - 85 {
	case 0:
		acf = a5
		acg = a8
		ach = a6
		aci = a7
		goto cv
	default:
		X1 = a5
		X2 = a8
		X3 = a6
		X4 = a7
		goto dl
	case 2:
		Yu = a5
		Yv = a8
		Yw = a6
		Yx = a7
		goto df
	}
Az:
	anP = *(*int32)(unsafe.Add(a, _consts[2]))
	pk = zr
	pl = a5
	pm = anP
	pn = a8
	po = a6
	pp = a7
	goto aw
AA:
	anO = *(*int32)(unsafe.Add(a, _consts[2]))
	abc = a5
	z5 = anO
	abd = a8
	abe = a6
	abf = a7
	goto cI
iN:
	switch by - 91 {
	case 0:
		fr = a5
		eJ = a8
		fs = a6
		ft = a7
		goto G
	default:
	case 2:
		goto AB
	}
	anQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Yg = a5
	z0 = anQ
	Yh = a8
	Yi = a6
	Yj = a7
	goto di
AB:
	anR = *(*int32)(unsafe.Add(a, _consts[2]))
	Yz = a5
	z1 = anR
	YA = a8
	YB = a6
	YC = a7
	goto de
iB:
	anU = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if anU == 95 {
		goto AC
	}
	VG = 1
	tW = f5 - VG
	zs = 0
	tX = dx + VG
	if base.B2i32(tX&3 == zs)|base.B2i32(tW == zs) != 0 {
		jW = tX
		jX = tW
		oy = base.B2i32(tW != zs)
		goto a0
	}
	anV = int32(*(*uint8)(unsafe.Add(a, uint32(tX))))
	if anV == 95 {
		k6 = tX
		k7 = tW
		goto aE
	}
	VH = 2
	tY = f5 - VH
	zt = 0
	tZ = dx + VH
	if base.B2i32(tZ&3 == zt)|base.B2i32(tY == zt) != 0 {
		jW = tZ
		jX = tY
		oy = base.B2i32(tY != zt)
		goto a0
	}
	anW = int32(*(*uint8)(unsafe.Add(a, uint32(tZ))))
	if anW == 95 {
		k6 = tZ
		k7 = tY
		goto aE
	}
	zu = 3
	t0 = f5 - zu
	zv = 0
	t1 = dx + zu
	if base.B2i32(t1&zu == zv)|base.B2i32(t0 == zv) != 0 {
		jW = t1
		jX = t0
		oy = base.B2i32(t0 != zv)
		goto a0
	}
	anX = int32(*(*uint8)(unsafe.Add(a, uint32(t1))))
	if anX == 95 {
		k6 = t1
		k7 = t0
		goto aE
	}
	VI = 4
	VJ = f5 - VI
	jW = dx + VI
	jX = VJ
	oy = base.B2i32(VJ != 0)
	goto a0
AC:
	k6 = dx
	k7 = f5
	goto aE
iC:
	t2 = jW
	zw = jX
AD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	anZ = *(*int32)(unsafe.Add(a, uint32(t2)))
	VK = anZ ^ 1600085855
	VL = -2139062144
	if (16843008-VK|VK)&VL != VL {
		k6 = t2
		k7 = zw
		goto aE
	}
	VM = 4
	VN = t2 + VM
	zx = zw - VM
	if 3 < uint32(zx) {
		t2 = VN
		zw = zx
		goto AD
	}
	VO = VN
	zy = zx
	goto iD
iF:
	VS = t3
	goto iG
iH:
	m.StepsLeft = c - 1
	t4 = Fn4620(m, dx, f5)
	a = m.M
	c = m.StepsLeft
	an1 = m.ExcPending
	if an1 != 0 {
		goto c
	}
	VT = fq + 40
	zz = t4
	oz = t4
AE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(zz))))
	if zA != 95 {
		goto AF
	}
	an2 = *(*int32)(unsafe.Add(a, uint32(VT)))
	*(*int32)(unsafe.Add(a, uint32(VT))) = an2 - 1
	VU = oz
AG:
	zz = zz + 1
	oz = VU
	goto AE
AH:
	m.StepsLeft = c - 1
	aqo = Fn92(m, t4, fq+56)
	a = m.M
	c = m.StepsLeft
	an4 = m.ExcPending
	if an4 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(fp))) = aqo
	m.StepsLeft = c - 1
	Fn4610(m, t4)
	a = m.M
	c = m.StepsLeft
	an5 = m.ExcPending
	if an5 != 0 {
		goto c
	}
	goto iI
AI:
	an3 = 0
	*(*uint8)(unsafe.Add(a, uint32(oz))) = uint8(an3)
	goto AH
AF:
	if zA == 0 {
		goto AI
	}
	*(*uint8)(unsafe.Add(a, uint32(oz))) = uint8(zA)
	VU = oz + 1
	goto AG
ix:
	VX = zD + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = VX
	zF = VX
	goto iy
iA:
	aok = int32(*(*uint8)(unsafe.Add(a, uint32(oM))))
	switch aok - 10 {
	case 0:
		goto hl
	default:
		zH = t5
	case 3:
		goto AJ
	}
hm:
	oM = oM + 1
	t5 = zH
	goto iz
hl:
	VZ = t5 + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = VZ
	zH = VZ
	goto hm
AJ:
	aol = int32(*(*uint8)(unsafe.Add(a, uint32(oM+1))))
	if aol == 10 {
		zH = t5
		goto hm
	}
	goto hl
ip:
	aom = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	if aom == 95 {
		goto AK
	}
	t7 = hs - 1
	zI = 0
	aeh = 3
	t8 = lc + aeh
	if base.B2i32(t8&aeh == zI)|base.B2i32(t7 == zI) != 0 {
		jZ = t8
		j0 = t7
		oQ = base.B2i32(t7 != zI)
		goto aY
	}
	aon = int32(*(*uint8)(unsafe.Add(a, uint32(t8))))
	if aon == 95 {
		ld = t8
		le = t7
		goto aD
	}
	t9 = hs - 2
	zJ = 0
	ua = lc + 4
	if base.B2i32(ua&3 == zJ)|base.B2i32(t9 == zJ) != 0 {
		jZ = ua
		j0 = t9
		oQ = base.B2i32(t9 != zJ)
		goto aY
	}
	aoo = int32(*(*uint8)(unsafe.Add(a, uint32(ua))))
	if aoo == 95 {
		ld = ua
		le = t9
		goto aD
	}
	V3 = 3
	ub = hs - V3
	zK = 0
	uc = lc + 5
	if base.B2i32(uc&V3 == zK)|base.B2i32(ub == zK) != 0 {
		jZ = uc
		j0 = ub
		oQ = base.B2i32(ub != zK)
		goto aY
	}
	aop = int32(*(*uint8)(unsafe.Add(a, uint32(uc))))
	if aop == 95 {
		ld = uc
		le = ub
		goto aD
	}
	V4 = hs - 4
	jZ = lc + 6
	j0 = V4
	oQ = base.B2i32(V4 != 0)
	goto aY
AK:
	ld = oP
	le = hs
	goto aD
iq:
	ud = jZ
	zL = j0
AL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aor = *(*int32)(unsafe.Add(a, uint32(ud)))
	V5 = aor ^ 1600085855
	V6 = -2139062144
	if (16843008-V5|V5)&V6 != V6 {
		ld = ud
		le = zL
		goto aD
	}
	V7 = 4
	V8 = ud + V7
	zM = zL - V7
	if 3 < uint32(zM) {
		ud = V8
		zL = zM
		goto AL
	}
	V9 = V8
	zN = zM
	goto ir
it:
	uf = ue
	goto iu
ig:
	m.StepsLeft = c - 1
	zT = Fn4620(m, oS, oR)
	a = m.M
	c = m.StepsLeft
	aou = m.ExcPending
	if aou != 0 {
		goto c
	}
	WS = hr + 56
	zU = zT
	oY = zT
AM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(zU))))
	if zV != 95 {
		goto AN
	}
	aov = *(*int32)(unsafe.Add(a, uint32(WS)))
	*(*int32)(unsafe.Add(a, uint32(WS))) = aov - 1
	WT = oY
AO:
	zU = zU + 1
	oY = WT
	goto AM
AP:
	lf = zT
	goto ih
AQ:
	aow = 0
	*(*uint8)(unsafe.Add(a, uint32(oY))) = uint8(aow)
	goto AP
AN:
	if zV == 0 {
		goto AQ
	}
	*(*uint8)(unsafe.Add(a, uint32(oY))) = uint8(zV)
	WT = oY + 1
	goto AO
ii:
	WU = 260
	if uf != 0 {
		W0 = WU
		goto in
	}
	c9 = f6
	cX = oN
	cY = WU
	cZ = hr
	c0 = oO
	goto v
ij:
	zX = lf
	zZ = WW
	Bt = aej
	zW = zX
	zY = zZ
	Bs = Bt
AR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(248 <= uint32((zY-56)&255)) {
		WY = zW
		aek = Bs
		goto ik
	}
	WX = zW + 1
	aoA = int32(*(*uint8)(unsafe.Add(a, uint32(WX))))
	zX = WX
	zZ = aoA
	Bt = base.F64_add(base.F64_add(base.F64_mul(Bs, float64(8)), base.F64_convert_i32_u(zY)), float64(-48))
	zW = zX
	zY = zZ
	Bs = Bt
	goto AR
il:
	*(*int32)(unsafe.Add(a, uint32(WV))) = WY
	goto im
ia:
	Ac = fr
	acz = ug
	Ad = 282
	Ae = fs
	Af = ft
	goto cs
cy:
	abU = uh + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = abU
	z8 = abU
	goto cz
ib:
	aoI = int32(*(*uint8)(unsafe.Add(a, uint32(pq+1))))
	if aoI == 10 {
		z8 = uh
		goto cz
	}
	goto cy
h7:
	base.MemoryCopy(m, ab8, abY, lw)
	goto h8
h3:
	acq = 0
	*(*int32)(unsafe.Add(a, uint32(ef)+56)) = acq
	*(*int32)(unsafe.Add(a, uint32(ef)+40)) = acq
	aoM = *(*int32)(unsafe.Add(a, _consts[2]))
	aoN = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = c - 1
	aoO = m.T0[acp].(func(*base.Module, int32, int32, int32, int32) int32)(m, ef+40, ef+56, aoM+ht, aoN-ht)
	a = m.M
	c = m.StepsLeft
	aoP = m.ExcPending
	if aoP != 0 {
		goto c
	}
	aoQ = *(*int32)(unsafe.Add(a, uint32(ef)+40))
	ps = *(*int32)(unsafe.Add(a, uint32(ef)+56))
	m.StepsLeft = c - 1
	pt = Fn4609(m, ps&-8+24)
	a = m.M
	c = m.StepsLeft
	aoR = m.ExcPending
	if aoR != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pt)+12)) = ps
	*(*int32)(unsafe.Add(a, uint32(pt)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(pt))) = 94489280513
	acr = pt + 16
	if ps != 0 {
		goto AS
	}
AT:
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(eo))) = pt
	aoS = 0
	*(*uint8)(unsafe.Add(a, uint32(ps+acr))) = uint8(aoS)
	aoT = *(*int32)(unsafe.Add(a, uint32(ef)+40))
	m.StepsLeft = c - 1
	Fn4610(m, aoT)
	a = m.M
	c = m.StepsLeft
	aoU = m.ExcPending
	if aoU != 0 {
		goto c
	}
	c9 = eo
	cX = iE
	cY = iG
	cZ = ef
	c0 = iF
	goto v
AS:
	base.MemoryCopy(m, acr, aoQ, ps)
	goto AT
h4:
	aoX = int32(*(*uint8)(unsafe.Add(a, uint32(acs))))
	aoY = *(*int32)(unsafe.Add(a, uint32(aoX<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(eo))) = aoY
	c9 = eo
	cX = iE
	cY = iG
	cZ = ef
	c0 = iF
	goto v
h5:
	base.MemoryCopy(m, act, acs, lx)
	goto h6
hS:
	ao5 = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if ao5 == 95 {
		goto AU
	}
	acJ = 1
	uq = f8 - acJ
	Ai = 0
	ur = eK + acJ
	if base.B2i32(ur&3 == Ai)|base.B2i32(uq == Ai) != 0 {
		j1 = ur
		j2 = uq
		pv = base.B2i32(uq != Ai)
		goto aW
	}
	ao6 = int32(*(*uint8)(unsafe.Add(a, uint32(ur))))
	if ao6 == 95 {
		ly = ur
		lz = uq
		goto av
	}
	acK = 2
	us = f8 - acK
	Aj = 0
	ut = eK + acK
	if base.B2i32(ut&3 == Aj)|base.B2i32(us == Aj) != 0 {
		j1 = ut
		j2 = us
		pv = base.B2i32(us != Aj)
		goto aW
	}
	ao7 = int32(*(*uint8)(unsafe.Add(a, uint32(ut))))
	if ao7 == 95 {
		ly = ut
		lz = us
		goto av
	}
	Ak = 3
	uu = f8 - Ak
	Al = 0
	uv = eK + Ak
	if base.B2i32(uv&Ak == Al)|base.B2i32(uu == Al) != 0 {
		j1 = uv
		j2 = uu
		pv = base.B2i32(uu != Al)
		goto aW
	}
	ao8 = int32(*(*uint8)(unsafe.Add(a, uint32(uv))))
	if ao8 == 95 {
		ly = uv
		lz = uu
		goto av
	}
	acL = 4
	acM = f8 - acL
	j1 = eK + acL
	j2 = acM
	pv = base.B2i32(acM != 0)
	goto aW
AU:
	ly = eK
	lz = f8
	goto av
hT:
	uw = j1
	Am = j2
AV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apa = *(*int32)(unsafe.Add(a, uint32(uw)))
	acN = apa ^ 1600085855
	acO = -2139062144
	if (16843008-acN|acN)&acO != acO {
		ly = uw
		lz = Am
		goto av
	}
	acP = 4
	acQ = uw + acP
	An = Am - acP
	if 3 < uint32(An) {
		uw = acQ
		Am = An
		goto AV
	}
	acR = acQ
	Ao = An
	goto hU
hW:
	uy = ux
	goto hX
hY:
	m.StepsLeft = c - 1
	Ap = Fn4620(m, eK, f8)
	a = m.M
	c = m.StepsLeft
	apc = m.ExcPending
	if apc != 0 {
		goto c
	}
	acV = f7 + 56
	Aq = Ap
	pw = Ap
AW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(Aq))))
	if Ar != 95 {
		goto AX
	}
	apd = *(*int32)(unsafe.Add(a, uint32(acV)))
	*(*int32)(unsafe.Add(a, uint32(acV))) = apd - 1
	acW = pw
AY:
	Aq = Aq + 1
	pw = acW
	goto AW
AZ:
	gA = Ap
	goto hZ
A0:
	ape = 0
	*(*uint8)(unsafe.Add(a, uint32(pw))) = uint8(ape)
	goto AZ
AX:
	if Ar == 0 {
		goto A0
	}
	*(*uint8)(unsafe.Add(a, uint32(pw))) = uint8(Ar)
	acW = pw + 1
	goto AY
hn:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	if uint32(acY) <= 9 {
		goto A1
	}
	As = f7 + 40
	m.StepsLeft = c - 1
	apl = Fn6128(m, gA, As, 0)
	a = m.M
	c = m.StepsLeft
	apm = m.ExcPending
	if apm != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = apl
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = 4
	apn = *(*int32)(unsafe.Add(a, _consts[13]))
	if apn != 68 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	if Ah == 48 {
		goto A2
	}
	m.StepsLeft = c - 1
	aqq = Fn92(m, gA, f7+40)
	a = m.M
	c = m.StepsLeft
	app = m.ExcPending
	if app != 0 {
		goto c
	}
	aeo = aqq
A3:
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(gz))) = aeo
	Ax = 261
A4:
	if uy == 0 {
		c9 = gz
		cX = un
		cY = Ax
		cZ = f7
		c0 = uo
		goto v
	}
	m.StepsLeft = c - 1
	Fn4610(m, gA)
	a = m.M
	c = m.StepsLeft
	apq = m.ExcPending
	if apq != 0 {
		goto c
	}
	c9 = gz
	cX = un
	cY = Ax
	cZ = f7
	c0 = uo
	goto v
cp:
	acY = acX
	goto hn
A5:
	*(*int32)(unsafe.Add(a, uint32(f7)+56)) = lA
	acY = lA
	goto hn
h1:
	apg = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	Fn2776(m, apg, 8465846, 0)
	a = m.M
	c = m.StepsLeft
	aph = m.ExcPending
	if aph != 0 {
		goto c
	}
	if un == 0 {
		goto A5
	}
	if uy != 0 {
		goto A6
	}
A7:
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = 0
	eL = f7
	eM = uo
	goto E
A6:
	m.StepsLeft = c - 1
	Fn4610(m, gA)
	a = m.M
	c = m.StepsLeft
	api = m.ExcPending
	if api != 0 {
		goto c
	}
	goto A7
ho:
	Ax = 260
	goto A4
A1:
	if Ah == 48 {
		goto A8
	}
	acZ = 10
A9:
	m.StepsLeft = c - 1
	apj = Fn6128(m, gA, f7+40, acZ)
	a = m.M
	c = m.StepsLeft
	apk = m.ExcPending
	if apk != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(gz))) = apj
	goto ho
A8:
	acZ = 8
	goto A9
A2:
	aem = float64(0)
	ac0 = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	if ac0 != 0 {
		goto Ba
	}
	ac2 = gA
	aen = aem
Bb:
	if As != 0 {
		goto Bc
	}
Bd:
	aeo = aen
	goto A3
Ba:
	Au = gA
	Aw = ac0
	Bv = aem
	At = Au
	Av = Aw
	Bu = Bv
Be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(248 <= uint32((Av-56)&255)) {
		ac2 = At
		aen = Bu
		goto Bb
	}
	ac1 = At + 1
	apo = int32(*(*uint8)(unsafe.Add(a, uint32(ac1))))
	Au = ac1
	Aw = apo
	Bv = base.F64_add(base.F64_add(base.F64_mul(Bu, float64(8)), base.F64_convert_i32_u(Av)), float64(-48))
	At = Au
	Av = Aw
	Bu = Bv
	goto Be
Bc:
	*(*int32)(unsafe.Add(a, uint32(As))) = ac2
	goto Bd
Bf:
	*(*int32)(unsafe.Add(a, uint32(iH)+56)) = ep
	uA = 0
	if base.B2i32(f9&3 == uA)|base.B2i32(ep == uA) == uA {
		goto Bg
	}
	j4 = f9
	j5 = ep
	px = base.B2i32(ep != uA)
bo:
	if px == 0 {
		goto hp
	}
	apv = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	if base.B2i32(95 == apv)|base.B2i32(uint32(j5) < 4) == 0 {
		goto Bh
	}
	adg = j4
	AH = j5
Bi:
	if AH == 0 {
		goto hp
	}
	lB = adg
	lC = AH
aS:
	uI = lB
	adh = lC
Bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apx = int32(*(*uint8)(unsafe.Add(a, uint32(uI))))
	if 95 == apx {
		goto Bk
	}
	adi = 1
	adj = adh - adi
	if adj != 0 {
		uI = uI + adi
		adh = adj
		goto Bj
	}
hp:
	AI = 0
Bl:
	if AI != 0 {
		goto Bm
	}
	uJ = ep
	gB = f9
Bn:
	if 8 <= uint32(uJ) {
		goto Bo
	}
	if uJ != 0 {
		goto hq
	}
	adq = 0
Bp:
	*(*int32)(unsafe.Add(a, uint32(j3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(j3))) = adq
	AP = 260
Bq:
	if AI == 0 {
		c9 = j3
		cX = Ay
		cY = AP
		cZ = iH
		c0 = AA
		goto v
	}
	m.StepsLeft = c - 1
	Fn4610(m, gB)
	a = m.M
	c = m.StepsLeft
	apH = m.ExcPending
	if apH != 0 {
		goto c
	}
	c9 = j3
	cX = Ay
	cY = AP
	cZ = iH
	c0 = AA
	goto v
cm:
	goto Bf
hR:
	f9 = Az
	goto cm
Bg:
	apr = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if apr == 95 {
		goto Br
	}
	ac8 = 1
	uB = ep - ac8
	AB = 0
	uC = f9 + ac8
	if base.B2i32(uC&3 == AB)|base.B2i32(uB == AB) != 0 {
		j4 = uC
		j5 = uB
		px = base.B2i32(uB != AB)
		goto bo
	}
	aps = int32(*(*uint8)(unsafe.Add(a, uint32(uC))))
	if aps == 95 {
		lB = uC
		lC = uB
		goto aS
	}
	ac9 = 2
	uD = ep - ac9
	AC = 0
	uE = f9 + ac9
	if base.B2i32(uE&3 == AC)|base.B2i32(uD == AC) != 0 {
		j4 = uE
		j5 = uD
		px = base.B2i32(uD != AC)
		goto bo
	}
	apt = int32(*(*uint8)(unsafe.Add(a, uint32(uE))))
	if apt == 95 {
		lB = uE
		lC = uD
		goto aS
	}
	AD = 3
	uF = ep - AD
	AE = 0
	uG = f9 + AD
	if base.B2i32(uG&AD == AE)|base.B2i32(uF == AE) != 0 {
		j4 = uG
		j5 = uF
		px = base.B2i32(uF != AE)
		goto bo
	}
	apu = int32(*(*uint8)(unsafe.Add(a, uint32(uG))))
	if apu == 95 {
		lB = uG
		lC = uF
		goto aS
	}
	ada = 4
	adb = ep - ada
	j4 = f9 + ada
	j5 = adb
	px = base.B2i32(adb != 0)
	goto bo
Br:
	lB = f9
	lC = ep
	goto aS
Bh:
	uH = j4
	AF = j5
Bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apw = *(*int32)(unsafe.Add(a, uint32(uH)))
	adc = apw ^ 1600085855
	add = -2139062144
	if (16843008-adc|adc)&add != add {
		lB = uH
		lC = AF
		goto aS
	}
	ade = 4
	adf = uH + ade
	AG = AF - ade
	if 3 < uint32(AG) {
		uH = adf
		AF = AG
		goto Bs
	}
	adg = adf
	AH = AG
	goto Bi
Bk:
	AI = uI
	goto Bl
Bm:
	m.StepsLeft = c - 1
	AJ = Fn4620(m, f9, ep)
	a = m.M
	c = m.StepsLeft
	apy = m.ExcPending
	if apy != 0 {
		goto c
	}
	adk = iH + 56
	AK = AJ
	py = AJ
Bt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(AK))))
	if AL != 95 {
		goto Bu
	}
	apz = *(*int32)(unsafe.Add(a, uint32(adk)))
	*(*int32)(unsafe.Add(a, uint32(adk))) = apz - 1
	adl = py
Bv:
	AK = AK + 1
	py = adl
	goto Bt
Bw:
	apB = *(*int32)(unsafe.Add(a, uint32(iH)+56))
	uJ = apB
	gB = AJ
	goto Bn
Bx:
	apA = 0
	*(*uint8)(unsafe.Add(a, uint32(py))) = uint8(apA)
	goto Bw
Bu:
	if AL == 0 {
		goto Bx
	}
	*(*uint8)(unsafe.Add(a, uint32(py))) = uint8(AL)
	adl = py + 1
	goto Bv
hq:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	m.StepsLeft = c - 1
	apF = Fn6128(m, gB, iH+40, 16)
	a = m.M
	c = m.StepsLeft
	apG = m.ExcPending
	if apG != 0 {
		goto c
	}
	adq = apF
	goto Bp
hr:
	adm = iH + 40
	apD = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if apD != 48 {
		AM = gB
		goto hs
	}
	apE = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+1)))
	if apE|32 != 120 {
		AM = gB
		goto hs
	}
	AM = gB + 2
hs:
	adn = gB
	AN = AM
	Bw = aep
By:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(AN))))
	if lD == 0 {
		goto ht
	}
	ado = lD - 48
	if uint32(ado&255) < 10 {
		AO = ado
		goto hu
	}
	if uint32((lD-65)&255) <= 5 {
		goto Bz
	}
	if 5 < uint32((lD-97)&255) {
		goto ht
	}
	AO = lD - 87
hu:
	adp = AN + 1
	adn = adp
	AN = adp
	Bw = base.F64_add(base.F64_mul(Bw, float64(16)), base.F64_convert_i32_u(AO&255))
	goto By
Bo:
	if uJ != 8 {
		goto hr
	}
	apC = int32(*(*int8)(unsafe.Add(a, uint32(gB))))
	if 56 <= apC {
		goto hr
	}
	goto hq
BA:
	if adm != 0 {
		goto BB
	}
BC:
	*(*int32)(unsafe.Add(a, uint32(j3)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(j3))) = Bw
	AP = 261
	goto Bq
ht:
	goto BA
Bz:
	AO = lD - 55
	goto hu
BB:
	*(*int32)(unsafe.Add(a, uint32(adm))) = adn
	goto BC
BD:
	*(*int32)(unsafe.Add(a, uint32(hu)+56)) = eq
	uN = 0
	if base.B2i32(ga&3 == uN)|base.B2i32(eq == uN) == uN {
		goto BE
	}
	j6 = ga
	j7 = eq
	pz = base.B2i32(eq != uN)
bp:
	if pz == 0 {
		goto hv
	}
	apM = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	if base.B2i32(95 == apM)|base.B2i32(uint32(j7) < 4) == 0 {
		goto BF
	}
	adE = j6
	AX = j7
BG:
	if AX == 0 {
		goto hv
	}
	lE = adE
	lF = AX
aT:
	uV = lE
	adF = lF
BH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apO = int32(*(*uint8)(unsafe.Add(a, uint32(uV))))
	if 95 == apO {
		goto BI
	}
	adG = 1
	adH = adF - adG
	if adH != 0 {
		uV = uV + adG
		adF = adH
		goto BH
	}
hv:
	uW = 0
BJ:
	if uW != 0 {
		goto BK
	}
	A1 = eq
	hv = ga
BL:
	if uint32(A1) <= 31 {
		goto BM
	}
	adM = hu + 40
	apV = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if apV != 48 {
		A2 = hv
		goto hw
	}
	apW = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+1)))
	if apW|32 != 98 {
		A2 = hv
		goto hw
	}
	A2 = hv + 2
hw:
	adN = hv
	A3 = A2
	vr = aeq
BN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	adO = int32(*(*uint8)(unsafe.Add(a, uint32(A3))))
	if adO&254 == 48 {
		goto BO
	}
	if adM != 0 {
		goto BP
	}
BQ:
	*(*int32)(unsafe.Add(a, uint32(iI)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(iI))) = vr
	adQ = 261
	if uW == 0 {
		c9 = iI
		cX = uK
		cY = adQ
		cZ = hu
		c0 = uL
		goto v
	}
	adR = adQ
BR:
	m.StepsLeft = c - 1
	Fn4610(m, hv)
	a = m.M
	c = m.StepsLeft
	apX = m.ExcPending
	if apX != 0 {
		goto c
	}
	c9 = iI
	cX = uK
	cY = adR
	cZ = hu
	c0 = uL
	goto v
ck:
	goto BD
hP:
	ga = AQ
	goto ck
BE:
	apI = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if apI == 95 {
		goto BS
	}
	adw = 1
	uO = eq - adw
	AR = 0
	uP = ga + adw
	if base.B2i32(uP&3 == AR)|base.B2i32(uO == AR) != 0 {
		j6 = uP
		j7 = uO
		pz = base.B2i32(uO != AR)
		goto bp
	}
	apJ = int32(*(*uint8)(unsafe.Add(a, uint32(uP))))
	if apJ == 95 {
		lE = uP
		lF = uO
		goto aT
	}
	adx = 2
	uQ = eq - adx
	AS = 0
	uR = ga + adx
	if base.B2i32(uR&3 == AS)|base.B2i32(uQ == AS) != 0 {
		j6 = uR
		j7 = uQ
		pz = base.B2i32(uQ != AS)
		goto bp
	}
	apK = int32(*(*uint8)(unsafe.Add(a, uint32(uR))))
	if apK == 95 {
		lE = uR
		lF = uQ
		goto aT
	}
	AT = 3
	uS = eq - AT
	AU = 0
	uT = ga + AT
	if base.B2i32(uT&AT == AU)|base.B2i32(uS == AU) != 0 {
		j6 = uT
		j7 = uS
		pz = base.B2i32(uS != AU)
		goto bp
	}
	apL = int32(*(*uint8)(unsafe.Add(a, uint32(uT))))
	if apL == 95 {
		lE = uT
		lF = uS
		goto aT
	}
	ady = 4
	adz = eq - ady
	j6 = ga + ady
	j7 = adz
	pz = base.B2i32(adz != 0)
	goto bp
BS:
	lE = ga
	lF = eq
	goto aT
BF:
	uU = j6
	AV = j7
BT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apN = *(*int32)(unsafe.Add(a, uint32(uU)))
	adA = apN ^ 1600085855
	adB = -2139062144
	if (16843008-adA|adA)&adB != adB {
		lE = uU
		lF = AV
		goto aT
	}
	adC = 4
	adD = uU + adC
	AW = AV - adC
	if 3 < uint32(AW) {
		uU = adD
		AV = AW
		goto BT
	}
	adE = adD
	AX = AW
	goto BG
BI:
	uW = uV
	goto BJ
BK:
	m.StepsLeft = c - 1
	AY = Fn4620(m, ga, eq)
	a = m.M
	c = m.StepsLeft
	apP = m.ExcPending
	if apP != 0 {
		goto c
	}
	adI = hu + 56
	AZ = AY
	pA = AY
BU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(AZ))))
	if A0 != 95 {
		goto BV
	}
	apQ = *(*int32)(unsafe.Add(a, uint32(adI)))
	*(*int32)(unsafe.Add(a, uint32(adI))) = apQ - 1
	adJ = pA
BW:
	AZ = AZ + 1
	pA = adJ
	goto BU
BX:
	apS = *(*int32)(unsafe.Add(a, uint32(hu)+56))
	A1 = apS
	hv = AY
	goto BL
BY:
	apR = 0
	*(*uint8)(unsafe.Add(a, uint32(pA))) = uint8(apR)
	goto BX
BV:
	if A0 == 0 {
		goto BY
	}
	*(*uint8)(unsafe.Add(a, uint32(pA))) = uint8(A0)
	adJ = pA + 1
	goto BW
BM:
	if A1 != 0 {
		goto BZ
	}
	adK = 0
B0:
	*(*int32)(unsafe.Add(a, uint32(iI)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(iI))) = adK
	adL = 260
	if uW != 0 {
		adR = adL
		goto BR
	}
	c9 = iI
	cX = uK
	cY = adL
	cZ = hu
	c0 = uL
	goto v
BZ:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	m.StepsLeft = c - 1
	apT = Fn6128(m, hv, hu+40, 2)
	a = m.M
	c = m.StepsLeft
	apU = m.ExcPending
	if apU != 0 {
		goto c
	}
	adK = apT
	goto B0
BO:
	adP = A3 + 1
	adN = adP
	A3 = adP
	vr = base.F64_add(base.F64_add(base.F64_add(vr, vr), base.F64_convert_i32_u(adO)), float64(-48))
	goto BN
BP:
	*(*int32)(unsafe.Add(a, uint32(adM))) = adN
	goto BQ
ch:
	*(*int32)(unsafe.Add(a, _consts[5])) = A5
	uX = F
	pG = g
	uY = hw
	uZ = U
	u0 = dy
	pH = d
	u1 = p
	u2 = cT
	u3 = T
	u4 = s
	u5 = q
	pI = f
	u6 = c1
	u7 = dp
	u8 = dg
	vs = do
	goto aV
B1:
	*(*int32)(unsafe.Add(a, _consts[1])) = pF
	goto ch
ci:
	goto B1
hL:
	switch adW - 10 {
	case 0, 3:
		goto ci
	default:
		goto hM
	}
hJ:
	if uint32(bW) <= uint32(gC) {
		gb = gC
		goto ad
	}
	ad6 = gb + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = ad6
	gb = ad6
	goto ad
hI:
	ad5 = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	Ba = base.I32_extend8_s(ad5)
	if base.B2i32(Ba < 0)|base.B2i32(uint32((ad5&-33-65)&255) < 26)|base.B2i32(Ba == 95) != 0 {
		goto aU
	}
	if Ba&255 != 123 {
		gb = gC
		goto ad
	}
	goto aU
hH:
	ad2 = gC - b
	*(*int32)(unsafe.Add(a, _consts[5])) = ad2
	if ad1 != 34 {
		goto B2
	}
	ad3 = -2
B3:
	m.StepsLeft = c - 1
	ap9 = Fn376(m, F, b+base.B2i32(ad1 != 34)+1, ad3+ad2, 34)
	a = m.M
	c = m.StepsLeft
	aqa = m.ExcPending
	if aqa != 0 {
		goto c
	}
	if ap9 == 0 {
		goto B4
	}
	if g != 0 {
		goto B5
	}
	ad4 = 269
B6:
	ai = ad4
	ak = d
	am = f
	goto f
B2:
	ad3 = -3
	goto B3
B4:
	c9 = F
	cX = g
	cY = 269
	cZ = d
	c0 = f
	goto v
B5:
	ad4 = 412
	goto B6
hE:
	aqj = int32(*(*uint8)(unsafe.Add(a, uint32(pK))))
	switch aqj - 10 {
	case 0:
		goto hx
	default:
		Bd = vo
	case 3:
		goto B7
	}
hy:
	pK = pK + 1
	vo = Bd
	goto hD
hx:
	aee = vo + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = aee
	Bd = aee
	goto hy
B7:
	aqk = int32(*(*uint8)(unsafe.Add(a, uint32(pK+1))))
	if aqk == 10 {
		Bd = vo
		goto hy
	}
	goto hx
hF:
	aql = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	m.T0[aef].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, 397, f, b, aed, aql)
	a = m.M
	c = m.StepsLeft
	aqm = m.ExcPending
	if aqm != 0 {
		goto c
	}
	goto cc
	goto cc
}
func Fn3562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, r, ai, H, aj, I, f, ak, al, am, g, an, h, ao, ap, j int32
	var aq, d, J, ar, as, k, l, at, au, s, av, K, t, u, v, L int32
	var N, O, w, P, x, aw, y, z, Q, ax, R, A, S, n, o, ay int32
	var T, az, aA, U, B, V, C, p, aB, aC, aD, W, X, aE, aF, aG int32
	var aH, aI, aJ, c, aK, aL, aM, i, Y, aN, aO, e, Z, aa, ab, aP int32
	var D, ac, aQ, q, aR, ad, aS, E, F, aT, ae, aU, aV, G, aW, af int32
	var aX, ag, aY, aZ, a0 int32
	var a1, a2 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch ai - 8 {
	case 0:
		I = r
		goto f
	default:
	case 2:
		goto n
	}
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 1
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if aW == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = aX - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4336(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a0 + 28
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = Y - 1
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if ae&65280 == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aU + 1
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z&65280 == 0 {
		q = e
		goto h
	}
	if Z&255 == 10 {
		goto q
	}
	D = e
r:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
	q = D
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(ad))) = a2
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	c = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, aG, 3, g, l0+aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+aL {
		e = c
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aM != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y != 1 {
		goto p
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(c))) = a1
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	goto a
i:
	X = W + f
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aE != 0 {
		e = X
		goto b
	}
	goto c
f:
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = al + am
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak != an {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= h {
		W = h
		goto i
	}
	if 0 < h {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if j == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if h != -1 {
		goto t
	}
	y = j
u:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z+(Q|ax)<<2)))
	if R == -1 {
		goto j
	}
	A = R + z
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S == d {
		C = A
		goto k
	}
	n = A
	o = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(ay != Q) != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != az {
		goto l
	}
	m.StepsLeft = b - 1
	aA = Fn6131(m, o+16, d+16, T)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		C = n
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto j
	}
	B = U + z
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V != d {
		n = B
		o = V
		goto v
	}
	C = B
k:
	p = C
w:
	if p == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC - p - 2
	e = p
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if aj != 8 {
		goto o
	}
	I = H + 8
	goto f
s:
	if h&2 == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	W = ap
	goto i
t:
	J = -2 - h
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(ar*24) <= uint32(J) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = as + J
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == d {
		e = k
		goto b
	}
	if l == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at != au {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != av {
		goto d
	}
	K = 16
	t = 0
	if s == t {
		x = t
		goto m
	}
	u = l + K
	v = d + K
	L = s
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if N == O {
		goto y
	}
	x = N - O
m:
	if x == 0 {
		e = k
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	y = aw
	goto u
y:
	w = 1
	P = L - w
	if P != 0 {
		u = u + w
		v = v + w
		L = P
		goto x
	}
	x = t
	goto m
j:
	p = 0
	goto w
e:
	m.StepsLeft = b
	return 0
q:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aa + 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aP == 0 {
		q = ab
		goto h
	}
	D = ab
	goto r
}
