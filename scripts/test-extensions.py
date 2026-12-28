"""Run self-contained PHP 8.6.1 FILE sections against their exact EXPECT text."""
from pathlib import Path
import re
import subprocess
import sys
import tempfile

tests = {
    "iconv": "iconv_basic iconv_strlen iconv_strlen_basic",
    "fileinfo": "gh13344 gh24289",
    "sqlite3": "sqlite3_fetch_all gh11451 bug76665",
    "zip": """
        ZipArchive_closeString_basic gh21682 gh21682_subclass
        gh21682_subclass_no_overrides oo_ext_zip oo_readonly_properties
    """,
    "gmp": """
        gmp_abs gmp_and gmp_cmp gmp_com gmp_export gmp_import gmp_init
        gmp_init_integer_notations gmp_init_leading_spaces gmp_neg gmp_or
        gmp_sign gmp_sqrt gmp_sqrtrem gmp_sub gmp_xor
    """,
    "intl": """
        breakiter_current_basic breakiter_first_basic breakiter_isBoundary_basic
        calendar_get_basic collator_create_errors collator_double_ctor
        grapheme_strstr_canonical_match timezone_getGMT_basic
        timezone_getCanonicalID_basic transliterator_clone
        transliterator_create_from_rule_basic transliterator_transliterate_basic
        uconverter_func_basic uconverter_oop_basic
    """,
}

root = Path(sys.argv[1]) / "ext"
gphp = Path("bin/gphp").resolve()
failures = []
with tempfile.TemporaryDirectory() as tmp:
    for ext, names in tests.items():
        for name in names.split():
            source = (root / ext / "tests" / (name + ".phpt")).read_bytes()
            parts = re.split(rb"^--([A-Z_]+)--\r?\n", source, flags=re.M)
            fields = dict(zip(parts[1::2], parts[2::2]))
            if fields.keys() != {b"TEST", b"EXTENSIONS", b"FILE", b"EXPECT"}:
                sys.exit(f"Unsupported PHPT sections in {name}")
            Path(tmp, "test.php").write_bytes(fields[b"FILE"])
            for command in [["php"], [gphp, "run", "-root", "."]]:
                result = subprocess.run(
                    [*command, "test.php"], cwd=tmp, capture_output=True, timeout=60
                )
                if result.returncode or result.stderr or result.stdout.strip() != fields[b"EXPECT"].strip():
                    failures.append((name, str(command[0])))
                    print(name, command, result.stdout[:400], result.stderr[:400])
if failures:
    sys.exit(f"Unexpected results: {failures}")
print(sum(len(v.split()) for v in tests.values()), "PHPT files passed on PHP CLI and gphp")
