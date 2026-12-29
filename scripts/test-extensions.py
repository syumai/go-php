"""Run self-contained PHP 8.6.1 FILE sections against their exact EXPECT text."""
from pathlib import Path
import json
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

# Exercise complete fixtures through the actual runner, including nonliteral
# expectations and runtime INI settings. Reject a silent skip in either mode.
tests["standard"] = """
    general_functions/getenv file/copy_basic file/stream_copy_to_stream_empty
    strings/004 strings/dirname_basic strings/pack_A strings/str_shuffle
    strings/strncasecmp_variation8 strings/strncmp_variation3
    strings/chunk_split_variation7 strings/strcspn_variation9
    strings/addcslashes_001 strings/addcslashes_002 strings/addcslashes_003
"""
with tempfile.TemporaryDirectory() as tmp:
    suite = Path(tmp, "suite")
    paths = []
    for ext, names in tests.items():
        for name in names.split():
            path = Path("tests", ext, name + ".phpt")
            dest = Path(tmp, path)
            dest.parent.mkdir(parents=True, exist_ok=True)
            dest.write_bytes((root / ext / "tests" / (name + ".phpt")).read_bytes())
            paths.append(path.as_posix())
    run = [gphp, "test", "-root", tmp]
    for mode in ("source", "compiled"):
        if mode == "compiled":
            subprocess.run([*run, "-c", "-o", suite], check=True, timeout=300)
            run = [suite]
        result = subprocess.run([*run, "-json"], stdout=subprocess.PIPE, timeout=180)
        records = [json.loads(line) for line in result.stdout.splitlines()]
        failed = [r for r in records if r["status"] != "ok"]
        if result.returncode or failed or [r["path"] for r in records] != sorted(paths):
            sys.exit(f"Unexpected {mode} PHPT results {failed}")
        print(mode, len(records), "complete PHPT files passed")
