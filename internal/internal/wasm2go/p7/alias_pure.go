//go:build !arm64 && !amd64

package p7

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "unsafe"
)

//go:linkname Fn70 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn70
func Fn70(*base.Module, int32) int32

//go:linkname Fn92 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn92
func Fn92(*base.Module, int32, int32) float64

//go:linkname Fn114 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn114
func Fn114(*base.Module, float64, int32, int32, int32, int32) int32

//go:linkname Fn157 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn157
func Fn157(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn159 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn159
func Fn159(*base.Module, int32) int32

//go:linkname Fn301 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn301
func Fn301(*base.Module, int32, int32) int32

//go:linkname Fn302 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn302
func Fn302(*base.Module, int32, int32, int32)

//go:linkname Fn303 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn303
func Fn303(*base.Module, int32) int32

//go:linkname Fn305 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn305
func Fn305(*base.Module, int32) int32

//go:linkname Fn309 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn309
func Fn309(*base.Module, int32, int32) int32

//go:linkname Fn310 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn310
func Fn310(*base.Module, int32, int32, int32) int32

//go:linkname Fn313 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn313
func Fn313(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn318 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn318
func Fn318(*base.Module, int32, int32) int32

//go:linkname Fn842 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn842
func Fn842(*base.Module, int32, int32)

//go:linkname Fn1015 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn1015
func Fn1015(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1273 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn1273
func Fn1273(*base.Module, int32) int32

//go:linkname Fn1278 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1278
func Fn1278(*base.Module, int32) int32

//go:linkname Fn1279 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn1279
func Fn1279(*base.Module, int32, int32)

//go:linkname Fn1280 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn1280
func Fn1280(*base.Module, int32, int32) int32

//go:linkname Fn1281 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn1281
func Fn1281(*base.Module, int32, int32) int32

//go:linkname Fn1291 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn1291
func Fn1291(*base.Module, int32, int32, int32) int32

//go:linkname Fn1293 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn1293
func Fn1293(*base.Module, int32, int32) int32

//go:linkname Fn1294 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn1294
func Fn1294(*base.Module, int32, int32)

//go:linkname Fn1295 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn1295
func Fn1295(*base.Module, int32, int32, int32)

//go:linkname Fn1296 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn1296
func Fn1296(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2589 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2589
func Fn2589(*base.Module, int32, int32) int32

//go:linkname Fn2636 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn2636
func Fn2636(*base.Module, int32)

//go:linkname Fn2637 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn2637
func Fn2637(*base.Module, int32, int32) int32

//go:linkname Fn2795 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn2795
func Fn2795(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2802 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2802
func Fn2802(*base.Module, int32) int32

//go:linkname Fn2806 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn2806
func Fn2806(*base.Module, int32, int32)

//go:linkname Fn2807 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn2807
func Fn2807(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn2810 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2810
func Fn2810(*base.Module, int32, int32, int32)

//go:linkname Fn2822 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2822
func Fn2822(*base.Module, int32, int32, int32) int32

//go:linkname Fn2829 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2829
func Fn2829(*base.Module, int32, int32, int32) int32

//go:linkname Fn2839 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn2839
func Fn2839(*base.Module, int32) int32

//go:linkname Fn2846 github.com/syumai/go-php/internal/internal/wasm2go/p25.Fn2846
func Fn2846(*base.Module, int32, int32) int32

//go:linkname Fn2884 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2884
func Fn2884(*base.Module, int32, int32, int32) int32

//go:linkname Fn2886 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn2886
func Fn2886(*base.Module, int32, int32, int32)

//go:linkname Fn2887 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2887
func Fn2887(*base.Module, int32) int32

//go:linkname Fn2894 github.com/syumai/go-php/internal/internal/wasm2go/p14.Fn2894
func Fn2894(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2904 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2904
func Fn2904(*base.Module, int32, int32)

//go:linkname Fn2905 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn2905
func Fn2905(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2964 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn2964
func Fn2964(*base.Module, int32, int32)

//go:linkname Fn2969 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn2969
func Fn2969(*base.Module, int32, int32, int32) int32

//go:linkname Fn2970 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn2970
func Fn2970(*base.Module, int32, int32)

//go:linkname Fn4098 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4098
func Fn4098(*base.Module) int32

//go:linkname Fn4107 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4107
func Fn4107(*base.Module, int32, int32) int32

//go:linkname Fn4108 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4111 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4111
func Fn4111(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4115 github.com/syumai/go-php/internal/internal/wasm2go/p18.Fn4115
func Fn4115(*base.Module, int32, int32, int32) int32

//go:linkname Fn4116 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4116
func Fn4116(*base.Module, int32) int32

//go:linkname Fn4126 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn4126
func Fn4126(*base.Module) int32

//go:linkname Fn4172 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4172
func Fn4172(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4173 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4173
func Fn4173(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4182 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4182
func Fn4182(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4183 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4183
func Fn4183(*base.Module) int32

//go:linkname Fn4184 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4184
func Fn4184(*base.Module, int32) int32

//go:linkname Fn4191 github.com/syumai/go-php/internal/internal/wasm2go/p12.Fn4191
func Fn4191(*base.Module, int32)

//go:linkname Fn4193 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4193
func Fn4193(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4194 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4194
func Fn4194(*base.Module, int32, int32, int32) int32

//go:linkname Fn4195 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4195
func Fn4195(*base.Module, int32, int32, int32) int32

//go:linkname Fn4196 github.com/syumai/go-php/internal/internal/wasm2go/p18.Fn4196
func Fn4196(*base.Module, int32, int32) int32

//go:linkname Fn4197 github.com/syumai/go-php/internal/internal/wasm2go/p19.Fn4197
func Fn4197(*base.Module, int32, int32) int32

//go:linkname Fn4198 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4198
func Fn4198(*base.Module, int32, int32, int32) int32

//go:linkname Fn4199 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn4199
func Fn4199(*base.Module, int32, int32, int32) int32

//go:linkname Fn4200 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4200
func Fn4200(*base.Module, int32) int32

//go:linkname Fn4201 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn4201
func Fn4201(*base.Module, int32, int32, int32) int32

//go:linkname Fn4202 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4202
func Fn4202(*base.Module, int32, int32) int32

//go:linkname Fn4205 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4205
func Fn4205(*base.Module, int32, int32, int32) int32

//go:linkname Fn4207 github.com/syumai/go-php/internal/internal/wasm2go/p12.Fn4207
func Fn4207(*base.Module, int32, int32, int32)

//go:linkname Fn4216 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4216
func Fn4216(*base.Module, int32) int32

//go:linkname Fn4218 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4218
func Fn4218(*base.Module, int32)

//go:linkname Fn4221 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn4221
func Fn4221(*base.Module, int32, int32, int32) int32

//go:linkname Fn4226 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4226
func Fn4226(*base.Module, int32)

//go:linkname Fn4228 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn4228
func Fn4228(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4229 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4229
func Fn4229(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4230 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4230
func Fn4230(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4231 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn4231
func Fn4231(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4232 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4232
func Fn4232(*base.Module, int32) int32

//go:linkname Fn4233 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4233
func Fn4233(*base.Module, int32)

//go:linkname Fn4234 github.com/syumai/go-php/internal/internal/wasm2go/p8.Fn4234
func Fn4234(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4235 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4235
func Fn4235(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4237 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4237
func Fn4237(*base.Module, int32) int32

//go:linkname Fn4241 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4241
func Fn4241(*base.Module, int32) int32

//go:linkname Fn4243 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4243
func Fn4243(*base.Module, int32, int32, int32) int32

//go:linkname Fn4246 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn4246
func Fn4246(*base.Module, int32)

//go:linkname Fn4248 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4248
func Fn4248(*base.Module, int32) int32

//go:linkname Fn4250 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4250
func Fn4250(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4252 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4252
func Fn4252(*base.Module, int32, int32)

//go:linkname Fn4255 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4255
func Fn4255(*base.Module, int32) int32

//go:linkname Fn4263 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4263
func Fn4263(*base.Module, int32) int32

//go:linkname Fn4271 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn4271
func Fn4271(*base.Module)

//go:linkname Fn4282 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn4282
func Fn4282(*base.Module, int32, int32)

//go:linkname Fn4283 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4283
func Fn4283(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4284 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4284
func Fn4284(*base.Module, int32) int32

//go:linkname Fn4285 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn4285
func Fn4285(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4286 github.com/syumai/go-php/internal/internal/wasm2go/p27.Fn4286
func Fn4286(*base.Module, int32, int32, int32)

//go:linkname Fn4287 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4287
func Fn4287(*base.Module, int32, int32, int32) int32

//go:linkname Fn4289 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4289
func Fn4289(*base.Module, int32) int32

//go:linkname Fn4290 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn4290
func Fn4290(*base.Module, int32, int32, int32)

//go:linkname Fn4291 github.com/syumai/go-php/internal/internal/wasm2go/p13.Fn4291
func Fn4291(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4293 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4293
func Fn4293(*base.Module)

//go:linkname Fn4294 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4294
func Fn4294(*base.Module)

//go:linkname Fn4296 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4296
func Fn4296(*base.Module, int32, int32)

//go:linkname Fn4297 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn4297
func Fn4297(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4298 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn4298
func Fn4298(*base.Module, int32, int32, int32) int32

//go:linkname Fn4300 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn4300
func Fn4300(*base.Module, int32, int32, int32)

//go:linkname Fn4304 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4304
func Fn4304(*base.Module, int32) int32

//go:linkname Fn4321 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4321
func Fn4321(*base.Module, int32)

//go:linkname Fn4336 github.com/syumai/go-php/internal/internal/wasm2go/p10.Fn4336
func Fn4336(*base.Module, int32)

//go:linkname Fn4337 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4337
func Fn4337(*base.Module, int32)

//go:linkname Fn4338 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4338
func Fn4338(*base.Module, int32)

//go:linkname Fn4354 github.com/syumai/go-php/internal/internal/wasm2go/p24.Fn4354
func Fn4354(*base.Module, int32)

//go:linkname Fn4355 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4355
func Fn4355(*base.Module, int32) int32

//go:linkname Fn4361 github.com/syumai/go-php/internal/internal/wasm2go/p29.Fn4361
func Fn4361(*base.Module, int32) int32

//go:linkname Fn4375 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn4375
func Fn4375(*base.Module, int32) int32

//go:linkname Fn4384 github.com/syumai/go-php/internal/internal/wasm2go/p14.Fn4384
func Fn4384(*base.Module, int32, int32, int32) int32

//go:linkname Fn4385 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4385
func Fn4385(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4404 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4404
func Fn4404(*base.Module, int32, int32, int32) int32

//go:linkname Fn4405 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4405
func Fn4405(*base.Module, int32, int32, int32) int32

//go:linkname Fn4417 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4417
func Fn4417(*base.Module, int32, int32) int32

//go:linkname Fn4426 github.com/syumai/go-php/internal/internal/wasm2go/p26.Fn4426
func Fn4426(*base.Module, int32, int32, int32) int32

//go:linkname Fn4429 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4429
func Fn4429(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4431 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4431
func Fn4431(*base.Module, int32) int32

//go:linkname Fn4435 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4435
func Fn4435(*base.Module, int32)

//go:linkname Fn4441 github.com/syumai/go-php/internal/internal/wasm2go/p20.Fn4441
func Fn4441(*base.Module, int32, int32, int32)

//go:linkname Fn4444 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4444
func Fn4444(*base.Module, int32) int32

//go:linkname Fn4449 github.com/syumai/go-php/internal/internal/wasm2go/p9.Fn4449
func Fn4449(*base.Module, int32) int32

//go:linkname Fn4452 github.com/syumai/go-php/internal/internal/wasm2go/p3.Fn4452
func Fn4452(*base.Module, int32, int32, int32) int32

//go:linkname Fn4455 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4455
func Fn4455(*base.Module, int32, int32, int32) int32

//go:linkname Fn4457 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn4457
func Fn4457(*base.Module, int32, int32) int32

//go:linkname Fn4462 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn4462
func Fn4462(*base.Module, int32, int32, int32) int32

//go:linkname Fn4467 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4467
func Fn4467(*base.Module, int32, int32, int32) int32

//go:linkname Fn4468 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn4468
func Fn4468(*base.Module, int32, int32) int32

//go:linkname Fn4475 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn4475
func Fn4475(*base.Module, int32, int32) int32

//go:linkname Fn4476 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn4476
func Fn4476(*base.Module, int32)

//go:linkname Fn4478 github.com/syumai/go-php/internal/internal/wasm2go/p21.Fn4478
func Fn4478(*base.Module, int32)

//go:linkname Fn4509 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4509
func Fn4509(*base.Module, int32) int32

//go:linkname Fn4545 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4545
func Fn4545(*base.Module, int32, int32, int32)

//go:linkname Fn4547 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4547
func Fn4547(*base.Module, int32, int32, int32)

//go:linkname Fn4551 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4551
func Fn4551(*base.Module, int32, int32, int32)

//go:linkname Fn4553 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4553
func Fn4553(*base.Module, int32, int32)

//go:linkname Fn4588 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4588
func Fn4588(*base.Module) int32

//go:linkname Fn4589 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4589
func Fn4589(*base.Module) int32

//go:linkname Fn4590 github.com/syumai/go-php/internal/internal/wasm2go/p33.Fn4590
func Fn4590(*base.Module) int32

//go:linkname Fn4601 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4601
func Fn4601(*base.Module, int32) int32

//go:linkname Fn4606 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn4606
func Fn4606(*base.Module, int32)

//go:linkname Fn4609 github.com/syumai/go-php/internal/internal/wasm2go/p30.Fn4609
func Fn4609(*base.Module, int32) int32

//go:linkname Fn4610 github.com/syumai/go-php/internal/internal/wasm2go/p31.Fn4610
func Fn4610(*base.Module, int32)

//go:linkname Fn4613 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4613
func Fn4613(*base.Module, int32, int32, int32) int32

//go:linkname Fn4614 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn4614
func Fn4614(*base.Module, int32) int32

//go:linkname Fn4634 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn4634
func Fn4634(*base.Module, int32, int32)

//go:linkname Fn5906 github.com/syumai/go-php/internal/internal/wasm2go/p10.Fn5906
func Fn5906(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5964 github.com/syumai/go-php/internal/internal/wasm2go/p22.Fn5964
func Fn5964(*base.Module, int32, int32, int32)

//go:linkname Fn5965 github.com/syumai/go-php/internal/internal/wasm2go/p34.Fn5965
func Fn5965(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn6051 github.com/syumai/go-php/internal/internal/wasm2go/p23.Fn6051
func Fn6051(*base.Module, int32, int32) int32

//go:linkname Fn6072 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn6072
func Fn6072(*base.Module, int32, int64, int64, int32)

//go:linkname Fn6109 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn6109
func Fn6109(*base.Module, int32, int32, int32)

//go:linkname Fn6130 github.com/syumai/go-php/internal/internal/wasm2go/p28.Fn6130
func Fn6130(*base.Module, int32, int32, int32) int32

//go:linkname Fn6131 github.com/syumai/go-php/internal/internal/wasm2go/p36.Fn6131
func Fn6131(*base.Module, int32, int32, int32) int32

//go:linkname Fn6156 github.com/syumai/go-php/internal/internal/wasm2go/p14.Fn6156
func Fn6156(*base.Module, int32)

//go:linkname Fn6160 github.com/syumai/go-php/internal/internal/wasm2go/p16.Fn6160
func Fn6160(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn6161 github.com/syumai/go-php/internal/internal/wasm2go/p32.Fn6161
func Fn6161(*base.Module, int64, int64, int64, int64) int32

//go:linkname Fn6168 github.com/syumai/go-php/internal/internal/wasm2go/p15.Fn6168
func Fn6168(*base.Module, int32, int64, int64, int64, int64)

//go:linkname Fn6171 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn6171
func Fn6171(*base.Module, int32, int64, int64, int32)

//go:linkname Fn6223 github.com/syumai/go-php/internal/internal/wasm2go/p35.Fn6223
func Fn6223(*base.Module, int32, int32, int32)
