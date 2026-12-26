package p1

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p0"
	"unsafe"
)

func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var jW, aeM, ze, aeN, qw, gl, zf, mp, zg, zh, zi, jX, zj, zk, qx, qy int32
	var iC, mq, jY, qz, ga, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv int32
	var zw, zx, zy, zz, zA, zB, zC, zD, zE, zF, aeO, zG, aeP, aeQ, aeR, S int32
	var ae, O, e, A, l, b, t, B, Z, aa, ab, Q, K, j, o, k int32
	var i, n, T, U, zH, V, p, q, s, h, I, J, r, aO, dm, mr int32
	var aeS, aeT, aeU, ms, zI, zJ, aeV, mt, zK, aeW, zL, zM, zN, aeX, aeY, aeZ int32
	var ae0, ae1, qA, ae2, ae3, zO, zP, ae4, ae5, zQ, zR, ae6, qB, hz, ae7, ae8 int32
	var ae9, afa, afb, mu, afc, zS, afd, afe, aff, afg, afh, qC, afi, afj, zT, afk int32
	var afl, afm, afn, afo, zU, qD, zV, zW, qE, qF, afp, zX, gm, bz, zY, dn int32
	var afq, jZ, afr, afs, zZ, aft, afu, qG, z0, afv, z1, afw, z2, afx, fG, z3 int32
	var afy, z4, z5, afz, z6, z7, gn, z8, z9, afA, Aa, afB, afC, afD, afE, eQ int32
	var Ab, Ac, afF, afG, afH, afI, Ad, afJ, hA, qH, Ae, afK, afL, Af, Ag, mv int32
	var afM, afN, Ah, afO, qI, afP, Ai, afQ, afR, Aj, Ak, qJ, j0, Al, j1, qK int32
	var Am, mw, qL, mx, my, An, afS, Ao, afT, Ap, afU, afV, Aq, j2, afW, mz int32
	var Ar, afX, afY, As, afZ, af0, bd, af1, At, af2, af3, Au, qM, Av, eR, af4 int32
	var j3, af5, af6, Aw, af7, af8, qN, Ax, af9, Ay, aga, Az, AA, agb, iD, j4 int32
	var AB, hB, AC, agc, agd, age, AD, eS, agf, agg, mA, agh, agi, agj, AE, agk int32
	var qO, AF, agl, AG, agm, AH, agn, AI, hC, ago, agp, agq, qP, mB, AJ, AK int32
	var agr, ags, agt, agu, agv, AL, agw, agx, agy, agz, bl, agA, AM, agB, agC, AN int32
	var AO, eT, agD, agE, mC, agF, agG, agH, AP, agI, qQ, AQ, agJ, AR, agK, AS int32
	var AT, agL, eU, AU, eV, agM, agN, mD, agO, agP, agQ, AV, agR, qR, AW, agS int32
	var AX, agT, AY, agU, AZ, hD, agV, agW, agX, agY, agZ, A0, j5, A1, ag0, ag1 int32
	var ag2, ag3, ag4, A2, A3, A4, ag5, ag6, ag7, ag8, A5, mE, A6, ag9, aha, A7 int32
	var A8, A9, ahb, ahc, Ba, Bb, qS, ahd, ahe, Bc, Bd, Be, Bf, Bg, Bh, Bi int32
	var Bj, Bk, ahf, qT, Bl, Bm, ahg, cK, bm, eW, ba, eX, ahh, j6, ahi, ahj int32
	var Bn, ahk, ahl, qU, Bo, ahm, Bp, ahn, Bq, Br, aho, hE, iE, ahp, ahq, Bs int32
	var Bt, Bu, qV, Bv, qW, mF, qX, ahr, mG, mH, mI, ahs, aht, ahu, Bw, ahv int32
	var Bx, mJ, eY, By, qY, hF, qZ, mK, ahw, q0, q1, q2, Bz, BA, BB, BC int32
	var BD, q3, q4, q5, q6, BE, BF, BG, BH, BI, q7, mL, BJ, ahx, ahy, BK int32
	var BL, BM, BN, gp, q8, q9, mM, ahz, ra, rb, rc, BO, BP, BQ, BR, BS int32
	var rd, re, rf, rg, BT, BU, BV, BW, BX, rh, BY, ahA, ahB, BZ, B0, ahC int32
	var B1, B2, B3, ri, ahD, ahE, ahF, ahG, ahH, B4, j7, ahI, B5, ahJ, ahK, ahL int32
	var ahM, B6, rj, ahN, ahO, ahP, ahQ, B7, rk, ahR, ahS, ahT, ahU, B8, rl, ahV int32
	var ahW, ahX, B9, rm, ahY, fH, gq, do, ahZ, j8, ah0, ah1, Ca, ah2, ah3, rn int32
	var Cb, ah4, Cc, ah5, Cd, ah6, Ce, ah7, fI, gr, ah8, ah9, j9, aia, Cf, aib int32
	var Cg, ro, aic, aid, aie, mN, ka, dp, rp, mO, Ch, aif, aig, Ci, rq, kb int32
	var aih, hG, eZ, aii, kc, aij, aik, Cj, ail, aim, rr, Ck, ain, Cl, aio, Cm int32
	var aip, aiq, gs, fJ, air, ais, Cn, ait, Co, aiu, Cp, rs, aiv, aiw, aix, hH int32
	var Cq, aiy, aiz, aiA, aiB, aiC, aiD, by, mP, Cr, dq, aiE, kd, aiF, aiG, Cs int32
	var aiH, aiI, rt, Ct, aiJ, Cu, aiK, Cv, aiL, fK, Cw, aiM, Cx, Cy, aiN, Cz int32
	var CA, gt, CB, CC, CD, aiO, aiP, aiQ, aiR, CE, CF, aiS, aiT, aiU, aiV, aiW int32
	var CG, aiX, CH, aiY, aiZ, CI, ai0, iF, gu, ai1, ai2, ai3, CJ, fL, gv, dr int32
	var ai4, ke, ai5, ai6, CK, ai7, ai8, ru, CL, ai9, CM, aja, CN, ajb, CO, ajc int32
	var fM, fN, CP, ajd, CQ, CR, aje, CS, CT, gw, CU, CV, ajf, rv, CW, ajg int32
	var ajh, aji, ajj, mQ, ajk, ajl, ajm, ajn, CX, CY, ajo, CZ, bu, iG, C0, ds int32
	var ajp, kf, ajq, ajr, C1, ajs, ajt, rw, C2, aju, C3, ajv, C4, ajw, fO, C5 int32
	var ajx, C6, C7, ajy, C8, C9, gx, Da, Db, ajz, ajA, ajB, rx, ajC, ajD, ajE int32
	var ajF, ry, rz, rA, Dc, Dd, ajG, ajH, ajI, ajJ, ajK, De, Df, Dg, ajL, ajM int32
	var ajN, ajO, ajP, ajQ, Dh, ajR, ajS, iH, hI, ajT, ajU, Di, Dj, ajV, ajW, mR int32
	var iI, ajX, ajY, ajZ, Dk, Dl, aj0, aj1, aj2, Dm, cL, fP, aj3, aj4, Dn, aj5 int32
	var Do, iJ, aj6, aj7, Dp, Dq, aj8, aj9, aka, akb, akc, akd, ake, Dr, akf, akg int32
	var akh, aki, akj, Ds, akk, akl, akm, mS, akn, ako, rB, akp, akq, akr, aks, cF int32
	var rC, akt, bv, Dt, rD, dt, aku, akv, mT, akw, akx, Du, aky, akz, rE, Dv int32
	var akA, Dw, akB, Dx, Dy, akC, gy, hJ, mU, Dz, DA, be, cU, du, fQ, akD int32
	var akE, rF, fR, akF, DB, DC, akG, DD, akH, rG, rH, DE, akI, akJ, akK, DF int32
	var mV, DG, akL, akM, rI, kg, DH, akN, akO, akP, akQ, bA, akR, akS, akT, kh int32
	var mW, rJ, rK, akU, DI, DJ, rL, rM, gb, rN, dv, akV, akW, mX, akX, akY int32
	var DK, akZ, ak0, rO, DL, ak1, DM, ak2, DN, DO, ak3, mY, DP, ak4, ak5, ak6 int32
	var mZ, ki, ak7, DQ, DR, ak8, ak9, ala, alb, DS, DT, DU, alc, ald, ale, alf int32
	var alg, m0, alh, DV, DW, m1, ali, alj, alk, DX, DY, DZ, m2, m3, m4, all int32
	var alm, rP, aln, alo, D0, alp, rQ, alq, alr, m5, m6, kj, rR, als, kk, alt int32
	var rS, alu, D1, rT, D2, kl, D3, alv, alw, rU, rV, rW, alx, D4, m7, aly int32
	var D5, alz, D6, rX, alA, alB, D7, alC, alD, rY, alE, D8, D9, rZ, alF, alG int32
	var alH, r0, alI, alJ, alK, r1, bf, m8, Ea, Eb, alL, alM, Ec, Ed, alN, Ee int32
	var alO, alP, alQ, alR, Ef, m9, r2, alS, alT, alU, alV, Eg, alW, alX, alY, Eh int32
	var alZ, al0, al1, al2, Ei, na, r3, Ej, al3, al4, Ek, al5, al6, El, Em, r4 int32
	var al7, al8, al9, En, ama, Eo, amb, amc, amd, ame, Ep, km, amf, amg, nb, amh int32
	var Eq, Er, ami, Es, r5, amj, amk, aml, amm, amn, amo, amp, amq, amr, ams, amt int32
	var amu, nc, Et, nd, Eu, kn, amv, amw, r6, ne, Ev, nf, amx, amy, ng, amz int32
	var Ew, nh, amA, amB, ni, amC, Ex, Ey, amD, amE, Ez, r7, amF, amG, amH, amI int32
	var amJ, amK, r8, EA, r9, nj, amL, amM, sa, amN, amO, amP, e0, sb, amQ, amR int32
	var EB, amS, EC, amT, amU, sc, amV, ED, amW, amX, EE, EF, EG, amY, EH, EI int32
	var amZ, am0, EJ, am1, am2, am3, sd, am4, EK, am5, se, dw, EL, am6, EM, EN int32
	var am7, am8, sf, nk, am9, ana, EO, EP, EQ, anb, ER, ES, anc, and, ET, ane int32
	var anf, ang, EU, anh, ani, EV, anj, ank, EW, nl, sg, anl, anm, EX, EY, ann int32
	var ano, EZ, anp, anq, E0, anr, E1, ans, E2, ant, sh, anu, E3, anv, E4, anw int32
	var anx, E5, E6, E7, si, E8, anz, anA, anB, E9, anC, anD, Fa, sj, e1, aD int32
	var aB, Fb, bb, cG, e2, sk, ko, anE, Fc, anF, anG, Fd, kp, Fe, nm, sl int32
	var bB, anH, Ff, anI, anJ, Fg, Fh, dx, anK, anL, nn, anM, anN, anO, Fi, anP int32
	var sm, Fj, anQ, Fk, anR, Fl, anS, Fm, gz, anT, anU, Fn, Fo, Fp, bC, anV int32
	var no, Fq, anW, anX, Fr, Fs, dy, anY, anZ, np, an0, an1, an2, Ft, an3, sn int32
	var Fu, an4, Fv, an5, Fw, an6, Fx, gA, an7, an8, an9, aoa, Fy, Fz, bD, aob int32
	var nq, FA, aoc, aod, FB, FC, dz, aoe, aof, nr, aog, aoh, aoi, FD, aoj, so int32
	var FE, aok, FF, aol, FG, aom, FH, gB, aon, aoo, aop, FI, FJ, bE, aoq, ns int32
	var FK, aor, aos, FL, FM, dA, aot, aou, nt, aov, aow, aox, FN, aoy, sp, FO int32
	var aoz, FP, aoA, FQ, aoB, FR, gC, aoC, aoD, aoE, sq, bF, aoF, FS, aoG, aoH int32
	var FT, FU, dB, aoI, aoJ, nu, aoK, aoL, aoM, FV, aoN, sr, FW, aoO, FX, aoP int32
	var FY, aoQ, FZ, gD, aoR, aoS, F0, aoT, aoU, aoV, F1, F2, bG, aoW, nv, F3 int32
	var aoX, aoY, F4, F5, dC, aoZ, ao0, nw, ao1, ao2, ao3, F6, ao4, ss, F7, ao5 int32
	var F8, ao6, F9, ao7, Ga, gE, ao8, Gb, ao9, apa, apb, st, bH, apc, Gc, apd int32
	var ape, Gd, Ge, dD, apf, apg, nx, aph, api, apj, Gf, apk, su, Gg, apl, Gh int32
	var apm, Gi, apn, Gj, bI, Gk, Gl, Gm, apo, app, apq, apr, aZ, sv, Gn, bJ int32
	var aps, Go, apt, apu, Gp, ny, dE, Gq, apv, apw, nz, apx, Gr, apy, apz, Gs int32
	var Gt, apA, sw, Gu, apB, Gv, apC, Gw, Gx, apD, Gy, Gz, gF, hK, apE, apF int32
	var GA, GB, apG, apH, apI, bK, sx, GC, sy, iK, sz, dF, GD, apJ, kq, apK int32
	var apL, GE, apM, apN, sA, GF, apO, GG, apP, GH, GI, apQ, gG, hL, apR, apS int32
	var GJ, apT, hM, GK, sB, apU, GL, nA, sC, fS, gH, dG, apV, kr, apW, apX int32
	var GM, apY, apZ, sD, GN, ap0, GO, ap1, GP, ap2, GQ, ap3, hN, gI, ap4, ap5 int32
	var ap6, sE, GR, GS, ap7, GT, ap8, ap9, GU, aqa, sF, GV, bn, nB, GW, aqb int32
	var aqc, GX, GY, dH, aqd, ks, aqe, aqf, GZ, aqg, aqh, sG, G1, aqi, G2, aqj int32
	var G3, aqk, fT, G4, aql, G5, G6, aqm, G7, G8, gJ, G9, Ha, aqn, Hb, aqo int32
	var aqp, aqq, aqr, fU, Hc, aqs, aqt, aqu, aqv, aqw, Hd, aqx, iL, kt, aqy, aqz int32
	var aqA, sH, sI, aqB, ku, aqC, aqD, He, aqE, aqF, Hf, Hg, aqG, sJ, bL, aqH int32
	var Hh, aqI, aqJ, Hi, sK, e3, Hj, aqK, aqL, nC, aqM, Hk, aqN, aqO, Hl, Hm int32
	var aqP, sL, Hn, aqQ, Ho, aqR, Hp, Hq, aqS, Hr, Hs, gK, gL, aqT, aqU, aqV int32
	var sM, bM, aqW, Ht, aqX, aqY, Hu, Hv, e4, aqZ, aq0, nD, aq1, aq2, aq3, Hw int32
	var aq4, sN, Hx, aq5, Hy, aq6, Hz, aq7, HA, cM, sO, bN, aq8, HB, aq9, ara int32
	var HC, HD, e5, arb, arc, nE, ard, are, arf, HE, arg, sP, HF, arh, HG, ari int32
	var HH, arj, HI, cN, sQ, bO, ark, HJ, arl, arm, HK, HL, e6, arn, aro, nF int32
	var arp, arq, arr, HM, ars, sR, HN, art, HO, aru, HP, arv, HQ, gM, sS, bP int32
	var arw, HR, arx, ary, HS, HT, e7, arz, arA, nG, arB, arC, arD, HU, arE, sT int32
	var HV, arF, HW, arG, HX, arH, HY, gN, sU, bQ, arI, HZ, arJ, arK, H0, H1 int32
	var e8, arL, arM, nH, arN, arO, arP, H2, arQ, sV, H3, arR, H4, arS, H5, arT int32
	var H6, hO, arU, arV, sW, nI, arW, H7, arX, arY, H8, sX, H9, arZ, ar0, Ia int32
	var sY, nJ, ar1, Ib, ar2, ar3, Ic, Id, Ie, ar4, ar5, kv, ar6, ar7, sZ, nK int32
	var ar8, If, ar9, asa, Ig, s0, Ih, asb, asc, Ii, s1, nL, asd, Ij, ase, asf int32
	var Ik, Il, Im, asg, ash, kw, asi, asj, s2, nM, ask, In, asl, asm, Io, s3 int32
	var Ip, asn, aso, Iq, s4, Ir, bo, nN, Is, asp, asq, It, Iu, dI, asr, kx int32
	var ass, ast, Iv, asu, asv, s5, Iw, asw, Ix, asx, Iy, asy, fV, Iz, asz, IA int32
	var IB, asA, IC, ID, gO, IE, IF, asB, IG, asC, asD, asE, asF, fW, IH, asG int32
	var asH, asI, asJ, asK, II, asL, iM, IJ, asM, s6, asN, IK, asO, asP, IL, s7 int32
	var ky, asQ, IM, asR, asS, IN, s8, IO, asT, asU, asV, s9, nO, asW, IP, asX int32
	var asY, IQ, ta, tb, nP, asZ, IR, as0, as1, IS, tc, td, nQ, as2, IT, as3 int32
	var as4, IU, IV, te, nR, as5, IW, as6, as7, IX, IY, tf, nS, as8, IZ, as9 int32
	var ata, I0, atb, atc, atd, I1, tg, nT, ate, I2, atf, atg, I3, ath, ati, atj int32
	var I4, th, nU, atk, I5, atl, atm, I6, atn, ato, atp, I7, ti, nV, atq, I8 int32
	var atr, ats, I9, att, atu, atv, Ja, tj, nW, atw, Jb, atx, aty, Jc, atz, atA int32
	var atB, Jd, tk, nX, atC, Je, atD, atE, Jf, atF, atG, atH, Jg, gP, Jh, Ji int32
	var bR, atI, nY, Jj, atJ, atK, Jk, Jl, dJ, atL, atM, nZ, atN, atO, atP, Jm int32
	var atQ, tl, Jn, atR, Jo, atS, Jp, atT, Jq, gQ, Jr, atU, Js, atV, atW, atX int32
	var Jt, Ju, bS, atY, n0, Jv, atZ, at0, Jw, Jx, dK, at1, at2, n1, at3, at4 int32
	var at5, Jy, at6, tm, Jz, at7, JA, at8, JB, at9, JC, gR, aua, aub, auc, tn int32
	var bT, aud, JD, aue, auf, JE, JF, dL, aug, auh, n2, aui, auj, auk, JG, aul int32
	var to, JH, aum, JI, aun, JJ, auo, JK, e9, tp, bU, aup, JL, auq, aur, JM int32
	var JN, dM, aus, aut, n3, auu, auv, auw, JO, aux, tq, JP, auy, JQ, auz, JR int32
	var auA, JS, gS, tr, JT, ts, bV, auB, JU, auC, auD, JV, JW, dN, auE, auF int32
	var n4, auG, auH, auI, JX, auJ, tt, JY, auK, JZ, auL, J0, auM, J1, gT, auN int32
	var auO, J2, tu, auP, aE, aJ, aP, J3, dO, auQ, tv, aK, a1, tw, kz, auR int32
	var J4, auS, auT, J5, J6, kA, J7, iN, J8, tx, cV, auU, J9, auV, auW, Ka int32
	var dP, auX, kB, auY, auZ, Kb, au0, au1, ty, Kc, au2, Kd, au3, Ke, Kf, au4 int32
	var gU, hP, au5, au6, Kg, Kh, tz, Ki, bW, au7, Kj, au8, au9, Kk, Kl, ava int32
	var avb, n5, dQ, Km, avc, avd, n6, ave, Kn, avf, avg, Ko, Kp, avh, tA, Kq int32
	var avi, Kr, avj, Ks, Kt, avk, Ku, Kv, gV, hQ, avl, avm, Kw, Kx, avn, avo int32
	var avp, bX, tB, Ky, tC, iO, tD, dR, Kz, avq, kC, avr, avs, KA, avt, avu int32
	var tE, KB, avv, KC, avw, KD, KE, avx, gW, hR, avy, avz, KF, avA, hS, KG int32
	var tF, avB, KH, n7, tG, fX, gX, dS, avC, kD, avD, avE, KI, avF, avG, tH int32
	var KJ, avH, KK, avI, KL, avJ, KM, avK, hT, gY, avL, avM, avN, tI, KN, KO int32
	var avO, KP, avP, avQ, KQ, avR, tJ, bg, KR, n8, KS, avS, avT, KT, KU, dT int32
	var avU, kE, avV, avW, KV, avX, avY, tK, KW, avZ, KX, av0, KY, av1, fY, KZ int32
	var av2, K0, K1, av3, K2, K3, gZ, K4, K5, av4, K6, av5, av6, av7, av8, fZ int32
	var K7, av9, awa, awb, awc, awd, K8, awe, iP, iQ, awf, awg, awh, tL, n9, awi int32
	var iR, awj, awk, K9, awl, awm, La, Lb, Lc, awn, awo, Ld, Le, tM, Lf, awp int32
	var awq, Lg, tN, cO, awr, Lh, aws, awt, Li, fa, awu, kF, awv, aww, Lj, awx int32
	var awy, tO, Lk, awz, Ll, awA, Lm, Ln, awB, gc, gd, oa, awC, awD, awE, kG int32
	var Lo, Lp, Lq, ge, tP, cW, awF, Lr, awG, awH, Ls, fb, awI, kH, awJ, awK int32
	var Lt, awL, awM, tQ, Lu, awN, Lv, awO, Lw, Lx, awP, cP, iS, f0, Ly, Lz int32
	var tR, tS, cX, awQ, LA, awR, awS, LB, fc, awT, kI, awU, awV, LC, awW, awX int32
	var tT, LD, awY, LE, awZ, LF, LG, aw0, iT, g0, ob, LH, tU, cY, aw1, LI int32
	var aw2, aw3, LJ, fd, aw4, kJ, aw5, aw6, LK, aw7, aw8, tV, LL, aw9, LM, axa int32
	var LN, LO, axb, iU, iV, LP, LQ, axc, axd, LR, LS, tW, cZ, axe, LT, axf int32
	var axg, LU, fe, axh, kK, axi, axj, LV, axk, axl, tX, LW, axm, LX, axn, LY int32
	var LZ, axo, iW, kL, L0, L2, axp, axq, L5, tY, c0, axr, L8, axs, axt, Ma int32
	var ff, axu, kM, axv, axw, Mb, axx, axy, tZ, Mc, axz, Md, axA, Me, Mf, axB int32
	var iX, iY, Mg, Mh, axC, axD, Mi, Mj, t0, c1, axE, Mk, axF, axG, Ml, fg int32
	var axH, kN, axI, axJ, Mm, axK, axL, t1, Mn, axM, Mo, axN, Mp, Mq, axO, iZ int32
	var kO, Mr, Ms, axP, axQ, Mt, t2, c2, axR, Mu, axS, axT, Mv, fh, axU, kP int32
	var axV, axW, Mw, axX, axY, t3, Mx, axZ, My, ax0, Mz, MA, ax1, i0, i1, MB int32
	var MC, ax2, ax3, MD, ME, t4, c3, ax4, MF, ax5, ax6, MG, fi, ax7, kQ, ax8 int32
	var ax9, MH, aya, ayb, t5, MI, ayc, MJ, ayd, MK, ML, aye, i2, kR, MM, MN int32
	var ayf, ayg, MO, MP, ayh, t6, bh, MQ, oc, MR, ayi, ayj, MS, MT, dU, ayk int32
	var kS, ayl, aym, MU, ayn, ayo, t7, MV, ayp, MW, ayq, MX, ayr, f1, MY, ays int32
	var MZ, M0, ayt, M1, M2, g1, M3, M4, ayu, M5, ayv, ayw, ayx, ayy, f2, M6 int32
	var ayz, ayA, ayB, ayC, ayD, M7, ayE, i3, M8, M9, ayF, Na, t8, Nb, ayG, ayH int32
	var Nc, t9, i4, ayI, Nd, ayJ, ayK, Ne, ua, ub, od, ayL, ayM, ayN, oe, Nf int32
	var Ng, uc, kT, ayO, Nh, ayP, ayQ, Ni, ud, Nj, Nk, ue, kU, ayR, Nl, ayS int32
	var ayT, Nm, uf, Nn, No, ug, kV, ayU, Np, ayV, ayW, Nq, Nr, Ns, Nt, uh int32
	var kW, ayX, Nu, ayY, ayZ, Nv, Nw, Nx, Ny, ui, kX, ay0, Nz, ay1, ay2, NA int32
	var ay3, ay4, ay5, NB, NC, uj, kY, ay6, ND, ay7, ay8, NE, ay9, aza, azb, NF int32
	var NG, uk, kZ, azc, NH, azd, aze, NI, azf, azg, azh, NJ, NK, ul, k0, azi int32
	var NL, azj, azk, NM, azl, azm, azn, NN, NO, um, k1, azo, NP, azp, azq, NQ int32
	var azr, azs, azt, NR, NS, un, k2, azu, NT, azv, azw, NU, azx, azy, azz, NV int32
	var NW, NX, azA, uo, c4, azB, NY, azC, azD, NZ, dV, azE, k3, azF, azG, N0 int32
	var azH, azI, up, N1, azJ, N2, azK, N3, N4, azL, g2, hU, azM, N5, azN, azO int32
	var N6, azP, N7, uq, c5, azQ, N8, azR, azS, N9, dW, azT, k4, azU, azV, Oa int32
	var azW, azX, ur, Ob, azY, Oc, azZ, Od, Oe, az0, g3, hV, az1, az2, az3, az4 int32
	var Of, us, c6, az5, Og, az6, az7, Oh, dX, Oi, az8, k5, az9, aAa, Oj, aAb int32
	var aAc, ut, Ok, aAd, Ol, aAe, Om, On, aAf, fj, hW, Oo, uu, c7, aAg, Op int32
	var aAh, aAi, Oq, dY, Or, aAj, k6, aAk, aAl, Os, aAm, aAn, uv, Ot, aAo, Ou int32
	var aAp, Ov, Ow, aAq, g4, hX, aAr, uw, Ox, Oy, ux, c8, aAs, Oz, aAt, aAu int32
	var OA, dZ, aAv, k7, aAw, aAx, OB, aAy, aAz, uy, OC, aAA, OD, aAB, OE, OF int32
	var aAC, g5, hY, aAD, aAE, OG, uz, aAF, OH, uA, c9, aAG, OI, aAH, aAI, OJ int32
	var d0, OK, aAJ, k8, aAK, aAL, OL, aAM, aAN, uB, OM, aAO, ON, aAP, OO, OP int32
	var aAQ, bY, hZ, OQ, OR, OS, aAR, aAS, aAT, aAU, OT, uC, da, aAV, OU, aAW int32
	var aAX, OV, d1, aAY, k9, aAZ, aA0, OW, aA1, aA2, uD, OX, aA3, OY, aA4, OZ int32
	var O0, aA5, g6, h0, aA6, O1, aA7, aA8, aA9, O2, uE, db, aBa, O3, aBb, aBc int32
	var O4, d2, aBd, la, aBe, aBf, O5, aBg, aBh, uF, O6, aBi, O7, aBj, O8, O9 int32
	var aBk, g7, h1, uG, aBl, aBm, Pa, aBn, aBo, aBp, Pb, uH, dc, aBq, Pc, aBr int32
	var aBs, Pd, d3, aBt, lb, aBu, aBv, Pe, aBw, aBx, uI, Pf, aBy, Pg, aBz, Ph int32
	var Pi, aBA, g8, h2, aBB, aBC, aBD, aBE, Pj, uJ, dd, aBF, Pk, aBG, aBH, Pl int32
	var d4, aBI, lc, aBJ, aBK, Pm, aBL, aBM, uK, Pn, aBN, Po, aBO, Pp, Pq, aBP int32
	var g9, h3, aBQ, aBR, aBS, aBT, Pr, uL, de, aBU, Ps, aBV, aBW, Pt, d5, aBX int32
	var ld, aBY, aBZ, Pu, aB0, aB1, uM, Pv, aB2, Pw, aB3, Px, Py, aB4, ha, h4 int32
	var aB5, aB6, aB7, aB8, aB9, Pz, PA, aCa, df, bZ, aCb, PB, aCc, aCd, PC, of int32
	var d6, PD, aCe, aCf, og, aCg, PE, aCh, aCi, PF, PG, aCj, uN, PH, aCk, PI int32
	var aCl, PJ, PK, aCm, PL, PM, hb, h5, aCn, aCo, PN, PO, aCp, aCq, aCr, b0 int32
	var uO, PP, uP, i5, uQ, d7, PQ, aCs, le, aCt, aCu, PR, aCv, aCw, uR, PS int32
	var aCx, PT, aCy, PU, PV, aCz, hc, h6, aCA, aCB, PW, aCC, h7, PX, uS, aCD int32
	var PY, oh, uT, f3, hd, d8, aCE, lf, aCF, aCG, PZ, aCH, aCI, uU, P0, aCJ int32
	var P1, aCK, P2, aCL, P3, aCM, h8, he, aCN, aCO, aCP, uV, P4, P5, aCQ, P6 int32
	var aCR, aCS, P7, aCT, b1, aCU, P8, aCV, aCW, P9, Qa, d9, aCX, aCY, oi, aCZ int32
	var aC0, aC1, Qb, aC2, uW, Qc, aC3, Qd, aC4, Qe, aC5, Qf, bc, aC6, aC7, fk int32
	var aC8, Qg, aC9, aDa, aDb, aDc, aDd, aDe, aDf, uX, aDg, aDh, aDi, aDj, Qh, Qi int32
	var uY, Qj, aDk, uZ, Qk, aDl, aDm, aDn, Ql, aDo, Qm, aDp, aDq, b2, aDr, Qn int32
	var aDs, aDt, Qo, Qp, ea, aDu, aDv, oj, aDw, aDx, aDy, Qq, aDz, u0, Qr, aDA int32
	var Qs, aDB, Qt, aDC, Qu, gf, b3, aDD, Qv, aDE, aDF, Qw, Qx, eb, aDG, aDH int32
	var ok, aDI, aDJ, aDK, Qy, aDL, u1, Qz, aDM, QA, aDN, QB, aDO, QC, gg, b4 int32
	var aDP, QD, aDQ, aDR, QE, QF, ec, aDS, aDT, ol, aDU, aDV, aDW, QG, aDX, u2 int32
	var QH, aDY, QI, aDZ, QJ, aD0, QK, cH, b5, aD1, QL, aD2, aD3, QM, QN, ed int32
	var aD4, aD5, om, aD6, aD7, aD8, QO, aD9, u3, QP, aEa, QQ, aEb, QR, aEc, QS int32
	var cI, b6, aEd, QT, aEe, aEf, QU, on, ee, QV, aEg, aEh, oo, aEi, QW, aEj int32
	var aEk, QX, QY, aEl, u4, QZ, aEm, Q0, aEn, Q1, Q2, aEo, Q3, Q4, gh, f4 int32
	var aEp, aEq, Q5, aEr, aEs, Q6, aEt, aEu, h9, b7, aEv, Q7, aEw, aEx, Q8, Q9 int32
	var ef, aEy, aEz, op, aEA, aEB, aEC, Ra, aED, u5, Rb, aEE, Rc, aEF, Rd, aEG int32
	var Re, i6, u6, aEH, aEI, b8, aEJ, Rf, aEK, aEL, Rg, Rh, eg, aEM, aEN, oq int32
	var aEO, aEP, aEQ, Ri, aER, u7, Rj, aES, Rk, aET, Rl, aEU, Rm, i7, u8, aEV int32
	var aEW, b9, aEX, Rn, aEY, aEZ, Ro, Rp, eh, aE0, aE1, or, aE2, aE3, aE4, Rq int32
	var aE5, u9, Rr, aE6, Rs, aE7, Rt, aE8, Ru, i8, va, aE9, aFa, ca, aFb, Rv int32
	var aFc, aFd, Rw, Rx, ei, aFe, aFf, os, aFg, aFh, aFi, Ry, aFj, vb, Rz, aFk int32
	var RA, aFl, RB, aFm, RC, i9, vc, aFn, aFo, cb, aFp, RD, aFq, aFr, RE, RF int32
	var ej, aFs, aFt, ot, aFu, aFv, aFw, RG, aFx, vd, RH, aFy, RI, aFz, RJ, aFA int32
	var RK, ja, ve, aFB, aFC, cc, aFD, RL, aFE, aFF, RM, RN, ek, aFG, aFH, ou int32
	var aFI, aFJ, aFK, RO, aFL, vf, RP, aFM, RQ, aFN, RR, aFO, RS, jb, vg, aFP int32
	var aFQ, aFR, aFS, f5, aFT, RT, aFU, vh, aFV, aFW, aFX, aFY, RU, aFZ, aF0, aF1 int32
	var RV, RW, aF2, aF3, dg, RX, RY, vi, cd, aF4, ov, RZ, aF5, aF6, R0, R1 int32
	var el, aF7, aF8, ow, aF9, aGa, aGb, R2, aGc, vj, R3, aGd, R4, aGe, R5, aGf int32
	var R6, aL, ox, oy, oz, R7, aGg, aGh, R8, R9, Sa, vk, Sb, Sc, Sd, Se int32
	var aGi, aG, Sf, Sg, fl, aGj, aGk, oA, aGl, aGm, Sh, aGn, aGo, vl, Si, aGp int32
	var Sj, aGq, Sk, Sl, aGr, jc, jd, Sm, fm, aGs, aGt, oB, aGu, aGv, Sn, aGw int32
	var aGx, vm, So, aGy, Sp, aGz, Sq, Sr, aGA, bq, je, Ss, fn, aGB, aGC, oC int32
	var aGD, aGE, St, aGF, aGG, vn, Su, aGH, Sv, aGI, Sw, ce, aGJ, aGK, cQ, aGL int32
	var Sx, aGM, aGN, aGO, aGP, aGQ, aGR, aGS, vo, aGT, aGU, aGV, aGW, Sy, vp, Sz int32
	var aGX, aGY, aGZ, SA, aG0, oD, aG1, SB, SC, jf, vq, aG2, vr, aG3, SD, SE int32
	var aG4, ia, jg, aG5, aG6, oE, vs, SF, SG, SH, em, vt, aG7, SI, aG8, aG9 int32
	var SJ, en, SK, aHa, lg, aHb, aHc, SL, aHd, aHe, vu, SM, aHf, SN, aHg, SO int32
	var SP, aHh, aM, ib, oF, oG, oH, SQ, aHi, aHj, SR, SS, ST, vv, SU, SV int32
	var SW, SX, aHk, aH, SY, SZ, fo, aHl, aHm, oI, aHn, aHo, S0, aHp, aHq, vw int32
	var S1, aHr, S2, aHs, S3, S4, aHt, jh, ji, S5, fp, aHu, aHv, oJ, aHw, aHx int32
	var S6, aHy, aHz, vx, S7, aHA, S8, aHB, S9, Ta, aHC, br, jj, Tb, fq, aHD int32
	var aHE, oK, aHF, aHG, Tc, aHH, aHI, vy, Td, aHJ, Te, aHK, Tf, cf, aHL, aHM int32
	var cR, aHN, Tg, aHO, aHP, aHQ, aHR, aHS, aHT, aHU, vz, aHV, aHW, aHX, aHY, Th int32
	var vA, Ti, aHZ, aH0, aH1, Tj, aH2, oL, aH3, Tk, Tl, jk, vB, aH4, vC, aH5 int32
	var Tm, Tn, aH6, ic, jl, aH7, aH8, oM, vD, aH9, To, aIa, Tp, Tq, Tr, lh int32
	var aIb, Ts, Tt, aIc, vE, Tu, Tv, aId, aIe, Tw, aIf, Tx, aIg, aIh, Ty, vF int32
	var aIi, Tz, aIj, vG, bs, id, li, TA, TB, oN, aIk, oO, TC, aIl, aIm, TD int32
	var TE, TF, aIn, vH, oP, lj, vI, cg, aIo, TG, aIp, aIq, TH, TI, fr, aIr int32
	var aIs, oQ, aIt, aIu, aIv, TJ, aIw, vJ, TK, aIx, TL, aIy, TM, aIz, TN, jm int32
	var vK, aIA, TO, vL, dh, vM, aIB, TP, aIC, aID, TQ, fs, aIE, lk, aIF, aIG int32
	var TR, aIH, aII, vN, TS, aIJ, TT, aIK, TU, TV, aIL, jn, jo, vO, TW, aIM int32
	var TX, TY, ll, vP, aIN, TZ, aIO, aIP, T1, T2, aIQ, T3, T4, vQ, aIR, T5 int32
	var T6, T7, aIS, vR, T8, T9, aIT, Ua, aIU, aIV, Ub, Uc, Ud, Ue, Uf, Ug int32
	var Uh, vS, aIW, aIX, Ui, Uj, Uk, aIY, aIZ, Ul, Um, aI0, aI1, Un, oR, ch int32
	var bi, di, a2, oS, dj, Uo, aI2, aI3, oT, aI4, Up, aI5, aI6, Uq, Ur, aI7 int32
	var vT, Us, aI8, Ut, aI9, Uu, Uv, aJa, Uw, Ux, lm, jp, oU, cJ, aJb, aJc int32
	var aJd, aJe, aJf, jq, vU, oV, aJg, Uy, aJh, aJi, Uz, UA, UB, UC, UD, oW int32
	var aJj, oX, UE, aJk, aJl, UF, aJm, UG, UH, ci, aJn, oY, UI, aJo, aJp, UJ int32
	var UK, ft, aJq, aJr, oZ, aJs, aJt, aJu, UL, aJv, vV, UM, aJw, UN, aJx, UO int32
	var aJy, UP, jr, UQ, vW, vX, dk, aJz, UR, aJA, aJB, US, fu, aJC, ln, aJD int32
	var aJE, UT, aJF, aJG, vY, UU, aJH, UV, aJI, UW, UX, aJJ, js, jt, UY, vZ int32
	var lo, aJK, UZ, aJL, aJM, U0, aJN, U1, U2, U3, aJO, U4, aJP, U5, U6, cj int32
	var aJQ, o0, U7, aJR, aJS, U8, U9, fv, aJT, aJU, o1, aJV, aJW, aJX, Va, aJY int32
	var v0, Vb, aJZ, Vc, aJ0, Vd, aJ1, Ve, ie, ju, Vf, v1, v2, dl, aJ2, Vg int32
	var aJ3, aJ4, Vh, fw, aJ5, lp, aJ6, aJ7, Vi, aJ8, aJ9, v3, Vj, aKa, Vk, aKb int32
	var Vl, Vm, aKc, jv, ig, Vn, v4, lq, aKd, Vo, aKe, aKf, Vp, Vq, Vr, Vs int32
	var Vt, aKg, Vu, aKh, Vv, aKi, Vw, fx, v5, Vx, Vy, o2, aKj, o3, Vz, aKk int32
	var aKl, VA, aKm, VB, VC, lr, v6, aKn, VD, aKo, aKp, VE, aKq, VF, VG, VH int32
	var aKr, aKs, aKt, aKu, aKv, aKw, o4, v7, o5, aKx, VI, aKy, aKz, VJ, VK, VL int32
	var VM, VN, ls, v8, aKA, VO, aKB, aKC, VP, VQ, VR, VS, VT, aKD, lt, L int32
	var N, C, D, E, F, G, H, aC, o6, o7, o8, x, v, aX, o9, pa int32
	var pb, u, v9, lu, gi, aY, wa, ck, gj, w, wb, y, wc, z, wd, aKE int32
	var aKF, aKG, VU, aKH, aKI, aKJ, VV, aKK, c, we, VW, lv, aKL, pc, aKM, VX int32
	var aKN, aKO, VY, aKP, VZ, aKQ, aKR, V0, lw, aKS, pd, aKT, V1, aKU, aKV, V2 int32
	var aKW, aKX, aKY, V3, jw, aKZ, pe, aK0, V4, aK1, aK2, V5, aK3, V6, aK4, aK5 int32
	var V7, lx, aK6, pf, aK7, V8, aK8, aK9, V9, aLa, aLb, aLc, Wa, ly, aLd, pg int32
	var aLe, Wb, aLf, aLg, Wc, Wd, aLh, We, aLi, aLj, Wf, bj, aLk, bp, ph, Wg int32
	var aLl, aLm, Wh, Wi, Wj, eo, aLn, lz, aLo, aLp, Wk, aLq, aLr, wf, Wl, aLs int32
	var Wm, aLt, Wn, aLu, f6, Wo, aLv, Wp, Wq, aLw, Wr, Ws, hf, Wt, Wu, aLx int32
	var aLy, lA, Wv, Ww, bw, Wx, aLz, aLA, aLB, aLC, Wy, aLD, Wz, WA, WB, aLE int32
	var aLF, aLG, aLH, WC, WD, aLI, aLJ, aLK, aLL, aLM, aLN, aLO, aLP, aLQ, aLR, aLS int32
	var aLT, aLU, aLV, aLW, WE, pi, aLX, aLY, aLZ, wg, aL0, WF, lB, aL1, aL2, aL3 int32
	var WG, WH, WI, aL4, WJ, WK, aL5, aL6, WL, aL7, aL8, aL9, WM, aMa, WN, aMb int32
	var WO, wh, aMc, aMd, aMe, aMf, aMg, aMh, pj, aMi, aMj, lC, aMk, aMl, wi, aMm int32
	var aMn, aMo, WP, aMp, WQ, aMq, aMr, WR, pk, aMs, aMt, WS, aMu, aMv, aMw, wj int32
	var wk, wl, wm, WT, WU, WV, WW, WX, aMx, aMy, aMz, WY, lD, aMA, ih, wn int32
	var pl, aMB, wo, wp, wq, WZ, W0, W1, W2, W3, wr, lE, ws, wt, wu, W4 int32
	var W5, W6, W7, W8, wv, W9, aMC, aMD, Xa, aME, lF, aMF, Xb, jx, aMG, cl int32
	var aMH, Xc, aMI, aMJ, Xd, Xe, fy, aMK, aML, pm, aMM, aMN, aMO, Xf, aMP, ww int32
	var Xg, aMQ, Xh, aMR, Xi, aMS, Xj, ii, aMT, aMU, aMV, aMW, lG, aMX, Xk, lH int32
	var aMY, cm, aMZ, Xl, aM0, aM1, Xm, Xn, fz, aM2, aM3, pn, aM4, aM5, aM6, Xo int32
	var aM7, wx, Xp, aM8, Xq, aM9, Xr, aNa, Xs, jy, aNb, aNc, aNd, lI, aNe, Xt int32
	var jz, aNf, cn, aNg, Xu, aNh, aNi, Xv, Xw, fA, aNj, aNk, po, aNl, aNm, aNn int32
	var Xx, aNo, wy, Xy, aNp, Xz, aNq, XA, aNr, XB, jA, aNs, wz, aNt, aNu, aNv int32
	var wA, aNw, pp, aNx, XC, lJ, aNy, lK, aNz, XD, aNA, aNB, XE, lL, XF, pq int32
	var aNC, XG, lM, aND, co, aNE, XH, aNF, aNG, XI, XJ, XK, ep, aNH, aNI, pr int32
	var aNJ, aNK, aNL, XL, aNM, wB, XM, aNN, XN, aNO, XO, aNP, XP, hg, aNQ, aNR int32
	var XQ, XR, aNS, XS, lN, aNT, cp, aNU, XT, aNV, aNW, XU, XV, eq, aNX, aNY int32
	var ps, aNZ, aN0, aN1, XW, aN2, wC, XX, aN3, XY, aN4, XZ, aN5, X0, hh, aN6 int32
	var aN7, aN8, aN9, aOa, aOb, X1, lO, aOc, cq, aOd, X2, aOe, aOf, X3, X4, er int32
	var aOg, aOh, pt, aOi, aOj, aOk, X5, aOl, wD, X6, aOm, X7, aOn, X8, aOo, X9 int32
	var hi, aOp, aOq, aOr, aOs, aOt, Ya, lP, aOu, cr, aOv, Yb, aOw, aOx, Yc, Yd int32
	var es, aOy, aOz, pu, aOA, aOB, aOC, Ye, aOD, wE, Yf, aOE, Yg, aOF, Yh, aOG int32
	var Yi, hj, aOH, aOI, aOJ, aOK, aOL, Yj, lQ, aOM, cs, aON, Yk, aOO, aOP, Yl int32
	var Ym, Yn, et, aOQ, aOR, pv, aOS, aOT, aOU, Yo, aOV, wF, Yp, aOW, Yq, aOX int32
	var Yr, aOY, Ys, hk, wG, aOZ, aO0, Yt, aO1, aO2, aO3, Yu, aO4, Yv, lR, aO5 int32
	var ct, aO6, Yw, aO7, aO8, Yx, Yy, eu, aO9, aPa, pw, aPb, aPc, aPd, Yz, aPe int32
	var wH, YA, aPf, YB, aPg, YC, aPh, YD, hl, aPi, YE, aPj, aPk, aPl, aPm, YF int32
	var jB, aPn, cu, aPo, YG, aPp, aPq, YH, YI, ev, aPr, aPs, px, aPt, aPu, aPv int32
	var YJ, aPw, wI, YK, aPx, YL, aPy, YM, aPz, YN, cv, YO, YP, lS, aPA, cw int32
	var aPB, YQ, aPC, aPD, YR, YS, ew, aPE, aPF, py, aPG, aPH, aPI, YT, aPJ, wJ int32
	var YU, aPK, YV, aPL, YW, aPM, YX, hm, aPN, aPO, YY, aPP, YZ, wK, aPQ, Y0 int32
	var jC, aPR, cx, aPS, Y1, aPT, aPU, Y2, Y3, ex, aPV, aPW, pz, aPX, aPY, aPZ int32
	var Y4, aP0, wL, Y5, aP1, Y6, aP2, Y7, aP3, Y8, hn, aP4, wM, Y9, aP5, aP6 int32
	var Za, lT, aP7, cy, aP8, Zb, aP9, aQa, Zc, lU, Zd, ey, aQb, aQc, pA, aQd int32
	var aQe, aQf, Ze, aQg, wN, Zf, aQh, Zg, aQi, Zh, aQj, Zi, fB, lV, aQk, Zj int32
	var lW, aQl, cz, aQm, Zk, aQn, aQo, Zl, Zm, ez, aQp, aQq, pB, aQr, aQs, aQt int32
	var Zn, aQu, wO, Zo, aQv, Zp, aQw, Zq, aQx, Zr, ho, aQy, aQz, aQA, aQB, aQC int32
	var Zs, lX, aQD, cA, aQE, Zt, aQF, aQG, Zu, Zv, eA, aQH, aQI, pC, aQJ, aQK int32
	var aQL, Zw, aQM, wP, Zx, aQN, Zy, aQO, Zz, aQP, ZA, hp, aQQ, aQR, ZB, aQS int32
	var aQT, ZC, aQU, ZD, pD, aQV, cB, aQW, ZE, aQX, aQY, ZF, pE, eB, ZG, aQZ int32
	var aQ0, pF, aQ1, ZH, aQ2, aQ3, ZI, ZJ, aQ4, wQ, ZK, aQ5, ZL, aQ6, ZM, ZN int32
	var aQ7, ZO, ZP, hq, ij, aQ8, aQ9, ZQ, ZR, aRa, aRb, aRc, cC, wR, ZS, wS int32
	var jD, wT, eC, ZT, aRd, lY, aRe, aRf, ZU, aRg, aRh, wU, ZV, aRi, ZW, aRj int32
	var ZX, ZY, aRk, hr, ik, aRl, aRm, ZZ, aRn, il, Z0, wV, aRo, Z1, pG, wW int32
	var f7, hs, eD, aRp, lZ, aRq, aRr, Z2, aRs, aRt, wX, Z3, aRu, Z4, aRv, Z5 int32
	var aRw, Z6, aRx, im, ht, aRy, aRz, aRA, wY, Z7, Z8, aRB, Z9, aRC, aRD, aaa int32
	var aab, aW, aRE, bk, pH, aac, aRF, aRG, aad, aRH, aae, eE, aRI, l6, aRJ, aRK int32
	var aaf, aRL, aRM, wZ, aag, aRN, aah, aRO, aai, aRP, f8, aaj, aRQ, aak, aal, aRR int32
	var aam, aan, hu, aao, aap, aRS, aaq, aRT, aRU, aRV, aRW, bx, w0, fC, aar, aRX int32
	var aRY, pI, aRZ, aas, aR0, aR1, aat, aau, aR2, w1, aav, aR3, aaw, aR4, aax, aay int32
	var aR5, aaz, aaA, aF, gk, aR6, aaB, aR7, aR8, aR9, aSa, aaC, aSb, aSc, aSd, aSe int32
	var aSf, aSg, aSh, aSi, aSj, aSk, aSl, aSm, aSn, aSo, aSp, aSq, w2, pJ, aSr, aaD int32
	var aaE, w3, eF, in, eG, aSs, l7, aSt, aSu, aaF, aSv, aSw, w4, aaG, aSx, aaH int32
	var aSy, aaI, aSz, aSA, l8, pK, aaJ, aaK, aSB, aSC, aSD, aaL, l9, aSE, cD, aSF int32
	var aaM, aSG, aSH, aaN, aaO, eH, aSI, aSJ, pL, aSK, aSL, aSM, aaP, aSN, w5, aaQ int32
	var aSO, aaR, aSP, aaS, aSQ, aaT, aN, pM, pN, pO, aaU, aSR, aSS, aaV, aaW, aaX int32
	var w6, aaY, aaZ, aa0, aa1, aST, aI, aa2, aa3, fD, aSU, aSV, pP, aSW, aSX, aa4 int32
	var aSY, aSZ, w7, aa5, aS0, aa6, aS1, aa7, aa8, aS2, jE, jF, aa9, fE, aS3, aS4 int32
	var pQ, aS5, aS6, aba, aS7, aS8, w8, abb, aS9, abc, aTa, abd, abe, aTb, bt, jG int32
	var abf, fF, aTc, aTd, pR, aTe, aTf, abg, aTg, aTh, w9, abh, aTi, abi, aTj, abj int32
	var cE, aTk, aTl, cS, aTm, abk, aTn, aTo, aTp, aTq, aTr, aTs, aTt, xa, aTu, aTv int32
	var aTw, aTx, abl, xb, abm, aTy, aTz, aTA, abn, aTB, pS, aTC, abo, abp, jH, xc int32
	var aTD, xd, aTE, abq, abr, aTF, io, jI, aTG, aTH, pT, xe, xf, aTI, pU, aTJ int32
	var abs, aTK, jJ, aTL, xg, xh, abt, aTM, aTN, xi, aTO, aTP, xj, xk, xl, xm int32
	var aTQ, xn, aTR, aTS, xo, abu, aTT, aTU, xp, aTV, aTW, aTX, jK, aTY, xq, xr int32
	var abv, aTZ, aT0, xs, aT1, aT2, xt, xu, xv, ma, aT3, aT4, abw, aT5, aT6, aT7 int32
	var aT8, aT9, aUa, aUb, aUc, aUd, aUe, aUf, aUg, aUh, aUi, abx, aUj, aby, aUk, abz int32
	var aUl, abA, aUm, abB, aUn, abC, aUo, abD, aUp, abE, aUq, aUr, aUs, aUt, aUu, f int32
	var g, aUv, pV, pW, xw, xx, pX, xy, xz, xA, xB, xC, xD, ip, jL, jM int32
	var jN, jO, jP, aUw, xE, aUx, aUy, xF, abF, aUz, aUA, aUB, aUC, abG, abH, aUD int32
	var aUE, aUF, pY, aUG, aUH, pZ, abI, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, aUI, aUJ, aUK, abJ, abK, abL, abM, abN, abO, abP, abQ, abR, aUL, eI, cT int32
	var eJ, eK, eL, eM, eN, eO, aUM, aUN, abS, abT, abU, mb, xG, xH, abV, xI int32
	var xJ, xK, abW, aUO, aUP, p0, aUQ, aUR, p1, aUS, xL, aUT, aUU, p2, abX, aUV int32
	var aUW, abY, abZ, ab0, ab1, ab2, ab3, ab4, ab5, ab6, aUX, ab7, aUY, ab8, ab9, aUZ int32
	var aU0, aU1, p3, aU2, aU3, p4, aU4, aca, acb, acc, acd, ace, acf, acg, ach, aci int32
	var aU5, aU6, acj, ack, acl, acm, acn, aco, acp, acq, acr, aU7, aU8, acs, act, acu int32
	var acv, acw, xM, acx, acy, aU9, aVa, acz, mc, xN, xO, acA, xP, jQ, xQ, xR int32
	var aVb, aVc, acB, aVd, aVe, acC, aVf, aVg, aVh, aVi, p5, aVj, aVk, p6, aVl, acD int32
	var xS, p7, jR, xT, xU, xV, xW, xX, aVm, aVn, aVo, aVp, p8, aVq, aVr, p9 int32
	var aVs, xY, acE, acF, acG, acH, acI, aVt, acJ, xZ, acK, acL, acM, acN, aVu, x0 int32
	var x1, jS, qa, qb, x2, qc, qd, qe, aVv, aVw, x3, x4, jT, qf, qg, x5 int32
	var qh, qi, qj, aVx, aVy, hv, iA, aVz, aVA, aVB, x6, jU, acO, acP, aVC, f9 int32
	var hw, eP, aVD, md, aVE, aVF, acQ, aVG, aVH, x7, acR, aVI, acS, aVJ, acT, aVK int32
	var hx, hy, aVL, acU, aVM, acV, aVN, x8, x9, ya, me, qk, ql, yb, qm, qn int32
	var qo, aVO, yc, yd, jV, qp, qq, ye, qr, qs, qt, aVP, aVQ, a0, a3, a4 int32
	var a5, a6, a7, aVR, aQ, aR, aS, aT, aU, aV, aVS, yf, qu, yg, yh, yi int32
	var yj, aVT, acW, yk, acX, acY, acZ, ac0, aVU, ac1, yl, ac2, ac3, ac4, ac5, aVV int32
	var ac6, ym, ac7, ac8, ac9, ada, aVW, adb, yn, adc, add, ade, adf, aVX, adg, yo int32
	var adh, adi, adj, adk, aVY, adl, yp, adm, adn, ado, adp, aVZ, adq, yq, adr, ads int32
	var adt, adu, aV0, adv, yr, adw, adx, ady, adz, aV1, adA, ys, adB, adC, adD, adE int32
	var aV2, adF, yt, adG, adH, adI, adJ, aV3, adK, yu, adL, adM, adN, adO, aV4, adP int32
	var yv, adQ, adR, adS, adT, aV5, yw, adU, adV, adW, adX, adY, aV6, adZ, yx, ad0 int32
	var ad1, ad2, ad3, aV7, ad4, yy, ad5, ad6, ad7, ad8, aV8, ad9, yz, aea, aeb, aec int32
	var aed, aV9, aee, aef, mf, yA, yB, aeg, yC, yD, yE, aWa, aWb, aeh, aei, mg int32
	var yF, yG, aej, yH, yI, yJ, aWc, aWd, aek, ael, mh, yK, yL, aem, yM, yN int32
	var yO, aWe, aWf, aen, aeo, mi, yP, yQ, aep, yR, yS, yT, aWg, aWh, aeq, aer int32
	var mj, yU, yV, aes, yW, yX, yY, aWi, aWj, aet, aeu, mk, yZ, y0, aev, y1 int32
	var y2, y3, aWk, aWl, aew, aex, ml, y4, y5, aey, y6, y7, y8, aWm, aWn, aez int32
	var aeA, y9, aeB, aeC, aeD, aeE, aWo, aWp, af, ag, ah, R, P, ac, W, ai int32
	var aj, X, ak, al, am, an, ao, ad, ap, aq, ar, as, at, au, Y, av int32
	var aw, ax, ay, az, aA, za, aWq, iB, aeF, zb, zc, aeG, aeH, mm, qv, aWr int32
	var aWs, mn, aWt, aWu, aWv, aWw, aWx, aWy, aeI, zd, aeJ, mo, aeK, aWz, a8, a9 int32
	var aeL, aWA, aWB, aWC, aWD int64
	_, _, _, _, _, _ = akU, alk, aGi, aHk, aMe, aST
	jW = 0
	aeM = m.G0
	ze = aeM - 16
	m.G0 = ze
	aeN = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	qw = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	gl = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(gl)+24)) = jW
	aeL = 4294967295
	*(*int64)(unsafe.Add(a, uint32(gl)+72)) = aeL
	*(*int32)(unsafe.Add(a, uint32(gl)+64)) = jW
	*(*int32)(unsafe.Add(a, uint32(gl)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(gl)+56)) = l0
	*(*int64)(unsafe.Add(a, uint32(gl)+80)) = aeL
	zf = qw & 524288
	mp = int32(uint32(zf) >> 19)
	if mp != 0 {
		goto fZ
	}
	zg = 29
f0:
	if mp != 0 {
		goto f1
	}
	zh = 31
f2:
	if mp != 0 {
		goto f3
	}
	zi = 23
f4:
	jX = 0
	zj = l1
	zk = l2
	qx = l3
	qy = l4
	iC = l5
	mq = ze
	jY = jX
	qz = jW
	ga = gl
	zl = zf
	zm = mp
	zn = zg
	zo = zh
	zp = zi
	zq = jX - l3
	zr = l5 + 144
	zs = l5 + 28
	zt = l5 + 36
	zu = l5 + 60
	zv = l5 + 84
	zw = l5 + 96
	zx = l3 + -56
	zy = qw & 655360
	zz = gl + aeN
	zA = qw & 131072
	zB = jX
	zC = jX
	zD = jX
	zE = jW
	zF = jW
f5:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(ga)+16)) = qx
	*(*int32)(unsafe.Add(a, uint32(ga))) = zj
	*(*int32)(unsafe.Add(a, uint32(ga)+28)) = jY
	if jY == 0 {
		goto dM
	}
	aeO = *(*int32)(unsafe.Add(a, uint32(qy)+24))
	*(*int32)(unsafe.Add(a, uint32(ga)+80)) = ga - aeO
	if jY&-65536 != 262144 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ga)+72)) = jY & 65535
dM:
	zG = *(*int32)(unsafe.Add(a, uint32(iC)+24))
	*(*int32)(unsafe.Add(a, uint32(iC)+24)) = zG + 1
	aeP = *(*int32)(unsafe.Add(a, uint32(iC)+16))
	if uint32(zG) < uint32(aeP) {
		goto f6
	}
	a8 = -47
	a9 = mq
r:
	m.G0 = a9 + 16
	m.StepsLeft = d
	return a8
fZ:
	zg = -52
	goto f0
f1:
	zh = -50
	goto f2
f3:
	zi = -56
	goto f4
dN:
	a8 = -48
	a9 = W
	goto r
f7:
	a8 = -63
	a9 = W
	goto r
f6:
	aeQ = *(*int32)(unsafe.Add(a, uint32(ga)+24))
	aeR = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	if !(uint32(aeQ) < uint32(aeR)) {
		a8 = -53
		a9 = mq
		goto r
	}
	S = zk
	ae = qx
	O = qy
	e = iC
	A = mq
	l = qz
	b = ga
	t = zl
	B = zm
	Z = zn
	aa = zo
	ab = zp
	Q = zq
	K = zr
	j = zs
	o = zt
	k = zu
	i = zv
	n = zw
	T = zx
	U = zy
	zH = zz
	V = zA
	p = zB
	q = zC
	s = zD
	h = qz
	I = zE
	J = zF
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(aO)
	dm = -44
	mr = 0
	switch aO {
	case 0:
		goto dO
	case 1:
		goto f8
	case 2:
		goto f9
	case 3:
		goto ga
	case 4, 5, 169, 170:
		goto gb
	case 6:
		goto gc
	case 7:
		goto gd
	case 8:
		goto ge
	case 9:
		goto gf
	case 10:
		goto gg
	case 11:
		goto gh
	case 12:
		goto gi
	case 13:
		goto gj
	case 14:
		goto gk
	case 15, 16:
		goto gl
	case 17:
		goto gm
	case 18:
		goto gn
	case 19:
		goto gp
	case 20:
		goto gq
	case 21:
		goto gr
	case 22:
		goto gs
	case 23:
		goto dP
	case 24:
		goto dQ
	case 25:
		goto gt
	case 26:
		goto gu
	case 27:
		goto gv
	case 28:
		goto gw
	case 29:
		goto gx
	case 30:
		goto gy
	case 31, 32:
		goto gz
	case 33, 34, 35, 36, 37, 38, 46, 47, 48, 49, 50, 51:
		goto gA
	case 39, 52:
		goto gB
	case 40, 53:
		goto gC
	case 41, 54:
		goto gD
	case 42, 55:
		goto gE
	case 43, 56:
		goto gF
	case 44, 57:
		goto gG
	case 45, 58:
		goto gH
	case 59, 60, 61, 62, 63, 64, 72, 73, 74, 75, 76, 77:
		goto gI
	case 65, 78:
		goto gJ
	case 66, 79:
		goto gK
	case 67, 80:
		goto gL
	case 68, 81:
		goto gM
	case 69, 82:
		goto gN
	case 70, 83:
		goto gO
	case 71, 84:
		goto gP
	case 85, 86, 87, 88, 89, 90:
		goto gQ
	case 91, 92:
		goto gR
	case 93:
		goto gS
	case 94:
		goto gT
	case 95:
		goto gU
	case 96:
		goto gV
	case 97:
		goto gW
	default:
		a8 = dm
		a9 = A
		goto r
	case 110, 111:
		goto gX
	case 112:
		goto gY
	case 113, 114:
		goto gZ
	case 115, 116:
		goto g0
	case 117:
		goto g1
	case 118, 119:
		goto g2
	case 120:
		goto g3
	case 121, 122, 123, 124:
		goto g4
	case 125:
		goto g5
	case 126:
		goto g6
	case 127, 129, 131, 132:
		goto g7
	case 128, 130:
		goto g8
	case 133, 134, 140:
		goto g9
	case 135:
		goto ha
	case 136, 141:
		goto hb
	case 137, 142:
		goto hc
	case 138, 143:
		goto hd
	case 139, 144:
		goto he
	case 151:
		goto hf
	case 152:
		goto hg
	case 153:
		goto hh
	case 154:
		goto hi
	case 155:
		goto hj
	case 156:
		goto hk
	case 157:
		goto hl
	case 158:
		goto hm
	case 159:
		goto hn
	case 160:
		goto ho
	case 161:
		goto hp
	case 162:
		goto hq
	case 163:
		C = mr
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	case 164:
		goto hr
	case 165:
		goto hs
	case 166:
		goto ht
	case 167:
		goto hu
	}
h:
	*(*uint8)(unsafe.Add(a, uint32(X)+48)) = uint8(af)
	za = X + R
	if uint32(za+R) < uint32(zH) {
		zd = X
		aeJ = zH
		mo = za
		goto dR
	}
	aWq = *(*int32)(unsafe.Add(a, uint32(P)+24))
	iB = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if uint32(iB) < 2147483647 {
		goto hv
	}
	aeF = -2
	if iB != aeF {
		zb = aeF
		goto dS
	}
	goto dN
hw:
	aWp = *(*int32)(unsafe.Add(a, uint32(ck)))
	af = 24
	ag = aWp
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = aY
	X = ck
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
b:
	a8 = -2
	a9 = A
	goto r
dT:
	aWo = *(*int32)(unsafe.Add(a, uint32(y9)))
	af = 202
	ag = aWo
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = aeA
	X = y9
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = aeB
	ay = aeC
	az = aeD
	aA = aeE
	goto h
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ih + aez
	aeA = w
	y9 = c
	aeB = x
	aeC = v
	aeD = y
	aeE = z
	goto dT
hx:
	aWn = *(*int32)(unsafe.Add(a, uint32(ml)))
	af = 203
	ag = aWn
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = y6
	X = ml
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = y4
	ay = y5
	az = y7
	aA = y8
	goto h
dV:
	aWm = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	if uint32(aew) <= uint32(aWm) {
		l = aex
		b = ml
		p = y4
		q = y5
		s = aey
		h = y6
		I = y7
		J = y8
		goto d
	}
	goto hx
hy:
	aew = lF + 0
	aex = aY
	ml = c
	y4 = x
	y5 = v
	aey = aX
	y6 = w
	y7 = y
	y8 = z
	goto dV
dW:
	aWk = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	if aet == aWk {
		l = aeu
		b = mk
		p = yZ
		q = y0
		s = aev
		h = y1
		I = y2
		J = y3
		goto d
	}
	aWl = *(*int32)(unsafe.Add(a, uint32(mk)))
	af = 26
	ag = aWl
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = y1
	X = mk
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = yZ
	ay = y0
	az = y2
	aA = y3
	goto h
dX:
	aWi = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	if uint32(aeq) <= uint32(aWi) {
		l = aer
		b = mj
		p = yU
		q = yV
		s = aes
		h = yW
		I = yX
		J = yY
		goto d
	}
	aWj = *(*int32)(unsafe.Add(a, uint32(mj)))
	af = 28
	ag = aWj
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = yW
	X = mj
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = yU
	ay = yV
	az = yX
	aA = yY
	goto h
dY:
	aWg = *(*int32)(unsafe.Add(a, uint32(mi)+4))
	if uint32(aen) <= uint32(aWg) {
		l = aeo
		b = mi
		p = yP
		q = yQ
		s = aep
		h = yR
		I = yS
		J = yT
		goto d
	}
	aWh = *(*int32)(unsafe.Add(a, uint32(mi)))
	af = 205
	ag = aWh
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = yR
	X = mi
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = yP
	ay = yQ
	az = yS
	aA = yT
	goto h
hz:
	aen = lG + 0
	aeo = aY
	mi = c
	yP = x
	yQ = v
	aep = aX
	yR = w
	yS = y
	yT = z
	goto dY
dZ:
	aWe = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	if aek == aWe {
		l = ael
		b = mh
		p = yK
		q = yL
		s = aem
		h = yM
		I = yN
		J = yO
		goto d
	}
	aWf = *(*int32)(unsafe.Add(a, uint32(mh)))
	af = 30
	ag = aWf
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = yM
	X = mh
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = yK
	ay = yL
	az = yN
	aA = yO
	goto h
d0:
	aWc = *(*int32)(unsafe.Add(a, uint32(mg)+4))
	if uint32(aeh) <= uint32(aWc) {
		l = aei
		b = mg
		p = yF
		q = yG
		s = aej
		h = yH
		I = yI
		J = yJ
		goto d
	}
	aWd = *(*int32)(unsafe.Add(a, uint32(mg)))
	af = 207
	ag = aWd
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = yH
	X = mg
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = yF
	ay = yG
	az = yI
	aA = yJ
	goto h
hA:
	aeh = lI + 0
	aei = aY
	mg = c
	yF = x
	yG = v
	aej = aX
	yH = w
	yI = y
	yJ = z
	goto d0
d1:
	aWa = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	if aee == aWa {
		l = aef
		b = mf
		p = yA
		q = yB
		s = aeg
		h = yC
		I = yD
		J = yE
		goto d
	}
	aWb = *(*int32)(unsafe.Add(a, uint32(mf)))
	af = 32
	ag = aWb
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = yC
	X = mf
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = yA
	ay = yB
	az = yD
	aA = yE
	goto h
d2:
	aV9 = *(*int32)(unsafe.Add(a, uint32(yz)))
	af = 201
	ag = aV9
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = ad9
	X = yz
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = aea
	ay = aeb
	az = aec
	aA = aed
	goto h
d3:
	aV8 = *(*int32)(unsafe.Add(a, uint32(yy)))
	af = 100
	ag = aV8
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = ad4
	X = yy
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = ad5
	ay = ad6
	az = ad7
	aA = ad8
	goto h
d4:
	aV7 = *(*int32)(unsafe.Add(a, uint32(yx)))
	af = 101
	ag = aV7
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adZ
	X = yx
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = ad0
	ay = ad1
	az = ad2
	aA = ad3
	goto h
d5:
	adZ = w
	yx = c
	ad0 = x
	ad1 = v
	ad2 = y
	ad3 = z
	goto d4
d6:
	aV6 = *(*int32)(unsafe.Add(a, uint32(yw)))
	af = 208
	ag = aV6
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adW
	X = yw
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adU
	ay = adV
	az = adX
	aA = adY
	goto h
d7:
	aV5 = *(*int32)(unsafe.Add(a, uint32(yv)))
	af = 209
	ag = aV5
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adP
	X = yv
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adQ
	ay = adR
	az = adS
	aA = adT
	goto h
d8:
	aV4 = *(*int32)(unsafe.Add(a, uint32(yu)))
	af = 210
	ag = aV4
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adK
	X = yu
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adL
	ay = adM
	az = adN
	aA = adO
	goto h
d9:
	aV3 = *(*int32)(unsafe.Add(a, uint32(yt)))
	af = 211
	ag = aV3
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adF
	X = yt
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adG
	ay = adH
	az = adI
	aA = adJ
	goto h
ea:
	aV2 = *(*int32)(unsafe.Add(a, uint32(ys)))
	af = 212
	ag = aV2
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adA
	X = ys
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adB
	ay = adC
	az = adD
	aA = adE
	goto h
eb:
	aV1 = *(*int32)(unsafe.Add(a, uint32(yr)))
	af = 225
	ag = aV1
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adv
	X = yr
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adw
	ay = adx
	az = ady
	aA = adz
	goto h
ec:
	aV0 = *(*int32)(unsafe.Add(a, uint32(yq)))
	af = 213
	ag = aV0
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adq
	X = yq
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adr
	ay = ads
	az = adt
	aA = adu
	goto h
ed:
	aVZ = *(*int32)(unsafe.Add(a, uint32(yp)))
	af = 214
	ag = aVZ
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adl
	X = yp
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adm
	ay = adn
	az = ado
	aA = adp
	goto h
ee:
	adl = w
	yp = c
	adm = x
	adn = v
	ado = y
	adp = z
	goto ed
ef:
	aVY = *(*int32)(unsafe.Add(a, uint32(yo)))
	af = 215
	ag = aVY
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adg
	X = yo
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adh
	ay = adi
	az = adj
	aA = adk
	goto h
eg:
	aVX = *(*int32)(unsafe.Add(a, uint32(yn)))
	af = 216
	ag = aVX
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = adb
	X = yn
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = adc
	ay = add
	az = ade
	aA = adf
	goto h
eh:
	aVW = *(*int32)(unsafe.Add(a, uint32(ym)))
	af = 217
	ag = aVW
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = ac6
	X = ym
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = ac7
	ay = ac8
	az = ac9
	aA = ada
	goto h
ei:
	aVV = *(*int32)(unsafe.Add(a, uint32(yl)))
	af = 224
	ag = aVV
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = ac1
	X = yl
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = ac2
	ay = ac3
	az = ac4
	aA = ac5
	goto h
ej:
	aVU = *(*int32)(unsafe.Add(a, uint32(yk)))
	af = 223
	ag = aVU
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = acW
	X = yk
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = acX
	ay = acY
	az = acZ
	aA = ac0
	goto h
c7:
	aVT = *(*int32)(unsafe.Add(a, uint32(qu)))
	af = 218
	ag = aVT
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = yf
	X = qu
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = yg
	ay = yh
	az = yi
	aA = yj
	goto h
c8:
	yf = w
	qu = c
	yg = x
	yh = v
	yi = y
	yj = z
	goto c7
m:
	aVS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	af = 219
	ag = aVS
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = aT
	X = aQ
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = aR
	ay = aS
	az = aU
	aA = aV
	goto h
p:
	aVR = *(*int32)(unsafe.Add(a, uint32(a0)))
	af = 33
	ag = aVR
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = a5
	X = a0
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = a3
	ay = a4
	az = a6
	aA = a7
	goto h
c9:
	aVP = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	if uint32(yc) <= uint32(aVP) {
		l = yd
		b = jV
		p = qp
		q = qq
		s = ye
		h = qr
		I = qs
		J = qt
		goto d
	}
	aVQ = *(*int32)(unsafe.Add(a, uint32(jV)))
	af = 222
	ag = aVQ
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = qr
	X = jV
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = qp
	ay = qq
	az = qs
	aA = qt
	goto h
da:
	if uint32(x9) <= uint32(x8) {
		l = ya
		b = me
		p = qk
		q = ql
		s = yb
		h = qm
		I = qn
		J = qo
		goto d
	}
	aVO = *(*int32)(unsafe.Add(a, uint32(me)))
	af = 220
	ag = aVO
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = qm
	X = me
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = qk
	ay = ql
	az = qn
	aA = qo
	goto h
Z:
	aVz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hv)>>6)&33554430)+uint32(_consts[0]))))
	aVA = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aVz<<8+hv&127<<1))))
	aVB = int32(*(*uint8)(unsafe.Add(a, uint32(aVA*12)+uint32(_consts[1]))))
	x6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jU = iA
	acO = aVB
hB:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(jU) <= uint32(x6) {
		x8 = x6
		x9 = jU
		ya = aY
		me = c
		qk = x
		ql = v
		yb = aX
		qm = w
		qn = y
		qo = z
		goto da
	}
	if t != 0 {
		goto hC
	}
	acP = jU + -1
	aVC = int32(*(*uint8)(unsafe.Add(a, uint32(acP))))
	hx = aVC
	hy = acP
ae:
	aVL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hx)>>6)&33554430)+uint32(_consts[0]))))
	acU = 1
	aVM = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aVL<<8+hx&127<<(uint(acU)%32)))))
	acV = int32(*(*uint8)(unsafe.Add(a, uint32(aVM*12)+uint32(_consts[1]))))
	aVN = *(*int32)(unsafe.Add(a, uint32(acV<<2)+uint32(_consts[2])))
	if int32(uint32(aVN)>>(uint(acO)%32))&acU == 0 {
		x8 = x6
		x9 = jU
		ya = aY
		me = c
		qk = x
		ql = v
		yb = aX
		qm = w
		qn = y
		qo = z
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hy
	jU = hy
	acO = acV
	goto hB
q:
	a8 = -2
	a9 = A
	goto r
db:
	aVx = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	if uint32(x3) <= uint32(aVx) {
		l = x4
		b = jT
		p = qf
		q = qg
		s = x5
		h = qh
		I = qi
		J = qj
		goto d
	}
	aVy = *(*int32)(unsafe.Add(a, uint32(jT)))
	af = 221
	ag = aVy
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = qh
	X = jT
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = qf
	ay = qg
	az = qi
	aA = qj
	goto h
cb:
	x3 = aaK
	x4 = aY
	jT = c
	qf = x
	qg = v
	x5 = aX
	qh = w
	qi = y
	qj = z
	goto db
dc:
	aVv = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	if x0 == aVv {
		l = x1
		b = jS
		p = qa
		q = qb
		s = x2
		h = qc
		I = qd
		J = qe
		goto d
	}
	aVw = *(*int32)(unsafe.Add(a, uint32(jS)))
	af = 34
	ag = aVw
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = qc
	X = jS
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = qa
	ay = qb
	az = qd
	aA = qe
	goto h
cc:
	x0 = pi
	x1 = aY
	jS = c
	qa = x
	qb = v
	x2 = aX
	qc = w
	qd = y
	qe = z
	goto dc
ek:
	aVu = *(*int32)(unsafe.Add(a, uint32(xZ)))
	af = 20
	ag = aVu
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = acJ
	X = xZ
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = acK
	ay = acL
	az = acM
	aA = acN
	goto h
el:
	aVt = *(*int32)(unsafe.Add(a, uint32(xY)))
	af = 22
	ag = aVt
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = acG
	X = xY
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = acE
	ay = acF
	az = acH
	aA = acI
	goto h
hD:
	p8 = aT6
hE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aVq = int32(*(*uint8)(unsafe.Add(a, uint32(p8)+1)))
	aVr = int32(*(*uint8)(unsafe.Add(a, uint32(p8)+2)))
	p9 = p8 + aVq<<8 + aVr
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p9
	aVs = int32(*(*uint8)(unsafe.Add(a, uint32(p9))))
	if aVs == 120 {
		p8 = p9
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p9 + 3
	l = aY
	b = c
	p = x
	q = v
	s = aX
	h = w
	I = y
	J = z
	goto d
dd:
	aVm = *(*int32)(unsafe.Add(a, uint32(jR)+56))
	*(*int32)(unsafe.Add(a, uint32(jR)+4)) = aVm
	aVn = int32(*(*uint8)(unsafe.Add(a, uint32(p7))))
	aVo = int32(*(*uint8)(unsafe.Add(a, uint32(aVn)+uint32(_consts[3]))))
	aVp = *(*int32)(unsafe.Add(a, uint32(jR)+32))
	af = 8
	ag = p7 + aVo
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = aVp
	aj = xV
	X = jR
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = xT
	ay = xU
	az = xW
	aA = xX
	goto h
de:
	*(*int32)(unsafe.Add(a, uint32(c))) = xS + 3
	l = aY
	b = c
	p = x
	q = v
	s = aX
	h = w
	I = y
	J = z
	goto d
hF:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	aVg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aVh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aVg != aVh {
		goto hG
	}
	aVi = *(*int32)(unsafe.Add(a, uint32(c)))
	p5 = aVi
hH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aVj = int32(*(*uint8)(unsafe.Add(a, uint32(p5)+1)))
	aVk = int32(*(*uint8)(unsafe.Add(a, uint32(p5)+2)))
	p6 = p5 + aVj<<8 + aVk
	*(*int32)(unsafe.Add(a, uint32(c))) = p6
	aVl = int32(*(*uint8)(unsafe.Add(a, uint32(p6))))
	if aVl == 120 {
		p5 = p6
		goto hH
	}
	xS = p6
	goto de
em:
	aVb = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+1)))
	aVc = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+2)))
	acB = jQ + aVb<<8 + aVc
	*(*int32)(unsafe.Add(a, uint32(mc)+4)) = acB
	aVd = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	aVe = int32(*(*uint8)(unsafe.Add(a, uint32(aVd)+uint32(_consts[3]))))
	acC = jQ + aVe
	aVf = int32(*(*uint8)(unsafe.Add(a, uint32(acB))))
	if aVf != 120 {
		goto hI
	}
	af = 1
	ag = acC
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = xP
	X = mc
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = xN
	ay = xO
	az = xQ
	aA = xR
	goto h
en:
	aU9 = int32(*(*uint8)(unsafe.Add(a, uint32(xM))))
	aVa = int32(*(*uint8)(unsafe.Add(a, uint32(aU9)+uint32(_consts[3]))))
	af = 2
	ag = xM + aVa
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = acs
	aj = acw
	X = act
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = acu
	ay = acv
	az = acx
	aA = acy
	goto h
hJ:
	aU8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	acs = aU8
	act = c
	acu = x
	acv = v
	acw = w
	xM = xm
	acx = y
	acy = z
	goto en
eo:
	aU7 = int32(*(*uint8)(unsafe.Add(a, uint32(acp)+uint32(_consts[3]))))
	af = 11
	ag = acj + aU7
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = ack
	aj = aco
	X = acl
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = acm
	ay = acn
	az = acq
	aA = acr
	goto h
hK:
	aU6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	acj = lC
	ack = aU6
	acl = c
	acm = x
	acn = v
	aco = w
	acp = WP
	acq = y
	acr = z
	goto eo
ep:
	aU5 = int32(*(*uint8)(unsafe.Add(a, uint32(aca)+uint32(_consts[3]))))
	af = 3
	ag = acg + aU5
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = acb
	aj = acf
	X = acc
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = acd
	ay = ace
	az = ach
	aA = aci
	goto h
hL:
	aUY = *(*int32)(unsafe.Add(a, uint32(v)+84))
	ab8 = aUY << 2
	if ab8 == 0 {
		goto hM
	}
	ab9 = 88
	base.MemoryCopy(m, c+ab9, v+ab9, ab8)
hM:
	aUZ = *(*int32)(unsafe.Add(a, uint32(v)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aUZ
	aU0 = *(*int32)(unsafe.Add(a, uint32(v)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aU0
	aU1 = *(*int32)(unsafe.Add(a, uint32(c)))
	p3 = aU1
hN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aU2 = int32(*(*uint8)(unsafe.Add(a, uint32(p3)+1)))
	aU3 = int32(*(*uint8)(unsafe.Add(a, uint32(p3)+2)))
	p4 = p3 + aU2<<8 + aU3
	*(*int32)(unsafe.Add(a, uint32(c))) = p4
	aU4 = int32(*(*uint8)(unsafe.Add(a, uint32(p4))))
	if aU4 == 120 {
		p3 = p4
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p4 + 3
	l = aY
	b = c
	p = x
	q = v
	s = aX
	h = w
	I = y
	J = z
	goto d
eq:
	*(*int32)(unsafe.Add(a, uint32(c))) = ab7 + 3
	l = aY
	b = c
	p = x
	q = v
	s = aX
	h = w
	I = y
	J = z
	goto d
er:
	aUX = int32(*(*uint8)(unsafe.Add(a, uint32(abY)+uint32(_consts[3]))))
	af = 4
	ag = ab4 + aUX
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = abZ
	aj = ab3
	X = ab0
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = ab1
	ay = ab2
	az = ab5
	aA = ab6
	goto h
es:
	xL = *(*int32)(unsafe.Add(a, uint32(c)))
	aUT = int32(*(*uint8)(unsafe.Add(a, uint32(xL)+1)))
	aUU = int32(*(*uint8)(unsafe.Add(a, uint32(xL)+2)))
	p2 = xL + aUT<<8 + aUU
	*(*int32)(unsafe.Add(a, uint32(c))) = p2
	abX = 120
	aUV = int32(*(*uint8)(unsafe.Add(a, uint32(p2))))
	if aUV != abX {
		ab7 = p2
		goto eq
	}
	aUW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	abY = abX
	abZ = aUW
	ab0 = c
	ab1 = x
	ab2 = v
	ab3 = w
	ab4 = p2
	ab5 = y
	ab6 = z
	goto er
hO:
	aUP = *(*int32)(unsafe.Add(a, uint32(c)))
	p0 = aUP
hP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aUQ = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+1)))
	aUR = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+2)))
	p1 = p0 + aUQ<<8 + aUR
	*(*int32)(unsafe.Add(a, uint32(c))) = p1
	aUS = int32(*(*uint8)(unsafe.Add(a, uint32(p1))))
	if aUS == 120 {
		p0 = p1
		goto hP
	}
	ab7 = p1
	goto eq
et:
	abW = abT + abS
	*(*int32)(unsafe.Add(a, uint32(mb))) = abW
	aUO = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+49)))
	if aUO != 144 {
		l = abU
		b = mb
		p = xG
		q = xH
		s = abV
		h = xI
		I = xJ
		J = xK
		goto d
	}
	af = 35
	ag = abW
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 131216
	aj = xI
	X = mb
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = xG
	ay = xH
	az = xJ
	aA = xK
	goto h
D:
	aUM = *(*int32)(unsafe.Add(a, uint32(cT)))
	aUN = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	abS = aUN
	abT = aUM
	abU = eI
	mb = cT
	xG = eJ
	xH = eK
	abV = eL
	xI = eM
	xJ = eN
	xK = eO
	goto et
eu:
	aUL = int32(*(*uint8)(unsafe.Add(a, uint32(abJ)+uint32(_consts[3]))))
	af = 5
	ag = abL + aUL
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = abK&255 | 196608
	aj = abP
	X = abM
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = abN
	ay = abO
	az = abQ
	aA = abR
	goto h
hQ:
	aUJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aUK = int32(*(*uint8)(unsafe.Add(a, uint32(aUJ))))
	abJ = abF
	abK = aUK
	abL = xF
	abM = c
	abN = x
	abO = v
	abP = w
	abQ = y
	abR = z
	goto eu
aa:
	aUI = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+uint32(_consts[3]))))
	abS = aUI
	abT = ir
	abU = is
	mb = it
	xG = iu
	xH = iv
	abV = iw
	xI = ix
	xJ = iy
	xK = iz
	goto et
df:
	aUF = *(*int32)(unsafe.Add(a, uint32(c)))
	pY = aUF
hR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aUG = int32(*(*uint8)(unsafe.Add(a, uint32(pY)+1)))
	aUH = int32(*(*uint8)(unsafe.Add(a, uint32(pY)+2)))
	pZ = pY + aUG<<8 + aUH
	*(*int32)(unsafe.Add(a, uint32(c))) = pZ
	abI = int32(*(*uint8)(unsafe.Add(a, uint32(pZ))))
	if abI == 120 {
		pY = pZ
		goto hR
	}
	iq = abI
	ir = pZ
	is = aY
	it = c
	iu = x
	iv = v
	iw = aX
	ix = w
	iy = y
	iz = z
	goto aa
ev:
	aUE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aUE == 0 {
		eI = aY
		cT = c
		eJ = x
		eK = v
		eL = aX
		eM = w
		eN = y
		eO = z
		goto D
	}
	goto df
hS:
	aUC = *(*int32)(unsafe.Add(a, uint32(v)+84))
	abG = aUC << 2
	if abG == 0 {
		goto hT
	}
	abH = 88
	base.MemoryCopy(m, c+abH, v+abH, abG)
hT:
	aUD = *(*int32)(unsafe.Add(a, uint32(v)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aUD
	goto ev
hU:
	aUB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aUB != 0 {
		eI = aY
		cT = c
		eJ = x
		eK = v
		eL = aX
		eM = w
		eN = y
		eO = z
		goto D
	}
	goto df
ew:
	xE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aUx = int32(*(*uint8)(unsafe.Add(a, uint32(xE)+1)))
	aUy = int32(*(*uint8)(unsafe.Add(a, uint32(xE)+2)))
	xF = xE + aUx<<8 + aUy
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = xF
	abF = 120
	aUz = int32(*(*uint8)(unsafe.Add(a, uint32(xF))))
	if aUz == abF {
		goto hQ
	}
	aUA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aUA != 0 {
		eI = aY
		cT = c
		eJ = x
		eK = v
		eL = aX
		eM = w
		eN = y
		eO = z
		goto D
	}
	goto df
af:
	aUw = *(*int32)(unsafe.Add(a, uint32(ip)))
	af = 37
	ag = aUw + 5
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = jN
	X = ip
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = jL
	ay = jM
	az = jO
	aA = jP
	goto h
dg:
	*(*int32)(unsafe.Add(a, uint32(pX))) = xw + 3
	l = xx
	b = pX
	p = xy
	q = xz
	s = xA
	h = xB
	I = xC
	J = xD
	goto d
cd:
	v9 = o6
	gi = o7
	wa = o8
	gj = b
	wb = o9
	wc = pa
	wd = pb
	u = v9
	lu = gi
	aY = wa
	ck = gj
	w = wb
	y = wc
	z = wd
ce:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	switch lu {
	case 0:
		goto hV
	case 1:
		goto hW
	case 2:
		goto hX
	default:
	}
	VU = *(*int32)(unsafe.Add(a, uint32(ck)+56))
	aKH = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if uint32(VU) <= uint32(aKH) {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = VU
hY:
	aKI = *(*int32)(unsafe.Add(a, uint32(ck)+24))
	if aKI != 0 {
		goto hZ
	}
	a8 = u
	a9 = A
	goto r
k:
	o6 = mr
	o7 = 0
	o8 = l
	x = p
	v = q
	aX = s
	o9 = aC
	pa = I
	pb = J
	goto cd
c:
	o6 = C
	o7 = 3
	o8 = D
	x = E
	v = F
	aX = G
	o9 = H
	pa = I
	pb = J
	goto cd
e:
	C = 0
	D = L
	E = p
	F = q
	G = s
	H = N
	goto c
bv:
	C = lt
	D = l
	E = p
	F = q
	G = s
	H = ba
	goto c
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fx
	if 45 < uint32(aO) {
		goto h0
	}
	Vx = 0
h1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Vy = Vx + 1
	if uint32(cK) < uint32(Vy) {
		goto h2
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aKj = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(o2) < uint32(aKj) {
		goto h3
	}
	o3 = 0
	Vz = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Vz == o3 {
		lt = o3
		goto bv
	}
	aKk = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aKk) < uint32(o2) {
		goto h4
	}
	aKl = *(*int32)(unsafe.Add(a, uint32(o)))
	if aKl == 0 {
		lt = o3
		goto bv
	}
h4:
	VA = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = VA
	if Vz == VA {
		C = o3
		D = l
		E = p
		F = q
		G = s
		H = ba
		goto c
	}
	goto b
h5:
	Vw = bm + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Vw
	fx = eX
	v5 = Vw
	goto ex
h6:
	Vv = bm + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Vv
	aKi = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	fx = aKi
	v5 = Vv
	goto ex
I:
	oS = bi + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = oS
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dj
	if t == 0 {
		oU = oS
		cJ = dj
		goto ey
	}
	if uint32(dj) < 192 {
		oU = oS
		cJ = dj
		goto ey
	}
	if dj&32 != 0 {
		goto h7
	}
	Uo = bi + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = Uo
	aI2 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	lm = Uo
	jp = dj<<6&1984 | aI2&63
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jp
	oU = lm
	cJ = jp
ey:
	if uint32(aO) < 72 {
		goto h8
	}
	if U == 0 {
		goto ez
	}
	if uint32(cJ) < 128 {
		goto ez
	}
	aJb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cJ)>>6)&33554430)+uint32(_consts[0]))))
	aJc = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aJb<<8+cJ&127<<1))))
	aJd = *(*int32)(unsafe.Add(a, uint32(aJc*12)+uint32(_consts[4])))
	jq = aJd + cJ
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jq
	if t != 0 {
		goto ia
	}
	vU = 1
ib:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(ch) < uint32(vU) {
		goto eA
	}
	oV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJg = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(oV) < uint32(aJg) {
		goto ic
	}
	Uy = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Uy == 0 {
		goto ag
	}
	aJh = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aJh) < uint32(oV) {
		goto id
	}
	aJi = *(*int32)(unsafe.Add(a, uint32(o)))
	if aJi == 0 {
		goto ag
	}
id:
	Uz = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Uz
	if Uy == Uz {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = a2
		goto c
	}
	goto b
gL:
	aI0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aI1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Un = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = Un
	oR = aI0 | aI1<<8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = oR
	ch = oR
	bi = Un
	di = oR
	a2 = h
	goto I
gJ:
	Uk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Uk
	aIY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aIZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Ul = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = Ul
	Um = aIY | aIZ<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Um
	ch = Uk
	bi = Ul
	di = Um
	a2 = 1
	goto I
gK:
	vS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = vS
	aIW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aIX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Ui = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = Ui
	Uj = aIW | aIX<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Uj
	ch = vS
	bi = Ui
	di = Uj
	a2 = vS
	goto I
gM:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967296
	Uh = r + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Uh
	ch = 0
	bi = Uh
	di = -1
	a2 = 2
	goto I
gN:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	Uf = 1
	Ug = r + Uf
	*(*int32)(unsafe.Add(a, uint32(b))) = Ug
	ch = Uf
	bi = Ug
	di = -1
	a2 = 2
	goto I
gO:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	Ud = 1
	Ue = r + Ud
	*(*int32)(unsafe.Add(a, uint32(b))) = Ue
	ch = 0
	bi = Ue
	di = Ud
	a2 = 2
	goto I
gP:
	Ua = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Ua
	aIU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aIV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Ub = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = Ub
	Uc = aIU | aIV<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Uc
	ch = Ua
	bi = Ub
	di = Uc
	a2 = 2
	goto I
gI:
	T6 = r + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = T6
	if 71 < uint32(aO) {
		goto ie
	}
	T7 = -59
ig:
	aIS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	vR = (T7 + aIS) << 2
	T8 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T8
	T9 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T9
	aIT = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[7])))
	ch = T9
	bi = T6
	di = T8
	a2 = aIT
	goto I
eB:
	if id == li {
		l = bs
		h = bs
		goto d
	}
	if bs != 0 {
		goto ih
	}
	TO = 0
	af = ab
	ag = vG
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = TO
	aj = TO
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
ii:
	vI = 1
ij:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(id) < uint32(vI) {
		goto eB
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aIo = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cg) < uint32(aIo) {
		goto ik
	}
	TG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if TG == 0 {
		goto cg
	}
	aIp = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aIp) < uint32(cg) {
		goto il
	}
	aIq = *(*int32)(unsafe.Add(a, uint32(o)))
	if aIq == 0 {
		goto cg
	}
il:
	TH = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = TH
	if TG == TH {
		C = 0
		D = bs
		E = p
		F = q
		G = s
		H = bs
		goto c
	}
	goto b
ch:
	C = oP
	D = lj
	E = p
	F = q
	G = s
	H = lj
	goto c
eC:
	C = 0
	D = vH
	E = p
	F = q
	G = s
	H = vH
	goto c
gX:
	Tq = r + 33
	*(*int32)(unsafe.Add(a, uint32(b))) = Tq
	Tr = 1
	lh = r + Tr
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lh
	aIb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+33)))
	Ts = aIb + -98
	if 11 < uint32(Ts) {
		goto im
	}
	if int32(1)<<(uint(Ts)%32)&1855 == 0 {
		goto in
	}
	Tt = r + 34
	*(*int32)(unsafe.Add(a, uint32(b))) = Tt
	aIc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+33)))
	vE = aIc << 2
	Tu = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Tu
	Tv = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Tv
	aId = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[10])))
	vG = Tt
	bs = aId
	id = Tv
	li = Tu
eD:
	if t != 0 {
		goto ii
	}
	TA = 0
io:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	TB = TA + 1
	if uint32(id) < uint32(TB) {
		goto eB
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aIk = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(oN) < uint32(aIk) {
		goto ip
	}
	oO = 0
	TC = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if TC == oO {
		oP = oO
		lj = bs
		goto ch
	}
	aIl = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aIl) < uint32(oN) {
		goto iq
	}
	aIm = *(*int32)(unsafe.Add(a, uint32(o)))
	if aIm == 0 {
		oP = oO
		lj = bs
		goto ch
	}
iq:
	TD = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = TD
	if TC == TD {
		C = oO
		D = bs
		E = p
		F = q
		G = s
		H = bs
		goto c
	}
	goto b
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 3
	aFR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	aFS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	f5 = r + aFR<<8 + aFS
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	aFT = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	RT = aFT + -98
	if 11 < uint32(RT) {
		goto ir
	}
	if int32(1)<<(uint(RT)%32)&1855 == 0 {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f5 + 1
	aFU = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	vh = aFU << 2
	aFV = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aFV
	aFW = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aFW
	aFX = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[10])))
	dg = aFX
eE:
	RX = 0
it:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	RY = RX + 1
	vi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(vi) < uint32(RY) {
		goto iu
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cd) < uint32(aF4) {
		goto iv
	}
	ov = 0
	RZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if RZ == ov {
		oP = ov
		lj = dg
		goto ch
	}
	aF5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aF5) < uint32(cd) {
		goto iw
	}
	aF6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF6 == 0 {
		oP = ov
		lj = dg
		goto ch
	}
iw:
	R0 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R0
	if RZ == R0 {
		C = ov
		D = dg
		E = p
		F = q
		G = s
		H = dg
		goto c
	}
	goto b
gc:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aFD = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cc) < uint32(aFD) {
		goto ix
	}
	RL = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if RL == 0 {
		L = l
		N = h
		goto e
	}
	aFE = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aFE) < uint32(cc) {
		goto iy
	}
	aFF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aFF == 0 {
		L = l
		N = h
		goto e
	}
iy:
	RM = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = RM
	if RL == RM {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gd:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aFp = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cb) < uint32(aFp) {
		goto iz
	}
	RD = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if RD == 0 {
		L = l
		N = h
		goto e
	}
	aFq = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aFq) < uint32(cb) {
		goto iA
	}
	aFr = *(*int32)(unsafe.Add(a, uint32(o)))
	if aFr == 0 {
		L = l
		N = h
		goto e
	}
iA:
	RE = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = RE
	if RD == RE {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
ge:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aFb = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ca) < uint32(aFb) {
		goto iB
	}
	Rv = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Rv == 0 {
		L = l
		N = h
		goto e
	}
	aFc = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aFc) < uint32(ca) {
		goto iC
	}
	aFd = *(*int32)(unsafe.Add(a, uint32(o)))
	if aFd == 0 {
		L = l
		N = h
		goto e
	}
iC:
	Rw = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Rw
	if Rv == Rw {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gf:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aEX = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b9) < uint32(aEX) {
		goto iD
	}
	Rn = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Rn == 0 {
		L = l
		N = h
		goto e
	}
	aEY = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aEY) < uint32(b9) {
		goto iE
	}
	aEZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if aEZ == 0 {
		L = l
		N = h
		goto e
	}
iE:
	Ro = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ro
	if Rn == Ro {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gg:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aEJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b8) < uint32(aEJ) {
		goto iF
	}
	Rf = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Rf == 0 {
		L = l
		N = h
		goto e
	}
	aEK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aEK) < uint32(b8) {
		goto iG
	}
	aEL = *(*int32)(unsafe.Add(a, uint32(o)))
	if aEL == 0 {
		L = l
		N = h
		goto e
	}
iG:
	Rg = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Rg
	if Rf == Rg {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gh:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aEv = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b7) < uint32(aEv) {
		goto iH
	}
	Q7 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Q7 == 0 {
		L = l
		N = h
		goto e
	}
	aEw = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aEw) < uint32(b7) {
		goto iI
	}
	aEx = *(*int32)(unsafe.Add(a, uint32(o)))
	if aEx == 0 {
		L = l
		N = h
		goto e
	}
iI:
	Q8 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q8
	if Q7 == Q8 {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gm:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aEd = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b6) < uint32(aEd) {
		goto iJ
	}
	QT = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if QT == 0 {
		L = l
		N = h
		goto e
	}
	aEe = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aEe) < uint32(b6) {
		goto iK
	}
	aEf = *(*int32)(unsafe.Add(a, uint32(o)))
	if aEf == 0 {
		L = l
		N = h
		goto e
	}
iK:
	QU = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = QU
	if QT == QU {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gn:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aD1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b5) < uint32(aD1) {
		goto iL
	}
	QL = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if QL == 0 {
		L = l
		N = h
		goto e
	}
	aD2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aD2) < uint32(b5) {
		goto iM
	}
	aD3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD3 == 0 {
		L = l
		N = h
		goto e
	}
iM:
	QM = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = QM
	if QL == QM {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gp:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aDP = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b4) < uint32(aDP) {
		goto iN
	}
	QD = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if QD == 0 {
		L = l
		N = h
		goto e
	}
	aDQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aDQ) < uint32(b4) {
		goto iO
	}
	aDR = *(*int32)(unsafe.Add(a, uint32(o)))
	if aDR == 0 {
		L = l
		N = h
		goto e
	}
iO:
	QE = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = QE
	if QD == QE {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gq:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aDD = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b3) < uint32(aDD) {
		goto iP
	}
	Qv = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Qv == 0 {
		L = l
		N = h
		goto e
	}
	aDE = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aDE) < uint32(b3) {
		goto iQ
	}
	aDF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aDF == 0 {
		L = l
		N = h
		goto e
	}
iQ:
	Qw = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Qw
	if Qv == Qw {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gr:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aDr = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b2) < uint32(aDr) {
		goto iR
	}
	Qn = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Qn == 0 {
		L = l
		N = h
		goto e
	}
	aDs = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aDs) < uint32(b2) {
		goto iS
	}
	aDt = *(*int32)(unsafe.Add(a, uint32(o)))
	if aDt == 0 {
		L = l
		N = h
		goto e
	}
iS:
	Qo = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Qo
	if Qn == Qo {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gl:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aCU = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b1) < uint32(aCU) {
		goto iT
	}
	P8 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if P8 == 0 {
		L = l
		N = h
		goto e
	}
	aCV = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aCV) < uint32(b1) {
		goto iU
	}
	aCW = *(*int32)(unsafe.Add(a, uint32(o)))
	if aCW == 0 {
		L = l
		N = h
		goto e
	}
iU:
	P9 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = P9
	if P8 == P9 {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gs:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aCb = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bZ) < uint32(aCb) {
		goto iV
	}
	PB = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if PB == 0 {
		L = l
		N = h
		goto e
	}
	aCc = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aCc) < uint32(bZ) {
		goto iW
	}
	aCd = *(*int32)(unsafe.Add(a, uint32(o)))
	if aCd == 0 {
		L = l
		N = h
		goto e
	}
iW:
	PC = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = PC
	if PB == PC {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
ah:
	Fb = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e1 + Fb
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	if uint32(Fb) < uint32((bb+-15)&255) {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e1 + 2
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e1 + 3
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e2
	if aD == 0 {
		aE = cG
		goto l
	}
	switch cG {
	case 0:
		goto iY
	case 1:
		goto iZ
	case 2:
		goto i0
	case 3:
		goto i1
	case 4:
		goto i2
	case 5:
		goto i3
	case 6:
		goto i4
	case 7, 8:
		goto i5
	case 9:
		goto i6
	case 10:
		goto i7
	case 11:
		goto i8
	case 12:
		goto i9
	case 13:
		goto ja
	default:
		a8 = dm
		a9 = A
		goto r
	}
gS:
	anC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	anD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Fa = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = Fa
	sj = anC | anD<<8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = sj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = sj
	e1 = Fa
	aD = sj
	aB = h
	goto ah
gR:
	E8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E8
	anz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	anA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = anz<<8 | anA
	anB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	E9 = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = E9
	e1 = E9
	aD = E8
	aB = base.B2i32(anB != 92)
	goto ah
eF:
	*(*int32)(unsafe.Add(a, uint32(b))) = si
	e1 = si
	aD = 0
	aB = 2
	goto ah
gT:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967296
	si = r + 1
	goto eF
gU:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	E6 = 1
	E7 = r + E6
	*(*int32)(unsafe.Add(a, uint32(b))) = E7
	e1 = E7
	aD = E6
	aB = 2
	goto ah
gV:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	si = r + 1
	goto eF
gW:
	E4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E4
	anw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	anx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	E5 = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = E5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = anw | anx<<8
	e1 = E5
	aD = E4
	aB = 2
	goto ah
gQ:
	E2 = r + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E2
	ant = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	sh = ant << 2
	anu = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = anu
	E3 = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E3
	anv = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[13])))
	e1 = E2
	aD = E3
	aB = anv
	goto ah
dh:
	amQ = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	switch amQ + -98 {
	case 0, 1, 2, 3, 4, 5:
		goto jb
	case 6, 7:
		goto jc
	default:
	}
	amX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = d - 1
	EE = Fn5534(m, amX, sb, b, e, A+12)
	a = m.M
	d = m.StepsLeft
	if EE == 0 {
		goto jd
	}
	if EE < 1 {
		goto je
	}
	EF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = EF
	EH = EF
jf:
	EI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if EI == 0 {
		aC = h
		goto k
	}
	amZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(amZ) < uint32(EH) {
		goto jg
	}
	am0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if am0 == 0 {
		aC = h
		goto k
	}
jg:
	EJ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = EJ
	if EI == EJ {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto q
g0:
	r7 = base.B2i32(aO == 116)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r7
	amF = *(*int32)(unsafe.Add(a, uint32(e)+68))
	amG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+66)))
	amH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	amI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	amJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	amK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	r8 = r + 5
	*(*int32)(unsafe.Add(a, uint32(b))) = r8
	EA = 8
	r9 = amJ | amK<<(uint(EA)%32)
	nj = amF + amG*(amH|amI<<(uint(EA)%32))
jh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if r9 < 1 {
		e0 = r8
		sb = r7
		goto dh
	}
	amL = int32(*(*uint8)(unsafe.Add(a, uint32(nj)+1)))
	amM = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	sa = amL<<1 | amM<<9 + -2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sa
	amN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(amN) <= uint32(sa) {
		goto ji
	}
	amO = *(*int32)(unsafe.Add(a, uint32(b+88+sa<<2)))
	if amO != -1 {
		e0 = r8
		sb = r7
		goto dh
	}
ji:
	amP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+66)))
	r9 = r9 + -1
	nj = nj + amP
	goto jh
gZ:
	Ey = base.B2i32(aO == 114)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ey
	amD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	amE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Ez = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = Ez
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = amD<<1 | amE<<9 + -2
	e0 = Ez
	sb = Ey
	goto dh
hf:
	Ex = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Ex
	af = 9
	ag = Ex
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
hg:
	Ew = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Ew
	nh = Ew
jj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	amA = int32(*(*uint8)(unsafe.Add(a, uint32(nh)+1)))
	amB = int32(*(*uint8)(unsafe.Add(a, uint32(nh)+2)))
	ni = nh + amA<<8 + amB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ni
	amC = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	if amC == 120 {
		nh = ni
		goto jj
	}
	af = 10
	ag = ni + 3
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
hu:
	Ev = r + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Ev
	nf = Ev
jk:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	amx = int32(*(*uint8)(unsafe.Add(a, uint32(nf)+1)))
	amy = int32(*(*uint8)(unsafe.Add(a, uint32(nf)+2)))
	ng = nf + amx<<8 + amy
	*(*int32)(unsafe.Add(a, uint32(b))) = ng
	amz = int32(*(*uint8)(unsafe.Add(a, uint32(ng))))
	if amz == 120 {
		nf = ng
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ng + 3
	goto d
di:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ne
	p7 = ne
	jR = b
	xT = p
	xU = q
	xV = h
	xW = I
	xX = J
	goto dd
dj:
	amv = int32(*(*uint8)(unsafe.Add(a, uint32(kn)+3)))
	amw = int32(*(*uint8)(unsafe.Add(a, uint32(kn)+4)))
	r6 = amv<<8 | amw | 65536
	ne = kn
	goto di
hh:
	Et = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Et
	nd = r + Et
	*(*int32)(unsafe.Add(a, uint32(b))) = nd
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if Eu == 138 {
		kn = nd
		goto dj
	}
	if Eu != 143 {
		r6 = 131072
		ne = nd
		goto di
	}
	kn = nd
	goto dj
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	r6 = 131072
	ne = r
	goto di
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kn = r
	goto dj
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nc
	acs = nc
	act = b
	acu = p
	acv = q
	acw = h
	xM = r
	acx = I
	acy = J
	goto en
ha:
	amt = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if amt != 0 {
		goto jl
	}
	amu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if amu != 0 {
		acz = l
		mc = b
		xN = p
		xO = q
		acA = s
		xP = h
		jQ = r
		xQ = I
		xR = J
		goto em
	}
jl:
	nc = 0
	goto dk
hc:
	amr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	ams = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	nc = amr<<8 | ams | 65536
	goto dk
g9:
	nc = aO | 131072
	goto dk
g1:
	amc = *(*int32)(unsafe.Add(a, uint32(e)+72))
	amd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ame = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	Ep = amd<<8 | ame
	km = amc + Ep
	if Ep != 0 {
		goto jm
	}
	nb = 262144
jn:
	amh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if amh == -1 {
		goto bw
	}
	Eq = b
jo:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+80))
	if Er == -1 {
		goto bw
	}
	ami = *(*int32)(unsafe.Add(a, uint32(O)+24))
	Es = ami + Er
	r5 = Es + Q
	amj = *(*int32)(unsafe.Add(a, uint32(Es)+28))
	if amj != nb {
		Eq = r5
		goto jo
	}
	amk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aml = *(*int32)(unsafe.Add(a, uint32(r5)+56))
	if amk != aml {
		goto bw
	}
	amm = *(*int32)(unsafe.Add(a, uint32(e)+100))
	amn = *(*int32)(unsafe.Add(a, uint32(r5)+68))
	if amm != amn {
		goto bw
	}
	amo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+126)))
	if amo&4 != 0 {
		goto bw
	}
	a8 = -52
	a9 = A
	goto r
g7:
	Eo = aO | 131072
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Eo
	amb = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aca = amb
	acb = Eo
	acc = b
	acd = p
	ace = q
	acf = h
	acg = r
	ach = I
	aci = J
	goto ep
g8:
	En = aO | 131072
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = En
	ama = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	abY = ama
	abZ = En
	ab0 = b
	ab1 = p
	ab2 = q
	ab3 = h
	ab4 = r
	ab5 = I
	ab6 = J
	goto er
g2:
	m.StepsLeft = d - 1
	r4 = Fn5533(m, b, e, A+12)
	a = m.M
	d = m.StepsLeft
	al7 = m.ExcPending
	if al7 != 0 {
		goto ci
	}
	if 0 < r4 {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	if 0 <= r4 {
		goto jp
	}
	C = r4
	D = l
	E = p
	F = q
	G = s
	H = h
	goto c
he:
	alC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	alD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	rY = alC<<8 | alD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rY
	alE = int32(*(*uint8)(unsafe.Add(a, uint32(r+rY))))
	if alE == 120 {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rY + -3
jq:
	D8 = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = D8
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if D9&254 != 118 {
		r1 = D9
		bf = D8
		goto eG
	}
	m.StepsLeft = d - 1
	rZ = Fn5533(m, b, e, A+12)
	a = m.M
	d = m.StepsLeft
	alF = m.ExcPending
	if alF != 0 {
		goto ci
	}
	if 0 < rZ {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	if 0 <= rZ {
		goto jr
	}
	C = rZ
	D = l
	E = p
	F = q
	G = s
	H = h
	goto c
g5:
	alv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	alw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	rU = alv<<8 | alw
	if t == 0 {
		goto js
	}
	rV = rU
jt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	rW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if rV == 0 {
		rX = rW
		goto eH
	}
	alx = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if uint32(rW) <= uint32(alx) {
		aC = h
		goto k
	}
	D4 = -1
	m7 = rW + D4
ju:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m7
	aly = int32(*(*int8)(unsafe.Add(a, uint32(m7))))
	if aly < -64 {
		m7 = m7 + -1
		goto ju
	}
	rV = rV + D4
	goto jt
g6:
	alo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	D0 = 8
	alp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	rQ = alo<<(uint(D0)%32) | alp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rQ
	alq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	alr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m5
	m6 = alq | alr<<(uint(D0)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = m6
	if t == 0 {
		goto jv
	}
	kj = 0
	rR = m5
jw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(m6) <= uint32(kj) {
		ip = b
		jL = p
		jM = q
		jN = h
		jO = I
		jP = J
		goto af
	}
	als = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if rR == als {
		goto jx
	}
	kk = rR + -1
jy:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kk
	alt = int32(*(*int8)(unsafe.Add(a, uint32(kk))))
	if alt < -64 {
		kk = kk + -1
		goto jy
	}
	kj = kj + 1
	rR = kk + 0
	goto jw
g3:
	m4 = r
jz:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	all = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+1)))
	alm = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+2)))
	rP = m4 + all<<8 + alm
	*(*int32)(unsafe.Add(a, uint32(b))) = rP
	aln = int32(*(*uint8)(unsafe.Add(a, uint32(rP))))
	if aln == 120 {
		m4 = rP
		goto jz
	}
	p = r
	goto d
g4:
	if p != 0 {
		goto jA
	}
	Dh = r
jB:
	ajR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ajS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	iH = r - (ajR<<8 | ajS)
	hI = iH
jC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ajT = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+1)))
	ajU = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+2)))
	Di = hI + ajT<<8 + ajU
	if Di != Dh {
		hI = Di
		goto jC
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	switch Dj + -135 {
	case 0, 4:
		Dm = Dj
		cL = 0
		fP = s
		goto eI
	default:
	}
	ajV = *(*int32)(unsafe.Add(a, uint32(O)+24))
	ajW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mR = ajV + ajW
	iI = mR + Q
	ajX = *(*int32)(unsafe.Add(a, uint32(iI)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ajX
	ajY = int32(*(*uint16)(unsafe.Add(a, uint32(mR)+30)))
	if ajY<<16 != 196608 {
		goto jD
	}
	ajZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Dk = ajZ << 2
	if Dk == 0 {
		goto jE
	}
	Dl = 88
	base.MemoryCopy(m, iI+Dl, b+Dl, Dk)
jE:
	aj0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(iI)+84)) = aj0
	aj1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(iI)+64)) = aj1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - iI
	m3 = mR
dl:
	C = 1
	D = l
	E = 0
	F = q
	G = m3
	H = h
	goto c
gv:
	ajO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajP = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if ajO != ajP {
		aC = h
		goto k
	}
	ajQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if ajQ&1 != 0 {
		aC = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
f8:
	ajM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajN = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if ajM != ajN {
		aC = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
dP:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iG = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(iG) <= uint32(bu) {
		goto eJ
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if C0 == 0 {
		goto jF
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if B == 0 {
		fO = ds
		goto ai
	}
	if uint32(ds) < 192 {
		fO = ds
		goto ai
	}
	ajp = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+1)))
	kf = ajp & 63
	if ds&32 != 0 {
		goto jG
	}
	fO = ds<<6&1984 | kf
ai:
	if C0 != 2 {
		goto jH
	}
	C5 = 1
	switch fO + -10 {
	case 0:
		gx = C5
		goto J
	default:
		Da = 0
	case 3:
		goto jI
	}
jJ:
	Db = Da
jK:
	if Db == 0 {
		goto cj
	}
	ajz = *(*int32)(unsafe.Add(a, uint32(K)))
	ajA = *(*int32)(unsafe.Add(a, uint32(i)))
	ajB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ry = ajA
	rz = ajB
	rA = ajz
eK:
	if rz == ry-rA {
		goto eJ
	}
cj:
	Dc = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Dc == 0 {
		aC = h
		goto k
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajG = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(Dd+1) < uint32(ajG) {
		aC = h
		goto k
	}
	ajH = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if ajH != 0 {
		aC = h
		goto k
	}
	ajI = *(*int32)(unsafe.Add(a, uint32(K)))
	if ajI != 2 {
		aC = h
		goto k
	}
	ajJ = int32(*(*uint8)(unsafe.Add(a, uint32(Dd))))
	ajK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if ajJ != ajK {
		aC = h
		goto k
	}
	De = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = De
	if Dc == De {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto q
dQ:
	ajm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajn = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if uint32(ajm) < uint32(ajn) {
		aC = h
		goto k
	}
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if CX == 0 {
		CZ = r
		goto jL
	}
	CY = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = CY
	if CX != CY {
		goto q
	}
	ajo = *(*int32)(unsafe.Add(a, uint32(b)))
	CZ = ajo
jL:
	*(*int32)(unsafe.Add(a, uint32(b))) = CZ + 1
	goto d
gt:
	ajk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if ajk&2 != 0 {
		aC = h
		goto k
	}
	ajl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	if ajl&16 == 0 {
		goto dP
	}
	goto dQ
gw:
	iF = *(*int32)(unsafe.Add(a, uint32(e)+76))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if ai1&1 == 0 {
		goto jM
	}
	if gu == iF {
		aC = h
		goto k
	}
jM:
	if gu == iF {
		mQ = r
		goto dm
	}
	ai2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if gu != ai2 {
		goto jN
	}
	ai3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+130)))
	if ai3&32 == 0 {
		aC = h
		goto k
	}
jN:
	CJ = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if CJ == 0 {
		goto jO
	}
	if uint32(gu) <= uint32(iF) {
		aC = h
		goto k
	}
	if B == 0 {
		goto jP
	}
	fL = gu
jQ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gv = fL + -1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	if dr&192 == 128 {
		fL = gv
		goto jQ
	}
	if uint32(dr) < 192 {
		fM = gv
		fN = dr
		goto aj
	}
	ai4 = int32(*(*uint8)(unsafe.Add(a, uint32(fL+0))))
	ke = ai4 & 63
	if dr&32 != 0 {
		goto jR
	}
	fM = gv
	fN = dr<<6&1984 | ke
aj:
	if CJ != 2 {
		goto jS
	}
	CP = 1
	switch fN + -10 {
	case 0:
		goto jT
	default:
		CU = 0
	case 3:
		gw = CP
		goto K
	}
jU:
	CV = CU
jV:
	if CV == 0 {
		aC = h
		goto k
	}
	ajf = *(*int32)(unsafe.Add(a, uint32(b)))
	mQ = ajf
dm:
	*(*int32)(unsafe.Add(a, uint32(b))) = mQ + 1
	goto d
gu:
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mP = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(mP) <= uint32(by) {
		goto jW
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if Cr == 0 {
		goto jX
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if B == 0 {
		fK = dq
		goto ak
	}
	if uint32(dq) < 192 {
		fK = dq
		goto ak
	}
	aiE = int32(*(*uint8)(unsafe.Add(a, uint32(by)+1)))
	kd = aiE & 63
	if dq&32 != 0 {
		goto jY
	}
	fK = dq<<6&1984 | kd
ak:
	if Cr != 2 {
		goto jZ
	}
	Cw = 1
	switch fK + -10 {
	case 0:
		gt = Cw
		goto L
	default:
		CB = 0
	case 3:
		goto j0
	}
j1:
	CC = CB
j2:
	if CC == 0 {
		goto ck
	}
bx:
	ai0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai0 + 1
	goto d
f9:
	aiB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	aiD = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if aiB != aiC+aiD {
		aC = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
ga:
	aiA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aiA
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
gb:
	B9 = 0
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahY = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if rm == ahY {
		mN = aO
		ka = B9
		goto dn
	}
	if t == 0 {
		goto j3
	}
	fH = rm
j4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gq = fH + -1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if do&192 == 128 {
		fH = gq
		goto j4
	}
	if uint32(do) < 192 {
		fI = do
		gr = gq
		goto al
	}
	ahZ = int32(*(*uint8)(unsafe.Add(a, uint32(fH+0))))
	j8 = ahZ & 63
	if do&32 != 0 {
		goto j5
	}
	fI = do<<6&1984 | j8
	gr = gq
al:
	ah8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ah8) <= uint32(gr) {
		j9 = aO
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gr
	ah9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	j9 = ah9
j6:
	if 1 < uint32((j9+87)&255) {
		goto j7
	}
	aia = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(fI)>>6)&33554430)+uint32(_consts[0]))))
	Cf = 1
	aib = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aia<<8+fI&127<<(uint(Cf)%32)))))
	Cg = 12
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(aib*Cg)+uint32(_consts[14]))))
	aic = *(*int32)(unsafe.Add(a, uint32(ro<<2)+uint32(_consts[15])))
	mN = j9
	ka = base.B2i32(ro == 16) | (base.B2i32(ro == Cg) | base.B2i32(aic&-3 == Cf))
dn:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rp = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dp) < uint32(rp) {
		goto j8
	}
	mO = 0
	Ch = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ch == mO {
		hH = mO
		goto by
	}
	aif = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aif) < uint32(dp) {
		goto j9
	}
	aig = *(*int32)(unsafe.Add(a, uint32(o)))
	if aig == 0 {
		hH = mO
		goto by
	}
j9:
	Ci = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ci
	if Ch != Ci {
		goto q
	}
	hH = mO
by:
	Cq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Cq + 1
	aiy = int32(*(*uint8)(unsafe.Add(a, uint32(Cq))))
	if aiy == 5 {
		goto ka
	}
	aiz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if aiz != 170 {
		goto kb
	}
ka:
	if hH != ka {
		goto d
	}
	C = 0
	D = l
	E = p
	F = q
	G = s
	H = h
	goto c
hi:
	B8 = r + 2
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = B8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B8
	rl = *(*int32)(unsafe.Add(a, uint32(b)))
	ahV = int32(*(*uint8)(unsafe.Add(a, uint32(rl))))
	ahW = int32(*(*uint8)(unsafe.Add(a, uint32(ahV)+uint32(_consts[3]))))
	ahX = int32(*(*uint8)(unsafe.Add(a, uint32(rl)+1)))
	af = 12
	ag = rl + ahW + ahX
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
hp:
	ahU = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	af = 13
	ag = r + ahU
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
hq:
	B7 = r + 2
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = B7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B7
	rk = *(*int32)(unsafe.Add(a, uint32(b)))
	ahR = int32(*(*uint8)(unsafe.Add(a, uint32(rk))))
	ahS = int32(*(*uint8)(unsafe.Add(a, uint32(ahR)+uint32(_consts[3]))))
	ahT = int32(*(*uint8)(unsafe.Add(a, uint32(rk)+1)))
	af = 36
	ag = rk + ahS + ahT
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
hj:
	ahQ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	af = 14
	ag = r + ahQ
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
hk:
	B6 = r + 2
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = B6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B6
	rj = *(*int32)(unsafe.Add(a, uint32(b)))
	ahN = int32(*(*uint8)(unsafe.Add(a, uint32(rj))))
	ahO = int32(*(*uint8)(unsafe.Add(a, uint32(ahN)+uint32(_consts[3]))))
	ahP = int32(*(*uint8)(unsafe.Add(a, uint32(rj)+1)))
	af = 15
	ag = rj + ahO + ahP
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
hl:
	ahM = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	af = 16
	ag = r + ahM
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
hm:
	ahH = *(*int32)(unsafe.Add(a, uint32(e)+132))
	B4 = ahH + 1
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = B4
	j7 = *(*int32)(unsafe.Add(a, uint32(b)))
	ahI = int32(*(*uint8)(unsafe.Add(a, uint32(j7))))
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(ahI)+uint32(_consts[3]))))
	ahJ = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if uint32(ahJ) < uint32(B4) {
		goto kc
	}
	ahK = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j7 + B5 + ahK
	goto d
hn:
	ahG = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	af = 18
	ag = r + ahG
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
ho:
	B3 = r + 2
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = B3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B3
	ri = *(*int32)(unsafe.Add(a, uint32(b)))
	ahD = int32(*(*uint8)(unsafe.Add(a, uint32(ri))))
	ahE = int32(*(*uint8)(unsafe.Add(a, uint32(ahD)+uint32(_consts[3]))))
	ahF = int32(*(*uint8)(unsafe.Add(a, uint32(ri)+1)))
	af = 19
	ag = ri + ahE + ahF
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
M:
	if t == 0 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if uint32(eX) < 192 {
		goto h5
	}
	ahh = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	j6 = ahh & 63
	if eX&32 != 0 {
		goto kd
	}
	hE = eX<<6&1984 | j6
	iE = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iE
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + iE
	if uint32(aO) < 46 {
		goto eL
	}
	ahp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hE)>>6)&33554430)+uint32(_consts[0]))))
	ahq = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+ahp<<8+hE&127<<1))))
	Bs = *(*int32)(unsafe.Add(a, uint32(ahq*12)+uint32(_consts[4])))
	if Bs == 0 {
		goto eL
	}
	Bt = Bs + hE
	Bu = b + 50
	qV = 0
	Bv = *(*int32)(unsafe.Add(a, _consts[20]))
	if qV < Bv {
		goto ke
	}
	qW = qV
kf:
	mF = qV
	qX = 10181840
kg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if qW == mF {
		mG = qW
		goto kh
	}
	ahr = *(*int32)(unsafe.Add(a, uint32(qX)))
	if ahr < Bt {
		goto ki
	}
	mG = mF
kh:
	mH = Bt
	mI = mG
kj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if mI < 1 {
		goto kk
	}
	ahs = mH&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Bu+mI))) = uint8(ahs)
	mH = int32(uint32(mH) >> 6)
	mI = mI + -1
	goto kj
gA:
	Bj = r + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Bj
	if uint32(aO) < 46 {
		goto kl
	}
	Bk = -46
km:
	ahf = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	qT = (Bk + ahf) << 2
	Bl = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Bl
	Bm = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Bm
	ahg = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[7])))
	cK = Bm
	bm = Bj
	eW = Bl
	ba = ahg
	goto M
gG:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	Bh = 1
	Bi = r + Bh
	*(*int32)(unsafe.Add(a, uint32(b))) = Bi
	cK = 0
	bm = Bi
	eW = Bh
	ba = 2
	goto M
gF:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	Bf = 1
	Bg = r + Bf
	*(*int32)(unsafe.Add(a, uint32(b))) = Bg
	cK = Bf
	bm = Bg
	eW = -1
	ba = 2
	goto M
gE:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967296
	Be = r + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Be
	cK = 0
	bm = Be
	eW = -1
	ba = 2
	goto M
gC:
	qS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qS
	ahd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	ahe = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Bc = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = Bc
	Bd = ahd | ahe<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Bd
	cK = qS
	bm = Bc
	eW = Bd
	ba = qS
	goto M
gB:
	A9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A9
	ahb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	ahc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Ba = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = Ba
	Bb = ahb | ahc<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Bb
	cK = A9
	bm = Ba
	eW = Bb
	ba = 1
	goto M
gH:
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A6
	ag9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aha = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	A7 = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = A7
	A8 = ag9 | aha<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A8
	cK = A6
	bm = A7
	eW = A8
	ba = 2
	goto M
gD:
	ag7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	ag8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	A5 = r + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = A5
	mE = ag7 | ag8<<8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mE
	cK = mE
	bm = A5
	eW = mE
	ba = h
	goto M
gz:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agA = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bl) < uint32(agA) {
		goto kn
	}
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if AM == 0 {
		L = l
		N = h
		goto e
	}
	agB = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(agB) < uint32(bl) {
		goto ko
	}
	agC = *(*int32)(unsafe.Add(a, uint32(o)))
	if agC == 0 {
		L = l
		N = h
		goto e
	}
ko:
	AN = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = AN
	if AM == AN {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gy:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	af1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bd) < uint32(af1) {
		goto kp
	}
	At = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if At == 0 {
		L = l
		N = h
		goto e
	}
	af2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(af2) < uint32(bd) {
		goto kq
	}
	af3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if af3 == 0 {
		aC = h
		goto k
	}
kq:
	Au = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Au
	if At == Au {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gx:
	if t == 0 {
		goto kr
	}
	qJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qJ
	*(*int32)(unsafe.Add(a, uint32(b))) = r + qJ
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if uint32(j0) < 192 {
		qK = qJ
		goto ks
	}
	if j0&32 != 0 {
		goto kt
	}
	j1 = 2
do:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j1
	qK = j1
ks:
	Am = *(*int32)(unsafe.Add(a, uint32(i)))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(Am-mw) < uint32(qK) {
		goto ku
	}
	qL = mw
	mx = qK + -1
	my = r + 2
kv:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	An = -1
	if mx == An {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = my
	afS = int32(*(*uint8)(unsafe.Add(a, uint32(my+An))))
	Ao = qL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ao
	afT = int32(*(*uint8)(unsafe.Add(a, uint32(qL))))
	if afS != afT {
		aC = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mx
	qL = Ao
	mx = mx + -1
	my = my + 1
	goto kv
gk:
	qI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afP = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(qI) < uint32(afP) {
		goto kw
	}
	Ai = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ai == 0 {
		aC = h
		goto k
	}
	afQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(afQ) < uint32(qI) {
		goto kx
	}
	afR = *(*int32)(unsafe.Add(a, uint32(o)))
	if afR == 0 {
		aC = h
		goto k
	}
kx:
	Aj = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Aj
	if Ai == Aj {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
ab:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(qH) < uint32(hA) {
		goto ky
	}
	Ae = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ae == 0 {
		aC = h
		goto k
	}
	afK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(afK) < uint32(qH) {
		goto kz
	}
	afL = *(*int32)(unsafe.Add(a, uint32(o)))
	if afL == 0 {
		aC = h
		goto k
	}
kz:
	Af = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Af
	if Ae == Af {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
gj:
	afJ = *(*int32)(unsafe.Add(a, uint32(i)))
	hA = afJ
	goto ab
gi:
	gm = *(*int32)(unsafe.Add(a, uint32(e)+84))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zY = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if zY == 0 {
		goto kA
	}
	if uint32(gm) <= uint32(bz) {
		eQ = gm
		goto cm
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if B == 0 {
		fG = dn
		goto am
	}
	if uint32(dn) < 192 {
		fG = dn
		goto am
	}
	afq = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	jZ = afq & 63
	if dn&32 != 0 {
		goto kB
	}
	fG = dn<<6&1984 | jZ
am:
	if zY != 2 {
		goto kC
	}
	z3 = 1
	switch fG + -10 {
	case 0:
		gn = z3
		goto N
	default:
		z8 = 0
	case 3:
		goto kD
	}
kE:
	z9 = z8
kF:
	if z9 != 0 {
		aC = h
		goto k
	}
	afA = *(*int32)(unsafe.Add(a, uint32(i)))
	eQ = afA
cm:
	Ab = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ab == 0 {
		hA = eQ
		goto ab
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ac != eQ+-1 {
		hA = eQ
		goto ab
	}
	afF = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if afF != 0 {
		hA = eQ
		goto ab
	}
	afG = *(*int32)(unsafe.Add(a, uint32(K)))
	if afG != 2 {
		hA = eQ
		goto ab
	}
	afH = int32(*(*uint8)(unsafe.Add(a, uint32(Ac))))
	afI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if afH != afI {
		hA = eQ
		goto ab
	}
	Ad = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ad
	if Ab == Ad {
		hA = eQ
		goto ab
	}
	goto b
dO:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if mu != afc {
		goto eM
	}
	zS = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if zS&4 != 0 {
		aC = h
		goto k
	}
	if zS&8 == 0 {
		goto eM
	}
	afd = *(*int32)(unsafe.Add(a, uint32(e)+76))
	afe = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if mu == afd+afe {
		aC = h
		goto k
	}
eM:
	aff = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aff) <= uint32(mu) {
		goto eN
	}
	afg = *(*int32)(unsafe.Add(a, uint32(e)+128))
	afh = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if (afg|afh)&536870912 == 0 {
		goto eN
	}
	qC = 0
	if aO == qC {
		C = qC
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	a8 = qC
	a9 = A
	goto r
hr:
	ae5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae5 == -1 {
		goto dO
	}
	zQ = b
kG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+80))
	if zR == -1 {
		a8 = dm
		a9 = A
		goto r
	}
	ae6 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	qB = ae6 + zR
	hz = qB + Q
	ae7 = int32(*(*uint16)(unsafe.Add(a, uint32(qB)+30)))
	if ae7<<16 != 262144 {
		zQ = hz
		goto kG
	}
	ae8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(hz)+56)) = ae8
	ae9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(hz)+64)) = ae9
	afa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(hz)+60)) = afa
	afb = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = afb + 3
	b = hz
	s = qB
	goto d
hs:
	zO = -999
	zP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae4 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if uint32(ae4) < uint32(zP) {
		goto kH
	}
	C = zO
	D = l
	E = p
	F = b
	G = s
	H = h
	goto c
ht:
	aeS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aeS != -1 {
		qA = s
		goto eO
	}
	aeT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	aeU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	ms = aeT<<8 | aeU
	zI = b
kI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+80))
	if zJ == -1 {
		a8 = dm
		a9 = A
		goto r
	}
	aeV = *(*int32)(unsafe.Add(a, uint32(O)+24))
	mt = aeV + zJ
	zK = mt + Q
	aeW = *(*int32)(unsafe.Add(a, uint32(mt)+28))
	if aeW != ms|65536 {
		zI = zK
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ms
	zL = b + 88
	zM = ms << 1
	zN = zM + -2
	aeX = *(*int32)(unsafe.Add(a, uint32(zK)+56))
	aeY = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(zL+zN<<2))) = aeX - aeY
	aeZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae0 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(zL+ms<<3+-4))) = aeZ - ae0
	ae1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(zN) < uint32(ae1) {
		qA = mt
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zM
	qA = mt
eO:
	ae2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ae3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae2)+uint32(_consts[3]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = r + ae3
	s = qA
	goto d
kH:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = zP
	C = zO
	D = l
	E = p
	F = b
	G = s
	H = h
	goto c
eN:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = mu
	afi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = afi
	afj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = afj
	zT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afk = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if uint32(zT) <= uint32(afk) {
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = zT
kJ:
	afl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	afm = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = afl - afm
	afn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afo = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = afn - afo
	zU = int32(*(*uint16)(unsafe.Add(a, uint32(O)+50)))
	if uint32(S) < uint32(zU) {
		goto kK
	}
	qD = zU
kL:
	zV = qD << 3
	zW = zV + -8
	if zW == 0 {
		goto kM
	}
	base.MemoryCopy(m, O+64, b+88, zW)
kM:
	qE = zV + O + 52
	qF = qD<<1 + -1
kN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	afp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(afp+2) <= uint32(qF) {
		goto kO
	}
	a8 = 1
	a9 = A
	goto r
kK:
	qD = S + 1
	goto kL
kO:
	zX = -1
	*(*int32)(unsafe.Add(a, uint32(qE))) = zX
	qE = qE + -4
	qF = qF + zX
	goto kN
kA:
	Aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(gm-Aa) < uint32(bz) {
		eQ = gm
		goto cm
	}
	afB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	afC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if afB != afC {
		eQ = gm
		goto cm
	}
	if Aa == 1 {
		aC = h
		goto k
	}
	afD = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	afE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if afD == afE {
		aC = h
		goto k
	}
	eQ = gm
	goto cm
kB:
	if dn&16 == 0 {
		afr = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+2)))
		fG = jZ<<6 | dn<<12&61440 | afr&63
		goto am
	}
	if dn&8 == 0 {
		afs = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+2)))
		zZ = 63
		aft = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+3)))
		fG = jZ<<12 | dn<<18&1835008 | afs&zZ<<6 | aft&zZ
		goto am
	}
	afu = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	qG = 63
	z0 = afu & qG
	afv = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+3)))
	z1 = afv & qG
	afw = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+2)))
	z2 = afw & qG
	if dn&4 == 0 {
		fG = jZ<<18 | dn<<24&50331648 | z2<<12 | z1<<6 | z0
		goto am
	}
	afx = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+5)))
	fG = jZ<<24 | dn<<30&1073741824 | z2<<18 | z1<<12 | z0<<6 | afx&63
	goto am
N:
	*(*int32)(unsafe.Add(a, uint32(K))) = gn
	z8 = 1
	goto kE
kC:
	z5 = 1
	switch fG + -10 {
	case 0, 1, 2:
		gn = z5
		goto N
	case 3:
		goto kP
	default:
	}
	if uint32(fG+-8232) < 2 {
		goto kQ
	}
	if fG == 133 {
		goto kR
	}
	z9 = 0
	goto kF
kD:
	if uint32(gm+-1) <= uint32(bz) {
		gn = z3
		goto N
	}
	afy = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	if afy == 10 {
		goto kS
	}
	z4 = 1
kT:
	gn = z4
	goto N
kS:
	z4 = 2
	goto kT
kQ:
	gn = 3
	goto N
kR:
	if B != 0 {
		goto kU
	}
	z7 = 1
kV:
	gn = z7
	goto N
kP:
	if uint32(gm+-1) <= uint32(bz) {
		gn = z5
		goto N
	}
	afz = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	if afz == 10 {
		goto kW
	}
	z6 = 1
kX:
	gn = z6
	goto N
kW:
	z6 = 2
	goto kX
kU:
	z7 = 2
	goto kV
ky:
	Ag = qH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ag
	if t == 0 {
		goto eP
	}
	mv = Ag
kY:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	afM = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(afM) <= uint32(mv) {
		goto eP
	}
	afN = int32(*(*int8)(unsafe.Add(a, uint32(mv))))
	if !(-65 < afN) {
		Ah = mv + 1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ah
		mv = Ah
		goto kY
	}
eP:
	afO = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = afO + 1
	goto d
kw:
	Ak = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + Ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qI + Ak
	goto d
kr:
	j2 = 0
	afW = *(*int32)(unsafe.Add(a, uint32(i)))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if j2 < afW-mz {
		goto kZ
	}
	Ar = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ar == 0 {
		C = j2
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	afX = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(afX) < uint32(mz) {
		goto k0
	}
	afY = *(*int32)(unsafe.Add(a, uint32(o)))
	if afY == 0 {
		C = j2
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
k0:
	As = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = As
	if Ar == As {
		C = j2
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
kt:
	if j0&16 == 0 {
		j1 = 3
		goto do
	}
	if j0&8 == 0 {
		j1 = 4
		goto do
	}
	if j0&4 != 0 {
		goto k1
	}
	Al = 5
k2:
	j1 = Al
	goto do
k1:
	Al = 6
	goto k2
ku:
	if uint32(mw) < uint32(Am) {
		aC = h
		goto k
	}
	Ap = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ap == 0 {
		aC = h
		goto k
	}
	afU = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(afU) < uint32(mw) {
		goto k3
	}
	afV = *(*int32)(unsafe.Add(a, uint32(o)))
	if afV == 0 {
		aC = h
		goto k
	}
k3:
	Aq = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Aq
	if Ap == Aq {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto b
kZ:
	afZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mz + 1
	af0 = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	if afZ != af0 {
		C = j2
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 2
	goto d
kp:
	if t == 0 {
		goto k4
	}
	qM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qM
	Av = r + qM
	*(*int32)(unsafe.Add(a, uint32(b))) = Av
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if uint32(eR) < 192 {
		AB = qM
		hB = eR
		goto k5
	}
	af4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	j3 = af4 & 63
	if eR&32 != 0 {
		goto k6
	}
	iD = 2
	j4 = eR<<6&1984 | j3
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iD
	AB = iD
	hB = j4
k5:
	if 127 < uint32(hB) {
		goto k7
	}
	AC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	agc = int32(*(*uint8)(unsafe.Add(a, uint32(AC+hB))))
	agd = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	age = int32(*(*uint8)(unsafe.Add(a, uint32(AC+agd))))
	if agc != age {
		aC = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 2
	goto d
k4:
	if V == 0 {
		goto k8
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	AJ = base.I32_extend8_s(mB)
	if AJ < 0 {
		goto k9
	}
	AK = *(*int32)(unsafe.Add(a, uint32(e)+40))
	agr = int32(*(*uint8)(unsafe.Add(a, uint32(AK+mB))))
	ags = int32(*(*uint8)(unsafe.Add(a, uint32(AK+qP))))
	if agr != ags {
		aC = h
		goto k
	}
eQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd + 1
	goto d
k6:
	if eR&16 == 0 {
		af5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
		iD = 3
		j4 = j3<<6 | eR<<12&61440 | af5&63
		goto cn
	}
	if eR&8 == 0 {
		af6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
		Aw = 63
		af7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
		iD = 4
		j4 = j3<<12 | eR<<18&1835008 | af6&Aw<<6 | af7&Aw
		goto cn
	}
	af8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	qN = 63
	Ax = af8 & qN
	af9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	Ay = af9 & qN
	aga = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	Az = aga & qN
	if eR&4 == 0 {
		iD = 5
		j4 = j3<<18 | eR<<24&50331648 | Az<<12 | Ay<<6 | Ax
		goto cn
	}
	AA = 6
	agb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	iD = AA
	j4 = j3<<24 | eR<<30&1073741824 | Az<<18 | Ay<<12 | Ax<<(uint(AA)%32) | agb&63
	goto cn
k7:
	AD = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AD
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if uint32(eS) < 192 {
		hC = eS
		goto bz
	}
	if eS&32 != 0 {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd + 2
	agf = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	hC = eS<<6&1984 | agf&63
bz:
	*(*int32)(unsafe.Add(a, uint32(b))) = Av + AB
	if hC == hB {
		goto d
	}
	ago = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hB)>>6)&33554430)+uint32(_consts[0]))))
	agp = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+ago<<8+hB&127<<1))))
	agq = *(*int32)(unsafe.Add(a, uint32(agp*12)+uint32(_consts[4])))
	if hC == agq+hB {
		goto d
	}
	C = 0
	D = l
	E = p
	F = q
	G = s
	H = h
	goto c
la:
	agg = int32(*(*uint8)(unsafe.Add(a, uint32(AD))))
	mA = agg & 63
	if eS&16 == 0 {
		agh = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd + 3
		hC = mA<<6 | eS<<12&61440 | agh&63
		goto bz
	}
	if eS&8 == 0 {
		agi = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+3)))
		agj = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd + 4
		AE = 63
		hC = mA<<12 | eS<<18&1835008 | agj&AE<<6 | agi&AE
		goto bz
	}
	agk = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	qO = 63
	AF = agk & qO
	agl = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+3)))
	AG = agl & qO
	agm = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	AH = agm & qO
	if eS&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd + 5
		hC = mA<<18 | eS<<24&50331648 | AH<<12 | AG<<6 | AF
		goto bz
	}
	agn = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+5)))
	AI = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd + AI
	hC = mA<<24 | eS<<30&1073741824 | AH<<18 | AG<<12 | AF<<(uint(AI)%32) | agn&63
	goto bz
k8:
	AL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	agw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	agx = int32(*(*uint8)(unsafe.Add(a, uint32(AL+agw))))
	agy = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	agz = int32(*(*uint8)(unsafe.Add(a, uint32(AL+agy))))
	if agx != agz {
		aC = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd + 1
	goto d
k9:
	if qP == AJ&255 {
		goto eQ
	}
	agt = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	agu = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+agt<<8+mB&127<<1))))
	agv = *(*int32)(unsafe.Add(a, uint32(agu*12)+uint32(_consts[4])))
	if agv+mB != qP {
		aC = h
		goto k
	}
	goto eQ
kn:
	if t == 0 {
		goto lb
	}
	AO = r + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = AO
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if uint32(eT) < 192 {
		eU = eT
		goto bA
	}
	if eT&32 != 0 {
		goto lc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 3
	agD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	eU = eT<<6&1984 | agD&63
bA:
	AU = bl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AU
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if uint32(eV) < 192 {
		hD = eV
		goto bB
	}
	if eV&32 != 0 {
		goto ld
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl + 2
	agM = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	hD = eV<<6&1984 | agM&63
bB:
	if eU == hD {
		L = l
		N = h
		goto e
	}
	if aO != 32 {
		goto d
	}
	if uint32(eU) < 128 {
		goto le
	}
	agV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(eU)>>6)&33554430)+uint32(_consts[0]))))
	agW = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+agV<<8+eU&127<<1))))
	agX = *(*int32)(unsafe.Add(a, uint32(agW*12)+uint32(_consts[4])))
	A0 = agX + eU
lf:
	if A0 != hD {
		goto d
	}
	C = 0
	D = l
	E = p
	F = q
	G = s
	H = h
	goto c
lb:
	if V == 0 {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl + 1
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 2
	if j5 == A1 {
		L = l
		N = h
		goto e
	}
	if aO != 32 {
		goto d
	}
	if -1 < base.I32_extend8_s(j5) {
		goto lh
	}
	ag0 = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	ag1 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+ag0<<8+j5&127<<1))))
	ag2 = *(*int32)(unsafe.Add(a, uint32(ag1*12)+uint32(_consts[4])))
	A2 = ag2 + j5
li:
	if A2 != A1 {
		goto d
	}
	C = 0
	D = l
	E = p
	F = q
	G = s
	H = h
	goto c
lc:
	agE = int32(*(*uint8)(unsafe.Add(a, uint32(AO))))
	mC = agE & 63
	if eT&16 == 0 {
		agF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
		*(*int32)(unsafe.Add(a, uint32(b))) = r + 4
		eU = mC<<6 | eT<<12&61440 | agF&63
		goto bA
	}
	if eT&8 == 0 {
		agG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
		agH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
		*(*int32)(unsafe.Add(a, uint32(b))) = r + 5
		AP = 63
		eU = mC<<12 | eT<<18&1835008 | agH&AP<<6 | agG&AP
		goto bA
	}
	agI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	qQ = 63
	AQ = agI & qQ
	agJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	AR = agJ & qQ
	agK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	AS = agK & qQ
	if eT&4 == 0 {
		AT = 6
		*(*int32)(unsafe.Add(a, uint32(b))) = r + AT
		eU = mC<<18 | eT<<24&50331648 | AS<<12 | AR<<(uint(AT)%32) | AQ
		goto bA
	}
	agL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 7
	eU = mC<<24 | eT<<30&1073741824 | AS<<18 | AR<<12 | AQ<<6 | agL&63
	goto bA
ld:
	agN = int32(*(*uint8)(unsafe.Add(a, uint32(AU))))
	mD = agN & 63
	if eV&16 == 0 {
		agO = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl + 3
		hD = mD<<6 | eV<<12&61440 | agO&63
		goto bB
	}
	if eV&8 == 0 {
		agP = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+3)))
		agQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl + 4
		AV = 63
		hD = mD<<12 | eV<<18&1835008 | agQ&AV<<6 | agP&AV
		goto bB
	}
	agR = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+4)))
	qR = 63
	AW = agR & qR
	agS = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+3)))
	AX = agS & qR
	agT = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+2)))
	AY = agT & qR
	if eV&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl + 5
		hD = mD<<18 | eV<<24&50331648 | AY<<12 | AX<<6 | AW
		goto bB
	}
	agU = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+5)))
	AZ = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl + AZ
	hD = mD<<24 | eV<<30&1073741824 | AY<<18 | AX<<12 | AW<<(uint(AZ)%32) | agU&63
	goto bB
le:
	agY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	agZ = int32(*(*uint8)(unsafe.Add(a, uint32(agY+eU))))
	A0 = agZ
	goto lf
lg:
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl + 1
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if A3 == A4 {
		L = l
		N = h
		goto e
	}
	if aO != 32 {
		goto lj
	}
	ag5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ag6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag5+A3))))
	if ag6 == A4 {
		L = l
		N = h
		goto e
	}
lj:
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 2
	goto d
lh:
	ag3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ag4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag3+j5))))
	A2 = ag4
	goto li
kl:
	Bk = -33
	goto km
kd:
	if eX&16 == 0 {
		ahi = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+2)))
		hE = j6<<6 | eX<<12&61440 | ahi&63
		iE = 3
		goto cl
	}
	if eX&8 == 0 {
		ahj = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+2)))
		Bn = 63
		ahk = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+3)))
		hE = j6<<12 | eX<<18&1835008 | ahj&Bn<<6 | ahk&Bn
		iE = 4
		goto cl
	}
	ahl = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	qU = 63
	Bo = ahl & qU
	ahm = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+3)))
	Bp = ahm & qU
	ahn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+2)))
	Bq = ahn & qU
	if eX&4 == 0 {
		hE = j6<<18 | eX<<24&50331648 | Bq<<12 | Bp<<6 | Bo
		iE = 5
		goto cl
	}
	Br = 6
	aho = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+5)))
	hE = j6<<24 | eX<<30&1073741824 | Bq<<18 | Bp<<12 | Bo<<(uint(Br)%32) | aho&63
	iE = Br
	goto cl
eR:
	By = b + 50
	qY = 1
lk:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(mJ) < uint32(qY) {
		goto ll
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qZ = *(*int32)(unsafe.Add(a, uint32(i)))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(qZ-mK) < uint32(hF) {
		goto lm
	}
	ahw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q0 = 0
	if mK == q0 {
		q3 = q0
		goto eS
	}
	q1 = hF
	q2 = ahw
	Bz = mK
ln:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(q1))))
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(q2))))
	if BA != BB {
		goto lo
	}
	BC = 1
	BD = Bz + -1
	if BD != 0 {
		q1 = q1 + BC
		q2 = q2 + BC
		Bz = BD
		goto ln
	}
	q3 = q0
eS:
	if q3 == 0 {
		BL = mK
		goto eT
	}
lm:
	if eY == 0 {
		goto eU
	}
	if uint32(qZ+(0-eY)) < uint32(hF) {
		goto eU
	}
	q4 = 0
	if eY == q4 {
		q7 = q4
		goto eV
	}
	q5 = hF
	q6 = By
	BE = eY
lp:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(q5))))
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(q6))))
	if BF != BG {
		goto lq
	}
	BH = 1
	BI = BE + -1
	if BI != 0 {
		q5 = q5 + BH
		q6 = q6 + BH
		BE = BI
		goto lp
	}
	q7 = q4
eV:
	if q7 == 0 {
		BL = eY
		goto eT
	}
eU:
	mL = 0
	if uint32(hF) < uint32(qZ) {
		lt = mL
		goto bv
	}
	BJ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if BJ == 0 {
		lt = mL
		goto bv
	}
	ahx = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ahx) < uint32(hF) {
		goto lr
	}
	ahy = *(*int32)(unsafe.Add(a, uint32(o)))
	if ahy == 0 {
		lt = mL
		goto bv
	}
lr:
	BK = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = BK
	if BJ == BK {
		C = mL
		D = l
		E = p
		F = q
		G = s
		H = ba
		goto c
	}
	goto b
eL:
	Bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Bx
	mJ = cK
	eY = Bx
	goto eR
ls:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Bw
	ahv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mJ = ahv
	eY = Bw
	goto eR
ke:
	qW = Bv
	goto kf
ki:
	mF = mF + 1
	qX = qX + 4
	goto kg
kk:
	aht = *(*int32)(unsafe.Add(a, uint32(mG<<2)+uint32(_consts[22])))
	ahu = aht | mH
	*(*uint8)(unsafe.Add(a, uint32(Bu))) = uint8(ahu)
	Bw = mG + 1
	goto ls
ll:
	BM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if mJ == BM {
		h = ba
		goto d
	}
	if ba != 0 {
		goto lt
	}
	aeA = 0
	y9 = b
	aeB = p
	aeC = q
	aeD = I
	aeE = J
	goto dT
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hF + BL
	qY = qY + 1
	goto lk
lo:
	q3 = BA - BB
	goto eS
lq:
	q7 = BF - BG
	goto eV
lt:
	BN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = BN
	gp = BN
	q8 = mJ
lu:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(BM) <= uint32(q8) {
		goto co
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(i)))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(q9-mM) < uint32(gp) {
		goto lv
	}
	ahz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ra = 0
	if mM == ra {
		rd = ra
		goto eW
	}
	rb = gp
	rc = ahz
	BO = mM
lw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(rb))))
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(rc))))
	if BP != BQ {
		goto lx
	}
	BR = 1
	BS = BO + -1
	if BS != 0 {
		rb = rb + BR
		rc = rc + BR
		BO = BS
		goto lw
	}
	rd = ra
eW:
	if rd == 0 {
		B1 = mM
		goto eX
	}
lv:
	if eY == 0 {
		goto eY
	}
	if uint32(q9+(0-eY)) < uint32(gp) {
		goto eY
	}
	re = 0
	if eY == re {
		rh = re
		goto eZ
	}
	rf = gp
	rg = By
	BT = eY
ly:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(rf))))
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(rg))))
	if BU != BV {
		goto lz
	}
	BW = 1
	BX = BT + -1
	if BX != 0 {
		rf = rf + BW
		rg = rg + BW
		BT = BX
		goto ly
	}
	rh = re
eZ:
	if rh == 0 {
		B1 = eY
		goto eX
	}
eY:
	if uint32(gp) < uint32(q9) {
		goto co
	}
	BY = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if BY == 0 {
		goto co
	}
	ahA = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ahA) < uint32(gp) {
		goto lA
	}
	ahB = *(*int32)(unsafe.Add(a, uint32(o)))
	if ahB == 0 {
		goto co
	}
lA:
	BZ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = BZ
	if BY != BZ {
		goto b
	}
co:
	B0 = 2
	if ba == B0 {
		h = B0
		goto d
	}
	ahC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aew = ahC
	aex = l
	ml = b
	y4 = p
	y5 = q
	aey = s
	y6 = ba
	y7 = I
	y8 = J
	goto dV
eX:
	B2 = gp + B1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B2
	gp = B2
	q8 = q8 + 1
	goto lu
lx:
	rd = BP - BQ
	goto eW
lz:
	rh = BU - BV
	goto eZ
kc:
	ahL = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+1)))
	af = 17
	ag = j7 + B5 + ahL
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
j3:
	Ce = rm + -1
	ah7 = int32(*(*uint8)(unsafe.Add(a, uint32(Ce))))
	fI = ah7
	gr = Ce
	goto al
j5:
	if do&16 == 0 {
		ah0 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+1))))
		fI = j8<<6 | do<<12&61440 | ah0&63
		gr = gq
		goto al
	}
	if do&8 == 0 {
		ah1 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+1))))
		Ca = 63
		ah2 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+2))))
		fI = j8<<12 | do<<18&1835008 | ah1&Ca<<6 | ah2&Ca
		gr = gq
		goto al
	}
	ah3 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+3))))
	rn = 63
	Cb = ah3 & rn
	ah4 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+2))))
	Cc = ah4 & rn
	ah5 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+1))))
	Cd = ah5 & rn
	if do&4 == 0 {
		fI = j8<<18 | do<<24&50331648 | Cd<<12 | Cc<<6 | Cb
		gr = gq
		goto al
	}
	ah6 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+4))))
	fI = j8<<24 | do<<30&1073741824 | Cd<<18 | Cc<<12 | Cb<<6 | ah6&63
	gr = gq
	goto al
j7:
	if 255 < uint32(fI) {
		mN = j9
		ka = B9
		goto dn
	}
	aid = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aie = int32(*(*uint8)(unsafe.Add(a, uint32(aid+fI))))
	mN = j9
	ka = int32(uint32(aie)>>4) & 1
	goto dn
j8:
	rq = dp + 1
	if t == 0 {
		goto lB
	}
	kb = rq
lC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(rp) <= uint32(kb) {
		hG = rp
		goto lD
	}
	aih = int32(*(*int8)(unsafe.Add(a, uint32(kb))))
	if aih <= -65 {
		goto lE
	}
	hG = kb
lD:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if uint32(eZ) < 192 {
		gs = hG
		fJ = eZ
		goto an
	}
	aii = int32(*(*uint8)(unsafe.Add(a, uint32(rq))))
	kc = aii & 63
	if eZ&32 != 0 {
		goto lF
	}
	gs = hG
	fJ = eZ<<6&1984 | kc
an:
	air = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if uint32(gs) <= uint32(air) {
		Cn = mN
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = gs
	ais = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	Cn = ais
lG:
	if 1 < uint32((Cn+87)&255) {
		goto lH
	}
	ait = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(fJ)>>6)&33554430)+uint32(_consts[0]))))
	Co = 1
	aiu = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+ait<<8+fJ&127<<(uint(Co)%32)))))
	Cp = 12
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(aiu*Cp)+uint32(_consts[14]))))
	aiv = *(*int32)(unsafe.Add(a, uint32(rs<<2)+uint32(_consts[15])))
	hH = base.B2i32(rs == 16) | (base.B2i32(rs == Cp) | base.B2i32(aiv&-3 == Co))
	goto by
lB:
	aiq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	gs = rq
	fJ = aiq
	goto an
lE:
	kb = kb + 1
	goto lC
lF:
	if eZ&16 == 0 {
		aij = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+2)))
		gs = hG
		fJ = kc<<6 | eZ<<12&61440 | aij&63
		goto an
	}
	if eZ&8 == 0 {
		aik = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+2)))
		Cj = 63
		ail = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+3)))
		gs = hG
		fJ = kc<<12 | eZ<<18&1835008 | aik&Cj<<6 | ail&Cj
		goto an
	}
	aim = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+4)))
	rr = 63
	Ck = aim & rr
	ain = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+3)))
	Cl = ain & rr
	aio = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+2)))
	Cm = aio & rr
	if eZ&4 == 0 {
		gs = hG
		fJ = kc<<18 | eZ<<24&50331648 | Cm<<12 | Cl<<6 | Ck
		goto an
	}
	aip = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+5)))
	gs = hG
	fJ = kc<<24 | eZ<<30&1073741824 | Cm<<18 | Cl<<12 | Ck<<6 | aip&63
	goto an
lH:
	if 255 < uint32(fJ) {
		hH = 0
		goto by
	}
	aiw = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aix = int32(*(*uint8)(unsafe.Add(a, uint32(aiw+fJ))))
	hH = int32(uint32(aix)>>4) & 1
	goto by
kb:
	if hH == ka {
		goto d
	}
	C = 0
	D = l
	E = p
	F = q
	G = s
	H = h
	goto c
jW:
	aiX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if aiX&2 != 0 {
		aC = h
		goto k
	}
	CH = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if CH == 0 {
		goto bx
	}
	aiY = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aiY) < uint32(by) {
		goto lI
	}
	aiZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if aiZ == 0 {
		goto bx
	}
lI:
	CI = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = CI
	if CH != CI {
		goto q
	}
	goto bx
ck:
	CE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if CE == 0 {
		aC = h
		goto k
	}
	CF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiS = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(CF+1) < uint32(aiS) {
		aC = h
		goto k
	}
	aiT = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if aiT != 0 {
		aC = h
		goto k
	}
	aiU = *(*int32)(unsafe.Add(a, uint32(K)))
	if aiU != 2 {
		aC = h
		goto k
	}
	aiV = int32(*(*uint8)(unsafe.Add(a, uint32(CF))))
	aiW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aiV != aiW {
		aC = h
		goto k
	}
	CG = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = CG
	if CE == CG {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	goto q
jX:
	CD = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(mP-CD) < uint32(by) {
		goto ck
	}
	aiO = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	aiP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aiO != aiP {
		goto ck
	}
	if CD == 1 {
		goto bx
	}
	aiQ = int32(*(*uint8)(unsafe.Add(a, uint32(by)+1)))
	aiR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if aiQ == aiR {
		goto bx
	}
	goto ck
jY:
	if dq&16 == 0 {
		aiF = int32(*(*uint8)(unsafe.Add(a, uint32(by)+2)))
		fK = kd<<6 | dq<<12&61440 | aiF&63
		goto ak
	}
	if dq&8 == 0 {
		aiG = int32(*(*uint8)(unsafe.Add(a, uint32(by)+2)))
		Cs = 63
		aiH = int32(*(*uint8)(unsafe.Add(a, uint32(by)+3)))
		fK = kd<<12 | dq<<18&1835008 | aiG&Cs<<6 | aiH&Cs
		goto ak
	}
	aiI = int32(*(*uint8)(unsafe.Add(a, uint32(by)+4)))
	rt = 63
	Ct = aiI & rt
	aiJ = int32(*(*uint8)(unsafe.Add(a, uint32(by)+3)))
	Cu = aiJ & rt
	aiK = int32(*(*uint8)(unsafe.Add(a, uint32(by)+2)))
	Cv = aiK & rt
	if dq&4 == 0 {
		fK = kd<<18 | dq<<24&50331648 | Cv<<12 | Cu<<6 | Ct
		goto ak
	}
	aiL = int32(*(*uint8)(unsafe.Add(a, uint32(by)+5)))
	fK = kd<<24 | dq<<30&1073741824 | Cv<<18 | Cu<<12 | Ct<<6 | aiL&63
	goto ak
L:
	*(*int32)(unsafe.Add(a, uint32(K))) = gt
	CB = 1
	goto j1
jZ:
	Cy = 1
	switch fK + -10 {
	case 0, 1, 2:
		gt = Cy
		goto L
	case 3:
		goto lJ
	default:
	}
	if uint32(fK+-8232) < 2 {
		goto lK
	}
	if fK == 133 {
		goto lL
	}
	CC = 0
	goto j2
j0:
	if uint32(mP+-1) <= uint32(by) {
		gt = Cw
		goto L
	}
	aiM = int32(*(*uint8)(unsafe.Add(a, uint32(by)+1)))
	if aiM == 10 {
		goto lM
	}
	Cx = 1
lN:
	gt = Cx
	goto L
lM:
	Cx = 2
	goto lN
lK:
	gt = 3
	goto L
lL:
	if B != 0 {
		goto lO
	}
	CA = 1
lP:
	gt = CA
	goto L
lJ:
	if uint32(mP+-1) <= uint32(by) {
		gt = Cy
		goto L
	}
	aiN = int32(*(*uint8)(unsafe.Add(a, uint32(by)+1)))
	if aiN == 10 {
		goto lQ
	}
	Cz = 1
lR:
	gt = Cz
	goto L
lQ:
	Cz = 2
	goto lR
lO:
	CA = 2
	goto lP
jO:
	rv = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(gu) < uint32(iF+rv) {
		aC = h
		goto k
	}
	CW = gu - rv
	ajg = int32(*(*uint8)(unsafe.Add(a, uint32(CW))))
	ajh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if ajg != ajh {
		aC = h
		goto k
	}
	if rv == 1 {
		mQ = r
		goto dm
	}
	aji = int32(*(*uint8)(unsafe.Add(a, uint32(CW)+1)))
	ajj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if aji != ajj {
		aC = h
		goto k
	}
	mQ = r
	goto dm
jP:
	CO = gu + -1
	ajc = int32(*(*uint8)(unsafe.Add(a, uint32(CO))))
	fM = CO
	fN = ajc
	goto aj
jR:
	if dr&16 == 0 {
		ai5 = int32(*(*uint8)(unsafe.Add(a, uint32(fL+1))))
		fM = gv
		fN = ke<<6 | dr<<12&61440 | ai5&63
		goto aj
	}
	if dr&8 == 0 {
		ai6 = int32(*(*uint8)(unsafe.Add(a, uint32(fL+1))))
		CK = 63
		ai7 = int32(*(*uint8)(unsafe.Add(a, uint32(fL+2))))
		fM = gv
		fN = ke<<12 | dr<<18&1835008 | ai6&CK<<6 | ai7&CK
		goto aj
	}
	ai8 = int32(*(*uint8)(unsafe.Add(a, uint32(fL+3))))
	ru = 63
	CL = ai8 & ru
	ai9 = int32(*(*uint8)(unsafe.Add(a, uint32(fL+2))))
	CM = ai9 & ru
	aja = int32(*(*uint8)(unsafe.Add(a, uint32(fL+1))))
	CN = aja & ru
	if dr&4 == 0 {
		fM = gv
		fN = ke<<18 | dr<<24&50331648 | CN<<12 | CM<<6 | CL
		goto aj
	}
	ajb = int32(*(*uint8)(unsafe.Add(a, uint32(fL+4))))
	fM = gv
	fN = ke<<24 | dr<<30&1073741824 | CN<<18 | CM<<12 | CL<<6 | ajb&63
	goto aj
K:
	*(*int32)(unsafe.Add(a, uint32(K))) = gw
	CU = 1
	goto jU
jS:
	CR = 1
	switch fN + -10 {
	case 0:
		goto lS
	case 1, 2, 3:
		gw = CR
		goto K
	default:
	}
	if uint32(fN+-8232) < 2 {
		goto lT
	}
	if fN == 133 {
		goto lU
	}
	CV = 0
	goto jV
jT:
	if uint32(fM) <= uint32(iF) {
		gw = CP
		goto K
	}
	ajd = int32(*(*uint8)(unsafe.Add(a, uint32(fM+-1))))
	if ajd == 13 {
		goto lV
	}
	CQ = 1
lW:
	gw = CQ
	goto K
lV:
	CQ = 2
	goto lW
lT:
	gw = 3
	goto K
lU:
	if B != 0 {
		goto lX
	}
	CT = 1
lY:
	gw = CT
	goto K
lS:
	if uint32(fM) <= uint32(iF) {
		gw = CR
		goto K
	}
	aje = int32(*(*uint8)(unsafe.Add(a, uint32(fM+-1))))
	if aje == 13 {
		goto lZ
	}
	CS = 1
l0:
	gw = CS
	goto K
lZ:
	CS = 2
	goto l0
lX:
	CT = 2
	goto lY
eJ:
	Df = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Df == 0 {
		goto l1
	}
	Dg = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Dg
	if Df != Dg {
		goto q
	}
l1:
	ajL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ajL + 1
	goto d
jF:
	rx = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(iG-rx) < uint32(bu) {
		goto cj
	}
	ajC = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	ajD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if ajC != ajD {
		goto cj
	}
	if rx != 1 {
		goto l2
	}
	ry = iG
	rz = bu
	rA = 1
	goto eK
jG:
	if ds&16 == 0 {
		ajq = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+2)))
		fO = kf<<6 | ds<<12&61440 | ajq&63
		goto ai
	}
	if ds&8 == 0 {
		ajr = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+2)))
		C1 = 63
		ajs = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+3)))
		fO = kf<<12 | ds<<18&1835008 | ajr&C1<<6 | ajs&C1
		goto ai
	}
	ajt = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+4)))
	rw = 63
	C2 = ajt & rw
	aju = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+3)))
	C3 = aju & rw
	ajv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+2)))
	C4 = ajv & rw
	if ds&4 == 0 {
		fO = kf<<18 | ds<<24&50331648 | C4<<12 | C3<<6 | C2
		goto ai
	}
	ajw = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+5)))
	fO = kf<<24 | ds<<30&1073741824 | C4<<18 | C3<<12 | C2<<6 | ajw&63
	goto ai
J:
	*(*int32)(unsafe.Add(a, uint32(K))) = gx
	Da = 1
	goto jJ
jH:
	C7 = 1
	switch fO + -10 {
	case 0, 1, 2:
		gx = C7
		goto J
	case 3:
		goto l3
	default:
	}
	if uint32(fO+-8232) < 2 {
		goto l4
	}
	if fO == 133 {
		goto l5
	}
	Db = 0
	goto jK
jI:
	if uint32(iG+-1) <= uint32(bu) {
		gx = C5
		goto J
	}
	ajx = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+1)))
	if ajx == 10 {
		goto l6
	}
	C6 = 1
l7:
	gx = C6
	goto J
l6:
	C6 = 2
	goto l7
l4:
	gx = 3
	goto J
l5:
	if B != 0 {
		goto l8
	}
	C9 = 1
l9:
	gx = C9
	goto J
l3:
	if uint32(iG+-1) <= uint32(bu) {
		gx = C7
		goto J
	}
	ajy = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+1)))
	if ajy == 10 {
		goto ma
	}
	C8 = 1
mb:
	gx = C8
	goto J
ma:
	C8 = 2
	goto mb
l8:
	C9 = 2
	goto l9
l2:
	ajE = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+1)))
	ajF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if ajE != ajF {
		goto cj
	}
	ry = iG
	rz = bu
	rA = rx
	goto eK
jA:
	Dh = p
	goto jB
eI:
	switch Dm&255 + -127 {
	case 0:
		goto dp
	case 1:
		m3 = fP
		goto dl
	case 2:
		goto mc
	case 3:
		goto md
	case 4:
		goto dq
	case 5:
		goto me
	case 6:
		goto e0
	case 7:
		goto mf
	case 8:
		goto mg
	default:
	case 10, 11, 15, 16:
		goto mh
	}
ac:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)))
	alh = int32(*(*uint8)(unsafe.Add(a, uint32(m0))))
	if alh != 124 {
		goto mi
	}
	if T == 0 {
		goto mj
	}
	DV = 56
	base.MemoryCopy(m, cL+DV, b+DV, T)
mj:
	C = -998
	D = l
	E = 0
	F = q
	G = fP
	H = h
	goto c
jD:
	aj2 = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	Dm = aj2
	cL = iI
	fP = mR
	goto eI
cp:
	C = m2
	D = l
	E = 0
	F = q
	G = fP
	H = h
	goto c
mh:
	ak4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak5 = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+3)))
	ak6 = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+4)))
	mZ = ak5<<8 | ak6
	if ak4 != mZ {
		goto mk
	}
	ki = fP + Q
	ak7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	DQ = ak7 << 2
	if DQ == 0 {
		goto ml
	}
	DR = 88
	base.MemoryCopy(m, b+DR, ki+DR, DQ)
ml:
	ak8 = *(*int32)(unsafe.Add(a, uint32(ki)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak8
	ak9 = *(*int32)(unsafe.Add(a, uint32(ki)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak9
	ala = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ala
	alb = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(b))) = alb + 3
	p = 0
	s = fP
	goto d
mf:
	cF = *(*int32)(unsafe.Add(a, uint32(cL)+56))
	rC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akt = m.G0
	bv = akt - 64
	if uint32(rC) <= uint32(cF) {
		goto e1
	}
	Dt = 1
	rD = cF + Dt
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if B == 0 {
		gy = rD
		hJ = dt
		goto ao
	}
	if uint32(dt) < 192 {
		gy = rD
		hJ = dt
		goto ao
	}
	if dt&32 != 0 {
		goto mm
	}
	aku = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	gy = cF + 2
	hJ = dt<<6&1984 | aku&63
ao:
	if uint32(rC) <= uint32(gy) {
		mY = Dt
		goto cq
	}
	mU = 0
mn:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if mU != 24 {
		goto mo
	}
	Dz = bv | 12
	DA = 0
	be = gy
	cU = hJ
	du = DA
	fQ = DA
ad:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	akD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cU)>>6)&67108862)+uint32(_consts[0]))))
	akE = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+akD<<8+cU&127<<1))))
	rF = akE * 12
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(rF)+uint32(_consts[23]))))
	if fR == 68 {
		goto bC
	}
	akF = int32(*(*uint16)(unsafe.Add(a, uint32(rF)+uint32(_consts[24]))))
	DB = akF & 1023
	if DB != 0 {
		goto mp
	}
	if fR == 69 {
		bA = fQ
		goto E
	}
	if fR == 84 {
		bA = fQ
		goto E
	}
mp:
	*(*int64)(unsafe.Add(a, uint32(Dz))) = 0
	*(*int32)(unsafe.Add(a, uint32(Dz)+8)) = 0
	DC = DB << 2
	aWA = *(*int64)(unsafe.Add(a, uint32(DC)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(bv))) = aWA
	akG = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = akG
	if fR == 69 {
		goto e2
	}
	if fR == 84 {
		goto e2
	}
	DD = bv + int32(uint32(fR)>>3)&28
	akH = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DD))) = int32(int64(akH) | int64(int32(1)<<(uint(fR)%32)))
e2:
	switch fQ {
	default:
	case 1:
		goto mq
	case 2:
		goto mr
	case 3:
		goto ms
	case 4:
		goto mt
	case 5:
		goto mu
	}
	rG = (fR + -18) & 255
	if 5 < uint32(rG) {
		goto mv
	}
	if int32(base.Ui32(int32(61))>>(uint(rG)%32))&1 != 0 {
		goto mw
	}
mv:
	aWB = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(bv)+48)) = aWB
	aWC = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(bv)+40)) = aWC
	aWD = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bv)+32)) = aWD
mx:
	bA = 1
E:
	akR = int32(*(*uint8)(unsafe.Add(a, uint32(rF)+uint32(_consts[14]))))
	if akR == 13 {
		goto my
	}
	gb = du
e3:
	if uint32(rC) <= uint32(be) {
		goto e1
	}
	rN = be + 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if B == 0 {
		be = rN
		cU = dv
		du = gb
		fQ = bA
		goto ad
	}
	if uint32(dv) < 192 {
		be = rN
		cU = dv
		du = gb
		fQ = bA
		goto ad
	}
	if dv&32 != 0 {
		goto mz
	}
	akV = int32(*(*uint8)(unsafe.Add(a, uint32(be)+1)))
	be = be + 2
	cU = dv<<6&1984 | akV&63
	du = gb
	fQ = bA
	goto ad
md:
	akq = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+3)))
	if akq != 126 {
		m3 = fP
		goto dl
	}
	akr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aks = *(*int32)(unsafe.Add(a, uint32(cL)+56))
	if akr == aks {
		m3 = fP
		goto dl
	}
	m2 = 0
	goto cp
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - cL
	akm = *(*int32)(unsafe.Add(a, uint32(cL)))
	mS = akm
mA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	akn = int32(*(*uint8)(unsafe.Add(a, uint32(mS)+1)))
	ako = int32(*(*uint8)(unsafe.Add(a, uint32(mS)+2)))
	rB = mS + akn<<8 + ako
	akp = int32(*(*uint8)(unsafe.Add(a, uint32(rB))))
	if akp != 120 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = rB
	mS = rB
	goto mA
dp:
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akk = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if uint32(Ds) <= uint32(akk) {
		goto mB
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = Ds
mB:
	akl = *(*int32)(unsafe.Add(a, uint32(cL)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = akl
	goto e0
mc:
	akh = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+3)))
	if akh != 126 {
		goto dp
	}
	aki = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akj = *(*int32)(unsafe.Add(a, uint32(cL)+56))
	if aki != akj {
		m2 = 0
		goto cp
	}
	goto dp
dq:
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akf = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if uint32(Dr) <= uint32(akf) {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = Dr
mC:
	akg = *(*int32)(unsafe.Add(a, uint32(cL)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = akg
	goto ac
me:
	akc = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+3)))
	if akc != 126 {
		goto dq
	}
	akd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ake = *(*int32)(unsafe.Add(a, uint32(cL)+56))
	if akd != ake {
		m2 = 0
		goto cp
	}
	goto dq
mg:
	aj3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj3 != 0 {
		goto ac
	}
	aj4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if aj4 != 0 {
		goto ac
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Dn == -1 {
		a8 = dm
		a9 = A
		goto r
	}
	aj5 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	Do = aj5 + Dn
	iJ = Do + Q
	aj6 = *(*int32)(unsafe.Add(a, uint32(iJ)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj6
	aj7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Dp = aj7 << 2
	if Dp == 0 {
		goto mD
	}
	Dq = 88
	base.MemoryCopy(m, b+Dq, iJ+Dq, Dp)
mD:
	aj8 = *(*int32)(unsafe.Add(a, uint32(iJ)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj8
	aj9 = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj9
	aka = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aka
	akb = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(b))) = akb + 3
	p = 0
	s = Do
	goto d
e4:
	if DP != 0 {
		goto ac
	}
	m2 = 0
	goto cp
cq:
	DP = mY
	goto e4
e1:
	mY = 1
	goto cq
mm:
	akv = int32(*(*uint8)(unsafe.Add(a, uint32(rD))))
	mT = akv & 63
	if dt&16 == 0 {
		akw = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+2)))
		gy = cF + 3
		hJ = mT<<6 | dt<<12&61440 | akw&63
		goto ao
	}
	if dt&8 == 0 {
		akx = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+2)))
		Du = 63
		aky = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+3)))
		gy = cF + 4
		hJ = mT<<12 | dt<<18&1835008 | akx&Du<<6 | aky&Du
		goto ao
	}
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+4)))
	rE = 63
	Dv = akz & rE
	akA = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+3)))
	Dw = akA & rE
	akB = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+2)))
	Dx = akB & rE
	if dt&4 == 0 {
		gy = cF + 5
		hJ = mT<<18 | dt<<24&50331648 | Dx<<12 | Dw<<6 | Dv
		goto ao
	}
	Dy = 6
	akC = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+5)))
	gy = cF + Dy
	hJ = mT<<24 | dt<<30&1073741824 | Dx<<18 | Dw<<12 | Dv<<(uint(Dy)%32) | akC&63
	goto ao
bC:
	DP = 0
	goto e4
mo:
	*(*int32)(unsafe.Add(a, uint32(bv+32+mU))) = 0
	mU = mU + 4
	goto mn
mE:
	akQ = *(*int32)(unsafe.Add(a, uint32(rI<<2)+uint32(_consts[27])))
	bA = akQ
	goto E
mw:
	akP = *(*int32)(unsafe.Add(a, uint32(rG<<2)+uint32(_consts[27])))
	bA = akP
	goto E
mq:
	DF = 0
	mV = DF
mF:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	DG = mV + 4
	if DG == 28 {
		mY = DF
		goto cq
	}
	akL = *(*int32)(unsafe.Add(a, uint32(bv+mV)))
	akM = *(*int32)(unsafe.Add(a, uint32(bv+32+mV)))
	if akL&akM == 0 {
		mV = DG
		goto mF
	}
	rI = (fR + -18) & 255
	if 5 < uint32(rI) {
		goto mG
	}
	if int32(base.Ui32(int32(61))>>(uint(rI)%32))&1 != 0 {
		goto mE
	}
mG:
	kg = 0
mH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if kg == 24 {
		goto mx
	}
	DH = bv + 32 + kg
	akN = *(*int32)(unsafe.Add(a, uint32(DH)))
	akO = *(*int32)(unsafe.Add(a, uint32(bv+kg)))
	*(*int32)(unsafe.Add(a, uint32(DH))) = akN & akO
	kg = kg + 4
	goto mH
mu:
	akK = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+2)))
	if akK&132 == 0 {
		goto bC
	}
	bA = 5
	goto E
mt:
	akJ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+2)))
	if akJ&192 == 0 {
		goto bC
	}
	bA = 4
	goto E
e5:
	bA = 3
	goto E
ms:
	akI = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+2)))
	if akI&176 == 0 {
		goto bC
	}
	goto e5
mr:
	if fR == 23 {
		bA = 2
		goto E
	}
	rH = *(*int32)(unsafe.Add(a, uint32(bv)))
	DE = int32(uint32(rH)>>22)&1 | int32(uint32(rH)>>19)&6 | int32(uint32(rH)>>15)&8
	switch DE {
	case 0:
		mY = DE
		goto cq
	case 1:
		bA = 4
		goto E
	default:
	case 6:
		goto e5
	}
	bA = 2
	goto E
my:
	akS = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(cU) <= uint32(akS) {
		rL = 1
		goto e6
	}
	akT = *(*int32)(unsafe.Add(a, _consts[29]))
	kh = akT
	mW = 1
mI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if kh <= mW+1 {
		rL = kh
		goto e6
	}
	rJ = int32(uint32(kh+mW) >> 1)
	rK = *(*int32)(unsafe.Add(a, uint32(rJ<<2)+uint32(_consts[29])))
	akU = base.B2i32(uint32(rK) < uint32(cU))
	if uint32(rK) < uint32(cU) {
		goto mJ
	}
	DI = rJ
mK:
	if uint32(rK) < uint32(cU) {
		goto mL
	}
	DJ = mW
mM:
	kh = DI
	mW = DJ
	goto mI
e6:
	if du != 0 {
		goto mN
	}
	rM = rL
mO:
	if du == 0 {
		gb = rM
		goto e3
	}
	if rL != du {
		goto bC
	}
	gb = rM
	goto e3
mJ:
	DI = kh
	goto mK
mL:
	DJ = rJ
	goto mM
mN:
	rM = du
	goto mO
mz:
	akW = int32(*(*uint8)(unsafe.Add(a, uint32(rN))))
	mX = akW & 63
	if dv&16 == 0 {
		akX = int32(*(*uint8)(unsafe.Add(a, uint32(be)+2)))
		be = be + 3
		cU = mX<<6 | dv<<12&61440 | akX&63
		du = gb
		fQ = bA
		goto ad
	}
	if dv&8 == 0 {
		akY = int32(*(*uint8)(unsafe.Add(a, uint32(be)+2)))
		DK = 63
		akZ = int32(*(*uint8)(unsafe.Add(a, uint32(be)+3)))
		be = be + 4
		cU = mX<<12 | dv<<18&1835008 | akY&DK<<6 | akZ&DK
		du = gb
		fQ = bA
		goto ad
	}
	ak0 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	rO = 63
	DL = ak0 & rO
	ak1 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+3)))
	DM = ak1 & rO
	ak2 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+2)))
	DN = ak2 & rO
	if dv&4 == 0 {
		be = be + 5
		cU = mX<<18 | dv<<24&50331648 | DN<<12 | DM<<6 | DL
		du = gb
		fQ = bA
		goto ad
	}
	DO = 6
	ak3 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+5)))
	be = be + DO
	cU = mX<<24 | dv<<30&1073741824 | DN<<18 | DM<<12 | DL<<(uint(DO)%32) | ak3&63
	du = gb
	fQ = bA
	goto ad
mk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mZ
	DS = b + 88
	DT = mZ << 1
	DU = DT + -2
	alc = *(*int32)(unsafe.Add(a, uint32(cL)+56))
	ald = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(DS+DU<<2))) = alc - ald
	ale = *(*int32)(unsafe.Add(a, uint32(b)+56))
	alf = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(DS+mZ<<3+-4))) = ale - alf
	alg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(DU) < uint32(alg) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = DT
	goto ac
mi:
	DW = 0
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if m1 == 121 {
		xw = m0
		xx = l
		pX = b
		xy = DW
		xz = q
		xA = fP
		xB = h
		xC = I
		xD = J
		goto dg
	}
	if cL == 0 {
		goto mP
	}
	ali = *(*int32)(unsafe.Add(a, uint32(b)+56))
	alj = *(*int32)(unsafe.Add(a, uint32(cL)+56))
	if ali == alj {
		xw = m0
		xx = l
		pX = b
		xy = DW
		xz = q
		xA = fP
		xB = h
		xC = I
		xD = J
		goto dg
	}
mP:
	alk = base.B2i32(m1 == 123)
	if m1 == 123 {
		goto mQ
	}
	DX = iH
mR:
	if m1 == 123 {
		goto mS
	}
	DY = 7
mT:
	DZ = 0
	af = DY
	ag = DX
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = DZ
	aj = h
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = DZ
	ay = q
	az = I
	aA = J
	goto h
mQ:
	DX = m0 + 3
	goto mR
mS:
	DY = 6
	goto mT
jv:
	rS = 0
	alu = *(*int32)(unsafe.Add(a, uint32(e)+76))
	D1 = m5 - alu
	if rS < D1 {
		goto mU
	}
	rT = rS
mV:
	D2 = 65535
	if rT < D2 {
		goto mW
	}
	kl = D2
mX:
	if uint32(kl) < uint32(rQ) {
		C = rS
		D = l
		E = p
		F = q
		G = s
		H = h
		goto c
	}
	if uint32(m6) <= uint32(kl) {
		D3 = m6
		goto mY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kl
	D3 = kl
mY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m5 - D3
	ip = b
	jL = p
	jM = q
	jN = h
	jO = I
	jP = J
	goto af
jx:
	if uint32(kj) < uint32(rQ) {
		aC = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kj
	ip = b
	jL = p
	jM = q
	jN = h
	jO = I
	jP = J
	goto af
mU:
	rT = D1
	goto mV
mW:
	kl = rT
	goto mX
eH:
	alA = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(alA) <= uint32(rX) {
		D7 = r
		goto mZ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = rX
	alB = *(*int32)(unsafe.Add(a, uint32(b)))
	D7 = alB
mZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = D7 + 3
	goto d
js:
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	alz = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if D5-alz < rU {
		aC = h
		goto k
	}
	D6 = D5 - rU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D6
	rX = D6
	goto eH
eG:
	m8 = r1 & 255
	switch m8 + -145 {
	case 0:
		goto m0
	case 1:
		goto m1
	case 2:
		goto m2
	case 3:
		goto m3
	case 4:
		eI = l
		cT = b
		eJ = p
		eK = q
		eL = s
		eM = h
		eN = I
		eO = J
		goto D
	case 5:
		iq = m8
		ir = bf
		is = l
		it = b
		iu = p
		iv = q
		iw = s
		ix = h
		iy = I
		iz = J
		goto aa
	default:
	}
	if m8 == 163 {
		eI = l
		cT = b
		eJ = p
		eK = q
		eL = s
		eM = h
		eN = I
		eO = J
		goto D
	}
	if m8 == 127 {
		goto m4
	}
	El = base.B2i32(r1&255 == 129)
m5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = El
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	abJ = Em
	abK = Em
	abL = bf
	abM = b
	abN = p
	abO = q
	abP = h
	abQ = I
	abR = J
	goto eu
ci:
	m.StepsLeft = d
	return 0
jr:
	alG = *(*int32)(unsafe.Add(a, uint32(b)))
	alH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r0 = alG + alH
	*(*int32)(unsafe.Add(a, uint32(b))) = r0
	alI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	alJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = alI - alJ
	alK = int32(*(*uint8)(unsafe.Add(a, uint32(r0))))
	r1 = alK
	bf = r0
	goto eG
m4:
	El = 1
	goto m5
m1:
	alY = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+3)))
	Eh = 8
	alZ = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	al0 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	al1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+1)))
	al2 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+2)))
	Ei = int32(*(*uint16)(unsafe.Add(a, uint32(e)+66)))
	na = al0 + (al1<<(uint(Eh)%32)|al2)*Ei
	r3 = alY<<(uint(Eh)%32) | alZ
m6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if r3 < 1 {
		eI = l
		cT = b
		eJ = p
		eK = q
		eL = s
		eM = h
		eN = I
		eO = J
		goto D
	}
	Ej = 1
	al3 = int32(*(*uint8)(unsafe.Add(a, uint32(na+Ej))))
	al4 = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	Ek = al3<<(uint(Ej)%32) | al4<<9 + -2
	al5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(al5) <= uint32(Ek) {
		goto e7
	}
	al6 = *(*int32)(unsafe.Add(a, uint32(b+88+Ek<<2)))
	if al6 == -1 {
		goto e7
	}
	iq = 146
	ir = bf
	is = l
	it = b
	iu = p
	iv = q
	iw = s
	ix = h
	iy = I
	iz = J
	goto aa
m0:
	alU = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+2)))
	alV = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+1)))
	Eg = alU<<1 | alV<<9 + -2
	alW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(alW) <= uint32(Eg) {
		eI = l
		cT = b
		eJ = p
		eK = q
		eL = s
		eM = h
		eN = I
		eO = J
		goto D
	}
	alX = *(*int32)(unsafe.Add(a, uint32(b+Eg<<2)+88))
	if alX == -1 {
		eI = l
		cT = b
		eJ = p
		eK = q
		eL = s
		eM = h
		eN = I
		eO = J
		goto D
	}
	iq = 145
	ir = bf
	is = l
	it = b
	iu = p
	iv = q
	iw = s
	ix = h
	iy = I
	iz = J
	goto aa
m3:
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Ed == -1 {
		eI = l
		cT = b
		eJ = p
		eK = q
		eL = s
		eM = h
		eN = I
		eO = J
		goto D
	}
	alN = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+3)))
	Ee = 8
	alO = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	alP = *(*int32)(unsafe.Add(a, uint32(e)+68))
	alQ = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+1)))
	alR = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+2)))
	Ef = int32(*(*uint16)(unsafe.Add(a, uint32(e)+66)))
	m9 = alP + (alQ<<(uint(Ee)%32)|alR)*Ef
	r2 = alN<<(uint(Ee)%32) | alO
m7:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if r2 < 1 {
		eI = l
		cT = b
		eJ = p
		eK = q
		eL = s
		eM = h
		eN = I
		eO = J
		goto D
	}
	alS = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	alT = int32(*(*uint8)(unsafe.Add(a, uint32(m9+1))))
	if alS<<8|alT != Ed {
		goto m8
	}
	iq = 148
	ir = bf
	is = l
	it = b
	iu = p
	iv = q
	iw = s
	ix = h
	iy = I
	iz = J
	goto aa
m2:
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Ea == -1 {
		eI = l
		cT = b
		eJ = p
		eK = q
		eL = s
		eM = h
		eN = I
		eO = J
		goto D
	}
	Eb = 147
	alL = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+1)))
	alM = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+2)))
	Ec = alL<<8 | alM
	if Ec == 65535 {
		iq = Eb
		ir = bf
		is = l
		it = b
		iu = p
		iv = q
		iw = s
		ix = h
		iy = I
		iz = J
		goto aa
	}
	if Ec == Ea {
		iq = Eb
		ir = bf
		is = l
		it = b
		iu = p
		iv = q
		iw = s
		ix = h
		iy = I
		iz = J
		goto aa
	}
	eI = l
	cT = b
	eJ = p
	eK = q
	eL = s
	eM = h
	eN = I
	eO = J
	goto D
m8:
	m9 = m9 + Ef
	r2 = r2 + -1
	goto m7
e7:
	na = na + Ei
	r3 = r3 + -1
	goto m6
jp:
	al8 = *(*int32)(unsafe.Add(a, uint32(b)))
	al9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = al8 + al9
	goto d
jm:
	amf = int32(*(*uint8)(unsafe.Add(a, uint32(km)+3)))
	amg = int32(*(*uint8)(unsafe.Add(a, uint32(km)+4)))
	nb = amf<<8 | amg | 262144
	goto jn
bw:
	amp = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nb
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = amp
	amq = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	acj = km
	ack = nb
	acl = b
	acm = p
	acn = q
	aco = h
	acp = amq
	acq = I
	acr = J
	goto eo
e8:
	EL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(am6) <= uint32(EL) {
		goto e9
	}
	EM = b + EL<<2
	EN = *(*int32)(unsafe.Add(a, uint32(EM)+88))
	if EN == -1 {
		goto e9
	}
	am7 = *(*int32)(unsafe.Add(a, uint32(EM+92)))
	if EN == am7 {
		h = dw
		goto d
	}
m9:
	sf = 1
	nk = se
na:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(nk) < uint32(sf) {
		goto nb
	}
	am9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ana = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = d - 1
	EO = Fn5534(m, am9, ana, b, e, A+8)
	a = m.M
	d = m.StepsLeft
	if EO == 0 {
		goto nc
	}
	if EO < 1 {
		goto nd
	}
	EP = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = EP
	ER = EP
ne:
	ES = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ES == 0 {
		aC = dw
		goto k
	}
	anc = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(anc) < uint32(ER) {
		goto nf
	}
	and = *(*int32)(unsafe.Add(a, uint32(o)))
	if and == 0 {
		aC = dw
		goto k
	}
nf:
	ET = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ET
	if ES == ET {
		aC = dw
		goto k
	}
	goto b
jb:
	*(*int32)(unsafe.Add(a, uint32(b))) = e0 + 1
	am3 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	sd = am3 << 2
	am4 = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am4
	EK = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = EK
	am5 = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[10])))
	se = EK
	dw = am5
	goto e8
jc:
	amR = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+1)))
	EB = 8
	amS = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+2)))
	EC = amR<<(uint(EB)%32) | amS
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = EC
	amT = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+3)))
	amU = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+4)))
	sc = amT<<(uint(EB)%32) | amU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = sc
	amV = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	*(*int32)(unsafe.Add(a, uint32(b))) = e0 + 5
	if sc != 0 {
		goto ng
	}
	ED = -1
nh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ED
	amW = *(*int32)(unsafe.Add(a, uint32(amV<<2)+uint32(_consts[10])))
	se = EC
	dw = amW
	goto e8
ng:
	ED = sc
	goto nh
jd:
	am1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am1 + am2
	goto d
je:
	EG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	amY = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(EG) < uint32(amY) {
		aC = h
		goto k
	}
	EH = EG
	goto jf
e9:
	if se == 0 {
		h = dw
		goto d
	}
	am8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+129)))
	if am8&2 != 0 {
		h = dw
		goto d
	}
	goto m9
nb:
	EU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if nk == EU {
		h = dw
		goto d
	}
	if dw != 0 {
		goto ni
	}
	acJ = 0
	xZ = b
	acK = p
	acL = q
	acM = I
	acN = J
	goto ek
nc:
	ane = *(*int32)(unsafe.Add(a, uint32(b)+56))
	anf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ane + anf
	ang = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sf = sf + 1
	nk = ang
	goto na
nd:
	EQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	anb = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(EQ) < uint32(anb) {
		aC = dw
		goto k
	}
	ER = EQ
	goto ne
ni:
	anh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = anh
	ani = *(*int32)(unsafe.Add(a, uint32(b)+20))
	EV = b + ani<<2
	anj = *(*int32)(unsafe.Add(a, uint32(EV+92)))
	ank = *(*int32)(unsafe.Add(a, uint32(EV+88)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = anj - ank
	EW = EU
	nl = nk
	sg = 1
nj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(EW) <= uint32(nl) {
		goto cr
	}
	anl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	anm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = d - 1
	EX = Fn5534(m, anl, anm, b, e, A+8)
	a = m.M
	d = m.StepsLeft
	if EX == 0 {
		goto nk
	}
	if EX < 1 {
		goto cr
	}
	EY = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if EY == 0 {
		goto cr
	}
	ann = *(*int32)(unsafe.Add(a, uint32(i)))
	ano = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ann) <= uint32(ano) {
		goto cr
	}
	EZ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = EZ
	if EY != EZ {
		goto b
	}
cr:
	if sg == 0 {
		goto nl
	}
	anp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o6 = mr
	o7 = 2
	o8 = l
	x = p
	v = q
	aX = s
	o9 = dw
	pa = anp
	pb = J
	goto cd
nk:
	anq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = anq + E0
	anr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E0 == anr {
		goto nm
	}
	E1 = 0
nn:
	ans = *(*int32)(unsafe.Add(a, uint32(b)+36))
	EW = ans
	nl = nl + 1
	sg = E1
	goto nj
nl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nl
	xY = b
	acE = p
	acF = q
	acG = dw
	acH = I
	acI = J
	goto el
nm:
	E1 = sg
	goto nn
o:
	L = l
	N = aB
	goto e
C:
	C = df
	D = l
	E = p
	F = q
	G = s
	H = aB
	goto c
bD:
	C = 0
	D = l
	E = p
	F = q
	G = s
	H = aB
	goto c
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aJ == aP {
		h = aB
		goto d
	}
	if aB != 0 {
		goto no
	}
	J3 = 0
	if aE < J3 {
		goto np
	}
	dO = 0
	switch aE {
	case 0:
		yw = b
		adU = p
		adV = q
		adW = aE
		adX = I
		adY = J
		goto d6
	case 1:
		adP = dO
		yv = b
		adQ = p
		adR = q
		adS = I
		adT = J
		goto d7
	case 2:
		adK = dO
		yu = b
		adL = p
		adM = q
		adN = I
		adO = J
		goto d8
	case 3:
		adF = dO
		yt = b
		adG = p
		adH = q
		adI = I
		adJ = J
		goto d9
	case 4:
		adA = dO
		ys = b
		adB = p
		adC = q
		adD = I
		adE = J
		goto ea
	case 5:
		adv = dO
		yr = b
		adw = p
		adx = q
		ady = I
		adz = J
		goto eb
	case 6:
		adq = dO
		yq = b
		adr = p
		ads = q
		adt = I
		adu = J
		goto ec
	case 7, 8:
		adl = dO
		yp = b
		adm = p
		adn = q
		ado = I
		adp = J
		goto ed
	case 9:
		adg = dO
		yo = b
		adh = p
		adi = q
		adj = I
		adk = J
		goto ef
	case 10:
		adb = dO
		yn = b
		adc = p
		add = q
		ade = I
		adf = J
		goto eg
	case 11:
		ac6 = dO
		ym = b
		ac7 = p
		ac8 = q
		ac9 = I
		ada = J
		goto eh
	case 12:
		ac1 = dO
		yl = b
		ac2 = p
		ac3 = q
		ac4 = I
		ac5 = J
		goto ei
	case 13:
		acW = dO
		yk = b
		acX = p
		acY = q
		acZ = I
		ac0 = J
		goto ej
	default:
		a8 = dm
		a9 = A
		goto r
	}
i6:
	ts = 1
nq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(ts) {
		aE = cG
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auB = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bV) < uint32(auB) {
		goto nr
	}
	JU = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if JU == 0 {
		goto o
	}
	auC = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(auC) < uint32(bV) {
		goto ns
	}
	auD = *(*int32)(unsafe.Add(a, uint32(o)))
	if auD == 0 {
		goto o
	}
ns:
	JV = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = JV
	if JU == JV {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
i7:
	tp = 1
nt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(tp) {
		aE = cG
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aup = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bU) < uint32(aup) {
		goto nu
	}
	JL = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if JL == 0 {
		goto o
	}
	auq = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(auq) < uint32(bU) {
		goto nv
	}
	aur = *(*int32)(unsafe.Add(a, uint32(o)))
	if aur == 0 {
		goto o
	}
nv:
	JM = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = JM
	if JL == JM {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
i8:
	tn = 1
nw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(tn) {
		aE = cG
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aud = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bT) < uint32(aud) {
		goto nx
	}
	JD = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if JD == 0 {
		goto o
	}
	aue = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aue) < uint32(bT) {
		goto ny
	}
	auf = *(*int32)(unsafe.Add(a, uint32(o)))
	if auf == 0 {
		goto o
	}
ny:
	JE = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = JE
	if JD == JE {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
i9:
	Jt = 0
nz:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ju = Jt + 1
	if uint32(aD) < uint32(Ju) {
		aE = cG
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atY = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bS) < uint32(atY) {
		goto nA
	}
	n0 = 0
	Jv = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Jv == n0 {
		df = n0
		goto C
	}
	atZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(atZ) < uint32(bS) {
		goto nB
	}
	at0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if at0 == 0 {
		df = n0
		goto C
	}
nB:
	Jw = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Jw
	if Jv == Jw {
		C = n0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
ja:
	Jh = 0
nC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ji = Jh + 1
	if uint32(aD) < uint32(Ji) {
		aE = cG
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bR) < uint32(atI) {
		goto nD
	}
	nY = 0
	Jj = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Jj == nY {
		df = nY
		goto C
	}
	atJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(atJ) < uint32(bR) {
		goto nE
	}
	atK = *(*int32)(unsafe.Add(a, uint32(o)))
	if atK == 0 {
		df = nY
		goto C
	}
nE:
	Jk = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Jk
	if Jj == Jk {
		C = nY
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
iX:
	aZ = -1
	if aD == 0 {
		aE = aZ
		goto l
	}
	if bb != 22 {
		goto nF
	}
	sv = 1
	Gn = aD
nG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(Gn) < uint32(sv) {
		aE = aZ
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aps = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bJ) < uint32(aps) {
		goto nH
	}
	Go = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Go == 0 {
		goto o
	}
	apt = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(apt) < uint32(bJ) {
		goto nI
	}
	apu = *(*int32)(unsafe.Add(a, uint32(o)))
	if apu == 0 {
		goto o
	}
nI:
	Gp = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Gp
	if Go == Gp {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
i5:
	st = 1
nJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(st) {
		aE = cG
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	apc = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bH) < uint32(apc) {
		goto nK
	}
	Gc = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Gc == 0 {
		goto o
	}
	apd = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(apd) < uint32(bH) {
		goto nL
	}
	ape = *(*int32)(unsafe.Add(a, uint32(o)))
	if ape == 0 {
		goto o
	}
nL:
	Gd = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Gd
	if Gc == Gd {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
i4:
	F1 = 0
nM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	F2 = F1 + 1
	if uint32(aD) < uint32(F2) {
		aE = cG
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aoW = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bG) < uint32(aoW) {
		goto nN
	}
	nv = 0
	F3 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if F3 == nv {
		df = nv
		goto C
	}
	aoX = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aoX) < uint32(bG) {
		goto nO
	}
	aoY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aoY == 0 {
		df = nv
		goto C
	}
nO:
	F4 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = F4
	if F3 == F4 {
		C = nv
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
i3:
	sq = 1
nP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sq) {
		aE = cG
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aoF = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bF) < uint32(aoF) {
		goto nQ
	}
	FS = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if FS == 0 {
		goto o
	}
	aoG = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aoG) < uint32(bF) {
		goto nR
	}
	aoH = *(*int32)(unsafe.Add(a, uint32(o)))
	if aoH == 0 {
		goto o
	}
nR:
	FT = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = FT
	if FS == FT {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
i2:
	FI = 0
nS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	FJ = FI + 1
	if uint32(aD) < uint32(FJ) {
		aE = cG
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aoq = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bE) < uint32(aoq) {
		goto nT
	}
	ns = 0
	FK = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if FK == ns {
		df = ns
		goto C
	}
	aor = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aor) < uint32(bE) {
		goto nU
	}
	aos = *(*int32)(unsafe.Add(a, uint32(o)))
	if aos == 0 {
		df = ns
		goto C
	}
nU:
	FL = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = FL
	if FK == FL {
		C = ns
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
i1:
	Fy = 0
nV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Fz = Fy + 1
	if uint32(aD) < uint32(Fz) {
		aE = cG
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aob = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bD) < uint32(aob) {
		goto nW
	}
	nq = 0
	FA = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if FA == nq {
		df = nq
		goto C
	}
	aoc = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aoc) < uint32(bD) {
		goto nX
	}
	aod = *(*int32)(unsafe.Add(a, uint32(o)))
	if aod == 0 {
		df = nq
		goto C
	}
nX:
	FB = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = FB
	if FA == FB {
		C = nq
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
i0:
	Fo = 0
nY:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Fp = Fo + 1
	if uint32(aD) < uint32(Fp) {
		aE = cG
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	anV = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bC) < uint32(anV) {
		goto nZ
	}
	no = 0
	Fq = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Fq == no {
		df = no
		goto C
	}
	anW = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(anW) < uint32(bC) {
		goto n0
	}
	anX = *(*int32)(unsafe.Add(a, uint32(o)))
	if anX == 0 {
		df = no
		goto C
	}
n0:
	Fr = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Fr
	if Fq == Fr {
		C = no
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
iZ:
	sl = 1
n1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sl) {
		aE = cG
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	anH = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bB) < uint32(anH) {
		goto n2
	}
	Ff = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ff == 0 {
		goto o
	}
	anI = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(anI) < uint32(bB) {
		goto n3
	}
	anJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if anJ == 0 {
		goto o
	}
n3:
	Fg = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Fg
	if Ff == Fg {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
iY:
	if bb == 15 {
		goto o
	}
	sk = 1
n4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sk) {
		aE = cG
		goto l
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+56))
	anE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ko) < uint32(anE) {
		goto n5
	}
	Fc = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Fc == 0 {
		goto o
	}
	anF = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(anF) < uint32(ko) {
		goto n6
	}
	anG = *(*int32)(unsafe.Add(a, uint32(o)))
	if anG == 0 {
		goto o
	}
n6:
	Fd = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Fd
	if Fc == Fd {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
n5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ko + 1
	if t == 0 {
		goto fa
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	if uint32(kp) < 192 {
		goto fa
	}
	if kp&32 != 0 {
		goto n7
	}
	nm = 2
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ko + nm
fa:
	sk = sk + 1
	goto n4
n7:
	if kp&16 == 0 {
		nm = 3
		goto dr
	}
	if kp&8 == 0 {
		nm = 4
		goto dr
	}
	if kp&4 != 0 {
		goto n8
	}
	Fe = 5
n9:
	nm = Fe
	goto dr
n8:
	Fe = 6
	goto n9
n2:
	Fh = bB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Fh
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if t == 0 {
		gz = dx
		goto ap
	}
	if uint32(dx) < 192 {
		gz = dx
		goto ap
	}
	if dx&32 != 0 {
		goto oa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB + 2
	anK = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+1)))
	gz = dx<<6&1984 | anK&63
ap:
	anT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gz)>>6)&33554430)+uint32(_consts[0]))))
	anU = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+anT<<8+gz&127<<1))))
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(anU*12)+uint32(_consts[14]))))
	switch Fn + -5 {
	case 0, 4:
		goto ob
	default:
	}
	if base.B2i32(bb == 15)^base.B2i32(Fn != 8) != 0 {
		goto o
	}
oc:
	sl = sl + 1
	goto n1
oa:
	anL = int32(*(*uint8)(unsafe.Add(a, uint32(Fh))))
	nn = anL & 63
	if dx&16 == 0 {
		anM = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB + 3
		gz = nn<<6 | dx<<12&61440 | anM&63
		goto ap
	}
	if dx&8 == 0 {
		anN = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+3)))
		anO = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB + 4
		Fi = 63
		gz = nn<<12 | dx<<18&1835008 | anO&Fi<<6 | anN&Fi
		goto ap
	}
	anP = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	sm = 63
	Fj = anP & sm
	anQ = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+3)))
	Fk = anQ & sm
	anR = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+2)))
	Fl = anR & sm
	if dx&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB + 5
		gz = nn<<18 | dx<<24&50331648 | Fl<<12 | Fk<<6 | Fj
		goto ap
	}
	anS = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+5)))
	Fm = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB + Fm
	gz = nn<<24 | dx<<30&1073741824 | Fl<<18 | Fk<<12 | Fj<<(uint(Fm)%32) | anS&63
	goto ap
ob:
	if bb == 15 {
		goto o
	}
	goto oc
nZ:
	Fs = bC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Fs
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if t == 0 {
		gA = dy
		goto aq
	}
	if uint32(dy) < 192 {
		gA = dy
		goto aq
	}
	if dy&32 != 0 {
		goto od
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC + 2
	anY = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+1)))
	gA = dy<<6&1984 | anY&63
aq:
	an7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gA)>>6)&33554430)+uint32(_consts[0]))))
	an8 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+an7<<8+gA&127<<1))))
	an9 = int32(*(*uint8)(unsafe.Add(a, uint32(an8*12)+uint32(_consts[14]))))
	aoa = *(*int32)(unsafe.Add(a, uint32(an9<<2)+uint32(_consts[15])))
	if base.B2i32(bb == 15)^base.B2i32(aoa != e2) == 0 {
		Fo = Fp
		goto nY
	}
	goto bD
od:
	anZ = int32(*(*uint8)(unsafe.Add(a, uint32(Fs))))
	np = anZ & 63
	if dy&16 == 0 {
		an0 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC + 3
		gA = np<<6 | dy<<12&61440 | an0&63
		goto aq
	}
	if dy&8 == 0 {
		an1 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+3)))
		an2 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC + 4
		Ft = 63
		gA = np<<12 | dy<<18&1835008 | an2&Ft<<6 | an1&Ft
		goto aq
	}
	an3 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+4)))
	sn = 63
	Fu = an3 & sn
	an4 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+3)))
	Fv = an4 & sn
	an5 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
	Fw = an5 & sn
	if dy&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC + 5
		gA = np<<18 | dy<<24&50331648 | Fw<<12 | Fv<<6 | Fu
		goto aq
	}
	an6 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+5)))
	Fx = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC + Fx
	gA = np<<24 | dy<<30&1073741824 | Fw<<18 | Fv<<12 | Fu<<(uint(Fx)%32) | an6&63
	goto aq
nW:
	FC = bD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FC
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if t == 0 {
		gB = dz
		goto ar
	}
	if uint32(dz) < 192 {
		gB = dz
		goto ar
	}
	if dz&32 != 0 {
		goto oe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD + 2
	aoe = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	gB = dz<<6&1984 | aoe&63
ar:
	aon = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gB)>>6)&33554430)+uint32(_consts[0]))))
	aoo = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aon<<8+gB&127<<1))))
	aop = int32(*(*uint8)(unsafe.Add(a, uint32(aoo*12)+uint32(_consts[14]))))
	if base.B2i32(bb == 15)^base.B2i32(e2 != aop) != 0 {
		goto bD
	}
	Fy = Fz
	goto nV
oe:
	aof = int32(*(*uint8)(unsafe.Add(a, uint32(FC))))
	nr = aof & 63
	if dz&16 == 0 {
		aog = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD + 3
		gB = nr<<6 | dz<<12&61440 | aog&63
		goto ar
	}
	if dz&8 == 0 {
		aoh = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+3)))
		aoi = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD + 4
		FD = 63
		gB = nr<<12 | dz<<18&1835008 | aoi&FD<<6 | aoh&FD
		goto ar
	}
	aoj = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	so = 63
	FE = aoj & so
	aok = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+3)))
	FF = aok & so
	aol = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2)))
	FG = aol & so
	if dz&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD + 5
		gB = nr<<18 | dz<<24&50331648 | FG<<12 | FF<<6 | FE
		goto ar
	}
	aom = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+5)))
	FH = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD + FH
	gB = nr<<24 | dz<<30&1073741824 | FG<<18 | FF<<12 | FE<<(uint(FH)%32) | aom&63
	goto ar
nT:
	FM = bE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FM
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if t == 0 {
		gC = dA
		goto as
	}
	if uint32(dA) < 192 {
		gC = dA
		goto as
	}
	if dA&32 != 0 {
		goto of
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE + 2
	aot = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	gC = dA<<6&1984 | aot&63
as:
	aoC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gC)>>6)&33554430)+uint32(_consts[0]))))
	aoD = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aoC<<8+gC&127<<1))))
	aoE = int32(*(*uint8)(unsafe.Add(a, uint32(aoD*12)+uint32(_consts[23]))))
	if base.B2i32(bb == 15)^base.B2i32(e2 != aoE) != 0 {
		goto bD
	}
	FI = FJ
	goto nS
of:
	aou = int32(*(*uint8)(unsafe.Add(a, uint32(FM))))
	nt = aou & 63
	if dA&16 == 0 {
		aov = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE + 3
		gC = nt<<6 | dA<<12&61440 | aov&63
		goto as
	}
	if dA&8 == 0 {
		aow = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+3)))
		aox = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE + 4
		FN = 63
		gC = nt<<12 | dA<<18&1835008 | aox&FN<<6 | aow&FN
		goto as
	}
	aoy = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	sp = 63
	FO = aoy & sp
	aoz = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+3)))
	FP = aoz & sp
	aoA = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	FQ = aoA & sp
	if dA&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE + 5
		gC = nt<<18 | dA<<24&50331648 | FQ<<12 | FP<<6 | FO
		goto as
	}
	aoB = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+5)))
	FR = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE + FR
	gC = nt<<24 | dA<<30&1073741824 | FQ<<18 | FP<<12 | FO<<(uint(FR)%32) | aoB&63
	goto as
nQ:
	FU = bF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FU
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if t == 0 {
		gD = dB
		goto at
	}
	if uint32(dB) < 192 {
		gD = dB
		goto at
	}
	if dB&32 != 0 {
		goto og
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF + 2
	aoI = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	gD = dB<<6&1984 | aoI&63
at:
	aoR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gD)>>6)&33554430)+uint32(_consts[0]))))
	aoS = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aoR<<8+gD&127<<1))))
	F0 = aoS * 12
	aoT = int32(*(*uint8)(unsafe.Add(a, uint32(F0)+uint32(_consts[23]))))
	if e2 == aoT {
		goto oh
	}
	aoU = int32(*(*uint16)(unsafe.Add(a, uint32(F0)+uint32(_consts[24]))))
	aoV = *(*int32)(unsafe.Add(a, uint32(10189440+int32(uint32(e2)>>3)&28+aoU&1023<<2)))
	if (base.B2i32(bb == 15)^int32(uint32(aoV)>>(uint(e2&31)%32)))&1 == 0 {
		goto o
	}
oi:
	sq = sq + 1
	goto nP
og:
	aoJ = int32(*(*uint8)(unsafe.Add(a, uint32(FU))))
	nu = aoJ & 63
	if dB&16 == 0 {
		aoK = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF + 3
		gD = nu<<6 | dB<<12&61440 | aoK&63
		goto at
	}
	if dB&8 == 0 {
		aoL = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+3)))
		aoM = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF + 4
		FV = 63
		gD = nu<<12 | dB<<18&1835008 | aoM&FV<<6 | aoL&FV
		goto at
	}
	aoN = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+4)))
	sr = 63
	FW = aoN & sr
	aoO = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+3)))
	FX = aoO & sr
	aoP = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+2)))
	FY = aoP & sr
	if dB&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF + 5
		gD = nu<<18 | dB<<24&50331648 | FY<<12 | FX<<6 | FW
		goto at
	}
	aoQ = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+5)))
	FZ = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF + FZ
	gD = nu<<24 | dB<<30&1073741824 | FY<<18 | FX<<12 | FW<<(uint(FZ)%32) | aoQ&63
	goto at
oh:
	if bb == 15 {
		goto o
	}
	goto oi
nN:
	F5 = bG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F5
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if t == 0 {
		gE = dC
		goto au
	}
	if uint32(dC) < 192 {
		gE = dC
		goto au
	}
	if dC&32 != 0 {
		goto oj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG + 2
	aoZ = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	gE = dC<<6&1984 | aoZ&63
au:
	ao8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gE)>>6)&33554430)+uint32(_consts[0]))))
	Gb = 1
	ao9 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+ao8<<8+gE&127<<(uint(Gb)%32)))))
	apa = int32(*(*uint8)(unsafe.Add(a, uint32(ao9*12)+uint32(_consts[14]))))
	apb = *(*int32)(unsafe.Add(a, uint32(apa<<2)+uint32(_consts[15])))
	if base.B2i32(bb == 15)^base.B2i32(apb&-3 != Gb) != 0 {
		goto bD
	}
	F1 = F2
	goto nM
oj:
	ao0 = int32(*(*uint8)(unsafe.Add(a, uint32(F5))))
	nw = ao0 & 63
	if dC&16 == 0 {
		ao1 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG + 3
		gE = nw<<6 | dC<<12&61440 | ao1&63
		goto au
	}
	if dC&8 == 0 {
		ao2 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+3)))
		ao3 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG + 4
		F6 = 63
		gE = nw<<12 | dC<<18&1835008 | ao3&F6<<6 | ao2&F6
		goto au
	}
	ao4 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	ss = 63
	F7 = ao4 & ss
	ao5 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+3)))
	F8 = ao5 & ss
	ao6 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+2)))
	F9 = ao6 & ss
	if dC&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG + 5
		gE = nw<<18 | dC<<24&50331648 | F9<<12 | F8<<6 | F7
		goto au
	}
	ao7 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+5)))
	Ga = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG + Ga
	gE = nw<<24 | dC<<30&1073741824 | F9<<18 | F8<<12 | F7<<(uint(Ga)%32) | ao7&63
	goto au
nK:
	Ge = bH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ge
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if t == 0 {
		bI = dD
		goto av
	}
	if uint32(dD) < 192 {
		bI = dD
		goto av
	}
	if dD&32 != 0 {
		goto ok
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH + 2
	apf = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	bI = dD<<6&1984 | apf&63
av:
	if uint32(bI+-8192) < 11 {
		goto O
	}
	Gk = bI + -9
	if 23 < uint32(Gk) {
		goto ol
	}
	if int32(1)<<(uint(Gk)%32)&8388639 != 0 {
		goto O
	}
ol:
	Gl = bI + -8232
	if 7 < uint32(Gl) {
		goto om
	}
	if int32(1)<<(uint(Gl)%32)&131 != 0 {
		goto O
	}
om:
	if bI == 133 {
		goto O
	}
	if bI == 160 {
		goto O
	}
	if bI == 5760 {
		goto O
	}
	if bI == 6158 {
		goto O
	}
	if bI == 12288 {
		goto O
	}
	if bI != 8287 {
		goto on
	}
O:
	if bb == 15 {
		goto o
	}
oo:
	st = st + 1
	goto nJ
ok:
	apg = int32(*(*uint8)(unsafe.Add(a, uint32(Ge))))
	nx = apg & 63
	if dD&16 == 0 {
		aph = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH + 3
		bI = nx<<6 | dD<<12&61440 | aph&63
		goto av
	}
	if dD&8 == 0 {
		api = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+3)))
		apj = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH + 4
		Gf = 63
		bI = nx<<12 | dD<<18&1835008 | apj&Gf<<6 | api&Gf
		goto av
	}
	apk = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	su = 63
	Gg = apk & su
	apl = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+3)))
	Gh = apl & su
	apm = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+2)))
	Gi = apm & su
	if dD&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH + 5
		bI = nx<<18 | dD<<24&50331648 | Gi<<12 | Gh<<6 | Gg
		goto av
	}
	apn = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+5)))
	Gj = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH + Gj
	bI = nx<<24 | dD<<30&1073741824 | Gi<<18 | Gh<<12 | Gg<<(uint(Gj)%32) | apn&63
	goto av
on:
	Gm = 6
	apo = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(Gm)%32))&33554430)+uint32(_consts[0]))))
	app = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+apo<<8+bI&127<<1))))
	apq = int32(*(*uint8)(unsafe.Add(a, uint32(app*12)+uint32(_consts[14]))))
	apr = *(*int32)(unsafe.Add(a, uint32(apq<<2)+uint32(_consts[15])))
	if base.B2i32(bb == 15)^base.B2i32(apr != Gm) != 0 {
		goto o
	}
	goto oo
nF:
	if t == 0 {
		goto op
	}
	switch bb + -6 {
	case 0:
		goto oq
	case 1:
		goto or
	case 2:
		goto os
	case 3:
		goto ot
	case 4:
		goto ou
	case 5:
		goto ov
	case 6:
		goto ow
	case 7:
		goto ox
	case 8:
		goto oy
	default:
		a8 = dm
		a9 = A
		goto r
	case 11:
		goto oz
	case 12:
		goto oA
	case 13:
		goto oB
	case 14:
		goto oC
	case 15:
		goto oD
	}
nH:
	ny = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ny
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if t == 0 {
		gF = dE
		hK = ny
		goto aw
	}
	if uint32(dE) < 192 {
		gF = dE
		hK = ny
		goto aw
	}
	if dE&32 != 0 {
		goto oE
	}
	Gq = bJ + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gq
	apv = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+1)))
	gF = dE<<6&1984 | apv&63
	hK = Gq
aw:
	apE = *(*int32)(unsafe.Add(a, uint32(e)+76))
	apF = *(*int32)(unsafe.Add(a, uint32(e)+84))
	GA = base.I32_div_s(gF, int32(128))
	GB = 1
	apG = int32(*(*uint16)(unsafe.Add(a, uint32(GA<<(uint(GB)%32))+uint32(_consts[0]))))
	apH = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+apG<<8+(gF-GA<<7)<<(uint(GB)%32)))))
	apI = int32(*(*uint8)(unsafe.Add(a, uint32(apH*12)+uint32(_consts[1]))))
	sx = hK
	sy = 0
	sz = apI
	bK = sx
	GC = sy
	iK = sz
oF:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(apF) <= uint32(bK) {
		goto cs
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	GD = 1
	if B == 0 {
		gG = dF
		hL = GD
		goto ax
	}
	if uint32(dF) < 192 {
		gG = dF
		hL = GD
		goto ax
	}
	apJ = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	kq = apJ & 63
	if dF&32 != 0 {
		goto oG
	}
	gG = dF<<6&1984 | kq
	hL = 2
ax:
	apR = *(*int32)(unsafe.Add(a, uint32(iK<<2)+uint32(_consts[2])))
	apS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gG)>>6)&33554430)+uint32(_consts[0]))))
	GJ = 1
	apT = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+apS<<8+gG&127<<(uint(GJ)%32)))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(apT*12)+uint32(_consts[1]))))
	if int32(uint32(apR)>>(uint(hM)%32))&GJ == 0 {
		goto cs
	}
	if (base.B2i32(iK != 13)|base.B2i32(hM != 14)|GC)&1 == 0 {
		goto cs
	}
	if iK != 11 {
		goto ds
	}
	if hM != 11 {
		goto ds
	}
	if B != 0 {
		goto oH
	}
	GL = bK + -1
oI:
	nA = GL
	sC = 0
oJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(nA) <= uint32(apE) {
		goto fb
	}
	if B == 0 {
		goto oK
	}
	fS = nA
oL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gH = fS + -1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if dG&192 == 128 {
		fS = gH
		goto oL
	}
	if uint32(dG) < 192 {
		hN = gH
		gI = dG
		goto ay
	}
	apV = int32(*(*uint8)(unsafe.Add(a, uint32(fS+0))))
	kr = apV & 63
	if dG&32 != 0 {
		goto oM
	}
	hN = gH
	gI = dG<<6&1984 | kr
ay:
	ap4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gI)>>6)&33554430)+uint32(_consts[0]))))
	ap5 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+ap4<<8+gI&127<<1))))
	ap6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap5*12)+uint32(_consts[1]))))
	if ap6 != 11 {
		goto fb
	}
	nA = hN
	sC = sC + 1
	goto oJ
oE:
	apw = int32(*(*uint8)(unsafe.Add(a, uint32(ny))))
	nz = apw & 63
	if dE&16 == 0 {
		apx = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+2)))
		Gr = bJ + 3
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gr
		gF = nz<<6 | dE<<12&61440 | apx&63
		hK = Gr
		goto aw
	}
	if dE&8 == 0 {
		apy = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+3)))
		apz = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+2)))
		Gs = bJ + 4
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gs
		Gt = 63
		gF = nz<<12 | dE<<18&1835008 | apz&Gt<<6 | apy&Gt
		hK = Gs
		goto aw
	}
	apA = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+4)))
	sw = 63
	Gu = apA & sw
	apB = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+3)))
	Gv = apB & sw
	apC = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+2)))
	Gw = apC & sw
	if dE&4 == 0 {
		Gx = bJ + 5
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gx
		gF = nz<<18 | dE<<24&50331648 | Gw<<12 | Gv<<6 | Gu
		hK = Gx
		goto aw
	}
	apD = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+5)))
	Gy = 6
	Gz = bJ + Gy
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gz
	gF = nz<<24 | dE<<30&1073741824 | Gw<<18 | Gv<<12 | Gu<<(uint(Gy)%32) | apD&63
	hK = Gz
	goto aw
oN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	ap7 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if uint32(bK) < uint32(ap7) {
		goto dt
	}
	GT = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if GT == 0 {
		goto dt
	}
	ap8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ap8) < uint32(bK) {
		goto oO
	}
	ap9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if ap9 == 0 {
		goto dt
	}
oO:
	GU = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = GU
	if GT != GU {
		goto b
	}
dt:
	aqa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sv = sv + 1
	Gn = aqa
	goto nG
cs:
	goto oN
oG:
	if dF&16 == 0 {
		apK = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+2)))
		gG = kq<<6 | dF<<12&61440 | apK&63
		hL = 3
		goto ax
	}
	if dF&8 == 0 {
		apL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+2)))
		GE = 63
		apM = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+3)))
		gG = kq<<12 | dF<<18&1835008 | apL&GE<<6 | apM&GE
		hL = 4
		goto ax
	}
	apN = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+4)))
	sA = 63
	GF = apN & sA
	apO = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+3)))
	GG = apO & sA
	apP = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+2)))
	GH = apP & sA
	if dF&4 == 0 {
		gG = kq<<18 | dF<<24&50331648 | GH<<12 | GG<<6 | GF
		hL = 5
		goto ax
	}
	GI = 6
	apQ = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+5)))
	gG = kq<<24 | dF<<30&1073741824 | GH<<18 | GG<<12 | GF<<(uint(GI)%32) | apQ&63
	hL = GI
	goto ax
ds:
	sE = 14
	if iK != sE {
		goto oP
	}
	GR = sE
oQ:
	if hM != 3 {
		goto oR
	}
	GS = GR
oS:
	sx = bK + hL
	sy = base.B2i32(iK == sE) & base.B2i32(hM == 13)
	sz = GS
	bK = sx
	GC = sy
	iK = sz
	goto oF
oH:
	GK = bK
oT:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	sB = GK + -1
	apU = int32(*(*int8)(unsafe.Add(a, uint32(sB))))
	if apU < -64 {
		GK = sB
		goto oT
	}
	GL = sB
	goto oI
fb:
	if sC&1 != 0 {
		goto cs
	}
	goto ds
oK:
	GQ = nA + -1
	ap3 = int32(*(*uint8)(unsafe.Add(a, uint32(GQ))))
	hN = GQ
	gI = ap3
	goto ay
oM:
	if dG&16 == 0 {
		apW = int32(*(*uint8)(unsafe.Add(a, uint32(fS+1))))
		hN = gH
		gI = kr<<6 | dG<<12&61440 | apW&63
		goto ay
	}
	if dG&8 == 0 {
		apX = int32(*(*uint8)(unsafe.Add(a, uint32(fS+1))))
		GM = 63
		apY = int32(*(*uint8)(unsafe.Add(a, uint32(fS+2))))
		hN = gH
		gI = kr<<12 | dG<<18&1835008 | apX&GM<<6 | apY&GM
		goto ay
	}
	apZ = int32(*(*uint8)(unsafe.Add(a, uint32(fS+3))))
	sD = 63
	GN = apZ & sD
	ap0 = int32(*(*uint8)(unsafe.Add(a, uint32(fS+2))))
	GO = ap0 & sD
	ap1 = int32(*(*uint8)(unsafe.Add(a, uint32(fS+1))))
	GP = ap1 & sD
	if dG&4 == 0 {
		hN = gH
		gI = kr<<18 | dG<<24&50331648 | GP<<12 | GO<<6 | GN
		goto ay
	}
	ap2 = int32(*(*uint8)(unsafe.Add(a, uint32(fS+4))))
	hN = gH
	gI = kr<<24 | dG<<30&1073741824 | GP<<18 | GO<<12 | GN<<6 | ap2&63
	goto ay
oP:
	GR = hM
	goto oQ
oR:
	GS = hM
	goto oS
j:
	C = 0
	D = l
	E = p
	F = q
	G = s
	H = aB
	goto c
P:
	C = gP
	D = l
	E = p
	F = q
	G = s
	H = aB
	goto c
n:
	aC = aB
	goto k
op:
	switch bb + -6 {
	case 0:
		goto oU
	case 1:
		goto oV
	case 2:
		goto oW
	case 3:
		goto oX
	case 4:
		goto oY
	case 5:
		goto oZ
	case 6:
		goto o0
	case 7:
		goto o1
	default:
		a8 = dm
		a9 = A
		goto r
	case 11:
		goto o2
	case 12:
		goto o3
	case 13:
		goto o4
	case 14:
		goto o5
	case 15:
		goto o6
	}
ov:
	s2 = 1
o7:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(s2) {
		aE = aZ
		goto l
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ask = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nM) < uint32(ask) {
		goto o8
	}
	In = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if In == 0 {
		goto j
	}
	asl = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(asl) < uint32(nM) {
		goto o9
	}
	asm = *(*int32)(unsafe.Add(a, uint32(o)))
	if asm == 0 {
		goto j
	}
o9:
	Io = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Io
	if In == Io {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
ou:
	s1 = 1
pa:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(s1) {
		aE = aZ
		goto l
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	asd = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nL) < uint32(asd) {
		goto pb
	}
	Ij = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ij == 0 {
		goto j
	}
	ase = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ase) < uint32(nL) {
		goto pc
	}
	asf = *(*int32)(unsafe.Add(a, uint32(o)))
	if asf == 0 {
		goto j
	}
pc:
	Ik = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ik
	if Ij == Ik {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
ot:
	sZ = 1
pd:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sZ) {
		aE = aZ
		goto l
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nK) < uint32(ar8) {
		goto pe
	}
	If = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if If == 0 {
		goto j
	}
	ar9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ar9) < uint32(nK) {
		goto pf
	}
	asa = *(*int32)(unsafe.Add(a, uint32(o)))
	if asa == 0 {
		goto j
	}
pf:
	Ig = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ig
	if If == Ig {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
os:
	sY = 1
pg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sY) {
		aE = aZ
		goto l
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nJ) < uint32(ar1) {
		goto ph
	}
	Ib = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ib == 0 {
		goto j
	}
	ar2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ar2) < uint32(nJ) {
		goto pi
	}
	ar3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if ar3 == 0 {
		goto j
	}
pi:
	Ic = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ic
	if Ib == Ic {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
or:
	sW = 1
pj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sW) {
		aE = aZ
		goto l
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	arW = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nI) < uint32(arW) {
		goto pk
	}
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if H7 == 0 {
		goto j
	}
	arX = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(arX) < uint32(nI) {
		goto pl
	}
	arY = *(*int32)(unsafe.Add(a, uint32(o)))
	if arY == 0 {
		goto j
	}
pl:
	H8 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = H8
	if H7 == H8 {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oq:
	sU = 1
pm:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sU) {
		aE = aZ
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	arI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bQ) < uint32(arI) {
		goto pn
	}
	HZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if HZ == 0 {
		goto j
	}
	arJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(arJ) < uint32(bQ) {
		goto po
	}
	arK = *(*int32)(unsafe.Add(a, uint32(o)))
	if arK == 0 {
		goto j
	}
po:
	H0 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = H0
	if HZ == H0 {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oD:
	sS = 1
pp:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sS) {
		aE = aZ
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	arw = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bP) < uint32(arw) {
		goto pq
	}
	HR = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if HR == 0 {
		goto j
	}
	arx = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(arx) < uint32(bP) {
		goto pr
	}
	ary = *(*int32)(unsafe.Add(a, uint32(o)))
	if ary == 0 {
		goto j
	}
pr:
	HS = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = HS
	if HR == HS {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oC:
	sQ = 1
ps:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sQ) {
		aE = aZ
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ark = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bO) < uint32(ark) {
		goto pt
	}
	HJ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if HJ == 0 {
		goto j
	}
	arl = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(arl) < uint32(bO) {
		goto pu
	}
	arm = *(*int32)(unsafe.Add(a, uint32(o)))
	if arm == 0 {
		goto j
	}
pu:
	HK = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = HK
	if HJ == HK {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oB:
	sO = 1
pv:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sO) {
		aE = aZ
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bN) < uint32(aq8) {
		goto pw
	}
	HB = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if HB == 0 {
		goto j
	}
	aq9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aq9) < uint32(bN) {
		goto px
	}
	ara = *(*int32)(unsafe.Add(a, uint32(o)))
	if ara == 0 {
		goto j
	}
px:
	HC = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = HC
	if HB == HC {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oA:
	sM = 1
py:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sM) {
		aE = aZ
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aqW = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bM) < uint32(aqW) {
		goto pz
	}
	Ht = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ht == 0 {
		goto j
	}
	aqX = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aqX) < uint32(bM) {
		goto pA
	}
	aqY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aqY == 0 {
		goto j
	}
pA:
	Hu = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Hu
	if Ht == Hu {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oz:
	sJ = 1
pB:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sJ) {
		aE = aZ
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aqH = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bL) < uint32(aqH) {
		goto pC
	}
	Hh = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Hh == 0 {
		goto j
	}
	aqI = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aqI) < uint32(bL) {
		goto pD
	}
	aqJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if aqJ == 0 {
		goto j
	}
pD:
	Hi = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Hi
	if Hh == Hi {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oy:
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aqG = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aqG-aD) < uint32(Hg) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hg + aD
	aE = aZ
	goto l
ox:
	sH = 1
pE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(sH) {
		aE = aZ
		goto l
	}
	sI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aqB = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aqB) <= uint32(sI) {
		goto pF
	}
	ku = sI + 1
pG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ku
	aqC = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aqC) <= uint32(ku) {
		goto pH
	}
	aqD = int32(*(*int8)(unsafe.Add(a, uint32(ku))))
	if aqD < -64 {
		ku = ku + 1
		goto pG
	}
pH:
	sH = sH + 1
	goto pE
ow:
	sF = 1
	GV = aD
pI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(GV) < uint32(sF) {
		aE = aZ
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nB = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bn) < uint32(nB) {
		goto pJ
	}
	GW = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if GW == 0 {
		goto j
	}
	aqb = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aqb) < uint32(bn) {
		goto pK
	}
	aqc = *(*int32)(unsafe.Add(a, uint32(o)))
	if aqc == 0 {
		goto j
	}
pK:
	GX = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = GX
	if GW == GX {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
pJ:
	GY = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if GY == 0 {
		goto pL
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if B == 0 {
		fT = dH
		goto az
	}
	if uint32(dH) < 192 {
		fT = dH
		goto az
	}
	aqd = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	ks = aqd & 63
	if dH&32 != 0 {
		goto pM
	}
	fT = dH<<6&1984 | ks
az:
	if GY != 2 {
		goto pN
	}
	G4 = 1
	switch fT + -10 {
	case 0:
		gJ = G4
		goto Q
	default:
		G9 = 0
	case 3:
		goto pO
	}
pP:
	Ha = G9
pQ:
	if Ha != 0 {
		goto j
	}
	aqn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fU = aqn
du:
	Hc = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Hc == 0 {
		iL = fU
		goto bE
	}
	aqs = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fU+1) < uint32(aqs) {
		iL = fU
		goto bE
	}
	aqt = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if aqt != 0 {
		iL = fU
		goto bE
	}
	aqu = *(*int32)(unsafe.Add(a, uint32(K)))
	if aqu != 2 {
		iL = fU
		goto bE
	}
	aqv = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	aqw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aqv != aqw {
		iL = fU
		goto bE
	}
	Hd = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Hd
	if Hc != Hd {
		goto b
	}
	aqx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iL = aqx
bE:
	kt = iL + 1
pR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kt
	aqy = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aqy) <= uint32(kt) {
		goto pS
	}
	aqz = int32(*(*int8)(unsafe.Add(a, uint32(kt))))
	if aqz < -64 {
		kt = kt + 1
		goto pR
	}
pS:
	aqA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sF = sF + 1
	GV = aqA
	goto pI
pL:
	Hb = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(nB-Hb) < uint32(bn) {
		fU = bn
		goto du
	}
	aqo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	aqp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aqo != aqp {
		fU = bn
		goto du
	}
	if Hb == 1 {
		goto j
	}
	aqq = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	aqr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if aqq == aqr {
		goto o
	}
	fU = bn
	goto du
pM:
	if dH&16 == 0 {
		aqe = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+2)))
		fT = ks<<6 | dH<<12&61440 | aqe&63
		goto az
	}
	if dH&8 == 0 {
		aqf = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+2)))
		GZ = 63
		aqg = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+3)))
		fT = ks<<12 | dH<<18&1835008 | aqf&GZ<<6 | aqg&GZ
		goto az
	}
	aqh = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	sG = 63
	G1 = aqh & sG
	aqi = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+3)))
	G2 = aqi & sG
	aqj = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+2)))
	G3 = aqj & sG
	if dH&4 == 0 {
		fT = ks<<18 | dH<<24&50331648 | G3<<12 | G2<<6 | G1
		goto az
	}
	aqk = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+5)))
	fT = ks<<24 | dH<<30&1073741824 | G3<<18 | G2<<12 | G1<<6 | aqk&63
	goto az
Q:
	*(*int32)(unsafe.Add(a, uint32(K))) = gJ
	G9 = 1
	goto pP
pN:
	G6 = 1
	switch fT + -10 {
	case 0, 1, 2:
		gJ = G6
		goto Q
	case 3:
		goto pT
	default:
	}
	if uint32(fT+-8232) < 2 {
		goto pU
	}
	if fT == 133 {
		goto pV
	}
	Ha = 0
	goto pQ
pO:
	if uint32(nB+-1) <= uint32(bn) {
		gJ = G4
		goto Q
	}
	aql = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	if aql == 10 {
		goto pW
	}
	G5 = 1
pX:
	gJ = G5
	goto Q
pW:
	G5 = 2
	goto pX
pU:
	gJ = 3
	goto Q
pV:
	if B != 0 {
		goto pY
	}
	G8 = 1
pZ:
	gJ = G8
	goto Q
pT:
	if uint32(nB+-1) <= uint32(bn) {
		gJ = G6
		goto Q
	}
	aqm = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	if aqm == 10 {
		goto p0
	}
	G7 = 1
p1:
	gJ = G7
	goto Q
p0:
	G7 = 2
	goto p1
pY:
	G8 = 2
	goto pZ
pF:
	He = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if He == 0 {
		goto j
	}
	aqE = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aqE) < uint32(sI) {
		goto p2
	}
	aqF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aqF == 0 {
		goto j
	}
p2:
	Hf = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Hf
	if He == Hf {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
pC:
	sK = bL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sK
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if uint32(e3) < 192 {
		gK = e3
		gL = sK
		goto bF
	}
	if e3&32 != 0 {
		goto p3
	}
	Hj = bL + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hj
	aqK = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	gK = e3<<6&1984 | aqK&63
	gL = Hj
bF:
	switch gK + -10 {
	case 0:
		goto ct
	case 1, 2:
		goto fc
	case 3:
		goto p4
	default:
	}
	if uint32(gK+-8232) < 2 {
		goto fc
	}
	if gK != 133 {
		goto j
	}
fc:
	aqT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+62)))
	if aqT == 2 {
		goto j
	}
ct:
	sJ = sJ + 1
	goto pB
p3:
	aqL = int32(*(*uint8)(unsafe.Add(a, uint32(sK))))
	nC = aqL & 63
	if e3&16 == 0 {
		aqM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
		Hk = bL + 3
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hk
		gK = nC<<6 | e3<<12&61440 | aqM&63
		gL = Hk
		goto bF
	}
	if e3&8 == 0 {
		aqN = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+3)))
		aqO = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
		Hl = bL + 4
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hl
		Hm = 63
		gK = nC<<12 | e3<<18&1835008 | aqO&Hm<<6 | aqN&Hm
		gL = Hl
		goto bF
	}
	aqP = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+4)))
	sL = 63
	Hn = aqP & sL
	aqQ = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+3)))
	Ho = aqQ & sL
	aqR = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	Hp = aqR & sL
	if e3&4 == 0 {
		Hq = bL + 5
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hq
		gK = nC<<18 | e3<<24&50331648 | Hp<<12 | Ho<<6 | Hn
		gL = Hq
		goto bF
	}
	aqS = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+5)))
	Hr = 6
	Hs = bL + Hr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hs
	gK = nC<<24 | e3<<30&1073741824 | Hp<<18 | Ho<<12 | Hn<<(uint(Hr)%32) | aqS&63
	gL = Hs
	goto bF
p4:
	aqU = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aqU) <= uint32(gL) {
		goto ct
	}
	aqV = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if aqV != 10 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gL + 1
	goto ct
pz:
	Hv = bM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hv
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if uint32(e4) < 192 {
		cM = e4
		goto bG
	}
	if e4&32 != 0 {
		goto p5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM + 2
	aqZ = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+1)))
	cM = e4<<6&1984 | aqZ&63
bG:
	if uint32(cM+-8192) < 11 {
		goto n
	}
	if cM == 9 {
		goto n
	}
	if cM == 32 {
		goto n
	}
	if cM == 160 {
		goto n
	}
	if cM == 5760 {
		goto n
	}
	if cM == 6158 {
		goto n
	}
	if cM == 8239 {
		goto n
	}
	if cM == 8287 {
		goto n
	}
	if cM == 12288 {
		goto n
	}
	sM = sM + 1
	goto py
p5:
	aq0 = int32(*(*uint8)(unsafe.Add(a, uint32(Hv))))
	nD = aq0 & 63
	if e4&16 == 0 {
		aq1 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM + 3
		cM = nD<<6 | e4<<12&61440 | aq1&63
		goto bG
	}
	if e4&8 == 0 {
		aq2 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+3)))
		aq3 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM + 4
		Hw = 63
		cM = nD<<12 | e4<<18&1835008 | aq3&Hw<<6 | aq2&Hw
		goto bG
	}
	aq4 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+4)))
	sN = 63
	Hx = aq4 & sN
	aq5 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+3)))
	Hy = aq5 & sN
	aq6 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+2)))
	Hz = aq6 & sN
	if e4&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM + 5
		cM = nD<<18 | e4<<24&50331648 | Hz<<12 | Hy<<6 | Hx
		goto bG
	}
	aq7 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+5)))
	HA = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM + HA
	cM = nD<<24 | e4<<30&1073741824 | Hz<<18 | Hy<<12 | Hx<<(uint(HA)%32) | aq7&63
	goto bG
pw:
	HD = bN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HD
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if uint32(e5) < 192 {
		cN = e5
		goto bH
	}
	if e5&32 != 0 {
		goto p6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN + 2
	arb = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+1)))
	cN = e5<<6&1984 | arb&63
bH:
	if uint32(cN+-8192) < 11 {
		goto R
	}
	if cN == 9 {
		goto R
	}
	if cN == 32 {
		goto R
	}
	if cN == 160 {
		goto R
	}
	if cN == 5760 {
		goto R
	}
	if cN == 6158 {
		goto R
	}
	if cN == 8239 {
		goto R
	}
	if cN == 12288 {
		goto R
	}
	if cN != 8287 {
		goto n
	}
R:
	sO = sO + 1
	goto pv
p6:
	arc = int32(*(*uint8)(unsafe.Add(a, uint32(HD))))
	nE = arc & 63
	if e5&16 == 0 {
		ard = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN + 3
		cN = nE<<6 | e5<<12&61440 | ard&63
		goto bH
	}
	if e5&8 == 0 {
		are = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+3)))
		arf = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN + 4
		HE = 63
		cN = nE<<12 | e5<<18&1835008 | arf&HE<<6 | are&HE
		goto bH
	}
	arg = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+4)))
	sP = 63
	HF = arg & sP
	arh = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+3)))
	HG = arh & sP
	ari = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+2)))
	HH = ari & sP
	if e5&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN + 5
		cN = nE<<18 | e5<<24&50331648 | HH<<12 | HG<<6 | HF
		goto bH
	}
	arj = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+5)))
	HI = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN + HI
	cN = nE<<24 | e5<<30&1073741824 | HH<<18 | HG<<12 | HF<<(uint(HI)%32) | arj&63
	goto bH
pt:
	HL = bO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HL
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if uint32(e6) < 192 {
		gM = e6
		goto bI
	}
	if e6&32 != 0 {
		goto p7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO + 2
	arn = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+1)))
	gM = e6<<6&1984 | arn&63
bI:
	if uint32(gM+-10) < 4 {
		goto n
	}
	if uint32(gM+-8232) < 2 {
		goto n
	}
	if gM == 133 {
		goto n
	}
	sQ = sQ + 1
	goto ps
p7:
	aro = int32(*(*uint8)(unsafe.Add(a, uint32(HL))))
	nF = aro & 63
	if e6&16 == 0 {
		arp = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO + 3
		gM = nF<<6 | e6<<12&61440 | arp&63
		goto bI
	}
	if e6&8 == 0 {
		arq = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+3)))
		arr = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO + 4
		HM = 63
		gM = nF<<12 | e6<<18&1835008 | arr&HM<<6 | arq&HM
		goto bI
	}
	ars = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+4)))
	sR = 63
	HN = ars & sR
	art = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+3)))
	HO = art & sR
	aru = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+2)))
	HP = aru & sR
	if e6&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO + 5
		gM = nF<<18 | e6<<24&50331648 | HP<<12 | HO<<6 | HN
		goto bI
	}
	arv = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+5)))
	HQ = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO + HQ
	gM = nF<<24 | e6<<30&1073741824 | HP<<18 | HO<<12 | HN<<(uint(HQ)%32) | arv&63
	goto bI
pq:
	HT = bP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HT
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if uint32(e7) < 192 {
		gN = e7
		goto bJ
	}
	if e7&32 != 0 {
		goto p8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP + 2
	arz = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	gN = e7<<6&1984 | arz&63
bJ:
	if uint32(gN+-10) < 4 {
		goto fd
	}
	if uint32(gN+-8232) < 2 {
		goto fd
	}
	if gN != 133 {
		goto n
	}
fd:
	sS = sS + 1
	goto pp
p8:
	arA = int32(*(*uint8)(unsafe.Add(a, uint32(HT))))
	nG = arA & 63
	if e7&16 == 0 {
		arB = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP + 3
		gN = nG<<6 | e7<<12&61440 | arB&63
		goto bJ
	}
	if e7&8 == 0 {
		arC = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+3)))
		arD = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP + 4
		HU = 63
		gN = nG<<12 | e7<<18&1835008 | arD&HU<<6 | arC&HU
		goto bJ
	}
	arE = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	sT = 63
	HV = arE & sT
	arF = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+3)))
	HW = arF & sT
	arG = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+2)))
	HX = arG & sT
	if e7&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP + 5
		gN = nG<<18 | e7<<24&50331648 | HX<<12 | HW<<6 | HV
		goto bJ
	}
	arH = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+5)))
	HY = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP + HY
	gN = nG<<24 | e7<<30&1073741824 | HX<<18 | HW<<12 | HV<<(uint(HY)%32) | arH&63
	goto bJ
pn:
	H1 = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if uint32(e8) < 192 {
		hO = e8
		goto bK
	}
	if e8&32 != 0 {
		goto p9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ + 2
	arL = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	hO = e8<<6&1984 | arL&63
bK:
	if 127 < uint32(hO) {
		goto qa
	}
	arU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	arV = int32(*(*uint8)(unsafe.Add(a, uint32(arU+hO))))
	if arV&8 != 0 {
		goto j
	}
qa:
	sU = sU + 1
	goto pm
p9:
	arM = int32(*(*uint8)(unsafe.Add(a, uint32(H1))))
	nH = arM & 63
	if e8&16 == 0 {
		arN = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ + 3
		hO = nH<<6 | e8<<12&61440 | arN&63
		goto bK
	}
	if e8&8 == 0 {
		arO = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+3)))
		arP = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ + 4
		H2 = 63
		hO = nH<<12 | e8<<18&1835008 | arP&H2<<6 | arO&H2
		goto bK
	}
	arQ = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+4)))
	sV = 63
	H3 = arQ & sV
	arR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+3)))
	H4 = arR & sV
	arS = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+2)))
	H5 = arS & sV
	if e8&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ + 5
		hO = nH<<18 | e8<<24&50331648 | H5<<12 | H4<<6 | H3
		goto bK
	}
	arT = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+5)))
	H6 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ + H6
	hO = nH<<24 | e8<<30&1073741824 | H5<<18 | H4<<12 | H3<<(uint(H6)%32) | arT&63
	goto bK
pk:
	sX = 0
	H9 = int32(*(*int8)(unsafe.Add(a, uint32(nI))))
	if H9 < sX {
		gP = sX
		goto P
	}
	arZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ar0 = int32(*(*uint8)(unsafe.Add(a, uint32(arZ+H9))))
	if ar0&8 == 0 {
		gP = sX
		goto P
	}
	Ia = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nI + Ia
	sW = sW + Ia
	goto pj
ph:
	Id = 0
	Ie = int32(*(*int8)(unsafe.Add(a, uint32(nJ))))
	if Ie < Id {
		goto qb
	}
	ar4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ar5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar4+Ie))))
	if ar5&1 != 0 {
		gP = Id
		goto P
	}
qb:
	kv = nJ + 1
qc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kv
	ar6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ar6) <= uint32(kv) {
		goto qd
	}
	ar7 = int32(*(*int8)(unsafe.Add(a, uint32(kv))))
	if ar7 < -64 {
		kv = kv + 1
		goto qc
	}
qd:
	sY = sY + 1
	goto pg
pe:
	s0 = 0
	Ih = int32(*(*int8)(unsafe.Add(a, uint32(nK))))
	if Ih < s0 {
		gP = s0
		goto P
	}
	asb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	asc = int32(*(*uint8)(unsafe.Add(a, uint32(asb+Ih))))
	if asc&1 == 0 {
		gP = s0
		goto P
	}
	Ii = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nK + Ii
	sZ = sZ + Ii
	goto pd
pb:
	Il = 0
	Im = int32(*(*int8)(unsafe.Add(a, uint32(nL))))
	if Im < Il {
		goto qe
	}
	asg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ash = int32(*(*uint8)(unsafe.Add(a, uint32(asg+Im))))
	if ash&16 != 0 {
		gP = Il
		goto P
	}
qe:
	kw = nL + 1
qf:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kw
	asi = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(asi) <= uint32(kw) {
		goto qg
	}
	asj = int32(*(*int8)(unsafe.Add(a, uint32(kw))))
	if asj < -64 {
		kw = kw + 1
		goto qf
	}
qg:
	s1 = s1 + 1
	goto pa
o8:
	s3 = 0
	Ip = int32(*(*int8)(unsafe.Add(a, uint32(nM))))
	if Ip < s3 {
		gP = s3
		goto P
	}
	asn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aso = int32(*(*uint8)(unsafe.Add(a, uint32(asn+Ip))))
	if aso&16 == 0 {
		gP = s3
		goto P
	}
	Iq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nM + Iq
	s2 = s2 + Iq
	goto o7
oZ:
	tk = 1
qh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(tk) {
		aE = aZ
		goto l
	}
	nX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atC = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nX) < uint32(atC) {
		goto qi
	}
	Je = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Je == 0 {
		goto n
	}
	atD = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(atD) < uint32(nX) {
		goto qj
	}
	atE = *(*int32)(unsafe.Add(a, uint32(o)))
	if atE == 0 {
		goto n
	}
qj:
	Jf = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Jf
	if Je == Jf {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oY:
	tj = 1
qk:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(tj) {
		aE = aZ
		goto l
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atw = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nW) < uint32(atw) {
		goto ql
	}
	Jb = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Jb == 0 {
		goto n
	}
	atx = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(atx) < uint32(nW) {
		goto qm
	}
	aty = *(*int32)(unsafe.Add(a, uint32(o)))
	if aty == 0 {
		goto n
	}
qm:
	Jc = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Jc
	if Jb == Jc {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oX:
	ti = 1
qn:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(ti) {
		aE = aZ
		goto l
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atq = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nV) < uint32(atq) {
		goto qo
	}
	I8 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if I8 == 0 {
		goto n
	}
	atr = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(atr) < uint32(nV) {
		goto qp
	}
	ats = *(*int32)(unsafe.Add(a, uint32(o)))
	if ats == 0 {
		goto n
	}
qp:
	I9 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I9
	if I8 == I9 {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oW:
	th = 1
qq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(th) {
		aE = aZ
		goto l
	}
	nU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atk = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nU) < uint32(atk) {
		goto qr
	}
	I5 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if I5 == 0 {
		goto n
	}
	atl = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(atl) < uint32(nU) {
		goto qs
	}
	atm = *(*int32)(unsafe.Add(a, uint32(o)))
	if atm == 0 {
		goto j
	}
qs:
	I6 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I6
	if I5 == I6 {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oV:
	tg = 1
qt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(tg) {
		aE = aZ
		goto l
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ate = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nT) < uint32(ate) {
		goto qu
	}
	I2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if I2 == 0 {
		goto j
	}
	atf = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(atf) < uint32(nT) {
		goto qv
	}
	atg = *(*int32)(unsafe.Add(a, uint32(o)))
	if atg == 0 {
		goto j
	}
qv:
	I3 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I3
	if I2 == I3 {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
oU:
	tf = 1
qw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(tf) {
		aE = aZ
		goto l
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nS) < uint32(as8) {
		goto qx
	}
	IZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if IZ == 0 {
		goto j
	}
	as9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(as9) < uint32(nS) {
		goto qy
	}
	ata = *(*int32)(unsafe.Add(a, uint32(o)))
	if ata == 0 {
		goto j
	}
qy:
	I0 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I0
	if IZ == I0 {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
o6:
	te = 1
qz:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(te) {
		aE = aZ
		goto l
	}
	nR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nR) < uint32(as5) {
		goto qA
	}
	IW = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if IW == 0 {
		goto j
	}
	as6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(as6) < uint32(nR) {
		goto qB
	}
	as7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if as7 == 0 {
		goto j
	}
qB:
	IX = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = IX
	if IW == IX {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
o5:
	td = 1
qC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(td) {
		aE = aZ
		goto l
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nQ) < uint32(as2) {
		goto qD
	}
	IT = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if IT == 0 {
		goto j
	}
	as3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(as3) < uint32(nQ) {
		goto qE
	}
	as4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if as4 == 0 {
		goto j
	}
qE:
	IU = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = IU
	if IT == IU {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
o4:
	tb = 1
qF:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(tb) {
		aE = aZ
		goto l
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	asZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nP) < uint32(asZ) {
		goto qG
	}
	IR = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if IR == 0 {
		goto j
	}
	as0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(as0) < uint32(nP) {
		goto qH
	}
	as1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if as1 == 0 {
		goto j
	}
qH:
	IS = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = IS
	if IR == IS {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
o3:
	s9 = 1
qI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(s9) {
		aE = aZ
		goto l
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	asW = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(nO) < uint32(asW) {
		goto qJ
	}
	IP = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if IP == 0 {
		goto j
	}
	asX = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(asX) < uint32(nO) {
		goto qK
	}
	asY = *(*int32)(unsafe.Add(a, uint32(o)))
	if asY == 0 {
		goto j
	}
qK:
	IQ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = IQ
	if IP == IQ {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
o2:
	s7 = 1
qL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aD) < uint32(s7) {
		aE = aZ
		goto l
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+56))
	asQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ky) < uint32(asQ) {
		goto qM
	}
	IM = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if IM == 0 {
		goto j
	}
	asR = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(asR) < uint32(ky) {
		goto qN
	}
	asS = *(*int32)(unsafe.Add(a, uint32(o)))
	if asS == 0 {
		goto j
	}
qN:
	IN = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = IN
	if IM == IN {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
o1:
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	asN = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(s6) <= uint32(asN-aD) {
		goto qO
	}
	IK = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if IK == 0 {
		goto j
	}
	asO = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(asO) < uint32(s6) {
		goto qP
	}
	asP = *(*int32)(unsafe.Add(a, uint32(o)))
	if asP == 0 {
		goto j
	}
qP:
	IL = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = IL
	if IK == IL {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
o0:
	s4 = 1
	Ir = aD
qQ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(Ir) < uint32(s4) {
		aE = aZ
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nN = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bo) < uint32(nN) {
		goto qR
	}
	Is = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Is == 0 {
		goto j
	}
	asp = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(asp) < uint32(bo) {
		goto qS
	}
	asq = *(*int32)(unsafe.Add(a, uint32(o)))
	if asq == 0 {
		goto j
	}
qS:
	It = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = It
	if Is == It {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = aB
		goto c
	}
	goto b
qR:
	Iu = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if Iu == 0 {
		goto qT
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if B == 0 {
		fV = dI
		goto aA
	}
	if uint32(dI) < 192 {
		fV = dI
		goto aA
	}
	asr = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	kx = asr & 63
	if dI&32 != 0 {
		goto qU
	}
	fV = dI<<6&1984 | kx
aA:
	if Iu != 2 {
		goto qV
	}
	Iz = 1
	switch fV + -10 {
	case 0:
		gO = Iz
		goto S
	default:
		IE = 0
	case 3:
		goto qW
	}
qX:
	IF = IE
qY:
	if IF != 0 {
		goto j
	}
	asB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fW = asB
dv:
	IH = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if IH == 0 {
		iM = fW
		goto bL
	}
	asG = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fW+1) < uint32(asG) {
		iM = fW
		goto bL
	}
	asH = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if asH != 0 {
		iM = fW
		goto bL
	}
	asI = *(*int32)(unsafe.Add(a, uint32(K)))
	if asI != 2 {
		iM = fW
		goto bL
	}
	asJ = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	asK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if asJ != asK {
		iM = fW
		goto bL
	}
	II = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = II
	if IH != II {
		goto b
	}
	asL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iM = asL
bL:
	IJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iM + IJ
	asM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s4 = s4 + IJ
	Ir = asM
	goto qQ
qT:
	IG = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(nN-IG) < uint32(bo) {
		fW = bo
		goto dv
	}
	asC = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	asD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if asC != asD {
		fW = bo
		goto dv
	}
	if IG == 1 {
		goto j
	}
	asE = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	asF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if asE == asF {
		goto j
	}
	fW = bo
	goto dv
qU:
	if dI&16 == 0 {
		ass = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
		fV = kx<<6 | dI<<12&61440 | ass&63
		goto aA
	}
	if dI&8 == 0 {
		ast = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
		Iv = 63
		asu = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+3)))
		fV = kx<<12 | dI<<18&1835008 | ast&Iv<<6 | asu&Iv
		goto aA
	}
	asv = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	s5 = 63
	Iw = asv & s5
	asw = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+3)))
	Ix = asw & s5
	asx = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	Iy = asx & s5
	if dI&4 == 0 {
		fV = kx<<18 | dI<<24&50331648 | Iy<<12 | Ix<<6 | Iw
		goto aA
	}
	asy = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+5)))
	fV = kx<<24 | dI<<30&1073741824 | Iy<<18 | Ix<<12 | Iw<<6 | asy&63
	goto aA
S:
	*(*int32)(unsafe.Add(a, uint32(K))) = gO
	IE = 1
	goto qX
qV:
	IB = 1
	switch fV + -10 {
	case 0, 1, 2:
		gO = IB
		goto S
	case 3:
		goto qZ
	default:
	}
	if uint32(fV+-8232) < 2 {
		goto q0
	}
	if fV == 133 {
		goto q1
	}
	IF = 0
	goto qY
qW:
	if uint32(nN+-1) <= uint32(bo) {
		gO = Iz
		goto S
	}
	asz = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if asz == 10 {
		goto q2
	}
	IA = 1
q3:
	gO = IA
	goto S
q2:
	IA = 2
	goto q3
q0:
	gO = 3
	goto S
q1:
	if B != 0 {
		goto q4
	}
	ID = 1
q5:
	gO = ID
	goto S
qZ:
	if uint32(nN+-1) <= uint32(bo) {
		gO = IB
		goto S
	}
	asA = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if asA == 10 {
		goto q6
	}
	IC = 1
q7:
	gO = IC
	goto S
q6:
	IC = 2
	goto q7
q4:
	ID = 2
	goto q5
qO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s6 + aD
	aE = aZ
	goto l
qM:
	s8 = ky + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s8
	IO = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	switch IO + -10 {
	case 0:
		goto cu
	case 1, 2:
		goto q8
	case 3:
		goto q9
	default:
	}
	if IO != 133 {
		goto j
	}
q8:
	asT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+62)))
	if asT == 2 {
		goto j
	}
cu:
	s7 = s7 + 1
	goto qL
q9:
	asU = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(asU) <= uint32(s8) {
		goto cu
	}
	asV = int32(*(*uint8)(unsafe.Add(a, uint32(s8))))
	if asV != 10 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ky + 2
	goto cu
qJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nO + 1
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(nO))))
	if ta == 9 {
		goto n
	}
	if ta == 32 {
		goto n
	}
	if ta == 160 {
		goto n
	}
	s9 = s9 + 1
	goto qI
qG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nP + 1
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(nP))))
	if tc == 9 {
		goto fe
	}
	if tc == 160 {
		goto fe
	}
	if tc != 32 {
		goto n
	}
fe:
	tb = tb + 1
	goto qF
qD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nQ + 1
	IV = int32(*(*uint8)(unsafe.Add(a, uint32(nQ))))
	if uint32(IV+-10) < 4 {
		goto n
	}
	if IV == 133 {
		goto n
	}
	td = td + 1
	goto qC
qA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nR + 1
	IY = int32(*(*uint8)(unsafe.Add(a, uint32(nR))))
	if uint32(IY+-10) < 4 {
		goto ra
	}
	if IY != 133 {
		goto n
	}
ra:
	te = te + 1
	goto qz
qx:
	atb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	atc = int32(*(*uint8)(unsafe.Add(a, uint32(nS))))
	atd = int32(*(*uint8)(unsafe.Add(a, uint32(atb+atc))))
	if atd&8 != 0 {
		goto j
	}
	I1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nS + I1
	tf = tf + I1
	goto qw
qu:
	ath = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ati = int32(*(*uint8)(unsafe.Add(a, uint32(nT))))
	atj = int32(*(*uint8)(unsafe.Add(a, uint32(ath+ati))))
	if atj&8 == 0 {
		goto j
	}
	I4 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nT + I4
	tg = tg + I4
	goto qt
qr:
	atn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ato = int32(*(*uint8)(unsafe.Add(a, uint32(nU))))
	atp = int32(*(*uint8)(unsafe.Add(a, uint32(atn+ato))))
	if atp&1 != 0 {
		goto j
	}
	I7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nU + I7
	th = th + I7
	goto qq
qo:
	att = *(*int32)(unsafe.Add(a, uint32(e)+48))
	atu = int32(*(*uint8)(unsafe.Add(a, uint32(nV))))
	atv = int32(*(*uint8)(unsafe.Add(a, uint32(att+atu))))
	if atv&1 == 0 {
		goto n
	}
	Ja = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nV + Ja
	ti = ti + Ja
	goto qn
ql:
	atz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	atA = int32(*(*uint8)(unsafe.Add(a, uint32(nW))))
	atB = int32(*(*uint8)(unsafe.Add(a, uint32(atz+atA))))
	if atB&16 != 0 {
		goto n
	}
	Jd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nW + Jd
	tj = tj + Jd
	goto qk
qi:
	atF = *(*int32)(unsafe.Add(a, uint32(e)+48))
	atG = int32(*(*uint8)(unsafe.Add(a, uint32(nX))))
	atH = int32(*(*uint8)(unsafe.Add(a, uint32(atF+atG))))
	if atH&16 == 0 {
		goto n
	}
	Jg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nX + Jg
	tk = tk + Jg
	goto qh
nD:
	Jl = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jl
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if t == 0 {
		gQ = dJ
		goto aB
	}
	if uint32(dJ) < 192 {
		gQ = dJ
		goto aB
	}
	if dJ&32 != 0 {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR + 2
	atL = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+1)))
	gQ = dJ<<6&1984 | atL&63
aB:
	Jr = 0
	atU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gQ)>>6)&33554430)+uint32(_consts[0]))))
	Js = 1
	atV = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+atU<<8+gQ&127<<(uint(Js)%32)))))
	atW = int32(*(*uint16)(unsafe.Add(a, uint32(atV*12)+uint32(_consts[30]))))
	atX = *(*int32)(unsafe.Add(a, uint32(10190208+int32(uint32(e2)>>3)&28+atW&4095<<2)))
	if (base.B2i32(bb == 15)^int32(uint32(atX)>>(uint(e2&31)%32)))&Js == Jr {
		df = Jr
		goto C
	}
	Jh = Ji
	goto nC
rb:
	atM = int32(*(*uint8)(unsafe.Add(a, uint32(Jl))))
	nZ = atM & 63
	if dJ&16 == 0 {
		atN = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR + 3
		gQ = nZ<<6 | dJ<<12&61440 | atN&63
		goto aB
	}
	if dJ&8 == 0 {
		atO = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+3)))
		atP = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR + 4
		Jm = 63
		gQ = nZ<<12 | dJ<<18&1835008 | atP&Jm<<6 | atO&Jm
		goto aB
	}
	atQ = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+4)))
	tl = 63
	Jn = atQ & tl
	atR = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+3)))
	Jo = atR & tl
	atS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+2)))
	Jp = atS & tl
	if dJ&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR + 5
		gQ = nZ<<18 | dJ<<24&50331648 | Jp<<12 | Jo<<6 | Jn
		goto aB
	}
	atT = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+5)))
	Jq = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR + Jq
	gQ = nZ<<24 | dJ<<30&1073741824 | Jp<<18 | Jo<<12 | Jn<<(uint(Jq)%32) | atT&63
	goto aB
nA:
	Jx = bS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jx
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if t == 0 {
		gR = dK
		goto aC
	}
	if uint32(dK) < 192 {
		gR = dK
		goto aC
	}
	if dK&32 != 0 {
		goto rc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS + 2
	at1 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+1)))
	gR = dK<<6&1984 | at1&63
aC:
	aua = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gR)>>6)&33554430)+uint32(_consts[0]))))
	aub = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aua<<8+gR&127<<1))))
	auc = int32(*(*uint16)(unsafe.Add(a, uint32(aub*12)+uint32(_consts[24]))))
	if base.B2i32(bb == 15)^base.B2i32(int32(uint32(auc)>>11) != e2) != 0 {
		goto bD
	}
	Jt = Ju
	goto nz
rc:
	at2 = int32(*(*uint8)(unsafe.Add(a, uint32(Jx))))
	n1 = at2 & 63
	if dK&16 == 0 {
		at3 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS + 3
		gR = n1<<6 | dK<<12&61440 | at3&63
		goto aC
	}
	if dK&8 == 0 {
		at4 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+3)))
		at5 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS + 4
		Jy = 63
		gR = n1<<12 | dK<<18&1835008 | at5&Jy<<6 | at4&Jy
		goto aC
	}
	at6 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+4)))
	tm = 63
	Jz = at6 & tm
	at7 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+3)))
	JA = at7 & tm
	at8 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	JB = at8 & tm
	if dK&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS + 5
		gR = n1<<18 | dK<<24&50331648 | JB<<12 | JA<<6 | Jz
		goto aC
	}
	at9 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+5)))
	JC = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS + JC
	gR = n1<<24 | dK<<30&1073741824 | JB<<18 | JA<<12 | Jz<<(uint(JC)%32) | at9&63
	goto aC
nx:
	JF = bT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = JF
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if t == 0 {
		e9 = dL
		goto aD
	}
	if uint32(dL) < 192 {
		e9 = dL
		goto aD
	}
	if dL&32 != 0 {
		goto rd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT + 2
	aug = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+1)))
	e9 = dL<<6&1984 | aug&63
aD:
	if e9 == 36 {
		goto cv
	}
	if e9 == 64 {
		goto cv
	}
	if e9 == 96 {
		goto cv
	}
	if uint32(e9+-160) < 55136 {
		goto cv
	}
	if base.B2i32(bb == 15)^base.B2i32(uint32(e9) < 57344) != 0 {
		goto o
	}
re:
	tn = tn + 1
	goto nw
rd:
	auh = int32(*(*uint8)(unsafe.Add(a, uint32(JF))))
	n2 = auh & 63
	if dL&16 == 0 {
		aui = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT + 3
		e9 = n2<<6 | dL<<12&61440 | aui&63
		goto aD
	}
	if dL&8 == 0 {
		auj = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+3)))
		auk = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT + 4
		JG = 63
		e9 = n2<<12 | dL<<18&1835008 | auk&JG<<6 | auj&JG
		goto aD
	}
	aul = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+4)))
	to = 63
	JH = aul & to
	aum = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+3)))
	JI = aum & to
	aun = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+2)))
	JJ = aun & to
	if dL&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT + 5
		e9 = n2<<18 | dL<<24&50331648 | JJ<<12 | JI<<6 | JH
		goto aD
	}
	auo = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+5)))
	JK = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT + JK
	e9 = n2<<24 | dL<<30&1073741824 | JJ<<18 | JI<<12 | JH<<(uint(JK)%32) | auo&63
	goto aD
cv:
	if bb == 15 {
		goto o
	}
	goto re
nu:
	JN = bU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = JN
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if t == 0 {
		gS = dM
		goto aE
	}
	if uint32(dM) < 192 {
		gS = dM
		goto aE
	}
	if dM&32 != 0 {
		goto rf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU + 2
	aus = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+1)))
	gS = dM<<6&1984 | aus&63
aE:
	tr = 10188704 + e2<<2
rg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	JT = *(*int32)(unsafe.Add(a, uint32(tr)))
	if uint32(JT) <= uint32(gS) {
		goto rh
	}
	if bb != 15 {
		goto o
	}
ri:
	tp = tp + 1
	goto nt
rf:
	aut = int32(*(*uint8)(unsafe.Add(a, uint32(JN))))
	n3 = aut & 63
	if dM&16 == 0 {
		auu = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU + 3
		gS = n3<<6 | dM<<12&61440 | auu&63
		goto aE
	}
	if dM&8 == 0 {
		auv = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+3)))
		auw = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU + 4
		JO = 63
		gS = n3<<12 | dM<<18&1835008 | auw&JO<<6 | auv&JO
		goto aE
	}
	aux = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	tq = 63
	JP = aux & tq
	auy = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+3)))
	JQ = auy & tq
	auz = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	JR = auz & tq
	if dM&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU + 5
		gS = n3<<18 | dM<<24&50331648 | JR<<12 | JQ<<6 | JP
		goto aE
	}
	auA = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+5)))
	JS = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU + JS
	gS = n3<<24 | dM<<30&1073741824 | JR<<18 | JQ<<12 | JP<<(uint(JS)%32) | auA&63
	goto aE
rj:
	if bb == 15 {
		goto o
	}
	goto ri
rh:
	if gS != JT {
		tr = tr + 4
		goto rg
	}
	goto rj
nr:
	JW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = JW
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if t == 0 {
		gT = dN
		goto aF
	}
	if uint32(dN) < 192 {
		gT = dN
		goto aF
	}
	if dN&32 != 0 {
		goto rk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV + 2
	auE = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+1)))
	gT = dN<<6&1984 | auE&63
aF:
	auN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gT)>>6)&33554430)+uint32(_consts[0]))))
	auO = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+auN<<8+gT&127<<1))))
	J2 = 12
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(auO*J2)+uint32(_consts[14]))))
	if tu == J2 {
		goto ff
	}
	auP = *(*int32)(unsafe.Add(a, uint32(tu<<2)+uint32(_consts[15])))
	if auP&-3 == 1 {
		goto ff
	}
	if base.B2i32(bb == 15)^base.B2i32(tu != 16) != 0 {
		goto o
	}
rl:
	ts = ts + 1
	goto nq
rk:
	auF = int32(*(*uint8)(unsafe.Add(a, uint32(JW))))
	n4 = auF & 63
	if dN&16 == 0 {
		auG = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV + 3
		gT = n4<<6 | dN<<12&61440 | auG&63
		goto aF
	}
	if dN&8 == 0 {
		auH = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+3)))
		auI = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV + 4
		JX = 63
		gT = n4<<12 | dN<<18&1835008 | auI&JX<<6 | auH&JX
		goto aF
	}
	auJ = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	tt = 63
	JY = auJ & tt
	auK = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+3)))
	JZ = auK & tt
	auL = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+2)))
	J0 = auL & tt
	if dN&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV + 5
		gT = n4<<18 | dN<<24&50331648 | J0<<12 | JZ<<6 | JY
		goto aF
	}
	auM = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+5)))
	J1 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV + J1
	gT = n4<<24 | dN<<30&1073741824 | J0<<18 | JZ<<12 | JY<<(uint(J1)%32) | auM&63
	goto aF
ff:
	if bb == 15 {
		goto o
	}
	goto rl
no:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE < 0 {
		goto rm
	}
	switch aE {
	case 0:
		goto rn
	case 1:
		goto ro
	case 2:
		goto rp
	case 3:
		goto rq
	case 4:
		goto rr
	case 5:
		goto rs
	case 6:
		goto rt
	case 7, 8:
		goto ru
	case 9:
		goto rv
	case 10:
		goto rw
	case 11:
		goto rx
	case 12:
		goto ry
	case 13:
		goto rz
	default:
		a8 = dm
		a9 = A
		goto r
	}
np:
	auQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if auQ == 22 {
		yf = J3
		qu = b
		yg = p
		yh = q
		yi = I
		yj = J
		goto c7
	}
	tv = 0
	if t == tv {
		a0 = b
		a3 = p
		a4 = q
		a5 = tv
		a6 = I
		a7 = J
		goto p
	}
	aQ = b
	aR = p
	aS = q
	aT = tv
	aU = I
	aV = J
	goto m
f:
	PA = 2
	if aB == PA {
		h = PA
		goto d
	}
	aCa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yc = aCa
	yd = l
	jV = b
	qp = p
	qq = q
	ye = s
	qr = aB
	qs = I
	qt = J
	goto c9
rp:
	uL = aP
	de = aK
rA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uL) {
		goto f
	}
	aBU = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(de) < uint32(aBU) {
		goto rB
	}
	Ps = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Ps == 0 {
		goto f
	}
	aBV = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aBV) < uint32(de) {
		goto rC
	}
	aBW = *(*int32)(unsafe.Add(a, uint32(o)))
	if aBW == 0 {
		goto f
	}
rC:
	Pt = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Pt
	if Ps != Pt {
		goto b
	}
	goto f
rq:
	uJ = aP
	dd = aK
rD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uJ) {
		goto f
	}
	aBF = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dd) < uint32(aBF) {
		goto rE
	}
	Pk = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Pk == 0 {
		goto f
	}
	aBG = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aBG) < uint32(dd) {
		goto rF
	}
	aBH = *(*int32)(unsafe.Add(a, uint32(o)))
	if aBH == 0 {
		goto f
	}
rF:
	Pl = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Pl
	if Pk != Pl {
		goto b
	}
	goto f
rr:
	uH = aP
	dc = aK
rG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uH) {
		goto f
	}
	aBq = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dc) < uint32(aBq) {
		goto rH
	}
	Pc = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Pc == 0 {
		goto f
	}
	aBr = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aBr) < uint32(dc) {
		goto rI
	}
	aBs = *(*int32)(unsafe.Add(a, uint32(o)))
	if aBs == 0 {
		goto f
	}
rI:
	Pd = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Pd
	if Pc != Pd {
		goto b
	}
	goto f
rs:
	uE = aP
	db = aK
rJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uE) {
		goto f
	}
	aBa = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(db) < uint32(aBa) {
		goto rK
	}
	O3 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if O3 == 0 {
		goto f
	}
	aBb = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aBb) < uint32(db) {
		goto rL
	}
	aBc = *(*int32)(unsafe.Add(a, uint32(o)))
	if aBc == 0 {
		goto f
	}
rL:
	O4 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = O4
	if O3 != O4 {
		goto b
	}
	goto f
rt:
	uC = aP
	da = aK
rM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uC) {
		goto f
	}
	aAV = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(da) < uint32(aAV) {
		goto rN
	}
	OU = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if OU == 0 {
		goto f
	}
	aAW = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aAW) < uint32(da) {
		goto rO
	}
	aAX = *(*int32)(unsafe.Add(a, uint32(o)))
	if aAX == 0 {
		goto f
	}
rO:
	OV = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = OV
	if OU != OV {
		goto b
	}
	goto f
ru:
	uA = aP
	c9 = aK
rP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uA) {
		goto f
	}
	aAG = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c9) < uint32(aAG) {
		goto rQ
	}
	OI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if OI == 0 {
		goto f
	}
	aAH = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aAH) < uint32(c9) {
		goto rR
	}
	aAI = *(*int32)(unsafe.Add(a, uint32(o)))
	if aAI == 0 {
		goto f
	}
rR:
	OJ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = OJ
	if OI != OJ {
		goto b
	}
	goto f
rv:
	ux = aP
	c8 = aK
rS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(ux) {
		goto f
	}
	aAs = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c8) < uint32(aAs) {
		goto rT
	}
	Oz = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Oz == 0 {
		goto f
	}
	aAt = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aAt) < uint32(c8) {
		goto rU
	}
	aAu = *(*int32)(unsafe.Add(a, uint32(o)))
	if aAu == 0 {
		goto f
	}
rU:
	OA = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = OA
	if Oz != OA {
		goto b
	}
	goto f
rw:
	uu = aP
	c7 = aK
rV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uu) {
		goto f
	}
	aAg = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c7) < uint32(aAg) {
		goto rW
	}
	Op = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Op == 0 {
		goto f
	}
	aAh = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aAh) < uint32(c7) {
		goto rX
	}
	aAi = *(*int32)(unsafe.Add(a, uint32(o)))
	if aAi == 0 {
		goto f
	}
rX:
	Oq = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Oq
	if Op != Oq {
		goto b
	}
	goto f
rx:
	us = aP
	c6 = aK
rY:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(us) {
		goto f
	}
	az5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c6) < uint32(az5) {
		goto rZ
	}
	Og = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Og == 0 {
		goto f
	}
	az6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(az6) < uint32(c6) {
		goto r0
	}
	az7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if az7 == 0 {
		goto f
	}
r0:
	Oh = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Oh
	if Og != Oh {
		goto b
	}
	goto f
ry:
	uq = aP
	c5 = aK
r1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uq) {
		goto f
	}
	azQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c5) < uint32(azQ) {
		goto r2
	}
	N8 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if N8 == 0 {
		goto f
	}
	azR = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(azR) < uint32(c5) {
		goto r3
	}
	azS = *(*int32)(unsafe.Add(a, uint32(o)))
	if azS == 0 {
		goto f
	}
r3:
	N9 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = N9
	if N8 != N9 {
		goto b
	}
	goto f
rz:
	uo = aP
	c4 = aK
r4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uo) {
		goto f
	}
	azB = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c4) < uint32(azB) {
		goto r5
	}
	NY = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if NY == 0 {
		goto f
	}
	azC = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(azC) < uint32(c4) {
		goto r6
	}
	azD = *(*int32)(unsafe.Add(a, uint32(o)))
	if azD == 0 {
		goto f
	}
r6:
	NZ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = NZ
	if NY != NZ {
		goto b
	}
	goto f
rm:
	if a1 != 22 {
		goto r7
	}
	tz = aP
	Ki = aJ
r8:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(Ki) <= uint32(tz) {
		goto dw
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bW) < uint32(au7) {
		goto r9
	}
	Kj = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Kj == 0 {
		goto dw
	}
	au8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(au8) < uint32(bW) {
		goto sa
	}
	au9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if au9 == 0 {
		goto dw
	}
sa:
	Kk = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Kk
	if Kj != Kk {
		goto b
	}
dw:
	Kl = 2
	if aB == Kl {
		h = Kl
		goto d
	}
	ava = *(*int32)(unsafe.Add(a, uint32(b)+4))
	avb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x8 = ava
	x9 = avb
	ya = l
	me = b
	qk = p
	ql = q
	yb = s
	qm = aB
	qn = I
	qo = J
	goto da
ro:
	tx = aP
	cV = aK
sb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(tx) {
		goto f
	}
	auU = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cV) < uint32(auU) {
		goto sc
	}
	J9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if J9 == 0 {
		goto f
	}
	auV = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(auV) < uint32(cV) {
		goto sd
	}
	auW = *(*int32)(unsafe.Add(a, uint32(o)))
	if auW == 0 {
		goto f
	}
sd:
	Ka = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ka
	if J9 != Ka {
		goto b
	}
	goto f
rn:
	tw = aP
	kz = aK
se:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(tw) {
		goto f
	}
	auR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(kz) < uint32(auR) {
		goto sf
	}
	J4 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if J4 == 0 {
		goto f
	}
	auS = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(auS) < uint32(kz) {
		goto sg
	}
	auT = *(*int32)(unsafe.Add(a, uint32(o)))
	if auT == 0 {
		goto f
	}
sg:
	J5 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J5
	if J4 != J5 {
		goto b
	}
	goto f
sf:
	J6 = 1
	if t == 0 {
		iN = J6
		goto bM
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	if uint32(kA) < 192 {
		iN = J6
		goto bM
	}
	if kA&32 != 0 {
		goto sh
	}
	iN = 2
bM:
	if a1 == 15 {
		goto f
	}
	J8 = kz + iN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J8
	tw = tw + 1
	kz = J8
	goto se
sh:
	if kA&16 == 0 {
		iN = 3
		goto bM
	}
	if kA&8 == 0 {
		iN = 4
		goto bM
	}
	if kA&4 != 0 {
		goto si
	}
	J7 = 5
sj:
	iN = J7
	goto bM
si:
	J7 = 6
	goto sj
sc:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if t != 0 {
		goto sk
	}
	gU = dP
	hP = 1
aG:
	au5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gU)>>6)&33554430)+uint32(_consts[0]))))
	au6 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+au5<<8+gU&127<<1))))
	Kg = int32(*(*uint8)(unsafe.Add(a, uint32(au6*12)+uint32(_consts[14]))))
	switch Kg + -5 {
	case 0, 4:
		goto sl
	default:
	}
	if base.B2i32(a1 == 15)^base.B2i32(Kg != 8) != 0 {
		goto f
	}
sm:
	Kh = cV + hP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Kh
	tx = tx + 1
	cV = Kh
	goto sb
sk:
	if uint32(dP) < 192 {
		gU = dP
		hP = 1
		goto aG
	}
	auX = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+1)))
	kB = auX & 63
	if dP&32 == 0 {
		gU = dP<<6&1984 | kB
		hP = 2
		goto aG
	}
	if dP&16 == 0 {
		auY = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+2)))
		gU = kB<<6 | dP<<12&61440 | auY&63
		hP = 3
		goto aG
	}
	if dP&8 == 0 {
		auZ = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+2)))
		Kb = 63
		au0 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+3)))
		gU = kB<<12 | dP<<18&1835008 | auZ&Kb<<6 | au0&Kb
		hP = 4
		goto aG
	}
	au1 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+4)))
	ty = 63
	Kc = au1 & ty
	au2 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+3)))
	Kd = au2 & ty
	au3 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+2)))
	Ke = au3 & ty
	if dP&4 == 0 {
		gU = kB<<18 | dP<<24&50331648 | Ke<<12 | Kd<<6 | Kc
		hP = 5
		goto aG
	}
	Kf = 6
	au4 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+5)))
	gU = kB<<24 | dP<<30&1073741824 | Ke<<18 | Kd<<12 | Kc<<(uint(Kf)%32) | au4&63
	hP = Kf
	goto aG
sl:
	if a1 == 15 {
		goto f
	}
	goto sm
r7:
	if t == 0 {
		goto sn
	}
	switch a1 + -6 {
	case 0:
		goto so
	case 1:
		goto sp
	case 2:
		goto sq
	case 3:
		goto sr
	case 4:
		goto ss
	case 5:
		goto st
	case 6:
		goto su
	case 7:
		goto sv
	case 8:
		goto sw
	default:
		a8 = dm
		a9 = A
		goto r
	case 11:
		goto sx
	case 12, 13:
		goto sy
	case 14, 15:
		goto sz
	}
r9:
	n5 = bW + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n5
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if t == 0 {
		gV = dQ
		hQ = n5
		goto aH
	}
	if uint32(dQ) < 192 {
		gV = dQ
		hQ = n5
		goto aH
	}
	if dQ&32 != 0 {
		goto sA
	}
	Km = bW + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Km
	avc = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+1)))
	gV = dQ<<6&1984 | avc&63
	hQ = Km
aH:
	avl = *(*int32)(unsafe.Add(a, uint32(e)+76))
	avm = *(*int32)(unsafe.Add(a, uint32(e)+84))
	Kw = base.I32_div_s(gV, int32(128))
	Kx = 1
	avn = int32(*(*uint16)(unsafe.Add(a, uint32(Kw<<(uint(Kx)%32))+uint32(_consts[0]))))
	avo = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+avn<<8+(gV-Kw<<7)<<(uint(Kx)%32)))))
	avp = int32(*(*uint8)(unsafe.Add(a, uint32(avo*12)+uint32(_consts[1]))))
	tB = hQ
	tC = 0
	tD = avp
	bX = tB
	Ky = tC
	iO = tD
sB:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(avm) <= uint32(bX) {
		goto cw
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	Kz = 1
	if B == 0 {
		gW = dR
		hR = Kz
		goto aI
	}
	if uint32(dR) < 192 {
		gW = dR
		hR = Kz
		goto aI
	}
	avq = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+1)))
	kC = avq & 63
	if dR&32 != 0 {
		goto sC
	}
	gW = dR<<6&1984 | kC
	hR = 2
aI:
	avy = *(*int32)(unsafe.Add(a, uint32(iO<<2)+uint32(_consts[2])))
	avz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gW)>>6)&33554430)+uint32(_consts[0]))))
	KF = 1
	avA = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+avz<<8+gW&127<<(uint(KF)%32)))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(avA*12)+uint32(_consts[1]))))
	if int32(uint32(avy)>>(uint(hS)%32))&KF == 0 {
		goto cw
	}
	if (base.B2i32(iO != 13)|base.B2i32(hS != 14)|Ky)&1 == 0 {
		goto cw
	}
	if iO != 11 {
		goto dx
	}
	if hS != 11 {
		goto dx
	}
	if B != 0 {
		goto sD
	}
	KH = bX + -1
sE:
	n7 = KH
	tG = 0
sF:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(n7) <= uint32(avl) {
		goto fg
	}
	if B == 0 {
		goto sG
	}
	fX = n7
sH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gX = fX + -1
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	if dS&192 == 128 {
		fX = gX
		goto sH
	}
	if uint32(dS) < 192 {
		hT = gX
		gY = dS
		goto aJ
	}
	avC = int32(*(*uint8)(unsafe.Add(a, uint32(fX+0))))
	kD = avC & 63
	if dS&32 != 0 {
		goto sI
	}
	hT = gX
	gY = dS<<6&1984 | kD
aJ:
	avL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(gY)>>6)&33554430)+uint32(_consts[0]))))
	avM = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+avL<<8+gY&127<<1))))
	avN = int32(*(*uint8)(unsafe.Add(a, uint32(avM*12)+uint32(_consts[1]))))
	if avN != 11 {
		goto fg
	}
	n7 = hT
	tG = tG + 1
	goto sF
sA:
	avd = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
	n6 = avd & 63
	if dQ&16 == 0 {
		ave = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+2)))
		Kn = bW + 3
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Kn
		gV = n6<<6 | dQ<<12&61440 | ave&63
		hQ = Kn
		goto aH
	}
	if dQ&8 == 0 {
		avf = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+3)))
		avg = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+2)))
		Ko = bW + 4
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ko
		Kp = 63
		gV = n6<<12 | dQ<<18&1835008 | avg&Kp<<6 | avf&Kp
		hQ = Ko
		goto aH
	}
	avh = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	tA = 63
	Kq = avh & tA
	avi = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+3)))
	Kr = avi & tA
	avj = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+2)))
	Ks = avj & tA
	if dQ&4 == 0 {
		Kt = bW + 5
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Kt
		gV = n6<<18 | dQ<<24&50331648 | Ks<<12 | Kr<<6 | Kq
		hQ = Kt
		goto aH
	}
	avk = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+5)))
	Ku = 6
	Kv = bW + Ku
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Kv
	gV = n6<<24 | dQ<<30&1073741824 | Ks<<18 | Kr<<12 | Kq<<(uint(Ku)%32) | avk&63
	hQ = Kv
	goto aH
sJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bX
	avO = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if uint32(bX) < uint32(avO) {
		goto dy
	}
	KP = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if KP == 0 {
		goto dy
	}
	avP = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(avP) < uint32(bX) {
		goto sK
	}
	avQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if avQ == 0 {
		goto dy
	}
sK:
	KQ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = KQ
	if KP != KQ {
		goto b
	}
dy:
	avR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	tz = tz + 1
	Ki = avR
	goto r8
cw:
	goto sJ
sC:
	if dR&16 == 0 {
		avr = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+2)))
		gW = kC<<6 | dR<<12&61440 | avr&63
		hR = 3
		goto aI
	}
	if dR&8 == 0 {
		avs = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+2)))
		KA = 63
		avt = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+3)))
		gW = kC<<12 | dR<<18&1835008 | avs&KA<<6 | avt&KA
		hR = 4
		goto aI
	}
	avu = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	tE = 63
	KB = avu & tE
	avv = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+3)))
	KC = avv & tE
	avw = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+2)))
	KD = avw & tE
	if dR&4 == 0 {
		gW = kC<<18 | dR<<24&50331648 | KD<<12 | KC<<6 | KB
		hR = 5
		goto aI
	}
	KE = 6
	avx = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+5)))
	gW = kC<<24 | dR<<30&1073741824 | KD<<18 | KC<<12 | KB<<(uint(KE)%32) | avx&63
	hR = KE
	goto aI
dx:
	tI = 14
	if iO != tI {
		goto sL
	}
	KN = tI
sM:
	if hS != 3 {
		goto sN
	}
	KO = KN
sO:
	tB = bX + hR
	tC = base.B2i32(iO == tI) & base.B2i32(hS == 13)
	tD = KO
	bX = tB
	Ky = tC
	iO = tD
	goto sB
sD:
	KG = bX
sP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	tF = KG + -1
	avB = int32(*(*int8)(unsafe.Add(a, uint32(tF))))
	if avB < -64 {
		KG = tF
		goto sP
	}
	KH = tF
	goto sE
fg:
	if tG&1 != 0 {
		goto cw
	}
	goto dx
sG:
	KM = n7 + -1
	avK = int32(*(*uint8)(unsafe.Add(a, uint32(KM))))
	hT = KM
	gY = avK
	goto aJ
sI:
	if dS&16 == 0 {
		avD = int32(*(*uint8)(unsafe.Add(a, uint32(fX+1))))
		hT = gX
		gY = kD<<6 | dS<<12&61440 | avD&63
		goto aJ
	}
	if dS&8 == 0 {
		avE = int32(*(*uint8)(unsafe.Add(a, uint32(fX+1))))
		KI = 63
		avF = int32(*(*uint8)(unsafe.Add(a, uint32(fX+2))))
		hT = gX
		gY = kD<<12 | dS<<18&1835008 | avE&KI<<6 | avF&KI
		goto aJ
	}
	avG = int32(*(*uint8)(unsafe.Add(a, uint32(fX+3))))
	tH = 63
	KJ = avG & tH
	avH = int32(*(*uint8)(unsafe.Add(a, uint32(fX+2))))
	KK = avH & tH
	avI = int32(*(*uint8)(unsafe.Add(a, uint32(fX+1))))
	KL = avI & tH
	if dS&4 == 0 {
		hT = gX
		gY = kD<<18 | dS<<24&50331648 | KL<<12 | KK<<6 | KJ
		goto aJ
	}
	avJ = int32(*(*uint8)(unsafe.Add(a, uint32(fX+4))))
	hT = gX
	gY = kD<<24 | dS<<30&1073741824 | KL<<18 | KK<<12 | KJ<<6 | avJ&63
	goto aJ
sL:
	KN = hS
	goto sM
sN:
	KO = hS
	goto sO
sn:
	switch a1 + -6 {
	case 0:
		goto sQ
	case 1:
		goto sR
	case 2:
		goto sS
	case 3:
		goto sT
	case 4:
		goto sU
	case 5:
		goto sV
	case 6:
		goto sW
	case 7, 8:
		goto sX
	default:
		a8 = dm
		a9 = A
		goto r
	case 11:
		goto sY
	case 12:
		goto sZ
	case 13:
		goto s0
	case 14:
		goto s1
	case 15:
		goto s2
	}
i:
	MP = 2
	if aB == MP {
		h = MP
		goto d
	}
	ayh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x3 = ayh
	x4 = l
	jT = b
	qf = p
	qg = q
	x5 = s
	qh = aB
	qi = I
	qj = J
	goto db
s3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK + Le
	goto i
st:
	t4 = aP
	c3 = aK
s4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(t4) {
		goto i
	}
	ax4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c3) < uint32(ax4) {
		goto s5
	}
	MF = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if MF == 0 {
		goto i
	}
	ax5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ax5) < uint32(c3) {
		goto s6
	}
	ax6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if ax6 == 0 {
		goto i
	}
s6:
	MG = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = MG
	if MF != MG {
		goto q
	}
	goto i
ss:
	t2 = aP
	c2 = aK
s7:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(t2) {
		goto i
	}
	axR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c2) < uint32(axR) {
		goto s8
	}
	Mu = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Mu == 0 {
		goto i
	}
	axS = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(axS) < uint32(c2) {
		goto s9
	}
	axT = *(*int32)(unsafe.Add(a, uint32(o)))
	if axT == 0 {
		goto i
	}
s9:
	Mv = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Mv
	if Mu != Mv {
		goto q
	}
	goto i
sr:
	t0 = aP
	c1 = aK
ta:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(t0) {
		goto i
	}
	axE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c1) < uint32(axE) {
		goto tb
	}
	Mk = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Mk == 0 {
		goto i
	}
	axF = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(axF) < uint32(c1) {
		goto tc
	}
	axG = *(*int32)(unsafe.Add(a, uint32(o)))
	if axG == 0 {
		goto i
	}
tc:
	Ml = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ml
	if Mk == Ml {
		goto i
	}
	goto q
sq:
	tY = aP
	c0 = aK
td:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(tY) {
		goto i
	}
	axr = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c0) < uint32(axr) {
		goto te
	}
	L8 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if L8 == 0 {
		goto i
	}
	axs = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(axs) < uint32(c0) {
		goto tf
	}
	axt = *(*int32)(unsafe.Add(a, uint32(o)))
	if axt == 0 {
		goto i
	}
tf:
	Ma = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ma
	if L8 != Ma {
		goto b
	}
	goto i
sp:
	tW = aP
	cZ = aK
tg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(tW) {
		goto i
	}
	axe = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cZ) < uint32(axe) {
		goto th
	}
	LT = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if LT == 0 {
		goto i
	}
	axf = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(axf) < uint32(cZ) {
		goto ti
	}
	axg = *(*int32)(unsafe.Add(a, uint32(o)))
	if axg == 0 {
		goto i
	}
ti:
	LU = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = LU
	if LT != LU {
		goto b
	}
	goto i
so:
	tU = aP
	cY = aK
tj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(tU) {
		goto i
	}
	aw1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cY) < uint32(aw1) {
		goto tk
	}
	LI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if LI == 0 {
		goto i
	}
	aw2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aw2) < uint32(cY) {
		goto tl
	}
	aw3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aw3 == 0 {
		goto i
	}
tl:
	LJ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = LJ
	if LI != LJ {
		goto b
	}
	goto i
sz:
	Lz = 20
	tR = base.B2i32(a1 == Lz)
	tS = aP
	cX = aK
tm:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(tS) {
		goto i
	}
	awQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cX) < uint32(awQ) {
		goto tn
	}
	LA = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if LA == 0 {
		goto i
	}
	awR = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(awR) < uint32(cX) {
		goto to
	}
	awS = *(*int32)(unsafe.Add(a, uint32(o)))
	if awS == 0 {
		goto i
	}
to:
	LB = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = LB
	if LA != LB {
		goto b
	}
	goto i
sy:
	Lq = 18
	ge = base.B2i32(a1 == Lq)
	tP = aP
	cW = aK
tp:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(tP) {
		goto i
	}
	awF = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cW) < uint32(awF) {
		goto tq
	}
	Lr = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Lr == 0 {
		goto i
	}
	awG = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(awG) < uint32(cW) {
		goto tr
	}
	awH = *(*int32)(unsafe.Add(a, uint32(o)))
	if awH == 0 {
		goto i
	}
tr:
	Ls = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ls
	if Lr != Ls {
		goto b
	}
	goto i
sx:
	tN = aP
	cO = aK
ts:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(tN) {
		goto i
	}
	awr = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cO) < uint32(awr) {
		goto tt
	}
	Lh = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Lh == 0 {
		goto i
	}
	aws = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aws) < uint32(cO) {
		goto tu
	}
	awt = *(*int32)(unsafe.Add(a, uint32(o)))
	if awt == 0 {
		goto i
	}
tu:
	Li = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Li
	if Lh != Li {
		goto b
	}
	goto i
sw:
	Le = aJ - aP
	tM = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(Le) <= uint32(tM-aK) {
		goto s3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tM
	Lf = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Lf == 0 {
		goto i
	}
	awp = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(awp) < uint32(tM) {
		goto tv
	}
	awq = *(*int32)(unsafe.Add(a, uint32(o)))
	if awq == 0 {
		goto i
	}
tv:
	Lg = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Lg
	if Lf != Lg {
		goto b
	}
	goto i
sv:
	if aJ == -1 {
		goto tw
	}
	tL = aP
	n9 = aK
tx:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(tL) {
		goto i
	}
	awi = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(awi) <= uint32(n9) {
		goto ty
	}
	iR = n9 + 1
tz:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iR
	awj = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(awj) <= uint32(iR) {
		goto tA
	}
	awk = int32(*(*int8)(unsafe.Add(a, uint32(iR))))
	if awk < -64 {
		iR = iR + 1
		goto tz
	}
tA:
	tL = tL + 1
	n9 = iR
	goto tx
su:
	tJ = aP
	bg = aK
	KR = aJ
tB:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(KR) <= uint32(tJ) {
		goto i
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bg) < uint32(n8) {
		goto tC
	}
	KS = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if KS == 0 {
		goto i
	}
	avS = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(avS) < uint32(bg) {
		goto tD
	}
	avT = *(*int32)(unsafe.Add(a, uint32(o)))
	if avT == 0 {
		goto i
	}
tD:
	KT = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = KT
	if KS != KT {
		goto b
	}
	goto i
tC:
	KU = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if KU == 0 {
		goto tE
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if B == 0 {
		fY = dT
		goto aK
	}
	if uint32(dT) < 192 {
		fY = dT
		goto aK
	}
	avU = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	kE = avU & 63
	if dT&32 != 0 {
		goto tF
	}
	fY = dT<<6&1984 | kE
aK:
	if KU != 2 {
		goto tG
	}
	KZ = 1
	switch fY + -10 {
	case 0:
		gZ = KZ
		goto T
	default:
		K4 = 0
	case 3:
		goto tH
	}
tI:
	K5 = K4
tJ:
	if K5 != 0 {
		goto i
	}
	av4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fZ = av4
dz:
	K7 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if K7 == 0 {
		iP = fZ
		goto bN
	}
	av9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fZ+1) < uint32(av9) {
		iP = fZ
		goto bN
	}
	awa = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if awa != 0 {
		iP = fZ
		goto bN
	}
	awb = *(*int32)(unsafe.Add(a, uint32(K)))
	if awb != 2 {
		iP = fZ
		goto bN
	}
	awc = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	awd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if awc != awd {
		iP = fZ
		goto bN
	}
	K8 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = K8
	if K7 != K8 {
		goto b
	}
	awe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iP = awe
bN:
	iQ = iP + 1
tK:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iQ
	awf = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(awf) <= uint32(iQ) {
		goto tL
	}
	awg = int32(*(*int8)(unsafe.Add(a, uint32(iQ))))
	if awg < -64 {
		iQ = iQ + 1
		goto tK
	}
tL:
	awh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	tJ = tJ + 1
	bg = iQ
	KR = awh
	goto tB
tE:
	K6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(n8-K6) < uint32(bg) {
		fZ = bg
		goto dz
	}
	av5 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	av6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if av5 != av6 {
		fZ = bg
		goto dz
	}
	if K6 == 1 {
		goto i
	}
	av7 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	av8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if av7 == av8 {
		goto i
	}
	fZ = bg
	goto dz
tF:
	if dT&16 == 0 {
		avV = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+2)))
		fY = kE<<6 | dT<<12&61440 | avV&63
		goto aK
	}
	if dT&8 == 0 {
		avW = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+2)))
		KV = 63
		avX = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+3)))
		fY = kE<<12 | dT<<18&1835008 | avW&KV<<6 | avX&KV
		goto aK
	}
	avY = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	tK = 63
	KW = avY & tK
	avZ = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+3)))
	KX = avZ & tK
	av0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+2)))
	KY = av0 & tK
	if dT&4 == 0 {
		fY = kE<<18 | dT<<24&50331648 | KY<<12 | KX<<6 | KW
		goto aK
	}
	av1 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+5)))
	fY = kE<<24 | dT<<30&1073741824 | KY<<18 | KX<<12 | KW<<6 | av1&63
	goto aK
T:
	*(*int32)(unsafe.Add(a, uint32(K))) = gZ
	K4 = 1
	goto tI
tG:
	K1 = 1
	switch fY + -10 {
	case 0, 1, 2:
		gZ = K1
		goto T
	case 3:
		goto tM
	default:
	}
	if uint32(fY+-8232) < 2 {
		goto tN
	}
	if fY == 133 {
		goto tO
	}
	K5 = 0
	goto tJ
tH:
	if uint32(n8+-1) <= uint32(bg) {
		gZ = KZ
		goto T
	}
	av2 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	if av2 == 10 {
		goto tP
	}
	K0 = 1
tQ:
	gZ = K0
	goto T
tP:
	K0 = 2
	goto tQ
tN:
	gZ = 3
	goto T
tO:
	if B != 0 {
		goto tR
	}
	K3 = 1
tS:
	gZ = K3
	goto T
tM:
	if uint32(n8+-1) <= uint32(bg) {
		gZ = K1
		goto T
	}
	av3 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	if av3 == 10 {
		goto tT
	}
	K2 = 1
tU:
	gZ = K2
	goto T
tT:
	K2 = 2
	goto tU
tR:
	K3 = 2
	goto tS
tw:
	Lb = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lb
	Lc = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Lc == 0 {
		goto i
	}
	awn = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(awn) < uint32(Lb) {
		goto tV
	}
	awo = *(*int32)(unsafe.Add(a, uint32(o)))
	if awo == 0 {
		goto i
	}
tV:
	Ld = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ld
	if Lc != Ld {
		goto b
	}
	goto i
ty:
	K9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if K9 == 0 {
		goto i
	}
	awl = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(awl) < uint32(n9) {
		goto tW
	}
	awm = *(*int32)(unsafe.Add(a, uint32(o)))
	if awm == 0 {
		goto i
	}
tW:
	La = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = La
	if K9 != La {
		goto b
	}
	goto i
tt:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if uint32(fa) < 192 {
		gc = fa
		gd = 1
		goto bO
	}
	awu = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+1)))
	kF = awu & 63
	if fa&32 != 0 {
		goto tX
	}
	gc = fa<<6&1984 | kF
	gd = 2
bO:
	switch gc + -10 {
	case 0:
		kG = gd
		goto cx
	default:
	case 3:
		goto tY
	}
	awE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+62)))
	if awE == 2 {
		goto i
	}
	if uint32(gc+-11) < 2 {
		kG = gd
		goto cx
	}
	if uint32(gc+-8232) < 2 {
		kG = gd
		goto cx
	}
	if gc != 133 {
		goto i
	}
	kG = gd
cx:
	Lo = cO + kG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lo
	Lp = Lo
tZ:
	tN = tN + 1
	cO = Lp
	goto ts
tX:
	if fa&16 == 0 {
		awv = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+2)))
		gc = kF<<6 | fa<<12&61440 | awv&63
		gd = 3
		goto bO
	}
	if fa&8 == 0 {
		aww = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+2)))
		Lj = 63
		awx = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+3)))
		gc = kF<<12 | fa<<18&1835008 | aww&Lj<<6 | awx&Lj
		gd = 4
		goto bO
	}
	awy = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+4)))
	tO = 63
	Lk = awy & tO
	awz = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+3)))
	Ll = awz & tO
	awA = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+2)))
	Lm = awA & tO
	if fa&4 == 0 {
		gc = kF<<18 | fa<<24&50331648 | Lm<<12 | Ll<<6 | Lk
		gd = 5
		goto bO
	}
	Ln = 6
	awB = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+5)))
	gc = kF<<24 | fa<<30&1073741824 | Lm<<18 | Ll<<12 | Lk<<(uint(Ln)%32) | awB&63
	gd = Ln
	goto bO
tY:
	oa = cO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oa
	awC = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(awC) <= uint32(oa) {
		goto i
	}
	awD = int32(*(*uint8)(unsafe.Add(a, uint32(oa))))
	if awD == 10 {
		kG = 2
		goto cx
	}
	Lp = oa
	goto tZ
tq:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if uint32(fb) < 192 {
		cP = fb
		iS = 1
		goto bP
	}
	awI = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+1)))
	kH = awI & 63
	if fb&32 != 0 {
		goto t0
	}
	cP = fb<<6&1984 | kH
	iS = 2
bP:
	if uint32(cP+-8192) < 11 {
		f0 = ge
		goto F
	}
	if cP == 9 {
		f0 = ge
		goto F
	}
	if cP == 32 {
		f0 = ge
		goto F
	}
	if cP == 160 {
		f0 = ge
		goto F
	}
	if cP == 5760 {
		f0 = ge
		goto F
	}
	if cP == 6158 {
		f0 = ge
		goto F
	}
	if cP == 8239 {
		f0 = ge
		goto F
	}
	if cP == 8287 {
		f0 = ge
		goto F
	}
	if cP == 12288 {
		f0 = ge
		goto F
	}
	f0 = base.B2i32(a1 != Lq)
F:
	if f0 != 0 {
		goto i
	}
	Ly = cW + iS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ly
	tP = tP + 1
	cW = Ly
	goto tp
t0:
	if fb&16 == 0 {
		awJ = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+2)))
		cP = kH<<6 | fb<<12&61440 | awJ&63
		iS = 3
		goto bP
	}
	if fb&8 == 0 {
		awK = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+2)))
		Lt = 63
		awL = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+3)))
		cP = kH<<12 | fb<<18&1835008 | awK&Lt<<6 | awL&Lt
		iS = 4
		goto bP
	}
	awM = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+4)))
	tQ = 63
	Lu = awM & tQ
	awN = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+3)))
	Lv = awN & tQ
	awO = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+2)))
	Lw = awO & tQ
	if fb&4 == 0 {
		cP = kH<<18 | fb<<24&50331648 | Lw<<12 | Lv<<6 | Lu
		iS = 5
		goto bP
	}
	Lx = 6
	awP = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+5)))
	cP = kH<<24 | fb<<30&1073741824 | Lw<<18 | Lv<<12 | Lu<<(uint(Lx)%32) | awP&63
	iS = Lx
	goto bP
tn:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if uint32(fc) < 192 {
		iT = 1
		g0 = fc
		goto bQ
	}
	awT = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+1)))
	kI = awT & 63
	if fc&32 != 0 {
		goto t1
	}
	iT = 2
	g0 = fc<<6&1984 | kI
bQ:
	if uint32(g0+-10) < 4 {
		ob = tR
		goto dA
	}
	if uint32(g0+-8232) < 2 {
		ob = tR
		goto dA
	}
	if g0 == 133 {
		ob = tR
		goto dA
	}
	ob = base.B2i32(a1 != Lz)
dA:
	if ob != 0 {
		goto i
	}
	LH = cX + iT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = LH
	tS = tS + 1
	cX = LH
	goto tm
t1:
	if fc&16 == 0 {
		awU = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+2)))
		iT = 3
		g0 = kI<<6 | fc<<12&61440 | awU&63
		goto bQ
	}
	if fc&8 == 0 {
		awV = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+2)))
		LC = 63
		awW = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+3)))
		iT = 4
		g0 = kI<<12 | fc<<18&1835008 | awV&LC<<6 | awW&LC
		goto bQ
	}
	awX = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+4)))
	tT = 63
	LD = awX & tT
	awY = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+3)))
	LE = awY & tT
	awZ = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+2)))
	LF = awZ & tT
	if fc&4 == 0 {
		iT = 5
		g0 = kI<<18 | fc<<24&50331648 | LF<<12 | LE<<6 | LD
		goto bQ
	}
	LG = 6
	aw0 = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+5)))
	iT = LG
	g0 = kI<<24 | fc<<30&1073741824 | LF<<18 | LE<<12 | LD<<(uint(LG)%32) | aw0&63
	goto bQ
tk:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if uint32(fd) < 192 {
		LP = fd
		LQ = 1
		goto t2
	}
	aw4 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+1)))
	kJ = aw4 & 63
	if fd&32 != 0 {
		goto t3
	}
	iU = fd<<6&1984 | kJ
	iV = 2
cy:
	if 255 < uint32(iU) {
		LR = iV
		goto t4
	}
	LP = iU
	LQ = iV
t2:
	axc = *(*int32)(unsafe.Add(a, uint32(e)+48))
	axd = int32(*(*uint8)(unsafe.Add(a, uint32(axc+LP))))
	if axd&8 != 0 {
		goto i
	}
	LR = LQ
t4:
	LS = cY + LR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = LS
	tU = tU + 1
	cY = LS
	goto tj
t3:
	if fd&16 == 0 {
		aw5 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+2)))
		iU = kJ<<6 | fd<<12&61440 | aw5&63
		iV = 3
		goto cy
	}
	if fd&8 == 0 {
		aw6 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+2)))
		LK = 63
		aw7 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+3)))
		iU = kJ<<12 | fd<<18&1835008 | aw6&LK<<6 | aw7&LK
		iV = 4
		goto cy
	}
	aw8 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+4)))
	tV = 63
	LL = aw8 & tV
	aw9 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+3)))
	LM = aw9 & tV
	axa = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+2)))
	LN = axa & tV
	if fd&4 == 0 {
		iU = kJ<<18 | fd<<24&50331648 | LN<<12 | LM<<6 | LL
		iV = 5
		goto cy
	}
	LO = 6
	axb = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+5)))
	iU = kJ<<24 | fd<<30&1073741824 | LN<<18 | LM<<12 | LL<<(uint(LO)%32) | axb&63
	iV = LO
	goto cy
th:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if uint32(fe) < 192 {
		L0 = fe
		L2 = 1
		goto t5
	}
	axh = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+1)))
	kK = axh & 63
	if fe&32 != 0 {
		goto t6
	}
	iW = fe<<6&1984 | kK
	kL = 2
cz:
	if 255 < uint32(iW) {
		goto i
	}
	L0 = iW
	L2 = kL
t5:
	axp = *(*int32)(unsafe.Add(a, uint32(e)+48))
	axq = int32(*(*uint8)(unsafe.Add(a, uint32(axp+L0))))
	if axq&8 == 0 {
		goto i
	}
	L5 = cZ + L2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L5
	tW = tW + 1
	cZ = L5
	goto tg
t6:
	if fe&16 == 0 {
		axi = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+2)))
		iW = kK<<6 | fe<<12&61440 | axi&63
		kL = 3
		goto cz
	}
	if fe&8 == 0 {
		axj = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+2)))
		LV = 63
		axk = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+3)))
		iW = kK<<12 | fe<<18&1835008 | axj&LV<<6 | axk&LV
		kL = 4
		goto cz
	}
	axl = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+4)))
	tX = 63
	LW = axl & tX
	axm = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+3)))
	LX = axm & tX
	axn = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+2)))
	LY = axn & tX
	if fe&4 == 0 {
		iW = kK<<18 | fe<<24&50331648 | LY<<12 | LX<<6 | LW
		kL = 5
		goto cz
	}
	LZ = 6
	axo = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+5)))
	iW = kK<<24 | fe<<30&1073741824 | LY<<18 | LX<<12 | LW<<(uint(LZ)%32) | axo&63
	kL = LZ
	goto cz
te:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if 192 <= uint32(ff) {
		goto t7
	}
	Mg = ff
	Mh = 1
t8:
	axC = *(*int32)(unsafe.Add(a, uint32(e)+48))
	axD = int32(*(*uint8)(unsafe.Add(a, uint32(axC+Mg))))
	if axD&1 != 0 {
		goto i
	}
	Mi = Mh
t9:
	Mj = c0 + Mi
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Mj
	tY = tY + 1
	c0 = Mj
	goto td
t7:
	axu = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+1)))
	kM = axu & 63
	if ff&32 != 0 {
		goto ua
	}
	iX = ff<<6&1984 | kM
	iY = 2
cA:
	if 255 < uint32(iX) {
		Mi = iY
		goto t9
	}
	Mg = iX
	Mh = iY
	goto t8
ua:
	if ff&16 == 0 {
		axv = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+2)))
		iX = kM<<6 | ff<<12&61440 | axv&63
		iY = 3
		goto cA
	}
	if ff&8 == 0 {
		axw = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+2)))
		Mb = 63
		axx = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+3)))
		iX = kM<<12 | ff<<18&1835008 | axw&Mb<<6 | axx&Mb
		iY = 4
		goto cA
	}
	axy = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+4)))
	tZ = 63
	Mc = axy & tZ
	axz = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+3)))
	Md = axz & tZ
	axA = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+2)))
	Me = axA & tZ
	if ff&4 == 0 {
		iX = kM<<18 | ff<<24&50331648 | Me<<12 | Md<<6 | Mc
		iY = 5
		goto cA
	}
	Mf = 6
	axB = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+5)))
	iX = kM<<24 | ff<<30&1073741824 | Me<<18 | Md<<12 | Mc<<(uint(Mf)%32) | axB&63
	iY = Mf
	goto cA
tb:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if 192 <= uint32(fg) {
		goto ub
	}
	Mr = fg
	Ms = 1
uc:
	axP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	axQ = int32(*(*uint8)(unsafe.Add(a, uint32(axP+Mr))))
	if axQ&1 == 0 {
		goto i
	}
	Mt = c1 + Ms
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Mt
	t0 = t0 + 1
	c1 = Mt
	goto ta
ub:
	axH = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+1)))
	kN = axH & 63
	if fg&32 != 0 {
		goto ud
	}
	iZ = fg<<6&1984 | kN
	kO = 2
cB:
	if 255 < uint32(iZ) {
		goto i
	}
	Mr = iZ
	Ms = kO
	goto uc
ud:
	if fg&16 == 0 {
		axI = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+2)))
		iZ = kN<<6 | fg<<12&61440 | axI&63
		kO = 3
		goto cB
	}
	if fg&8 == 0 {
		axJ = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+2)))
		Mm = 63
		axK = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+3)))
		iZ = kN<<12 | fg<<18&1835008 | axJ&Mm<<6 | axK&Mm
		kO = 4
		goto cB
	}
	axL = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+4)))
	t1 = 63
	Mn = axL & t1
	axM = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+3)))
	Mo = axM & t1
	axN = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+2)))
	Mp = axN & t1
	if fg&4 == 0 {
		iZ = kN<<18 | fg<<24&50331648 | Mp<<12 | Mo<<6 | Mn
		kO = 5
		goto cB
	}
	Mq = 6
	axO = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+5)))
	iZ = kN<<24 | fg<<30&1073741824 | Mp<<18 | Mo<<12 | Mn<<(uint(Mq)%32) | axO&63
	kO = Mq
	goto cB
s8:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if uint32(fh) < 192 {
		MB = fh
		MC = 1
		goto ue
	}
	axU = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+1)))
	kP = axU & 63
	if fh&32 != 0 {
		goto uf
	}
	i0 = fh<<6&1984 | kP
	i1 = 2
cC:
	if 255 < uint32(i0) {
		MD = i1
		goto ug
	}
	MB = i0
	MC = i1
ue:
	ax2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ax3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax2+MB))))
	if ax3&16 != 0 {
		goto i
	}
	MD = MC
ug:
	ME = c2 + MD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ME
	t2 = t2 + 1
	c2 = ME
	goto s7
uf:
	if fh&16 == 0 {
		axV = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+2)))
		i0 = kP<<6 | fh<<12&61440 | axV&63
		i1 = 3
		goto cC
	}
	if fh&8 == 0 {
		axW = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+2)))
		Mw = 63
		axX = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+3)))
		i0 = kP<<12 | fh<<18&1835008 | axW&Mw<<6 | axX&Mw
		i1 = 4
		goto cC
	}
	axY = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+4)))
	t3 = 63
	Mx = axY & t3
	axZ = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+3)))
	My = axZ & t3
	ax0 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+2)))
	Mz = ax0 & t3
	if fh&4 == 0 {
		i0 = kP<<18 | fh<<24&50331648 | Mz<<12 | My<<6 | Mx
		i1 = 5
		goto cC
	}
	MA = 6
	ax1 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+5)))
	i0 = kP<<24 | fh<<30&1073741824 | Mz<<18 | My<<12 | Mx<<(uint(MA)%32) | ax1&63
	i1 = MA
	goto cC
s5:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if uint32(fi) < 192 {
		MM = fi
		MN = 1
		goto uh
	}
	ax7 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+1)))
	kQ = ax7 & 63
	if fi&32 != 0 {
		goto ui
	}
	i2 = fi<<6&1984 | kQ
	kR = 2
cD:
	if 255 < uint32(i2) {
		goto i
	}
	MM = i2
	MN = kR
uh:
	ayf = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ayg = int32(*(*uint8)(unsafe.Add(a, uint32(ayf+MM))))
	if ayg&16 == 0 {
		goto i
	}
	MO = c3 + MN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = MO
	t4 = t4 + 1
	c3 = MO
	goto s4
ui:
	if fi&16 == 0 {
		ax8 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
		i2 = kQ<<6 | fi<<12&61440 | ax8&63
		kR = 3
		goto cD
	}
	if fi&8 == 0 {
		ax9 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
		MH = 63
		aya = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+3)))
		i2 = kQ<<12 | fi<<18&1835008 | ax9&MH<<6 | aya&MH
		kR = 4
		goto cD
	}
	ayb = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+4)))
	t5 = 63
	MI = ayb & t5
	ayc = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+3)))
	MJ = ayc & t5
	ayd = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
	MK = ayd & t5
	if fi&4 == 0 {
		i2 = kQ<<18 | fi<<24&50331648 | MK<<12 | MJ<<6 | MI
		kR = 5
		goto cD
	}
	ML = 6
	aye = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+5)))
	i2 = kQ<<24 | fi<<30&1073741824 | MK<<18 | MJ<<12 | MI<<(uint(ML)%32) | aye&63
	kR = ML
	goto cD
g:
	NX = 2
	if aB == NX {
		h = NX
		goto d
	}
	azA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x0 = azA
	x1 = l
	jS = b
	qa = p
	qb = q
	x2 = s
	qc = aB
	qd = I
	qe = J
	goto dc
uj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK + Na
	goto g
sV:
	un = aP
	k2 = aK
uk:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(un) {
		goto g
	}
	azu = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(k2) < uint32(azu) {
		goto ul
	}
	NT = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if NT == 0 {
		goto g
	}
	azv = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(azv) < uint32(k2) {
		goto um
	}
	azw = *(*int32)(unsafe.Add(a, uint32(o)))
	if azw == 0 {
		goto g
	}
um:
	NU = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = NU
	if NT != NU {
		goto q
	}
	goto g
sU:
	um = aP
	k1 = aK
un:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(um) {
		goto g
	}
	azo = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(k1) < uint32(azo) {
		goto uo
	}
	NP = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if NP == 0 {
		goto g
	}
	azp = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(azp) < uint32(k1) {
		goto up
	}
	azq = *(*int32)(unsafe.Add(a, uint32(o)))
	if azq == 0 {
		goto g
	}
up:
	NQ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = NQ
	if NP != NQ {
		goto q
	}
	goto g
sT:
	ul = aP
	k0 = aK
uq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(ul) {
		goto g
	}
	azi = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(k0) < uint32(azi) {
		goto ur
	}
	NL = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if NL == 0 {
		goto g
	}
	azj = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(azj) < uint32(k0) {
		goto us
	}
	azk = *(*int32)(unsafe.Add(a, uint32(o)))
	if azk == 0 {
		goto g
	}
us:
	NM = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = NM
	if NL != NM {
		goto q
	}
	goto g
sS:
	uk = aP
	kZ = aK
ut:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uk) {
		goto g
	}
	azc = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(kZ) < uint32(azc) {
		goto uu
	}
	NH = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if NH == 0 {
		goto g
	}
	azd = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(azd) < uint32(kZ) {
		goto uv
	}
	aze = *(*int32)(unsafe.Add(a, uint32(o)))
	if aze == 0 {
		goto g
	}
uv:
	NI = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = NI
	if NH != NI {
		goto q
	}
	goto g
sR:
	uj = aP
	kY = aK
uw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uj) {
		goto g
	}
	ay6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(kY) < uint32(ay6) {
		goto ux
	}
	ND = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ND == 0 {
		goto g
	}
	ay7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ay7) < uint32(kY) {
		goto uy
	}
	ay8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay8 == 0 {
		goto g
	}
uy:
	NE = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = NE
	if ND != NE {
		goto q
	}
	goto g
sQ:
	ui = aP
	kX = aK
uz:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(ui) {
		goto g
	}
	ay0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(kX) < uint32(ay0) {
		goto uA
	}
	Nz = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Nz == 0 {
		goto g
	}
	ay1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ay1) < uint32(kX) {
		goto uB
	}
	ay2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay2 == 0 {
		goto g
	}
uB:
	NA = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = NA
	if Nz != NA {
		goto q
	}
	goto g
s2:
	uh = aP
	kW = aK
uC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uh) {
		goto g
	}
	ayX = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(kW) < uint32(ayX) {
		goto uD
	}
	Nu = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Nu == 0 {
		goto g
	}
	ayY = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ayY) < uint32(kW) {
		goto uE
	}
	ayZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if ayZ == 0 {
		goto g
	}
uE:
	Nv = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Nv
	if Nu != Nv {
		goto q
	}
	goto g
s1:
	ug = aP
	kV = aK
uF:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(ug) {
		goto g
	}
	ayU = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(kV) < uint32(ayU) {
		goto uG
	}
	Np = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Np == 0 {
		goto g
	}
	ayV = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ayV) < uint32(kV) {
		goto uH
	}
	ayW = *(*int32)(unsafe.Add(a, uint32(o)))
	if ayW == 0 {
		goto g
	}
uH:
	Nq = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Nq
	if Np != Nq {
		goto q
	}
	goto g
s0:
	ue = aP
	kU = aK
uI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(ue) {
		goto g
	}
	ayR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(kU) < uint32(ayR) {
		goto uJ
	}
	Nl = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Nl == 0 {
		goto g
	}
	ayS = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ayS) < uint32(kU) {
		goto uK
	}
	ayT = *(*int32)(unsafe.Add(a, uint32(o)))
	if ayT == 0 {
		goto g
	}
uK:
	Nm = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Nm
	if Nl != Nm {
		goto q
	}
	goto g
sZ:
	uc = aP
	kT = aK
uL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(uc) {
		goto g
	}
	ayO = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(kT) < uint32(ayO) {
		goto uM
	}
	Nh = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Nh == 0 {
		goto g
	}
	ayP = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ayP) < uint32(kT) {
		goto uN
	}
	ayQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if ayQ == 0 {
		goto g
	}
uN:
	Ni = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ni
	if Nh != Ni {
		goto q
	}
	goto g
sY:
	t9 = aP
	i4 = aK
uO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aJ) <= uint32(t9) {
		goto g
	}
	ayI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(i4) < uint32(ayI) {
		goto uP
	}
	Nd = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Nd == 0 {
		goto g
	}
	ayJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ayJ) < uint32(i4) {
		goto uQ
	}
	ayK = *(*int32)(unsafe.Add(a, uint32(o)))
	if ayK == 0 {
		goto g
	}
uQ:
	Ne = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Ne
	if Nd != Ne {
		goto q
	}
	goto g
sX:
	Na = aJ - aP
	t8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(Na) <= uint32(t8-aK) {
		goto uj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t8
	Nb = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Nb == 0 {
		goto g
	}
	ayG = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ayG) < uint32(t8) {
		goto uR
	}
	ayH = *(*int32)(unsafe.Add(a, uint32(o)))
	if ayH == 0 {
		goto g
	}
uR:
	Nc = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Nc
	if Nb != Nc {
		goto q
	}
	goto g
sW:
	t6 = aP
	bh = aK
	MQ = aJ
uS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(MQ) <= uint32(t6) {
		goto g
	}
	oc = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bh) < uint32(oc) {
		goto uT
	}
	MR = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if MR == 0 {
		goto g
	}
	ayi = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ayi) < uint32(bh) {
		goto uU
	}
	ayj = *(*int32)(unsafe.Add(a, uint32(o)))
	if ayj == 0 {
		goto g
	}
uU:
	MS = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = MS
	if MR != MS {
		goto q
	}
	goto g
uT:
	MT = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if MT == 0 {
		goto uV
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if B == 0 {
		f1 = dU
		goto aL
	}
	if uint32(dU) < 192 {
		f1 = dU
		goto aL
	}
	ayk = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	kS = ayk & 63
	if dU&32 != 0 {
		goto uW
	}
	f1 = dU<<6&1984 | kS
aL:
	if MT != 2 {
		goto uX
	}
	MY = 1
	switch f1 + -10 {
	case 0:
		g1 = MY
		goto U
	default:
		M3 = 0
	case 3:
		goto uY
	}
uZ:
	M4 = M3
u0:
	if M4 != 0 {
		goto g
	}
	ayu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f2 = ayu
dB:
	M6 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if M6 == 0 {
		i3 = f2
		goto bR
	}
	ayz = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(f2+1) < uint32(ayz) {
		i3 = f2
		goto bR
	}
	ayA = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if ayA != 0 {
		i3 = f2
		goto bR
	}
	ayB = *(*int32)(unsafe.Add(a, uint32(K)))
	if ayB != 2 {
		i3 = f2
		goto bR
	}
	ayC = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	ayD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if ayC != ayD {
		i3 = f2
		goto bR
	}
	M7 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = M7
	if M6 != M7 {
		goto q
	}
	ayE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i3 = ayE
bR:
	M8 = 1
	M9 = i3 + M8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = M9
	ayF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t6 = t6 + M8
	bh = M9
	MQ = ayF
	goto uS
uV:
	M5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(oc-M5) < uint32(bh) {
		f2 = bh
		goto dB
	}
	ayv = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	ayw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if ayv != ayw {
		f2 = bh
		goto dB
	}
	if M5 == 1 {
		goto g
	}
	ayx = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	ayy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if ayx == ayy {
		goto g
	}
	f2 = bh
	goto dB
uW:
	if dU&16 == 0 {
		ayl = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+2)))
		f1 = kS<<6 | dU<<12&61440 | ayl&63
		goto aL
	}
	if dU&8 == 0 {
		aym = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+2)))
		MU = 63
		ayn = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+3)))
		f1 = kS<<12 | dU<<18&1835008 | aym&MU<<6 | ayn&MU
		goto aL
	}
	ayo = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	t7 = 63
	MV = ayo & t7
	ayp = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+3)))
	MW = ayp & t7
	ayq = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+2)))
	MX = ayq & t7
	if dU&4 == 0 {
		f1 = kS<<18 | dU<<24&50331648 | MX<<12 | MW<<6 | MV
		goto aL
	}
	ayr = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+5)))
	f1 = kS<<24 | dU<<30&1073741824 | MX<<18 | MW<<12 | MV<<6 | ayr&63
	goto aL
U:
	*(*int32)(unsafe.Add(a, uint32(K))) = g1
	M3 = 1
	goto uZ
uX:
	M0 = 1
	switch f1 + -10 {
	case 0, 1, 2:
		g1 = M0
		goto U
	case 3:
		goto u1
	default:
	}
	if uint32(f1+-8232) < 2 {
		goto u2
	}
	if f1 == 133 {
		goto u3
	}
	M4 = 0
	goto u0
uY:
	if uint32(oc+-1) <= uint32(bh) {
		g1 = MY
		goto U
	}
	ays = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	if ays == 10 {
		goto u4
	}
	MZ = 1
u5:
	g1 = MZ
	goto U
u4:
	MZ = 2
	goto u5
u2:
	g1 = 3
	goto U
u3:
	if B != 0 {
		goto u6
	}
	M2 = 1
u7:
	g1 = M2
	goto U
u1:
	if uint32(oc+-1) <= uint32(bh) {
		g1 = M0
		goto U
	}
	ayt = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	if ayt == 10 {
		goto u8
	}
	M1 = 1
u9:
	g1 = M1
	goto U
u8:
	M1 = 2
	goto u9
u6:
	M2 = 2
	goto u7
uP:
	ua = 1
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	switch ub + -10 {
	case 0:
		oe = ua
		goto dC
	default:
	case 3:
		goto va
	}
	ayN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+62)))
	if ayN == 2 {
		goto g
	}
	if uint32(ub+-11) < 2 {
		oe = ua
		goto dC
	}
	if ub != 133 {
		goto g
	}
	oe = ua
dC:
	Nf = i4 + oe
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nf
	Ng = Nf
vb:
	t9 = t9 + 1
	i4 = Ng
	goto uO
va:
	od = i4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = od
	ayL = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ayL) <= uint32(od) {
		goto g
	}
	ayM = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	if ayM == 10 {
		oe = 2
		goto dC
	}
	Ng = od
	goto vb
uM:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	if ud == 9 {
		goto g
	}
	if ud == 32 {
		goto g
	}
	if ud == 160 {
		goto g
	}
	Nj = 1
	Nk = kT + Nj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nk
	uc = uc + Nj
	kT = Nk
	goto uL
uJ:
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	if uf == 9 {
		goto fh
	}
	if uf == 160 {
		goto fh
	}
	if uf != 32 {
		goto g
	}
fh:
	Nn = 1
	No = kU + Nn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = No
	ue = ue + Nn
	kU = No
	goto uI
uG:
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	if uint32(Nr+-10) < 4 {
		goto g
	}
	if Nr == 133 {
		goto g
	}
	Ns = 1
	Nt = kV + Ns
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nt
	ug = ug + Ns
	kV = Nt
	goto uF
uD:
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	if uint32(Nw+-10) < 4 {
		goto vc
	}
	if Nw != 133 {
		goto g
	}
vc:
	Nx = 1
	Ny = kW + Nx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ny
	uh = uh + Nx
	kW = Ny
	goto uC
uA:
	ay3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ay4 = int32(*(*uint8)(unsafe.Add(a, uint32(kX))))
	ay5 = int32(*(*uint8)(unsafe.Add(a, uint32(ay3+ay4))))
	if ay5&8 != 0 {
		goto g
	}
	NB = 1
	NC = kX + NB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NC
	ui = ui + NB
	kX = NC
	goto uz
ux:
	ay9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aza = int32(*(*uint8)(unsafe.Add(a, uint32(kY))))
	azb = int32(*(*uint8)(unsafe.Add(a, uint32(ay9+aza))))
	if azb&8 == 0 {
		goto g
	}
	NF = 1
	NG = kY + NF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NG
	uj = uj + NF
	kY = NG
	goto uw
uu:
	azf = *(*int32)(unsafe.Add(a, uint32(e)+48))
	azg = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	azh = int32(*(*uint8)(unsafe.Add(a, uint32(azf+azg))))
	if azh&1 != 0 {
		goto g
	}
	NJ = 1
	NK = kZ + NJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NK
	uk = uk + NJ
	kZ = NK
	goto ut
ur:
	azl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	azm = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	azn = int32(*(*uint8)(unsafe.Add(a, uint32(azl+azm))))
	if azn&1 == 0 {
		goto g
	}
	NN = 1
	NO = k0 + NN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NO
	ul = ul + NN
	k0 = NO
	goto uq
uo:
	azr = *(*int32)(unsafe.Add(a, uint32(e)+48))
	azs = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	azt = int32(*(*uint8)(unsafe.Add(a, uint32(azr+azs))))
	if azt&16 != 0 {
		goto g
	}
	NR = 1
	NS = k1 + NR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NS
	um = um + NR
	k1 = NS
	goto un
ul:
	azx = *(*int32)(unsafe.Add(a, uint32(e)+48))
	azy = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	azz = int32(*(*uint8)(unsafe.Add(a, uint32(azx+azy))))
	if azz&16 == 0 {
		goto g
	}
	NV = 1
	NW = k2 + NV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NW
	un = un + NV
	k2 = NW
	goto uk
r5:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if t != 0 {
		goto vd
	}
	g2 = dV
	hU = 1
aM:
	azM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g2)>>6)&33554430)+uint32(_consts[0]))))
	N5 = 1
	azN = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+azM<<8+g2&127<<(uint(N5)%32)))))
	azO = int32(*(*uint16)(unsafe.Add(a, uint32(azN*12)+uint32(_consts[30]))))
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	azP = *(*int32)(unsafe.Add(a, uint32(10190208+azO&4095<<2+int32(uint32(N6)>>3)&536870908)))
	if base.B2i32(a1 == 15) == int32(uint32(azP)>>(uint(N6)%32))&N5 {
		goto f
	}
	N7 = c4 + hU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N7
	uo = uo + 1
	c4 = N7
	goto r4
vd:
	if uint32(dV) < 192 {
		g2 = dV
		hU = 1
		goto aM
	}
	azE = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+1)))
	k3 = azE & 63
	if dV&32 == 0 {
		g2 = dV<<6&1984 | k3
		hU = 2
		goto aM
	}
	if dV&16 == 0 {
		azF = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+2)))
		g2 = k3<<6 | dV<<12&61440 | azF&63
		hU = 3
		goto aM
	}
	if dV&8 == 0 {
		azG = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+2)))
		N0 = 63
		azH = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+3)))
		g2 = k3<<12 | dV<<18&1835008 | azG&N0<<6 | azH&N0
		hU = 4
		goto aM
	}
	azI = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+4)))
	up = 63
	N1 = azI & up
	azJ = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+3)))
	N2 = azJ & up
	azK = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+2)))
	N3 = azK & up
	if dV&4 == 0 {
		g2 = k3<<18 | dV<<24&50331648 | N3<<12 | N2<<6 | N1
		hU = 5
		goto aM
	}
	N4 = 6
	azL = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+5)))
	g2 = k3<<24 | dV<<30&1073741824 | N3<<18 | N2<<12 | N1<<(uint(N4)%32) | azL&63
	hU = N4
	goto aM
r2:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if t != 0 {
		goto ve
	}
	g3 = dW
	hV = 1
aN:
	az1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g3)>>6)&33554430)+uint32(_consts[0]))))
	az3 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+az2<<8+g3&127<<1))))
	az4 = int32(*(*uint16)(unsafe.Add(a, uint32(az3*12)+uint32(_consts[24]))))
	if base.B2i32(a1 == 15)^base.B2i32(az1 != int32(uint32(az4)>>11)) != 0 {
		goto f
	}
	Of = c5 + hV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Of
	uq = uq + 1
	c5 = Of
	goto r1
ve:
	if uint32(dW) < 192 {
		g3 = dW
		hV = 1
		goto aN
	}
	azT = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+1)))
	k4 = azT & 63
	if dW&32 == 0 {
		g3 = dW<<6&1984 | k4
		hV = 2
		goto aN
	}
	if dW&16 == 0 {
		azU = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+2)))
		g3 = k4<<6 | dW<<12&61440 | azU&63
		hV = 3
		goto aN
	}
	if dW&8 == 0 {
		azV = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+2)))
		Oa = 63
		azW = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+3)))
		g3 = k4<<12 | dW<<18&1835008 | azV&Oa<<6 | azW&Oa
		hV = 4
		goto aN
	}
	azX = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+4)))
	ur = 63
	Ob = azX & ur
	azY = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+3)))
	Oc = azY & ur
	azZ = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+2)))
	Od = azZ & ur
	if dW&4 == 0 {
		g3 = k4<<18 | dW<<24&50331648 | Od<<12 | Oc<<6 | Ob
		hV = 5
		goto aN
	}
	Oe = 6
	az0 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+5)))
	g3 = k4<<24 | dW<<30&1073741824 | Od<<18 | Oc<<12 | Ob<<(uint(Oe)%32) | az0&63
	hV = Oe
	goto aN
rZ:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	Oi = 1
	if t == 0 {
		fj = dX
		hW = Oi
		goto aO
	}
	if uint32(dX) < 192 {
		fj = dX
		hW = Oi
		goto aO
	}
	az8 = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+1)))
	k5 = az8 & 63
	if dX&32 != 0 {
		goto vf
	}
	fj = dX<<6&1984 | k5
	hW = 2
aO:
	if fj == 36 {
		goto cE
	}
	if fj == 64 {
		goto cE
	}
	if fj == 96 {
		goto cE
	}
	if uint32(fj+-160) < 55136 {
		goto cE
	}
	if base.B2i32(a1 == 15)^base.B2i32(uint32(fj) < 57344) == 0 {
		goto fi
	}
	goto f
vf:
	if dX&16 == 0 {
		az9 = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+2)))
		fj = k5<<6 | dX<<12&61440 | az9&63
		hW = 3
		goto aO
	}
	if dX&8 == 0 {
		aAa = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+2)))
		Oj = 63
		aAb = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+3)))
		fj = k5<<12 | dX<<18&1835008 | aAa&Oj<<6 | aAb&Oj
		hW = 4
		goto aO
	}
	aAc = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+4)))
	ut = 63
	Ok = aAc & ut
	aAd = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+3)))
	Ol = aAd & ut
	aAe = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+2)))
	Om = aAe & ut
	if dX&4 == 0 {
		fj = k5<<18 | dX<<24&50331648 | Om<<12 | Ol<<6 | Ok
		hW = 5
		goto aO
	}
	On = 6
	aAf = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+5)))
	fj = k5<<24 | dX<<30&1073741824 | Om<<18 | Ol<<12 | Ok<<(uint(On)%32) | aAf&63
	hW = On
	goto aO
fi:
	Oo = c6 + hW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Oo
	us = us + 1
	c6 = Oo
	goto rY
cE:
	if a1 == 15 {
		goto f
	}
	goto fi
rW:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	Or = 1
	if t == 0 {
		g4 = dY
		hX = Or
		goto aP
	}
	if uint32(dY) < 192 {
		g4 = dY
		hX = Or
		goto aP
	}
	aAj = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+1)))
	k6 = aAj & 63
	if dY&32 != 0 {
		goto vg
	}
	g4 = dY<<6&1984 | k6
	hX = 2
aP:
	aAr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uw = 10188704 + aAr<<2
vh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(uw)))
	if uint32(Ox) <= uint32(g4) {
		goto vi
	}
	if a1 == 15 {
		goto fj
	}
	goto f
vg:
	if dY&16 == 0 {
		aAk = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+2)))
		g4 = k6<<6 | dY<<12&61440 | aAk&63
		hX = 3
		goto aP
	}
	if dY&8 == 0 {
		aAl = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+2)))
		Os = 63
		aAm = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+3)))
		g4 = k6<<12 | dY<<18&1835008 | aAl&Os<<6 | aAm&Os
		hX = 4
		goto aP
	}
	aAn = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+4)))
	uv = 63
	Ot = aAn & uv
	aAo = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+3)))
	Ou = aAo & uv
	aAp = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+2)))
	Ov = aAp & uv
	if dY&4 == 0 {
		g4 = k6<<18 | dY<<24&50331648 | Ov<<12 | Ou<<6 | Ot
		hX = 5
		goto aP
	}
	Ow = 6
	aAq = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+5)))
	g4 = k6<<24 | dY<<30&1073741824 | Ov<<18 | Ou<<12 | Ot<<(uint(Ow)%32) | aAq&63
	hX = Ow
	goto aP
fj:
	Oy = c7 + hX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Oy
	uu = uu + 1
	c7 = Oy
	goto rV
vj:
	if a1 == 15 {
		goto f
	}
	goto fj
vi:
	if g4 != Ox {
		uw = uw + 4
		goto vh
	}
	goto vj
rT:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if t != 0 {
		goto vk
	}
	g5 = dZ
	hY = 1
aQ:
	aAD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g5)>>6)&33554430)+uint32(_consts[0]))))
	aAE = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aAD<<8+g5&127<<1))))
	OG = 12
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(aAE*OG)+uint32(_consts[14]))))
	if uz == OG {
		goto fk
	}
	aAF = *(*int32)(unsafe.Add(a, uint32(uz<<2)+uint32(_consts[15])))
	if aAF&-3 == 1 {
		goto fk
	}
	if base.B2i32(a1 == 15)^base.B2i32(uz != 16) == 0 {
		goto fl
	}
	goto f
vk:
	if uint32(dZ) < 192 {
		g5 = dZ
		hY = 1
		goto aQ
	}
	aAv = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+1)))
	k7 = aAv & 63
	if dZ&32 == 0 {
		g5 = dZ<<6&1984 | k7
		hY = 2
		goto aQ
	}
	if dZ&16 == 0 {
		aAw = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+2)))
		g5 = k7<<6 | dZ<<12&61440 | aAw&63
		hY = 3
		goto aQ
	}
	if dZ&8 == 0 {
		aAx = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+2)))
		OB = 63
		aAy = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+3)))
		g5 = k7<<12 | dZ<<18&1835008 | aAx&OB<<6 | aAy&OB
		hY = 4
		goto aQ
	}
	aAz = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+4)))
	uy = 63
	OC = aAz & uy
	aAA = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+3)))
	OD = aAA & uy
	aAB = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+2)))
	OE = aAB & uy
	if dZ&4 == 0 {
		g5 = k7<<18 | dZ<<24&50331648 | OE<<12 | OD<<6 | OC
		hY = 5
		goto aQ
	}
	OF = 6
	aAC = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+5)))
	g5 = k7<<24 | dZ<<30&1073741824 | OE<<18 | OD<<12 | OC<<(uint(OF)%32) | aAC&63
	hY = OF
	goto aQ
fl:
	OH = c8 + hY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OH
	ux = ux + 1
	c8 = OH
	goto rS
fk:
	if a1 == 15 {
		goto f
	}
	goto fl
rQ:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	OK = 1
	if t == 0 {
		bY = d0
		hZ = OK
		goto aR
	}
	if uint32(d0) < 192 {
		bY = d0
		hZ = OK
		goto aR
	}
	aAJ = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+1)))
	k8 = aAJ & 63
	if d0&32 != 0 {
		goto vl
	}
	bY = d0<<6&1984 | k8
	hZ = 2
aR:
	if uint32(bY+-8192) < 11 {
		goto V
	}
	OQ = bY + -9
	if 23 < uint32(OQ) {
		goto vm
	}
	if int32(1)<<(uint(OQ)%32)&8388639 != 0 {
		goto V
	}
vm:
	OR = bY + -8232
	if 7 < uint32(OR) {
		goto vn
	}
	if int32(1)<<(uint(OR)%32)&131 != 0 {
		goto V
	}
vn:
	if bY == 133 {
		goto V
	}
	if bY == 160 {
		goto V
	}
	if bY == 5760 {
		goto V
	}
	if bY == 6158 {
		goto V
	}
	if bY == 12288 {
		goto V
	}
	if bY != 8287 {
		goto vo
	}
V:
	if a1 != 15 {
		goto fm
	}
	goto f
vl:
	if d0&16 == 0 {
		aAK = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+2)))
		bY = k8<<6 | d0<<12&61440 | aAK&63
		hZ = 3
		goto aR
	}
	if d0&8 == 0 {
		aAL = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+2)))
		OL = 63
		aAM = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+3)))
		bY = k8<<12 | d0<<18&1835008 | aAL&OL<<6 | aAM&OL
		hZ = 4
		goto aR
	}
	aAN = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+4)))
	uB = 63
	OM = aAN & uB
	aAO = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+3)))
	ON = aAO & uB
	aAP = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+2)))
	OO = aAP & uB
	if d0&4 == 0 {
		bY = k8<<18 | d0<<24&50331648 | OO<<12 | ON<<6 | OM
		hZ = 5
		goto aR
	}
	OP = 6
	aAQ = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+5)))
	bY = k8<<24 | d0<<30&1073741824 | OO<<18 | ON<<12 | OM<<(uint(OP)%32) | aAQ&63
	hZ = OP
	goto aR
fm:
	OT = c9 + hZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OT
	uA = uA + 1
	c9 = OT
	goto rP
vo:
	OS = 6
	aAR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(OS)%32))&33554430)+uint32(_consts[0]))))
	aAS = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aAR<<8+bY&127<<1))))
	aAT = int32(*(*uint8)(unsafe.Add(a, uint32(aAS*12)+uint32(_consts[14]))))
	aAU = *(*int32)(unsafe.Add(a, uint32(aAT<<2)+uint32(_consts[15])))
	if base.B2i32(a1 == 15)^base.B2i32(aAU != OS) != 0 {
		goto f
	}
	goto fm
rN:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if t != 0 {
		goto vp
	}
	g6 = d1
	h0 = 1
aS:
	aA6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g6)>>6)&33554430)+uint32(_consts[0]))))
	O1 = 1
	aA7 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aA6<<8+g6&127<<(uint(O1)%32)))))
	aA8 = int32(*(*uint8)(unsafe.Add(a, uint32(aA7*12)+uint32(_consts[14]))))
	aA9 = *(*int32)(unsafe.Add(a, uint32(aA8<<2)+uint32(_consts[15])))
	if base.B2i32(a1 == 15)^base.B2i32(aA9&-3 != O1) != 0 {
		goto f
	}
	O2 = da + h0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O2
	uC = uC + 1
	da = O2
	goto rM
vp:
	if uint32(d1) < 192 {
		g6 = d1
		h0 = 1
		goto aS
	}
	aAY = int32(*(*uint8)(unsafe.Add(a, uint32(da)+1)))
	k9 = aAY & 63
	if d1&32 == 0 {
		g6 = d1<<6&1984 | k9
		h0 = 2
		goto aS
	}
	if d1&16 == 0 {
		aAZ = int32(*(*uint8)(unsafe.Add(a, uint32(da)+2)))
		g6 = k9<<6 | d1<<12&61440 | aAZ&63
		h0 = 3
		goto aS
	}
	if d1&8 == 0 {
		aA0 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+2)))
		OW = 63
		aA1 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+3)))
		g6 = k9<<12 | d1<<18&1835008 | aA0&OW<<6 | aA1&OW
		h0 = 4
		goto aS
	}
	aA2 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+4)))
	uD = 63
	OX = aA2 & uD
	aA3 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+3)))
	OY = aA3 & uD
	aA4 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+2)))
	OZ = aA4 & uD
	if d1&4 == 0 {
		g6 = k9<<18 | d1<<24&50331648 | OZ<<12 | OY<<6 | OX
		h0 = 5
		goto aS
	}
	O0 = 6
	aA5 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+5)))
	g6 = k9<<24 | d1<<30&1073741824 | OZ<<18 | OY<<12 | OX<<(uint(O0)%32) | aA5&63
	h0 = O0
	goto aS
rK:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if t != 0 {
		goto vq
	}
	g7 = d2
	h1 = 1
aT:
	uG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aBl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g7)>>6)&33554430)+uint32(_consts[0]))))
	aBm = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aBl<<8+g7&127<<1))))
	Pa = aBm * 12
	aBn = int32(*(*uint8)(unsafe.Add(a, uint32(Pa)+uint32(_consts[23]))))
	if uG == aBn {
		goto vr
	}
	aBo = int32(*(*uint16)(unsafe.Add(a, uint32(Pa)+uint32(_consts[24]))))
	aBp = *(*int32)(unsafe.Add(a, uint32(10189440+aBo&1023<<2+int32(uint32(uG)>>3)&536870908)))
	if (base.B2i32(a1 == 15)^int32(uint32(aBp)>>(uint(uG)%32)))&1 != 0 {
		goto fn
	}
	goto f
vq:
	if uint32(d2) < 192 {
		g7 = d2
		h1 = 1
		goto aT
	}
	aBd = int32(*(*uint8)(unsafe.Add(a, uint32(db)+1)))
	la = aBd & 63
	if d2&32 == 0 {
		g7 = d2<<6&1984 | la
		h1 = 2
		goto aT
	}
	if d2&16 == 0 {
		aBe = int32(*(*uint8)(unsafe.Add(a, uint32(db)+2)))
		g7 = la<<6 | d2<<12&61440 | aBe&63
		h1 = 3
		goto aT
	}
	if d2&8 == 0 {
		aBf = int32(*(*uint8)(unsafe.Add(a, uint32(db)+2)))
		O5 = 63
		aBg = int32(*(*uint8)(unsafe.Add(a, uint32(db)+3)))
		g7 = la<<12 | d2<<18&1835008 | aBf&O5<<6 | aBg&O5
		h1 = 4
		goto aT
	}
	aBh = int32(*(*uint8)(unsafe.Add(a, uint32(db)+4)))
	uF = 63
	O6 = aBh & uF
	aBi = int32(*(*uint8)(unsafe.Add(a, uint32(db)+3)))
	O7 = aBi & uF
	aBj = int32(*(*uint8)(unsafe.Add(a, uint32(db)+2)))
	O8 = aBj & uF
	if d2&4 == 0 {
		g7 = la<<18 | d2<<24&50331648 | O8<<12 | O7<<6 | O6
		h1 = 5
		goto aT
	}
	O9 = 6
	aBk = int32(*(*uint8)(unsafe.Add(a, uint32(db)+5)))
	g7 = la<<24 | d2<<30&1073741824 | O8<<18 | O7<<12 | O6<<(uint(O9)%32) | aBk&63
	h1 = O9
	goto aT
fn:
	Pb = db + h1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pb
	uE = uE + 1
	db = Pb
	goto rJ
vr:
	if a1 == 15 {
		goto f
	}
	goto fn
rH:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if t != 0 {
		goto vs
	}
	g8 = d3
	h2 = 1
aU:
	aBB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aBC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g8)>>6)&33554430)+uint32(_consts[0]))))
	aBD = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aBC<<8+g8&127<<1))))
	aBE = int32(*(*uint8)(unsafe.Add(a, uint32(aBD*12)+uint32(_consts[23]))))
	if base.B2i32(a1 == 15)^base.B2i32(aBB != aBE) != 0 {
		goto f
	}
	Pj = dc + h2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pj
	uH = uH + 1
	dc = Pj
	goto rG
vs:
	if uint32(d3) < 192 {
		g8 = d3
		h2 = 1
		goto aU
	}
	aBt = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+1)))
	lb = aBt & 63
	if d3&32 == 0 {
		g8 = d3<<6&1984 | lb
		h2 = 2
		goto aU
	}
	if d3&16 == 0 {
		aBu = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+2)))
		g8 = lb<<6 | d3<<12&61440 | aBu&63
		h2 = 3
		goto aU
	}
	if d3&8 == 0 {
		aBv = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+2)))
		Pe = 63
		aBw = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+3)))
		g8 = lb<<12 | d3<<18&1835008 | aBv&Pe<<6 | aBw&Pe
		h2 = 4
		goto aU
	}
	aBx = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+4)))
	uI = 63
	Pf = aBx & uI
	aBy = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+3)))
	Pg = aBy & uI
	aBz = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+2)))
	Ph = aBz & uI
	if d3&4 == 0 {
		g8 = lb<<18 | d3<<24&50331648 | Ph<<12 | Pg<<6 | Pf
		h2 = 5
		goto aU
	}
	Pi = 6
	aBA = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+5)))
	g8 = lb<<24 | d3<<30&1073741824 | Ph<<18 | Pg<<12 | Pf<<(uint(Pi)%32) | aBA&63
	h2 = Pi
	goto aU
rE:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if t != 0 {
		goto vt
	}
	g9 = d4
	h3 = 1
aV:
	aBQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aBR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g9)>>6)&33554430)+uint32(_consts[0]))))
	aBS = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aBR<<8+g9&127<<1))))
	aBT = int32(*(*uint8)(unsafe.Add(a, uint32(aBS*12)+uint32(_consts[14]))))
	if base.B2i32(a1 == 15)^base.B2i32(aBQ != aBT) != 0 {
		goto f
	}
	Pr = dd + h3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pr
	uJ = uJ + 1
	dd = Pr
	goto rD
vt:
	if uint32(d4) < 192 {
		g9 = d4
		h3 = 1
		goto aV
	}
	aBI = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+1)))
	lc = aBI & 63
	if d4&32 == 0 {
		g9 = d4<<6&1984 | lc
		h3 = 2
		goto aV
	}
	if d4&16 == 0 {
		aBJ = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+2)))
		g9 = lc<<6 | d4<<12&61440 | aBJ&63
		h3 = 3
		goto aV
	}
	if d4&8 == 0 {
		aBK = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+2)))
		Pm = 63
		aBL = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+3)))
		g9 = lc<<12 | d4<<18&1835008 | aBK&Pm<<6 | aBL&Pm
		h3 = 4
		goto aV
	}
	aBM = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+4)))
	uK = 63
	Pn = aBM & uK
	aBN = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+3)))
	Po = aBN & uK
	aBO = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+2)))
	Pp = aBO & uK
	if d4&4 == 0 {
		g9 = lc<<18 | d4<<24&50331648 | Pp<<12 | Po<<6 | Pn
		h3 = 5
		goto aV
	}
	Pq = 6
	aBP = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+5)))
	g9 = lc<<24 | d4<<30&1073741824 | Pp<<18 | Po<<12 | Pn<<(uint(Pq)%32) | aBP&63
	h3 = Pq
	goto aV
rB:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if t != 0 {
		goto vu
	}
	ha = d5
	h4 = 1
aW:
	aB5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ha)>>6)&33554430)+uint32(_consts[0]))))
	aB6 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aB5<<8+ha&127<<1))))
	aB7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB6*12)+uint32(_consts[14]))))
	aB8 = *(*int32)(unsafe.Add(a, uint32(aB7<<2)+uint32(_consts[15])))
	aB9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if base.B2i32(a1 == 15)^base.B2i32(aB8 != aB9) != 0 {
		goto f
	}
	Pz = de + h4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pz
	uL = uL + 1
	de = Pz
	goto rA
vu:
	if uint32(d5) < 192 {
		ha = d5
		h4 = 1
		goto aW
	}
	aBX = int32(*(*uint8)(unsafe.Add(a, uint32(de)+1)))
	ld = aBX & 63
	if d5&32 == 0 {
		ha = d5<<6&1984 | ld
		h4 = 2
		goto aW
	}
	if d5&16 == 0 {
		aBY = int32(*(*uint8)(unsafe.Add(a, uint32(de)+2)))
		ha = ld<<6 | d5<<12&61440 | aBY&63
		h4 = 3
		goto aW
	}
	if d5&8 == 0 {
		aBZ = int32(*(*uint8)(unsafe.Add(a, uint32(de)+2)))
		Pu = 63
		aB0 = int32(*(*uint8)(unsafe.Add(a, uint32(de)+3)))
		ha = ld<<12 | d5<<18&1835008 | aBZ&Pu<<6 | aB0&Pu
		h4 = 4
		goto aW
	}
	aB1 = int32(*(*uint8)(unsafe.Add(a, uint32(de)+4)))
	uM = 63
	Pv = aB1 & uM
	aB2 = int32(*(*uint8)(unsafe.Add(a, uint32(de)+3)))
	Pw = aB2 & uM
	aB3 = int32(*(*uint8)(unsafe.Add(a, uint32(de)+2)))
	Px = aB3 & uM
	if d5&4 == 0 {
		ha = ld<<18 | d5<<24&50331648 | Px<<12 | Pw<<6 | Pv
		h4 = 5
		goto aW
	}
	Py = 6
	aB4 = int32(*(*uint8)(unsafe.Add(a, uint32(de)+5)))
	ha = ld<<24 | d5<<30&1073741824 | Px<<18 | Pw<<12 | Pv<<(uint(Py)%32) | aB4&63
	h4 = Py
	goto aW
iV:
	of = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = of
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if t == 0 {
		hb = d6
		h5 = of
		goto aX
	}
	if uint32(d6) < 192 {
		hb = d6
		h5 = of
		goto aX
	}
	if d6&32 != 0 {
		goto vv
	}
	PD = bZ + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PD
	aCe = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+1)))
	hb = d6<<6&1984 | aCe&63
	h5 = PD
aX:
	aCn = *(*int32)(unsafe.Add(a, uint32(e)+76))
	aCo = *(*int32)(unsafe.Add(a, uint32(e)+84))
	PN = base.I32_div_s(hb, int32(128))
	PO = 1
	aCp = int32(*(*uint16)(unsafe.Add(a, uint32(PN<<(uint(PO)%32))+uint32(_consts[0]))))
	aCq = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aCp<<8+(hb-PN<<7)<<(uint(PO)%32)))))
	aCr = int32(*(*uint8)(unsafe.Add(a, uint32(aCq*12)+uint32(_consts[1]))))
	uO = h5
	uP = 0
	uQ = aCr
	b0 = uO
	PP = uP
	i5 = uQ
vw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aCo) <= uint32(b0) {
		goto cF
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	PQ = 1
	if B == 0 {
		hc = d7
		h6 = PQ
		goto aY
	}
	if uint32(d7) < 192 {
		hc = d7
		h6 = PQ
		goto aY
	}
	aCs = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+1)))
	le = aCs & 63
	if d7&32 != 0 {
		goto vx
	}
	hc = d7<<6&1984 | le
	h6 = 2
aY:
	aCA = *(*int32)(unsafe.Add(a, uint32(i5<<2)+uint32(_consts[2])))
	aCB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hc)>>6)&33554430)+uint32(_consts[0]))))
	PW = 1
	aCC = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aCB<<8+hc&127<<(uint(PW)%32)))))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(aCC*12)+uint32(_consts[1]))))
	if int32(uint32(aCA)>>(uint(h7)%32))&PW == 0 {
		goto cF
	}
	if (base.B2i32(i5 != 13)|base.B2i32(h7 != 14)|PP)&1 == 0 {
		goto cF
	}
	if i5 != 11 {
		goto dD
	}
	if h7 != 11 {
		goto dD
	}
	if B != 0 {
		goto vy
	}
	PY = b0 + -1
vz:
	oh = PY
	uT = 0
vA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(oh) <= uint32(aCn) {
		goto fo
	}
	if B == 0 {
		goto vB
	}
	f3 = oh
vC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hd = f3 + -1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if d8&192 == 128 {
		f3 = hd
		goto vC
	}
	if uint32(d8) < 192 {
		h8 = hd
		he = d8
		goto aZ
	}
	aCE = int32(*(*uint8)(unsafe.Add(a, uint32(f3+0))))
	lf = aCE & 63
	if d8&32 != 0 {
		goto vD
	}
	h8 = hd
	he = d8<<6&1984 | lf
aZ:
	aCN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(he)>>6)&33554430)+uint32(_consts[0]))))
	aCO = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aCN<<8+he&127<<1))))
	aCP = int32(*(*uint8)(unsafe.Add(a, uint32(aCO*12)+uint32(_consts[1]))))
	if aCP != 11 {
		goto fo
	}
	oh = h8
	uT = uT + 1
	goto vA
vv:
	aCf = int32(*(*uint8)(unsafe.Add(a, uint32(of))))
	og = aCf & 63
	if d6&16 == 0 {
		aCg = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+2)))
		PE = bZ + 3
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = PE
		hb = og<<6 | d6<<12&61440 | aCg&63
		h5 = PE
		goto aX
	}
	if d6&8 == 0 {
		aCh = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+3)))
		aCi = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+2)))
		PF = bZ + 4
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = PF
		PG = 63
		hb = og<<12 | d6<<18&1835008 | aCi&PG<<6 | aCh&PG
		h5 = PF
		goto aX
	}
	aCj = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+4)))
	uN = 63
	PH = aCj & uN
	aCk = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+3)))
	PI = aCk & uN
	aCl = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+2)))
	PJ = aCl & uN
	if d6&4 == 0 {
		PK = bZ + 5
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = PK
		hb = og<<18 | d6<<24&50331648 | PJ<<12 | PI<<6 | PH
		h5 = PK
		goto aX
	}
	aCm = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+5)))
	PL = 6
	PM = bZ + PL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PM
	hb = og<<24 | d6<<30&1073741824 | PJ<<18 | PI<<12 | PH<<(uint(PL)%32) | aCm&63
	h5 = PM
	goto aX
vE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	aCQ = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if uint32(b0) < uint32(aCQ) {
		goto dE
	}
	P6 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if P6 == 0 {
		goto dE
	}
	aCR = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aCR) < uint32(b0) {
		goto vF
	}
	aCS = *(*int32)(unsafe.Add(a, uint32(o)))
	if aCS == 0 {
		goto dE
	}
vF:
	P7 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = P7
	if P6 != P7 {
		goto b
	}
dE:
	aCT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aCT + 1
	goto d
cF:
	goto vE
vx:
	if d7&16 == 0 {
		aCt = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+2)))
		hc = le<<6 | d7<<12&61440 | aCt&63
		h6 = 3
		goto aY
	}
	if d7&8 == 0 {
		aCu = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+2)))
		PR = 63
		aCv = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+3)))
		hc = le<<12 | d7<<18&1835008 | aCu&PR<<6 | aCv&PR
		h6 = 4
		goto aY
	}
	aCw = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+4)))
	uR = 63
	PS = aCw & uR
	aCx = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+3)))
	PT = aCx & uR
	aCy = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+2)))
	PU = aCy & uR
	if d7&4 == 0 {
		hc = le<<18 | d7<<24&50331648 | PU<<12 | PT<<6 | PS
		h6 = 5
		goto aY
	}
	PV = 6
	aCz = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+5)))
	hc = le<<24 | d7<<30&1073741824 | PU<<18 | PT<<12 | PS<<(uint(PV)%32) | aCz&63
	h6 = PV
	goto aY
dD:
	uV = 14
	if i5 != uV {
		goto vG
	}
	P4 = uV
vH:
	if h7 != 3 {
		goto vI
	}
	P5 = P4
vJ:
	uO = b0 + h6
	uP = base.B2i32(i5 == uV) & base.B2i32(h7 == 13)
	uQ = P5
	b0 = uO
	PP = uP
	i5 = uQ
	goto vw
vy:
	PX = b0
vK:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	uS = PX + -1
	aCD = int32(*(*int8)(unsafe.Add(a, uint32(uS))))
	if aCD < -64 {
		PX = uS
		goto vK
	}
	PY = uS
	goto vz
fo:
	if uT&1 != 0 {
		goto cF
	}
	goto dD
vB:
	P3 = oh + -1
	aCM = int32(*(*uint8)(unsafe.Add(a, uint32(P3))))
	h8 = P3
	he = aCM
	goto aZ
vD:
	if d8&16 == 0 {
		aCF = int32(*(*uint8)(unsafe.Add(a, uint32(f3+1))))
		h8 = hd
		he = lf<<6 | d8<<12&61440 | aCF&63
		goto aZ
	}
	if d8&8 == 0 {
		aCG = int32(*(*uint8)(unsafe.Add(a, uint32(f3+1))))
		PZ = 63
		aCH = int32(*(*uint8)(unsafe.Add(a, uint32(f3+2))))
		h8 = hd
		he = lf<<12 | d8<<18&1835008 | aCG&PZ<<6 | aCH&PZ
		goto aZ
	}
	aCI = int32(*(*uint8)(unsafe.Add(a, uint32(f3+3))))
	uU = 63
	P0 = aCI & uU
	aCJ = int32(*(*uint8)(unsafe.Add(a, uint32(f3+2))))
	P1 = aCJ & uU
	aCK = int32(*(*uint8)(unsafe.Add(a, uint32(f3+1))))
	P2 = aCK & uU
	if d8&4 == 0 {
		h8 = hd
		he = lf<<18 | d8<<24&50331648 | P2<<12 | P1<<6 | P0
		goto aZ
	}
	aCL = int32(*(*uint8)(unsafe.Add(a, uint32(f3+4))))
	h8 = hd
	he = lf<<24 | d8<<30&1073741824 | P2<<18 | P1<<12 | P0<<6 | aCL&63
	goto aZ
vG:
	P4 = h7
	goto vH
vI:
	P5 = h7
	goto vJ
iT:
	Qa = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Qa
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if t == 0 {
		bc = d9
		goto a0
	}
	if uint32(d9) < 192 {
		bc = d9
		goto a0
	}
	if d9&32 != 0 {
		goto vL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1 + 2
	aCX = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+1)))
	bc = d9<<6&1984 | aCX&63
a0:
	aC6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bc)>>6)&33554430)+uint32(_consts[0]))))
	aC7 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aC6<<8+bc&127<<1))))
	fk = aC7 * 12
	aC8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch aC8 {
	case 0:
		goto vM
	case 1:
		goto vN
	case 2:
		goto vO
	case 3:
		goto vP
	case 4:
		goto vQ
	case 5:
		goto vR
	case 6:
		goto vS
	case 7, 8:
		goto vT
	case 9:
		goto vU
	case 10:
		goto vV
	case 11:
		goto vW
	case 12:
		goto vX
	case 13:
		goto vY
	default:
		a8 = dm
		a9 = A
		goto r
	}
vL:
	aCY = int32(*(*uint8)(unsafe.Add(a, uint32(Qa))))
	oi = aCY & 63
	if d9&16 == 0 {
		aCZ = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1 + 3
		bc = oi<<6 | d9<<12&61440 | aCZ&63
		goto a0
	}
	if d9&8 == 0 {
		aC0 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+3)))
		aC1 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1 + 4
		Qb = 63
		bc = oi<<12 | d9<<18&1835008 | aC1&Qb<<6 | aC0&Qb
		goto a0
	}
	aC2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+4)))
	uW = 63
	Qc = aC2 & uW
	aC3 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+3)))
	Qd = aC3 & uW
	aC4 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+2)))
	Qe = aC4 & uW
	if d9&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1 + 5
		bc = oi<<18 | d9<<24&50331648 | Qe<<12 | Qd<<6 | Qc
		goto a0
	}
	aC5 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+5)))
	Qf = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1 + Qf
	bc = oi<<24 | d9<<30&1073741824 | Qe<<18 | Qd<<12 | Qc<<(uint(Qf)%32) | aC5&63
	goto a0
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 3
	goto d
vZ:
	aDp = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[14]))))
	aDq = *(*int32)(unsafe.Add(a, uint32(aDp<<2)+uint32(_consts[15])))
	if base.B2i32(aO == 15)^base.B2i32(aDq != 6) != 0 {
		L = l
		N = h
		goto e
	}
	goto s
G:
	if aO == 15 {
		L = l
		N = h
		goto e
	}
	goto s
fp:
	Qm = bc + -8232
	if 7 < uint32(Qm) {
		goto v0
	}
	if int32(1)<<(uint(Qm)%32)&131 != 0 {
		goto G
	}
v0:
	if bc == 133 {
		goto G
	}
	if bc == 160 {
		goto G
	}
	if bc == 5760 {
		goto G
	}
	if bc == 6158 {
		goto G
	}
	if bc == 12288 {
		goto G
	}
	if bc != 8287 {
		goto vZ
	}
	goto G
v1:
	if int32(1)<<(uint(Qi)%32)&8388639 != 0 {
		goto G
	}
	goto fp
vY:
	aDn = int32(*(*uint16)(unsafe.Add(a, uint32(fk)+uint32(_consts[30]))))
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aDo = *(*int32)(unsafe.Add(a, uint32(10190208+aDn&4095<<2+int32(uint32(Ql)>>3)&28)))
	if base.B2i32(aO == 15) == int32(uint32(aDo)>>(uint(Ql)%32))&1 {
		L = l
		N = h
		goto e
	}
	goto s
vX:
	aDl = int32(*(*uint16)(unsafe.Add(a, uint32(fk)+uint32(_consts[24]))))
	aDm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if base.B2i32(aO == 15)^base.B2i32(int32(uint32(aDl)>>11) != aDm) != 0 {
		L = l
		N = h
		goto e
	}
	goto s
vW:
	if bc == 36 {
		goto cG
	}
	if bc == 64 {
		goto cG
	}
	if bc == 96 {
		goto cG
	}
	if uint32(bc+-160) < 55136 {
		goto cG
	}
	if base.B2i32(uint32(bc) < 57344)^base.B2i32(aO == 15) != 0 {
		L = l
		N = h
		goto e
	}
	goto s
vV:
	aDk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	uZ = 10188704 + aDk<<2
v2:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(uZ)))
	if uint32(Qk) <= uint32(bc) {
		goto v3
	}
	if aO != 15 {
		L = l
		N = h
		goto e
	}
	goto s
vU:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[14]))))
	Qj = *(*int32)(unsafe.Add(a, uint32(uY<<2)+uint32(_consts[15])))
	if Qj == 1 {
		goto dF
	}
	if uY == 12 {
		goto dF
	}
	if Qj == 3 {
		goto dF
	}
	if base.B2i32(aO == 15)^base.B2i32(uY != 16) != 0 {
		L = l
		N = h
		goto e
	}
	goto s
vT:
	if uint32(bc+-8192) < 11 {
		goto G
	}
	Qi = bc + -9
	if uint32(Qi) <= 23 {
		goto v1
	}
	goto fp
vS:
	aDj = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[14]))))
	Qh = *(*int32)(unsafe.Add(a, uint32(aDj<<2)+uint32(_consts[15])))
	if Qh == 1 {
		goto v4
	}
	if base.B2i32(aO == 15)^base.B2i32(Qh != 3) != 0 {
		L = l
		N = h
		goto e
	}
	goto s
vR:
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aDg = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[23]))))
	if uX == aDg {
		goto v5
	}
	aDh = int32(*(*uint16)(unsafe.Add(a, uint32(fk)+uint32(_consts[24]))))
	aDi = *(*int32)(unsafe.Add(a, uint32(10189440+aDh&1023<<2+int32(uint32(uX)>>3)&28)))
	if (base.B2i32(aO == 15)^int32(uint32(aDi)>>(uint(uX)%32)))&1 == 0 {
		L = l
		N = h
		goto e
	}
	goto s
vQ:
	aDe = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aDf = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[23]))))
	if base.B2i32(aO == 15)^base.B2i32(aDe != aDf) != 0 {
		L = l
		N = h
		goto e
	}
	goto s
vP:
	aDc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aDd = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[14]))))
	if base.B2i32(aO == 15)^base.B2i32(aDc != aDd) != 0 {
		L = l
		N = h
		goto e
	}
	goto s
vO:
	aC9 = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[14]))))
	aDa = *(*int32)(unsafe.Add(a, uint32(aC9<<2)+uint32(_consts[15])))
	aDb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if base.B2i32(aO == 15)^base.B2i32(aDa != aDb) != 0 {
		L = l
		N = h
		goto e
	}
	goto s
vN:
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[14]))))
	switch Qg + -5 {
	case 0, 4:
		goto v6
	default:
	}
	if base.B2i32(aO == 15)^base.B2i32(Qg != 8) != 0 {
		L = l
		N = h
		goto e
	}
	goto s
vM:
	if aO == 15 {
		L = l
		N = h
		goto e
	}
	goto s
v6:
	if aO == 15 {
		L = l
		N = h
		goto e
	}
	goto s
v5:
	if aO == 15 {
		L = l
		N = h
		goto e
	}
	goto s
v4:
	if aO == 15 {
		L = l
		N = h
		goto e
	}
	goto s
dF:
	if aO == 15 {
		L = l
		N = h
		goto e
	}
	goto s
v7:
	if aO == 15 {
		L = l
		N = h
		goto e
	}
	goto s
v3:
	if bc != Qk {
		uZ = uZ + 4
		goto v2
	}
	goto v7
cG:
	if aO == 15 {
		L = l
		N = h
		goto e
	}
	goto s
iR:
	Qp = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Qp
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if t == 0 {
		gf = ea
		goto a1
	}
	if uint32(ea) < 192 {
		gf = ea
		goto a1
	}
	if ea&32 != 0 {
		goto v8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2 + 2
	aDu = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+1)))
	gf = ea<<6&1984 | aDu&63
a1:
	if uint32(gf+-10) < 4 {
		goto fq
	}
	if uint32(gf+-8232) < 2 {
		goto fq
	}
	if gf != 133 {
		L = l
		N = h
		goto e
	}
fq:
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
v8:
	aDv = int32(*(*uint8)(unsafe.Add(a, uint32(Qp))))
	oj = aDv & 63
	if ea&16 == 0 {
		aDw = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2 + 3
		gf = oj<<6 | ea<<12&61440 | aDw&63
		goto a1
	}
	if ea&8 == 0 {
		aDx = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+3)))
		aDy = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2 + 4
		Qq = 63
		gf = oj<<12 | ea<<18&1835008 | aDy&Qq<<6 | aDx&Qq
		goto a1
	}
	aDz = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	u0 = 63
	Qr = aDz & u0
	aDA = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+3)))
	Qs = aDA & u0
	aDB = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+2)))
	Qt = aDB & u0
	if ea&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2 + 5
		gf = oj<<18 | ea<<24&50331648 | Qt<<12 | Qs<<6 | Qr
		goto a1
	}
	aDC = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+5)))
	Qu = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2 + Qu
	gf = oj<<24 | ea<<30&1073741824 | Qt<<18 | Qs<<12 | Qr<<(uint(Qu)%32) | aDC&63
	goto a1
iP:
	Qx = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Qx
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if t == 0 {
		gg = eb
		goto a2
	}
	if uint32(eb) < 192 {
		gg = eb
		goto a2
	}
	if eb&32 != 0 {
		goto v9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3 + 2
	aDG = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+1)))
	gg = eb<<6&1984 | aDG&63
a2:
	if uint32(gg+-10) < 4 {
		L = l
		N = h
		goto e
	}
	if uint32(gg+-8232) < 2 {
		L = l
		N = h
		goto e
	}
	if gg == 133 {
		L = l
		N = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
v9:
	aDH = int32(*(*uint8)(unsafe.Add(a, uint32(Qx))))
	ok = aDH & 63
	if eb&16 == 0 {
		aDI = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3 + 3
		gg = ok<<6 | eb<<12&61440 | aDI&63
		goto a2
	}
	if eb&8 == 0 {
		aDJ = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+3)))
		aDK = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3 + 4
		Qy = 63
		gg = ok<<12 | eb<<18&1835008 | aDK&Qy<<6 | aDJ&Qy
		goto a2
	}
	aDL = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+4)))
	u1 = 63
	Qz = aDL & u1
	aDM = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+3)))
	QA = aDM & u1
	aDN = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+2)))
	QB = aDN & u1
	if eb&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3 + 5
		gg = ok<<18 | eb<<24&50331648 | QB<<12 | QA<<6 | Qz
		goto a2
	}
	aDO = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+5)))
	QC = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3 + QC
	gg = ok<<24 | eb<<30&1073741824 | QB<<18 | QA<<12 | Qz<<(uint(QC)%32) | aDO&63
	goto a2
iN:
	QF = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = QF
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if t == 0 {
		cH = ec
		goto a3
	}
	if uint32(ec) < 192 {
		cH = ec
		goto a3
	}
	if ec&32 != 0 {
		goto wa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4 + 2
	aDS = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+1)))
	cH = ec<<6&1984 | aDS&63
a3:
	if uint32(cH+-8192) < 11 {
		goto W
	}
	if cH == 9 {
		goto W
	}
	if cH == 32 {
		goto W
	}
	if cH == 160 {
		goto W
	}
	if cH == 5760 {
		goto W
	}
	if cH == 6158 {
		goto W
	}
	if cH == 8239 {
		goto W
	}
	if cH == 12288 {
		goto W
	}
	if cH != 8287 {
		L = l
		N = h
		goto e
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
wa:
	aDT = int32(*(*uint8)(unsafe.Add(a, uint32(QF))))
	ol = aDT & 63
	if ec&16 == 0 {
		aDU = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4 + 3
		cH = ol<<6 | ec<<12&61440 | aDU&63
		goto a3
	}
	if ec&8 == 0 {
		aDV = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+3)))
		aDW = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4 + 4
		QG = 63
		cH = ol<<12 | ec<<18&1835008 | aDW&QG<<6 | aDV&QG
		goto a3
	}
	aDX = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	u2 = 63
	QH = aDX & u2
	aDY = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+3)))
	QI = aDY & u2
	aDZ = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+2)))
	QJ = aDZ & u2
	if ec&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4 + 5
		cH = ol<<18 | ec<<24&50331648 | QJ<<12 | QI<<6 | QH
		goto a3
	}
	aD0 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+5)))
	QK = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4 + QK
	cH = ol<<24 | ec<<30&1073741824 | QJ<<18 | QI<<12 | QH<<(uint(QK)%32) | aD0&63
	goto a3
iL:
	QN = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = QN
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if t == 0 {
		cI = ed
		goto a4
	}
	if uint32(ed) < 192 {
		cI = ed
		goto a4
	}
	if ed&32 != 0 {
		goto wb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5 + 2
	aD4 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1)))
	cI = ed<<6&1984 | aD4&63
a4:
	if uint32(cI+-8192) < 11 {
		L = l
		N = h
		goto e
	}
	if cI == 9 {
		L = l
		N = h
		goto e
	}
	if cI == 32 {
		L = l
		N = h
		goto e
	}
	if cI == 160 {
		L = l
		N = h
		goto e
	}
	if cI == 5760 {
		L = l
		N = h
		goto e
	}
	if cI == 6158 {
		L = l
		N = h
		goto e
	}
	if cI == 8239 {
		L = l
		N = h
		goto e
	}
	if cI == 8287 {
		L = l
		N = h
		goto e
	}
	if cI == 12288 {
		L = l
		N = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
wb:
	aD5 = int32(*(*uint8)(unsafe.Add(a, uint32(QN))))
	om = aD5 & 63
	if ed&16 == 0 {
		aD6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5 + 3
		cI = om<<6 | ed<<12&61440 | aD6&63
		goto a4
	}
	if ed&8 == 0 {
		aD7 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+3)))
		aD8 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5 + 4
		QO = 63
		cI = om<<12 | ed<<18&1835008 | aD8&QO<<6 | aD7&QO
		goto a4
	}
	aD9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+4)))
	u3 = 63
	QP = aD9 & u3
	aEa = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+3)))
	QQ = aEa & u3
	aEb = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+2)))
	QR = aEb & u3
	if ed&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5 + 5
		cI = om<<18 | ed<<24&50331648 | QR<<12 | QQ<<6 | QP
		goto a4
	}
	aEc = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+5)))
	QS = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5 + QS
	cI = om<<24 | ed<<30&1073741824 | QR<<18 | QQ<<12 | QP<<(uint(QS)%32) | aEc&63
	goto a4
iJ:
	on = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = on
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if t == 0 {
		gh = ee
		f4 = on
		goto a5
	}
	if uint32(ee) < 192 {
		gh = ee
		f4 = on
		goto a5
	}
	if ee&32 != 0 {
		goto wc
	}
	QV = b6 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = QV
	aEg = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+1)))
	gh = ee<<6&1984 | aEg&63
	f4 = QV
a5:
	switch gh + -10 {
	case 0:
		h9 = r
		goto a6
	case 1, 2:
		goto fr
	case 3:
		goto wd
	default:
	}
	if uint32(gh+-8232) < 2 {
		goto fr
	}
	if gh != 133 {
		L = l
		N = h
		goto e
	}
fr:
	aEp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+62)))
	if aEp == 2 {
		L = l
		N = h
		goto e
	}
	h9 = r
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = h9 + 1
	goto d
wc:
	aEh = int32(*(*uint8)(unsafe.Add(a, uint32(on))))
	oo = aEh & 63
	if ee&16 == 0 {
		aEi = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+2)))
		QW = b6 + 3
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = QW
		gh = oo<<6 | ee<<12&61440 | aEi&63
		f4 = QW
		goto a5
	}
	if ee&8 == 0 {
		aEj = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+3)))
		aEk = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+2)))
		QX = b6 + 4
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = QX
		QY = 63
		gh = oo<<12 | ee<<18&1835008 | aEk&QY<<6 | aEj&QY
		f4 = QX
		goto a5
	}
	aEl = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+4)))
	u4 = 63
	QZ = aEl & u4
	aEm = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+3)))
	Q0 = aEm & u4
	aEn = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+2)))
	Q1 = aEn & u4
	if ee&4 == 0 {
		Q2 = b6 + 5
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q2
		gh = oo<<18 | ee<<24&50331648 | Q1<<12 | Q0<<6 | QZ
		f4 = Q2
		goto a5
	}
	aEo = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+5)))
	Q3 = 6
	Q4 = b6 + Q3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q4
	gh = oo<<24 | ee<<30&1073741824 | Q1<<18 | Q0<<12 | QZ<<(uint(Q3)%32) | aEo&63
	f4 = Q4
	goto a5
wd:
	aEq = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(f4) < uint32(aEq) {
		goto we
	}
	Q5 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Q5 == 0 {
		h9 = r
		goto a6
	}
	aEr = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aEr) < uint32(f4) {
		goto wf
	}
	aEs = *(*int32)(unsafe.Add(a, uint32(o)))
	if aEs == 0 {
		h9 = r
		goto a6
	}
wf:
	Q6 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q6
	if Q5 != Q6 {
		goto b
	}
	aEt = *(*int32)(unsafe.Add(a, uint32(b)))
	h9 = aEt
	goto a6
we:
	aEu = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	if aEu != 10 {
		h9 = r
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f4 + 1
	h9 = r
	goto a6
iH:
	Q9 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q9
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if t == 0 {
		u6 = ef
		goto fs
	}
	if uint32(ef) < 192 {
		u6 = ef
		goto fs
	}
	if ef&32 != 0 {
		goto wg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7 + 2
	aEy = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+1)))
	i6 = ef<<6&1984 | aEy&63
cH:
	if 255 < uint32(i6) {
		L = l
		N = h
		goto e
	}
	u6 = i6
fs:
	aEH = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aEI = int32(*(*uint8)(unsafe.Add(a, uint32(aEH+u6))))
	if aEI&16 == 0 {
		L = l
		N = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
wg:
	aEz = int32(*(*uint8)(unsafe.Add(a, uint32(Q9))))
	op = aEz & 63
	if ef&16 == 0 {
		aEA = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7 + 3
		i6 = op<<6 | ef<<12&61440 | aEA&63
		goto cH
	}
	if ef&8 == 0 {
		aEB = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+3)))
		aEC = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7 + 4
		Ra = 63
		i6 = op<<12 | ef<<18&1835008 | aEC&Ra<<6 | aEB&Ra
		goto cH
	}
	aED = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+4)))
	u5 = 63
	Rb = aED & u5
	aEE = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+3)))
	Rc = aEE & u5
	aEF = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+2)))
	Rd = aEF & u5
	if ef&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7 + 5
		i6 = op<<18 | ef<<24&50331648 | Rd<<12 | Rc<<6 | Rb
		goto cH
	}
	aEG = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+5)))
	Re = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7 + Re
	i6 = op<<24 | ef<<30&1073741824 | Rd<<18 | Rc<<12 | Rb<<(uint(Re)%32) | aEG&63
	goto cH
iF:
	Rh = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Rh
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if t == 0 {
		u8 = eg
		goto ft
	}
	if uint32(eg) < 192 {
		u8 = eg
		goto ft
	}
	if eg&32 != 0 {
		goto wh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8 + 2
	aEM = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	i7 = eg<<6&1984 | aEM&63
cI:
	if 255 < uint32(i7) {
		goto wi
	}
	u8 = i7
ft:
	aEV = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aEW = int32(*(*uint8)(unsafe.Add(a, uint32(aEV+u8))))
	if aEW&16 != 0 {
		L = l
		N = h
		goto e
	}
wi:
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
wh:
	aEN = int32(*(*uint8)(unsafe.Add(a, uint32(Rh))))
	oq = aEN & 63
	if eg&16 == 0 {
		aEO = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8 + 3
		i7 = oq<<6 | eg<<12&61440 | aEO&63
		goto cI
	}
	if eg&8 == 0 {
		aEP = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+3)))
		aEQ = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8 + 4
		Ri = 63
		i7 = oq<<12 | eg<<18&1835008 | aEQ&Ri<<6 | aEP&Ri
		goto cI
	}
	aER = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+4)))
	u7 = 63
	Rj = aER & u7
	aES = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+3)))
	Rk = aES & u7
	aET = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+2)))
	Rl = aET & u7
	if eg&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8 + 5
		i7 = oq<<18 | eg<<24&50331648 | Rl<<12 | Rk<<6 | Rj
		goto cI
	}
	aEU = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+5)))
	Rm = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8 + Rm
	i7 = oq<<24 | eg<<30&1073741824 | Rl<<18 | Rk<<12 | Rj<<(uint(Rm)%32) | aEU&63
	goto cI
iD:
	Rp = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Rp
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if t == 0 {
		va = eh
		goto fu
	}
	if uint32(eh) < 192 {
		va = eh
		goto fu
	}
	if eh&32 != 0 {
		goto wj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9 + 2
	aE0 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+1)))
	i8 = eh<<6&1984 | aE0&63
cJ:
	if 255 < uint32(i8) {
		L = l
		N = h
		goto e
	}
	va = i8
fu:
	aE9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aFa = int32(*(*uint8)(unsafe.Add(a, uint32(aE9+va))))
	if aFa&1 == 0 {
		L = l
		N = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
wj:
	aE1 = int32(*(*uint8)(unsafe.Add(a, uint32(Rp))))
	or = aE1 & 63
	if eh&16 == 0 {
		aE2 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9 + 3
		i8 = or<<6 | eh<<12&61440 | aE2&63
		goto cJ
	}
	if eh&8 == 0 {
		aE3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+3)))
		aE4 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9 + 4
		Rq = 63
		i8 = or<<12 | eh<<18&1835008 | aE4&Rq<<6 | aE3&Rq
		goto cJ
	}
	aE5 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+4)))
	u9 = 63
	Rr = aE5 & u9
	aE6 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+3)))
	Rs = aE6 & u9
	aE7 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+2)))
	Rt = aE7 & u9
	if eh&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9 + 5
		i8 = or<<18 | eh<<24&50331648 | Rt<<12 | Rs<<6 | Rr
		goto cJ
	}
	aE8 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+5)))
	Ru = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9 + Ru
	i8 = or<<24 | eh<<30&1073741824 | Rt<<18 | Rs<<12 | Rr<<(uint(Ru)%32) | aE8&63
	goto cJ
iB:
	Rx = ca + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Rx
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if t == 0 {
		vc = ei
		goto fv
	}
	if uint32(ei) < 192 {
		vc = ei
		goto fv
	}
	if ei&32 != 0 {
		goto wk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + 2
	aFe = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+1)))
	i9 = ei<<6&1984 | aFe&63
cK:
	if 255 < uint32(i9) {
		goto wl
	}
	vc = i9
fv:
	aFn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aFo = int32(*(*uint8)(unsafe.Add(a, uint32(aFn+vc))))
	if aFo&1 != 0 {
		L = l
		N = h
		goto e
	}
wl:
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
wk:
	aFf = int32(*(*uint8)(unsafe.Add(a, uint32(Rx))))
	os = aFf & 63
	if ei&16 == 0 {
		aFg = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + 3
		i9 = os<<6 | ei<<12&61440 | aFg&63
		goto cK
	}
	if ei&8 == 0 {
		aFh = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+3)))
		aFi = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + 4
		Ry = 63
		i9 = os<<12 | ei<<18&1835008 | aFi&Ry<<6 | aFh&Ry
		goto cK
	}
	aFj = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+4)))
	vb = 63
	Rz = aFj & vb
	aFk = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+3)))
	RA = aFk & vb
	aFl = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+2)))
	RB = aFl & vb
	if ei&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + 5
		i9 = os<<18 | ei<<24&50331648 | RB<<12 | RA<<6 | Rz
		goto cK
	}
	aFm = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+5)))
	RC = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + RC
	i9 = os<<24 | ei<<30&1073741824 | RB<<18 | RA<<12 | Rz<<(uint(RC)%32) | aFm&63
	goto cK
iz:
	RF = cb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = RF
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if t == 0 {
		ve = ej
		goto fw
	}
	if uint32(ej) < 192 {
		ve = ej
		goto fw
	}
	if ej&32 != 0 {
		goto wm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb + 2
	aFs = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+1)))
	ja = ej<<6&1984 | aFs&63
cL:
	if 255 < uint32(ja) {
		L = l
		N = h
		goto e
	}
	ve = ja
fw:
	aFB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aFC = int32(*(*uint8)(unsafe.Add(a, uint32(aFB+ve))))
	if aFC&8 == 0 {
		L = l
		N = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
wm:
	aFt = int32(*(*uint8)(unsafe.Add(a, uint32(RF))))
	ot = aFt & 63
	if ej&16 == 0 {
		aFu = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb + 3
		ja = ot<<6 | ej<<12&61440 | aFu&63
		goto cL
	}
	if ej&8 == 0 {
		aFv = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+3)))
		aFw = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb + 4
		RG = 63
		ja = ot<<12 | ej<<18&1835008 | aFw&RG<<6 | aFv&RG
		goto cL
	}
	aFx = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+4)))
	vd = 63
	RH = aFx & vd
	aFy = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+3)))
	RI = aFy & vd
	aFz = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+2)))
	RJ = aFz & vd
	if ej&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb + 5
		ja = ot<<18 | ej<<24&50331648 | RJ<<12 | RI<<6 | RH
		goto cL
	}
	aFA = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+5)))
	RK = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb + RK
	ja = ot<<24 | ej<<30&1073741824 | RJ<<18 | RI<<12 | RH<<(uint(RK)%32) | aFA&63
	goto cL
ix:
	RN = cc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = RN
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if t == 0 {
		vg = ek
		goto fx
	}
	if uint32(ek) < 192 {
		vg = ek
		goto fx
	}
	if ek&32 != 0 {
		goto wn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc + 2
	aFG = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+1)))
	jb = ek<<6&1984 | aFG&63
cM:
	if 255 < uint32(jb) {
		goto wo
	}
	vg = jb
fx:
	aFP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aFQ = int32(*(*uint8)(unsafe.Add(a, uint32(aFP+vg))))
	if aFQ&8 != 0 {
		L = l
		N = h
		goto e
	}
wo:
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	goto d
wn:
	aFH = int32(*(*uint8)(unsafe.Add(a, uint32(RN))))
	ou = aFH & 63
	if ek&16 == 0 {
		aFI = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc + 3
		jb = ou<<6 | ek<<12&61440 | aFI&63
		goto cM
	}
	if ek&8 == 0 {
		aFJ = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+3)))
		aFK = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc + 4
		RO = 63
		jb = ou<<12 | ek<<18&1835008 | aFK&RO<<6 | aFJ&RO
		goto cM
	}
	aFL = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+4)))
	vf = 63
	RP = aFL & vf
	aFM = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+3)))
	RQ = aFM & vf
	aFN = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+2)))
	RR = aFN & vf
	if ek&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc + 5
		jb = ou<<18 | ek<<24&50331648 | RR<<12 | RQ<<6 | RP
		goto cM
	}
	aFO = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+5)))
	RS = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc + RS
	jb = ou<<24 | ek<<30&1073741824 | RR<<18 | RQ<<12 | RP<<(uint(RS)%32) | aFO&63
	goto cM
ir:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967297
	dg = h
	goto eE
is:
	aFY = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+1)))
	RU = 8
	aFZ = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aFY<<(uint(RU)%32) | aFZ
	aF0 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+3)))
	aF1 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+4)))
	RV = aF0<<(uint(RU)%32) | aF1
	if RV != 0 {
		goto wp
	}
	RW = -1
wq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = RW
	aF2 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5 + 5
	aF3 = *(*int32)(unsafe.Add(a, uint32(aF2<<2)+uint32(_consts[10])))
	dg = aF3
	goto eE
wp:
	RW = RV
	goto wq
iu:
	SF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if vi == SF {
		l = dg
		h = dg
		goto d
	}
	if dg != 0 {
		goto wr
	}
	ad4 = 0
	yy = b
	ad5 = p
	ad6 = q
	ad7 = I
	ad8 = J
	goto d3
iv:
	R1 = cd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if t == 0 {
		aL = el
		goto a7
	}
	if uint32(el) < 192 {
		aL = el
		goto a7
	}
	if el&32 != 0 {
		goto ws
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd + 2
	aF7 = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+1)))
	aL = el<<6&1984 | aF7&63
a7:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ox))))
	oz = oy & 1
	if 255 < uint32(aL) {
		goto dG
	}
	R7 = oy & 2
	if oy&4 != 0 {
		goto wt
	}
	if R7 == 0 {
		oE = oz
		goto cN
	}
	aGg = int32(*(*uint8)(unsafe.Add(a, uint32(ox+int32(uint32(aL)>>3))+1)))
	vs = int32(uint32(aGg)>>(uint(aL&7)%32)) & 1
fy:
	if vs == 0 {
		vH = dg
		goto eC
	}
	RX = RY
	goto it
ws:
	aF8 = int32(*(*uint8)(unsafe.Add(a, uint32(R1))))
	ow = aF8 & 63
	if el&16 == 0 {
		aF9 = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd + 3
		aL = ow<<6 | el<<12&61440 | aF9&63
		goto a7
	}
	if el&8 == 0 {
		aGa = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+3)))
		aGb = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd + 4
		R2 = 63
		aL = ow<<12 | el<<18&1835008 | aGb&R2<<6 | aGa&R2
		goto a7
	}
	aGc = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+4)))
	vj = 63
	R3 = aGc & vj
	aGd = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+3)))
	R4 = aGd & vj
	aGe = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+2)))
	R5 = aGe & vj
	if el&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd + 5
		aL = ow<<18 | el<<24&50331648 | R5<<12 | R4<<6 | R3
		goto a7
	}
	aGf = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+5)))
	R6 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd + R6
	aL = ow<<24 | el<<30&1073741824 | R5<<18 | R4<<12 | R3<<(uint(R6)%32) | aGf&63
	goto a7
cN:
	vs = oE
	goto fy
dG:
	R8 = base.B2i32(uint32(aL+-8298) < 4294967292)
	R9 = 6
	Sa = 10
	vk = 1
	Sb = base.I32_div_s(aL, int32(128))
	if oy&2 != 0 {
		goto wu
	}
	Sc = vk
wv:
	Sd = aL + -9
	Se = aL + -8232
	aGi = base.B2i32(aL == 6158)
	aG = ox + Sc
cO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Sf = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	switch Sf {
	case 0:
		oE = oz
		goto cN
	case 1:
		goto ww
	case 2:
		goto wx
	default:
	}
	ce = base.B2i32(Sf == 3)
	aGJ = int32(*(*uint16)(unsafe.Add(a, uint32(Sb<<(uint(vk)%32))+uint32(_consts[0]))))
	aGK = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+(aL-Sb<<7)<<1+aGJ<<8))))
	cQ = aGK * 12
	aGL = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	switch aGL {
	case 0:
		goto t
	case 1:
		goto wy
	case 2:
		goto wz
	case 3:
		goto wA
	case 4:
		goto wB
	case 5:
		goto wC
	case 6:
		goto wD
	case 7, 8:
		goto wE
	case 9:
		goto wF
	default:
		oE = 0
		goto cN
	case 11:
		goto wG
	case 12:
		goto wH
	case 13:
		goto wI
	case 14:
		goto wJ
	case 15:
		goto wK
	case 16:
		goto wL
	case 17:
		goto wM
	}
wt:
	if R7 == 0 {
		goto dG
	}
	aGh = int32(*(*uint8)(unsafe.Add(a, uint32(ox+int32(uint32(aL)>>3))+1)))
	if int32(uint32(aGh)>>(uint(aL&7)%32))&1 == 0 {
		goto dG
	}
	vs = oz ^ 1
	goto fy
wu:
	Sc = 33
	goto wv
z:
	aG = aG + 3
	goto cO
u:
	oE = oz ^ vk
	goto cN
t:
	if ce == 0 {
		goto z
	}
	goto u
fz:
	if 7 < uint32(Se) {
		goto wN
	}
	if int32(1)<<(uint(Se)%32)&131 != 0 {
		goto t
	}
wN:
	if aL == 133 {
		goto t
	}
	if aL == 160 {
		goto t
	}
	if aL == 5760 {
		goto t
	}
	if aL == 6158 {
		goto t
	}
	if aL == 12288 {
		goto t
	}
	if base.B2i32(aL != 8287) == 0 {
		goto t
	}
	aG5 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14]))))
	aG6 = *(*int32)(unsafe.Add(a, uint32(aG5<<2)+uint32(_consts[15])))
	if ce^base.B2i32(aG6 != 6) == 0 {
		goto z
	}
	goto u
wO:
	if int32(1)<<(uint(Sd)%32)&8388639 != 0 {
		goto t
	}
	goto fz
a8:
	if uint32(aL) < uint32(je) {
		aG = ia
		goto cO
	}
	if uint32(jg) < uint32(aL) {
		aG = ia
		goto cO
	}
	goto u
wP:
	SE = 6
	aG4 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+5)))
	ia = bq + SE
	jg = oC<<24 | fn<<30&1073741824 | Sw<<18 | Sv<<12 | Su<<(uint(SE)%32) | aG4&63
	goto a8
wx:
	Sm = aG + 2
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if uint32(fm) < 192 {
		bq = Sm
		je = fm
		goto bS
	}
	if fm&32 != 0 {
		goto wQ
	}
	aGs = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	bq = aG + 3
	je = fm<<6&1984 | aGs&63
bS:
	Ss = bq + 1
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if uint32(fn) < 192 {
		ia = Ss
		jg = fn
		goto a8
	}
	if fn&32 != 0 {
		goto wR
	}
	aGB = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	ia = bq + 2
	jg = fn<<6&1984 | aGB&63
	goto a8
ww:
	Sg = aG + 2
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if 192 <= uint32(fl) {
		goto wS
	}
	jc = Sg
	jd = fl
bT:
	if aL != jd {
		aG = jc
		goto cO
	}
	goto u
wS:
	if fl&32 == 0 {
		aGj = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
		jc = aG + 3
		jd = fl<<6&1984 | aGj&63
		goto bT
	}
	aGk = int32(*(*uint8)(unsafe.Add(a, uint32(Sg))))
	oA = aGk & 63
	if fl&16 == 0 {
		aGl = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+3)))
		jc = aG + 4
		jd = oA<<6 | fl<<12&61440 | aGl&63
		goto bT
	}
	if fl&8 == 0 {
		aGm = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+3)))
		Sh = 63
		aGn = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
		jc = aG + 5
		jd = oA<<12 | fl<<18&1835008 | aGm&Sh<<6 | aGn&Sh
		goto bT
	}
	aGo = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+5)))
	vl = 63
	Si = aGo & vl
	aGp = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	Sj = aGp & vl
	aGq = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+3)))
	Sk = aGq & vl
	if fl&4 == 0 {
		Sl = 6
		jc = aG + Sl
		jd = oA<<18 | fl<<24&50331648 | Sk<<12 | Sj<<(uint(Sl)%32) | Si
		goto bT
	}
	aGr = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+6)))
	jc = aG + 7
	jd = oA<<24 | fl<<30&1073741824 | Sk<<18 | Sj<<12 | Si<<6 | aGr&63
	goto bT
wQ:
	aGt = int32(*(*uint8)(unsafe.Add(a, uint32(Sm))))
	oB = aGt & 63
	if fm&16 == 0 {
		aGu = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+3)))
		bq = aG + 4
		je = oB<<6 | fm<<12&61440 | aGu&63
		goto bS
	}
	if fm&8 == 0 {
		aGv = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+3)))
		Sn = 63
		aGw = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
		bq = aG + 5
		je = oB<<12 | fm<<18&1835008 | aGv&Sn<<6 | aGw&Sn
		goto bS
	}
	aGx = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+5)))
	vm = 63
	So = aGx & vm
	aGy = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	Sp = aGy & vm
	aGz = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+3)))
	Sq = aGz & vm
	if fm&4 == 0 {
		Sr = 6
		bq = aG + Sr
		je = oB<<18 | fm<<24&50331648 | Sq<<12 | Sp<<(uint(Sr)%32) | So
		goto bS
	}
	aGA = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+6)))
	bq = aG + 7
	je = oB<<24 | fm<<30&1073741824 | Sq<<18 | Sp<<12 | So<<6 | aGA&63
	goto bS
wR:
	aGC = int32(*(*uint8)(unsafe.Add(a, uint32(Ss))))
	oC = aGC & 63
	if fn&16 == 0 {
		aGD = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+2)))
		ia = bq + 3
		jg = oC<<6 | fn<<12&61440 | aGD&63
		goto a8
	}
	if fn&8 == 0 {
		aGE = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+2)))
		St = 63
		aGF = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+3)))
		ia = bq + 4
		jg = oC<<12 | fn<<18&1835008 | aGE&St<<6 | aGF&St
		goto a8
	}
	aGG = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+4)))
	vn = 63
	Su = aGG & vn
	aGH = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+3)))
	Sv = aGH & vn
	aGI = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+2)))
	Sw = aGI & vn
	if fn&4 != 0 {
		goto wP
	}
	ia = bq + 5
	jg = oC<<18 | fn<<24&50331648 | Sw<<12 | Sv<<6 | Su
	goto a8
wT:
	if ce^base.B2i32(Sx != 8) != 0 {
		goto u
	}
	goto z
wM:
	if base.B2i32(uint32(aL+-65313) < uint32(R9))|(base.B2i32(uint32(aL+-65296) < uint32(Sa))|(base.B2i32(uint32(aL+-48) < uint32(Sa))|base.B2i32(uint32(aL&-33+-65) < uint32(R9)))) != 0 {
		goto t
	}
	if base.B2i32(uint32(aL+-65351) < 4294967290)^ce == 0 {
		goto z
	}
	goto u
wL:
	aG3 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14]))))
	SD = *(*int32)(unsafe.Add(a, uint32(aG3<<2)+uint32(_consts[15])))
	if base.B2i32(SD != 4)&(base.B2i32(127 < uint32(aL))|base.B2i32(SD != 5))^ce == 0 {
		goto z
	}
	goto u
wK:
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14]))))
	if uint32((vq+-29)&255) <= 253 {
		goto wU
	}
	vr = 0
fA:
	if vr != ce {
		goto z
	}
	goto u
wJ:
	oD = 0
	aG1 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14]))))
	SB = aG1 & 255
	SC = *(*int32)(unsafe.Add(a, uint32(SB<<2)+uint32(_consts[15])))
	if SC == 6 {
		jf = oD
		goto bU
	}
	if SC != 0 {
		goto wV
	}
	if SB != 1 {
		jf = oD
		goto bU
	}
	if aL == 1564 {
		jf = oD
		goto bU
	}
	if aL == 6158 {
		jf = oD
		goto bU
	}
	jf = R8
bU:
	if jf != ce {
		goto z
	}
	goto u
wI:
	aGZ = int32(*(*uint16)(unsafe.Add(a, uint32(cQ)+uint32(_consts[30]))))
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	aG0 = *(*int32)(unsafe.Add(a, uint32(10190208+aGZ&4095<<2+int32(uint32(SA)>>3)&28)))
	if (ce^int32(uint32(aG0)>>(uint(SA)%32)))&1 != 0 {
		goto z
	}
	goto u
wH:
	aGX = int32(*(*uint16)(unsafe.Add(a, uint32(cQ)+uint32(_consts[24]))))
	aGY = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	if ce^base.B2i32(int32(uint32(aGX)>>11) != aGY) == 0 {
		goto z
	}
	goto u
wG:
	if 159 < uint32(aL) {
		goto wW
	}
	if aL == 36 {
		goto t
	}
	if aL == 64 {
		goto t
	}
	if base.B2i32(aL != 96)^ce == 0 {
		goto z
	}
	goto u
wF:
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14]))))
	Sz = *(*int32)(unsafe.Add(a, uint32(vp<<2)+uint32(_consts[15])))
	if Sz == 1 {
		goto t
	}
	if vp == 12 {
		goto t
	}
	if Sz == 3 {
		goto t
	}
	if ce^base.B2i32(vp != 16) == 0 {
		goto z
	}
	goto u
wE:
	if uint32(aL+-8192) < 11 {
		goto t
	}
	if base.B2i32(23 < uint32(Sd)) == 0 {
		goto wO
	}
	goto fz
wD:
	aGW = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14]))))
	Sy = *(*int32)(unsafe.Add(a, uint32(aGW<<2)+uint32(_consts[15])))
	if Sy == 1 {
		goto t
	}
	if ce^base.B2i32(Sy != 3) == 0 {
		goto z
	}
	goto u
wC:
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	aGT = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[23]))))
	if vo == aGT {
		goto t
	}
	aGU = int32(*(*uint16)(unsafe.Add(a, uint32(cQ)+uint32(_consts[24]))))
	aGV = *(*int32)(unsafe.Add(a, uint32(10189440+aGU&1023<<2+int32(uint32(vo)>>3)&28)))
	if (ce^int32(uint32(aGV)>>(uint(vo)%32)))&1 != 0 {
		goto z
	}
	goto u
wB:
	aGR = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	aGS = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[23]))))
	if ce^base.B2i32(aGR != aGS) == 0 {
		goto z
	}
	goto u
wA:
	aGP = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	aGQ = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14]))))
	if ce^base.B2i32(aGP != aGQ) == 0 {
		goto z
	}
	goto u
wz:
	aGM = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14]))))
	aGN = *(*int32)(unsafe.Add(a, uint32(aGM<<2)+uint32(_consts[15])))
	aGO = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	if ce^base.B2i32(aGN != aGO) == 0 {
		goto z
	}
	goto u
wy:
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14]))))
	switch Sx + -5 {
	case 0, 4:
		goto t
	default:
		goto wT
	}
wW:
	if base.B2i32(aL&-2048 == 55296)^ce == 0 {
		goto z
	}
	goto u
wV:
	jf = 1
	goto bU
wU:
	aG2 = *(*int32)(unsafe.Add(a, uint32(vq<<2)+uint32(_consts[15])))
	if aG2 != 0 {
		vr = 1
		goto fA
	}
	vr = base.B2i32(vq == 1) & (base.B2i32(aL != 1564) & R8)
	goto fA
wr:
	SG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = SG
	SH = SF
	em = SG
	vt = vi
wX:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(SH) <= uint32(vt) {
		goto cP
	}
	aG7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(em) < uint32(aG7) {
		goto wY
	}
	SI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if SI == 0 {
		goto cP
	}
	aG8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aG8) < uint32(em) {
		goto wZ
	}
	aG9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aG9 == 0 {
		goto cP
	}
wZ:
	SJ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = SJ
	if SI != SJ {
		goto b
	}
cP:
	Tp = 2
	if dg == Tp {
		l = dg
		h = Tp
		goto d
	}
	adZ = dg
	yx = b
	ad0 = p
	ad1 = q
	ad2 = I
	ad3 = J
	goto d4
wY:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	SK = 1
	if t == 0 {
		aM = en
		ib = SK
		goto a9
	}
	if uint32(en) < 192 {
		aM = en
		ib = SK
		goto a9
	}
	aHa = int32(*(*uint8)(unsafe.Add(a, uint32(em)+1)))
	lg = aHa & 63
	if en&32 != 0 {
		goto w0
	}
	aM = en<<6&1984 | lg
	ib = 2
a9:
	oF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(oF))))
	oH = oG & 1
	if 255 < uint32(aM) {
		goto dH
	}
	SQ = oG & 2
	if oG&4 != 0 {
		goto w1
	}
	if SQ == 0 {
		oM = oH
		goto cQ
	}
	aHi = int32(*(*uint8)(unsafe.Add(a, uint32(oF+int32(uint32(aM)>>3))+1)))
	vD = int32(uint32(aHi)>>(uint(aM&7)%32)) & 1
fB:
	if vD == 0 {
		goto cP
	}
	aH9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	To = aH9 + ib
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = To
	aIa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	SH = aIa
	em = To
	vt = vt + 1
	goto wX
w0:
	if en&16 == 0 {
		aHb = int32(*(*uint8)(unsafe.Add(a, uint32(em)+2)))
		aM = lg<<6 | en<<12&61440 | aHb&63
		ib = 3
		goto a9
	}
	if en&8 == 0 {
		aHc = int32(*(*uint8)(unsafe.Add(a, uint32(em)+2)))
		SL = 63
		aHd = int32(*(*uint8)(unsafe.Add(a, uint32(em)+3)))
		aM = lg<<12 | en<<18&1835008 | aHc&SL<<6 | aHd&SL
		ib = 4
		goto a9
	}
	aHe = int32(*(*uint8)(unsafe.Add(a, uint32(em)+4)))
	vu = 63
	SM = aHe & vu
	aHf = int32(*(*uint8)(unsafe.Add(a, uint32(em)+3)))
	SN = aHf & vu
	aHg = int32(*(*uint8)(unsafe.Add(a, uint32(em)+2)))
	SO = aHg & vu
	if en&4 == 0 {
		aM = lg<<18 | en<<24&50331648 | SO<<12 | SN<<6 | SM
		ib = 5
		goto a9
	}
	SP = 6
	aHh = int32(*(*uint8)(unsafe.Add(a, uint32(em)+5)))
	aM = lg<<24 | en<<30&1073741824 | SO<<18 | SN<<12 | SM<<(uint(SP)%32) | aHh&63
	ib = SP
	goto a9
cQ:
	vD = oM
	goto fB
dH:
	SR = base.B2i32(uint32(aM+-8298) < 4294967292)
	SS = 6
	ST = 10
	vv = 1
	SU = base.I32_div_s(aM, int32(128))
	if oG&2 != 0 {
		goto w2
	}
	SV = vv
w3:
	SW = aM + -9
	SX = aM + -8232
	aHk = base.B2i32(aM == 6158)
	aH = oF + SV
cR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	SY = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	switch SY {
	case 0:
		oM = oH
		goto cQ
	case 1:
		goto w4
	case 2:
		goto w5
	default:
	}
	cf = base.B2i32(SY == 3)
	aHL = int32(*(*uint16)(unsafe.Add(a, uint32(SU<<(uint(vv)%32))+uint32(_consts[0]))))
	aHM = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+(aM-SU<<7)<<1+aHL<<8))))
	cR = aHM * 12
	aHN = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	switch aHN {
	case 0:
		goto v
	case 1:
		goto w6
	case 2:
		goto w7
	case 3:
		goto w8
	case 4:
		goto w9
	case 5:
		goto xa
	case 6:
		goto xb
	case 7, 8:
		goto xc
	case 9:
		goto xd
	default:
		oM = 0
		goto cQ
	case 11:
		goto xe
	case 12:
		goto xf
	case 13:
		goto xg
	case 14:
		goto xh
	case 15:
		goto xi
	case 16:
		goto xj
	case 17:
		goto xk
	}
w1:
	if SQ == 0 {
		goto dH
	}
	aHj = int32(*(*uint8)(unsafe.Add(a, uint32(oF+int32(uint32(aM)>>3))+1)))
	if int32(uint32(aHj)>>(uint(aM&7)%32))&1 == 0 {
		goto dH
	}
	vD = oH ^ 1
	goto fB
w2:
	SV = 33
	goto w3
A:
	aH = aH + 3
	goto cR
w:
	oM = oH ^ vv
	goto cQ
v:
	if cf == 0 {
		goto A
	}
	goto w
fC:
	if 7 < uint32(SX) {
		goto xl
	}
	if int32(1)<<(uint(SX)%32)&131 != 0 {
		goto v
	}
xl:
	if aM == 133 {
		goto v
	}
	if aM == 160 {
		goto v
	}
	if aM == 5760 {
		goto v
	}
	if aM == 6158 {
		goto v
	}
	if aM == 12288 {
		goto v
	}
	if base.B2i32(aM != 8287) == 0 {
		goto v
	}
	aH7 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[14]))))
	aH8 = *(*int32)(unsafe.Add(a, uint32(aH7<<2)+uint32(_consts[15])))
	if cf^base.B2i32(aH8 != 6) == 0 {
		goto A
	}
	goto w
xm:
	if int32(1)<<(uint(SW)%32)&8388639 != 0 {
		goto v
	}
	goto fC
ba:
	if uint32(aM) < uint32(jj) {
		aH = ic
		goto cR
	}
	if uint32(jl) < uint32(aM) {
		aH = ic
		goto cR
	}
	goto w
xn:
	Tn = 6
	aH6 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+5)))
	ic = br + Tn
	jl = oK<<24 | fq<<30&1073741824 | Tf<<18 | Te<<12 | Td<<(uint(Tn)%32) | aH6&63
	goto ba
w5:
	S5 = aH + 2
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if uint32(fp) < 192 {
		br = S5
		jj = fp
		goto bV
	}
	if fp&32 != 0 {
		goto xo
	}
	aHu = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	br = aH + 3
	jj = fp<<6&1984 | aHu&63
bV:
	Tb = br + 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if uint32(fq) < 192 {
		ic = Tb
		jl = fq
		goto ba
	}
	if fq&32 != 0 {
		goto xp
	}
	aHD = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	ic = br + 2
	jl = fq<<6&1984 | aHD&63
	goto ba
w4:
	SZ = aH + 2
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if 192 <= uint32(fo) {
		goto xq
	}
	jh = SZ
	ji = fo
bW:
	if aM != ji {
		aH = jh
		goto cR
	}
	goto w
xq:
	if fo&32 == 0 {
		aHl = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
		jh = aH + 3
		ji = fo<<6&1984 | aHl&63
		goto bW
	}
	aHm = int32(*(*uint8)(unsafe.Add(a, uint32(SZ))))
	oI = aHm & 63
	if fo&16 == 0 {
		aHn = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+3)))
		jh = aH + 4
		ji = oI<<6 | fo<<12&61440 | aHn&63
		goto bW
	}
	if fo&8 == 0 {
		aHo = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+3)))
		S0 = 63
		aHp = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
		jh = aH + 5
		ji = oI<<12 | fo<<18&1835008 | aHo&S0<<6 | aHp&S0
		goto bW
	}
	aHq = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+5)))
	vw = 63
	S1 = aHq & vw
	aHr = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	S2 = aHr & vw
	aHs = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+3)))
	S3 = aHs & vw
	if fo&4 == 0 {
		S4 = 6
		jh = aH + S4
		ji = oI<<18 | fo<<24&50331648 | S3<<12 | S2<<(uint(S4)%32) | S1
		goto bW
	}
	aHt = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+6)))
	jh = aH + 7
	ji = oI<<24 | fo<<30&1073741824 | S3<<18 | S2<<12 | S1<<6 | aHt&63
	goto bW
xo:
	aHv = int32(*(*uint8)(unsafe.Add(a, uint32(S5))))
	oJ = aHv & 63
	if fp&16 == 0 {
		aHw = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+3)))
		br = aH + 4
		jj = oJ<<6 | fp<<12&61440 | aHw&63
		goto bV
	}
	if fp&8 == 0 {
		aHx = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+3)))
		S6 = 63
		aHy = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
		br = aH + 5
		jj = oJ<<12 | fp<<18&1835008 | aHx&S6<<6 | aHy&S6
		goto bV
	}
	aHz = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+5)))
	vx = 63
	S7 = aHz & vx
	aHA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	S8 = aHA & vx
	aHB = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+3)))
	S9 = aHB & vx
	if fp&4 == 0 {
		Ta = 6
		br = aH + Ta
		jj = oJ<<18 | fp<<24&50331648 | S9<<12 | S8<<(uint(Ta)%32) | S7
		goto bV
	}
	aHC = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+6)))
	br = aH + 7
	jj = oJ<<24 | fp<<30&1073741824 | S9<<18 | S8<<12 | S7<<6 | aHC&63
	goto bV
xp:
	aHE = int32(*(*uint8)(unsafe.Add(a, uint32(Tb))))
	oK = aHE & 63
	if fq&16 == 0 {
		aHF = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
		ic = br + 3
		jl = oK<<6 | fq<<12&61440 | aHF&63
		goto ba
	}
	if fq&8 == 0 {
		aHG = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
		Tc = 63
		aHH = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
		ic = br + 4
		jl = oK<<12 | fq<<18&1835008 | aHG&Tc<<6 | aHH&Tc
		goto ba
	}
	aHI = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	vy = 63
	Td = aHI & vy
	aHJ = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	Te = aHJ & vy
	aHK = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	Tf = aHK & vy
	if fq&4 != 0 {
		goto xn
	}
	ic = br + 5
	jl = oK<<18 | fq<<24&50331648 | Tf<<12 | Te<<6 | Td
	goto ba
xr:
	if cf^base.B2i32(Tg != 8) != 0 {
		goto w
	}
	goto A
xk:
	if base.B2i32(uint32(aM+-65313) < uint32(SS))|(base.B2i32(uint32(aM+-65296) < uint32(ST))|(base.B2i32(uint32(aM+-48) < uint32(ST))|base.B2i32(uint32(aM&-33+-65) < uint32(SS)))) != 0 {
		goto v
	}
	if base.B2i32(uint32(aM+-65351) < 4294967290)^cf == 0 {
		goto A
	}
	goto w
xj:
	aH5 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[14]))))
	Tm = *(*int32)(unsafe.Add(a, uint32(aH5<<2)+uint32(_consts[15])))
	if base.B2i32(Tm != 4)&(base.B2i32(127 < uint32(aM))|base.B2i32(Tm != 5))^cf == 0 {
		goto A
	}
	goto w
xi:
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[14]))))
	if uint32((vB+-29)&255) <= 253 {
		goto xs
	}
	vC = 0
fD:
	if vC != cf {
		goto A
	}
	goto w
xh:
	oL = 0
	aH3 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[14]))))
	Tk = aH3 & 255
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk<<2)+uint32(_consts[15])))
	if Tl == 6 {
		jk = oL
		goto bX
	}
	if Tl != 0 {
		goto xt
	}
	if Tk != 1 {
		jk = oL
		goto bX
	}
	if aM == 1564 {
		jk = oL
		goto bX
	}
	if aM == 6158 {
		jk = oL
		goto bX
	}
	jk = SR
bX:
	if jk != cf {
		goto A
	}
	goto w
xg:
	aH1 = int32(*(*uint16)(unsafe.Add(a, uint32(cR)+uint32(_consts[30]))))
	Tj = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	aH2 = *(*int32)(unsafe.Add(a, uint32(10190208+aH1&4095<<2+int32(uint32(Tj)>>3)&28)))
	if (cf^int32(uint32(aH2)>>(uint(Tj)%32)))&1 != 0 {
		goto A
	}
	goto w
xf:
	aHZ = int32(*(*uint16)(unsafe.Add(a, uint32(cR)+uint32(_consts[24]))))
	aH0 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	if cf^base.B2i32(int32(uint32(aHZ)>>11) != aH0) == 0 {
		goto A
	}
	goto w
xe:
	if 159 < uint32(aM) {
		goto xu
	}
	if aM == 36 {
		goto v
	}
	if aM == 64 {
		goto v
	}
	if base.B2i32(aM != 96)^cf == 0 {
		goto A
	}
	goto w
xd:
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[14]))))
	Ti = *(*int32)(unsafe.Add(a, uint32(vA<<2)+uint32(_consts[15])))
	if Ti == 1 {
		goto v
	}
	if vA == 12 {
		goto v
	}
	if Ti == 3 {
		goto v
	}
	if cf^base.B2i32(vA != 16) == 0 {
		goto A
	}
	goto w
xc:
	if uint32(aM+-8192) < 11 {
		goto v
	}
	if base.B2i32(23 < uint32(SW)) == 0 {
		goto xm
	}
	goto fC
xb:
	aHY = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[14]))))
	Th = *(*int32)(unsafe.Add(a, uint32(aHY<<2)+uint32(_consts[15])))
	if Th == 1 {
		goto v
	}
	if cf^base.B2i32(Th != 3) == 0 {
		goto A
	}
	goto w
xa:
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	aHV = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[23]))))
	if vz == aHV {
		goto v
	}
	aHW = int32(*(*uint16)(unsafe.Add(a, uint32(cR)+uint32(_consts[24]))))
	aHX = *(*int32)(unsafe.Add(a, uint32(10189440+aHW&1023<<2+int32(uint32(vz)>>3)&28)))
	if (cf^int32(uint32(aHX)>>(uint(vz)%32)))&1 != 0 {
		goto A
	}
	goto w
w9:
	aHT = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	aHU = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[23]))))
	if cf^base.B2i32(aHT != aHU) == 0 {
		goto A
	}
	goto w
w8:
	aHR = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	aHS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[14]))))
	if cf^base.B2i32(aHR != aHS) == 0 {
		goto A
	}
	goto w
w7:
	aHO = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[14]))))
	aHP = *(*int32)(unsafe.Add(a, uint32(aHO<<2)+uint32(_consts[15])))
	aHQ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	if cf^base.B2i32(aHP != aHQ) == 0 {
		goto A
	}
	goto w
w6:
	Tg = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[14]))))
	switch Tg + -5 {
	case 0, 4:
		goto v
	default:
		goto xr
	}
xu:
	if base.B2i32(aM&-2048 == 55296)^cf == 0 {
		goto A
	}
	goto w
xt:
	jk = 1
	goto bX
xs:
	aH4 = *(*int32)(unsafe.Add(a, uint32(vB<<2)+uint32(_consts[15])))
	if aH4 != 0 {
		vC = 1
		goto fD
	}
	vC = base.B2i32(vB == 1) & (base.B2i32(aM != 1564) & SR)
	goto fD
im:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967297
	vG = Tq
	bs = h
	id = Tr
	li = 1
	goto eD
in:
	aIe = int32(*(*uint8)(unsafe.Add(a, uint32(r)+34)))
	Tw = 8
	aIf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+35)))
	Tx = aIe<<(uint(Tw)%32) | aIf
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Tx
	aIg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+36)))
	aIh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+37)))
	Ty = aIg<<(uint(Tw)%32) | aIh
	if Ty != 0 {
		goto xv
	}
	vF = -1
xw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = vF
	aIi = int32(*(*uint8)(unsafe.Add(a, uint32(r)+33)))
	Tz = r + 38
	*(*int32)(unsafe.Add(a, uint32(b))) = Tz
	aIj = *(*int32)(unsafe.Add(a, uint32(aIi<<2)+uint32(_consts[10])))
	vG = Tz
	bs = aIj
	id = Tx
	li = vF
	goto eD
xv:
	vF = Ty
	goto xw
xx:
	vH = bs
	goto eC
ip:
	TE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oN + TE
	TF = int32(*(*uint8)(unsafe.Add(a, uint32(oN))))
	aIn = int32(*(*uint8)(unsafe.Add(a, uint32(lh+int32(uint32(TF)>>3)))))
	if int32(uint32(aIn)>>(uint(TF&7)%32))&TE != 0 {
		TA = TB
		goto io
	}
	goto xx
xy:
	L = bs
	N = bs
	goto e
cg:
	goto xy
ik:
	TI = cg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TI
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if uint32(fr) < 192 {
		vK = fr
		goto fE
	}
	if fr&32 != 0 {
		goto xz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg + 2
	aIr = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+1)))
	jm = fr<<6&1984 | aIr&63
cS:
	if uint32(jm) < 256 {
		vK = jm
		goto fE
	}
	if aO == 110 {
		goto cg
	}
xA:
	vI = vI + 1
	goto ij
fE:
	aIA = int32(*(*uint8)(unsafe.Add(a, uint32(lh+int32(uint32(vK)>>3)))))
	if int32(uint32(aIA)>>(uint(vK&7)%32))&1 == 0 {
		goto cg
	}
	goto xA
xz:
	aIs = int32(*(*uint8)(unsafe.Add(a, uint32(TI))))
	oQ = aIs & 63
	if fr&16 == 0 {
		aIt = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg + 3
		jm = oQ<<6 | fr<<12&61440 | aIt&63
		goto cS
	}
	if fr&8 == 0 {
		aIu = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+3)))
		aIv = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg + 4
		TJ = 63
		jm = oQ<<12 | fr<<18&1835008 | aIv&TJ<<6 | aIu&TJ
		goto cS
	}
	aIw = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+4)))
	vJ = 63
	TK = aIw & vJ
	aIx = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+3)))
	TL = aIx & vJ
	aIy = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+2)))
	TM = aIy & vJ
	if fr&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg + 5
		jm = oQ<<18 | fr<<24&50331648 | TM<<12 | TL<<6 | TK
		goto cS
	}
	aIz = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+5)))
	TN = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg + TN
	jm = oQ<<24 | fr<<30&1073741824 | TM<<18 | TL<<12 | TK<<(uint(TN)%32) | aIz&63
	goto cS
ih:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = vL
	if t == 0 {
		goto xB
	}
	dh = vL
	vM = id
xC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(li) <= uint32(vM) {
		goto bY
	}
	aIB = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dh) < uint32(aIB) {
		goto xD
	}
	TP = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if TP == 0 {
		goto bY
	}
	aIC = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aIC) < uint32(dh) {
		goto xE
	}
	aID = *(*int32)(unsafe.Add(a, uint32(o)))
	if aID == 0 {
		goto bY
	}
xE:
	TQ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = TQ
	if TP != TQ {
		goto b
	}
bY:
	T5 = 2
	if bs == T5 {
		l = bs
		h = T5
		goto d
	}
	ad9 = bs
	yz = b
	aea = p
	aeb = q
	aec = I
	aed = J
	goto d2
xB:
	ll = vL
	vP = id
xF:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(li) <= uint32(vP) {
		goto cT
	}
	aIN = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ll) < uint32(aIN) {
		goto xG
	}
	TZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if TZ == 0 {
		goto cT
	}
	aIO = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aIO) < uint32(ll) {
		goto xH
	}
	aIP = *(*int32)(unsafe.Add(a, uint32(o)))
	if aIP == 0 {
		goto cT
	}
xH:
	T1 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = T1
	if TZ != T1 {
		goto b
	}
cT:
	vQ = 2
	if bs == vQ {
		l = bs
		h = vQ
		goto d
	}
	aIR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o6 = mr
	o7 = 1
	o8 = bs
	x = p
	v = q
	aX = s
	o9 = vQ
	pa = I
	pb = aIR
	goto cd
xD:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if 192 <= uint32(fs) {
		goto xI
	}
	vO = fs
	TW = 1
xJ:
	aIM = int32(*(*uint8)(unsafe.Add(a, uint32(lh+int32(uint32(vO)>>3)))))
	if int32(uint32(aIM)>>(uint(vO&7)%32))&1 == 0 {
		goto bY
	}
	TX = TW
xK:
	TY = dh + TX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TY
	dh = TY
	vM = vM + 1
	goto xC
xI:
	aIE = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+1)))
	lk = aIE & 63
	if fs&32 != 0 {
		goto xL
	}
	jn = fs<<6&1984 | lk
	jo = 2
cU:
	if uint32(jn) < 256 {
		vO = jn
		TW = jo
		goto xJ
	}
	if aO == 110 {
		goto bY
	}
	TX = jo
	goto xK
xL:
	if fs&16 == 0 {
		aIF = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+2)))
		jn = lk<<6 | fs<<12&61440 | aIF&63
		jo = 3
		goto cU
	}
	if fs&8 == 0 {
		aIG = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+2)))
		TR = 63
		aIH = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+3)))
		jn = lk<<12 | fs<<18&1835008 | aIG&TR<<6 | aIH&TR
		jo = 4
		goto cU
	}
	aII = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+4)))
	vN = 63
	TS = aII & vN
	aIJ = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+3)))
	TT = aIJ & vN
	aIK = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+2)))
	TU = aIK & vN
	if fs&4 == 0 {
		jn = lk<<18 | fs<<24&50331648 | TU<<12 | TT<<6 | TS
		jo = 5
		goto cU
	}
	TV = 6
	aIL = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+5)))
	jn = lk<<24 | fs<<30&1073741824 | TU<<18 | TT<<12 | TS<<(uint(TV)%32) | aIL&63
	jo = TV
	goto cU
xG:
	T2 = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	aIQ = int32(*(*uint8)(unsafe.Add(a, uint32(lh+int32(uint32(T2)>>3)))))
	if int32(uint32(aIQ)>>(uint(T2&7)%32))&1 == 0 {
		goto cT
	}
	T3 = 1
	T4 = ll + T3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T4
	ll = T4
	vP = vP + T3
	goto xF
ie:
	T7 = -72
	goto ig
h7:
	aI3 = int32(*(*uint8)(unsafe.Add(a, uint32(oS))))
	oT = aI3 & 63
	if dj&16 == 0 {
		aI4 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+2)))
		Up = bi + 3
		*(*int32)(unsafe.Add(a, uint32(b))) = Up
		lm = Up
		jp = oT<<6 | dj<<12&61440 | aI4&63
		goto cf
	}
	if dj&8 == 0 {
		aI5 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+3)))
		aI6 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+2)))
		Uq = bi + 4
		*(*int32)(unsafe.Add(a, uint32(b))) = Uq
		Ur = 63
		lm = Uq
		jp = oT<<12 | dj<<18&1835008 | aI6&Ur<<6 | aI5&Ur
		goto cf
	}
	aI7 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	vT = 63
	Us = aI7 & vT
	aI8 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+3)))
	Ut = aI8 & vT
	aI9 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+2)))
	Uu = aI9 & vT
	if dj&4 == 0 {
		Uv = bi + 5
		*(*int32)(unsafe.Add(a, uint32(b))) = Uv
		lm = Uv
		jp = oT<<18 | dj<<24&50331648 | Uu<<12 | Ut<<6 | Us
		goto cf
	}
	aJa = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+5)))
	Uw = 6
	Ux = bi + Uw
	*(*int32)(unsafe.Add(a, uint32(b))) = Ux
	lm = Ux
	jp = oT<<24 | dj<<30&1073741824 | Uu<<18 | Ut<<12 | Us<<(uint(Uw)%32) | aJa&63
	goto cf
eA:
	if ch == di {
		h = a2
		goto d
	}
	if a2 != 0 {
		goto xM
	}
	Vf = 0
	af = Z
	ag = oU
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = Vf
	aj = Vf
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
bb:
	C = ju
	D = l
	E = p
	F = q
	G = s
	H = a2
	goto c
ag:
	L = l
	N = a2
	goto e
ia:
	U5 = 0
xN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	U6 = U5 + 1
	if uint32(ch) < uint32(U6) {
		goto eA
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cj) < uint32(aJQ) {
		goto xO
	}
	o0 = 0
	U7 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if U7 == o0 {
		ju = o0
		goto bb
	}
	aJR = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aJR) < uint32(cj) {
		goto xP
	}
	aJS = *(*int32)(unsafe.Add(a, uint32(o)))
	if aJS == 0 {
		ju = o0
		goto bb
	}
xP:
	U8 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U8
	if U7 == U8 {
		C = o0
		D = l
		E = p
		F = q
		G = s
		H = a2
		goto c
	}
	goto b
h8:
	if t != 0 {
		goto xQ
	}
	UC = 0
xR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	UD = UC + 1
	if uint32(ch) < uint32(UD) {
		goto fF
	}
	oW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJj = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(oW) < uint32(aJj) {
		goto xS
	}
	oX = 0
	UE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if UE == oX {
		ju = oX
		goto bb
	}
	aJk = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aJk) < uint32(oW) {
		goto xT
	}
	aJl = *(*int32)(unsafe.Add(a, uint32(o)))
	if aJl == 0 {
		ju = oX
		goto bb
	}
xT:
	UF = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = UF
	if UE == UF {
		C = oX
		D = l
		E = p
		F = q
		G = s
		H = a2
		goto c
	}
	goto b
ez:
	aJe = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aJf = int32(*(*uint8)(unsafe.Add(a, uint32(aJe+cJ))))
	jq = aJf
	goto h9
ic:
	UA = int32(*(*uint8)(unsafe.Add(a, uint32(oV))))
	if cJ == UA {
		goto ag
	}
	if jq == UA {
		goto ag
	}
	UB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oV + UB
	vU = vU + UB
	goto ib
fF:
	if ch == di {
		h = a2
		goto d
	}
	if a2 != 0 {
		goto xU
	}
	UQ = 0
	af = aa
	ag = oU
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = UQ
	aj = UQ
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
fG:
	C = 0
	D = l
	E = p
	F = q
	G = s
	H = a2
	goto c
xQ:
	UG = 0
xV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	UH = UG + 1
	if uint32(ch) < uint32(UH) {
		goto fF
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJn = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ci) < uint32(aJn) {
		goto xW
	}
	oY = 0
	UI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if UI == oY {
		ju = oY
		goto bb
	}
	aJo = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aJo) < uint32(ci) {
		goto xX
	}
	aJp = *(*int32)(unsafe.Add(a, uint32(o)))
	if aJp == 0 {
		ju = oY
		goto bb
	}
xX:
	UJ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = UJ
	if UI == UJ {
		C = oY
		D = l
		E = p
		F = q
		G = s
		H = a2
		goto c
	}
	goto b
xS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oW + 1
	aJm = int32(*(*uint8)(unsafe.Add(a, uint32(oW))))
	if cJ != aJm {
		UC = UD
		goto xR
	}
	goto fG
xW:
	UK = ci + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UK
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if uint32(ft) < 192 {
		jr = ft
		goto bZ
	}
	if ft&32 != 0 {
		goto xY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci + 2
	aJq = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	jr = ft<<6&1984 | aJq&63
bZ:
	if cJ != jr {
		UG = UH
		goto xV
	}
	goto fG
xY:
	aJr = int32(*(*uint8)(unsafe.Add(a, uint32(UK))))
	oZ = aJr & 63
	if ft&16 == 0 {
		aJs = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci + 3
		jr = oZ<<6 | ft<<12&61440 | aJs&63
		goto bZ
	}
	if ft&8 == 0 {
		aJt = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+3)))
		aJu = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci + 4
		UL = 63
		jr = oZ<<12 | ft<<18&1835008 | aJu&UL<<6 | aJt&UL
		goto bZ
	}
	aJv = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+4)))
	vV = 63
	UM = aJv & vV
	aJw = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+3)))
	UN = aJw & vV
	aJx = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
	UO = aJx & vV
	if ft&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci + 5
		jr = oZ<<18 | ft<<24&50331648 | UO<<12 | UN<<6 | UM
		goto bZ
	}
	aJy = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+5)))
	UP = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci + UP
	jr = oZ<<24 | ft<<30&1073741824 | UO<<18 | UN<<12 | UM<<(uint(UP)%32) | aJy&63
	goto bZ
xU:
	vW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = vW
	if t == 0 {
		goto xZ
	}
	vX = ch
	dk = vW
x0:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(di) <= uint32(vX) {
		goto cV
	}
	aJz = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dk) < uint32(aJz) {
		goto x1
	}
	UR = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if UR == 0 {
		goto cV
	}
	aJA = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aJA) < uint32(dk) {
		goto x2
	}
	aJB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aJB == 0 {
		goto cV
	}
x2:
	US = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = US
	if UR != US {
		goto b
	}
cV:
	U4 = 2
	if a2 == U4 {
		h = U4
		goto d
	}
	aJP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeh = aJP
	aei = l
	mg = b
	yF = p
	yG = q
	aej = s
	yH = a2
	yI = I
	yJ = J
	goto d0
xZ:
	vZ = ch
	lo = vW
x3:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(di) <= uint32(vZ) {
		goto cW
	}
	aJK = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(lo) < uint32(aJK) {
		goto x4
	}
	UZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if UZ == 0 {
		goto cW
	}
	aJL = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aJL) < uint32(lo) {
		goto x5
	}
	aJM = *(*int32)(unsafe.Add(a, uint32(o)))
	if aJM == 0 {
		goto cW
	}
x5:
	U0 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U0
	if UZ != U0 {
		goto b
	}
cW:
	U3 = 2
	if a2 == U3 {
		h = U3
		goto d
	}
	aJO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aee = aJO
	aef = l
	mf = b
	yA = p
	yB = q
	aeg = s
	yC = a2
	yD = I
	yE = J
	goto d1
x1:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if uint32(fu) < 192 {
		js = fu
		jt = 1
		goto b0
	}
	aJC = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+1)))
	ln = aJC & 63
	if fu&32 != 0 {
		goto x6
	}
	js = fu<<6&1984 | ln
	jt = 2
b0:
	if cJ == js {
		goto cV
	}
	UY = dk + jt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UY
	vX = vX + 1
	dk = UY
	goto x0
x6:
	if fu&16 == 0 {
		aJD = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+2)))
		js = ln<<6 | fu<<12&61440 | aJD&63
		jt = 3
		goto b0
	}
	if fu&8 == 0 {
		aJE = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+2)))
		UT = 63
		aJF = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+3)))
		js = ln<<12 | fu<<18&1835008 | aJE&UT<<6 | aJF&UT
		jt = 4
		goto b0
	}
	aJG = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+4)))
	vY = 63
	UU = aJG & vY
	aJH = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+3)))
	UV = aJH & vY
	aJI = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+2)))
	UW = aJI & vY
	if fu&4 == 0 {
		js = ln<<18 | fu<<24&50331648 | UW<<12 | UV<<6 | UU
		jt = 5
		goto b0
	}
	UX = 6
	aJJ = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+5)))
	js = ln<<24 | fu<<30&1073741824 | UW<<18 | UV<<12 | UU<<(uint(UX)%32) | aJJ&63
	jt = UX
	goto b0
x4:
	aJN = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	if cJ == aJN {
		goto cW
	}
	U1 = 1
	U2 = lo + U1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U2
	vZ = vZ + U1
	lo = U2
	goto x3
xO:
	U9 = cj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U9
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if uint32(fv) < 192 {
		ie = fv
		goto b1
	}
	if fv&32 != 0 {
		goto x7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj + 2
	aJT = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+1)))
	ie = fv<<6&1984 | aJT&63
b1:
	if cJ == ie {
		goto ag
	}
	if jq != ie {
		U5 = U6
		goto xN
	}
	goto ag
x7:
	aJU = int32(*(*uint8)(unsafe.Add(a, uint32(U9))))
	o1 = aJU & 63
	if fv&16 == 0 {
		aJV = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj + 3
		ie = o1<<6 | fv<<12&61440 | aJV&63
		goto b1
	}
	if fv&8 == 0 {
		aJW = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+3)))
		aJX = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj + 4
		Va = 63
		ie = o1<<12 | fv<<18&1835008 | aJX&Va<<6 | aJW&Va
		goto b1
	}
	aJY = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+4)))
	v0 = 63
	Vb = aJY & v0
	aJZ = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+3)))
	Vc = aJZ & v0
	aJ0 = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+2)))
	Vd = aJ0 & v0
	if fv&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj + 5
		ie = o1<<18 | fv<<24&50331648 | Vd<<12 | Vc<<6 | Vb
		goto b1
	}
	aJ1 = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+5)))
	Ve = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj + Ve
	ie = o1<<24 | fv<<30&1073741824 | Vd<<18 | Vc<<12 | Vb<<(uint(Ve)%32) | aJ1&63
	goto b1
xM:
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v1
	if t == 0 {
		goto x8
	}
	v2 = ch
	dl = v1
x9:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(di) <= uint32(v2) {
		goto b2
	}
	aJ2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dl) < uint32(aJ2) {
		goto ya
	}
	Vg = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Vg == 0 {
		goto b2
	}
	aJ3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aJ3) < uint32(dl) {
		goto yb
	}
	aJ4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aJ4 == 0 {
		goto b2
	}
yb:
	Vh = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Vh
	if Vg != Vh {
		goto b
	}
b2:
	Vu = 2
	if a2 == Vu {
		h = Vu
		goto d
	}
	aKh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aen = aKh
	aeo = l
	mi = b
	yP = p
	yQ = q
	aep = s
	yR = a2
	yS = I
	yT = J
	goto dY
x8:
	v4 = ch
	lq = v1
yc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(di) <= uint32(v4) {
		goto b3
	}
	aKd = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(lq) < uint32(aKd) {
		goto yd
	}
	Vo = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Vo == 0 {
		goto b3
	}
	aKe = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aKe) < uint32(lq) {
		goto ye
	}
	aKf = *(*int32)(unsafe.Add(a, uint32(o)))
	if aKf == 0 {
		goto b3
	}
ye:
	Vp = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Vp
	if Vo != Vp {
		goto b
	}
b3:
	Vt = 2
	if a2 == Vt {
		h = Vt
		goto d
	}
	aKg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aek = aKg
	ael = l
	mh = b
	yK = p
	yL = q
	aem = s
	yM = a2
	yN = I
	yO = J
	goto dZ
ya:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if uint32(fw) < 192 {
		jv = 1
		ig = fw
		goto b4
	}
	aJ5 = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+1)))
	lp = aJ5 & 63
	if fw&32 != 0 {
		goto yf
	}
	jv = 2
	ig = fw<<6&1984 | lp
b4:
	if cJ == ig {
		goto b2
	}
	if jq == ig {
		goto b2
	}
	Vn = dl + jv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Vn
	v2 = v2 + 1
	dl = Vn
	goto x9
yf:
	if fw&16 == 0 {
		aJ6 = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+2)))
		jv = 3
		ig = lp<<6 | fw<<12&61440 | aJ6&63
		goto b4
	}
	if fw&8 == 0 {
		aJ7 = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+2)))
		Vi = 63
		aJ8 = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+3)))
		jv = 4
		ig = lp<<12 | fw<<18&1835008 | aJ7&Vi<<6 | aJ8&Vi
		goto b4
	}
	aJ9 = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+4)))
	v3 = 63
	Vj = aJ9 & v3
	aKa = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+3)))
	Vk = aKa & v3
	aKb = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+2)))
	Vl = aKb & v3
	if fw&4 == 0 {
		jv = 5
		ig = lp<<18 | fw<<24&50331648 | Vl<<12 | Vk<<6 | Vj
		goto b4
	}
	Vm = 6
	aKc = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+5)))
	jv = Vm
	ig = lp<<24 | fw<<30&1073741824 | Vl<<18 | Vk<<12 | Vj<<(uint(Vm)%32) | aKc&63
	goto b4
yd:
	Vq = int32(*(*uint8)(unsafe.Add(a, uint32(lq))))
	if cJ == Vq {
		goto b3
	}
	if jq == Vq {
		goto b3
	}
	Vr = 1
	Vs = lq + Vr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Vs
	v4 = v4 + Vr
	lq = Vs
	goto yc
cX:
	L = l
	N = ba
	goto e
h0:
	if U != 131072 {
		goto fH
	}
	if uint32(fx) < 128 {
		goto fH
	}
	aKs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(fx)>>6)&2)+uint32(_consts[0]))))
	aKt = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aKs<<8+fx&127<<1))))
	aKu = *(*int32)(unsafe.Add(a, uint32(aKt*12)+uint32(_consts[4])))
	o4 = aKu + fx
yg:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o4
	v7 = 1
yh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(cK) < uint32(v7) {
		goto yi
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aKx = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(o5) < uint32(aKx) {
		goto yj
	}
	VI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if VI == 0 {
		goto cX
	}
	aKy = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aKy) < uint32(o5) {
		goto yk
	}
	aKz = *(*int32)(unsafe.Add(a, uint32(o)))
	if aKz == 0 {
		goto cX
	}
yk:
	VJ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = VJ
	if VI == VJ {
		C = 0
		D = l
		E = p
		F = q
		G = s
		H = ba
		goto c
	}
	goto b
h2:
	if cK == eW {
		h = ba
		goto d
	}
	if ba != 0 {
		goto yl
	}
	VB = 0
	af = 27
	ag = v5
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = VB
	aj = VB
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o2 + 1
	aKm = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	if fx == aKm {
		Vx = Vy
		goto h1
	}
	goto cX
yl:
	VC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = VC
	lr = VC
	v6 = cK
ym:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(eW) <= uint32(v6) {
		goto cY
	}
	aKn = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(lr) < uint32(aKn) {
		goto yn
	}
	VD = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if VD == 0 {
		goto cY
	}
	aKo = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aKo) < uint32(lr) {
		goto yo
	}
	aKp = *(*int32)(unsafe.Add(a, uint32(o)))
	if aKp == 0 {
		goto cY
	}
yo:
	VE = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = VE
	if VD != VE {
		goto b
	}
cY:
	VH = 2
	if ba == VH {
		h = VH
		goto d
	}
	aKr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeq = aKr
	aer = l
	mj = b
	yU = p
	yV = q
	aes = s
	yW = ba
	yX = I
	yY = J
	goto dX
yn:
	aKq = int32(*(*uint8)(unsafe.Add(a, uint32(lr))))
	if fx != aKq {
		goto cY
	}
	VF = 1
	VG = lr + VF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VG
	lr = VG
	v6 = v6 + VF
	goto ym
fH:
	aKv = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aKw = int32(*(*uint8)(unsafe.Add(a, uint32(aKv+fx))))
	o4 = aKw
	goto yg
yi:
	if cK == eW {
		h = ba
		goto d
	}
	if ba != 0 {
		goto yp
	}
	VM = 0
	af = 25
	ag = v5
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = VM
	aj = VM
	X = b
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = p
	ay = q
	az = I
	aA = J
	goto h
yj:
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(o5))))
	if fx == VK {
		goto yq
	}
	if o4 != VK {
		goto cX
	}
yq:
	VL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o5 + VL
	v7 = v7 + VL
	goto yh
yp:
	VN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = VN
	ls = VN
	v8 = cK
yr:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(eW) <= uint32(v8) {
		goto cZ
	}
	aKA = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ls) < uint32(aKA) {
		goto ys
	}
	VO = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if VO == 0 {
		goto cZ
	}
	aKB = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aKB) < uint32(ls) {
		goto yt
	}
	aKC = *(*int32)(unsafe.Add(a, uint32(o)))
	if aKC == 0 {
		goto cZ
	}
yt:
	VP = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = VP
	if VO != VP {
		goto b
	}
cZ:
	VT = 2
	if ba == VT {
		h = VT
		goto d
	}
	aKD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aet = aKD
	aeu = l
	mk = b
	yZ = p
	y0 = q
	aev = s
	y1 = ba
	y2 = I
	y3 = J
	goto dW
ys:
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(ls))))
	if fx == VQ {
		goto yu
	}
	if o4 != VQ {
		goto cZ
	}
yu:
	VR = 1
	VS = ls + VR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VS
	ls = VS
	v8 = v8 + VR
	goto yr
yv:
	gi = 2
	gj = c
	wc = abx
	lu = gi
	ck = gj
	y = wc
	goto ce
yw:
	gi = 1
	wa = w
	gj = c
	wd = aby
	lu = gi
	aY = wa
	ck = gj
	z = wd
	goto ce
c0:
	gi = 0
	gj = pV
	wb = pW
	lu = gi
	ck = gj
	w = wb
	goto ce
yx:
	aUv = int32(*(*uint8)(unsafe.Add(a, uint32(w3))))
	hv = aUv
	iA = w3
	goto Z
a:
	v9 = f
	gi = 3
	gj = g
	u = v9
	lu = gi
	ck = gj
	goto ce
hX:
	aKF = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if uint32(y) < uint32(aKF) {
		pV = ck
		pW = w
		goto c0
	}
	aKG = *(*int32)(unsafe.Add(a, uint32(ck)))
	af = 21
	ag = aKG
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = w
	X = ck
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
hW:
	aKE = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if uint32(aKE) <= uint32(z) {
		goto hw
	}
	pV = ck
	pW = aY
	goto c0
hV:
	f = 0
	g = ck
	goto a
hZ:
	aKJ = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	VV = *(*int32)(unsafe.Add(a, uint32(e)+152))
	aKK = *(*int32)(unsafe.Add(a, uint32(VV)+60))
	*(*int32)(unsafe.Add(a, uint32(VV)+60)) = aKK | 2
	c = ck - aKJ
	we = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	switch we + -1 {
	case 0:
		goto yy
	case 1:
		goto yz
	case 2:
		goto yA
	case 3:
		goto yB
	case 4:
		goto yC
	case 5:
		goto yD
	case 6:
		goto yE
	case 7:
		goto yF
	case 8:
		goto yG
	case 9:
		goto yH
	case 10:
		goto yI
	case 11:
		goto yJ
	case 12:
		goto yK
	case 13:
		goto yL
	case 14:
		goto yM
	case 15:
		goto yN
	case 16:
		goto yO
	case 17:
		goto yP
	case 18:
		goto yQ
	case 19:
		goto yR
	case 20:
		goto yS
	case 21:
		goto yT
	case 22:
		goto yU
	case 23:
		goto yV
	case 24:
		goto yW
	case 25:
		goto yX
	case 26:
		goto yY
	case 27:
		goto yZ
	case 28:
		goto y0
	case 29:
		goto y1
	case 30:
		goto y2
	case 31:
		goto y3
	case 32:
		goto y4
	case 33:
		goto y5
	case 34:
		f = u
		g = c
		goto a
	case 35:
		goto y6
	case 36:
		goto y7
	default:
	}
	switch we + -200 {
	case 0:
		goto y8
	case 1:
		goto y9
	case 2:
		goto za
	case 3:
		goto zb
	case 4:
		goto zc
	case 5:
		goto zd
	case 6:
		goto ze
	case 7:
		goto zf
	case 8:
		goto zg
	case 9:
		goto zh
	case 10:
		goto zi
	case 11:
		goto zj
	case 12:
		goto zk
	case 13:
		goto zl
	case 14:
		goto zm
	case 15:
		goto zn
	case 16:
		goto zo
	case 17:
		goto zp
	case 18:
		goto zq
	case 19:
		goto zr
	case 20:
		goto zs
	case 21:
		goto zt
	case 22:
		goto zu
	case 23:
		goto zv
	case 24:
		goto zw
	case 25:
		goto zx
	default:
	}
	switch we + -100 {
	case 0:
		goto zy
	case 1:
		goto zz
	default:
		a8 = -44
		a9 = A
		goto r
	}
zA:
	abE = 6
	aUq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cv)>>(uint(abE)%32))&33554430)+uint32(_consts[0]))))
	aUr = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aUq<<8+cv&127<<1))))
	aUs = int32(*(*uint8)(unsafe.Add(a, uint32(aUr*12)+uint32(_consts[14]))))
	aUt = *(*int32)(unsafe.Add(a, uint32(aUs<<2)+uint32(_consts[15])))
	aUu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(aUt == abE)^base.B2i32(aUu != 15) == 0 {
		goto ee
	}
	f = jB
	g = c
	goto a
H:
	aUp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aUp == 15 {
		f = jB
		g = c
		goto a
	}
	goto ee
fI:
	abD = cv + -8232
	if 7 < uint32(abD) {
		goto zB
	}
	if int32(1)<<(uint(abD)%32)&131 != 0 {
		goto H
	}
zB:
	if cv == 133 {
		goto H
	}
	if cv == 160 {
		goto H
	}
	if cv == 5760 {
		goto H
	}
	if cv == 6158 {
		goto H
	}
	if cv == 12288 {
		goto H
	}
	if cv != 8287 {
		goto zA
	}
	goto H
zC:
	if int32(1)<<(uint(YO)%32)&8388639 != 0 {
		goto H
	}
	goto fI
y6:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aUo = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aUo
	f = -997
	g = c
	goto a
y3:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aUn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	abC = aUn + -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = abC
	aee = abC
	aef = aY
	mf = c
	yA = x
	yB = v
	aeg = aX
	yC = w
	yD = y
	yE = z
	goto d1
y1:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aUm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	abB = aUm + -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = abB
	aek = abB
	ael = aY
	mh = c
	yK = x
	yL = v
	aem = aX
	yM = w
	yN = y
	yO = z
	goto dZ
yZ:
	aUl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	abA = aUl + -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = abA
	if u == 0 {
		aeq = abA
		aer = aY
		mj = c
		yU = x
		yV = v
		aes = aX
		yW = w
		yX = y
		yY = z
		goto dX
	}
	f = u
	g = c
	goto a
yX:
	aUk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	abz = aUk + -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = abz
	if u == 0 {
		aet = abz
		aeu = aY
		mk = c
		yZ = x
		y0 = v
		aev = aX
		y1 = w
		y2 = y
		y3 = z
		goto dW
	}
	f = u
	g = c
	goto a
yV:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aUj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aby = aUj + -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aby
	goto yw
yS:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aUh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aUi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	abx = aUh - aUi
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = abx
	goto yv
fJ:
	f = -993
	g = c
	goto a
yP:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aUf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = aUf
	aUg = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aUg
	goto fJ
yO:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aUd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = aUd + 2
	aUe = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aUe
	f = -994
	g = c
	goto a
yN:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aUb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = aUb
	aUc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aUc
	f = -995
	g = c
	goto a
yM:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aUa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aUa
	f = -996
	g = c
	goto a
yL:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aT9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aT9
	f = -996
	g = c
	goto a
yK:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aT8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aT8
	f = -997
	g = c
	goto a
yH:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aT7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT7 + 1
	l = aY
	b = c
	p = x
	q = v
	s = aX
	h = w
	I = y
	J = z
	goto d
yG:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aT6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	goto hD
yF:
	if u != -993 {
		goto zD
	}
	aTX = *(*int32)(unsafe.Add(a, uint32(e)+112))
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	aTY = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+1)))
	xq = aTY << 8
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+2)))
	abv = jK + xq + xr
	if uint32(abv) <= uint32(aTX) {
		f = -993
		g = c
		goto a
	}
	aTZ = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	if aTZ == 120 {
		xt = xq
		xu = jK
		xv = xr
		goto fK
	}
	aT0 = int32(*(*uint8)(unsafe.Add(a, uint32(abv))))
	if aT0 != 120 {
		f = -993
		g = c
		goto a
	}
	xt = xq
	xu = jK
	xv = xr
fK:
	ma = xu + xt + xv
	*(*int32)(unsafe.Add(a, uint32(c))) = ma
	aT3 = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	if aT3 == 120 {
		p7 = ma
		jR = c
		xT = x
		xU = v
		xV = w
		xW = y
		xX = z
		goto dd
	}
	aT4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aT4 != 0 {
		xS = ma
		goto de
	}
	abw = 0
	aT5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aT5 == abw {
		f = abw
		g = c
		goto a
	}
	xS = ma
	goto de
yD:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	xp = *(*int32)(unsafe.Add(a, uint32(c)))
	aTV = int32(*(*uint8)(unsafe.Add(a, uint32(xp)+1)))
	aTW = int32(*(*uint8)(unsafe.Add(a, uint32(xp)+2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = xp - (aTV<<8 | aTW)
	l = aY
	b = c
	p = x
	q = v
	s = aX
	h = w
	I = y
	J = z
	goto d
yC:
	switch u + 999 {
	case 0:
		goto hS
	case 1, 5:
		f = u
		g = c
		goto a
	case 2, 3, 4:
		goto hU
	case 6:
		goto ew
	default:
	}
	switch u {
	case 0:
		goto ew
	case 1:
		goto ev
	default:
		f = u
		g = c
		goto a
	}
yB:
	switch u + 999 {
	case 0:
		pV = c
		pW = w
		goto c0
	case 1, 5:
		f = u
		g = c
		goto a
	case 2, 3, 4:
		goto hO
	case 6:
		goto es
	default:
	}
	switch u {
	case 0:
		goto es
	case 1:
		pV = c
		pW = w
		goto c0
	default:
		f = u
		g = c
		goto a
	}
yA:
	if u == -993 {
		goto zE
	}
	if u != 0 {
		goto zF
	}
zE:
	xn = *(*int32)(unsafe.Add(a, uint32(c)))
	aTR = int32(*(*uint8)(unsafe.Add(a, uint32(xn)+1)))
	aTS = int32(*(*uint8)(unsafe.Add(a, uint32(xn)+2)))
	xo = xn + aTR<<8 + aTS
	*(*int32)(unsafe.Add(a, uint32(c))) = xo
	abu = 120
	aTT = int32(*(*uint8)(unsafe.Add(a, uint32(xo))))
	if aTT != abu {
		f = 0
		g = c
		goto a
	}
	aTU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aca = abu
	acb = aTU
	acc = c
	acd = x
	ace = v
	acf = w
	acg = xo
	ach = y
	aci = z
	goto ep
yz:
	if u != -993 {
		goto zG
	}
	aTK = *(*int32)(unsafe.Add(a, uint32(e)+112))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aTL = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+1)))
	xg = aTL << 8
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+2)))
	abt = jJ + xg + xh
	if uint32(abt) <= uint32(aTK) {
		f = -993
		g = c
		goto a
	}
	aTM = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	if aTM == 120 {
		xj = xg
		xk = jJ
		xl = xh
		goto fL
	}
	aTN = int32(*(*uint8)(unsafe.Add(a, uint32(abt))))
	if aTN != 120 {
		f = -993
		g = c
		goto a
	}
	xj = xg
	xk = jJ
	xl = xh
fL:
	xm = xk + xj + xl
	*(*int32)(unsafe.Add(a, uint32(c))) = xm
	aTQ = int32(*(*uint8)(unsafe.Add(a, uint32(xm))))
	if aTQ == 120 {
		goto hJ
	}
	f = 0
	g = c
	goto a
yy:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	abs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = abs
	acz = aY
	mc = c
	xN = x
	xO = v
	acA = aX
	xP = w
	jQ = abs
	xQ = y
	xR = z
	goto em
yQ:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aMy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = aMy
	aMz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aMz
	goto fJ
yJ:
	if u != -994 {
		f = u
		g = c
		goto a
	}
	aMv = *(*int32)(unsafe.Add(a, uint32(c)))
	aMw = *(*int32)(unsafe.Add(a, uint32(e)+116))
	wj = aMv + 2
	wk = aMw
zH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(wj))))
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(wk))))
	if (wl|wm)&255 != 0 {
		goto zI
	}
	WX = 0
zJ:
	if WX != 0 {
		f = -994
		g = c
		goto a
	}
	aMx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = aMx
	f = -995
	g = c
	goto a
yE:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aMu = *(*int32)(unsafe.Add(a, uint32(c)))
	xw = aMu
	xx = aY
	pX = c
	xy = x
	xz = v
	xA = aX
	xB = w
	xC = y
	xD = z
	goto dg
y7:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	WQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = WQ + -1
	aMq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(WQ) <= uint32(aMq) {
		f = 0
		g = c
		goto a
	}
	aMr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	WR = aMr + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = WR
	if t == 0 {
		ip = c
		jL = x
		jM = v
		jN = w
		jO = y
		jP = z
		goto af
	}
	pk = WR
zK:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aMs = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aMs) <= uint32(pk) {
		ip = c
		jL = x
		jM = v
		jN = w
		jO = y
		jP = z
		goto af
	}
	aMt = int32(*(*int8)(unsafe.Add(a, uint32(pk))))
	if -65 < aMt {
		ip = c
		jL = x
		jM = v
		jN = w
		jO = y
		jP = z
		goto af
	}
	WS = pk + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = WS
	pk = WS
	goto zK
yI:
	pj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aMi = int32(*(*uint8)(unsafe.Add(a, uint32(pj)+1)))
	aMj = int32(*(*uint8)(unsafe.Add(a, uint32(pj)+2)))
	lC = pj + aMi<<8 + aMj
	if 5 <= uint32(u+997) {
		goto zL
	}
	aMk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aMl = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if aMk^aMl != 262144 {
		f = u
		g = c
		goto a
	}
	wi = 0
	if u != -993 {
		f = wi
		g = c
		goto a
	}
	aMm = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(lC) <= uint32(aMm) {
		f = wi
		g = c
		goto a
	}
	aMn = int32(*(*uint8)(unsafe.Add(a, uint32(pj))))
	if aMn == 120 {
		goto dI
	}
	aMo = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	if aMo == 120 {
		goto dI
	}
	f = wi
	g = c
	goto a
yT:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aL9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	WM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL9 == WM {
		f = 0
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = WM
	aMa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	WN = aMa + -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = WN
	aMb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	WO = WN
	wh = aMb
zM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(WO) <= uint32(wh) {
		xY = c
		acE = x
		acF = v
		acG = w
		acH = y
		acI = z
		goto el
	}
	aMc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aMd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = d - 1
	aMe = Fn5534(m, aMc, aMd, c, e, A+8)
	a = m.M
	d = m.StepsLeft
	aMf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aMg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aMf + aMg
	aMh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	WO = aMh
	wh = wh + 1
	goto zM
yR:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	WF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = WF + 1
	lB = 0
	aL1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aL1) <= uint32(WF) {
		f = lB
		g = c
		goto a
	}
	aL2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = d - 1
	WG = Fn5534(m, aL2, aL3, c, e, A+4)
	a = m.M
	d = m.StepsLeft
	if WG == 0 {
		goto zN
	}
	if WG < 1 {
		goto zO
	}
	WH = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = WH
	WJ = WH
zP:
	WK = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if WK == 0 {
		f = lB
		g = c
		goto a
	}
	aL5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aL5) < uint32(WJ) {
		goto zQ
	}
	aL6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aL6 == 0 {
		f = lB
		g = c
		goto a
	}
zQ:
	WL = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = WL
	if WK == WL {
		f = lB
		g = c
		goto a
	}
	goto q
y5:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	WE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	pi = WE + -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pi
	aLX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aLX != 17 {
		goto cc
	}
	aLY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(pi) <= uint32(aLY) {
		goto cc
	}
	aLZ = int32(*(*uint8)(unsafe.Add(a, uint32(pi))))
	if aLZ != 10 {
		goto cc
	}
	wg = WE + -2
	aL0 = int32(*(*uint8)(unsafe.Add(a, uint32(wg))))
	if aL0 != 13 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = wg
	x0 = wg
	x1 = aY
	jS = c
	qa = x
	qb = v
	x2 = aX
	qc = w
	qd = y
	qe = z
	goto dc
y4:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Wf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Wf + 1
	bj = 0
	aLk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aLk) <= uint32(Wf) {
		f = bj
		g = c
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ph = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bp) < uint32(ph) {
		goto zR
	}
	Wg = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Wg == 0 {
		f = bj
		g = c
		goto a
	}
	aLl = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aLl) < uint32(bp) {
		goto zS
	}
	aLm = *(*int32)(unsafe.Add(a, uint32(o)))
	if aLm == 0 {
		f = bj
		g = c
		goto a
	}
zS:
	Wh = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Wh
	if Wg != Wh {
		goto b
	}
	f = bj
	g = c
	goto a
yU:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Wa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Wa + 1
	ly = 0
	aLd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aLd) <= uint32(Wa) {
		f = ly
		g = c
		goto a
	}
	pg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aLe = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(pg) < uint32(aLe) {
		goto zT
	}
	Wb = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Wb == 0 {
		f = ly
		g = c
		goto a
	}
	aLf = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aLf) < uint32(pg) {
		goto zU
	}
	aLg = *(*int32)(unsafe.Add(a, uint32(o)))
	if aLg == 0 {
		f = ly
		g = c
		goto a
	}
zU:
	Wc = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Wc
	if Wb != Wc {
		goto b
	}
	f = ly
	g = c
	goto a
y2:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	V7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V7 + 1
	lx = 0
	aK6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aK6) <= uint32(V7) {
		f = lx
		g = c
		goto a
	}
	pf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aK7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(pf) < uint32(aK7) {
		goto zV
	}
	V8 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if V8 == 0 {
		f = lx
		g = c
		goto a
	}
	aK8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aK8) < uint32(pf) {
		goto zW
	}
	aK9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK9 == 0 {
		f = lx
		g = c
		goto a
	}
zW:
	V9 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = V9
	if V8 != V9 {
		goto b
	}
	f = lx
	g = c
	goto a
y0:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	V3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V3 + 1
	jw = 0
	aKZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aKZ) <= uint32(V3) {
		f = jw
		g = c
		goto a
	}
	pe = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aK0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(pe) < uint32(aK0) {
		goto zX
	}
	V4 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if V4 == 0 {
		f = jw
		g = c
		goto a
	}
	aK1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aK1) < uint32(pe) {
		goto zY
	}
	aK2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK2 == 0 {
		f = jw
		g = c
		goto a
	}
zY:
	V5 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = V5
	if V4 != V5 {
		goto b
	}
	f = jw
	g = c
	goto a
yY:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	V0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V0 + 1
	lw = 0
	aKS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aKS) <= uint32(V0) {
		f = lw
		g = c
		goto a
	}
	pd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aKT = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(pd) < uint32(aKT) {
		goto zZ
	}
	V1 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if V1 == 0 {
		f = lw
		g = c
		goto a
	}
	aKU = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aKU) < uint32(pd) {
		goto z0
	}
	aKV = *(*int32)(unsafe.Add(a, uint32(o)))
	if aKV == 0 {
		f = lw
		g = c
		goto a
	}
z0:
	V2 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = V2
	if V1 != V2 {
		goto b
	}
	f = lw
	g = c
	goto a
yW:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	VW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = VW + 1
	lv = 0
	aKL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aKL) <= uint32(VW) {
		f = lv
		g = c
		goto a
	}
	pc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aKM = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(pc) < uint32(aKM) {
		goto z1
	}
	VX = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if VX == 0 {
		f = lv
		g = c
		goto a
	}
	aKN = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aKN) < uint32(pc) {
		goto z2
	}
	aKO = *(*int32)(unsafe.Add(a, uint32(o)))
	if aKO == 0 {
		f = lv
		g = c
		goto a
	}
z2:
	VY = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = VY
	if VX != VY {
		goto b
	}
	f = lv
	g = c
	goto a
z1:
	aKP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	VZ = int32(*(*uint8)(unsafe.Add(a, uint32(pc))))
	if aKP == VZ {
		goto z3
	}
	aKQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aKQ != VZ {
		f = lv
		g = c
		goto a
	}
z3:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pc + 1
	aKR = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 25
	ag = aKR
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = w
	X = c
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
zZ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pd + 1
	aKW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aKX = int32(*(*uint8)(unsafe.Add(a, uint32(pd))))
	if aKW != aKX {
		f = lw
		g = c
		goto a
	}
	aKY = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 27
	ag = aKY
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = w
	X = c
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
zX:
	aK3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(pe))))
	if aK3 == V6 {
		f = jw
		g = c
		goto a
	}
	aK4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aK4 == V6 {
		f = jw
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pe + 1
	aK5 = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 29
	ag = aK5
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = w
	X = c
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
zV:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pf + 1
	aLa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aLb = int32(*(*uint8)(unsafe.Add(a, uint32(pf))))
	if aLa == aLb {
		f = lx
		g = c
		goto a
	}
	aLc = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 31
	ag = aLc
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = w
	X = c
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
zT:
	Wd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pg + Wd
	aLh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	We = int32(*(*uint8)(unsafe.Add(a, uint32(pg))))
	aLi = int32(*(*uint8)(unsafe.Add(a, uint32(aLh+int32(uint32(We)>>3)))))
	if int32(uint32(aLi)>>(uint(We&7)%32))&Wd == 0 {
		f = ly
		g = c
		goto a
	}
	aLj = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 23
	ag = aLj
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = w
	X = c
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
zR:
	Wi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Wi != 12 {
		lA = bp
		Wv = Wi
		goto z4
	}
	Wj = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if Wj == 0 {
		goto z5
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if B == 0 {
		f6 = eo
		goto bc
	}
	if uint32(eo) < 192 {
		f6 = eo
		goto bc
	}
	aLn = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	lz = aLn & 63
	if eo&32 != 0 {
		goto z6
	}
	f6 = eo<<6&1984 | lz
bc:
	if Wj != 2 {
		goto z7
	}
	Wo = 1
	switch f6 + -10 {
	case 0:
		hf = Wo
		goto X
	default:
		Wt = 0
	case 3:
		goto z8
	}
z9:
	Wu = Wt
Aa:
	if Wu != 0 {
		f = bj
		g = c
		goto a
	}
	aLx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aLy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lA = aLx
	Wv = aLy
z4:
	Ww = lA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Ww
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	switch Wv + -6 {
	case 0:
		goto Ab
	case 1:
		goto Ac
	case 2:
		goto Ad
	case 3:
		goto Ae
	case 4:
		goto Af
	case 5:
	case 6:
		Wz = bw
		WA = Ww
		goto fM
	case 7, 8:
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	default:
		a8 = -44
		a9 = A
		goto r
	case 11:
		goto Ag
	case 12:
		goto Ah
	case 13:
		goto Ai
	case 14:
		goto Aj
	case 15:
		goto Ak
	}
	aLV = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aLW = int32(*(*uint8)(unsafe.Add(a, uint32(aLV+bw))))
	if aLW&16 != 0 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Af:
	aLT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aLU = int32(*(*uint8)(unsafe.Add(a, uint32(aLT+bw))))
	if aLU&16 == 0 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Ae:
	aLR = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aLS = int32(*(*uint8)(unsafe.Add(a, uint32(aLR+bw))))
	if aLS&1 != 0 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Ad:
	aLP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aLQ = int32(*(*uint8)(unsafe.Add(a, uint32(aLP+bw))))
	if aLQ&1 == 0 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Ac:
	aLN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aLO = int32(*(*uint8)(unsafe.Add(a, uint32(aLN+bw))))
	if aLO&8 != 0 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Ab:
	aLL = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aLM = int32(*(*uint8)(unsafe.Add(a, uint32(aLL+bw))))
	if aLM&8 == 0 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Ak:
	if uint32(bw+-10) < 4 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	if bw == 133 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Aj:
	if uint32(bw+-10) < 4 {
		f = bj
		g = c
		goto a
	}
	if bw != 133 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Ai:
	if bw == 9 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	if bw == 32 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	if bw == 160 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Ah:
	if bw == 9 {
		f = bj
		g = c
		goto a
	}
	if bw == 32 {
		f = bj
		g = c
		goto a
	}
	if bw != 160 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
Ag:
	switch bw + -10 {
	case 0:
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	case 1, 2:
		goto Al
	case 3:
		goto Am
	default:
	}
	if bw != 133 {
		f = bj
		g = c
		goto a
	}
Al:
	aLK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+62)))
	if aLK != 2 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	f = bj
	g = c
	goto a
fM:
	WB = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if WB == 0 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	aLE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(WA) < uint32(aLE) {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	aLF = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if aLF != 0 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	aLG = *(*int32)(unsafe.Add(a, uint32(K)))
	if aLG != 2 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	aLH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if Wz&255 != aLH {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	WC = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = WC
	if WB != WC {
		goto b
	}
	a0 = c
	a3 = x
	a4 = v
	a5 = w
	a6 = y
	a7 = z
	goto p
z5:
	Wx = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(ph-Wx) < uint32(bp) {
		goto fN
	}
	aLz = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	aLA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aLz != aLA {
		goto fN
	}
	if Wx == 1 {
		f = bj
		g = c
		goto a
	}
	aLB = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	aLC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if aLB == aLC {
		f = bj
		g = c
		goto a
	}
fN:
	Wy = bp + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Wy
	aLD = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	Wz = aLD
	WA = Wy
	goto fM
z6:
	if eo&16 == 0 {
		aLo = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+2)))
		f6 = lz<<6 | eo<<12&61440 | aLo&63
		goto bc
	}
	if eo&8 == 0 {
		aLp = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+2)))
		Wk = 63
		aLq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+3)))
		f6 = lz<<12 | eo<<18&1835008 | aLp&Wk<<6 | aLq&Wk
		goto bc
	}
	aLr = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	wf = 63
	Wl = aLr & wf
	aLs = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+3)))
	Wm = aLs & wf
	aLt = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+2)))
	Wn = aLt & wf
	if eo&4 == 0 {
		f6 = lz<<18 | eo<<24&50331648 | Wn<<12 | Wm<<6 | Wl
		goto bc
	}
	aLu = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+5)))
	f6 = lz<<24 | eo<<30&1073741824 | Wn<<18 | Wm<<12 | Wl<<6 | aLu&63
	goto bc
X:
	*(*int32)(unsafe.Add(a, uint32(K))) = hf
	Wt = 1
	goto z9
z7:
	Wq = 1
	switch f6 + -10 {
	case 0, 1, 2:
		hf = Wq
		goto X
	case 3:
		goto An
	default:
	}
	if uint32(f6+-8232) < 2 {
		goto Ao
	}
	if f6 == 133 {
		goto Ap
	}
	Wu = 0
	goto Aa
z8:
	if uint32(ph+-1) <= uint32(bp) {
		hf = Wo
		goto X
	}
	aLv = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	if aLv == 10 {
		goto Aq
	}
	Wp = 1
Ar:
	hf = Wp
	goto X
Aq:
	Wp = 2
	goto Ar
Ao:
	hf = 3
	goto X
Ap:
	if B != 0 {
		goto As
	}
	Ws = 1
At:
	hf = Ws
	goto X
An:
	if uint32(ph+-1) <= uint32(bp) {
		hf = Wq
		goto X
	}
	aLw = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	if aLw == 10 {
		goto Au
	}
	Wr = 1
Av:
	hf = Wr
	goto X
Au:
	Wr = 2
	goto Av
As:
	Ws = 2
	goto At
Am:
	WD = lA + 1
	aLI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aLI) <= uint32(WD) {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	aLJ = int32(*(*uint8)(unsafe.Add(a, uint32(WD))))
	if aLJ != 10 {
		a0 = c
		a3 = x
		a4 = v
		a5 = w
		a6 = y
		a7 = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lA + 2
	a0 = c
	a3 = x
	a4 = v
	a5 = w
	a6 = y
	a7 = z
	goto p
zN:
	aL7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aL8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aL7 + aL8
	acJ = w
	xZ = c
	acK = x
	acL = v
	acM = y
	acN = z
	goto ek
zO:
	WI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aL4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(WI) < uint32(aL4) {
		f = lB
		g = c
		goto a
	}
	WJ = WI
	goto zP
dI:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lC
	WP = 120
	aMp = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	if aMp == WP {
		goto hK
	}
	f = 0
	g = c
	goto a
zL:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	goto dI
Aw:
	WV = 255
	if uint32(wm&WV) < uint32(wl&WV) {
		goto Ax
	}
	WW = -1
Ay:
	WX = WW
	goto zJ
zI:
	WT = 1
	WU = 255
	if wl&WU == wm&WU {
		wj = wj + WT
		wk = wk + WT
		goto zH
	}
	goto Aw
Ax:
	WW = 1
	goto Ay
zt:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aSA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l8 = aSA + -1
Az:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l8
	pK = l8 + -1
	aaJ = int32(*(*int8)(unsafe.Add(a, uint32(l8))))
	if aaJ < -64 {
		l8 = pK
		goto Az
	}
	aaK = l8 + 0
	aSB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aSB != 17 {
		goto cb
	}
	if aaJ != 10 {
		goto cb
	}
	aSC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aaK) <= uint32(aSC) {
		goto cb
	}
	aSD = int32(*(*uint8)(unsafe.Add(a, uint32(pK))))
	if aSD != 13 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pK
	x3 = pK
	x4 = aY
	jT = c
	qf = x
	qg = v
	x5 = aX
	qh = w
	qi = y
	qj = z
	goto db
zs:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aaE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w3 = aaE + -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w3
	if t == 0 {
		goto yx
	}
	eF = aaE + 4
AA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	in = eF + -5
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	if eG&192 != 128 {
		goto AB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eF + -6
	eF = eF + -1
	goto AA
zu:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aSq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w2 = aSq + -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w2
	if t == 0 {
		yc = w2
		yd = aY
		jV = c
		qp = x
		qq = v
		ye = aX
		qr = w
		qs = y
		qt = z
		goto c9
	}
	pJ = w2
AC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aSr = int32(*(*int8)(unsafe.Add(a, uint32(pJ))))
	if -65 < aSr {
		yc = pJ
		yd = aY
		jV = c
		qp = x
		qq = v
		ye = aX
		qr = w
		qs = y
		qt = z
		goto c9
	}
	aaD = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aaD
	pJ = aaD
	goto AC
zr:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aab + 1
	aW = 0
	aRE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aRE) <= uint32(aab) {
		f = aW
		g = c
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	pH = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bk) < uint32(pH) {
		goto AD
	}
	aac = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aac == 0 {
		f = aW
		g = c
		goto a
	}
	aRF = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aRF) < uint32(bk) {
		goto AE
	}
	aRG = *(*int32)(unsafe.Add(a, uint32(o)))
	if aRG == 0 {
		f = aW
		g = c
		goto a
	}
AE:
	aad = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aad
	if aac == aad {
		f = aW
		g = c
		goto a
	}
	goto b
zq:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	ZD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ZD + 1
	pD = 0
	aQV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aQV) <= uint32(ZD) {
		f = pD
		g = c
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQW = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cB) < uint32(aQW) {
		goto AF
	}
	ZE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ZE == 0 {
		f = pD
		g = c
		goto a
	}
	aQX = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aQX) < uint32(cB) {
		goto AG
	}
	aQY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aQY == 0 {
		f = pD
		g = c
		goto a
	}
AG:
	ZF = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ZF
	if ZE == ZF {
		f = pD
		g = c
		goto a
	}
	goto b
zv:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Zs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Zs + 1
	lX = 0
	aQD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aQD) <= uint32(Zs) {
		f = lX
		g = c
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cA) < uint32(aQE) {
		goto AH
	}
	Zt = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Zt == 0 {
		f = lX
		g = c
		goto a
	}
	aQF = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aQF) < uint32(cA) {
		goto AI
	}
	aQG = *(*int32)(unsafe.Add(a, uint32(o)))
	if aQG == 0 {
		f = lX
		g = c
		goto a
	}
AI:
	Zu = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Zu
	if Zt == Zu {
		f = lX
		g = c
		goto a
	}
	goto b
zw:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Zj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Zj + 1
	lW = 0
	aQl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aQl) <= uint32(Zj) {
		f = lW
		g = c
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQm = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cz) < uint32(aQm) {
		goto AJ
	}
	Zk = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Zk == 0 {
		f = lW
		g = c
		goto a
	}
	aQn = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aQn) < uint32(cz) {
		goto AK
	}
	aQo = *(*int32)(unsafe.Add(a, uint32(o)))
	if aQo == 0 {
		f = lW
		g = c
		goto a
	}
AK:
	Zl = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Zl
	if Zk == Zl {
		f = lW
		g = c
		goto a
	}
	goto b
zp:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Za = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Za + 1
	lT = 0
	aP7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aP7) <= uint32(Za) {
		f = lT
		g = c
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aP8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cy) < uint32(aP8) {
		goto AL
	}
	Zb = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Zb == 0 {
		f = lT
		g = c
		goto a
	}
	aP9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aP9) < uint32(cy) {
		goto AM
	}
	aQa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aQa == 0 {
		f = lT
		g = c
		goto a
	}
AM:
	Zc = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Zc
	if Zb == Zc {
		f = lT
		g = c
		goto a
	}
	goto b
zo:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Y0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y0 + 1
	jC = 0
	aPR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aPR) <= uint32(Y0) {
		f = jC
		g = c
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aPS = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cx) < uint32(aPS) {
		goto AN
	}
	Y1 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Y1 == 0 {
		f = jC
		g = c
		goto a
	}
	aPT = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aPT) < uint32(cx) {
		goto AO
	}
	aPU = *(*int32)(unsafe.Add(a, uint32(o)))
	if aPU == 0 {
		f = jC
		g = c
		goto a
	}
AO:
	Y2 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y2
	if Y1 == Y2 {
		f = jC
		g = c
		goto a
	}
	goto b
zn:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	YP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = YP + 1
	lS = 0
	aPA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aPA) <= uint32(YP) {
		f = lS
		g = c
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aPB = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cw) < uint32(aPB) {
		goto AP
	}
	YQ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if YQ == 0 {
		f = lS
		g = c
		goto a
	}
	aPC = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aPC) < uint32(cw) {
		goto AQ
	}
	aPD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aPD == 0 {
		f = lS
		g = c
		goto a
	}
AQ:
	YR = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = YR
	if YQ == YR {
		f = lS
		g = c
		goto a
	}
	goto b
zm:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	YF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = YF + 1
	jB = 0
	aPn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aPn) <= uint32(YF) {
		f = jB
		g = c
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aPo = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cu) < uint32(aPo) {
		goto AR
	}
	YG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if YG == 0 {
		f = jB
		g = c
		goto a
	}
	aPp = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aPp) < uint32(cu) {
		goto AS
	}
	aPq = *(*int32)(unsafe.Add(a, uint32(o)))
	if aPq == 0 {
		f = jB
		g = c
		goto a
	}
AS:
	YH = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = YH
	if YG == YH {
		f = jB
		g = c
		goto a
	}
	goto b
zl:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Yv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Yv + 1
	lR = 0
	aO5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aO5) <= uint32(Yv) {
		f = lR
		g = c
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aO6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ct) < uint32(aO6) {
		goto AT
	}
	Yw = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Yw == 0 {
		f = lR
		g = c
		goto a
	}
	aO7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aO7) < uint32(ct) {
		goto AU
	}
	aO8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aO8 == 0 {
		f = lR
		g = c
		goto a
	}
AU:
	Yx = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Yx
	if Yw == Yx {
		f = lR
		g = c
		goto a
	}
	goto b
zx:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Yj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Yj + 1
	lQ = 0
	aOM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aOM) <= uint32(Yj) {
		f = lQ
		g = c
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aON = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cs) < uint32(aON) {
		goto AV
	}
	Yk = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Yk == 0 {
		f = lQ
		g = c
		goto a
	}
	aOO = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aOO) < uint32(cs) {
		goto AW
	}
	aOP = *(*int32)(unsafe.Add(a, uint32(o)))
	if aOP == 0 {
		f = lQ
		g = c
		goto a
	}
AW:
	Yl = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Yl
	if Yk == Yl {
		f = lQ
		g = c
		goto a
	}
	goto b
zk:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Ya + 1
	lP = 0
	aOu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aOu) <= uint32(Ya) {
		f = lP
		g = c
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aOv = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cr) < uint32(aOv) {
		goto AX
	}
	Yb = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Yb == 0 {
		f = lP
		g = c
		goto a
	}
	aOw = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aOw) < uint32(cr) {
		goto AY
	}
	aOx = *(*int32)(unsafe.Add(a, uint32(o)))
	if aOx == 0 {
		f = lP
		g = c
		goto a
	}
AY:
	Yc = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Yc
	if Yb == Yc {
		f = lP
		g = c
		goto a
	}
	goto b
zj:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	X1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X1 + 1
	lO = 0
	aOc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aOc) <= uint32(X1) {
		f = lO
		g = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aOd = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cq) < uint32(aOd) {
		goto AZ
	}
	X2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if X2 == 0 {
		f = lO
		g = c
		goto a
	}
	aOe = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aOe) < uint32(cq) {
		goto A0
	}
	aOf = *(*int32)(unsafe.Add(a, uint32(o)))
	if aOf == 0 {
		f = lO
		g = c
		goto a
	}
A0:
	X3 = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = X3
	if X2 == X3 {
		f = lO
		g = c
		goto a
	}
	goto b
zi:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	XS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = XS + 1
	lN = 0
	aNT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aNT) <= uint32(XS) {
		f = lN
		g = c
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aNU = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cp) < uint32(aNU) {
		goto A1
	}
	XT = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if XT == 0 {
		f = lN
		g = c
		goto a
	}
	aNV = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aNV) < uint32(cp) {
		goto A2
	}
	aNW = *(*int32)(unsafe.Add(a, uint32(o)))
	if aNW == 0 {
		f = lN
		g = c
		goto a
	}
A2:
	XU = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = XU
	if XT == XU {
		f = lN
		g = c
		goto a
	}
	goto b
zh:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	XG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = XG + 1
	lM = 0
	aND = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aND) <= uint32(XG) {
		f = lM
		g = c
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aNE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(co) < uint32(aNE) {
		goto A3
	}
	XH = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if XH == 0 {
		f = lM
		g = c
		goto a
	}
	aNF = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aNF) < uint32(co) {
		goto A4
	}
	aNG = *(*int32)(unsafe.Add(a, uint32(o)))
	if aNG == 0 {
		f = lM
		g = c
		goto a
	}
A4:
	XI = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = XI
	if XH == XI {
		f = lM
		g = c
		goto a
	}
	goto b
zg:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	XC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = XC + 1
	lJ = 0
	aNy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aNy) <= uint32(XC) {
		f = lJ
		g = c
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aNz = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(lK) < uint32(aNz) {
		goto A5
	}
	XD = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if XD == 0 {
		f = lJ
		g = c
		goto a
	}
	aNA = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aNA) < uint32(lK) {
		goto A6
	}
	aNB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aNB == 0 {
		f = lJ
		g = c
		goto a
	}
A6:
	XE = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = XE
	if XD == XE {
		f = lJ
		g = c
		goto a
	}
	goto b
y9:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	wA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = wA + -1
	aNw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(wA) <= uint32(aNw) {
		f = 0
		g = c
		goto a
	}
	pp = wA + -2
A7:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aNx = int32(*(*int8)(unsafe.Add(a, uint32(pp+1))))
	if aNx <= -65 {
		goto A8
	}
	ad9 = w
	yz = c
	aea = x
	aeb = v
	aec = y
	aed = z
	goto d2
y8:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Xt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Xt + 1
	jz = 0
	aNf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aNf) <= uint32(Xt) {
		f = jz
		g = c
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aNg = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cn) < uint32(aNg) {
		goto A9
	}
	Xu = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Xu == 0 {
		f = jz
		g = c
		goto a
	}
	aNh = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aNh) < uint32(cn) {
		goto Ba
	}
	aNi = *(*int32)(unsafe.Add(a, uint32(o)))
	if aNi == 0 {
		f = jz
		g = c
		goto a
	}
Ba:
	Xv = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Xv
	if Xu == Xv {
		f = jz
		g = c
		goto a
	}
	goto b
zf:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aNd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lI = aNd + -1
Bb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lI
	aNe = int32(*(*int8)(unsafe.Add(a, uint32(lI))))
	if aNe < -64 {
		lI = lI + -1
		goto Bb
	}
	goto hA
ze:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Xk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Xk + 1
	lH = 0
	aMY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aMY) <= uint32(Xk) {
		f = lH
		g = c
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aMZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cm) < uint32(aMZ) {
		goto Bc
	}
	Xl = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Xl == 0 {
		f = lH
		g = c
		goto a
	}
	aM0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aM0) < uint32(cm) {
		goto Bd
	}
	aM1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if aM1 == 0 {
		f = lH
		g = c
		goto a
	}
Bd:
	Xm = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Xm
	if Xl == Xm {
		f = lH
		g = c
		goto a
	}
	goto b
zd:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aMW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lG = aMW + -1
Be:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lG
	aMX = int32(*(*int8)(unsafe.Add(a, uint32(lG))))
	if aMX < -64 {
		lG = lG + -1
		goto Be
	}
	goto hz
zc:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	Xb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Xb + 1
	jx = 0
	aMG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aMG) <= uint32(Xb) {
		f = jx
		g = c
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aMH = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cl) < uint32(aMH) {
		goto Bf
	}
	Xc = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Xc == 0 {
		f = jx
		g = c
		goto a
	}
	aMI = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aMI) < uint32(cl) {
		goto Bg
	}
	aMJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if aMJ == 0 {
		f = jx
		g = c
		goto a
	}
Bg:
	Xd = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Xd
	if Xc == Xd {
		f = jx
		g = c
		goto a
	}
	goto b
zb:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aME = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lF = aME + -1
Bh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lF
	aMF = int32(*(*int8)(unsafe.Add(a, uint32(lF))))
	if aMF < -64 {
		lF = lF + -1
		goto Bh
	}
	goto hy
za:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	WY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = WY + 1
	lD = 0
	aMA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aMA) <= uint32(WY) {
		f = lD
		g = c
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+56))
	wn = *(*int32)(unsafe.Add(a, uint32(i)))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(wn-pl) < uint32(ih) {
		goto Bi
	}
	aMB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wo = 0
	if pl == wo {
		wr = wo
		goto fO
	}
	wp = ih
	wq = aMB
	WZ = pl
Bj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	W0 = int32(*(*uint8)(unsafe.Add(a, uint32(wp))))
	W1 = int32(*(*uint8)(unsafe.Add(a, uint32(wq))))
	if W0 != W1 {
		goto Bk
	}
	W2 = 1
	W3 = WZ + -1
	if W3 != 0 {
		wp = wp + W2
		wq = wq + W2
		WZ = W3
		goto Bj
	}
	wr = wo
fO:
	if wr == 0 {
		aez = pl
		goto dU
	}
Bi:
	lE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if lE == 0 {
		goto fP
	}
	if uint32(wn-lE) < uint32(ih) {
		goto fP
	}
	ws = 0
	if lE == ws {
		wv = ws
		goto fQ
	}
	wt = ih
	wu = c + 50
	W4 = lE
Bl:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	W5 = int32(*(*uint8)(unsafe.Add(a, uint32(wt))))
	W6 = int32(*(*uint8)(unsafe.Add(a, uint32(wu))))
	if W5 != W6 {
		goto Bm
	}
	W7 = 1
	W8 = W4 + -1
	if W8 != 0 {
		wt = wt + W7
		wu = wu + W7
		W4 = W8
		goto Bl
	}
	wv = ws
fQ:
	if wv == 0 {
		aez = lE
		goto dU
	}
fP:
	if uint32(ih) < uint32(wn) {
		f = lD
		g = c
		goto a
	}
	W9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if W9 == 0 {
		f = lD
		g = c
		goto a
	}
	aMC = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aMC) < uint32(ih) {
		goto Bn
	}
	aMD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aMD == 0 {
		f = lD
		g = c
		goto a
	}
Bn:
	Xa = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Xa
	if W9 == Xa {
		f = lD
		g = c
		goto a
	}
	goto b
Bk:
	wr = W0 - W1
	goto fO
Bm:
	wv = W5 - W6
	goto fQ
Bf:
	Xe = cl + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Xe
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if uint32(fy) < 192 {
		ii = fy
		goto b5
	}
	if fy&32 != 0 {
		goto Bo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cl + 2
	aMK = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	ii = fy<<6&1984 | aMK&63
b5:
	aMT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aMT == ii {
		f = jx
		g = c
		goto a
	}
	aMU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aMU == ii {
		f = jx
		g = c
		goto a
	}
	aMV = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 204
	ag = aMV
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = w
	X = c
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
Bo:
	aML = int32(*(*uint8)(unsafe.Add(a, uint32(Xe))))
	pm = aML & 63
	if fy&16 == 0 {
		aMM = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cl + 3
		ii = pm<<6 | fy<<12&61440 | aMM&63
		goto b5
	}
	if fy&8 == 0 {
		aMN = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+3)))
		aMO = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cl + 4
		Xf = 63
		ii = pm<<12 | fy<<18&1835008 | aMO&Xf<<6 | aMN&Xf
		goto b5
	}
	aMP = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+4)))
	ww = 63
	Xg = aMP & ww
	aMQ = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+3)))
	Xh = aMQ & ww
	aMR = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+2)))
	Xi = aMR & ww
	if fy&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cl + 5
		ii = pm<<18 | fy<<24&50331648 | Xi<<12 | Xh<<6 | Xg
		goto b5
	}
	aMS = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+5)))
	Xj = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cl + Xj
	ii = pm<<24 | fy<<30&1073741824 | Xi<<18 | Xh<<12 | Xg<<(uint(Xj)%32) | aMS&63
	goto b5
Bc:
	Xn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Xn
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if uint32(fz) < 192 {
		jy = fz
		goto b6
	}
	if fz&32 != 0 {
		goto Bp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cm + 2
	aM2 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+1)))
	jy = fz<<6&1984 | aM2&63
b6:
	aNb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aNb == jy {
		f = lH
		g = c
		goto a
	}
	aNc = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 206
	ag = aNc
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = w
	X = c
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
Bp:
	aM3 = int32(*(*uint8)(unsafe.Add(a, uint32(Xn))))
	pn = aM3 & 63
	if fz&16 == 0 {
		aM4 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cm + 3
		jy = pn<<6 | fz<<12&61440 | aM4&63
		goto b6
	}
	if fz&8 == 0 {
		aM5 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+3)))
		aM6 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cm + 4
		Xo = 63
		jy = pn<<12 | fz<<18&1835008 | aM6&Xo<<6 | aM5&Xo
		goto b6
	}
	aM7 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+4)))
	wx = 63
	Xp = aM7 & wx
	aM8 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+3)))
	Xq = aM8 & wx
	aM9 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+2)))
	Xr = aM9 & wx
	if fz&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cm + 5
		jy = pn<<18 | fz<<24&50331648 | Xr<<12 | Xq<<6 | Xp
		goto b6
	}
	aNa = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+5)))
	Xs = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cm + Xs
	jy = pn<<24 | fz<<30&1073741824 | Xr<<18 | Xq<<12 | Xp<<(uint(Xs)%32) | aNa&63
	goto b6
A9:
	Xw = cn + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Xw
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if uint32(fA) < 192 {
		wz = fA
		goto fR
	}
	if fA&32 != 0 {
		goto Bq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cn + 2
	aNj = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+1)))
	jA = fA<<6&1984 | aNj&63
c1:
	if uint32(jA) < 256 {
		wz = jA
		goto fR
	}
	aNs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if aNs == 110 {
		f = jz
		g = c
		goto a
	}
Br:
	aNv = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 200
	ag = aNv
	ah = S
	R = ae
	P = O
	ac = e
	W = A
	ai = 0
	aj = w
	X = c
	ak = t
	al = B
	am = Z
	an = aa
	ao = ab
	ad = Q
	ap = K
	aq = j
	ar = o
	as = k
	at = i
	au = n
	Y = T
	av = U
	aw = V
	ax = x
	ay = v
	az = y
	aA = z
	goto h
fR:
	aNt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aNu = int32(*(*uint8)(unsafe.Add(a, uint32(aNt+int32(uint32(wz)>>3)))))
	if int32(uint32(aNu)>>(uint(wz&7)%32))&1 == 0 {
		f = jz
		g = c
		goto a
	}
	goto Br
Bq:
	aNk = int32(*(*uint8)(unsafe.Add(a, uint32(Xw))))
	po = aNk & 63
	if fA&16 == 0 {
		aNl = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cn + 3
		jA = po<<6 | fA<<12&61440 | aNl&63
		goto c1
	}
	if fA&8 == 0 {
		aNm = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+3)))
		aNn = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cn + 4
		Xx = 63
		jA = po<<12 | fA<<18&1835008 | aNn&Xx<<6 | aNm&Xx
		goto c1
	}
	aNo = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+4)))
	wy = 63
	Xy = aNo & wy
	aNp = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+3)))
	Xz = aNp & wy
	aNq = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+2)))
	XA = aNq & wy
	if fA&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cn + 5
		jA = po<<18 | fA<<24&50331648 | XA<<12 | Xz<<6 | Xy
		goto c1
	}
	aNr = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+5)))
	XB = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cn + XB
	jA = po<<24 | fA<<30&1073741824 | XA<<18 | Xz<<12 | Xy<<(uint(XB)%32) | aNr&63
	goto c1
A8:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pp
	pp = pp + -1
	goto A7
A5:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lK + 1
	if t == 0 {
		goto fS
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	if uint32(lL) < 192 {
		goto fS
	}
	if lL&32 != 0 {
		goto Bs
	}
	pq = 2
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lK + pq
fS:
	aNC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aNC == 15 {
		f = lJ
		g = c
		goto a
	}
	yw = c
	adU = x
	adV = v
	adW = w
	adX = y
	adY = z
	goto d6
Bs:
	if lL&16 == 0 {
		pq = 3
		goto dJ
	}
	if lL&8 == 0 {
		pq = 4
		goto dJ
	}
	if lL&4 != 0 {
		goto Bt
	}
	XF = 5
Bu:
	pq = XF
	goto dJ
Bt:
	XF = 6
	goto Bu
A3:
	XJ = 1
	XK = co + XJ
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = XK
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if t == 0 {
		hg = ep
		goto bd
	}
	if uint32(ep) < 192 {
		hg = ep
		goto bd
	}
	if ep&32 != 0 {
		goto Bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = co + 2
	aNH = int32(*(*uint8)(unsafe.Add(a, uint32(co)+1)))
	hg = ep<<6&1984 | aNH&63
bd:
	aNQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hg)>>6)&33554430)+uint32(_consts[0]))))
	aNR = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aNQ<<8+hg&127<<1))))
	XQ = int32(*(*uint8)(unsafe.Add(a, uint32(aNR*12)+uint32(_consts[14]))))
	switch XQ + -5 {
	case 0, 4:
		XR = XJ
		goto Bw
	default:
	}
	XR = base.B2i32(XQ == 8)
Bw:
	aNS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if XR == base.B2i32(aNS == 15) {
		f = lM
		g = c
		goto a
	}
	adP = w
	yv = c
	adQ = x
	adR = v
	adS = y
	adT = z
	goto d7
Bv:
	aNI = int32(*(*uint8)(unsafe.Add(a, uint32(XK))))
	pr = aNI & 63
	if ep&16 == 0 {
		aNJ = int32(*(*uint8)(unsafe.Add(a, uint32(co)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = co + 3
		hg = pr<<6 | ep<<12&61440 | aNJ&63
		goto bd
	}
	if ep&8 == 0 {
		aNK = int32(*(*uint8)(unsafe.Add(a, uint32(co)+3)))
		aNL = int32(*(*uint8)(unsafe.Add(a, uint32(co)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = co + 4
		XL = 63
		hg = pr<<12 | ep<<18&1835008 | aNL&XL<<6 | aNK&XL
		goto bd
	}
	aNM = int32(*(*uint8)(unsafe.Add(a, uint32(co)+4)))
	wB = 63
	XM = aNM & wB
	aNN = int32(*(*uint8)(unsafe.Add(a, uint32(co)+3)))
	XN = aNN & wB
	aNO = int32(*(*uint8)(unsafe.Add(a, uint32(co)+2)))
	XO = aNO & wB
	if ep&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = co + 5
		hg = pr<<18 | ep<<24&50331648 | XO<<12 | XN<<6 | XM
		goto bd
	}
	aNP = int32(*(*uint8)(unsafe.Add(a, uint32(co)+5)))
	XP = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = co + XP
	hg = pr<<24 | ep<<30&1073741824 | XO<<18 | XN<<12 | XM<<(uint(XP)%32) | aNP&63
	goto bd
A1:
	XV = cp + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = XV
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if t == 0 {
		hh = eq
		goto be
	}
	if uint32(eq) < 192 {
		hh = eq
		goto be
	}
	if eq&32 != 0 {
		goto Bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cp + 2
	aNX = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+1)))
	hh = eq<<6&1984 | aNX&63
be:
	aN6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hh)>>6)&33554430)+uint32(_consts[0]))))
	aN7 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aN6<<8+hh&127<<1))))
	aN8 = int32(*(*uint8)(unsafe.Add(a, uint32(aN7*12)+uint32(_consts[14]))))
	aN9 = *(*int32)(unsafe.Add(a, uint32(aN8<<2)+uint32(_consts[15])))
	aOa = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aOb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(aN9 == aOa)^base.B2i32(aOb != 15) != 0 {
		f = lN
		g = c
		goto a
	}
	adK = w
	yu = c
	adL = x
	adM = v
	adN = y
	adO = z
	goto d8
Bx:
	aNY = int32(*(*uint8)(unsafe.Add(a, uint32(XV))))
	ps = aNY & 63
	if eq&16 == 0 {
		aNZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cp + 3
		hh = ps<<6 | eq<<12&61440 | aNZ&63
		goto be
	}
	if eq&8 == 0 {
		aN0 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+3)))
		aN1 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cp + 4
		XW = 63
		hh = ps<<12 | eq<<18&1835008 | aN1&XW<<6 | aN0&XW
		goto be
	}
	aN2 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+4)))
	wC = 63
	XX = aN2 & wC
	aN3 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+3)))
	XY = aN3 & wC
	aN4 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+2)))
	XZ = aN4 & wC
	if eq&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cp + 5
		hh = ps<<18 | eq<<24&50331648 | XZ<<12 | XY<<6 | XX
		goto be
	}
	aN5 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+5)))
	X0 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cp + X0
	hh = ps<<24 | eq<<30&1073741824 | XZ<<18 | XY<<12 | XX<<(uint(X0)%32) | aN5&63
	goto be
AZ:
	X4 = cq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = X4
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if t == 0 {
		hi = er
		goto bf
	}
	if uint32(er) < 192 {
		hi = er
		goto bf
	}
	if er&32 != 0 {
		goto By
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cq + 2
	aOg = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+1)))
	hi = er<<6&1984 | aOg&63
bf:
	aOp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aOq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hi)>>6)&33554430)+uint32(_consts[0]))))
	aOr = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aOq<<8+hi&127<<1))))
	aOs = int32(*(*uint8)(unsafe.Add(a, uint32(aOr*12)+uint32(_consts[14]))))
	aOt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(aOp == aOs)^base.B2i32(aOt != 15) != 0 {
		f = lO
		g = c
		goto a
	}
	adF = w
	yt = c
	adG = x
	adH = v
	adI = y
	adJ = z
	goto d9
By:
	aOh = int32(*(*uint8)(unsafe.Add(a, uint32(X4))))
	pt = aOh & 63
	if er&16 == 0 {
		aOi = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cq + 3
		hi = pt<<6 | er<<12&61440 | aOi&63
		goto bf
	}
	if er&8 == 0 {
		aOj = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+3)))
		aOk = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cq + 4
		X5 = 63
		hi = pt<<12 | er<<18&1835008 | aOk&X5<<6 | aOj&X5
		goto bf
	}
	aOl = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	wD = 63
	X6 = aOl & wD
	aOm = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+3)))
	X7 = aOm & wD
	aOn = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+2)))
	X8 = aOn & wD
	if er&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cq + 5
		hi = pt<<18 | er<<24&50331648 | X8<<12 | X7<<6 | X6
		goto bf
	}
	aOo = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+5)))
	X9 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cq + X9
	hi = pt<<24 | er<<30&1073741824 | X8<<18 | X7<<12 | X6<<(uint(X9)%32) | aOo&63
	goto bf
AX:
	Yd = cr + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Yd
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if t == 0 {
		hj = es
		goto bg
	}
	if uint32(es) < 192 {
		hj = es
		goto bg
	}
	if es&32 != 0 {
		goto Bz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr + 2
	aOy = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+1)))
	hj = es<<6&1984 | aOy&63
bg:
	aOH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aOI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hj)>>6)&33554430)+uint32(_consts[0]))))
	aOJ = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aOI<<8+hj&127<<1))))
	aOK = int32(*(*uint8)(unsafe.Add(a, uint32(aOJ*12)+uint32(_consts[23]))))
	aOL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(aOH == aOK)^base.B2i32(aOL != 15) != 0 {
		f = lP
		g = c
		goto a
	}
	adA = w
	ys = c
	adB = x
	adC = v
	adD = y
	adE = z
	goto ea
Bz:
	aOz = int32(*(*uint8)(unsafe.Add(a, uint32(Yd))))
	pu = aOz & 63
	if es&16 == 0 {
		aOA = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr + 3
		hj = pu<<6 | es<<12&61440 | aOA&63
		goto bg
	}
	if es&8 == 0 {
		aOB = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+3)))
		aOC = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr + 4
		Ye = 63
		hj = pu<<12 | es<<18&1835008 | aOC&Ye<<6 | aOB&Ye
		goto bg
	}
	aOD = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+4)))
	wE = 63
	Yf = aOD & wE
	aOE = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+3)))
	Yg = aOE & wE
	aOF = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+2)))
	Yh = aOF & wE
	if es&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr + 5
		hj = pu<<18 | es<<24&50331648 | Yh<<12 | Yg<<6 | Yf
		goto bg
	}
	aOG = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+5)))
	Yi = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cr + Yi
	hj = pu<<24 | es<<30&1073741824 | Yh<<18 | Yg<<12 | Yf<<(uint(Yi)%32) | aOG&63
	goto bg
AV:
	Ym = 1
	Yn = cs + Ym
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Yn
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if t == 0 {
		hk = et
		goto bh
	}
	if uint32(et) < 192 {
		hk = et
		goto bh
	}
	if et&32 != 0 {
		goto BA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cs + 2
	aOQ = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+1)))
	hk = et<<6&1984 | aOQ&63
bh:
	wG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aOZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hk)>>6)&33554430)+uint32(_consts[0]))))
	aO0 = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aOZ<<8+hk&127<<1))))
	Yt = aO0 * 12
	aO1 = int32(*(*uint8)(unsafe.Add(a, uint32(Yt)+uint32(_consts[23]))))
	if wG == aO1 {
		Yu = Ym
		goto BB
	}
	aO2 = int32(*(*uint16)(unsafe.Add(a, uint32(Yt)+uint32(_consts[24]))))
	aO3 = *(*int32)(unsafe.Add(a, uint32(10189440+aO2&1023<<2+int32(uint32(wG)>>3)&536870908)))
	Yu = int32(uint32(aO3)>>(uint(wG)%32)) & 1
BB:
	aO4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Yu == base.B2i32(aO4 == 15) {
		f = lQ
		g = c
		goto a
	}
	adv = w
	yr = c
	adw = x
	adx = v
	ady = y
	adz = z
	goto eb
BA:
	aOR = int32(*(*uint8)(unsafe.Add(a, uint32(Yn))))
	pv = aOR & 63
	if et&16 == 0 {
		aOS = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cs + 3
		hk = pv<<6 | et<<12&61440 | aOS&63
		goto bh
	}
	if et&8 == 0 {
		aOT = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+3)))
		aOU = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cs + 4
		Yo = 63
		hk = pv<<12 | et<<18&1835008 | aOU&Yo<<6 | aOT&Yo
		goto bh
	}
	aOV = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+4)))
	wF = 63
	Yp = aOV & wF
	aOW = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+3)))
	Yq = aOW & wF
	aOX = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+2)))
	Yr = aOX & wF
	if et&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cs + 5
		hk = pv<<18 | et<<24&50331648 | Yr<<12 | Yq<<6 | Yp
		goto bh
	}
	aOY = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+5)))
	Ys = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cs + Ys
	hk = pv<<24 | et<<30&1073741824 | Yr<<18 | Yq<<12 | Yp<<(uint(Ys)%32) | aOY&63
	goto bh
AT:
	Yy = ct + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Yy
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if t == 0 {
		hl = eu
		goto bi
	}
	if uint32(eu) < 192 {
		hl = eu
		goto bi
	}
	if eu&32 != 0 {
		goto BC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ct + 2
	aO9 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+1)))
	hl = eu<<6&1984 | aO9&63
bi:
	aPi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hl)>>6)&33554430)+uint32(_consts[0]))))
	YE = 1
	aPj = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aPi<<8+hl&127<<(uint(YE)%32)))))
	aPk = int32(*(*uint8)(unsafe.Add(a, uint32(aPj*12)+uint32(_consts[14]))))
	aPl = *(*int32)(unsafe.Add(a, uint32(aPk<<2)+uint32(_consts[15])))
	aPm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(aPl&-3 == YE)^base.B2i32(aPm != 15) != 0 {
		f = lR
		g = c
		goto a
	}
	adq = w
	yq = c
	adr = x
	ads = v
	adt = y
	adu = z
	goto ec
BC:
	aPa = int32(*(*uint8)(unsafe.Add(a, uint32(Yy))))
	pw = aPa & 63
	if eu&16 == 0 {
		aPb = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = ct + 3
		hl = pw<<6 | eu<<12&61440 | aPb&63
		goto bi
	}
	if eu&8 == 0 {
		aPc = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+3)))
		aPd = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = ct + 4
		Yz = 63
		hl = pw<<12 | eu<<18&1835008 | aPd&Yz<<6 | aPc&Yz
		goto bi
	}
	aPe = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+4)))
	wH = 63
	YA = aPe & wH
	aPf = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+3)))
	YB = aPf & wH
	aPg = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+2)))
	YC = aPg & wH
	if eu&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = ct + 5
		hl = pw<<18 | eu<<24&50331648 | YC<<12 | YB<<6 | YA
		goto bi
	}
	aPh = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+5)))
	YD = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ct + YD
	hl = pw<<24 | eu<<30&1073741824 | YC<<18 | YB<<12 | YA<<(uint(YD)%32) | aPh&63
	goto bi
AR:
	YI = cu + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = YI
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if t == 0 {
		cv = ev
		goto bj
	}
	if uint32(ev) < 192 {
		cv = ev
		goto bj
	}
	if ev&32 != 0 {
		goto BD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu + 2
	aPr = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+1)))
	cv = ev<<6&1984 | aPr&63
bj:
	if uint32(cv+-8192) < 11 {
		goto H
	}
	YO = cv + -9
	if uint32(YO) <= 23 {
		goto zC
	}
	goto fI
BD:
	aPs = int32(*(*uint8)(unsafe.Add(a, uint32(YI))))
	px = aPs & 63
	if ev&16 == 0 {
		aPt = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu + 3
		cv = px<<6 | ev<<12&61440 | aPt&63
		goto bj
	}
	if ev&8 == 0 {
		aPu = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+3)))
		aPv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu + 4
		YJ = 63
		cv = px<<12 | ev<<18&1835008 | aPv&YJ<<6 | aPu&YJ
		goto bj
	}
	aPw = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+4)))
	wI = 63
	YK = aPw & wI
	aPx = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+3)))
	YL = aPx & wI
	aPy = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+2)))
	YM = aPy & wI
	if ev&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu + 5
		cv = px<<18 | ev<<24&50331648 | YM<<12 | YL<<6 | YK
		goto bj
	}
	aPz = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+5)))
	YN = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu + YN
	cv = px<<24 | ev<<30&1073741824 | YM<<18 | YL<<12 | YK<<(uint(YN)%32) | aPz&63
	goto bj
AP:
	YS = cw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = YS
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if t == 0 {
		hm = ew
		goto bk
	}
	if uint32(ew) < 192 {
		hm = ew
		goto bk
	}
	if ew&32 != 0 {
		goto BE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cw + 2
	aPE = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+1)))
	hm = ew<<6&1984 | aPE&63
bk:
	aPN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aPO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hm)>>6)&33554430)+uint32(_consts[0]))))
	YY = 1
	aPP = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aPO<<8+hm&127<<(uint(YY)%32)))))
	YZ = 12
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(aPP*YZ)+uint32(_consts[14]))))
	aPQ = *(*int32)(unsafe.Add(a, uint32(wK<<2)+uint32(_consts[15])))
	if base.B2i32(aPN != 15)^(base.B2i32(wK == 16)|(base.B2i32(wK == YZ)|base.B2i32(aPQ&-3 == YY))) != 0 {
		f = lS
		g = c
		goto a
	}
	adg = w
	yo = c
	adh = x
	adi = v
	adj = y
	adk = z
	goto ef
BE:
	aPF = int32(*(*uint8)(unsafe.Add(a, uint32(YS))))
	py = aPF & 63
	if ew&16 == 0 {
		aPG = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cw + 3
		hm = py<<6 | ew<<12&61440 | aPG&63
		goto bk
	}
	if ew&8 == 0 {
		aPH = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+3)))
		aPI = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cw + 4
		YT = 63
		hm = py<<12 | ew<<18&1835008 | aPI&YT<<6 | aPH&YT
		goto bk
	}
	aPJ = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+4)))
	wJ = 63
	YU = aPJ & wJ
	aPK = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+3)))
	YV = aPK & wJ
	aPL = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+2)))
	YW = aPL & wJ
	if ew&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cw + 5
		hm = py<<18 | ew<<24&50331648 | YW<<12 | YV<<6 | YU
		goto bk
	}
	aPM = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+5)))
	YX = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cw + YX
	hm = py<<24 | ew<<30&1073741824 | YW<<18 | YV<<12 | YU<<(uint(YX)%32) | aPM&63
	goto bk
AN:
	Y3 = cx + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y3
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if t == 0 {
		hn = ex
		goto bl
	}
	if uint32(ex) < 192 {
		hn = ex
		goto bl
	}
	if ex&32 != 0 {
		goto BF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cx + 2
	aPV = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+1)))
	hn = ex<<6&1984 | aPV&63
bl:
	aP4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	wM = 10188704 + aP4<<2
BG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Y9 = *(*int32)(unsafe.Add(a, uint32(wM)))
	if uint32(Y9) <= uint32(hn) {
		goto BH
	}
	aP5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aP5 != 15 {
		f = jC
		g = c
		goto a
	}
BI:
	adb = w
	yn = c
	adc = x
	add = v
	ade = y
	adf = z
	goto eg
BF:
	aPW = int32(*(*uint8)(unsafe.Add(a, uint32(Y3))))
	pz = aPW & 63
	if ex&16 == 0 {
		aPX = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cx + 3
		hn = pz<<6 | ex<<12&61440 | aPX&63
		goto bl
	}
	if ex&8 == 0 {
		aPY = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+3)))
		aPZ = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cx + 4
		Y4 = 63
		hn = pz<<12 | ex<<18&1835008 | aPZ&Y4<<6 | aPY&Y4
		goto bl
	}
	aP0 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+4)))
	wL = 63
	Y5 = aP0 & wL
	aP1 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+3)))
	Y6 = aP1 & wL
	aP2 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+2)))
	Y7 = aP2 & wL
	if ex&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cx + 5
		hn = pz<<18 | ex<<24&50331648 | Y7<<12 | Y6<<6 | Y5
		goto bl
	}
	aP3 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+5)))
	Y8 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cx + Y8
	hn = pz<<24 | ex<<30&1073741824 | Y7<<18 | Y6<<12 | Y5<<(uint(Y8)%32) | aP3&63
	goto bl
BJ:
	aP6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aP6 == 15 {
		f = jC
		g = c
		goto a
	}
	goto BI
BH:
	if hn != Y9 {
		wM = wM + 4
		goto BG
	}
	goto BJ
AL:
	lU = 1
	Zd = cy + lU
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Zd
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if t == 0 {
		fB = ey
		goto bm
	}
	if uint32(ey) < 192 {
		fB = ey
		goto bm
	}
	if ey&32 != 0 {
		goto BK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy + 2
	aQb = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+1)))
	fB = ey<<6&1984 | aQb&63
bm:
	if fB == 36 {
		lV = lU
		goto c2
	}
	if fB == 64 {
		lV = lU
		goto c2
	}
	if fB == 96 {
		lV = lU
		goto c2
	}
	if uint32(fB+-160) < 55136 {
		lV = lU
		goto c2
	}
	lV = base.B2i32(57343 < uint32(fB))
c2:
	aQk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if lV == base.B2i32(aQk == 15) {
		f = lT
		g = c
		goto a
	}
	ac6 = w
	ym = c
	ac7 = x
	ac8 = v
	ac9 = y
	ada = z
	goto eh
BK:
	aQc = int32(*(*uint8)(unsafe.Add(a, uint32(Zd))))
	pA = aQc & 63
	if ey&16 == 0 {
		aQd = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy + 3
		fB = pA<<6 | ey<<12&61440 | aQd&63
		goto bm
	}
	if ey&8 == 0 {
		aQe = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+3)))
		aQf = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy + 4
		Ze = 63
		fB = pA<<12 | ey<<18&1835008 | aQf&Ze<<6 | aQe&Ze
		goto bm
	}
	aQg = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+4)))
	wN = 63
	Zf = aQg & wN
	aQh = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+3)))
	Zg = aQh & wN
	aQi = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+2)))
	Zh = aQi & wN
	if ey&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy + 5
		fB = pA<<18 | ey<<24&50331648 | Zh<<12 | Zg<<6 | Zf
		goto bm
	}
	aQj = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+5)))
	Zi = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy + Zi
	fB = pA<<24 | ey<<30&1073741824 | Zh<<18 | Zg<<12 | Zf<<(uint(Zi)%32) | aQj&63
	goto bm
AJ:
	Zm = cz + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Zm
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if t == 0 {
		ho = ez
		goto bn
	}
	if uint32(ez) < 192 {
		ho = ez
		goto bn
	}
	if ez&32 != 0 {
		goto BL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cz + 2
	aQp = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+1)))
	ho = ez<<6&1984 | aQp&63
bn:
	aQy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ho)>>6)&33554430)+uint32(_consts[0]))))
	aQA = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aQz<<8+ho&127<<1))))
	aQB = int32(*(*uint16)(unsafe.Add(a, uint32(aQA*12)+uint32(_consts[24]))))
	aQC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(aQy == int32(uint32(aQB)>>11))^base.B2i32(aQC != 15) != 0 {
		f = lW
		g = c
		goto a
	}
	ac1 = w
	yl = c
	ac2 = x
	ac3 = v
	ac4 = y
	ac5 = z
	goto ei
BL:
	aQq = int32(*(*uint8)(unsafe.Add(a, uint32(Zm))))
	pB = aQq & 63
	if ez&16 == 0 {
		aQr = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cz + 3
		ho = pB<<6 | ez<<12&61440 | aQr&63
		goto bn
	}
	if ez&8 == 0 {
		aQs = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+3)))
		aQt = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cz + 4
		Zn = 63
		ho = pB<<12 | ez<<18&1835008 | aQt&Zn<<6 | aQs&Zn
		goto bn
	}
	aQu = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+4)))
	wO = 63
	Zo = aQu & wO
	aQv = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+3)))
	Zp = aQv & wO
	aQw = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+2)))
	Zq = aQw & wO
	if ez&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cz + 5
		ho = pB<<18 | ez<<24&50331648 | Zq<<12 | Zp<<6 | Zo
		goto bn
	}
	aQx = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+5)))
	Zr = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cz + Zr
	ho = pB<<24 | ez<<30&1073741824 | Zq<<18 | Zp<<12 | Zo<<(uint(Zr)%32) | aQx&63
	goto bn
AH:
	Zv = cA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Zv
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if t == 0 {
		hp = eA
		goto bo
	}
	if uint32(eA) < 192 {
		hp = eA
		goto bo
	}
	if eA&32 != 0 {
		goto BM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cA + 2
	aQH = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+1)))
	hp = eA<<6&1984 | aQH&63
bo:
	aQQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hp)>>6)&33554430)+uint32(_consts[0]))))
	ZB = 1
	aQS = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aQR<<8+hp&127<<(uint(ZB)%32)))))
	aQT = int32(*(*uint16)(unsafe.Add(a, uint32(aQS*12)+uint32(_consts[30]))))
	ZC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQU = *(*int32)(unsafe.Add(a, uint32(10190208+aQT&4095<<2+int32(uint32(ZC)>>3)&536870908)))
	if (base.B2i32(aQQ != 15)^int32(uint32(aQU)>>(uint(ZC)%32)))&ZB != 0 {
		f = lX
		g = c
		goto a
	}
	acW = w
	yk = c
	acX = x
	acY = v
	acZ = y
	ac0 = z
	goto ej
BM:
	aQI = int32(*(*uint8)(unsafe.Add(a, uint32(Zv))))
	pC = aQI & 63
	if eA&16 == 0 {
		aQJ = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cA + 3
		hp = pC<<6 | eA<<12&61440 | aQJ&63
		goto bo
	}
	if eA&8 == 0 {
		aQK = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+3)))
		aQL = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cA + 4
		Zw = 63
		hp = pC<<12 | eA<<18&1835008 | aQL&Zw<<6 | aQK&Zw
		goto bo
	}
	aQM = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+4)))
	wP = 63
	Zx = aQM & wP
	aQN = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+3)))
	Zy = aQN & wP
	aQO = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+2)))
	Zz = aQO & wP
	if eA&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cA + 5
		hp = pC<<18 | eA<<24&50331648 | Zz<<12 | Zy<<6 | Zx
		goto bo
	}
	aQP = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+5)))
	ZA = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cA + ZA
	hp = pC<<24 | eA<<30&1073741824 | Zz<<18 | Zy<<12 | Zx<<(uint(ZA)%32) | aQP&63
	goto bo
AF:
	pE = cB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pE
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if t == 0 {
		hq = eB
		ij = pE
		goto bp
	}
	if uint32(eB) < 192 {
		hq = eB
		ij = pE
		goto bp
	}
	if eB&32 != 0 {
		goto BN
	}
	ZG = cB + 2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ZG
	aQZ = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+1)))
	hq = eB<<6&1984 | aQZ&63
	ij = ZG
bp:
	aQ8 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	aQ9 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	ZQ = base.I32_div_s(hq, int32(128))
	ZR = 1
	aRa = int32(*(*uint16)(unsafe.Add(a, uint32(ZQ<<(uint(ZR)%32))+uint32(_consts[0]))))
	aRb = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aRa<<8+(hq-ZQ<<7)<<(uint(ZR)%32)))))
	aRc = int32(*(*uint8)(unsafe.Add(a, uint32(aRb*12)+uint32(_consts[1]))))
	wR = ij
	wS = 0
	wT = aRc
	cC = wR
	ZS = wS
	jD = wT
BO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aQ9) <= uint32(cC) {
		goto c3
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	ZT = 1
	if B == 0 {
		hr = eC
		ik = ZT
		goto bq
	}
	if uint32(eC) < 192 {
		hr = eC
		ik = ZT
		goto bq
	}
	aRd = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+1)))
	lY = aRd & 63
	if eC&32 != 0 {
		goto BP
	}
	hr = eC<<6&1984 | lY
	ik = 2
bq:
	aRl = *(*int32)(unsafe.Add(a, uint32(jD<<2)+uint32(_consts[2])))
	aRm = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hr)>>6)&33554430)+uint32(_consts[0]))))
	ZZ = 1
	aRn = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aRm<<8+hr&127<<(uint(ZZ)%32)))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(aRn*12)+uint32(_consts[1]))))
	if int32(uint32(aRl)>>(uint(il)%32))&ZZ == 0 {
		goto c3
	}
	if (base.B2i32(jD != 13)|base.B2i32(il != 14)|ZS)&1 == 0 {
		goto c3
	}
	if jD != 11 {
		goto dK
	}
	if il != 11 {
		goto dK
	}
	if B != 0 {
		goto BQ
	}
	Z1 = cC + -1
BR:
	pG = Z1
	wW = 0
BS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(pG) <= uint32(aQ8) {
		goto fT
	}
	if B == 0 {
		goto BT
	}
	f7 = pG
BU:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hs = f7 + -1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if eD&192 == 128 {
		f7 = hs
		goto BU
	}
	if uint32(eD) < 192 {
		im = hs
		ht = eD
		goto br
	}
	aRp = int32(*(*uint8)(unsafe.Add(a, uint32(f7+0))))
	lZ = aRp & 63
	if eD&32 != 0 {
		goto BV
	}
	im = hs
	ht = eD<<6&1984 | lZ
br:
	aRy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ht)>>6)&33554430)+uint32(_consts[0]))))
	aRz = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aRy<<8+ht&127<<1))))
	aRA = int32(*(*uint8)(unsafe.Add(a, uint32(aRz*12)+uint32(_consts[1]))))
	if aRA != 11 {
		goto fT
	}
	pG = im
	wW = wW + 1
	goto BS
BN:
	aQ0 = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	pF = aQ0 & 63
	if eB&16 == 0 {
		aQ1 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
		ZH = cB + 3
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = ZH
		hq = pF<<6 | eB<<12&61440 | aQ1&63
		ij = ZH
		goto bp
	}
	if eB&8 == 0 {
		aQ2 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+3)))
		aQ3 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
		ZI = cB + 4
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = ZI
		ZJ = 63
		hq = pF<<12 | eB<<18&1835008 | aQ3&ZJ<<6 | aQ2&ZJ
		ij = ZI
		goto bp
	}
	aQ4 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+4)))
	wQ = 63
	ZK = aQ4 & wQ
	aQ5 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+3)))
	ZL = aQ5 & wQ
	aQ6 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	ZM = aQ6 & wQ
	if eB&4 == 0 {
		ZN = cB + 5
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = ZN
		hq = pF<<18 | eB<<24&50331648 | ZM<<12 | ZL<<6 | ZK
		ij = ZN
		goto bp
	}
	aQ7 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+5)))
	ZO = 6
	ZP = cB + ZO
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ZP
	hq = pF<<24 | eB<<30&1073741824 | ZM<<18 | ZL<<12 | ZK<<(uint(ZO)%32) | aQ7&63
	ij = ZP
	goto bp
BW:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cC
	aRB = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if uint32(cC) < uint32(aRB) {
		goto c8
	}
	Z9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if Z9 == 0 {
		goto c8
	}
	aRC = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aRC) < uint32(cC) {
		goto BX
	}
	aRD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aRD == 0 {
		goto c8
	}
BX:
	aaa = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aaa
	if Z9 != aaa {
		goto b
	}
	yf = w
	qu = c
	yg = x
	yh = v
	yi = y
	yj = z
	goto c7
c3:
	goto BW
BP:
	if eC&16 == 0 {
		aRe = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+2)))
		hr = lY<<6 | eC<<12&61440 | aRe&63
		ik = 3
		goto bq
	}
	if eC&8 == 0 {
		aRf = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+2)))
		ZU = 63
		aRg = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+3)))
		hr = lY<<12 | eC<<18&1835008 | aRf&ZU<<6 | aRg&ZU
		ik = 4
		goto bq
	}
	aRh = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+4)))
	wU = 63
	ZV = aRh & wU
	aRi = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+3)))
	ZW = aRi & wU
	aRj = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+2)))
	ZX = aRj & wU
	if eC&4 == 0 {
		hr = lY<<18 | eC<<24&50331648 | ZX<<12 | ZW<<6 | ZV
		ik = 5
		goto bq
	}
	ZY = 6
	aRk = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+5)))
	hr = lY<<24 | eC<<30&1073741824 | ZX<<18 | ZW<<12 | ZV<<(uint(ZY)%32) | aRk&63
	ik = ZY
	goto bq
dK:
	wY = 14
	if jD != wY {
		goto BY
	}
	Z7 = wY
BZ:
	if il != 3 {
		goto B0
	}
	Z8 = Z7
B1:
	wR = cC + ik
	wS = base.B2i32(jD == wY) & base.B2i32(il == 13)
	wT = Z8
	cC = wR
	ZS = wS
	jD = wT
	goto BO
BQ:
	Z0 = cC
B2:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	wV = Z0 + -1
	aRo = int32(*(*int8)(unsafe.Add(a, uint32(wV))))
	if aRo < -64 {
		Z0 = wV
		goto B2
	}
	Z1 = wV
	goto BR
fT:
	if wW&1 != 0 {
		goto c3
	}
	goto dK
BT:
	Z6 = pG + -1
	aRx = int32(*(*uint8)(unsafe.Add(a, uint32(Z6))))
	im = Z6
	ht = aRx
	goto br
BV:
	if eD&16 == 0 {
		aRq = int32(*(*uint8)(unsafe.Add(a, uint32(f7+1))))
		im = hs
		ht = lZ<<6 | eD<<12&61440 | aRq&63
		goto br
	}
	if eD&8 == 0 {
		aRr = int32(*(*uint8)(unsafe.Add(a, uint32(f7+1))))
		Z2 = 63
		aRs = int32(*(*uint8)(unsafe.Add(a, uint32(f7+2))))
		im = hs
		ht = lZ<<12 | eD<<18&1835008 | aRr&Z2<<6 | aRs&Z2
		goto br
	}
	aRt = int32(*(*uint8)(unsafe.Add(a, uint32(f7+3))))
	wX = 63
	Z3 = aRt & wX
	aRu = int32(*(*uint8)(unsafe.Add(a, uint32(f7+2))))
	Z4 = aRu & wX
	aRv = int32(*(*uint8)(unsafe.Add(a, uint32(f7+1))))
	Z5 = aRv & wX
	if eD&4 == 0 {
		im = hs
		ht = lZ<<18 | eD<<24&50331648 | Z5<<12 | Z4<<6 | Z3
		goto br
	}
	aRw = int32(*(*uint8)(unsafe.Add(a, uint32(f7+4))))
	im = hs
	ht = lZ<<24 | eD<<30&1073741824 | Z5<<18 | Z4<<12 | Z3<<6 | aRw&63
	goto br
BY:
	Z7 = il
	goto BZ
B0:
	Z8 = il
	goto B1
AD:
	aRH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aRH != 12 {
		bx = bk
		goto c4
	}
	aae = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if aae == 0 {
		goto B3
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if B == 0 {
		f8 = eE
		goto bs
	}
	if uint32(eE) < 192 {
		f8 = eE
		goto bs
	}
	aRI = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	l6 = aRI & 63
	if eE&32 != 0 {
		goto B4
	}
	f8 = eE<<6&1984 | l6
bs:
	if aae != 2 {
		goto B5
	}
	aaj = 1
	switch f8 + -10 {
	case 0:
		hu = aaj
		goto Y
	default:
		aao = 0
	case 3:
		goto B6
	}
B7:
	aap = aao
B8:
	if aap != 0 {
		f = aW
		g = c
		goto a
	}
	aRS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bx = aRS
c4:
	w0 = bx + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w0
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if uint32(fC) < 192 {
		aF = fC
		gk = w0
		goto b7
	}
	if fC&32 != 0 {
		goto B9
	}
	aar = bx + 2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aar
	aRX = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+1)))
	aF = fC<<6&1984 | aRX&63
	gk = aar
b7:
	aR6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	switch aR6 + -6 {
	case 0:
		goto Ca
	case 1:
		goto Cb
	case 2:
		goto Cc
	case 3:
		goto Cd
	case 4:
		goto Ce
	case 5:
		goto Cf
	case 6:
		goto Cg
	case 7, 8:
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	default:
		a8 = -44
		a9 = A
		goto r
	case 11:
		goto Ch
	case 12:
		goto Ci
	case 13:
		goto Cj
	case 14:
		goto Ck
	case 15:
		goto Cl
	}
B3:
	aaq = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(pH-aaq) < uint32(bk) {
		bx = bk
		goto c4
	}
	aRT = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	aRU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aRT != aRU {
		bx = bk
		goto c4
	}
	if aaq == 1 {
		f = aW
		g = c
		goto a
	}
	aRV = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	aRW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+149)))
	if aRV == aRW {
		f = aW
		g = c
		goto a
	}
	bx = bk
	goto c4
B4:
	if eE&16 == 0 {
		aRJ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+2)))
		f8 = l6<<6 | eE<<12&61440 | aRJ&63
		goto bs
	}
	if eE&8 == 0 {
		aRK = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+2)))
		aaf = 63
		aRL = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+3)))
		f8 = l6<<12 | eE<<18&1835008 | aRK&aaf<<6 | aRL&aaf
		goto bs
	}
	aRM = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	wZ = 63
	aag = aRM & wZ
	aRN = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+3)))
	aah = aRN & wZ
	aRO = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+2)))
	aai = aRO & wZ
	if eE&4 == 0 {
		f8 = l6<<18 | eE<<24&50331648 | aai<<12 | aah<<6 | aag
		goto bs
	}
	aRP = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+5)))
	f8 = l6<<24 | eE<<30&1073741824 | aai<<18 | aah<<12 | aag<<6 | aRP&63
	goto bs
Y:
	*(*int32)(unsafe.Add(a, uint32(K))) = hu
	aao = 1
	goto B7
B5:
	aal = 1
	switch f8 + -10 {
	case 0, 1, 2:
		hu = aal
		goto Y
	case 3:
		goto Cm
	default:
	}
	if uint32(f8+-8232) < 2 {
		goto Cn
	}
	if f8 == 133 {
		goto Co
	}
	aap = 0
	goto B8
B6:
	if uint32(pH+-1) <= uint32(bk) {
		hu = aaj
		goto Y
	}
	aRQ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	if aRQ == 10 {
		goto Cp
	}
	aak = 1
Cq:
	hu = aak
	goto Y
Cp:
	aak = 2
	goto Cq
Cn:
	hu = 3
	goto Y
Co:
	if B != 0 {
		goto Cr
	}
	aan = 1
Cs:
	hu = aan
	goto Y
Cm:
	if uint32(pH+-1) <= uint32(bk) {
		hu = aal
		goto Y
	}
	aRR = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	if aRR == 10 {
		goto Ct
	}
	aam = 1
Cu:
	hu = aam
	goto Y
Ct:
	aam = 2
	goto Cu
Cr:
	aan = 2
	goto Cs
B9:
	aRY = int32(*(*uint8)(unsafe.Add(a, uint32(w0))))
	pI = aRY & 63
	if fC&16 == 0 {
		aRZ = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+2)))
		aas = bx + 3
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = aas
		aF = pI<<6 | fC<<12&61440 | aRZ&63
		gk = aas
		goto b7
	}
	if fC&8 == 0 {
		aR0 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+3)))
		aR1 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+2)))
		aat = bx + 4
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = aat
		aau = 63
		aF = pI<<12 | fC<<18&1835008 | aR1&aau<<6 | aR0&aau
		gk = aat
		goto b7
	}
	aR2 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	w1 = 63
	aav = aR2 & w1
	aR3 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+3)))
	aaw = aR3 & w1
	aR4 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+2)))
	aax = aR4 & w1
	if fC&4 == 0 {
		aay = bx + 5
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = aay
		aF = pI<<18 | fC<<24&50331648 | aax<<12 | aaw<<6 | aav
		gk = aay
		goto b7
	}
	aR5 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+5)))
	aaz = 6
	aaA = bx + aaz
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aaA
	aF = pI<<24 | fC<<30&1073741824 | aax<<18 | aaw<<12 | aav<<(uint(aaz)%32) | aR5&63
	gk = aaA
	goto b7
Cf:
	if 255 < uint32(aF) {
		f = aW
		g = c
		goto a
	}
	aSo = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aSp = int32(*(*uint8)(unsafe.Add(a, uint32(aSo+aF))))
	if aSp&16 == 0 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Ce:
	if 255 < uint32(aF) {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	aSm = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aSn = int32(*(*uint8)(unsafe.Add(a, uint32(aSm+aF))))
	if aSn&16 != 0 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Cd:
	if 255 < uint32(aF) {
		f = aW
		g = c
		goto a
	}
	aSk = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aSl = int32(*(*uint8)(unsafe.Add(a, uint32(aSk+aF))))
	if aSl&1 == 0 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Cc:
	if 255 < uint32(aF) {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	aSi = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aSj = int32(*(*uint8)(unsafe.Add(a, uint32(aSi+aF))))
	if aSj&1 != 0 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Cb:
	if 255 < uint32(aF) {
		f = aW
		g = c
		goto a
	}
	aSg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aSh = int32(*(*uint8)(unsafe.Add(a, uint32(aSg+aF))))
	if aSh&8 == 0 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Ca:
	if 255 < uint32(aF) {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	aSe = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aSf = int32(*(*uint8)(unsafe.Add(a, uint32(aSe+aF))))
	if aSf&8 != 0 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Cl:
	if uint32(aF+-10) < 4 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if uint32(aF+-8232) < 2 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if aF != 133 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Ck:
	if uint32(aF+-10) < 4 {
		f = aW
		g = c
		goto a
	}
	if uint32(aF+-8232) < 2 {
		f = aW
		g = c
		goto a
	}
	if aF == 133 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Cj:
	if uint32(aF+-8192) < 11 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if aF == 9 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if aF == 32 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if aF == 160 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if aF == 5760 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if aF == 6158 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if aF == 8239 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if aF == 8287 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	if aF != 12288 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Ci:
	if uint32(aF+-8192) < 11 {
		f = aW
		g = c
		goto a
	}
	if aF == 9 {
		f = aW
		g = c
		goto a
	}
	if aF == 32 {
		f = aW
		g = c
		goto a
	}
	if aF == 160 {
		f = aW
		g = c
		goto a
	}
	if aF == 5760 {
		f = aW
		g = c
		goto a
	}
	if aF == 6158 {
		f = aW
		g = c
		goto a
	}
	if aF == 8239 {
		f = aW
		g = c
		goto a
	}
	if aF == 8287 {
		f = aW
		g = c
		goto a
	}
	if aF == 12288 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Ch:
	switch aF + -10 {
	case 0:
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	case 1, 2:
		goto fU
	case 3:
		goto Cv
	default:
	}
	if uint32(aF+-8232) < 2 {
		goto fU
	}
	if aF != 133 {
		f = aW
		g = c
		goto a
	}
fU:
	aSb = int32(*(*uint16)(unsafe.Add(a, uint32(e)+62)))
	if aSb == 2 {
		f = aW
		g = c
		goto a
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Cg:
	aaB = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aaB == 0 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	aR7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(gk) < uint32(aR7) {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	aR8 = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if aR8 != 0 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	aR9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if aR9 != 2 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	aSa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aF != aSa {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	aaC = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aaC
	if aaB != aaC {
		goto b
	}
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
Cv:
	aSc = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aSc) <= uint32(gk) {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	aSd = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	if aSd != 10 {
		aQ = c
		aR = x
		aS = v
		aT = w
		aU = y
		aV = z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gk + 1
	aQ = c
	aR = x
	aS = v
	aT = w
	aU = y
	aV = z
	goto m
AB:
	if uint32(eG) < 192 {
		hv = eG
		iA = in
		goto Z
	}
	aSs = int32(*(*uint8)(unsafe.Add(a, uint32(eF+-4))))
	l7 = aSs & 63
	if eG&32 == 0 {
		hv = eG<<6&1984 | l7
		iA = in
		goto Z
	}
	if eG&16 == 0 {
		aSt = int32(*(*uint8)(unsafe.Add(a, uint32(eF+-3))))
		hv = l7<<6 | eG<<12&61440 | aSt&63
		iA = in
		goto Z
	}
	if eG&8 == 0 {
		aSu = int32(*(*uint8)(unsafe.Add(a, uint32(eF+-3))))
		aaF = 63
		aSv = int32(*(*uint8)(unsafe.Add(a, uint32(eF+-2))))
		hv = l7<<12 | eG<<18&1835008 | aSu&aaF<<6 | aSv&aaF
		iA = in
		goto Z
	}
	aSw = int32(*(*uint8)(unsafe.Add(a, uint32(eF+-1))))
	w4 = 63
	aaG = aSw & w4
	aSx = int32(*(*uint8)(unsafe.Add(a, uint32(eF+-2))))
	aaH = aSx & w4
	aSy = int32(*(*uint8)(unsafe.Add(a, uint32(eF+-3))))
	aaI = aSy & w4
	if eG&4 == 0 {
		hv = l7<<18 | eG<<24&50331648 | aaI<<12 | aaH<<6 | aaG
		iA = in
		goto Z
	}
	aSz = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	hv = l7<<24 | eG<<30&1073741824 | aaI<<18 | aaH<<12 | aaG<<6 | aSz&63
	iA = in
	goto Z
zz:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	xf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = xf + -1
	aTI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(xf) <= uint32(aTI) {
		f = 0
		g = c
		goto a
	}
	if t == 0 {
		goto d5
	}
	pU = xf + -2
Cw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aTJ = int32(*(*int8)(unsafe.Add(a, uint32(pU+1))))
	if -65 < aTJ {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pU
	pU = pU + -1
	goto Cw
zy:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aaL + 1
	l9 = 0
	aSE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aSE) <= uint32(aaL) {
		f = l9
		g = c
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aSF = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cD) < uint32(aSF) {
		goto Cx
	}
	aaM = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aaM == 0 {
		f = l9
		g = c
		goto a
	}
	aSG = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aSG) < uint32(cD) {
		goto Cy
	}
	aSH = *(*int32)(unsafe.Add(a, uint32(o)))
	if aSH == 0 {
		f = l9
		g = c
		goto a
	}
Cy:
	aaN = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aaN
	if aaM != aaN {
		goto b
	}
	f = l9
	g = c
	goto a
Cx:
	aaO = cD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aaO
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if t == 0 {
		aN = eH
		goto bt
	}
	if uint32(eH) < 192 {
		aN = eH
		goto bt
	}
	if eH&32 != 0 {
		goto Cz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cD + 2
	aSI = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+1)))
	aN = eH<<6&1984 | aSI&63
bt:
	pM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(pM))))
	pO = pN & 1
	if 255 < uint32(aN) {
		goto dL
	}
	aaU = pN & 2
	if pN&4 != 0 {
		goto CA
	}
	if aaU == 0 {
		pT = pO
		goto c5
	}
	aSR = int32(*(*uint8)(unsafe.Add(a, uint32(pM+int32(uint32(aN)>>3))+1)))
	xe = int32(uint32(aSR)>>(uint(aN&7)%32)) & 1
fV:
	if xe == 0 {
		f = l9
		g = c
		goto a
	}
	ad4 = w
	yy = c
	ad5 = x
	ad6 = v
	ad7 = y
	ad8 = z
	goto d3
Cz:
	aSJ = int32(*(*uint8)(unsafe.Add(a, uint32(aaO))))
	pL = aSJ & 63
	if eH&16 == 0 {
		aSK = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cD + 3
		aN = pL<<6 | eH<<12&61440 | aSK&63
		goto bt
	}
	if eH&8 == 0 {
		aSL = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+3)))
		aSM = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cD + 4
		aaP = 63
		aN = pL<<12 | eH<<18&1835008 | aSM&aaP<<6 | aSL&aaP
		goto bt
	}
	aSN = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+4)))
	w5 = 63
	aaQ = aSN & w5
	aSO = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+3)))
	aaR = aSO & w5
	aSP = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+2)))
	aaS = aSP & w5
	if eH&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = cD + 5
		aN = pL<<18 | eH<<24&50331648 | aaS<<12 | aaR<<6 | aaQ
		goto bt
	}
	aSQ = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+5)))
	aaT = 6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cD + aaT
	aN = pL<<24 | eH<<30&1073741824 | aaS<<18 | aaR<<12 | aaQ<<(uint(aaT)%32) | aSQ&63
	goto bt
c5:
	xe = pT
	goto fV
dL:
	aaV = base.B2i32(uint32(aN+-8298) < 4294967292)
	aaW = 6
	aaX = 10
	w6 = 1
	aaY = base.I32_div_s(aN, int32(128))
	if pN&2 != 0 {
		goto CB
	}
	aaZ = w6
CC:
	aa0 = aN + -9
	aa1 = aN + -8232
	aST = base.B2i32(aN == 6158)
	aI = pM + aaZ
c6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aa2 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	switch aa2 {
	case 0:
		pT = pO
		goto c5
	case 1:
		goto CD
	case 2:
		goto CE
	default:
	}
	cE = base.B2i32(aa2 == 3)
	aTk = int32(*(*uint16)(unsafe.Add(a, uint32(aaY<<(uint(w6)%32))+uint32(_consts[0]))))
	aTl = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+(aN-aaY<<7)<<1+aTk<<8))))
	cS = aTl * 12
	aTm = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	switch aTm {
	case 0:
		goto x
	case 1:
		goto CF
	case 2:
		goto CG
	case 3:
		goto CH
	case 4:
		goto CI
	case 5:
		goto CJ
	case 6:
		goto CK
	case 7, 8:
		goto CL
	case 9:
		goto CM
	default:
		pT = 0
		goto c5
	case 11:
		goto CN
	case 12:
		goto CO
	case 13:
		goto CP
	case 14:
		goto CQ
	case 15:
		goto CR
	case 16:
		goto CS
	case 17:
		goto CT
	}
CA:
	if aaU == 0 {
		goto dL
	}
	aSS = int32(*(*uint8)(unsafe.Add(a, uint32(pM+int32(uint32(aN)>>3))+1)))
	if int32(uint32(aSS)>>(uint(aN&7)%32))&1 == 0 {
		goto dL
	}
	xe = pO ^ 1
	goto fV
CB:
	aaZ = 33
	goto CC
B:
	aI = aI + 3
	goto c6
y:
	pT = pO ^ w6
	goto c5
x:
	if cE == 0 {
		goto B
	}
	goto y
fW:
	if 7 < uint32(aa1) {
		goto CU
	}
	if int32(1)<<(uint(aa1)%32)&131 != 0 {
		goto x
	}
CU:
	if aN == 133 {
		goto x
	}
	if aN == 160 {
		goto x
	}
	if aN == 5760 {
		goto x
	}
	if aN == 6158 {
		goto x
	}
	if aN == 12288 {
		goto x
	}
	if base.B2i32(aN != 8287) == 0 {
		goto x
	}
	aTG = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	aTH = *(*int32)(unsafe.Add(a, uint32(aTG<<2)+uint32(_consts[15])))
	if cE^base.B2i32(aTH != 6) == 0 {
		goto B
	}
	goto y
CV:
	if int32(1)<<(uint(aa0)%32)&8388639 != 0 {
		goto x
	}
	goto fW
bu:
	if uint32(aN) < uint32(jG) {
		aI = io
		goto c6
	}
	if uint32(jI) < uint32(aN) {
		aI = io
		goto c6
	}
	goto y
CW:
	abr = 6
	aTF = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+5)))
	io = bt + abr
	jI = pR<<24 | fF<<30&1073741824 | abj<<18 | abi<<12 | abh<<(uint(abr)%32) | aTF&63
	goto bu
CE:
	aa9 = aI + 2
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if uint32(fE) < 192 {
		bt = aa9
		jG = fE
		goto b8
	}
	if fE&32 != 0 {
		goto CX
	}
	aS3 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	bt = aI + 3
	jG = fE<<6&1984 | aS3&63
b8:
	abf = bt + 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if uint32(fF) < 192 {
		io = abf
		jI = fF
		goto bu
	}
	if fF&32 != 0 {
		goto CY
	}
	aTc = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	io = bt + 2
	jI = fF<<6&1984 | aTc&63
	goto bu
CD:
	aa3 = aI + 2
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if 192 <= uint32(fD) {
		goto CZ
	}
	jE = aa3
	jF = fD
b9:
	if aN != jF {
		aI = jE
		goto c6
	}
	goto y
CZ:
	if fD&32 == 0 {
		aSU = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
		jE = aI + 3
		jF = fD<<6&1984 | aSU&63
		goto b9
	}
	aSV = int32(*(*uint8)(unsafe.Add(a, uint32(aa3))))
	pP = aSV & 63
	if fD&16 == 0 {
		aSW = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+3)))
		jE = aI + 4
		jF = pP<<6 | fD<<12&61440 | aSW&63
		goto b9
	}
	if fD&8 == 0 {
		aSX = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+3)))
		aa4 = 63
		aSY = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
		jE = aI + 5
		jF = pP<<12 | fD<<18&1835008 | aSX&aa4<<6 | aSY&aa4
		goto b9
	}
	aSZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+5)))
	w7 = 63
	aa5 = aSZ & w7
	aS0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	aa6 = aS0 & w7
	aS1 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+3)))
	aa7 = aS1 & w7
	if fD&4 == 0 {
		aa8 = 6
		jE = aI + aa8
		jF = pP<<18 | fD<<24&50331648 | aa7<<12 | aa6<<(uint(aa8)%32) | aa5
		goto b9
	}
	aS2 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+6)))
	jE = aI + 7
	jF = pP<<24 | fD<<30&1073741824 | aa7<<18 | aa6<<12 | aa5<<6 | aS2&63
	goto b9
CX:
	aS4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa9))))
	pQ = aS4 & 63
	if fE&16 == 0 {
		aS5 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+3)))
		bt = aI + 4
		jG = pQ<<6 | fE<<12&61440 | aS5&63
		goto b8
	}
	if fE&8 == 0 {
		aS6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+3)))
		aba = 63
		aS7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
		bt = aI + 5
		jG = pQ<<12 | fE<<18&1835008 | aS6&aba<<6 | aS7&aba
		goto b8
	}
	aS8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+5)))
	w8 = 63
	abb = aS8 & w8
	aS9 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	abc = aS9 & w8
	aTa = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+3)))
	abd = aTa & w8
	if fE&4 == 0 {
		abe = 6
		bt = aI + abe
		jG = pQ<<18 | fE<<24&50331648 | abd<<12 | abc<<(uint(abe)%32) | abb
		goto b8
	}
	aTb = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+6)))
	bt = aI + 7
	jG = pQ<<24 | fE<<30&1073741824 | abd<<18 | abc<<12 | abb<<6 | aTb&63
	goto b8
CY:
	aTd = int32(*(*uint8)(unsafe.Add(a, uint32(abf))))
	pR = aTd & 63
	if fF&16 == 0 {
		aTe = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2)))
		io = bt + 3
		jI = pR<<6 | fF<<12&61440 | aTe&63
		goto bu
	}
	if fF&8 == 0 {
		aTf = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2)))
		abg = 63
		aTg = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+3)))
		io = bt + 4
		jI = pR<<12 | fF<<18&1835008 | aTf&abg<<6 | aTg&abg
		goto bu
	}
	aTh = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+4)))
	w9 = 63
	abh = aTh & w9
	aTi = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+3)))
	abi = aTi & w9
	aTj = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2)))
	abj = aTj & w9
	if fF&4 != 0 {
		goto CW
	}
	io = bt + 5
	jI = pR<<18 | fF<<24&50331648 | abj<<12 | abi<<6 | abh
	goto bu
C0:
	if cE^base.B2i32(abk != 8) != 0 {
		goto y
	}
	goto B
CT:
	if base.B2i32(uint32(aN+-65313) < uint32(aaW))|(base.B2i32(uint32(aN+-65296) < uint32(aaX))|(base.B2i32(uint32(aN+-48) < uint32(aaX))|base.B2i32(uint32(aN&-33+-65) < uint32(aaW)))) != 0 {
		goto x
	}
	if base.B2i32(uint32(aN+-65351) < 4294967290)^cE == 0 {
		goto B
	}
	goto y
CS:
	aTE = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	abq = *(*int32)(unsafe.Add(a, uint32(aTE<<2)+uint32(_consts[15])))
	if base.B2i32(abq != 4)&(base.B2i32(127 < uint32(aN))|base.B2i32(abq != 5))^cE == 0 {
		goto B
	}
	goto y
CR:
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	if uint32((xc+-29)&255) <= 253 {
		goto C1
	}
	xd = 0
fX:
	if xd != cE {
		goto B
	}
	goto y
CQ:
	pS = 0
	aTC = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	abo = aTC & 255
	abp = *(*int32)(unsafe.Add(a, uint32(abo<<2)+uint32(_consts[15])))
	if abp == 6 {
		jH = pS
		goto ca
	}
	if abp != 0 {
		goto C2
	}
	if abo != 1 {
		jH = pS
		goto ca
	}
	if aN == 1564 {
		jH = pS
		goto ca
	}
	if aN == 6158 {
		jH = pS
		goto ca
	}
	jH = aaV
ca:
	if jH != cE {
		goto B
	}
	goto y
CP:
	aTA = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+uint32(_consts[30]))))
	abn = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	aTB = *(*int32)(unsafe.Add(a, uint32(10190208+aTA&4095<<2+int32(uint32(abn)>>3)&28)))
	if (cE^int32(uint32(aTB)>>(uint(abn)%32)))&1 != 0 {
		goto B
	}
	goto y
CO:
	aTy = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+uint32(_consts[24]))))
	aTz = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	if cE^base.B2i32(int32(uint32(aTy)>>11) != aTz) == 0 {
		goto B
	}
	goto y
CN:
	if 159 < uint32(aN) {
		goto C3
	}
	if aN == 36 {
		goto x
	}
	if aN == 64 {
		goto x
	}
	if base.B2i32(aN != 96)^cE == 0 {
		goto B
	}
	goto y
CM:
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	abm = *(*int32)(unsafe.Add(a, uint32(xb<<2)+uint32(_consts[15])))
	if abm == 1 {
		goto x
	}
	if xb == 12 {
		goto x
	}
	if abm == 3 {
		goto x
	}
	if cE^base.B2i32(xb != 16) == 0 {
		goto B
	}
	goto y
CL:
	if uint32(aN+-8192) < 11 {
		goto x
	}
	if base.B2i32(23 < uint32(aa0)) == 0 {
		goto CV
	}
	goto fW
CK:
	aTx = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	abl = *(*int32)(unsafe.Add(a, uint32(aTx<<2)+uint32(_consts[15])))
	if abl == 1 {
		goto x
	}
	if cE^base.B2i32(abl != 3) == 0 {
		goto B
	}
	goto y
CJ:
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	aTu = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[23]))))
	if xa == aTu {
		goto x
	}
	aTv = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+uint32(_consts[24]))))
	aTw = *(*int32)(unsafe.Add(a, uint32(10189440+aTv&1023<<2+int32(uint32(xa)>>3)&28)))
	if (cE^int32(uint32(aTw)>>(uint(xa)%32)))&1 != 0 {
		goto B
	}
	goto y
CI:
	aTs = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	aTt = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[23]))))
	if cE^base.B2i32(aTs != aTt) == 0 {
		goto B
	}
	goto y
CH:
	aTq = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	aTr = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	if cE^base.B2i32(aTq != aTr) == 0 {
		goto B
	}
	goto y
CG:
	aTn = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	aTo = *(*int32)(unsafe.Add(a, uint32(aTn<<2)+uint32(_consts[15])))
	aTp = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	if cE^base.B2i32(aTo != aTp) == 0 {
		goto B
	}
	goto y
CF:
	abk = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))))
	switch abk + -5 {
	case 0, 4:
		goto x
	default:
		goto C0
	}
C3:
	if base.B2i32(aN&-2048 == 55296)^cE == 0 {
		goto B
	}
	goto y
C2:
	jH = 1
	goto ca
C1:
	aTD = *(*int32)(unsafe.Add(a, uint32(xc<<2)+uint32(_consts[15])))
	if aTD != 0 {
		xd = 1
		goto fX
	}
	xd = base.B2i32(xc == 1) & (base.B2i32(aN != 1564) & aaV)
	goto fX
zG:
	if u != 0 {
		f = u
		g = c
		goto a
	}
	xi = *(*int32)(unsafe.Add(a, uint32(c)))
	aTO = int32(*(*uint8)(unsafe.Add(a, uint32(xi)+1)))
	aTP = int32(*(*uint8)(unsafe.Add(a, uint32(xi)+2)))
	xj = aTO << 8
	xk = xi
	xl = aTP
	goto fL
zF:
	if u == -999 {
		goto hL
	}
	f = u
	g = c
	goto a
zD:
	if u == 0 {
		goto C4
	}
	if u == -998 {
		goto hF
	}
	f = u
	g = c
	goto a
C4:
	xs = *(*int32)(unsafe.Add(a, uint32(c)))
	aT1 = int32(*(*uint8)(unsafe.Add(a, uint32(xs)+1)))
	aT2 = int32(*(*uint8)(unsafe.Add(a, uint32(xs)+2)))
	xt = aT1 << 8
	xu = xs
	xv = aT2
	goto fK
hI:
	*(*int32)(unsafe.Add(a, uint32(mc))) = acC
	l = acz
	b = mc
	p = xN
	q = xO
	s = acA
	h = xP
	I = xQ
	J = xR
	goto d
hG:
	acD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = acD
	p7 = acD
	jR = c
	xT = x
	xU = v
	xV = w
	xW = y
	xX = z
	goto dd
hC:
	f9 = jU
C5:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hw = f9 + -1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	if eP&192 == 128 {
		f9 = hw
		goto C5
	}
	if uint32(eP) < 192 {
		hx = eP
		hy = hw
		goto ae
	}
	aVD = int32(*(*uint8)(unsafe.Add(a, uint32(f9+0))))
	md = aVD & 63
	if eP&32 == 0 {
		hx = eP<<6&1984 | md
		hy = hw
		goto ae
	}
	if eP&16 == 0 {
		aVE = int32(*(*uint8)(unsafe.Add(a, uint32(f9+1))))
		hx = md<<6 | eP<<12&61440 | aVE&63
		hy = hw
		goto ae
	}
	if eP&8 == 0 {
		aVF = int32(*(*uint8)(unsafe.Add(a, uint32(f9+1))))
		acQ = 63
		aVG = int32(*(*uint8)(unsafe.Add(a, uint32(f9+2))))
		hx = md<<12 | eP<<18&1835008 | aVF&acQ<<6 | aVG&acQ
		hy = hw
		goto ae
	}
	aVH = int32(*(*uint8)(unsafe.Add(a, uint32(f9+3))))
	x7 = 63
	acR = aVH & x7
	aVI = int32(*(*uint8)(unsafe.Add(a, uint32(f9+2))))
	acS = aVI & x7
	aVJ = int32(*(*uint8)(unsafe.Add(a, uint32(f9+1))))
	acT = aVJ & x7
	if eP&4 == 0 {
		hx = md<<18 | eP<<24&50331648 | acT<<12 | acS<<6 | acR
		hy = hw
		goto ae
	}
	aVK = int32(*(*uint8)(unsafe.Add(a, uint32(f9+4))))
	hx = md<<24 | eP<<30&1073741824 | acT<<18 | acS<<12 | acR<<6 | aVK&63
	hy = hw
	goto ae
fY:
	goto f7
dR:
	if Y == 0 {
		goto C6
	}
	aeK = 56
	base.MemoryCopy(m, mo+aeK, zd+aeK, Y)
C6:
	aWz = *(*int32)(unsafe.Add(a, uint32(zd)+24))
	*(*int32)(unsafe.Add(a, uint32(mo)+24)) = aWz + 1
	zj = ag
	zk = ah
	qx = R
	qy = P
	iC = ac
	mq = W
	jY = ai
	qz = aj
	ga = mo
	zl = ak
	zm = al
	zn = am
	zo = an
	zp = ao
	zq = ad
	zr = ap
	zs = aq
	zt = ar
	zu = as
	zv = at
	zw = au
	zx = Y
	zy = av
	zz = aeJ
	zA = aw
	zB = ax
	zC = ay
	zD = mo
	zE = az
	zF = aA
	goto f5
dS:
	zc = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if uint32(int32(uint32(zb)>>10)) < uint32(zc) {
		mm = zb
		goto C7
	}
	aeG = int32(uint32(iB) >> 10)
	if uint32(zc) <= uint32(aeG) {
		goto fY
	}
	if iB&1023 != 0 {
		goto C8
	}
	aeH = 0
C9:
	mm = aeH + iB + (zc-aeG)<<10
C7:
	qv = za - aWq
	if uint32(mm-qv) < uint32(R) {
		goto fY
	}
	aWr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aWs = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = d - 1
	mn = m.T0[aWs].(func(*base.Module, int32, int32) int32)(m, mm, aWr)
	a = m.M
	d = m.StepsLeft
	aWt = m.ExcPending
	if aWt != 0 {
		goto ci
	}
	if mn == 0 {
		goto dN
	}
	if qv == 0 {
		goto Da
	}
	aWu = *(*int32)(unsafe.Add(a, uint32(P)+24))
	base.MemoryCopy(m, mn, aWu, qv)
Da:
	aWv = *(*int32)(unsafe.Add(a, uint32(P)+24))
	aWw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aWx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.StepsLeft = d - 1
	m.T0[aWx].(func(*base.Module, int32, int32))(m, aWv, aWw)
	a = m.M
	d = m.StepsLeft
	aWy = m.ExcPending
	if aWy != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = mm
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = mn
	aeI = mn + qv
	zd = aeI + ad
	aeJ = mn + mm
	mo = aeI
	goto dR
hv:
	zb = iB << 1
	goto dS
C8:
	aeH = iB | -1024
	goto C9
}
