#!/bin/sh
# Pass synthetic password hashes directly between the two PHP runtimes.
set -eu
cd "$(dirname "$0")/.."
gphp="$PWD/bin/gphp"
for algorithm in argon2i argon2id; do
    generate="echo password_hash('fixture', '$algorithm', ['memory_cost'=>1024,'time_cost'=>2,'threads'=>2]);"
    verify='
        $hash = stream_get_contents(STDIN);
        $info = password_get_info($hash);
        if ($info["algoName"] !== "'$algorithm'" ||
            $info["options"] != ["memory_cost"=>1024, "time_cost"=>2, "threads"=>2] ||
            !password_verify("fixture", $hash) || password_verify("other", $hash)) {
            exit(1);
        }'
    native=$(php -r "$generate")
    guest=$("$gphp" run -r "$generate")
    printf '%s' "$native" | "$gphp" run -r "$verify"
    printf '%s' "$guest" | php -r "$verify"
    echo "$algorithm verified in both directions"
done
