# Distribution review

This checklist covers the PHP 8.6.1 WASI reactor and its translated Go
runtime. Keep it with the exact build, its notices and the source archive.
Original code in php-wasm and go-php is available under the MIT license
in LICENSE. Retain its copyright and permission notice. Third-party code,
generated representations of that code, fonts and data retain their own
terms. The MIT grant covers only the project's original contributions.

## Native extension packages

`gphp ext build` stores source URLs, hashes, credits and license texts
in `THIRD_PARTY_NOTICES` for the pinned Base58, LZF, Stem and UUID recipes. Standalone
builds carry these files and `gphp licenses -binary ./app` includes them
in the report. Review linked system libraries, source and relinking
requirements separately. Include your own notices for local SDK sources.

## Extension SDK runtime

Any `-ext` build includes the standard libraries listed below, all six
guest extension implementations and the bundled Brotli library.
Only requested guest modules are registered.
Use `gphp licenses -binary ./app` with the build machine's module cache.
The [PECL runtime notices](https://github.com/syumai/phpwasm2go/blob/v0.2.1-sdk.2/THIRD_PARTY_NOTICES)
include the archive checksums and package terms. Retain the matching
[build recipes](https://github.com/syumai/php-wasm/tree/main/pecl)
and source archives alongside the standard materials.

## Legacy core builds

For existing binaries built with the retired `-purego` flag, use the [core runtime](https://github.com/syumai/phpwasm2go/tree/v0.2.1-core.1)
and its own notices. Run `gphp licenses -binary ./app` on the build
machine with the matching Go module cache. The optional extension
libraries described below are absent from the core reactor. Check
application dependencies and assets separately. The default runtime
attestation does not cover this core prerelease.

## Default binary distributions

1. Include the go-php MIT license and the matching phpwasm2go LICENSE
   and THIRD_PARTY_NOTICES. The latter contains the component texts and
   notices under their original file names. Preserve attribution, modification notices and disclaimers. The
   interpreter embeds ICU data and library code, even when the application
   never calls those extensions. A translation to Go still includes them.
2. GNU MP 6.3.0 uses the LGPL-3.0-or-later option here. Supply both the
   LGPL and GPL texts. Under [LGPLv3 section 4](https://www.gnu.org/licenses/lgpl-3.0.html#section4),
   the static build requires the applicable Minimal Corresponding Source
   and Corresponding Application Code in a form allowing recipients to
   rebuild with a modified library. Follow GPLv3 section 6 for delivery
   and supply installation information when required. If a program displays
   copyright notices, include the library notice and directions to the terms.
3. The WASI build links GNU libiconv 1.19 (LGPL 2.1 or later,
   LICENSE.libiconv). PHP also bundles libmbfl and libbcmath. Retain the file-level terms
   and the license texts supplied by PHP. Some headers refer to version 2.
   See [Library GPL v2](https://www.gnu.org/licenses/old-licenses/lgpl-2.0.html)
   and [LGPL 2.1 section 6](https://www.gnu.org/licenses/old-licenses/lgpl-2.1.html#section6).
   Provide the library sources, changes and material needed to relink.
   Allow modification for the customer's own use and reverse engineering
   for debugging modifications to the libraries. Check downstream EULAs.
4. Make corresponding material available alongside downloads. Retain exact
   versions of the application, interpreter, build scripts, patches and
   dependencies. A text report or a link to a changing repository alone
   cannot recreate the application. Providing complete buildable source is
   one practical approach. For closed applications, review the relinkable
   object-code route with counsel before shipping.
5. Review application and dependency licenses separately. Include Go module
   notices, Composer packages, JS bundles, fonts, templates, images, data,
   container base layers and any other files actually delivered. Check
   their compatibility and any additional source or attribution duties.

## Rebuild with a changed library

Use the matching php-wasm and go-php commits, the pinned tools and an empty
build directory. In php-wasm, run the tool setup and build once. To substitute
GNU MP, rebuild the replacement for wasm32 WASI with the flags in
intl-gmp.sh and point the gmp directory in source.sh to its headers and
.libs/libgmp.a. To modify PHP's bundled libraries, apply the patch to
ext/mbstring/libmbfl or ext/bcmath/libbcmath in prepare.sh after entering
php-src. The PHP tree is extracted afresh each time.

Run `make go sync-runtime` in php-wasm, then `make sync` in go-php.
Follow the [local replacement instructions](docs/development.md#updating-the-pinned-interpreter)
to build against the changed phpwasm2go module.
Changes to the Wasm layout may require updating the function indices in
pack.py. Rebuild the application with this module using a local Go replace
directive or set GPHP_MODULE_DIR to the rebuilt go-php checkout and GPHP_RUNTIME_DIR to the modified phpwasm2go checkout when running
`gphp build`. Test the replacement and supply the exact commands and inputs
used for your application. Preserve these materials for each distributed
version.

This is an engineering checklist. Review the actual distribution and terms
with counsel when rights or obligations are uncertain.
